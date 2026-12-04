// Responses 智能路由的端到端测试：用 mock 上游复刻「/responses 坏、/chat 正常」，
// 验证 auto 模式自动降级、bridge 强制转换、passthrough 强制透传三种行为。
package web

import (
	"net/http"
	"strings"
	"testing"

	"agneshub/internal/config"
)

// TestResponsesAutoFallbackToBridge 验证 auto 模式在上游 /responses 不可用时，
// 自动降级到 Chat Completions 并把响应回译成 Responses 对象。
func TestResponsesAutoFallbackToBridge(t *testing.T) {
	h := newHarness(t, 0, 1)
	// mock 上游没有 /v1/responses 路由 → 探测得到 404 → 必须降级到 bridge。
	resp, out := h.post("/v1/responses", map[string]any{
		"model": "agnes-2.5-flash",
		"input": "ping",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("auto 降级后应返回 200，实际 %d：%v", resp.StatusCode, out)
	}
	// Responses 对象的标志字段
	if out["object"] != "response" {
		t.Fatalf("期望 Responses 对象，object=%v，完整响应=%v", out["object"], out)
	}
	if status, _ := out["status"].(string); status != "completed" {
		t.Fatalf("期望 status=completed，实际 %v", out["status"])
	}
	output, ok := out["output"].([]any)
	if !ok || len(output) == 0 {
		t.Fatalf("期望非空 output 数组，实际 %v", out["output"])
	}
	// 上游 chat 返回 "pong"，回译后应出现在 output_text 里
	msg, ok := output[0].(map[string]any)
	if !ok {
		t.Fatalf("output[0] 类型异常：%T", output[0])
	}
	parts, ok := msg["content"].([]any)
	if !ok || len(parts) == 0 {
		t.Fatalf("期望 content 数组，实际 %v", msg["content"])
	}
	part := parts[0].(map[string]any)
	if text, _ := part["text"].(string); !strings.Contains(text, "pong") {
		t.Fatalf("回译文本应含 pong，实际 %q", text)
	}
	// 验证确实走了 chat 上游（而非直接打 /responses）
	if h.mock.hits("/v1/responses") == 0 {
		t.Log("探测请求未计入 mock 计数（404 分支在计数前），符合预期")
	}
	if h.mock.hits("/v1/chat/completions") == 0 {
		t.Fatal("bridge 必须至少发一次 /v1/chat/completions")
	}
}

// TestResponsesBridgeMode 验证强制 bridge 模式无条件走 chat 路径。
func TestResponsesBridgeMode(t *testing.T) {
	h := newHarness(t, 0, 1)
	_ = h.store.UpdateSettings(func(s *config.Settings) { s.ResponsesMode = "bridge" })
	resp, out := h.post("/v1/responses", map[string]any{
		"model":        "agnes-2.5-flash",
		"input":        "ping",
		"instructions": "be brief",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("bridge 模式应返回 200，实际 %d：%v", resp.StatusCode, out)
	}
	if out["object"] != "response" {
		t.Fatalf("bridge 模式应返回 Responses 对象，实际 %v", out)
	}
	if h.mock.hits("/v1/chat/completions") == 0 {
		t.Fatal("bridge 模式必须打 chat 上游")
	}
}

// TestResponsesPassthroughMode 验证强制透传模式把请求原样打给上游 /responses，
// 上游 404 时网关如实返回错误，不做降级。
func TestResponsesPassthroughMode(t *testing.T) {
	h := newHarness(t, 0, 1)
	_ = h.store.UpdateSettings(func(s *config.Settings) { s.ResponsesMode = "passthrough" })
	resp, _ := h.post("/v1/responses", map[string]any{
		"model": "agnes-2.5-flash",
		"input": "ping",
	})
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("passthrough 应透传上游 404，实际 %d", resp.StatusCode)
	}
	if h.mock.hits("/v1/chat/completions") != 0 {
		t.Fatal("passthrough 不应打 chat 上游")
	}
}
