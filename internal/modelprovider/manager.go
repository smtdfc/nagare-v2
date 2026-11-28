package modelprovider

import (
	"context"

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

// @Injectable
func NewModelProviderManager(logger *logger.Logger, modelProviderRepo *repositories.ModelProviderRepository) *Manager {
	return &Manager{
		logger:            logger,
		modelProviderRepo: modelProviderRepo,
	}
}
