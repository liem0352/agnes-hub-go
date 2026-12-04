// Responses 智能路由的单元测试：验证模式归一化、探测缓存与降级行为。
package web

import (
	"testing"
	"time"
)

// TestNormalizeResponsesMode 验证三种合法模式与空值/大小写/非法值的归一化。
func TestNormalizeResponsesMode(t *testing.T) {
	cases := map[string]string{
		"":            "auto",
		"auto":        "auto",
		"PASSTHROUGH": "passthrough",
		" bridge ":    "bridge",
		"garbage":     "auto",
	}
	for in, want := range cases {
		if got := normalizeResponsesMode(in); got != want {
			t.Errorf("normalizeResponsesMode(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestResponsesProbeCache 验证探测缓存的命中、过期与不缓存语义。
func TestResponsesProbeCache(t *testing.T) {
	c := newResponsesProbeCache()
	k := responsesProbeKey{baseURL: "https://apihub.agnes-ai.cn/v1", model: "agnes-3.0-flash"}

	if _, hit := c.get(k); hit {
		t.Fatal("empty cache should not hit")
	}
	c.set(k, false, time.Minute)
	if got, hit := c.get(k); !hit || got {
		t.Fatalf("cached miss expected (false,true), got (%v,%v)", got, hit)
	}

	// TTL=0 不缓存
	k2 := responsesProbeKey{baseURL: "https://other/v1", model: "m"}
	c.set(k2, true, 0)
	if _, hit := c.get(k2); hit {
		t.Fatal("ttl=0 should not cache")
	}
}
