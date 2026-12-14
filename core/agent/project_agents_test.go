package agent

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"goraven/backend/repository"
	localsandbox "goraven/core/sandbox/local"

	"github.com/cloudwego/eino/adk"
	einotool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

func TestAgentParamProjectDirectory(t *testing.T) {
	tests := []struct {
		name  string
		param AgentParam
		want  string
	}{
		{
			name:  "no project",
			param: AgentParam{userSpace: "/data/users/alice"},
			want:  "",
		},
		{
			name:  "personal project",
			param: AgentParam{userSpace: "/data/users/alice", Project: "demo"},
			want:  filepath.Join("/data/users/alice", "projects", "demo"),
		},
		{
			name:  "team project",
			param: AgentParam{userSpace: "/data/users/alice", Project: "demo", ProjectWorkspace: "/data/team_projects"},
			want:  filepath.Join("/data/team_projects", "demo"),
		},
		{
			name:  "user space unavailable",
			param: AgentParam{Project: "demo"},
			want:  "",
		},
		{
			name:  "invalid project name",
			param: AgentParam{userSpace: "/data/users/alice", Project: "../escape"},
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.param.ProjectDirectory(); got != tt.want {
				t.Fatalf("ProjectDirectory() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRegisterLocalFileSystemInjectsProjectAgentsMD(t *testing.T) {
	ctx := context.Background()
	userSpace := t.TempDir()
	mustMkdirAll(t, filepath.Join(userSpace, "skills"))
	projectDir := filepath.Join(userSpace, "projects", "demo")
	agentsDir := filepath.Join(projectDir, ".agents")
	mustMkdirAll(t, agentsDir)

	const projectRule = "Always run the project test suite before replying."
	if err := os.WriteFile(filepath.Join(agentsDir, "AGENTS.md"), []byte(projectRule), 0o644); err != nil {
		t.Fatalf("write AGENTS.md: %v", err)
	}

	base := newProjectTestBaseAgent(userSpace)
	base.SetProjectDir(projectDir)
	if err := base.RegisterLocalFileSystem(); err != nil {
		t.Fatalf("RegisterLocalFileSystem: %v", err)
	}

	state := &adk.ChatModelAgentState{Messages: []*schema.Message{schema.UserMessage("hello")}}
	for _, handler := range base.conf.Handlers {
		var err error
		if _, state, err = handler.BeforeModelRewriteState(ctx, state, nil); err != nil {
			t.Fatalf("BeforeModelRewriteState: %v", err)
		}
	}

	if len(state.Messages) != 2 {
		t.Fatalf("messages count = %d, want 2 (injected AGENTS.md + user message)", len(state.Messages))
	}
	if !strings.Contains(state.Messages[0].Content, projectRule) {
		t.Fatalf("injected message does not contain AGENTS.md content: %q", state.Messages[0].Content)
	}
	if state.Messages[1].Content != "hello" {
		t.Fatalf("original user message = %q, want hello", state.Messages[1].Content)
	}
}

func TestRegisterLocalFileSystemSkipsProjectAgentsMDWithoutProject(t *testing.T) {
	ctx := context.Background()
	userSpace := t.TempDir()
	mustMkdirAll(t, filepath.Join(userSpace, "skills"))
	mustMkdirAll(t, filepath.Join(userSpace, ".agents"))
	if err := os.WriteFile(filepath.Join(userSpace, ".agents", "AGENTS.md"), []byte("workspace rule"), 0o644); err != nil {
		t.Fatalf("write AGENTS.md: %v", err)
	}

	base := newProjectTestBaseAgent(userSpace)
	if err := base.RegisterLocalFileSystem(); err != nil {
		t.Fatalf("RegisterLocalFileSystem: %v", err)
	}

	state := &adk.ChatModelAgentState{Messages: []*schema.Message{schema.UserMessage("hello")}}
	for _, handler := range base.conf.Handlers {
		var err error
		if _, state, err = handler.BeforeModelRewriteState(ctx, state, nil); err != nil {
			t.Fatalf("BeforeModelRewriteState: %v", err)
		}
	}

	if len(state.Messages) != 1 || strings.Contains(state.Messages[0].Content, "workspace rule") {
		t.Fatalf("project AGENTS.md must not load without a selected project: %+v", state.Messages)
	}
}

func TestProjectAgentsMDMissingFileIsIgnored(t *testing.T) {
	ctx := context.Background()
	workspace := t.TempDir()
	base := newProjectTestBaseAgent(workspace)
	backend, err := base.sandbox.NewBackend()
	if err != nil {
		t.Fatalf("NewBackend: %v", err)
	}
	mw, err := newProjectAgentsMDMiddleware(ctx, backend, filepath.Join(workspace, "projects", "missing"))
	if err != nil {
		t.Fatalf("newProjectAgentsMDMiddleware: %v", err)
	}

	state := &adk.ChatModelAgentState{Messages: []*schema.Message{schema.UserMessage("hello")}}
	if _, state, err = mw.BeforeModelRewriteState(ctx, state, nil); err != nil {
		t.Fatalf("missing AGENTS.md should not fail: %v", err)
	}
	if len(state.Messages) != 1 {
		t.Fatalf("messages count = %d, want 1", len(state.Messages))
	}
}

func TestProjectSkillsAreAvailableWithoutUserSelection(t *testing.T) {
	ctx := context.Background()
	userSpace := t.TempDir()
	writeSkillFile(t, filepath.Join(userSpace, "skills"), "user-demo", "user skill", "user skill content")

	projectDir := filepath.Join(userSpace, "projects", "demo")
	writeSkillFile(t, projectSkillsPath(projectDir), "project-demo", "project skill", "project skill content")

	base := newProjectTestBaseAgent(userSpace)
	base.SetProjectDir(projectDir)
	// 用户技能全未勾选：项目级技能仍应可用
	base.SetSkillAccessor(NewSimpleSkillFilter(nil, func(string) {}))
	if err := base.RegisterLocalFileSystem(); err != nil {
		t.Fatalf("RegisterLocalFileSystem: %v", err)
	}

	runCtx := &adk.ChatModelAgentContext{}
	for _, handler := range base.conf.Handlers {
		var err error
		if _, runCtx, err = handler.BeforeAgent(ctx, runCtx); err != nil {
			t.Fatalf("BeforeAgent: %v", err)
		}
	}

	var skillTool einotool.InvokableTool
	for _, tool := range runCtx.Tools {
		info, err := tool.Info(ctx)
		if err != nil {
			continue
		}
		if info.Name != "skill" {
			continue
		}
		invokable, ok := tool.(einotool.InvokableTool)
		if !ok {
			t.Fatalf("skill tool is %T, want InvokableTool", tool)
		}
		skillTool = invokable
		if !strings.Contains(info.Desc, "project-demo") {
			t.Fatalf("skill tool description should list project skill: %s", info.Desc)
		}
		if strings.Contains(info.Desc, "user-demo") {
			t.Fatalf("skill tool description should not list unselected user skill: %s", info.Desc)
		}
		break
	}
	if skillTool == nil {
		t.Fatal("skill tool not found in middleware tools")
	}

	result, err := skillTool.InvokableRun(ctx, `{"skill":"project-demo"}`)
	if err != nil {
		t.Fatalf("invoke project skill: %v", err)
	}
	if !strings.Contains(result, "project skill content") {
		t.Fatalf("project skill content not loaded: %q", result)
	}
}

func newProjectTestBaseAgent(userSpace string) *BaseAgent {
	sandbox := &localsandbox.LocalSandbox{Workspace: userSpace}
	sysCfg := &repository.SystemConfig{ShellTimeoutMinutes: 1}
	return NewBaseAgent("test_agent", "test", "test", &mockChatModel{response: "ok"}, sysCfg, sandbox)
}

func writeSkillFile(t *testing.T, skillsDir, name, description, content string) {
	t.Helper()
	dir := filepath.Join(skillsDir, name)
	mustMkdirAll(t, dir)
	skill := "---\nname: " + name + "\ndescription: " + description + "\n---\n\n" + content
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(skill), 0o644); err != nil {
		t.Fatalf("write skill %s: %v", name, err)
	}
}

func mustMkdirAll(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", dir, err)
	}
}
