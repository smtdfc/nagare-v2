package tool

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/smtdfc/nagare/core/domains"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/tool/base"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeCronJobCreator struct {
	sessionID string
	name      string
	prompt    string
	cronExpr  string
	calls     int
}

func (f *fakeCronJobCreator) Create(_ context.Context, sessionID, name, prompt, cronExpr string) (*domains.CronJob, error) {
	f.calls++
	f.sessionID = sessionID
	f.name = name
	f.prompt = prompt
	f.cronExpr = cronExpr

	return &domains.CronJob{ID: "cronjob-1"}, nil
}

type sessionContext struct {
	context.Context
	sessionID string
}

func (s sessionContext) GetSessionID() string {
	return s.sessionID
}

func TestCreateCronJobTool_Metadata(t *testing.T) {
	tool := NewCreateCronJobTool(&fakeCronJobCreator{})

	assert.Equal(t, CreateCronJobToolName, tool.GetName())
	assert.NotEmpty(t, tool.GetDescription())
	assert.Equal(t, []base.ToolCategory{base.Automation}, tool.GetCategories())

	var schema struct {
		Properties map[string]struct {
			Description string `json:"description"`
		} `json:"properties"`
	}
	require.NoError(t, json.Unmarshal([]byte(tool.GetArgSchema()), &schema))
	assert.Contains(t, schema.Properties, "name")
	assert.Contains(t, schema.Properties, "prompt")
	assert.Contains(t, schema.Properties, "cron_expr")
}

func TestCreateCronJobTool_ExecuteUsesSession(t *testing.T) {
	creator := &fakeCronJobCreator{}
	tool := NewCreateCronJobTool(creator)

	ctx := sessionContext{Context: context.Background(), sessionID: "session-1"}
	raw := `{"name":"Morning","prompt":"Summarize","cron_expr":"0 9 * * *"}`

	out, err := tool.Execute(ctx, raw)
	require.NoError(t, err)
	assert.Contains(t, out, `"cronjob_id":"cronjob-1"`)

	assert.Equal(t, 1, creator.calls)
	assert.Equal(t, "session-1", creator.sessionID)
	assert.Equal(t, "Morning", creator.name)
	assert.Equal(t, "Summarize", creator.prompt)
	assert.Equal(t, "0 9 * * *", creator.cronExpr)
}

func TestCreateCronJobTool_ExecuteWithoutSession(t *testing.T) {
	creator := &fakeCronJobCreator{}
	tool := NewCreateCronJobTool(creator)

	_, err := tool.Execute(context.Background(), `{"name":"Morning","prompt":"Summarize","cron_expr":"0 9 * * *"}`)

	assert.Equal(t, apperrors.ErrCronJobSessionMissing, err)
	assert.Equal(t, 0, creator.calls)
}
