package rest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGeneralSettingJSON(t *testing.T) {
	maxTokens := 4096
	setting := &GeneralSetting{
		DefaultChatModel:         "gpt-4.1",
		DefaultChatModelProvider: "provider-1",
		MaxOutputToken:           &maxTokens,
		SummaryModel:             "gpt-4o-mini",
		SummaryModelProvider:     "provider-2",
	}

	payload, err := json.Marshal(setting)
	require.NoError(t, err)
	assert.JSONEq(t, `{"default_chat_model":"gpt-4.1","default_chat_model_provider":"provider-1","max_output_token":4096,"summary_model":"gpt-4o-mini","summary_model_provider":"provider-2"}`, string(payload))
}

func TestGeneralSettingUpdateJSON_OmitsUnchangedFields(t *testing.T) {
	model := "gpt-4.1"
	payload, err := json.Marshal(&UpdateGeneralSettingsRequest{
		GeneralSetting: GeneralSettingUpdate{DefaultChatModel: &model},
	})
	require.NoError(t, err)
	assert.JSONEq(t, `{"general_setting":{"default_chat_model":"gpt-4.1"}}`, string(payload))
}

func TestGeneralSettingsEndpointConstants(t *testing.T) {
	assert.Equal(t, "/api/v1/settings/general", GetGeneralSettingsEndpoint)
	assert.Equal(t, GET, GetGeneralSettingsMethod)
	assert.Equal(t, "/api/v1/settings/general", UpdateGeneralSettingsEndpoint)
	assert.Equal(t, PUT, UpdateGeneralSettingsMethod)
}
