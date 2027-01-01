package provider

import (
	"reflect"
	"testing"
)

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

var allFiveEfforts = []ReasoningEffort{
	ReasoningEffortLow, ReasoningEffortMedium, ReasoningEffortHigh, ReasoningEffortXHigh, ReasoningEffortMax,
}

func TestParseReasoningEffortList(t *testing.T) {
	// 空存档 = 历史模型兼容：全五档
	got, err := ParseReasoningEffortList("")
	if err != nil || !reflect.DeepEqual(got, allFiveEfforts) {
		t.Errorf("ParseReasoningEffortList(\"\") = %v, %v; want %v", got, err, allFiveEfforts)
	}
	// 子集按存档顺序返回（容忍空格）
	got, err = ParseReasoningEffortList("low, high, xhigh")
	want := []ReasoningEffort{ReasoningEffortLow, ReasoningEffortHigh, ReasoningEffortXHigh}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ParseReasoningEffortList subset = %v, %v; want %v", got, err, want)
	}
	// 非法档位报错
	if _, err := ParseReasoningEffortList("low,bogus"); err == nil {
		t.Error("ParseReasoningEffortList with bogus: expected error")
	}
}

func TestValidateReasoningEfforts(t *testing.T) {
	// 必须至少一档
	if _, err := ValidateReasoningEfforts(nil); err == nil {
		t.Error("ValidateReasoningEfforts(nil): expected error")
	}
	// 非法档位报错
	if _, err := ValidateReasoningEfforts([]ReasoningEffort{"bogus"}); err == nil {
		t.Error("ValidateReasoningEfforts(bogus): expected error")
	}
	// 去重并按档位梯度排序
	got, err := ValidateReasoningEfforts([]ReasoningEffort{ReasoningEffortMax, ReasoningEffortLow, ReasoningEffortMax})
	want := []ReasoningEffort{ReasoningEffortLow, ReasoningEffortMax}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ValidateReasoningEfforts dedupe/order = %v, %v; want %v", got, err, want)
	}
}

func TestFormatReasoningEfforts(t *testing.T) {
	got := FormatReasoningEfforts([]ReasoningEffort{ReasoningEffortXHigh, ReasoningEffortLow})
	if got != "low,xhigh" {
		t.Errorf("FormatReasoningEfforts = %q, want low,xhigh", got)
	}
	if got := ReasoningEffortStrings([]ReasoningEffort{ReasoningEffortHigh}); !reflect.DeepEqual(got, []string{"high"}) {
		t.Errorf("ReasoningEffortStrings = %v, want [high]", got)
	}
}

func TestResolveModelReasoningEffort(t *testing.T) {
	supported := []ReasoningEffort{ReasoningEffortLow, ReasoningEffortHigh, ReasoningEffortXHigh}
	// 支持的档位透传
	if got := ResolveModelReasoningEffort(ReasoningEffortHigh, supported); got != ReasoningEffortHigh {
		t.Errorf("supported high = %q, want high", got)
	}
	// 不支持的档位回退为空（不下发，上游默认）
	if got := ResolveModelReasoningEffort(ReasoningEffortMedium, supported); got != "" {
		t.Errorf("unsupported medium = %q, want empty", got)
	}
	// 空请求保持为空
	if got := ResolveModelReasoningEffort("", supported); got != "" {
		t.Errorf("empty requested = %q, want empty", got)
	}
}
