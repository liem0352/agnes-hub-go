// Package web 的 Responses 智能路由：自动探测上游 /responses 是否可用，
// 不可用时把 Responses 请求桥接到 Chat Completions，再把响应转回 Responses 形态。
//
// 设计要点：
//  1. Codex CLI 自 2026-02 起只说 Responses 协议（wire_api="responses"），
//     无法退回 Chat Completions；而部分 Agnes 上游的 /responses 端点会返回
//     500 bad_response_body，必须在本网关内做协议转换。
//  2. 探测结果按「上游 base_url + 模型名」缓存，避免每个请求都付一次探测开销。
//  3. 探测失败一律降级到 bridge（宁可多转一次，也不把坏端点暴露给客户端）。
package web

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"agneshub/internal/config"
	"agneshub/internal/relay"
	"agneshub/internal/responses"
)

// responsesProbeKey 是探测缓存的键：上游站点 + 模型名。
type responsesProbeKey struct {
	baseURL string
	model   string
}

// responsesProbeCache 缓存上游 /responses 端点的可用性。
// 用 sync.Mutex 保护并发读写；过期条目惰性清除，不做后台协程。
type responsesProbeCache struct {
	mu      sync.Mutex
	entries map[responsesProbeKey]responsesProbeEntry
}

// responsesProbeEntry 是一条探测结果。
type responsesProbeEntry struct {
	available bool
	expiresAt time.Time
}

// newResponsesProbeCache 创建空缓存。
func newResponsesProbeCache() *responsesProbeCache {
	return &responsesProbeCache{entries: make(map[responsesProbeKey]responsesProbeEntry)}
}

// get 读取未过期的探测结果；第二个返回值表示是否命中。
func (c *responsesProbeCache) get(k responsesProbeKey) (bool, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[k]
	if !ok || time.Now().After(e.expiresAt) {
		return false, false
	}
	return e.available, true
}

// set 写入一条探测结果，ttl<=0 时不缓存。
func (c *responsesProbeCache) set(k responsesProbeKey, available bool, ttl time.Duration) {
	if ttl <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[k] = responsesProbeEntry{available: available, expiresAt: time.Now().Add(ttl)}
}

// handleResponses 是 /v1/responses 的智能入口。
// 根据 settings.responses_mode 决定透传还是桥接；auto 模式下先探测上游可用性。
func (s *Server) handleResponses(w http.ResponseWriter, r *http.Request) {
	settings := s.Store.SettingsSnapshot()
	mode := normalizeResponsesMode(settings.ResponsesMode)

	// 强制透传：完全保持旧行为，不做任何探测或转换。
	if mode == "passthrough" {
		s.handleTextish(w, r, "/v1/responses")
		return
	}

	// 强制转换：直接把 Responses 请求改写成 Chat，走 chat 路径，
	// 并在响应阶段由 proxy/finishStream 转回 Responses 形态。
	if mode == "bridge" {
		s.serveResponsesBridge(w, r)
		return
	}

	// auto：先探测上游 /responses 是否可用。
	// 探测需要读一次 body 拿 model，随后用同一份 raw body 复原 r.Body。
	body, rawBody, e := readBody(r)
	if e != nil {
		writeErr(w, e)
		return
	}
	model := strings.TrimSpace(asStr(body["model"]))
	if s.upstreamResponsesAvailable(r.Context(), model, settings) {
		// 复原请求体后按原样透传。
		r.Body = io.NopCloser(bytes.NewReader(rawBody))
		r.ContentLength = int64(len(rawBody))
		s.handleTextish(w, r, "/v1/responses")
		return
	}
	// 探测失败 → 走桥接（body 已读出，直接传下去避免重复解析）。
	s.serveResponsesBridgeWithBody(w, r, body, rawBody, model)
}

// normalizeResponsesMode 归一化路由模式；空值或非法值一律回落到 auto。
func normalizeResponsesMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "passthrough", "bridge":
		return strings.ToLower(strings.TrimSpace(mode))
	default:
		return "auto"
	}
}

