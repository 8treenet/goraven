package agent

import (
	"context"
	"errors"
	"testing"

	"goraven/backend/repository"
)

func TestIsRetryableModelError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"canceled", context.Canceled, false},
		{"deadline exceeded", context.DeadlineExceeded, false},
		{"openai maximum context length", errors.New("Error code: 400 - This model's maximum context length is 200000 tokens. However, you requested 210000 tokens"), false},
		{"context length exceeded", errors.New("context length exceeded"), false},
		{"openai error code", errors.New("openai: context_length_exceeded"), false},
		{"anthropic prompt too long", errors.New("prompt is too long: 210000 tokens > 200000 maximum"), false},
		{"generic input too long", errors.New("input is too long for this model"), false},
		{"too many tokens", errors.New("too many tokens in request"), false},
		{"rate limited", errors.New("429 Too Many Requests"), true},
		{"connection reset", errors.New("connection reset by peer"), true},
		{"upstream 500", errors.New("500 internal server error"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isRetryableModelError(tt.err); got != tt.want {
				t.Fatalf("isRetryableModelError(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestModelRetryConfig_ContextOverflowIsNotRetried(t *testing.T) {
	main := &MainAgent{BaseAgent: BaseAgent{sysCfg: repository.NewDefaultSystemConfig()}}
	cfg := main.modelRetryConfig()

	if cfg.IsRetryAble(context.Background(), errors.New("This model's maximum context length is 200000 tokens")) {
		t.Fatal("context length errors must not be retried")
	}
	if !cfg.IsRetryAble(context.Background(), errors.New("connection reset by peer")) {
		t.Fatal("transient connection errors should remain retryable")
	}
}
