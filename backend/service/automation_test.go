package service

import (
	"testing"

	"goraven/backend/po"
	"goraven/backend/vo"
	"goraven/backend/vo/errs"
	"goraven/core/provider"
)

func TestExtractAnswer(t *testing.T) {
	cases := []struct {
		name       string
		messages   []po.Message
		wantAnswer string
	}{
		{
			name: "常规问答对",
			messages: []po.Message{
				{RoleType: po.RoleTypeUser, Content: "每天早上整理昨日新闻"},
				{RoleType: po.RoleTypeAssistant, Content: "已为你整理完成。"},
			},
			wantAnswer: "已为你整理完成。",
		},
		{
			name: "多条助手消息取最后一条",
			messages: []po.Message{
				{RoleType: po.RoleTypeUser, Content: "问题"},
				{RoleType: po.RoleTypeAssistant, Content: "中间过程"},
				{RoleType: po.RoleTypeAssistant, Content: "最终回复"},
			},
			wantAnswer: "最终回复",
		},
		{
			name: "忽略 summary 等其他角色",
			messages: []po.Message{
				{RoleType: po.RoleTypeSummary, Content: "历史摘要"},
				{RoleType: po.RoleTypeUser, Content: "问题"},
				{RoleType: po.RoleTypeAssistant, Content: "回复"},
			},
			wantAnswer: "回复",
		},
		{
			name:       "空消息列表",
			messages:   []po.Message{},
			wantAnswer: "",
		},
		{
			name: "缺少助手回复",
			messages: []po.Message{
				{RoleType: po.RoleTypeUser, Content: "问题"},
			},
			wantAnswer: "",
		},
		{
			name: "缺少用户问题",
			messages: []po.Message{
				{RoleType: po.RoleTypeAssistant, Content: "回复"},
			},
			wantAnswer: "回复",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			answer := extractAnswer(c.messages)
			if answer != c.wantAnswer {
				t.Errorf("answer = %q, want %q", answer, c.wantAnswer)
			}
		})
	}
}

func TestValidateTaskModelEditable(t *testing.T) {
	cases := []struct {
		name    string
		task    *po.AutomationTask
		wantErr error
	}{
		{
			name:    "未选角色且启用中可修改",
			task:    &po.AutomationTask{PersonaId: 0, Status: po.AutomationStatusEnabled},
			wantErr: nil,
		},
		{
			name:    "未选角色且停用中可修改",
			task:    &po.AutomationTask{PersonaId: 0, Status: po.AutomationStatusDisabled},
			wantErr: nil,
		},
		{
			name:    "已选角色不可修改",
			task:    &po.AutomationTask{PersonaId: 3, Status: po.AutomationStatusEnabled},
			wantErr: errs.ErrAutomationTaskModelLocked,
		},
		{
			name:    "已完成不可修改",
			task:    &po.AutomationTask{PersonaId: 0, Status: po.AutomationStatusDone},
			wantErr: errs.ErrAutomationTaskModelDone,
		},
		{
			name:    "已选角色且已完成时优先返回角色锁定",
			task:    &po.AutomationTask{PersonaId: 3, Status: po.AutomationStatusDone},
			wantErr: errs.ErrAutomationTaskModelLocked,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := validateTaskModelEditable(c.task); err != c.wantErr {
				t.Errorf("err = %v, want %v", err, c.wantErr)
			}
		})
	}
}

