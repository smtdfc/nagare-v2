package rest

type ModelProviderCompatible string

const (
	ModelProviderCompatibleOpenAI ModelProviderCompatible = "openai"
)

type ModelProvider struct {
	ID         string                  `json:"id"`
	Name       string                  `json:"name"`
	BaseURL    string                  `json:"base_url"`
	Compatible ModelProviderCompatible `json:"compatible"`
}

type ModelProviderCreate struct {
	Name       string                  `json:"name"`
	BaseURL    string                  `json:"base_url"`
	Compatible ModelProviderCompatible `json:"compatible"`
	APIKey     string                  `json:"api_key"`
}

// Add model provider
const (
	AddModelProviderEndpoint = "/api/v1/model-providers"
	AddModelProviderMethod   = POST
)

type AddModelProviderRequest struct {
	ModelProvider ModelProviderCreate `json:"model_provider"`
}

type AddModelProviderResponse struct {
	ModelProvider *ModelProvider `json:"model_provider"`
}
