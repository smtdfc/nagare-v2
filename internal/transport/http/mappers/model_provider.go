package mappers

import (
	"github.com/smtdfc/nagare/core/domains"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
)

type ModelProviderMapper struct{}

func (m *ModelProviderMapper) ToDto(entity *domains.ModelProvider) *rest.ModelProvider {
	if entity == nil {
		return nil
	}

	return &rest.ModelProvider{
		ID:         entity.ID,
		Name:       entity.Name,
		BaseURL:    entity.BaseURL,
		Compatible: rest.ModelProviderCompatible(entity.Compatible),
	}
}

func (m *ModelProviderMapper) ToDomainFromCreateDto(dto *rest.ModelProviderCreate) *domains.ModelProvider {
	if dto == nil {
		return nil
	}

	return &domains.ModelProvider{
		Name:       dto.Name,
		BaseURL:    dto.BaseURL,
		Compatible: domains.ModelProviderCompatible(dto.Compatible),
		APIKey:     dto.APIKey,
	}
}

// @Injectable
func NewModelProviderMapper() *ModelProviderMapper {
	return &ModelProviderMapper{}
}
