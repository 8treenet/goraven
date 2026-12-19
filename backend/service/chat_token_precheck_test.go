package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"goraven/backend/infra"
	"goraven/backend/po"
	"goraven/backend/repository"
	"goraven/backend/vo"
	"goraven/backend/vo/errs"
	"goraven/core/iface"

	"github.com/8treenet/freedom"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type stubPrecheckChatModel struct {
	iface.ConversationHeaderKeyHolder
	contextLen int
}

func (m *stubPrecheckChatModel) Generate(context.Context, []*schema.Message, ...model.Option) (*schema.Message, error) {
	return schema.AssistantMessage("ok", nil), nil
}

func (m *stubPrecheckChatModel) Stream(context.Context, []*schema.Message, ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	return nil, nil
}

func (m *stubPrecheckChatModel) ModelName() string  { return "stub" }
func (m *stubPrecheckChatModel) Provider() string   { return "stub" }
func (m *stubPrecheckChatModel) ContextLength() int { return m.contextLen }

// newChatPrecheckTestEnv 构造带内存 SQLite 的 ChatService，用于 Token 预检测试。
func newChatPrecheckTestEnv(t *testing.T) (*ChatService, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sql db: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := repository.Merge(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := repository.Seed(db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	unitTest := freedom.NewUnitTest()
	unitTest.InstallDB(func() interface{} { return db })
	unitTest.InstallRedis(func() redis.Cmdable { return infra.NewCacheWrapper(5*time.Minute, 10*time.Minute) })
	unitTest.Run()

	var service *ChatService
	unitTest.FetchService(&service)
	return service, db
}

func createPrecheckModel(t *testing.T, db *gorm.DB, contextLenKB int) *po.AIModel {
	t.Helper()
	m := &po.AIModel{
		ProviderID:          "openai",
		ProviderDisplayName: "OpenAI",
		DisplayName:         "Precheck Test Model",
		ModelName:           "gpt-test",
		APIKey:              "test-key",
		ContextLen:          contextLenKB,
		Status:              1,
	}
	if err := db.Create(m).Error; err != nil {
		t.Fatalf("create model: %v", err)
	}
	return m
}

func seedPrecheckMessages(t *testing.T, db *gorm.DB, sessionId string, msgs ...*po.Message) {
	t.Helper()
	for i, m := range msgs {
		if m.MsgId == "" {
			m.MsgId = fmt.Sprintf("%s-%d", sessionId, i)
		}
		m.SessionId = sessionId
		if m.Timestamp == 0 {
			m.Timestamp = int64(i + 1)
		}
		if err := db.Create(m).Error; err != nil {
			t.Fatalf("create message: %v", err)
		}
	}
}

func createPrecheckSession(t *testing.T, db *gorm.DB, sessionId, userId string, modelId int) *po.Session {
	t.Helper()
	session := &po.Session{
		SessionId: sessionId,
		UserId:    userId,
		Title:     "precheck session",
		AIModelId: modelId,
		Status:    0,
	}
	if err := db.Create(session).Error; err != nil {
		t.Fatalf("create session: %v", err)
	}
	return session
}

// TestStartChatRejectsOversizedContent 回归 issue #74：单条消息本身超过模型上下文时，
// StartChat 必须在会话落库、Runner 启动前直接拒绝，而不是把请求发给 AI API。
func TestStartChatRejectsOversizedContent(t *testing.T) {
	service, db := newChatPrecheckTestEnv(t)
	aiModel := createPrecheckModel(t, db, 100) // 100 * 1024 = 102400 tokens
	content := strings.Repeat("a", 120*1024*4) // ~122880 tokens

	rsp, err := service.StartChat(context.Background(), "user-precheck-oversized", &vo.ChatReq{
		AIModelId: aiModel.AIModelId,
		Content:   content,
	}, nil, nil)
	if !errors.Is(err, errs.ErrContentTooLarge) {
		t.Fatalf("StartChat error = %v, want ErrContentTooLarge", err)
	}
	if rsp != nil {
		t.Fatalf("StartChat response = %+v, want nil", rsp)
	}

	var sessionCount int64
	if err := db.Model(&po.Session{}).Count(&sessionCount).Error; err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if sessionCount != 0 {
		t.Fatalf("session count = %d, want 0 (rejected before SaveSession)", sessionCount)
	}
	var messageCount int64
	if err := db.Model(&po.Message{}).Count(&messageCount).Error; err != nil {
		t.Fatalf("count messages: %v", err)
	}
	if messageCount != 0 {
		t.Fatalf("message count = %d, want 0", messageCount)
	}
}

// TestStartChatRejectsBaseHistoryOverflow 回归 issue #74 的触发场景：
// content 本身未超限，但历史中不可压缩/剪枝的基线消息与本次 content 合计超限。
func TestStartChatRejectsBaseHistoryOverflow(t *testing.T) {
	service, db := newChatPrecheckTestEnv(t)
	aiModel := createPrecheckModel(t, db, 200) // 200 * 1024 = 204800 tokens
	session := createPrecheckSession(t, db, "sess-base-overflow", "user-precheck-history", aiModel.AIModelId)
	// 历史非工具消息约 50K tokens（低于压缩阈值 163840，不会触发压缩）。
	seedPrecheckMessages(t, db, session.SessionId,
		&po.Message{MsgId: "h-user", RoundId: "r1", RoleType: po.RoleTypeUser, Content: strings.Repeat("u", 120*1024)},
		&po.Message{MsgId: "h-assistant", RoundId: "r1", RoleType: po.RoleTypeAssistant, Content: strings.Repeat("a", 80*1024)},
	)

	content := strings.Repeat("c", 180*1024*4) // ≈184320 tokens
	// content 单独 (≈184320) < 204800；加上历史基线 (≈51200) 后超限，应拒绝。
	sid := session.SessionId
	rsp, err := service.StartChat(context.Background(), "user-precheck-history", &vo.ChatReq{
		SessionId: &sid,
		AIModelId: aiModel.AIModelId,
		Content:   content,
	}, nil, nil)
	if !errors.Is(err, errs.ErrContentTooLarge) {
		t.Fatalf("StartChat error = %v, want ErrContentTooLarge", err)
	}
	if rsp != nil {
		t.Fatalf("StartChat response = %+v, want nil", rsp)
	}

	var messageCount int64
	if err := db.Model(&po.Message{}).Where("session_id = ?", session.SessionId).Count(&messageCount).Error; err != nil {
		t.Fatalf("count messages: %v", err)
	}
	if messageCount != 2 {
		t.Fatalf("message count = %d, want 2 (no new message persisted)", messageCount)
	}
}

// TestPrecheckChatTokenBudgetAllowsCompressibleHistory 确认本轮会触发历史压缩时，
// 预检不因历史基数较大而误拒，把压缩机会留给 DoCompress。
func TestPrecheckChatTokenBudgetAllowsCompressibleHistory(t *testing.T) {
	service, db := newChatPrecheckTestEnv(t)
	session := createPrecheckSession(t, db, "sess-compressible", "user-precheck-compress", 1)
	const rounds = 6
	for i := 0; i < rounds; i++ {
		r := fmt.Sprintf("r%d", i)
		// 每轮 2 * 60K ASCII chars ≈ 30K tokens；6 轮 ≈ 180K tokens > 160K 压缩阈值。
		seedPrecheckMessages(t, db, session.SessionId,
			&po.Message{MsgId: fmt.Sprintf("c-u-%d", i), RoundId: r, RoleType: po.RoleTypeUser, Content: strings.Repeat("u", 60*1024)},
			&po.Message{MsgId: fmt.Sprintf("c-a-%d", i), RoundId: r, RoleType: po.RoleTypeAssistant, Content: strings.Repeat("a", 60*1024)},
		)
	}
	flashModel := &stubPrecheckChatModel{contextLen: 200 * 1024}
	sysCfg := &repository.SystemConfig{CompressThresholdPercent: 80, CompressKeepRounds: 4}
	// content ≈ 180K tokens，未超模型上限；历史 + content 超限但会被压缩，预检应放行。
	content := strings.Repeat("c", 180*1024*4)
	if err := service.precheckChatTokenBudget(session, false, content, 200*1024, flashModel, sysCfg, "user-precheck-compress"); err != nil {
		t.Fatalf("precheckChatTokenBudget() = %v, want nil for compressible history", err)
	}

	// 单条消息自身超过上下文上限时，即使历史可压缩也应直接拒绝。
	if err := service.precheckChatTokenBudget(session, false, strings.Repeat("c", 220*1024*4), 200*1024, flashModel, sysCfg, "user-precheck-compress"); !errors.Is(err, errs.ErrContentTooLarge) {
		t.Fatalf("oversized content precheck error = %v, want ErrContentTooLarge", err)
	}
}

// TestPrecheckChatTokenBudgetIgnoresToolRounds 确认剪枝可处理的工具轮次不计入基线，
// 避免历史中的大工具输出导致预检误拒。
func TestPrecheckChatTokenBudgetIgnoresToolRounds(t *testing.T) {
	service, db := newChatPrecheckTestEnv(t)
	session := createPrecheckSession(t, db, "sess-tool-rounds", "user-precheck-tools", 1)
	seedPrecheckMessages(t, db, session.SessionId,
		&po.Message{MsgId: "t-user", RoundId: "r1", RoleType: po.RoleTypeUser, Content: strings.Repeat("u", 40*1024)},
		&po.Message{
			MsgId:    "t-assistant",
			RoundId:  "r1",
			RoleType: po.RoleTypeAssistant,
			Content:  "",
			Tool:     1,
			Ext:      `{"toolCalls":[{"id":"call-1","name":"read_file","arguments":"{}"}]}`,
		},
		&po.Message{
			MsgId:    "t-tool",
			RoundId:  "r1",
			RoleType: po.RoleTypeTool,
			Content:  strings.Repeat("t", 1024*1024), // 约 250K tokens，剪枝可裁剪
			Tool:     1,
			Ext:      `{"toolCallId":"call-1","toolName":"read_file"}`,
		},
	)
	flashModel := &stubPrecheckChatModel{contextLen: 200 * 1024}
	sysCfg := &repository.SystemConfig{CompressThresholdPercent: 80, CompressKeepRounds: 4}
	// 基线 = 用户消息 ~10K tokens；content ~180K tokens；合计 ~190K < 204800。
	// 若把工具轮次（~250K）计入则会误判超限。
	content := strings.Repeat("c", 180*1024*4)
	if err := service.precheckChatTokenBudget(session, false, content, 200*1024, flashModel, sysCfg, "user-precheck-tools"); err != nil {
		t.Fatalf("precheckChatTokenBudget() = %v, want nil when tool rounds are excluded", err)
	}
}
