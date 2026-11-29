package services

import (
	"context"

	"github.com/smtdfc/nagare/core/conversation"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/transport/http/mappers"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
)

type SessionService struct {
	sessionMapper *mappers.SessionMapper
	sessionMgr    *conversation.SessionManager
}

func (m *SessionService) CreateSession(ctx context.Context, request *rest.CreateSessionRequest) (*rest.CreateSessionResponse, error) {
	if request == nil {
		return nil, apperrors.ErrBadRequest
	}

	entity := m.sessionMapper.ToDomainFromCreateDto(&request.Session)
	data, err := m.sessionMgr.CreateUserSession(ctx, entity)
	if err != nil {
		return nil, err
	}

	return &rest.CreateSessionResponse{
		Session: m.sessionMapper.ToDto(data),
	}, nil
}

func (m *SessionService) GetSession(ctx context.Context, request *rest.GetSessionRequest) (*rest.GetSessionResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	data, err := m.sessionMgr.GetUserSession(ctx, request.ID)
	if err != nil {
		return nil, err
	}

	return &rest.GetSessionResponse{
		Session: m.sessionMapper.ToDto(data),
	}, nil
}

func (m *SessionService) ListSessions(ctx context.Context) (*rest.ListSessionsResponse, error) {
	data, err := m.sessionMgr.ListUserSessions(ctx)
	if err != nil {
		return nil, err
	}

	return &rest.ListSessionsResponse{
		Sessions: m.sessionMapper.ToDtoList(data),
	}, nil
}

func (m *SessionService) UpdateSession(ctx context.Context, request *rest.UpdateSessionRequest) (*rest.UpdateSessionResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	entity := m.sessionMapper.ToDomainFromUpdateDto(&request.Session)
	entity.ID = request.ID
	data, err := m.sessionMgr.UpdateUserSession(ctx, entity)
	if err != nil {
		return nil, err
	}

	return &rest.UpdateSessionResponse{
		Session: m.sessionMapper.ToDto(data),
	}, nil
}

func (m *SessionService) DeleteSession(ctx context.Context, request *rest.DeleteSessionRequest) (*rest.DeleteSessionResponse, error) {
	if request == nil || request.ID == "" {
		return nil, apperrors.ErrBadRequest
	}

	data, err := m.sessionMgr.DeleteUserSession(ctx, request.ID)
	if err != nil {
		return nil, err
	}

	return &rest.DeleteSessionResponse{
		Session: m.sessionMapper.ToDto(data),
	}, nil
}

// @Injectable
func NewSessionService(sessionMapper *mappers.SessionMapper, sessionMgr *conversation.SessionManager) *SessionService {
	return &SessionService{
		sessionMapper: sessionMapper,
		sessionMgr:    sessionMgr,
	}
}
