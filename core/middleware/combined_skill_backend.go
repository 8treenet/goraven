package middleware

import (
	"context"
	"fmt"

	"goraven/core/iface"

	"github.com/cloudwego/eino/adk/filesystem"
	"github.com/cloudwego/eino/adk/middlewares/skill"
)

type SkillBackendConfig struct {
	Backend filesystem.Backend
	BaseDir string
}

type CombinedBackend struct {
	userBackend    skill.Backend
	projectBackend skill.Backend
	sysBackend     skill.Backend
	skillAccessor  iface.SkillAccessor
}

func NewCombinedBackend(userBackend, projectBackend, sysBackend skill.Backend, filter iface.SkillAccessor) *CombinedBackend {
	return &CombinedBackend{
		userBackend:    userBackend,
		projectBackend: projectBackend,
		sysBackend:     sysBackend,
		skillAccessor:  filter,
	}
}

func newSkillBackendFromFilesystem(ctx context.Context, cfg *SkillBackendConfig, kind string) (skill.Backend, error) {
	if cfg == nil {
		return nil, nil
	}
	b, err := skill.NewBackendFromFilesystem(ctx, &skill.BackendFromFilesystemConfig{
		Backend: cfg.Backend,
		BaseDir: cfg.BaseDir,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create %s skill backend: %w", kind, err)
	}
	return b, nil
}

func NewCombinedSkillBackend(ctx context.Context, userCfg, projectCfg, systemCfg *SkillBackendConfig, accessor iface.SkillAccessor) (skill.Backend, error) {
	userBackend, err := newSkillBackendFromFilesystem(ctx, userCfg, "user")
	if err != nil {
		return nil, err
	}
	projectBackend, err := newSkillBackendFromFilesystem(ctx, projectCfg, "project")
	if err != nil {
		return nil, err
	}
	sysBackend, err := newSkillBackendFromFilesystem(ctx, systemCfg, "system")
	if err != nil {
		return nil, err
	}

	return NewCombinedBackend(userBackend, projectBackend, sysBackend, accessor), nil
}

func NewCombinedSkillBackendWithSystemBackend(ctx context.Context, userCfg, projectCfg *SkillBackendConfig, systemBackend skill.Backend, accessor iface.SkillAccessor) (skill.Backend, error) {
	userBackend, err := newSkillBackendFromFilesystem(ctx, userCfg, "user")
	if err != nil {
		return nil, err
	}
	projectBackend, err := newSkillBackendFromFilesystem(ctx, projectCfg, "project")
	if err != nil {
		return nil, err
	}

	return NewCombinedBackend(userBackend, projectBackend, systemBackend, accessor), nil
}

func (cb *CombinedBackend) List(ctx context.Context) ([]skill.FrontMatter, error) {
	var result []skill.FrontMatter
	seen := make(map[string]struct{})
	appendUnique := func(skills []skill.FrontMatter) {
		for _, s := range skills {
			if _, ok := seen[s.Name]; ok {
				continue
			}
			seen[s.Name] = struct{}{}
			result = append(result, s)
		}
	}

	// 列表顺序即优先级：项目技能 > 个人技能 > 系统技能
	if cb.projectBackend != nil {
		projectSkills, err := cb.projectBackend.List(ctx)
		if err != nil {
			return nil, err
		}
		appendUnique(projectSkills)
	}

	if cb.userBackend != nil {
		userSkills, err := cb.userBackend.List(ctx)
		if err != nil {
			return nil, err
		}
		selectedCount := 0
		for _, s := range userSkills {
			if cb.skillAccessor != nil && !cb.skillAccessor.IsSkillSelected(s.Name) {
				//如果设置了skillFilter，并且未勾选
				continue
			}
			if _, ok := seen[s.Name]; ok {
				continue
			}
			if selectedCount >= 60 {
				break
			}
			seen[s.Name] = struct{}{}
			result = append(result, s)
			selectedCount++
		}
	}

	if cb.sysBackend != nil {
		sysSkills, err := cb.sysBackend.List(ctx)
		if err != nil {
			return nil, err
		}
		appendUnique(sysSkills)
	}
	return result, nil
}

func (cb *CombinedBackend) Get(ctx context.Context, name string) (skill.Skill, error) {
	if cb.skillAccessor != nil {
		cb.skillAccessor.AddToolDailyStats(name)
	}

	// 查找优先级：项目技能 > 个人技能 > 系统技能
	backends := []skill.Backend{cb.projectBackend, cb.userBackend, cb.sysBackend}
	for _, backend := range backends {
		if backend == nil {
			continue
		}
		s, err := backend.Get(ctx, name)
		if err == nil {
			return s, nil
		}
	}
	return skill.Skill{}, fmt.Errorf("skill %s not found", name)
}