func TestFillDisplayFields(t *testing.T) {
	lookups := displayLookups{
		modelNames:   map[int]string{1: "DeepSeek - DeepSeek V3"},
		personaNames: map[int]string{2: "代码审查员"},
		projectNames: map[int]string{3: "raven-team"},
		mcpNames:     map[int]string{1: "网页抓取", 2: "数据库查询"},
		skillNames:   map[int]string{4: "数据分析", 5: "报告模板"},
	}

	t.Run("正常填充", func(t *testing.T) {
		item := vo.AutomationTaskItem{
			AIModelId:         1,
			PersonaId:         2,
			SharedProjectId:   3,
			McpIds:            "[1,2]",
			SkillIds:          "[5,4]",
			SharedProjectName: "",
		}
		fillDisplayFields(&item, lookups)
		if item.AIModelName != "DeepSeek - DeepSeek V3" {
			t.Errorf("AIModelName = %q", item.AIModelName)
		}
		if item.PersonaName != "代码审查员" {
			t.Errorf("PersonaName = %q", item.PersonaName)
		}
		if item.SharedProjectName != "raven-team" {
			t.Errorf("SharedProjectName = %q", item.SharedProjectName)
		}
		if len(item.McpNames) != 2 || item.McpNames[0] != "网页抓取" || item.McpNames[1] != "数据库查询" {
			t.Errorf("McpNames = %v", item.McpNames)
		}
		// 名称顺序跟随 skillIds 的 JSON 顺序，而非 ID 升序
		if len(item.SkillNames) != 2 || item.SkillNames[0] != "报告模板" || item.SkillNames[1] != "数据分析" {
			t.Errorf("SkillNames = %v", item.SkillNames)
		}
	})

	t.Run("ID为零或引用缺失留空", func(t *testing.T) {
		item := vo.AutomationTaskItem{
			AIModelId: 0,
			PersonaId: 99, // 映射中不存在
			McpIds:    "[1,88]",
			SkillIds:  "[]",
		}
		fillDisplayFields(&item, lookups)
		if item.AIModelName != "" || item.PersonaName != "" || item.SharedProjectName != "" {
			t.Errorf("未引用的名称应为空，得到 model=%q persona=%q project=%q", item.AIModelName, item.PersonaName, item.SharedProjectName)
		}
		if len(item.McpNames) != 1 || item.McpNames[0] != "网页抓取" {
			t.Errorf("缺失的 MCP 应跳过，McpNames = %v", item.McpNames)
		}
		if item.SkillNames == nil || len(item.SkillNames) != 0 {
			t.Errorf("空 SkillIds 应得到空切片，得到 %v", item.SkillNames)
		}
	})

	t.Run("非法JSON容错", func(t *testing.T) {
		item := vo.AutomationTaskItem{McpIds: "not-json", SkillIds: ""}
		fillDisplayFields(&item, lookups)
		if len(item.McpNames) != 0 || len(item.SkillNames) != 0 {
			t.Errorf("非法 JSON 应得到空列表，得到 %v / %v", item.McpNames, item.SkillNames)
		}
	})
}

// TestAutomationReasoningEffort 执行档位解析：任务存有合法档位时透传；
// 历史任务的空值/非法值回退 high（功能上线前执行时写死的档位），后台执行不因脏数据失败。
func TestAutomationReasoningEffort(t *testing.T) {
	cases := []struct {
		name   string
		stored string
		want   provider.ReasoningEffort
	}{
		{"空值回退high", "", provider.ReasoningEffortHigh},
		{"空白回退high", "  ", provider.ReasoningEffortHigh},
		{"非法值回退high", "bogus", provider.ReasoningEffortHigh},
		{"已废弃none回退high", "none", provider.ReasoningEffortHigh},
		{"low透传", "low", provider.ReasoningEffortLow},
		{"medium透传", "medium", provider.ReasoningEffortMedium},
		{"high透传", "high", provider.ReasoningEffortHigh},
		{"xhigh透传", "xhigh", provider.ReasoningEffortXHigh},
		{"max透传", "max", provider.ReasoningEffortMax},
		{"带空格归一化", " max ", provider.ReasoningEffortMax},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := automationReasoningEffort(c.stored); got != c.want {
				t.Errorf("automationReasoningEffort(%q) = %q, want %q", c.stored, got, c.want)
			}
		})
	}
}

// TestParseTaskReasoningEffort 运行配置修改入参校验：仅接受五档小写取值，空值与非法值报错。
func TestParseTaskReasoningEffort(t *testing.T) {
	if got, err := parseTaskReasoningEffort("max"); err != nil || got != provider.ReasoningEffortMax {
		t.Errorf("parseTaskReasoningEffort(max) = %q, %v; want max, nil", got, err)
	}
	for _, in := range []string{"", "  ", "bogus", "HIGH"} {
		if _, err := parseTaskReasoningEffort(in); err != errs.ErrAutomationTaskReasoningEffortInvalid {
			t.Errorf("parseTaskReasoningEffort(%q) err = %v, want ErrAutomationTaskReasoningEffortInvalid", in, err)
		}
	}
}

// TestNewItemReasoningEffort 列表条目应带回任务思考强度；未记录的历史任务展示回退 high。
func TestNewItemReasoningEffort(t *testing.T) {
	if item := newItem(&po.AutomationTask{ReasoningEffort: "xhigh"}); item.ReasoningEffort != "xhigh" {
		t.Errorf("stored xhigh item.ReasoningEffort = %q, want %q", item.ReasoningEffort, "xhigh")
	}
	if item := newItem(&po.AutomationTask{}); item.ReasoningEffort != "high" {
		t.Errorf("empty item.ReasoningEffort = %q, want fallback %q", item.ReasoningEffort, "high")
	}
}
