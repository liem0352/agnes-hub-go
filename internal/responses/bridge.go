// Package responses 实现 OpenAI Responses API 与 Chat Completions API 的双向协议转换。
//
// 背景：Codex CLI 只说 Responses 协议（wire_api="responses"），但上游 agnes-3.0-flash
// 的 /v1/responses 端点不可用（500 bad_response_body），只有 /v1/chat/completions 正常。
// 网关在 /v1/responses 入口处把请求转成 Chat 请求发给上游，再把 Chat 响应转回 Responses
// 格式。本包只负责纯数据转换，不关心 HTTP 传输与选号/排队逻辑。
package responses

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// idCounter 仅在 crypto/rand 不可用时作为兜底序号使用。
var idCounter atomic.Uint64

// newID 生成带前缀的短随机 id（如 msg_x / fc_x / resp_x / call_x）。
// 优先使用 crypto/rand；极端情况下回退到「时间戳+原子计数」。
func newID(prefix string) string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err == nil {
		return prefix + hex.EncodeToString(b)
	}
	return fmt.Sprintf("%s%x%x", prefix, time.Now().UnixNano(), idCounter.Add(1))
}

// str 安全提取字符串字段，非字符串一律返回空串。
func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// toInt 把 JSON 解码后的常见数字形态（float64/json.Number/整型/数字字符串）转成 int64。
func toInt(v any) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case float32:
		return int64(n), true
	case int:
		return int64(n), true
	case int32:
		return int64(n), true
	case int64:
		return n, true
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return i, true
		}
		if f, err := n.Float64(); err == nil {
			return int64(f), true
		}
	case string:
		if i, err := strconv.ParseInt(n, 10, 64); err == nil {
			return i, true
		}
		if f, err := strconv.ParseFloat(n, 64); err == nil {
			return int64(f), true
		}
	}
	return 0, false
}

// toIntValue 是 toInt 的宽松版本，转换失败返回 0。
func toIntValue(v any) int64 {
	n, _ := toInt(v)
	return n
}

// ---------------------------------------------------------------------------
// 请求转换：Responses → Chat Completions
// ---------------------------------------------------------------------------

// ToChatRequest 把 Responses API 的请求体转换为 Chat Completions API 的请求体。
//
// 处理要点：
//   - model 使用调用方传入的「已解析模型名」，不信任请求体里的 model；
//   - input: 字符串 → 单条 user 消息；数组逐条按 item 类型转换；
//   - instructions → 前置一条 system 消息；
//   - tools / additional_tools（Codex 特有的 custom 工具）→ 标准 Chat function tools；
//   - tool_choice / max_output_tokens / temperature / top_p / stream 映射或透传；
//   - stream=true 时设置 stream_options.include_usage=true 以便流式拿到 usage；
//   - previous_response_id 无状态丢弃；Responses 独有字段全部不拷贝（天然删除）；
//   - reasoning.effort 以 Chat 原生 reasoning_effort 透传，并在未显式指定
//     max_output_tokens 时给一个保守的 max_tokens 提示（不覆盖已有值）。
func ToChatRequest(body map[string]any, model string) map[string]any {
	out := map[string]any{"model": model}
	messages := make([]any, 0)

	// instructions 前置为 system 消息。
	if instruction := str(body["instructions"]); instruction != "" {
		messages = append(messages, map[string]any{"role": "system", "content": instruction})
	}

	// input：字符串或内容项数组。
	switch input := body["input"].(type) {
	case string:
		messages = append(messages, map[string]any{"role": "user", "content": input})
	case []any:
		for _, raw := range input {
			if item, ok := raw.(map[string]any); ok {
				messages = append(messages, convertInputItem(item)...)
			} else if s, ok := raw.(string); ok {
				messages = append(messages, map[string]any{"role": "user", "content": s})
			}
		}
	}
	out["messages"] = messages

	// tools + additional_tools 统一转换为 Chat function tools。
	tools := make([]any, 0)
	if rawTools, ok := body["tools"].([]any); ok {
		for _, raw := range rawTools {
			if tool, ok := responsesFunctionTool(raw); ok {
				tools = append(tools, tool)
			}
		}
	}
	if extra, ok := body["additional_tools"].([]any); ok {
		for _, raw := range extra {
			if tool, ok := additionalTool(raw); ok {
				tools = append(tools, tool)
			}
		}
	}
	if len(tools) > 0 {
		out["tools"] = tools
	}

	// tool_choice：字符串透传；{type:function,name:x} → Chat 嵌套结构。
	if tc, ok := convertToolChoice(body["tool_choice"]); ok {
		out["tool_choice"] = tc
	}

	// max_output_tokens → max_tokens。
	if n, ok := toInt(body["max_output_tokens"]); ok {
		out["max_tokens"] = n
	}

	// reasoning.effort：以 Chat 原生字段透传，并仅在无显式 max_tokens 时给提示。
	if effort := reasoningEffort(body["reasoning"]); effort != "" {
		out["reasoning_effort"] = normalizeEffortValue(effort)
		if _, hasMax := out["max_tokens"]; !hasMax {
			if hint := effortTokenHint(effort); hint > 0 {
				out["max_tokens"] = hint
			}
		}
	}

	// 逐字段透传 Chat 也认识的采样参数。
	for _, key := range []string{"temperature", "top_p", "n", "stop", "seed", "user", "response_format"} {
		if v, ok := body[key]; ok {
			out[key] = v
		}
	}

	// stream 与流式 usage 选项。
	if stream, ok := body["stream"].(bool); ok {
		out["stream"] = stream
		if stream {
			out["stream_options"] = map[string]any{"include_usage": true}
		}
	}

	// previous_response_id、store、include、metadata、truncation、parallel_tool_calls、
	// prompt、safety_identifier 等 Responses 独有字段一律不拷贝，天然实现删除。
	return out
}

