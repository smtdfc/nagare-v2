package modelprovider

import (
	"context"
	"database/sql"
	"errors"

	"github.com/smtdfc/nagare/core/datastore/database/repositories"
	"github.com/smtdfc/nagare/core/domains"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/pkgs/logger"
)

type Manager struct {
	logger            *logger.Logger
	modelProviderRepo *repositories.ModelProviderRepository
}

func (m *Manager) AddProvider(ctx context.Context, entity *domains.ModelProvider) (*domains.ModelProvider, error) {
	err := m.modelProviderRepo.Create(ctx, entity)
	if err != nil {
		return nil, apperrors.ErrAddModelProviderFailed
	}

	return entity, nil
}

func (m *Manager) GetProvider(ctx context.Context, id string) (*domains.ModelProvider, error) {
	entity, err := m.modelProviderRepo.GetByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperrors.ErrModelProviderNotFound
	}
	if err != nil {
		return nil, apperrors.ErrGetModelProviderFailed
	}

	return entity, nil
}

func (m *Manager) ListProviders(ctx context.Context) ([]*domains.ModelProvider, error) {
	entities, err := m.modelProviderRepo.List(ctx)
	if err != nil {
		return nil, apperrors.ErrListModelProvidersFailed
	}

	return entities, nil
}

func (m *Manager) UpdateProvider(ctx context.Context, entity *domains.ModelProvider) (*domains.ModelProvider, error) {
	err := m.modelProviderRepo.Update(ctx, entity)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperrors.ErrModelProviderNotFound
	}
	if err != nil {
		return nil, apperrors.ErrUpdateModelProviderFailed
	}

	return entity, nil
}

func (m *Manager) DeleteProvider(ctx context.Context, id string) (*domains.ModelProvider, error) {
	entity, err := m.GetProvider(ctx, id)
	if err != nil {
		return nil, err
	}

	err = m.modelProviderRepo.Delete(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperrors.ErrModelProviderNotFound
	}
	if err != nil {
		return nil, apperrors.ErrDeleteModelProviderFailed
	}

	return entity, nil
}

// @Injectable
func NewModelProviderManager(logger *logger.Logger, modelProviderRepo *repositories.ModelProviderRepository) *Manager {
	return &Manager{
		logger:            logger,
		modelProviderRepo: modelProviderRepo,
	}
}
