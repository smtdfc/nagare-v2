package conversation

import (
	"context"
	"sync"

	"github.com/smtdfc/nagare/core/agent"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/eventbus"
	"github.com/smtdfc/nagare/core/execution"
	"github.com/smtdfc/nagare/core/modelprovider"
	"github.com/smtdfc/nagare/core/queues"
	"github.com/smtdfc/nagare/core/tool"

	"github.com/smtdfc/nagare/pkgs/logger"
	"github.com/smtdfc/nagare/pkgs/message"
)

type Worker struct {
	logger             *logger.Logger
	eventBus           *eventbus.EventBus
	invocationRegistry *InvocationRegistry
	modelProviderMgr   *modelprovider.Manager
	sessionMgr         *SessionManager
	conversationMgr    *ConversationManager
	toolMgr            *tool.Manager
	agentPool          *agent.Pool

	conversationMessageQueue queues.ConversationMessageQueue
	queueOnce                sync.Once
}

func (w *Worker) handleSendConversationEvent(ctx context.Context, _ string, data *eventbus.SendConversationMessage) {
	emit := func(chunk message.Message) {
		chunk.SetInvokeID(data.InvokeID)
		err := w.conversationMessageQueue.Push(ctx, queues.ConversationMessageChunk{
			InvokeID:  data.InvokeID,
			SessionID: data.SessionID,
			Role:      data.Role,
			Chunk:     chunk,
		})
		if err != nil {
			w.logger.Warn("queue conversation chunk failed", "err", err, "invoke_id", data.InvokeID)
		}
	}

	fail := func(err error) {
		w.logger.Error("error", "err", err, "invoke_id", data.InvokeID)
		emit(message.NewAgentInvocationErrorMessage(err.Error()))
	}

	a, err := w.agentPool.Acquire(ctx)
	if err != nil {
		fail(err)
		return
	}
	defer w.agentPool.Release(a)

	conversation, err := w.sessionMgr.prepareConversation(ctx, data.SessionID)
	if err != nil {
		fail(err)
		return
	}

	if conversation.Session.CurrentProviderID == "" {
		fail(apperrors.ErrChatModelProviderNotSet)
		return
	}

	if conversation.Session.CurrentModel == "" {
		fail(apperrors.ErrChatModelNotSet)
		return
	}

	adapter, err := w.modelProviderMgr.GetAdapter(ctx, conversation.Session.CurrentProviderID)
	if err != nil {
		fail(err)
		return
	}

	state := agent.NewState()
	state.CurrentMessage = append(state.CurrentMessage, conversation.Messages...)
	a = a.WithState(state)

	invocation, err := w.invocationRegistry.Start(ctx, data.InvokeID, data.SessionID)
	if err != nil {
		fail(apperrors.ErrStartInvocationFailed)
		return
	}
	defer w.invocationRegistry.FinishInvocation(invocation)

	executeCtx := execution.NewContext(invocation.Context).WithToolManager(w.toolMgr)
	for _, input := range data.Message {
		input.SetInvokeID(data.InvokeID)
		emit(input)
	}

	output, err := a.Invoke(executeCtx, adapter, data.Message, &agent.InvokeConfig{
		Model: conversation.Session.CurrentModel,
	})
	if err != nil {
		fail(err)
		return
	}

	for chunk := range output {
		chunk.SetInvokeID(data.InvokeID)
		emit(chunk)
	}

	if err := w.conversationMgr.AddBatchMessages(ctx, data.SessionID, a.State.PendingMessage); err != nil {
		fail(err)
		return
	}
}

func (w *Worker) Do() {
	_, err := w.eventBus.Subscribe(eventbus.SendConversationMessageEvent, func(payload any) {
		envelope, ok := payload.(eventbus.Payload)
		if !ok {
			w.logger.Error("invalid send-conversation payload", "type", payload)
			return
		}

		data, err := eventbus.DecodePayload[eventbus.SendConversationMessage](envelope)
		if err != nil {
			w.logger.Error("decode send-conversation payload failed", "err", err)
			return
		}

		go w.handleSendConversationEvent(context.Background(), "", &data)
	})
	if err != nil {
		w.logger.Error("subscribe failed", "err", err)
		return
	}

	w.logger.Info("subscribed", "event", eventbus.SendConversationMessageEvent)
}

// @Injectable
func NewWorker(
	log *logger.Logger,
	eventBus *eventbus.EventBus,
	invocationRegistry *InvocationRegistry,
	agentPool *agent.Pool,
	modelProviderMgr *modelprovider.Manager,
	sessionMgr *SessionManager,
	conversationMgr *ConversationManager,
	conversationMessageQueue queues.ConversationMessageQueue,
	toolMgr *tool.Manager,
) *Worker {
	return &Worker{
		logger:                   log,
		eventBus:                 eventBus,
		invocationRegistry:       invocationRegistry,
		agentPool:                agentPool,
		modelProviderMgr:         modelProviderMgr,
		sessionMgr:               sessionMgr,
		conversationMgr:          conversationMgr,
		conversationMessageQueue: conversationMessageQueue,
		toolMgr:                  toolMgr,
	}
}