// convertInputItem 把一条 Responses input item 转换为零到多条 Chat 消息。
func convertInputItem(item map[string]any) []any {
	typ := str(item["type"])
	switch typ {
	case "function_call":
		// Responses 的 function_call item → Chat 的 assistant tool_calls 消息。
		id := str(item["call_id"])
		if id == "" {
			id = newID("call_")
		}
		return []any{map[string]any{
			"role":    "assistant",
			"content": "",
			"tool_calls": []any{map[string]any{
				"id":   id,
				"type": "function",
				"function": map[string]any{
					"name":      str(item["name"]),
					"arguments": str(item["arguments"]),
				},
			}},
		}}
	case "function_call_output":
		// 工具执行结果 → Chat 的 tool 消息。output / content 两种写法都兼容。
		content := str(item["output"])
		if content == "" {
			content = str(item["content"])
		}
		return []any{map[string]any{
			"role":         "tool",
			"tool_call_id": str(item["call_id"]),
			"content":      content,
		}}
	}

	role := str(item["role"])
	if role == "" {
		return nil
	}
	if role == "developer" {
		role = "system"
	}
	return []any{map[string]any{"role": role, "content": convertContent(item["content"])}}
}

// convertContent 把 Responses 的 content（字符串或片段数组）转换成 Chat 的 content。
// text / input_text / output_text 拼成文本；input_image 转成 Chat 的 image_url 片段。
func convertContent(v any) any {
	switch c := v.(type) {
	case string:
		return c
	case []any:
		texts := make([]string, 0, len(c))
		parts := make([]any, 0, len(c))
		hasImage := false
		for _, raw := range c {
			part, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			switch str(part["type"]) {
			case "text", "input_text", "output_text":
				if text := str(part["text"]); text != "" {
					texts = append(texts, text)
					parts = append(parts, map[string]any{"type": "text", "text": text})
				}
			case "input_image":
				url := str(part["image_url"])
				if url == "" {
					url = str(part["url"])
				}
				if url == "" {
					continue
				}
				imageURL := map[string]any{"url": url}
				if detail := str(part["detail"]); detail != "" {
					imageURL["detail"] = detail
				}
				parts = append(parts, map[string]any{"type": "image_url", "image_url": imageURL})
				hasImage = true
			}
		}
		// 纯文本合并为字符串；一旦含图片则保留分片数组。
		if hasImage {
			return parts
		}
		return strings.Join(texts, "")
	}
	return ""
}

