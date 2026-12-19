package util

import (
	"strings"
	"testing"
)

func TestEstimateTokens(t *testing.T) {
	tests := []struct {
		name string
		text string
		want int
	}{
		{"empty", "", 0},
		{"short ascii", "ab", 1},
		{"ascii word", "hello", 2},
		{"ascii sentence", "hello world", 3},
		{"chinese", "你好世界", 6},
		{"long ascii", strings.Repeat("a", 1000), 250},
		{"long chinese", strings.Repeat("你", 1000), 1500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EstimateTokens(tt.text); got != tt.want {
				t.Fatalf("EstimateTokens(%q) = %d, want %d", tt.text, got, tt.want)
			}
		})
	}
}
