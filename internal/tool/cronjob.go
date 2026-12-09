package tool

import (
	"context"

	"github.com/smtdfc/nagare/core/domains"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/tool/base"
	"github.com/smtdfc/nagare/core/tool/builtins"
)

const CreateCronJobToolName = "create_cronjob"

type CronJobCreator interface {
	Create(ctx context.Context, sessionID, name, prompt, cronExpr string) (*domains.CronJob, error)
}

type CronJobNotifier interface {
	NotifyCreated(ctx context.Context, sessionID, invokeID string, job *domains.CronJob)
}

type sessionScoped interface {
	GetSessionID() string
	GetInvokeID() string
}

type CreateCronJobInput struct {
	Name     string `json:"name" jsonschema_description:"Short name that identifies the scheduled job."`
	Prompt   string `json:"prompt" jsonschema_description:"Self-contained instruction to execute when the job fires. Write the task itself, never a request to create or schedule another job."`
	CronExpr string `json:"cron_expr" jsonschema_description:"Standard 5-field cron expression (minute hour day-of-month month day-of-week), for example '0 9 * * *' or '*/30 * * * *'. Macros like @daily and @hourly are accepted."`
}

type CreateCronJobOutput struct {
	CronJobID string `json:"cronjob_id"`
}

func NewCreateCronJobTool(creator CronJobCreator, notifier CronJobNotifier) base.ITool[CreateCronJobInput, CreateCronJobOutput] {
	return builtins.DefineTool(
		CreateCronJobToolName,
		"Creates a recurring job that runs a prompt as a new turn in the current session on a schedule.",
		func(ctx context.Context, input *CreateCronJobInput) (CreateCronJobOutput, error) {
			sessionID := ""
			invokeID := ""
			if scoped, ok := ctx.(sessionScoped); ok {
				sessionID = scoped.GetSessionID()
				invokeID = scoped.GetInvokeID()
			}
			if sessionID == "" {
				return CreateCronJobOutput{}, apperrors.ErrCronJobSessionMissing
			}

			job, err := creator.Create(ctx, sessionID, input.Name, input.Prompt, input.CronExpr)
			if err != nil {
				return CreateCronJobOutput{}, err
			}

			if notifier != nil {
				notifier.NotifyCreated(ctx, sessionID, invokeID, job)
			}

			return CreateCronJobOutput{CronJobID: job.ID}, nil
		},
		[]base.ToolCategory{base.Automation},
	)
}