// responsesFunctionTool 把标准 Responses function tool 转成 Chat function tool。
func responsesFunctionTool(raw any) (map[string]any, bool) {
	item, ok := raw.(map[string]any)
	if !ok || str(item["type"]) != "function" {
		return nil, false
	}
	name := str(item["name"])
	if name == "" {
		return nil, false
	}
	return newChatFunction(name, str(item["description"]), item["parameters"]), true
}

// additionalTool 把 Codex 特有的 additional_tools 元素提升为标准 Chat function tool。
// 支持 {type:"custom",name,namespace,description,parameters} 形式：
// 有 namespace 时工具名为 namespace+"_"+name（已带前缀则不重复添加）。
func additionalTool(raw any) (map[string]any, bool) {
	item, ok := raw.(map[string]any)
	if !ok {
		return nil, false
	}
	typ := str(item["type"])
	if typ != "" && typ != "function" && typ != "custom" {
		return nil, false
	}

	// 兼容嵌套 {type:"custom",function:{...}} 形状。
	fn := item
	if nested, ok := item["function"].(map[string]any); ok {
		fn = nested
	}
	name := str(fn["name"])
	if name == "" {
		name = str(item["name"])
	}
	if name == "" {
		return nil, false
	}
	namespace := str(item["namespace"])
	if namespace == "" {
		namespace = str(fn["namespace"])
	}
	if namespace != "" && !strings.HasPrefix(name, namespace+"_") {
		name = namespace + "_" + name
	}
	description := str(fn["description"])
	if description == "" {
		description = str(item["description"])
	}
	parameters := fn["parameters"]
	if parameters == nil {
		parameters = item["parameters"]
	}
	return newChatFunction(name, description, parameters), true
}

// newChatFunction 组装一个 Chat function tool。
func newChatFunction(name, description string, parameters any) map[string]any {
	return map[string]any{
		"type": "function",
		"function": map[string]any{
			"name":        name,
			"description": description,
			"parameters":  parameters,
		},
	}
}

// convertToolChoice 把 Responses 的 tool_choice 转成 Chat 形态。
func convertToolChoice(v any) (any, bool) {
	switch tc := v.(type) {
	case string:
		return tc, true
	case map[string]any:
		if str(tc["type"]) == "function" {
			return map[string]any{
				"type":     "function",
				"function": map[string]any{"name": str(tc["name"])},
			}, true
		}
		// 其他对象形态（如 {"type":"auto"}）原样透传。
		return tc, true
	}
	return nil, false
}

// reasoningEffort 从 Responses 的 reasoning 对象中提取 effort 字符串。
func reasoningEffort(v any) string {
	if reasoning, ok := v.(map[string]any); ok {
		return str(reasoning["effort"])
	}
	return ""
}

// normalizeEffortValue 把 Responses 侧常见的 effort 别名翻译成上游接受的值。
// 上游只接受 none/minimal/low/medium/high/xhigh/max 或数字；"off" 会被 400 拒绝。
func normalizeEffortValue(effort string) string {
	switch strings.ToLower(strings.TrimSpace(effort)) {
	case "off", "disable", "disabled", "false", "no":
		return "none"
	}
	return effort
}

// effortTokenHint 给出 effort 对应的保守 max_tokens 提示。
// 仅在请求未显式指定 max_output_tokens 时使用，避免无上限地放开输出。
func effortTokenHint(effort string) int64 {
	switch strings.ToLower(effort) {
	case "minimal", "low":
		return 8192
	case "medium":
		return 16384
	case "high", "xhigh":
		return 32768
	}
	return 0
}

// ---------------------------------------------------------------------------
// 响应转换：Chat Completions → Responses（非流式）
// ---------------------------------------------------------------------------

