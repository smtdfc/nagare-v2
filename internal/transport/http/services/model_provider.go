package services

import (
	"context"

	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/modelprovider"
	"github.com/smtdfc/nagare/core/transport/http/mappers"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
)

type ModelProviderService struct {
	modelProviderMapper *mappers.ModelProviderMapper
	modelProviderMgr    *modelprovider.Manager
}

func (m *ModelProviderService) AddModelProvider(ctx context.Context, request *rest.AddModelProviderRequest) (*rest.AddModelProviderResponse, error) {
	if request == nil {
		return nil, apperrors.ErrBadRequest
	}

	entity := m.modelProviderMapper.ToDomainFromCreateDto(&request.ModelProvider)
	data, err := m.modelProviderMgr.AddProvider(ctx, entity)
	if err != nil {
		return nil, err
	}

	return &rest.AddModelProviderResponse{
		ModelProvider: m.modelProviderMapper.ToDto(data),
	}, nil
}

// @Injectable
func NewModelProviderService(modelProviderMapper *mappers.ModelProviderMapper, modelProviderMgr *modelprovider.Manager) *ModelProviderService {
	return &ModelProviderService{
		modelProviderMapper: modelProviderMapper,
		modelProviderMgr:    modelProviderMgr,
	}
}
