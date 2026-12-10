package agent

import (
	"context"
	"strings"
	"testing"

	"goraven/backend/repository"
	"goraven/core/iface"
)

// TestAddDocParseToolRespectsSystemConfig 验证系统配置开关：
// 启用（或配置缺失）时注入 goraven_doc_parse，禁用时不注入，
// PDF 等文档改由多模态 read_file 直接理解。
func TestAddDocParseToolRespectsSystemConfig(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *repository.SystemConfig
		wantHas bool
	}{
		{name: "enabled", cfg: &repository.SystemConfig{DocParseEnabled: true}, wantHas: true},
		{name: "disabled", cfg: &repository.SystemConfig{DocParseEnabled: false}, wantHas: false},
		{name: "nil config defaults to enabled", cfg: nil, wantHas: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			main := &MainAgent{
				BaseAgent: BaseAgent{sysCfg: tt.cfg},
				param:     AgentParam{userSpace: t.TempDir()},
			}
			if err := main.addDocParseTool(); err != nil {
				t.Fatalf("addDocParseTool: %v", err)
			}
			has := false
			for _, tool := range main.toolList {
				info, err := tool.Info(context.Background())
				if err == nil && info.Name == "goraven_doc_parse" {
					has = true
				}
			}
			if has != tt.wantHas {
				t.Fatalf("goraven_doc_parse injected = %v, want %v", has, tt.wantHas)
			}
		})
	}
}

// TestBaseInstructionPromptDocParseToggle 验证提示词随开关切换：
// 启用时 PDF 按场景优先（扫描件/高精度优先直接看图，精确提取/办公文档
// 走 goraven-doc-parse），不禁止用文件读取工具读 PDF；禁用时 PDF 直接
// 用文件读取工具分页看图，且不再出现 Docling 表述。
func TestBaseInstructionPromptDocParseToggle(t *testing.T) {
	enabled := AgentParam{SysCfg: &repository.SystemConfig{DocParseEnabled: true}}
	disabled := AgentParam{SysCfg: &repository.SystemConfig{DocParseEnabled: false}}

	zhEnabled := buildBaseInstructionPromptZh(enabled, false)
	// 启用时列出工具名并优先 goraven_doc_parse，扫描件/残缺时再用 read_file 看图
	if !strings.Contains(zhEnabled, "goraven_doc_parse") || !strings.Contains(zhEnabled, "read_file") {
		t.Fatal("zh enabled prompt should name goraven_doc_parse and read_file tools")
	}
	if !strings.Contains(zhEnabled, "优先") {
		t.Fatal("zh enabled prompt should give priority guidance instead of a ban")
	}
	if strings.Contains(zhEnabled, "禁止用文件读取工具直接读取") {
		t.Fatal("zh enabled prompt must not ban reading PDFs with file tools")
	}
	if strings.Contains(zhEnabled, "文档解析工具未启用") {
		t.Fatal("zh enabled prompt should not contain disabled instruction")
	}

	zhDisabled := buildBaseInstructionPromptZh(disabled, false)
	// 提示词只给行为指令：模型看不到部署配置，不要出现“未启用”类内部表述
	if strings.Contains(zhDisabled, "未启用") {
		t.Fatal("zh disabled prompt must not mention tool enablement (invisible to the model)")
	}
	if strings.Contains(zhDisabled, "goraven-doc-parse") {
		t.Fatal("zh disabled prompt must not reference unavailable doc-parse skill")
	}
	if !strings.Contains(zhDisabled, "PDF") || !strings.Contains(zhDisabled, "read_file") {
		t.Fatal("zh disabled prompt should direct PDF to read_file tool")
	}
	if !strings.Contains(zhDisabled, "Python") {
		t.Fatal("zh disabled prompt should direct other documents to Python in execution environment")
	}

	enEnabled := buildBaseInstructionPromptEn(enabled, false)
	if !strings.Contains(enEnabled, "goraven_doc_parse") || !strings.Contains(enEnabled, "read_file") {
		t.Fatal("en enabled prompt should name goraven_doc_parse and read_file tools")
	}
	if !strings.Contains(enEnabled, "prefer") {
		t.Fatal("en enabled prompt should give priority guidance instead of a ban")
	}
	if strings.Contains(enEnabled, "never read them directly with file tools") {
		t.Fatal("en enabled prompt must not ban reading PDFs with file tools")
	}

	enDisabled := buildBaseInstructionPromptEn(disabled, false)
	if strings.Contains(enDisabled, "disabled") && strings.Contains(enDisabled, "document parsing tool") {
		t.Fatal("en disabled prompt must not mention tool enablement (invisible to the model)")
	}
	if strings.Contains(enDisabled, "goraven-doc-parse") {
		t.Fatal("en disabled prompt must not reference unavailable doc-parse skill")
	}
	if !strings.Contains(enDisabled, "Python") {
		t.Fatal("en disabled prompt should direct other documents to Python in execution environment")
	}
}

type docParseToggleSkillProvider struct{ skills []iface.SkillInfo }

func (p *docParseToggleSkillProvider) SystemSkillList() ([]iface.SkillInfo, error) {
	return p.skills, nil
}

// TestSystemSkillBackendExcludesDocParseSkill 验证工具关闭时，
// goraven-doc-parse 系统技能一并从技能后端摘除（Get 返回未找到），
// 避免模型被技能文案引导去调用不存在的工具。
func TestSystemSkillBackendExcludesDocParseSkill(t *testing.T) {
	provider := &docParseToggleSkillProvider{skills: []iface.SkillInfo{
		{Name: "goraven-doc-parse", Description: "doc", Content: "doc skill"},
		{Name: "goraven-chart", Description: "chart", Content: "chart skill"},
	}}

	backend, err := newSystemSkillBackend(provider, map[string]bool{"goraven-doc-parse": true})
	if err != nil {
		t.Fatalf("newSystemSkillBackend: %v", err)
	}
	list, err := backend.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, fm := range list {
		if fm.Name == "goraven-doc-parse" {
			t.Fatalf("excluded skill still listed: %+v", fm)
		}
	}
	if _, err := backend.Get(context.Background(), "goraven-doc-parse"); err == nil {
		t.Fatal("Get excluded skill should return error")
	}
	if _, err := backend.Get(context.Background(), "goraven-chart"); err != nil {
		t.Fatalf("Get kept skill: %v", err)
	}
}