// FromChatResponse 把 chat.completion 响应体转换为 Responses response 对象。
// 若输入不是合法的 chat.completion（例如上游错误体），原样返回 raw。
func FromChatResponse(raw []byte, requestedModel string) []byte {
	var chat map[string]any
	if err := json.Unmarshal(raw, &chat); err != nil {
		return raw
	}
	choices, ok := chat["choices"].([]any)
	if !ok || len(choices) == 0 {
		return raw
	}
	choice, ok := choices[0].(map[string]any)
	if !ok {
		return raw
	}
	message, _ := choice["message"].(map[string]any)
	if message == nil {
		return raw
	}

	// id：统一加 resp_ 前缀（已是前缀则不重复）。
	id := str(chat["id"])
	if id == "" {
		id = newID("")
	}
	if !strings.HasPrefix(id, "resp_") {
		id = "resp_" + id
	}

	// model：优先上游返回值，缺失时回退到请求模型。
	model := str(chat["model"])
	if model == "" {
		model = requestedModel
	}

	// finish_reason=length → incomplete，其余统一 completed。
	status := "completed"
	var incomplete map[string]any
	if str(choice["finish_reason"]) == "length" {
		status = "incomplete"
		incomplete = map[string]any{"reason": "max_output_tokens"}
	}

	output := make([]any, 0, 2)
	if content := chatContentToString(message["content"]); content != "" {
		output = append(output, map[string]any{
			"id":     newID("msg_"),
			"type":   "message",
			"status": "completed",
			"role":   "assistant",
			"content": []any{map[string]any{
				"type":        "output_text",
				"text":        content,
				"annotations": []any{},
				"logprobs":    []any{},
			}},
		})
	}
	if calls, ok := message["tool_calls"].([]any); ok {
		for _, rawCall := range calls {
			call, ok := rawCall.(map[string]any)
			if !ok {
				continue
			}
			callID := str(call["id"])
			if callID == "" {
				callID = newID("call_")
			}
			fn, _ := call["function"].(map[string]any)
			output = append(output, map[string]any{
				"id":        newID("fc_"),
				"type":      "function_call",
				"status":    "completed",
				"call_id":   callID,
				"name":      str(fn["name"]),
				"arguments": str(fn["arguments"]),
			})
		}
	}

	resp := map[string]any{
		"id":                   id,
		"object":               "response",
		"created_at":           toIntValue(chat["created"]),
		"status":               status,
		"model":                model,
		"output":               output,
		"usage":                chatUsage(chat["usage"]),
		"parallel_tool_calls":  true,
		"tool_choice":          "auto",
		"tools":                []any{},
		"temperature":          1,
		"top_p":                1,
		"max_output_tokens":    0,
		"previous_response_id": nil,
		"reasoning":            map[string]any{"effort": nil, "summary": nil},
		"metadata":             map[string]any{},
		"store":                false,
	}
	if incomplete != nil {
		resp["incomplete_details"] = incomplete
	}

	out, err := json.Marshal(resp)
	if err != nil {
		return raw
	}
	return out
}

// chatContentToString 把 Chat message.content（字符串或分片数组）压平成字符串。
func chatContentToString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	if parts, ok := v.([]any); ok {
		var sb strings.Builder
		for _, raw := range parts {
			if part, ok := raw.(map[string]any); ok {
				sb.WriteString(str(part["text"]))
			}
		}
		return sb.String()
	}
	return ""
}

// chatUsage 把 Chat usage 对象转换成 Responses usage 结构。
func chatUsage(v any) map[string]any {
	usage := map[string]any{
		"input_tokens":         int64(0),
		"output_tokens":        int64(0),
		"total_tokens":         int64(0),
		"input_tokens_details": map[string]any{"cached_tokens": int64(0)},
	}
	u, ok := v.(map[string]any)
	if !ok {
		return usage
	}
	usage["input_tokens"] = toIntValue(u["prompt_tokens"])
	usage["output_tokens"] = toIntValue(u["completion_tokens"])
	usage["total_tokens"] = toIntValue(u["total_tokens"])
	if details, ok := u["prompt_tokens_details"].(map[string]any); ok {
		usage["input_tokens_details"] = map[string]any{
			"cached_tokens": toIntValue(details["cached_tokens"]),
		}
	}
	return usage
}

// ---------------------------------------------------------------------------
// 响应转换：Chat SSE 流 → Responses SSE 事件流
// ---------------------------------------------------------------------------

