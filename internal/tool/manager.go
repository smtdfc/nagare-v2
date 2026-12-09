package tool

import (
	"context"

	"github.com/smtdfc/nagare/core/cronjob"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/pkgs/message"
)

type Manager struct {
}

func (t *Manager) Call(ctx context.Context, call *message.ToolCallMessage) (string, error) {
	toolName := call.Name
	registry := t.GetRegistry()

	tool := registry.FindByName(toolName)
	if tool == nil {
		return "", apperrors.ErrToolNotFound
	}
	result, err := tool.Execute(ctx, call.RawArguments)
	if err != nil {
		return "", err
	}

	return result, nil
}

func (t *Manager) GetRegistry() *Registry {
	return toolRegistry
}

// @Injectable
func NewToolManager(cronJobMgr *cronjob.Manager, cronJobNotifier *cronjob.Notifier) *Manager {
	if cronJobMgr != nil {
		toolRegistry.Register(NewCreateCronJobTool(cronJobMgr, cronJobNotifier), false)
	}

	return &Manager{}
}
