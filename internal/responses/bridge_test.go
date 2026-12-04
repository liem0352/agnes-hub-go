package responses

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
)

// TestToChatRequestStringInput 验证字符串 input 与 instructions 的映射。
func TestToChatRequestStringInput(t *testing.T) {
	body := map[string]any{
		"model":        "wrong-model",
		"input":        "Hello, world",
		"instructions": "You are a helpful assistant.",
		"temperature":  0.5,
		"top_p":        0.9,
		"stream":       true,
	}
	got := ToChatRequest(body, "agnes-3.0-flash")

	if got["model"] != "agnes-3.0-flash" {
		t.Fatalf("model = %v, want agnes-3.0-flash", got["model"])
	}
	msgs, ok := got["messages"].([]any)
	if !ok || len(msgs) != 2 {
		t.Fatalf("messages = %#v, want 2 messages", got["messages"])
	}
	first, _ := msgs[0].(map[string]any)
	if first["role"] != "system" || first["content"] != "You are a helpful assistant." {
		t.Errorf("first message = %#v, want system/instructions", first)
	}
	second, _ := msgs[1].(map[string]any)
	if second["role"] != "user" || second["content"] != "Hello, world" {
		t.Errorf("second message = %#v, want user/input", second)
	}
	if got["temperature"] != 0.5 || got["top_p"] != 0.9 {
		t.Errorf("sampling params not passed through: %#v", got)
	}
	if got["stream"] != true {
		t.Errorf("stream = %v, want true", got["stream"])
	}
	opts, ok := got["stream_options"].(map[string]any)
	if !ok || opts["include_usage"] != true {
		t.Errorf("stream_options = %#v, want include_usage=true", got["stream_options"])
	}
}

// TestToChatRequestArrayInput 验证数组 input 中多类 item 的映射。
func TestToChatRequestArrayInput(t *testing.T) {
	body := map[string]any{
		"input": []any{
			map[string]any{
				"role": "user",
				"content": []any{
					map[string]any{"type": "input_text", "text": "Look at "},
					map[string]any{"type": "output_text", "text": "this"},
					map[string]any{"type": "input_image", "image_url": "https://example.com/a.png", "detail": "high"},
				},
			},
			map[string]any{"role": "developer", "content": "Be concise"},
			map[string]any{
				"type": "function_call", "call_id": "call_1",
				"name": "get_weather", "arguments": `{"city":"SF"}`,
			},
			map[string]any{
				"type": "function_call_output", "call_id": "call_1", "output": "sunny",
			},
		},
	}
	got := ToChatRequest(body, "agnes-3.0-flash")
	msgs, ok := got["messages"].([]any)
	if !ok || len(msgs) != 4 {
		t.Fatalf("messages = %#v, want 4 messages", got["messages"])
	}

	// user 消息：含文本与图片分片。
	user, _ := msgs[0].(map[string]any)
	if user["role"] != "user" {
		t.Errorf("user role = %v", user["role"])
	}
	parts, ok := user["content"].([]any)
	if !ok || len(parts) != 3 {
		t.Fatalf("user content = %#v, want 3 parts", user["content"])
	}
	textPart, _ := parts[0].(map[string]any)
	if textPart["type"] != "text" || textPart["text"] != "Look at " {
		t.Errorf("text part = %#v", textPart)
	}
	imagePart, _ := parts[2].(map[string]any)
	imageURL, _ := imagePart["image_url"].(map[string]any)
	if imagePart["type"] != "image_url" || imageURL["url"] != "https://example.com/a.png" || imageURL["detail"] != "high" {
		t.Errorf("image part = %#v", imagePart)
	}

	// developer → system。
	dev, _ := msgs[1].(map[string]any)
	if dev["role"] != "system" || dev["content"] != "Be concise" {
		t.Errorf("developer message = %#v, want system", dev)
	}

	// function_call → assistant tool_calls。
	assistant, _ := msgs[2].(map[string]any)
	if assistant["role"] != "assistant" {
		t.Errorf("assistant role = %v", assistant["role"])
	}
	calls, ok := assistant["tool_calls"].([]any)
	if !ok || len(calls) != 1 {
		t.Fatalf("tool_calls = %#v", assistant["tool_calls"])
	}
	call, _ := calls[0].(map[string]any)
	fn, _ := call["function"].(map[string]any)
	if call["id"] != "call_1" || fn["name"] != "get_weather" || fn["arguments"] != `{"city":"SF"}` {
		t.Errorf("tool call = %#v", call)
	}

	// function_call_output → tool 消息。
	toolMsg, _ := msgs[3].(map[string]any)
	if toolMsg["role"] != "tool" || toolMsg["tool_call_id"] != "call_1" || toolMsg["content"] != "sunny" {
		t.Errorf("tool message = %#v", toolMsg)
	}
}

