package conversation

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/smtdfc/nagare/core/datastore/database/repositories"
	"github.com/smtdfc/nagare/core/domains"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/modelprovider"
	"github.com/smtdfc/nagare/core/modelprovider/adapters"
	"github.com/smtdfc/nagare/core/settings"
	"github.com/smtdfc/nagare/pkgs/logger"
	"github.com/smtdfc/nagare/pkgs/message"
)

const prepareMessageLimit = 40

const compactKeepRecentMessages = 10

const compactPrompt = "Summarize the conversation below so the assistant can continue seamlessly after compaction. Preserve goals, facts, decisions, file paths, commands, tool outcomes, open tasks, and user preferences. Be concise but complete, and do not add information that is not in the conversation."

const compactSummaryPrefix = "[Conversation summary]"

type SessionManager struct {
	logger      *logger.Logger
	sessionRepo *repositories.SessionRepository
	channelRepo *repositories.ChannelRepository
	messageRepo *repositories.MessageRepository
	pluginRepo  *repositories.PluginRepository
	providerMgr *modelprovider.Manager
	settingMgr  *settings.SettingManager
}

func (m *SessionManager) logError(message string, args ...any) {
	if m.logger == nil {
		return
	}
	m.logger.Error(message, args...)
}

func (m *SessionManager) ensureCurrentProvider(ctx context.Context, id string) error {
	if id == "" {
		return nil
	}
	if m.providerMgr == nil {
		return apperrors.ErrGetModelProviderFailed
	}

	_, err := m.providerMgr.GetProvider(ctx, id)
	if errors.Is(err, apperrors.ErrModelProviderNotFound) {
		return apperrors.ErrCurrentProviderNotFound
	}
	if err != nil {
		return err
	}

	return nil
}

func (m *SessionManager) createSession(
	ctx context.Context,
	entity *domains.Session,
	sessionType domains.SessionType,
	pluginID string,
	externalChannelID string,
) (*domains.Session, error) {
	entity.Type = sessionType
	entity.PluginID = pluginID

	if err := m.ensureCurrentProvider(ctx, entity.CurrentProviderID); err != nil {
		if errors.Is(err, apperrors.ErrCurrentProviderNotFound) {
			return nil, err
		}
		return nil, apperrors.ErrCreateSessionFailed
	}

	err := m.sessionRepo.Create(ctx, entity)
	if err != nil {
		m.logError("create session failed", "err", err, "type", sessionType, "plugin_id", pluginID)
		return nil, apperrors.ErrCreateSessionFailed
	}

	if m.channelRepo != nil {
		channel := &domains.Channel{
			SessionID:     entity.ID,
			PluginID:      pluginID,
			ExternalID:    externalChannelID,
			IsActive:      true,
			AllowMessages: true,
		}
		if err := m.channelRepo.Create(ctx, channel); err != nil {
			m.logError("create session channel failed", "err", err, "session_id", entity.ID)
			return nil, apperrors.ErrCreateChannelFailed
		}
	}

	return entity, nil
}

func (m *SessionManager) CreateUserSession(ctx context.Context, entity *domains.Session) (*domains.Session, error) {
	if entity == nil {
		return nil, apperrors.ErrCreateSessionFailed
	}

	return m.createSession(ctx, entity, domains.UserSession, "", "")
}

func (m *SessionManager) getSession(ctx context.Context, id string, sessionType domains.SessionType) (*domains.Session, error) {
	entity, err := m.sessionRepo.GetByID(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("get session failed", "err", err, "id", id, "type", sessionType)
		return nil, apperrors.ErrGetSessionFailed
	}
	if sessionType != "" && entity.Type != sessionType {
		return nil, apperrors.ErrSessionNotFound
	}

	return entity, nil
}

func (m *SessionManager) GetUserSession(ctx context.Context, id string) (*domains.Session, error) {
	return m.getSession(ctx, id, domains.UserSession)
}

func (m *SessionManager) GetSession(ctx context.Context, id string) (*domains.Session, error) {
	return m.getSession(ctx, id, "")
}

