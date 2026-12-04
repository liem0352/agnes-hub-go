// AIMD 自适应 RPM 上限探测的单元测试：
// 验证默认关闭、开启后加性增长突破 1.0、429 乘性快速回落、以及非 free/text 不受影响。
package hub

import (
	"testing"

	"agneshub/internal/config"
)

// TestAIMDDisabledKeepsOriginalCap 验证未开启探测时，成功回升最多到 1.0（原有行为）。
func TestAIMDDisabledKeepsOriginalCap(t *testing.T) {
	h, store := newTestHub(t, func(s *config.Settings) {
		s.RpmProbeEnabled = false
		s.RecoverSuccesses = 2
	})
	a := store.AddAccount("free", "k", "free", "https://x/v1", manifest([]string{"m"}, nil, nil))
	// 先制造一次 429 把因子压到 0.8
	h.OnRateLimited(a, "text")
	for i := 0; i < 20; i++ {
		h.OnSuccess(a, "text")
	}
	f := h.poolFactors[key(a.ID, "text")]
	if f > 1.0 {
		t.Fatalf("未开启探测时因子不应超过 1.0，实际 %v", f)
	}
}

// TestAIMDProbeGrowsBeyondNominal 验证开启探测后，连续成功会让因子突破 1.0。
func TestAIMDProbeGrowsBeyondNominal(t *testing.T) {
	h, store := newTestHub(t, func(s *config.Settings) {
		s.RpmProbeEnabled = true
		s.RpmProbeSuccesses = 2
		s.RpmProbeStep = 0.1
		s.RpmProbeMaxFactor = 2.0
	})
	a := store.AddAccount("free", "k", "free", "https://x/v1", manifest([]string{"m"}, nil, nil))
	// 初始因子 1.0；4 次上探（每 2 次成功一次）→ 1.4
	for i := 0; i < 8; i++ {
		h.OnSuccess(a, "text")
	}
	f := h.poolFactors[key(a.ID, "text")]
	if f <= 1.0 {
		t.Fatalf("开启探测后因子应突破 1.0，实际 %v", f)
	}
	if f > 2.0 {
		t.Fatalf("因子不应超过上限 2.0，实际 %v", f)
	}
}

// TestAIMDProbeCapsAtMax 验证因子不会超过配置的上限。
func TestAIMDProbeCapsAtMax(t *testing.T) {
	h, store := newTestHub(t, func(s *config.Settings) {
		s.RpmProbeEnabled = true
		s.RpmProbeSuccesses = 1
		s.RpmProbeStep = 0.5
		s.RpmProbeMaxFactor = 1.5
	})
	a := store.AddAccount("free", "k", "free", "https://x/v1", manifest([]string{"m"}, nil, nil))
	for i := 0; i < 20; i++ {
		h.OnSuccess(a, "text")
	}
	f := h.poolFactors[key(a.ID, "text")]
	if f > 1.5 {
		t.Fatalf("因子 %v 超过上限 1.5", f)
	}
	if f < 1.5 {
		t.Fatalf("因子应达到上限 1.5，实际 %v", f)
	}
}

// TestAIMD429FallsBackFast 验证上探到标称之上后遇到 429 会快速回落（用 ProbePenalty）。
func TestAIMD429FallsBackFast(t *testing.T) {
	h, store := newTestHub(t, func(s *config.Settings) {
		s.RpmProbeEnabled = true
		s.RpmProbeSuccesses = 1
		s.RpmProbeStep = 0.5
		s.RpmProbeMaxFactor = 3.0
		s.RpmProbePenalty = 0.5
		s.PenaltyFactor = 0.9 // 常规惩罚，应被探测惩罚覆盖
	})
	a := store.AddAccount("free", "k", "free", "https://x/v1", manifest([]string{"m"}, nil, nil))
	for i := 0; i < 4; i++ {
		h.OnSuccess(a, "text")
	}
	before := h.poolFactors[key(a.ID, "text")]
	if before <= 1.0 {
		t.Fatalf("前置条件失败：因子应已 >1，实际 %v", before)
	}
	h.OnRateLimited(a, "text")
	after := h.poolFactors[key(a.ID, "text")]
	if after >= before {
		t.Fatalf("429 后因子应回落：before=%v after=%v", before, after)
	}
	if after > before*0.6 {
		t.Fatalf("应使用探测惩罚 0.5 快速回落，before=%v after=%v", before, after)
	}
}

// TestAIMDOnlyFreeText 验证探测只作用于 free/text，不影响 image/video 或 enterprise。
func TestAIMDOnlyFreeText(t *testing.T) {
	h, store := newTestHub(t, func(s *config.Settings) {
		s.RpmProbeEnabled = true
		s.RpmProbeSuccesses = 1
		s.RpmProbeStep = 0.5
		s.RpmProbeMaxFactor = 3.0
	})
	free := store.AddAccount("free", "k1", "free", "https://x/v1", manifest([]string{"m"}, nil, nil))
	ent := store.AddAccount("ent", "k2", "enterprise", "https://x/v1", manifest([]string{"m"}, nil, nil))

	for i := 0; i < 10; i++ {
		h.OnSuccess(free, "text")
		h.OnSuccess(free, "image_1k")
		h.OnSuccess(ent, "text")
	}
	if f := h.poolFactors[key(free.ID, "text")]; f <= 1.0 {
		t.Fatalf("free/text 应上探，实际 %v", f)
	}
	if f := h.poolFactors[key(free.ID, "image_1k")]; f > 1.0 {
		t.Fatalf("image 池不应被探测影响，实际 %v", f)
	}
	if f := h.poolFactors[key(ent.ID, "text")]; f > 1.0 {
		t.Fatalf("enterprise 不应被探测影响，实际 %v", f)
	}
}