// TestToChatRequestTools 验证 tools/additional_tools/tool_choice 及字段删除。
func TestToChatRequestTools(t *testing.T) {
	body := map[string]any{
		"input": "hi",
		"tools": []any{
			map[string]any{
				"type": "function", "name": "f1", "description": "first",
				"parameters": map[string]any{"type": "object"}, "strict": true,
			},
		},
		"additional_tools": []any{
			map[string]any{
				"type": "custom", "name": "search", "namespace": "ns",
				"description": "search web", "parameters": map[string]any{"type": "object"},
			},
		},
		"tool_choice":          map[string]any{"type": "function", "name": "f1"},
		"max_output_tokens":    1000,
		"reasoning":            map[string]any{"effort": "high"},
		"previous_response_id": "resp_old",
		"parallel_tool_calls":  false,
		"truncation":           "auto",
		"store":                true,
		"include":              []any{"file_search_call.results"},
		"metadata":             map[string]any{"k": "v"},
		"prompt":               map[string]any{"id": "pmpt_1"},
		"safety_identifier":    "user-1",
	}
	got := ToChatRequest(body, "agnes-3.0-flash")

	tools, ok := got["tools"].([]any)
	if !ok || len(tools) != 2 {
		t.Fatalf("tools = %#v, want 2", got["tools"])
	}
	first, _ := tools[0].(map[string]any)
	firstFn, _ := first["function"].(map[string]any)
	if first["type"] != "function" || firstFn["name"] != "f1" || firstFn["description"] != "first" {
		t.Errorf("first tool = %#v", first)
	}
	if _, leaked := firstFn["strict"]; leaked {
		t.Errorf("Responses-only field strict leaked into Chat function")
	}
	second, _ := tools[1].(map[string]any)
	secondFn, _ := second["function"].(map[string]any)
	if secondFn["name"] != "ns_search" {
		t.Errorf("additional tool name = %v, want ns_search", secondFn["name"])
	}

	choice, ok := got["tool_choice"].(map[string]any)
	if !ok || choice["type"] != "function" {
		t.Fatalf("tool_choice = %#v", got["tool_choice"])
	}
	choiceFn, _ := choice["function"].(map[string]any)
	if choiceFn["name"] != "f1" {
		t.Errorf("tool_choice function = %#v", choiceFn)
	}

	// 显式 max_output_tokens 优先，reasoning effort 不得覆盖。
	// 注意 JSON number 经 map[string]any 承载时可能是 float64/json.Number，
	// 用 fmt.Sprint 做类型无关比较，避免假失败。
	if fmt.Sprint(got["max_tokens"]) != "1000" {
		t.Errorf("max_tokens = %v, want 1000", got["max_tokens"])
	}
	if got["reasoning_effort"] != "high" {
		t.Errorf("reasoning_effort = %v, want high", got["reasoning_effort"])
	}

	// Responses 独有字段必须全部删除。
	for _, key := range []string{
		"instructions", "input", "previous_response_id", "max_output_tokens",
		"additional_tools", "reasoning", "parallel_tool_calls", "truncation",
		"store", "include", "metadata", "prompt", "safety_identifier",
	} {
		if _, exists := got[key]; exists {
			t.Errorf("Responses-only field %q should be dropped", key)
		}
	}
}

// TestToChatRequestNormalizesOffEffort 保证 Responses 客户端的 effort=off
// 不会原样透传给只接受 none/档位/数字的上游。
func TestToChatRequestNormalizesOffEffort(t *testing.T) {
	body := map[string]any{
		"model":     "agnes-3.0-flash",
		"input":     []any{map[string]any{"role": "user", "content": "hi"}},
		"reasoning": map[string]any{"effort": "off"},
	}
	got := ToChatRequest(body, "")
	if got["reasoning_effort"] != "none" {
		t.Errorf("reasoning_effort = %v, want none", got["reasoning_effort"])
	}
}

