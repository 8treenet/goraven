package middleware

import (
	"context"
	"fmt"
	"testing"

	"goraven/core/iface"

	"github.com/cloudwego/eino/adk/middlewares/skill"
)

type stubSkillBackend struct {
	skills   []skill.FrontMatter
	contents map[string]string
}

func (b *stubSkillBackend) List(context.Context) ([]skill.FrontMatter, error) {
	return b.skills, nil
}

func (b *stubSkillBackend) Get(_ context.Context, name string) (skill.Skill, error) {
	for _, fm := range b.skills {
		if fm.Name == name {
			return skill.Skill{FrontMatter: fm, Content: b.contents[name]}, nil
		}
	}
	return skill.Skill{}, fmt.Errorf("skill %s not found", name)
}

type stubSkillAccessor struct {
	selected map[string]bool
	invoked  []string
}

var _ iface.SkillAccessor = (*stubSkillAccessor)(nil)

func (a *stubSkillAccessor) IsSkillSelected(name string) bool {
	return a.selected[name]
}

func (a *stubSkillAccessor) AddToolDailyStats(name string) {
	a.invoked = append(a.invoked, name)
}

func TestCombinedBackendPrecedenceProjectUserSystem(t *testing.T) {
	ctx := context.Background()

	projectBackend := &stubSkillBackend{
		skills: []skill.FrontMatter{
			{Name: "project-only", Description: "project"},
			{Name: "shared", Description: "project-shared"},
		},
		contents: map[string]string{"shared": "project content"},
	}
	userBackend := &stubSkillBackend{
		skills: []skill.FrontMatter{
			{Name: "user-only", Description: "user"},
			{Name: "precedence", Description: "user-precedence"},
			{Name: "shared", Description: "user-shared"},
			{Name: "user-hidden", Description: "user-hidden"},
		},
		contents: map[string]string{
			"precedence": "user content",
			"shared":     "user content",
		},
	}
	systemBackend := &stubSkillBackend{
		skills: []skill.FrontMatter{
			{Name: "system-only", Description: "system"},
			{Name: "precedence", Description: "system-precedence"},
			{Name: "shared", Description: "system-shared"},
		},
		contents: map[string]string{
			"system-only": "system content",
			"precedence":  "system content",
			"shared":      "system content",
		},
	}

	accessor := &stubSkillAccessor{selected: map[string]bool{
		"user-only":  true,
		"precedence": true,
		"shared":     true,
	}}
	backend := NewCombinedBackend(userBackend, projectBackend, systemBackend, accessor)

	matters, err := backend.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	wantNames := []string{"project-only", "shared", "user-only", "precedence", "system-only"}
	if len(matters) != len(wantNames) {
		t.Fatalf("List returned %d skills, want %d: %+v", len(matters), len(wantNames), matters)
	}
	for i, want := range wantNames {
		if matters[i].Name != want {
			t.Fatalf("List[%d].Name = %q, want %q (order: project > user > system)", i, matters[i].Name, want)
		}
	}
	if matters[1].Description != "project-shared" {
		t.Fatalf("shared skill description = %q, want project skill", matters[1].Description)
	}

	tests := []struct {
		name string
		want string
	}{
		{name: "shared", want: "project content"},
		{name: "precedence", want: "user content"},
		{name: "system-only", want: "system content"},
	}
	for _, tt := range tests {
		s, err := backend.Get(ctx, tt.name)
		if err != nil {
			t.Fatalf("Get(%q): %v", tt.name, err)
		}
		if s.Content != tt.want {
			t.Fatalf("Get(%q).Content = %q, want %q", tt.name, s.Content, tt.want)
		}
	}
}
