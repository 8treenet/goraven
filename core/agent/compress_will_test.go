package agent

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"
)

func buildCompressRounds(rounds int) []*schema.Message {
	var history []*schema.Message
	for i := 0; i < rounds; i++ {
		roundId := fmt.Sprintf("r%d", i)
		history = append(history, makeRoundMsgs(roundId, schema.User, []string{strings.Repeat("x", 200)})...)
		history = append(history, makeRoundMsgs(roundId, schema.Assistant, []string{"answer"})...)
	}
	return history
}

func TestCompress_WillCompress(t *testing.T) {
	tests := []struct {
		name       string
		rounds     int
		keepRounds int
		threshold  int
		summary    bool
		want       bool
	}{
		{"empty history", 0, 2, 10, false, false},
		{"below threshold", 5, 2, 1 << 20, false, false},
		{"rounds not more than keep", 2, 2, 10, false, false},
		{"enough rounds to compress", 5, 2, 10, false, true},
		{"existing summary excluded from round count", 3, 2, 10, true, true},
		{"existing summary leaves too few rounds", 2, 2, 10, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			history := buildCompressRounds(tt.rounds)
			if tt.summary {
				history = append([]*schema.Message{makeSummaryMsg("old summary")}, history...)
			}
			c := &Compress{
				chatModel:  &mockChatModel{response: "summary"},
				msgRepo:    &mockMsgRepo{},
				threshold:  tt.threshold,
				keepRounds: tt.keepRounds,
			}
			if got := c.WillCompress(history); got != tt.want {
				t.Fatalf("WillCompress() = %v, want %v", got, tt.want)
			}
			// WillCompress 必须与 DoCompress 的实际行为一致。
			if _, err := c.DoCompress(context.Background(), nil, history); err != nil {
				t.Fatalf("DoCompress() error = %v", err)
			}
			if c.GetResult().Compressed != tt.want {
				t.Fatalf("DoCompress compressed = %v, want %v", c.GetResult().Compressed, tt.want)
			}
		})
	}
}