// TestFromChatResponseText 验证普通文本响应转换。
func TestFromChatResponseText(t *testing.T) {
	raw := []byte(`{"id":"chatcmpl-123","object":"chat.completion","created":1700000000,"model":"agnes-3.0-flash","choices":[{"index":0,"message":{"role":"assistant","content":"Hi there"},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15,"prompt_tokens_details":{"cached_tokens":3}}}`)
	out := FromChatResponse(raw, "fallback-model")

	var resp map[string]any
	if err := json.Unmarshal(out, &resp); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if resp["id"] != "resp_chatcmpl-123" || resp["object"] != "response" {
		t.Errorf("id/object = %v/%v", resp["id"], resp["object"])
	}
	if resp["status"] != "completed" || resp["model"] != "agnes-3.0-flash" {
		t.Errorf("status/model = %v/%v", resp["status"], resp["model"])
	}
	if created, ok := resp["created_at"].(float64); !ok || int64(created) != 1700000000 {
		t.Errorf("created_at = %v", resp["created_at"])
	}
	output, ok := resp["output"].([]any)
	if !ok || len(output) != 1 {
		t.Fatalf("output = %#v, want 1 item", resp["output"])
	}
	item, _ := output[0].(map[string]any)
	if item["type"] != "message" || item["role"] != "assistant" || item["status"] != "completed" {
		t.Errorf("output item = %#v", item)
	}
	content, _ := item["content"].([]any)
	part, _ := content[0].(map[string]any)
	if part["type"] != "output_text" || part["text"] != "Hi there" {
		t.Errorf("content part = %#v", part)
	}
	if _, ok := part["annotations"].([]any); !ok {
		t.Errorf("annotations missing: %#v", part)
	}
	usage, _ := resp["usage"].(map[string]any)
	if usage["input_tokens"] != float64(10) || usage["output_tokens"] != float64(5) || usage["total_tokens"] != float64(15) {
		t.Errorf("usage = %#v", usage)
	}
	details, _ := usage["input_tokens_details"].(map[string]any)
	if details["cached_tokens"] != float64(3) {
		t.Errorf("cached_tokens = %v", details["cached_tokens"])
	}
	if resp["store"] != false || resp["previous_response_id"] != nil {
		t.Errorf("default fields wrong: %#v", resp)
	}
}

// TestFromChatResponseToolCalls 验证工具调用响应转换及 id 前缀去重。
func TestFromChatResponseToolCalls(t *testing.T) {
	raw := []byte(`{"id":"resp_already","created":1700000001,"choices":[{"index":0,"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call_7","type":"function","function":{"name":"fn","arguments":"{}"}}]},"finish_reason":"tool_calls"}],"usage":{}}`)
	out := FromChatResponse(raw, "fallback-model")

	var resp map[string]any
	if err := json.Unmarshal(out, &resp); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}
	if resp["id"] != "resp_already" {
		t.Errorf("id = %v, want resp_already (no double prefix)", resp["id"])
	}
	output, _ := resp["output"].([]any)
	if len(output) != 1 {
		t.Fatalf("output = %#v, want 1 function_call item", output)
	}
	item, _ := output[0].(map[string]any)
	if item["type"] != "function_call" || item["call_id"] != "call_7" || item["name"] != "fn" || item["arguments"] != "{}" {
		t.Errorf("function_call item = %#v", item)
	}
}

// TestFromChatResponseInvalid 验证非 chat.completion 输入原样返回。
func TestFromChatResponseInvalid(t *testing.T) {
	raw := []byte(`{"error":{"message":"bad response body","type":"server_error"}}`)
	out := FromChatResponse(raw, "model")
	if string(out) != string(raw) {
		t.Errorf("invalid input should be returned unchanged, got %s", out)
	}
}

