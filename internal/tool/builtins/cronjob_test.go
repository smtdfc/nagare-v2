package builtins_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/smtdfc/nagare/core/cronjob"
	"github.com/smtdfc/nagare/core/datastore/database"
	"github.com/smtdfc/nagare/core/datastore/database/repositories"
	"github.com/smtdfc/nagare/core/datastore/filesystem"
	"github.com/smtdfc/nagare/core/domains"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/execution"
	"github.com/smtdfc/nagare/core/queues"
	"github.com/smtdfc/nagare/core/tool/base"
	"github.com/smtdfc/nagare/core/tool/builtins"
	"github.com/smtdfc/nagare/pkgs/logger"
	"github.com/smtdfc/nagare/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCronJobToolTestEnv(t *testing.T) (*cronjob.Manager, *cronjob.Notifier, queues.ConversationMessageQueue, *domains.Session) {
	t.Helper()

	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "main.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	ctx := context.Background()
	session := &domains.Session{Title: "Chat", Type: domains.UserSession}
	require.NoError(t, repositories.NewSessionRepository(db).Create(ctx, session))

	queue := queues.NewConversationMessageQueue()
	t.Cleanup(queue.Close)
	manager := cronjob.NewCronJobManager(logger.NewLogger(), repositories.NewCronJobRepository(db))
	notifier := cronjob.NewCronJobNotifier(
		logger.NewLogger(),
		repositories.NewMessageRepository(db),
		queue,
	)
	return manager, notifier, queue, session
}

func TestCreateCronJobTool_Metadata(t *testing.T) {
	assert.Equal(t, builtins.CreateCronJobToolName, builtins.CreateCronjobTool.GetName())
	assert.NotEmpty(t, builtins.CreateCronjobTool.GetDescription())
	assert.Equal(t, []base.ToolCategory{base.Automation}, builtins.CreateCronjobTool.GetCategories())

	var schema struct {
		Properties map[string]struct {
			Description string `json:"description"`
		} `json:"properties"`
	}
	require.NoError(t, json.Unmarshal([]byte(builtins.CreateCronjobTool.GetArgSchema()), &schema))
	assert.Contains(t, schema.Properties, "name")
	assert.Contains(t, schema.Properties, "prompt")
	assert.Contains(t, schema.Properties, "cron_expr")
}

func TestCreateCronJobTool_ExecuteUsesExecutionContext(t *testing.T) {
	manager, notifier, queue, session := newCronJobToolTestEnv(t)

	ctx := execution.NewContext(context.Background()).
		WithSession(session.ID, "invoke-1").
		WithCronJobManager(manager).
		WithCronJobNotifier(notifier)
	raw := `{"name":"Morning","prompt":"Summarize","cron_expr":"0 9 * * *"}`

	out, err := builtins.CreateCronjobTool.Execute(ctx, raw)
	require.NoError(t, err)

	var output builtins.CreateCronJobOutput
	require.NoError(t, json.Unmarshal([]byte(out), &output))
	assert.NotEmpty(t, output.CronJobID)

	jobs, err := manager.List(context.Background(), session.ID)
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	assert.Equal(t, output.CronJobID, jobs[0].ID)
	assert.Equal(t, "Morning", jobs[0].Name)
	assert.Equal(t, "Summarize", jobs[0].Prompt)
	assert.Equal(t, "0 9 * * *", jobs[0].CronExpr)

	popCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	chunk, err := queue.Pop(popCtx)
	require.NoError(t, err)
	assert.Equal(t, session.ID, chunk.SessionID)
	assert.Equal(t, "invoke-1", chunk.InvokeID)
	notice, ok := chunk.Chunk.(*message.CronJobCreatedMessage)
	require.True(t, ok)
	assert.Equal(t, "Morning", notice.Name)
}

func TestCreateCronJobTool_ExecuteWithoutSession(t *testing.T) {
	manager, notifier, _, _ := newCronJobToolTestEnv(t)

	ctx := execution.NewContext(context.Background()).
		WithCronJobManager(manager).
		WithCronJobNotifier(notifier)

	_, err := builtins.CreateCronjobTool.Execute(ctx, `{"name":"Morning","prompt":"Summarize","cron_expr":"0 9 * * *"}`)

	assert.Equal(t, apperrors.ErrCronJobSessionMissing, err)
}

func TestCreateCronJobTool_ExecuteWithoutManager(t *testing.T) {
	ctx := execution.NewContext(context.Background()).
		WithSession("session-1", "invoke-1")

	_, err := builtins.CreateCronjobTool.Execute(ctx, `{"name":"Morning","prompt":"Summarize","cron_expr":"0 9 * * *"}`)

	assert.Equal(t, apperrors.ErrCreateCronJobFailed, err)
}
