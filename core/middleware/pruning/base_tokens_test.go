package pruning

import (
	"context"
	"strings"
	"testing"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEstimateBaseTokens_IgnoresToolRounds(t *testing.T) {
	base := []adk.Message{
		schema.SystemMessage("system prompt"),
		schema.UserMessage("history question"),
		schema.AssistantMessage("plain answer", nil),
	}
	round := []adk.Message{
		schema.AssistantMessage("", []schema.ToolCall{{
			ID: "call-1",
			Function: schema.FunctionCall{
				Name:      "read_file",
				Arguments: `{"path":"a.txt"}`,
			},
		}}),
		schema.ToolMessage(strings.Repeat("tool output ", 200), "call-1", schema.WithToolName("read_file")),
	}

	want, err := defaultTokenCounter(context.Background(), base, nil)
	require.NoError(t, err)
	got := EstimateBaseTokens(append(append([]adk.Message{}, base...), round...))
	assert.Equal(t, want, got, "tool call rounds must not count toward the prunable base")

	assert.Equal(t, int64(0), EstimateBaseTokens(round), "a history with only tool rounds has no base tokens")
}
