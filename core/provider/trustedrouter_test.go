package provider

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cloudwego/eino/schema"
)

func newTestTrustedRouterProvider(t *testing.T, handler http.HandlerFunc) *TrustedRouterProvider {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	pv, err := GetProviderByName(TrustedRouterProviderName, ProviderConfig{APIKey: "sk-tr-test"})
	if err != nil {
		t.Fatal(err)
	}
	trustedRouter, ok := pv.(*TrustedRouterProvider)
	if !ok {
		t.Fatalf("GetProviderByName returned %T", pv)
	}
	if trustedRouter.baseURL != "https://api.trustedrouter.com/v1" {
		t.Fatalf("baseURL = %q", trustedRouter.baseURL)
	}
	trustedRouter.baseURL = server.URL + "/v1"
	return trustedRouter
}

func TestTrustedRouterProvider_Models(t *testing.T) {
	var request *http.Request
	pv := newTestTrustedRouterProvider(t, func(w http.ResponseWriter, r *http.Request) {
		request = r
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":[{"id":"deepseek/deepseek-v4-pro","name":"DeepSeek V4 Pro","pricing":{"prompt":null}},{"id":"trustedrouter/auto"}]}`))
	})

	models, err := pv.Models()
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 2 || models[0].ID != "deepseek/deepseek-v4-pro" || models[1].ID != "trustedrouter/auto" {
		t.Fatalf("models = %+v", models)
	}
	if got := request.URL.String(); got != "/v1/models?output_modalities=text&view=compact" {
		t.Errorf("requested %q", got)
	}
	if got := request.Header.Get("Authorization"); got != "" {
		t.Errorf("the model list request carried a key: %q", got)
	}
}

func TestTrustedRouterProvider_CreateModel(t *testing.T) {
	var request *http.Request
	var body map[string]any
	pv := newTestTrustedRouterProvider(t, func(w http.ResponseWriter, r *http.Request) {
		request = r
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"1","object":"chat.completion","model":"deepseek/deepseek-v4-pro","choices":[{"index":0,"message":{"role":"assistant","content":"hello"},"finish_reason":"stop"}]}`))
	})

	chatModel, err := pv.CreateModel("deepseek/deepseek-v4-pro", ReasoningEffortHigh, 128000)
	if err != nil {
		t.Fatal(err)
	}
	reply, err := chatModel.Generate(t.Context(), []*schema.Message{schema.UserMessage("hi")})
	if err != nil {
		t.Fatal(err)
	}
	if reply.Content != "hello" {
		t.Errorf("reply = %q", reply.Content)
	}
	if request.URL.Path != "/v1/chat/completions" {
		t.Errorf("requested %q", request.URL.Path)
	}
	if got := request.Header.Get("Authorization"); got != "Bearer sk-tr-test" {
		t.Errorf("Authorization = %q", got)
	}
	if got := request.Header.Get("X-Title"); got != "GoRaven" {
		t.Errorf("X-Title = %q", got)
	}
	if body["model"] != "deepseek/deepseek-v4-pro" || body["reasoning_effort"] != "high" {
		t.Errorf("body = %v", body)
	}
	if chatModel.Provider() != TrustedRouterProviderName || chatModel.ContextLength() != 128000 {
		t.Errorf("provider = %q, context length = %d", chatModel.Provider(), chatModel.ContextLength())
	}
}
