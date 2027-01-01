package provider

import (
	"errors"
	"sort"
	"strings"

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

var allReasoningEfforts = []ReasoningEffort{
	ReasoningEffortLow, ReasoningEffortMedium, ReasoningEffortHigh, ReasoningEffortXHigh, ReasoningEffortMax,
}

// AllReasoningEfforts 返回五档的梯度顺序全集（副本）。
func AllReasoningEfforts() []ReasoningEffort {
	out := make([]ReasoningEffort, len(allReasoningEfforts))
	copy(out, allReasoningEfforts)
	return out
}

func reasoningEffortOrder(e ReasoningEffort) int {
	for i, v := range allReasoningEfforts {
		if e == v {
			return i
		}
	}
	return len(allReasoningEfforts)
}

// canonicalReasoningEfforts 去重并按梯度顺序排序；非法档位被剔除。
func canonicalReasoningEfforts(list []ReasoningEffort) []ReasoningEffort {
	seen := map[ReasoningEffort]bool{}
	out := []ReasoningEffort{}
	for _, e := range list {
		if reasoningEffortOrder(e) >= len(allReasoningEfforts) || seen[e] {
			continue
		}
		seen[e] = true
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return reasoningEffortOrder(out[i]) < reasoningEffortOrder(out[j]) })
	return out
}

// ParseReasoningEffortList 解析模型存档的档位列表（逗号分隔，如 "low,high,xhigh"）：
// 空存档表示历史模型未配置，按全五档兼容；任一档位非法则报错。
func ParseReasoningEffortList(s string) ([]ReasoningEffort, error) {
	if strings.TrimSpace(s) == "" {
		return AllReasoningEfforts(), nil
	}
	parts := strings.Split(s, ",")
	list := make([]ReasoningEffort, 0, len(parts))
	for _, p := range parts {
		e := ReasoningEffort(strings.TrimSpace(p))
		if reasoningEffortOrder(e) >= len(allReasoningEfforts) {
			return nil, errors.New("invalid reasoningEffort in list: " + p)
		}
		list = append(list, e)
	}
	return canonicalReasoningEfforts(list), nil
}

// ValidateReasoningEfforts 校验管理端提交的档位列表：必须至少一档且全合法，
// 返回去重并按梯度排序后的列表。
func ValidateReasoningEfforts(list []ReasoningEffort) ([]ReasoningEffort, error) {
	if len(list) == 0 {
		return nil, errors.New("reasoningEfforts must contain at least one tier")
	}
	for _, e := range list {
		if reasoningEffortOrder(e) >= len(allReasoningEfforts) {
			return nil, errors.New("invalid reasoningEffort: " + string(e))
		}
	}
	return canonicalReasoningEfforts(list), nil
}

// FormatReasoningEfforts 将档位列表存档为逗号分隔字符串（梯度顺序）。
func FormatReasoningEfforts(list []ReasoningEffort) string {
	strs := ReasoningEffortStrings(canonicalReasoningEfforts(list))
	return strings.Join(strs, ",")
}

// ReasoningEffortStrings 将档位列表转为前端字符串列表。
func ReasoningEffortStrings(list []ReasoningEffort) []string {
	out := make([]string, 0, len(list))
	for _, e := range list {
		out = append(out, string(e))
	}
	return out
}

// ResolveModelReasoningEffort 按模型允许档位解析请求档位：
// 空请求保持为空（不下发）；不在允许范围内回退为空（不下发，由上游默认）。
func ResolveModelReasoningEffort(requested ReasoningEffort, supported []ReasoningEffort) ReasoningEffort {
	if requested == "" || len(supported) == 0 {
		return requested
	}
	for _, e := range supported {
		if e == requested {
			return requested
		}
	}
	return ""
}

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
// 支持的名称: deepseek, bailian (qwen), glm, minimax, openrouter, ollama, openai, claude, gemini, volcano, openai_compatible, claude_compatible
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
