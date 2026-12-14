package agent

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/8treenet/freedom"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/filesystem"
	"github.com/cloudwego/eino/adk/middlewares/agentsmd"
)

const (
	projectMetaDirName   = ".agents"
	projectAgentsMDName  = "AGENTS.md"
	projectSkillsDirName = "skills"
)

// projectAgentsMDPath 返回项目级 AGENTS.md 的路径。
func projectAgentsMDPath(projectDir string) string {
	return filepath.Join(projectDir, projectMetaDirName, projectAgentsMDName)
}

// projectSkillsPath 返回项目级技能目录的路径。
func projectSkillsPath(projectDir string) string {
	return filepath.Join(projectDir, projectMetaDirName, projectSkillsDirName)
}

// hasProjectAgentsMD 判断项目是否提供了 .agents/AGENTS.md。
func hasProjectAgentsMD(projectDir string) bool {
	info, err := os.Stat(projectAgentsMDPath(projectDir))
	return err == nil && !info.IsDir()
}

// hasProjectSkillsDir 判断项目是否提供了 .agents/skills 目录。
func hasProjectSkillsDir(projectDir string) bool {
	info, err := os.Stat(projectSkillsPath(projectDir))
	return err == nil && info.IsDir()
}

// newProjectAgentsMDMiddleware 创建注入项目 .agents/AGENTS.md 的中间件。
// 使用 Eino agentsmd 中间件：内容按 @import 规则加载，并以临时上下文注入模型输入，
// 不写入会话历史，因此不会被上下文压缩吞掉。
func newProjectAgentsMDMiddleware(ctx context.Context, backend filesystem.Backend, projectDir string) (adk.ChatModelAgentMiddleware, error) {
	return agentsmd.New(ctx, &agentsmd.Config{
		Backend:       &projectAgentsMDBackend{backend: backend},
		AgentsMDFiles: []string{projectAgentsMDPath(projectDir)},
		OnLoadWarning: func(filePath string, err error) {
			freedom.Logger().Debugf("project agents.md %s: %v", filePath, err)
		},
	})
}

// projectAgentsMDBackend 适配文件系统后端给 agentsmd 使用。
// Eino 本地后端对不存在文件返回普通错误而不是 os.ErrNotExist，
// 这里补齐约定，使缺少 .agents/AGENTS.md 时按“跳过”处理而不是中断对话。
type projectAgentsMDBackend struct {
	backend filesystem.Backend
}

func (b *projectAgentsMDBackend) Read(ctx context.Context, req *filesystem.ReadRequest) (*filesystem.FileContent, error) {
	content, err := b.backend.Read(ctx, req)
	if err == nil {
		return content, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		if _, statErr := os.Stat(req.FilePath); errors.Is(statErr, os.ErrNotExist) {
			return nil, os.ErrNotExist
		}
	}
	return nil, err
}
