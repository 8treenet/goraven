package agent

import (
	"context"
	"fmt"
	"goraven/backend/po"
	"goraven/backend/repository"
	"goraven/core/iface"
	"goraven/core/plugin"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

const (
	toolPhaseStatusLine = "Reading the file next."
	finalAnswerText     = "The file has 42 lines.\nThe answer is: 42."
)

func streamTextChunk(text string) *schema.Message {
	return &schema.Message{Role: schema.Assistant, Content: text}
}

func streamToolCallChunk(index int, id, name, arguments string) *schema.Message {
	return &schema.Message{
		Role: schema.Assistant,
		ToolCalls: []schema.ToolCall{{
			Index: &index,
			ID:    id,
			Type:  "function",
			Function: schema.FunctionCall{
				Name:      name,
				Arguments: arguments,
			},
		}},
	}
}

func streamToolCallWithoutIndexChunk(id, name, arguments string) *schema.Message {
	return &schema.Message{
		Role: schema.Assistant,
		ToolCalls: []schema.ToolCall{{
			ID:   id,
			Type: "function",
			Function: schema.FunctionCall{
				Name:      name,
				Arguments: arguments,
			},
		}},
	}
}

// scriptedRunnerModel replays pre-recorded message streams, one per model call.
type scriptedRunnerModel struct {
	iface.ConversationHeaderKeyHolder
	mu      sync.Mutex
	streams [][]*schema.Message
	calls   int
}

func (m *scriptedRunnerModel) Generate(context.Context, []*schema.Message, ...model.Option) (*schema.Message, error) {
	return nil, fmt.Errorf("Generate must not be called when streaming is enabled")
}

func (m *scriptedRunnerModel) Stream(context.Context, []*schema.Message, ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.calls >= len(m.streams) {
		return nil, fmt.Errorf("unexpected model stream call #%d", m.calls+1)
	}
	chunks := m.streams[m.calls]
	m.calls++
	return schema.StreamReaderFromArray(chunks), nil
}

func (m *scriptedRunnerModel) ModelName() string  { return "scripted-stream-test" }
func (m *scriptedRunnerModel) Provider() string   { return "test" }
func (m *scriptedRunnerModel) ContextLength() int { return 100000 }

type scriptedReadFileParams struct {
	Path string `json:"path" jsonschema_description:"File path to read"`
}

func newScriptedReadFileTool() *scriptedStreamingTool {
	readTool, err := utils.InferTool("read_file", "Read a file and return its contents.", func(_ context.Context, params scriptedReadFileParams) (string, error) {
		if params.Path == "" {
			return "", fmt.Errorf("path is required")
		}
		return "42 lines of file content", nil
	})
	if err != nil {
		panic(err)
	}
	// Wrap it as a streamable tool as well: production tools such as execute
	// stream their output, so the runner also receives streaming role=tool events.
	return &scriptedStreamingTool{InvokableTool: readTool, chunks: []string{"42 lines of file content"}}
}

type scriptedStreamingTool struct {
	tool.InvokableTool
	chunks   []string
	streamed bool
}

func (t *scriptedStreamingTool) StreamableRun(context.Context, string, ...tool.Option) (*schema.StreamReader[string], error) {
	t.streamed = true
	return schema.StreamReaderFromArray(t.chunks), nil
}

type scriptedRunnerRepo struct {
	mu       sync.Mutex
	messages []*po.Message
	done     chan struct{}
}

func (r *scriptedRunnerRepo) SaveChatMessage(_ string, m *po.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *m
	r.messages = append(r.messages, &cp)
	return nil
}

func (r *scriptedRunnerRepo) GetChatMessages(string) ([]*po.Message, error) { return nil, nil }
func (r *scriptedRunnerRepo) AddSessionTokens(string, int, int, int) error  { return nil }
func (r *scriptedRunnerRepo) SetContextTokens(string, int) error            { return nil }
func (r *scriptedRunnerRepo) UpdateSessionStatus(string, int) error         { return nil }
func (r *scriptedRunnerRepo) MarkSessionCompressed(string, []string) error  { return nil }

func newStreamLoopTestRunner() *MainRunner {
	return &MainRunner{
		mainAgent: &MainAgent{
			BaseAgent: BaseAgent{Plugins: &plugin.Plugins{}},
			param: AgentParam{
				Session: &po.Session{SessionId: "session-1", UserId: "user-1"},
			},
		},
		sseChan:     make(chan *SSEEvent, 64),
		fetchStatus: 1,
	}
}

// TestStreamLoopDoesNotFlushToolPhaseContent covers the per-delta guard bug: text
// streamed before the tool-call deltas must not be promoted to the persisted reply,
// while it still has to be streamed live and stored in the intermediate message.
func TestStreamLoopDoesNotFlushToolPhaseContent(t *testing.T) {
	runner := newStreamLoopTestRunner()
	var toolNames []string
	var replyErr string

	// Turn 1: a status line is streamed before the tool call.
	firstTurn := &adk.MessageVariant{
		IsStreaming: true,
		Role:        schema.Assistant,
		MessageStream: schema.StreamReaderFromArray([]*schema.Message{
			streamTextChunk(toolPhaseStatusLine),
			streamToolCallChunk(0, "call-1", "read_file", `{"path":"/tmp/demo.txt"}`),
		}),
	}
	collected, _, _, _, stop := runner.streamLoop(mainAgentName, firstTurn, &toolNames, &replyErr)
	if stop {
		t.Fatal("first turn unexpectedly stopped")
	}
	if got := runner.GetReplyContent(); got != "" {
		t.Fatalf("tool-phase content leaked into persisted reply: %q", got)
	}
	if collected.roleType != po.RoleTypeAssistant || collected.content != toolPhaseStatusLine {
		t.Fatalf("intermediate message = (role=%q content=%q), want assistant content %q", collected.roleType, collected.content, toolPhaseStatusLine)
	}
	if len(collected.toolCallIds) != 1 || collected.toolCallIds[0] != "call-1" {
		t.Fatalf("intermediate tool call ids = %v, want [call-1]", collected.toolCallIds)
	}

	// Turn 2: the final answer arrives without tool calls; its paragraph break must survive.
	secondTurn := &adk.MessageVariant{
		IsStreaming: true,
		Role:        schema.Assistant,
		MessageStream: schema.StreamReaderFromArray([]*schema.Message{
			streamTextChunk("The file has 42 lines.\n"),
			streamTextChunk("The answer is: 42."),
		}),
	}
	if _, _, _, _, stop = runner.streamLoop(mainAgentName, secondTurn, &toolNames, &replyErr); stop {
		t.Fatal("final turn unexpectedly stopped")
	}
	if got := runner.GetReplyContent(); got != finalAnswerText {
		t.Fatalf("persisted reply = %q, want %q", got, finalAnswerText)
	}

	// Live SSE still forwards every content chunk, tool-phase included.
	var liveContent string
	for len(runner.sseChan) > 0 {
		event := <-runner.sseChan
		if event.Type == SSEEventTypeContent {
			liveContent += event.Content
		}
	}
	if want := toolPhaseStatusLine + finalAnswerText; liveContent != want {
		t.Fatalf("live content events = %q, want %q", liveContent, want)
	}
}

// TestStreamLoopDoesNotFlushToolPhaseContentWithoutCallIndex covers providers such
// as Gemini and Ollama that stream tool calls without a call index: the turn is
// still a tool-call turn, so its content must not be promoted to the reply.
func TestStreamLoopDoesNotFlushToolPhaseContentWithoutCallIndex(t *testing.T) {
	runner := newStreamLoopTestRunner()
	var toolNames []string
	var replyErr string
	turn := &adk.MessageVariant{
		IsStreaming: true,
		Role:        schema.Assistant,
		MessageStream: schema.StreamReaderFromArray([]*schema.Message{
			streamTextChunk(toolPhaseStatusLine),
			streamToolCallWithoutIndexChunk("call-1", "read_file", `{"path":"/tmp/demo.txt"}`),
		}),
	}
	if _, _, _, _, stop := runner.streamLoop(mainAgentName, turn, &toolNames, &replyErr); stop {
		t.Fatal("turn unexpectedly stopped")
	}
	if got := runner.GetReplyContent(); got != "" {
		t.Fatalf("tool-phase content leaked into persisted reply without call index: %q", got)
	}
}

// TestStreamLoopDoesNotFlushToolResultContent makes sure a streamed tool result
// (role=tool, as produced by streaming tools such as execute) is kept in its own
// intermediate message and never appended to the final assistant reply.
func TestStreamLoopDoesNotFlushToolResultContent(t *testing.T) {
	runner := newStreamLoopTestRunner()
	var toolNames []string
	var replyErr string
	toolTurn := &adk.MessageVariant{
		IsStreaming: true,
		Role:        schema.Tool,
		MessageStream: schema.StreamReaderFromArray([]*schema.Message{
			schema.ToolMessage("42 lines of file content", "call-1", schema.WithToolName("read_file")),
		}),
	}
	collected, _, _, _, stop := runner.streamLoop(mainAgentName, toolTurn, &toolNames, &replyErr)
	if stop {
		t.Fatal("tool result turn unexpectedly stopped")
	}
	if got := runner.GetReplyContent(); got != "" {
		t.Fatalf("tool result content leaked into persisted reply: %q", got)
	}
	if collected.roleType != po.RoleTypeTool || collected.content != "42 lines of file content" {
		t.Fatalf("collected tool message = (role=%q content=%q), want tool message", collected.roleType, collected.content)
	}
}

// TestStreamRunnerFinalReplyExcludesToolPhaseContent reproduces #57 end to end: the
// model narrates before calling a tool and then answers. The persisted final assistant
// message must contain only the final answer, while the tool phase stays in the
// intermediate message.
func TestStreamRunnerFinalReplyExcludesToolPhaseContent(t *testing.T) {
	repo := &scriptedRunnerRepo{done: make(chan struct{})}
	readTool := newScriptedReadFileTool()
	scriptedModel := &scriptedRunnerModel{
		streams: [][]*schema.Message{
			{
				streamTextChunk(toolPhaseStatusLine),
				streamToolCallChunk(0, "call-1", "read_file", `{"path":"/tmp/demo.txt"}`),
			},
			{
				streamTextChunk("The file has 42 lines.\n"),
				streamTextChunk("The answer is: 42."),
			},
		},
	}
	chatAgent, err := adk.NewChatModelAgent(context.Background(), &adk.ChatModelAgentConfig{
		Name:  mainAgentName,
		Model: scriptedModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{Tools: []tool.BaseTool{readTool}},
		},
	})
	if err != nil {
		t.Fatalf("create chat model agent: %v", err)
	}
	sysCfg := repository.NewDefaultSystemConfig()
	main := &MainAgent{
		BaseAgent: BaseAgent{
			Plugins: &plugin.Plugins{},
			sysCfg:  sysCfg,
		},
		msgRepo: repo,
		param: AgentParam{
			Session:   &po.Session{SessionId: "session-1", UserId: "user-1"},
			MsgRepo:   repo,
			ChatModel: scriptedModel,
			SysCfg:    sysCfg,
		},
	}
	runner := newMainRunner(main, chatAgent, true)
	var complete *RunnerCompleteEvent
	runner.OnComplete(func(event *RunnerCompleteEvent) {
		complete = event
		close(repo.done)
	})
	if err := runner.Query(context.Background(), "How many lines are in /tmp/demo.txt?", nil); err != nil {
		t.Fatalf("query: %v", err)
	}
	select {
	case <-repo.done:
	case <-time.After(5 * time.Second):
		t.Fatal("runner did not complete")
	}

	repo.mu.Lock()
	msgs := append([]*po.Message(nil), repo.messages...)
	repo.mu.Unlock()

	var finalReply, intermediateAssistant, intermediateTool *po.Message
	for _, m := range msgs {
		switch {
		case m.RoleType == po.RoleTypeAssistant && m.Tool == 0:
			finalReply = m
		case m.RoleType == po.RoleTypeAssistant && m.Tool == 1:
			intermediateAssistant = m
		case m.RoleType == po.RoleTypeTool:
			intermediateTool = m
		}
	}
	if finalReply == nil {
		t.Fatalf("final assistant message was not saved; messages: %s", dumpScriptedMessages(msgs))
	}
	if finalReply.Content != finalAnswerText {
		t.Fatalf("final assistant content = %q, want %q", finalReply.Content, finalAnswerText)
	}
	if complete == nil || complete.Reply != finalAnswerText {
		t.Fatalf("RunnerCompleteEvent.Reply = %+v, want %q", complete, finalAnswerText)
	}
	if intermediateAssistant == nil {
		t.Fatalf("intermediate assistant message was not saved; messages: %s", dumpScriptedMessages(msgs))
	}
	if intermediateAssistant.Content != toolPhaseStatusLine {
		t.Fatalf("intermediate assistant content = %q, want %q", intermediateAssistant.Content, toolPhaseStatusLine)
	}
	if !strings.Contains(intermediateAssistant.Ext, "call-1") {
		t.Fatalf("intermediate assistant ext missing tool call: %q", intermediateAssistant.Ext)
	}
	if intermediateTool == nil || intermediateTool.Content != "42 lines of file content" {
		t.Fatalf("tool result message = %+v, want content %q", intermediateTool, "42 lines of file content")
	}
	if !readTool.streamed {
		t.Fatal("expected the streamable tool path to be used so tool results arrive as role=tool streams")
	}
}

func dumpScriptedMessages(msgs []*po.Message) string {
	var b strings.Builder
	for _, m := range msgs {
		fmt.Fprintf(&b, "\n  role=%s tool=%d content=%q", m.RoleType, m.Tool, m.Content)
	}
	return b.String()
}
