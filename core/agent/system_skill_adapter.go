package agent

import (
	"context"
	"fmt"

	"goraven/core/iface"

	"github.com/cloudwego/eino/adk/middlewares/skill"
)

type systemSkillBackend struct {
	skills []iface.SkillInfo
}

// newSystemSkillBackend 构建系统技能后端；excludeNames 中的技能不向模型暴露
// （例如文档解析工具关闭时，goraven-doc-parse 技能指向的工具并不存在，应一并摘除）。
func newSystemSkillBackend(provider iface.SystemSkillProvider, excludeNames map[string]bool) (skill.Backend, error) {
	skills, err := provider.SystemSkillList()
	if err != nil {
		return nil, err
	}
	if len(excludeNames) > 0 {
		filtered := make([]iface.SkillInfo, 0, len(skills))
		for _, s := range skills {
			if !excludeNames[s.Name] {
				filtered = append(filtered, s)
			}
		}
		skills = filtered
	}
	return &systemSkillBackend{skills: skills}, nil
}

func (b *systemSkillBackend) List(ctx context.Context) ([]skill.FrontMatter, error) {
	result := make([]skill.FrontMatter, len(b.skills))
	for i, s := range b.skills {
		result[i] = skill.FrontMatter{
			Name:        s.Name,
			Description: s.Description,
		}
	}
	return result, nil
}

func (b *systemSkillBackend) Get(ctx context.Context, name string) (skill.Skill, error) {
	for _, s := range b.skills {
		if s.Name == name {
			return skill.Skill{
				FrontMatter: skill.FrontMatter{
					Name:        s.Name,
					Description: s.Description,
				},
				Content: s.Content,
			}, nil
		}
	}
	return skill.Skill{}, fmt.Errorf("skill %s not found", name)
}
