package provider

import "testing"

func TestNormalizeReasoningEffort(t *testing.T) {
	tests := []struct {
		in      string
		want    ReasoningEffort
		wantErr bool
	}{
		{"", ReasoningEffortMedium, false},
		{"none", "", true},
		{"low", ReasoningEffortLow, false},
		{"medium", ReasoningEffortMedium, false},
		{"high", ReasoningEffortHigh, false},
		{"xhigh", ReasoningEffortXHigh, false},
		{"max", ReasoningEffortMax, false},
		{"auto", "", true},
		{"bogus", "", true},
		{"HIGH", "", true},
	}
	for _, tt := range tests {
		got, err := NormalizeReasoningEffort(tt.in)
		if tt.wantErr {
			if err == nil {
				t.Errorf("NormalizeReasoningEffort(%q): expected error, got %q", tt.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("NormalizeReasoningEffort(%q): unexpected error: %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("NormalizeReasoningEffort(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestThinkingConfigForEffort(t *testing.T) {
	// none 已废弃：不在梯度内，不下发配置（防御，调用方传的都是归一化后的五档）
	if cfg := thinkingConfigForEffort("none"); cfg != nil {
		t.Fatalf("none: expected nil thinking config, got %+v", cfg)
	}

	// empty -> no config (defensive; callers pass normalized values)
	if cfg := thinkingConfigForEffort(""); cfg != nil {
		t.Fatalf("empty: expected nil config, got %+v", cfg)
	}

	// budget ladder (MaxTokens is set by caller)
	ladder := map[ReasoningEffort]int64{
		ReasoningEffortLow:    2048,
		ReasoningEffortMedium: 8192,
		ReasoningEffortHigh:   32000,
		ReasoningEffortXHigh:  48000,
		ReasoningEffortMax:    56000,
	}
	for effort, wantBudget := range ladder {
		cfg := thinkingConfigForEffort(effort)
		if cfg == nil || cfg.OfEnabled == nil {
			t.Fatalf("%s: expected enabled thinking config, got %+v", effort, cfg)
		}
		if cfg.OfEnabled.BudgetTokens != wantBudget {
			t.Errorf("%s: BudgetTokens = %d, want %d", effort, cfg.OfEnabled.BudgetTokens, wantBudget)
		}
	}
}