func (m *SessionManager) getSessionWithMessages(
	ctx context.Context,
	id string,
	cursor *string,
	sessionType domains.SessionType,
) (*domains.Session, []message.Message, error) {
	session, messages, err := m.sessionRepo.GetByIDWithMessages(ctx, id, cursor, sessionType)
	if errors.Is(err, repositories.ErrMessageCursorNotFound) {
		return nil, nil, apperrors.ErrMessageNotFound
	}
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("get session with messages failed", "err", err, "id", id, "type", sessionType)
		return nil, nil, apperrors.ErrGetSessionFailed
	}
	if sessionType != "" && session.Type != sessionType {
		return nil, nil, apperrors.ErrSessionNotFound
	}

	return session, messages, nil
}

func (m *SessionManager) GetUserSessionWithMessages(
	ctx context.Context,
	id string,
	cursor *string,
) (*domains.Session, []message.Message, error) {
	return m.getSessionWithMessages(ctx, id, cursor, domains.UserSession)
}

func (m *SessionManager) GetPluginSessionWithMessages(
	ctx context.Context,
	id string,
	cursor *string,
) (*domains.Session, []message.Message, error) {
	return m.getSessionWithMessages(ctx, id, cursor, domains.PluginSession)
}

func (m *SessionManager) PreparePluginSession(
	ctx context.Context,
	channelID string,
	pluginID string,
) (*domains.Session, error) {
	if channelID == "" || pluginID == "" {
		return nil, apperrors.ErrBadRequest
	}

	pluginEntity, err := m.pluginRepo.GetByID(ctx, pluginID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrPluginNotFound
	}
	if err != nil {
		m.logError("get plugin failed", "err", err, "plugin_id", pluginID)
		return nil, apperrors.ErrPreparePluginSessionFailed
	}

	existingChannel, err := m.findChannelByPluginAndExternalID(ctx, pluginEntity.ID, channelID)
	if err != nil && !errors.Is(err, repositories.ErrNotFound) {
		m.logError("find plugin channel failed", "err", err, "channel_id", channelID)
		return nil, apperrors.ErrPreparePluginSessionFailed
	}
	if existingChannel != nil {
		session, err := m.getSession(ctx, existingChannel.SessionID, domains.PluginSession)
		if err != nil {
			return nil, err
		}
		if session.PluginID != pluginEntity.ID {
			return nil, apperrors.ErrSessionNotFound
		}
		return session, nil
	}

	entity := &domains.Session{
		Title: channelID,
	}
	if m.settingMgr != nil {
		defaults, err := m.settingMgr.GetConversationSetting(ctx)
		if err != nil {
			return nil, err
		}
		entity.CurrentProviderID = defaults.DefaultChatModelProvider
		entity.CurrentModel = defaults.DefaultChatModel
	}

	created, err := m.createSession(ctx, entity, domains.PluginSession, pluginEntity.ID, channelID)
	if err != nil {
		m.logError("create plugin session failed", "err", err, "channel_id", channelID)
		return nil, err
	}

	return created, nil
}

func (m *SessionManager) GetPluginSessionByChannel(
	ctx context.Context,
	channelID string,
	pluginID string,
) (*domains.Session, error) {
	pluginEntity, err := m.pluginRepo.GetByID(ctx, pluginID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrPluginNotFound
	}
	if err != nil {
		m.logError("get plugin failed", "err", err, "plugin_id", pluginID)
		return nil, apperrors.ErrGetSessionFailed
	}

	channel, err := m.findChannelByPluginAndExternalID(ctx, pluginEntity.ID, channelID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("find plugin channel failed", "err", err, "channel_id", channelID)
		return nil, apperrors.ErrGetSessionFailed
	}

	session, err := m.getSession(ctx, channel.SessionID, domains.PluginSession)
	if err != nil {
		return nil, err
	}
	if session.PluginID != pluginEntity.ID {
		return nil, apperrors.ErrSessionNotFound
	}

	return session, nil
}

