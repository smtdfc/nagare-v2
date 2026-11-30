package rest

// General settings
const (
	GetGeneralSettingsEndpoint    = "/api/v1/settings/general"
	GetGeneralSettingsMethod      = GET
	UpdateGeneralSettingsEndpoint = "/api/v1/settings/general"
	UpdateGeneralSettingsMethod   = PUT
)

type GeneralSetting struct {
	DefaultChatModel         string `json:"default_chat_model"`
	DefaultChatModelProvider string `json:"default_chat_model_provider"`
	MaxOutputToken           *int   `json:"max_output_token"`

	SummaryModel         string `json:"summary_model"`
	SummaryModelProvider string `json:"summary_model_provider"`
}

type GeneralSettingUpdate struct {
	DefaultChatModel         *string `json:"default_chat_model,omitempty"`
	DefaultChatModelProvider *string `json:"default_chat_model_provider,omitempty"`
	MaxOutputToken           *int    `json:"max_output_token,omitempty"`

	SummaryModel         *string `json:"summary_model,omitempty"`
	SummaryModelProvider *string `json:"summary_model_provider,omitempty"`
}

type GetGeneralSettingsResponse struct {
	GeneralSetting *GeneralSetting `json:"general_setting"`
}

type UpdateGeneralSettingsRequest struct {
	GeneralSetting GeneralSettingUpdate `json:"general_setting"`
}

type UpdateGeneralSettingsResponse struct {
	GeneralSetting *GeneralSetting `json:"general_setting"`
}