// TestChatStreamToResponses 验证流式事件序列与逐帧 JSON 可解析性。
func TestChatStreamToResponses(t *testing.T) {
	sse := strings.Join([]string{
		`data: {"id":"chatcmpl-1","object":"chat.completion.chunk","created":1700000000,"model":"agnes-3.0-flash","choices":[{"index":0,"delta":{"role":"assistant","content":"Hel"},"finish_reason":null}]}`,
		``,
		`data: {"id":"chatcmpl-1","choices":[{"index":0,"delta":{"content":"lo"},"finish_reason":null}]}`,
		``,
		`data: {"id":"chatcmpl-1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_1","type":"function","function":{"name":"get_weather","arguments":""}}]},"finish_reason":null}]}`,
		``,
		`data: {"id":"chatcmpl-1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{\"city\":"}}]},"finish_reason":null}]}`,
		``,
		`data: {"id":"chatcmpl-1","choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"SF\"}"}}]},"finish_reason":"tool_calls"}]}`,
		``,
		`data: {"id":"chatcmpl-1","choices":[],"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}}`,
		``,
		`data: [DONE]`,
		``,
	}, "\n")

	reader := ChatStreamToResponses(strings.NewReader(sse))
	defer reader.Close()

	all, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	frames := strings.Split(strings.TrimSpace(string(all)), "\n\n")
	events := make([]map[string]any, 0, len(frames))
	for i, frame := range frames {
		frame = strings.TrimSpace(frame)
		if !strings.HasPrefix(frame, "data: ") {
			t.Fatalf("frame %d is not a data frame: %q", i, frame)
		}
		var event map[string]any
		if err := json.Unmarshal([]byte(strings.TrimPrefix(frame, "data: ")), &event); err != nil {
			t.Fatalf("frame %d is not valid JSON: %v\n%s", i, err, frame)
		}
		events = append(events, event)
	}

	wantTypes := []string{
		"response.created",
		"response.in_progress",
		"response.output_item.added",
		"response.content_part.added",
		"response.output_text.delta",
		"response.output_text.delta",
		"response.output_item.added",
		"response.function_call_arguments.delta",
		"response.function_call_arguments.delta",
		"response.output_text.done",
		"response.content_part.done",
		"response.output_item.done",
		"response.function_call_arguments.done",
		"response.output_item.done",
		"response.completed",
	}
	if len(events) != len(wantTypes) {
		t.Fatalf("got %d events, want %d: %v", len(events), len(wantTypes), eventTypes(events))
	}
	for i, want := range wantTypes {
		if events[i]["type"] != want {
			t.Errorf("event %d type = %v, want %s", i, events[i]["type"], want)
		}
	}

	// 校验文本内容累积与工具参数分片拼接。
	var text string
	var args string
	for _, event := range events {
		switch event["type"] {
		case "response.output_text.delta":
			text += str(event["delta"])
		case "response.function_call_arguments.delta":
			args += str(event["delta"])
		}
	}
	if text != "Hello" {
		t.Errorf("accumulated text = %q, want Hello", text)
	}
	if args != `{"city":"SF"}` {
		t.Errorf("accumulated arguments = %q", args)
	}

	// 校验 created / completed 事件携带 response 对象，completed 含 usage 与 output。
	created, _ := events[0]["response"].(map[string]any)
	if created["status"] != "in_progress" || created["object"] != "response" {
		t.Errorf("created response = %#v", created)
	}
	completed, _ := events[len(events)-1]["response"].(map[string]any)
	if completed["status"] != "completed" {
		t.Errorf("completed status = %v", completed["status"])
	}
	usage, _ := completed["usage"].(map[string]any)
	if usage["total_tokens"] != float64(15) {
		t.Errorf("completed usage = %#v", usage)
	}
	output, _ := completed["output"].([]any)
	if len(output) != 2 {
		t.Errorf("completed output = %#v, want 2 items", output)
	}
}

// eventTypes 提取事件类型列表，便于测试失败时输出。
func eventTypes(events []map[string]any) []string {
	types := make([]string, 0, len(events))
	for _, event := range events {
		types = append(types, str(event["type"]))
	}
	return types
}

// closeTrackingReader 用于验证 Close 是否穿透到 src。
type closeTrackingReader struct {
	io.Reader
	closed bool
}

func (r *closeTrackingReader) Close() error {
	r.closed = true
	return nil
}

// TestChatStreamToResponsesClose 验证 Close 会关闭上游 src。
func TestChatStreamToResponsesClose(t *testing.T) {
	src := &closeTrackingReader{Reader: strings.NewReader("data: [DONE]\n\n")}
	reader := ChatStreamToResponses(src)
	if err := reader.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if !src.closed {
		t.Errorf("src was not closed")
	}
}