func (m *SessionManager) ResetChatChannel(ctx context.Context, channelID string, pluginID string) error {
	session, err := m.GetPluginSessionByChannel(ctx, channelID, pluginID)
	if err != nil {
		return err
	}

	if err := m.messageRepo.DeleteBySessionID(ctx, session.ID); err != nil {
		m.logError("delete session messages failed", "err", err, "session_id", session.ID)
		return apperrors.ErrResetSessionFailed
	}

	return nil
}

func (m *SessionManager) findChannelByPluginAndExternalID(ctx context.Context, pluginID, externalID string) (*domains.Channel, error) {
	if m.channelRepo == nil {
		return nil, repositories.ErrNotFound
	}

	return m.channelRepo.FindByPluginAndExternalID(ctx, pluginID, externalID)
}

func (m *SessionManager) GetChannelBySessionID(ctx context.Context, sessionID string) (*domains.Channel, error) {
	if m.channelRepo == nil {
		return nil, apperrors.ErrChannelNotFound
	}

	channel, err := m.channelRepo.GetBySessionID(ctx, sessionID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrChannelNotFound
	}
	if err != nil {
		m.logError("get channel failed", "err", err, "session_id", sessionID)
		return nil, apperrors.ErrGetChannelFailed
	}

	return channel, nil
}

func (m *SessionManager) ListChannels(ctx context.Context) ([]*domains.Channel, error) {
	if m.channelRepo == nil {
		return nil, apperrors.ErrListChannelsFailed
	}

	channels, err := m.channelRepo.List(ctx)
	if err != nil {
		m.logError("list channels failed", "err", err)
		return nil, apperrors.ErrListChannelsFailed
	}

	return channels, nil
}

func (m *SessionManager) UpdateChannel(ctx context.Context, id string, isActive, allowMessages *bool) (*domains.Channel, error) {
	if m.channelRepo == nil {
		return nil, apperrors.ErrUpdateChannelFailed
	}

	channel, err := m.channelRepo.GetByID(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrChannelNotFound
	}
	if err != nil {
		m.logError("get channel failed", "err", err, "channel_id", id)
		return nil, apperrors.ErrUpdateChannelFailed
	}

	if isActive != nil {
		channel.IsActive = *isActive
	}
	if allowMessages != nil {
		channel.AllowMessages = *allowMessages
	}

	if err := m.channelRepo.Update(ctx, channel); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.ErrChannelNotFound
		}
		m.logError("update channel failed", "err", err, "channel_id", id)
		return nil, apperrors.ErrUpdateChannelFailed
	}

	return channel, nil
}

func (m *SessionManager) EnsureChannelAllowsMessages(ctx context.Context, sessionID string) error {
	channel, err := m.GetChannelBySessionID(ctx, sessionID)
	if err != nil {
		return err
	}
	if !channel.IsActive {
		return apperrors.ErrChannelDisabled
	}
	if !channel.AllowMessages {
		return apperrors.ErrChannelMessagesNotAllowed
	}

	return nil
}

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