// serveResponsesBridge 从请求中读取 body 后转入桥接路径。
func (s *Server) serveResponsesBridge(w http.ResponseWriter, r *http.Request) {
	body, rawBody, e := readBody(r)
	if e != nil {
		writeErr(w, e)
		return
	}
	model := strings.TrimSpace(asStr(body["model"]))
	s.serveResponsesBridgeWithBody(w, r, body, rawBody, model)
}

// serveResponsesBridgeWithBody 把已解析的 Responses 请求体转成 Chat 请求体，
// 再借道 handleTextish("/v1/chat/completions") 复用账号池/排队/重试/计费/日志全链路。
// 桥接标记通过 request context 传递，proxy 阶段据此把响应转回 Responses 形态。
func (s *Server) serveResponsesBridgeWithBody(w http.ResponseWriter, r *http.Request,
	body map[string]any, rawBody []byte, model string) {

	// 解析后的模型名优先；空模型名交给 handleTextish 走 agnes-auto 自动选模。
	chatBody := responses.ToChatRequest(body, model)
	buf, err := json.Marshal(chatBody)
	if err != nil {
		writeErr(w, &apiError{Status: 500, Message: "协议转换失败：" + err.Error(), Type: "internal_error"})
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(buf))
	r.ContentLength = int64(len(buf))
	// 打上桥接标记：handleTextish → proxy → finishStream 都会读取它。
	r = r.WithContext(context.WithValue(r.Context(), ctxResponsesBridge, true))
	s.handleTextish(w, r, "/v1/chat/completions")
}

// ctxResponsesBridge 是 context 里标记「本次请求需要 Responses→Chat 响应回译」的键。
type ctxResponsesBridgeKey struct{}

// ctxResponsesBridge 是上面键的单例值，避免每处重复构造。
var ctxResponsesBridge = ctxResponsesBridgeKey{}

// isResponsesBridge 判断当前请求是否走桥接回译。
func isResponsesBridge(ctx context.Context) bool {
	v, _ := ctx.Value(ctxResponsesBridge).(bool)
	return v
}

// upstreamResponsesAvailable 探测上游 /responses 端点是否可用，结果按站点+模型缓存。
//
// 探测用一个最小请求（input="ping", max_output_tokens=1）打真实上游；
// 判定标准：HTTP 200 且响应体是含 "output" 字段的合法 JSON。
// 任何异常（无候选账号、网络错误、非 200、非 JSON）都判定为不可用，降级到 bridge。
func (s *Server) upstreamResponsesAvailable(ctx context.Context, model string, settings config.Settings) bool {
	// 用账号池里第一个可用账号的 base_url 做探测目标；
	// 这里不排队、不计费、不记 usage，纯粹探测端点能力。
	if s.Hub == nil {
		return false
	}
	var account *config.Account
	for _, a := range s.Hub.Candidates("text", nil, "") {
		if a != nil && a.APIKey != "" {
			account = a
			break
		}
	}
	if account == nil {
		return false
	}
	key := responsesProbeKey{baseURL: account.BaseURL, model: model}
	if s.responsesProbe != nil {
		if ok, hit := s.responsesProbe.get(key); hit {
			return ok
		}
	}

	// TTL=0 表示不缓存（每次请求都探测），负值由 config 层归一化为默认 60 分钟。
	ttl := time.Duration(settings.ResponsesProbeTTLMin) * time.Minute
	probeBody := []byte(`{"model":` + mustJSONString(firstNonEmpty(model, "agnes-3.0-flash")) +
		`,"input":"ping","max_output_tokens":1}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		relay.UpstreamURL(account, "/v1/responses"), bytes.NewReader(probeBody))
	if err != nil {
		return false
	}
	req.Header.Set("Authorization", "Bearer "+account.APIKey)
	req.Header.Set("Content-Type", "application/json")

	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		if s.responsesProbe != nil {
			s.responsesProbe.set(key, false, ttl)
		}
		return false
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	ok := resp.StatusCode >= 200 && resp.StatusCode < 300 &&
		json.Valid(raw) && bytes.Contains(raw, []byte(`"output"`))
	if s.responsesProbe != nil {
		s.responsesProbe.set(key, ok, ttl)
	}
	return ok
}

// mustJSONString 把字符串编码成 JSON 字符串字面量；失败时返回 `""`。
func mustJSONString(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `""`
	}
	return string(b)
}