// ChatStreamToResponses 把 Chat Completions 的 SSE 流转换为 Responses API 的事件流。
//
// 逐行读取上游的 data: {...} / data: [DONE]，按以下顺序产出标准 SSE 帧：
//   - 首个有效 chunk：response.created → response.in_progress
//   - 文本片段：response.output_item.added → response.content_part.added →
//     response.output_text.delta（多次）
//   - 工具调用：按 index 累积 id/name/arguments 分片，首次发 output_item.added，
//     每个分片发 function_call_arguments.delta，收尾发 arguments.done + output_item.done
//   - [DONE] 或 EOF：output_text.done → content_part.done → output_item.done（文本）→
//     工具调用收尾事件 → response.completed（含 usage，缺失则填 0）
//
// 返回的 io.ReadCloser 在 Close 时会同时关闭内部管道与 src（若 src 可关闭）。
func ChatStreamToResponses(src io.Reader) io.ReadCloser {
	pr, pw := io.Pipe()
	em := &streamEmitter{
		pw:        pw,
		respID:    newID("resp_"),
		created:   time.Now().Unix(),
		toolCalls: make(map[int]*toolCallState),
		itemOrder: make([]*streamItem, 0, 2),
	}

	go func() {
		var streamErr error
		defer func() { _ = pw.CloseWithError(streamErr) }()

		scanner := bufio.NewScanner(src)
		scanner.Buffer(make([]byte, 64*1024), 1<<20) // 单行上限 1MB
		started := false

		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "[DONE]" {
				break
			}
			var chunk map[string]any
			if err := json.Unmarshal([]byte(data), &chunk); err != nil || chunk == nil {
				continue
			}

			em.captureMeta(chunk)
			if !started {
				if err := em.emitCreated(); err != nil {
					streamErr = err
					return
				}
				if err := em.emitInProgress(); err != nil {
					streamErr = err
					return
				}
				started = true
			}
			if err := em.handleChunk(chunk); err != nil {
				streamErr = err
				return
			}
		}
		if err := scanner.Err(); err != nil {
			streamErr = err
			return
		}

		// 没有任何有效 chunk 时也要给客户端一个完整生命周期。
		if !started {
			if err := em.emitCreated(); err != nil {
				streamErr = err
				return
			}
			if err := em.emitInProgress(); err != nil {
				streamErr = err
				return
			}
		}
		if err := em.finish(); err != nil {
			streamErr = err
		}
	}()

	return &streamReadCloser{pr: pr, src: src}
}

// streamReadCloser 包装管道读端，Close 时同时关闭上游 src。
type streamReadCloser struct {
	pr        *io.PipeReader
	src       io.Reader
	closeOnce sync.Once
}

func (s *streamReadCloser) Read(p []byte) (int, error) { return s.pr.Read(p) }

func (s *streamReadCloser) Close() error {
	var err error
	s.closeOnce.Do(func() {
		err = s.pr.Close()
		if closer, ok := s.src.(io.Closer); ok {
			_ = closer.Close()
		}
	})
	return err
}

// streamItem 表示 Responses output 数组中的一个条目（文本消息或函数调用）。
type streamItem struct {
	kind  string // "message" / "function_call"
	index int    // 在 output 数组中的下标
	msgID string
	text  strings.Builder
	tool  *toolCallState
}

// object 生成该条目的最终 Responses 对象。
func (i *streamItem) object() map[string]any {
	return map[string]any{
		"id":     i.msgID,
		"type":   "message",
		"status": "completed",
		"role":   "assistant",
		"content": []any{map[string]any{
			"type":        "output_text",
			"text":        i.text.String(),
			"annotations": []any{},
			"logprobs":    []any{},
		}},
	}
}

// toolCallState 按 Chat tool_calls 的 index 累积分片。
type toolCallState struct {
	index     int
	itemID    string
	callID    string
	name      string
	arguments strings.Builder
	added     bool
	outIndex  int
}

// object 生成函数调用条目的最终 Responses 对象。
func (s *toolCallState) object() map[string]any {
	return map[string]any{
		"id":        s.itemID,
		"type":      "function_call",
		"status":    "completed",
		"call_id":   s.callID,
		"name":      s.name,
		"arguments": s.arguments.String(),
	}
}

