package conversation

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/smtdfc/nagare/core/domains"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/eventbus"
	"github.com/smtdfc/nagare/core/modelprovider/adapters"
	"github.com/smtdfc/nagare/core/queues"
	"github.com/smtdfc/nagare/pkgs/message"
)

const compactKeepRecentMessages = 10

const compactPrompt = "Summarize the conversation below so the assistant can continue seamlessly after compaction. Preserve goals, facts, decisions, file paths, commands, tool outcomes, open tasks, and user preferences. Be concise but complete, and do not add information that is not in the conversation."

const compactSummaryPrefix = "[Conversation summary]"

func truncateRunes(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}

	return string(runes[:limit]) + "…"
}

func buildCompactionTranscript(messages []message.Message) string {
	var builder strings.Builder
	for _, msg := range messages {
		var line string
		switch v := msg.(type) {
		case *message.TextMessage:
			line = fmt.Sprintf("%s: %s", v.Role, truncateRunes(v.Content, 2000))
		case *message.ToolCallMessage:
			line = fmt.Sprintf("tool call: %s(%s)", v.Name, truncateRunes(v.RawArguments, 500))
		case *message.ToolCallResultMessage:
			line = fmt.Sprintf("tool result %s: %s", v.Name, truncateRunes(v.Result, 2000))
		case *message.CronJobTriggerMessage:
			line = fmt.Sprintf("cron job: %s", truncateRunes(v.Prompt, 500))
		default:
			// Reasoning and lifecycle messages carry no durable facts beyond the exchanges above.
			continue
		}
		builder.WriteString(line)
		builder.WriteString("\n\n")
	}

	return strings.TrimSpace(builder.String())
}

func (w *Worker) handleCompactConversationEvent(ctx context.Context, data *eventbus.CompactConversation) {
	channelID := ""

	emit := func(chunk message.Message) {
		chunk.SetInvokeID(data.InvokeID)
		err := w.conversationMessageQueue.Push(ctx, queues.ConversationMessageChunk{
			InvokeID:  data.InvokeID,
			SessionID: data.SessionID,
			Chunk:     chunk,
		})
		if err != nil {
			w.logger.Warn("queue compaction chunk failed", "err", err, "invoke_id", data.InvokeID)
		}

		err = w.pluginMessageQueue.Push(ctx, queues.PluginConversationChunk{
			InvokeID:  data.InvokeID,
			SessionID: data.SessionID,
			ChannelID: channelID,
			Role:      eventbus.ConversationRoleUser,
			Chunk:     chunk,
		})
		if err != nil {
			w.logger.Warn("queue plugin compaction chunk failed", "err", err, "invoke_id", data.InvokeID)
		}
	}

	fail := func(err error) {
		w.logger.Error("compact conversation failed", "err", err, "invoke_id", data.InvokeID)
		emit(message.NewAgentInvocationErrorMessage(err.Error()))
	}

	invocation, err := w.invocationRegistry.Start(ctx, data.InvokeID, data.SessionID)
	if err != nil {
		fail(apperrors.ErrStartInvocationFailed)
		return
	}
	defer w.invocationRegistry.FinishInvocation(invocation)
	runCtx := invocation.Context
	start := time.Now()

	emit(message.NewAgentStartedMessage())

	session, messages, err := w.sessionMgr.getSessionWithMessages(runCtx, data.SessionID, nil, domains.UserSession)
	if err != nil {
		fail(err)
		return
	}
	if len(messages) <= compactKeepRecentMessages {
		fail(apperrors.ErrNothingToCompact)
		return
	}
	compacted := messages[:len(messages)-compactKeepRecentMessages]

	if channel, err := w.sessionMgr.GetChannelBySessionID(runCtx, data.SessionID); err == nil && channel != nil {
		channelID = channel.ExternalID
	}

	providerID, model := session.CurrentProviderID, session.CurrentModel
	if w.sessionMgr.settingMgr != nil {
		convSettings, err := w.sessionMgr.settingMgr.GetConversationSetting(runCtx)
		if err != nil {
			fail(apperrors.ErrCompactConversationFailed)
			return
		}
		if convSettings.SummaryModelProvider != "" && convSettings.SummaryModel != "" {
			providerID, model = convSettings.SummaryModelProvider, convSettings.SummaryModel
		}
	}
	if providerID == "" {
		fail(apperrors.ErrChatModelProviderNotSet)
		return
	}
	if model == "" {
		fail(apperrors.ErrChatModelNotSet)
		return
	}

	adapter, err := w.modelProviderMgr.GetAdapter(runCtx, providerID)
	if err != nil {
		fail(err)
		return
	}
	if adapter == nil {
		fail(apperrors.ErrGetAdapterFailed)
		return
	}

	stream, err := adapter.Invoke(runCtx, []message.Message{
		message.NewTextMessage(compactPrompt, message.System),
		message.NewTextMessage(buildCompactionTranscript(compacted), message.User),
	}, &adapters.InvokeConfig{Model: model})
	if err != nil {
		fail(apperrors.ErrCompactConversationFailed)
		return
	}

	var summaryBuilder strings.Builder
	for chunk := range stream {
		switch v := chunk.(type) {
		case *message.TextMessage:
			summaryBuilder.WriteString(v.Content)
		case *message.ResponseFailedMessage:
			fail(apperrors.ErrCompactConversationFailed)
			return
		}
		if runCtx.Err() != nil {
			return
		}
	}
	if runCtx.Err() != nil {
		return
	}

	summaryText := strings.TrimSpace(summaryBuilder.String())
	if summaryText == "" {
		fail(apperrors.ErrCompactConversationFailed)
		return
	}

	summary := message.NewTextMessage(compactSummaryPrefix+"\n\n"+summaryText, message.System)
	summary.CreatedAt = compacted[0].GetCreatedAt()

	ids := make([]string, len(compacted))
	for i, msg := range compacted {
		ids[i] = msg.GetID()
	}

	if err := w.sessionMgr.messageRepo.CreateBatch(runCtx, data.SessionID, []message.Message{summary}); err != nil {
		fail(apperrors.ErrCompactConversationFailed)
		return
	}
	if err := w.sessionMgr.messageRepo.DeleteByIDs(runCtx, ids); err != nil {
		fail(apperrors.ErrCompactConversationFailed)
		return
	}

	emit(message.NewAgentEndedMessage(true, time.Since(start).Seconds(), ""))
}
