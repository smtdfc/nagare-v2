package mappers

import (
	"github.com/smtdfc/nagare/core/domains"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
)

type SettingMapper struct{}

func (m *SettingMapper) ToDto(entity *domains.GeneralSetting) *rest.GeneralSetting {
	if entity == nil {
		return nil
	}

	return &rest.GeneralSetting{
		DefaultChatModel:         entity.DefaultChatModel,
		DefaultChatModelProvider: entity.DefaultChatModelProvider,
		MaxOutputToken:           entity.MaxOutputToken,
		SummaryModel:             entity.SummaryModel,
		SummaryModelProvider:     entity.SummaryModelProvider,
	}
}

func (m *SettingMapper) ToUpdateDomain(dto *rest.GeneralSettingUpdate) *domains.GeneralSettingUpdate {
	if dto == nil {
		return nil
	}

	return &domains.GeneralSettingUpdate{
		DefaultChatModel:         dto.DefaultChatModel,
		DefaultChatModelProvider: dto.DefaultChatModelProvider,
		MaxOutputToken:           dto.MaxOutputToken,
		SummaryModel:             dto.SummaryModel,
		SummaryModelProvider:     dto.SummaryModelProvider,
	}
}

// @Injectable
func NewSettingMapper() *SettingMapper {
	return &SettingMapper{}
}
