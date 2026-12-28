package provider

import (
	"context"
	"goraven/core/iface"
	"goraven/util"
	"net/url"

	"github.com/8treenet/freedom/infra/requests"
	"github.com/cloudwego/eino-ext/components/model/openai"
)

const TrustedRouterProviderName = "trustedrouter"

const trustedRouterBaseURL = "https://api.trustedrouter.com/v1"

func NewTrustedRouterProvider(apiKey string) *TrustedRouterProvider {
	return &TrustedRouterProvider{
		APIKey:  apiKey,
		baseURL: trustedRouterBaseURL,
	}
}

type TrustedRouterProvider struct {
	APIKey   string
	baseURL  string
	proxyURL string
}

// CreateModel
func (provider *TrustedRouterProvider) CreateModel(modelName string, effort ReasoningEffort, contextLen int) (iface.BaseChatModel, error) {
	httpclient := util.GetGoRavenHTTPClient()
	if provider.proxyURL != "" {
		httpclient = util.GetProxyHTTPClient(provider.proxyURL)
	}
	config := &openai.ChatModelConfig{
		APIKey:     provider.APIKey,
		Model:      modelName,
		BaseURL:    provider.baseURL,
		HTTPClient: httpclient,
	}

	if effort != "" {
		config.ReasoningEffort = openai.ReasoningEffortLevel(effort)
	}

	chatModel, err := openai.NewChatModel(context.Background(), config)
	if err != nil {
		return nil, err
	}

	return &TrustedRouterModel{
		ChatModel:  *chatModel,
		modelName:  modelName,
		contextLen: contextLen,
	}, nil
}

// Name
func (provider *TrustedRouterProvider) Name() string {
	return TrustedRouterProviderName
}

// Models returns the text models from the TrustedRouter API. The list is public, so the API key is not sent.
func (provider *TrustedRouterProvider) Models() ([]ModelInfo, error) {
	var body struct {
		Data []ModelInfo `json:"data"`
	}
	err := requests.NewHTTPRequest(provider.baseURL + "/models?output_modalities=text&view=compact").Get().ToJSON(&body).Error
	if err != nil {
		return nil, err
	}
	return body.Data, nil
}

func (provider *TrustedRouterProvider) SetProxy(addr string) error {
	_, err := url.Parse(addr)
	provider.proxyURL = addr
	return err
}

type TrustedRouterModel struct {
	openai.ChatModel
	iface.ConversationHeaderKeyHolder
	modelName  string
	contextLen int
}

func (m *TrustedRouterModel) ModelName() string {
	return m.modelName
}

func (m *TrustedRouterModel) Provider() string {
	return TrustedRouterProviderName
}

func (m *TrustedRouterModel) ContextLength() int {
	return m.contextLen
}