// streamEmitter 维护流式转换状态并写出 SSE 事件帧。
type streamEmitter struct {
	pw        io.Writer
	respID    string
	created   int64
	model     string
	usage     map[string]any
	toolCalls map[int]*toolCallState
	itemOrder []*streamItem
	textItem  *streamItem
}

// emit 写出一个标准 SSE 帧：data: <json>\n\n。
func (e *streamEmitter) emit(event map[string]any) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(e.pw, "data: %s\n\n", payload)
	return err
}

// captureMeta 从 chunk 中提取 id / model / created / usage 元数据。
func (e *streamEmitter) captureMeta(chunk map[string]any) {
	if e.model == "" {
		e.model = str(chunk["model"])
	}
	if e.created == 0 {
		if created, ok := toInt(chunk["created"]); ok {
			e.created = created
		}
	}
	if u, ok := chunk["usage"].(map[string]any); ok && u != nil {
		e.usage = u
	}
}

// emitCreated 发 response.created 事件（骨架 response，status=in_progress）。
func (e *streamEmitter) emitCreated() error {
	return e.emit(map[string]any{
		"type":     "response.created",
		"response": e.responseObject("in_progress"),
	})
}

// emitInProgress 发 response.in_progress 事件。
func (e *streamEmitter) emitInProgress() error {
	return e.emit(map[string]any{
		"type":     "response.in_progress",
		"response": e.responseObject("in_progress"),
	})
}

// responseObject 构造一个 Responses response 骨架；status 由调用方指定。
func (e *streamEmitter) responseObject(status string) map[string]any {
	return map[string]any{
		"id":                   e.respID,
		"object":               "response",
		"created_at":           e.created,
		"status":               status,
		"model":                e.model,
		"output":               []any{},
		"usage":                e.usageObject(),
		"parallel_tool_calls":  true,
		"tool_choice":          "auto",
		"tools":                []any{},
		"temperature":          1,
		"top_p":                1,
		"max_output_tokens":    0,
		"previous_response_id": nil,
		"reasoning":            map[string]any{"effort": nil, "summary": nil},
		"metadata":             map[string]any{},
		"store":                false,
	}
}

// usageObject 返回 Responses usage；上游未给 usage 时全部填 0。
func (e *streamEmitter) usageObject() map[string]any {
	return chatUsage(e.usage)
}

// addItem 把新条目追加到 output 数组并返回其下标。
func (e *streamEmitter) addItem(item *streamItem) int {
	item.index = len(e.itemOrder)
	e.itemOrder = append(e.itemOrder, item)
	return item.index
}

// handleChunk 处理一个 chat.completion.chunk：文本 delta 与 tool_calls delta。
func (e *streamEmitter) handleChunk(chunk map[string]any) error {
	choices, ok := chunk["choices"].([]any)
	if !ok || len(choices) == 0 {
		return nil
	}
	choice, ok := choices[0].(map[string]any)
	if !ok {
		return nil
	}
	delta, ok := choice["delta"].(map[string]any)
	if !ok {
		return nil
	}
	if text := str(delta["content"]); text != "" {
		if err := e.onTextDelta(text); err != nil {
			return err
		}
	}
	if calls, ok := delta["tool_calls"].([]any); ok {
		for _, raw := range calls {
			call, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if err := e.onToolCallDelta(call); err != nil {
				return err
			}
		}
	}
	return nil
}

// onTextDelta 处理文本片段：首次发 output_item.added / content_part.added，
// 随后每次发 output_text.delta。
func (e *streamEmitter) onTextDelta(delta string) error {
	if e.textItem == nil {
		e.textItem = &streamItem{kind: "message", msgID: newID("msg_")}
		e.addItem(e.textItem)
		if err := e.emit(map[string]any{
			"type":         "response.output_item.added",
			"output_index": e.textItem.index,
			"item": map[string]any{
				"id":      e.textItem.msgID,
				"type":    "message",
				"status":  "in_progress",
				"role":    "assistant",
				"content": []any{},
			},
		}); err != nil {
			return err
		}
		if err := e.emit(map[string]any{
			"type":          "response.content_part.added",
			"output_index":  e.textItem.index,
			"content_index": 0,
			"item_id":       e.textItem.msgID,
			"part": map[string]any{
				"type":        "output_text",
				"text":        "",
				"annotations": []any{},
				"logprobs":    []any{},
			},
		}); err != nil {
			return err
		}
	}
	e.textItem.text.WriteString(delta)
	return e.emit(map[string]any{
		"type":          "response.output_text.delta",
		"output_index":  e.textItem.index,
		"content_index": 0,
		"item_id":       e.textItem.msgID,
		"delta":         delta,
	})
}

