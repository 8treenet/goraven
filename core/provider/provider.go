package provider

import (
	"errors"

	"goraven/core/iface"
)

type ModelInfo struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	OwnedBy string `json:"owned_by"`
}

// ReasoningEffort 思考强度，取值与 OpenAI reasoning_effort 参数一致。
// 各 provider 的 CreateModel 负责把它翻译到自己线格式的对应参数。
type ReasoningEffort string

const (
	ReasoningEffortLow    ReasoningEffort = "low"
	ReasoningEffortMedium ReasoningEffort = "medium"
	ReasoningEffortHigh   ReasoningEffort = "high"
	ReasoningEffortXHigh  ReasoningEffort = "xhigh"
	ReasoningEffortMax    ReasoningEffort = "max"
)

// NormalizeReasoningEffort 校验 API 传入的档位字符串：空值按 medium（内部调用默认档）；
// 只接受 low/medium/high/xhigh/max 五档小写取值，其余报错。
func NormalizeReasoningEffort(s string) (ReasoningEffort, error) {
	switch ReasoningEffort(s) {
	case "":
		return ReasoningEffortMedium, nil
	case ReasoningEffortLow, ReasoningEffortMedium,
		ReasoningEffortHigh, ReasoningEffortXHigh, ReasoningEffortMax:
		return ReasoningEffort(s), nil
	default:
		return "", errors.New("invalid reasoningEffort: " + s)
	}
}

type Provider interface {
	// ProviderInfo 供应商信息
	Name() string // 供应商标识，如 "deepseek", "glm"

	// Models 返回支持的模型列表
	Models() ([]ModelInfo, error)

	// CreateModel 根据模型名称创建 BaseChatModel 实例
	// modelName: 模型名称
	// effort: 思考强度（OpenAI reasoning_effort 取值），由各 provider 翻译到自身线格式
	// contextLen: 上下文长度（tokens）
	CreateModel(modelName string, effort ReasoningEffort, contextLen int) (iface.BaseChatModel, error)

	//设置代理
	SetProxy(url string) error
}

// ProviderConfig 用于创建 Provider 实例的配置
type ProviderConfig struct {
	APIKey      string // API 密钥
	BaseURL     string // 基础 URL (用于 Ollama, OpenAI 兼容等)
	ExtraFields string // 额外字段
}

// GetProviderByName 根据供应商名称获取 Provider 实例
// 支持的名称: deepseek, bailian (qwen), glm, minimax, openrouter, trustedrouter, ollama, openai, claude, gemini, volcano, openai_compatible, claude_compatible
func GetProviderByName(name string, cfg ProviderConfig) (Provider, error) {
	switch name {
	case DeepseekProviderName:
		return NewDeepSeekProvider(cfg.APIKey, cfg.BaseURL), nil
	case QwenProviderName:
		return NewQwenProvider(cfg.APIKey, cfg.BaseURL), nil
	case GLMProviderName:
		return NewGLMProvider(cfg.APIKey, cfg.BaseURL), nil
	case MiniMaxProviderName:
		return NewMiniMaxProvider(cfg.APIKey, cfg.BaseURL), nil
	case OpenrouterProviderName:
		return NewOpenrouterProvider(cfg.APIKey), nil
	case TrustedRouterProviderName:
		return NewTrustedRouterProvider(cfg.APIKey), nil
	case OllamaProviderName:
		return NewOllamaProvider(cfg.BaseURL), nil
	case OpenAIProviderName:
		return NewOpenAIProvider(cfg.APIKey), nil
	case ClaudeProviderName:
		return NewClaudeProvider(cfg.APIKey), nil
	case GeminiProviderName:
		return NewGeminiProvider(cfg.APIKey), nil
	case VolcanoProviderName:
		return NewVolcanoProvider(cfg.APIKey, cfg.BaseURL), nil
	case OpenAICompatibleProviderName:
		return NewOpenAICompatibleProvider(name, cfg.APIKey, cfg.BaseURL, cfg.ExtraFields), nil
	case ClaudeCompatibleProviderName:
		return NewClaudeCompatibleProvider(name, cfg.APIKey, cfg.BaseURL), nil
	default:
		return nil, errors.New("unknown provider name: " + name)
	}
}