func (m *SessionManager) CompactSession(ctx context.Context, sessionID string) (int, error) {
	session, err := m.getSession(ctx, sessionID, domains.UserSession)
	if err != nil {
		return 0, err
	}

	_, messages, err := m.sessionRepo.GetByIDWithMessages(ctx, sessionID, nil, domains.UserSession)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return 0, apperrors.ErrSessionNotFound
		}
		m.logError("get messages for compaction failed", "err", err, "session_id", sessionID)
		return 0, apperrors.ErrCompactConversationFailed
	}
	if len(messages) <= compactKeepRecentMessages {
		return 0, apperrors.ErrNothingToCompact
	}

	compacted := messages[:len(messages)-compactKeepRecentMessages]

	providerID, model := session.CurrentProviderID, session.CurrentModel
	if m.settingMgr != nil {
		convSettings, err := m.settingMgr.GetConversationSetting(ctx)
		if err != nil {
			m.logError("get conversation settings for compaction failed", "err", err)
			return 0, apperrors.ErrCompactConversationFailed
		}
		if convSettings.SummaryModelProvider != "" && convSettings.SummaryModel != "" {
			providerID, model = convSettings.SummaryModelProvider, convSettings.SummaryModel
		}
	}
	if providerID == "" {
		return 0, apperrors.ErrChatModelProviderNotSet
	}
	if model == "" {
		return 0, apperrors.ErrChatModelNotSet
	}
	if m.providerMgr == nil {
		return 0, apperrors.ErrGetAdapterFailed
	}

	adapter, err := m.providerMgr.GetAdapter(ctx, providerID)
	if err != nil {
		return 0, err
	}
	if adapter == nil {
		return 0, apperrors.ErrGetAdapterFailed
	}

	stream, err := adapter.Invoke(ctx, []message.Message{
		message.NewTextMessage(compactPrompt, message.System),
		message.NewTextMessage(buildCompactionTranscript(compacted), message.User),
	}, &adapters.InvokeConfig{Model: model})
	if err != nil {
		m.logError("invoke summary model failed", "err", err, "session_id", sessionID)
		return 0, apperrors.ErrCompactConversationFailed
	}

	var summaryBuilder strings.Builder
	for chunk := range stream {
		switch v := chunk.(type) {
		case *message.TextMessage:
			summaryBuilder.WriteString(v.Content)
		case *message.ResponseFailedMessage:
			m.logError("summary model failed", "err", v.Error, "session_id", sessionID)
			return 0, apperrors.ErrCompactConversationFailed
		}
	}

	summaryText := strings.TrimSpace(summaryBuilder.String())
	if summaryText == "" {
		m.logError("summary model returned empty summary", "session_id", sessionID)
		return 0, apperrors.ErrCompactConversationFailed
	}

	summary := message.NewTextMessage(compactSummaryPrefix+"\n\n"+summaryText, message.System)
	summary.CreatedAt = compacted[0].GetCreatedAt()

	ids := make([]string, len(compacted))
	for i, msg := range compacted {
		ids[i] = msg.GetID()
	}

	if err := m.messageRepo.CreateBatch(ctx, sessionID, []message.Message{summary}); err != nil {
		m.logError("save compaction summary failed", "err", err, "session_id", sessionID)
		return 0, apperrors.ErrCompactConversationFailed
	}
	if err := m.messageRepo.DeleteByIDs(ctx, ids); err != nil {
		m.logError("delete compacted messages failed", "err", err, "session_id", sessionID)
		return 0, apperrors.ErrCompactConversationFailed
	}

	return len(compacted), nil
}

func (m *SessionManager) prepareConversation(ctx context.Context, sessionID string) (*domains.Conversation, error) {
	session, err := m.getSession(ctx, sessionID, "")
	if err != nil {
		return nil, err
	}

	messages, err := m.sessionRepo.GetRecentMessages(ctx, sessionID, prepareMessageLimit)
	if err != nil {
		m.logError("get recent messages failed", "err", err, "id", sessionID)
		return nil, apperrors.ErrGetHistoryFailed
	}

	return &domains.Conversation{
		Session:  session,
		Messages: messages,
	}, nil
}

func (m *SessionManager) listSessions(ctx context.Context, sessionType domains.SessionType) ([]*domains.Session, error) {
	entities, err := m.sessionRepo.ListByType(ctx, sessionType)
	if err != nil {
		m.logError("list sessions failed", "err", err, "type", sessionType)
		return nil, apperrors.ErrListSessionsFailed
	}

	return entities, nil
}

func (m *SessionManager) ListUserSessions(ctx context.Context) ([]*domains.Session, error) {
	return m.listSessions(ctx, domains.UserSession)
}