// onToolCallDelta 处理工具调用分片：按 index 累积 id / name / arguments。
func (e *streamEmitter) onToolCallDelta(call map[string]any) error {
	index := 0
	if n, ok := toInt(call["index"]); ok {
		index = int(n)
	}
	state := e.toolCalls[index]
	if state == nil {
		state = &toolCallState{index: index, itemID: newID("fc_")}
		e.toolCalls[index] = state
		state.outIndex = e.addItem(&streamItem{kind: "function_call", tool: state})
	}
	if id := str(call["id"]); id != "" && state.callID == "" {
		state.callID = id
	}
	if fn, ok := call["function"].(map[string]any); ok {
		if name := str(fn["name"]); name != "" && state.name == "" {
			state.name = name
		}
		if args := str(fn["arguments"]); args != "" {
			if !state.added {
				if err := e.emitToolAdded(state); err != nil {
					return err
				}
			}
			state.arguments.WriteString(args)
			return e.emit(map[string]any{
				"type":         "response.function_call_arguments.delta",
				"output_index": state.outIndex,
				"item_id":      state.itemID,
				"delta":        args,
			})
		}
	}
	if !state.added {
		return e.emitToolAdded(state)
	}
	return nil
}

// emitToolAdded 发一条 function_call 的 output_item.added 事件。
func (e *streamEmitter) emitToolAdded(state *toolCallState) error {
	state.added = true
	if state.callID == "" {
		state.callID = newID("call_")
	}
	return e.emit(map[string]any{
		"type":         "response.output_item.added",
		"output_index": state.outIndex,
		"item": map[string]any{
			"id":        state.itemID,
			"type":      "function_call",
			"status":    "in_progress",
			"call_id":   state.callID,
			"name":      state.name,
			"arguments": "",
		},
	})
}

// finish 在流结束时按条目顺序补发所有 done 事件与 response.completed。
func (e *streamEmitter) finish() error {
	for _, item := range e.itemOrder {
		switch item.kind {
		case "message":
			if err := e.emit(map[string]any{
				"type":          "response.output_text.done",
				"output_index":  item.index,
				"content_index": 0,
				"item_id":       item.msgID,
				"text":          item.text.String(),
			}); err != nil {
				return err
			}
			if err := e.emit(map[string]any{
				"type":          "response.content_part.done",
				"output_index":  item.index,
				"content_index": 0,
				"item_id":       item.msgID,
				"part": map[string]any{
					"type":        "output_text",
					"text":        item.text.String(),
					"annotations": []any{},
					"logprobs":    []any{},
				},
			}); err != nil {
				return err
			}
		case "function_call":
			state := item.tool
			if err := e.emit(map[string]any{
				"type":         "response.function_call_arguments.done",
				"output_index": state.outIndex,
				"item_id":      state.itemID,
				"arguments":    state.arguments.String(),
			}); err != nil {
				return err
			}
		}
		// 两类条目都以 output_item.done 收尾。
		var object map[string]any
		if item.kind == "message" {
			object = item.object()
		} else {
			object = item.tool.object()
		}
		if err := e.emit(map[string]any{
			"type":         "response.output_item.done",
			"output_index": item.index,
			"item":         object,
		}); err != nil {
			return err
		}
	}

	// response.completed 携带完整 output 与 usage。
	output := make([]any, 0, len(e.itemOrder))
	for _, item := range e.itemOrder {
		if item.kind == "message" {
			output = append(output, item.object())
		} else {
			output = append(output, item.tool.object())
		}
	}
	resp := e.responseObject("completed")
	resp["output"] = output
	return e.emit(map[string]any{"type": "response.completed", "response": resp})
}