func (m *SessionManager) updateSession(
	ctx context.Context,
	entity *domains.Session,
	sessionType domains.SessionType,
) (*domains.Session, error) {
	if entity == nil {
		return nil, apperrors.ErrBadRequest
	}

	existing, err := m.getSession(ctx, entity.ID, sessionType)
	if err != nil {
		return nil, err
	}

	existing.Title = entity.Title
	existing.CurrentModel = entity.CurrentModel
	existing.CurrentProviderID = entity.CurrentProviderID

	if err := m.ensureCurrentProvider(ctx, existing.CurrentProviderID); err != nil {
		if errors.Is(err, apperrors.ErrCurrentProviderNotFound) {
			return nil, err
		}
		return nil, apperrors.ErrUpdateSessionFailed
	}

	err = m.sessionRepo.Update(ctx, existing)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("update session failed", "err", err, "id", entity.ID, "type", sessionType)
		return nil, apperrors.ErrUpdateSessionFailed
	}

	return existing, nil
}

func (m *SessionManager) UpdateUserSession(ctx context.Context, entity *domains.Session) (*domains.Session, error) {
	return m.updateSession(ctx, entity, domains.UserSession)
}

func (m *SessionManager) renameSession(
	ctx context.Context,
	id string,
	title string,
	sessionType domains.SessionType,
) (*domains.Session, error) {
	trimmed := strings.TrimSpace(title)
	if id == "" || trimmed == "" {
		return nil, apperrors.ErrBadRequest
	}

	existing, err := m.getSession(ctx, id, sessionType)
	if err != nil {
		return nil, err
	}

	existing.Title = trimmed
	err = m.sessionRepo.Update(ctx, existing)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("rename session failed", "err", err, "id", id, "type", sessionType)
		return nil, apperrors.ErrUpdateSessionFailed
	}

	return existing, nil
}

func (m *SessionManager) changeCurrentModel(
	ctx context.Context,
	id string,
	modelProvider string,
	modelName string,
	sessionType domains.SessionType,
) (*domains.Session, error) {

	existing, err := m.getSession(ctx, id, sessionType)
	if err != nil {
		return nil, err
	}

	existing.CurrentProviderID = modelProvider
	existing.CurrentModel = modelName
	err = m.sessionRepo.Update(ctx, existing)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("change model failed", "err", err, "id", id, "type", sessionType)
		return nil, apperrors.ErrChangeCurrentModelFailed
	}

	return existing, nil
}

func (m *SessionManager) ChangeCurrentModelOfUserSession(ctx context.Context, id string, modelProvider string, modelName string) (*domains.Session, error) {
	return m.changeCurrentModel(ctx, id, modelProvider, modelName, domains.UserSession)
}

func (m *SessionManager) RenameUserSession(ctx context.Context, id, title string) (*domains.Session, error) {
	return m.renameSession(ctx, id, title, domains.UserSession)
}

func (m *SessionManager) deleteSession(ctx context.Context, id string, sessionType domains.SessionType) (*domains.Session, error) {
	entity, err := m.getSession(ctx, id, sessionType)
	if err != nil {
		return nil, err
	}

	if m.channelRepo != nil {
		if err := m.channelRepo.DeleteBySessionID(ctx, id); err != nil {
			m.logError("delete session channel failed", "err", err, "session_id", id)
		}
	}

	err = m.sessionRepo.Delete(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, apperrors.ErrSessionNotFound
	}
	if err != nil {
		m.logError("delete session failed", "err", err, "id", id, "type", sessionType)
		return nil, apperrors.ErrDeleteSessionFailed
	}

	return entity, nil
}

func (m *SessionManager) DeleteUserSession(ctx context.Context, id string) (*domains.Session, error) {
	return m.deleteSession(ctx, id, domains.UserSession)
}

// @Injectable
func NewSessionManager(
	logger *logger.Logger,
	sessionRepo *repositories.SessionRepository,
	messageRepo *repositories.MessageRepository,
	pluginRepo *repositories.PluginRepository,
	channelRepo *repositories.ChannelRepository,
	providerMgr *modelprovider.Manager,
	settingMgr *settings.SettingManager,
) *SessionManager {
	return &SessionManager{
		logger:      logger,
		sessionRepo: sessionRepo,
		channelRepo: channelRepo,
		messageRepo: messageRepo,
		pluginRepo:  pluginRepo,
		providerMgr: providerMgr,
		settingMgr:  settingMgr,
	}
}
