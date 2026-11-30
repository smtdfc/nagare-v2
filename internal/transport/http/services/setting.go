package services

import (
	"context"

	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/settings"
	"github.com/smtdfc/nagare/core/transport/http/mappers"
	"github.com/smtdfc/nagare/pkgs/dtos/rest"
)

type SettingService struct {
	settingMapper *mappers.SettingMapper
	settingMgr    *settings.SettingManager
}

func (m *SettingService) GetGeneralSettings(ctx context.Context) (*rest.GetGeneralSettingsResponse, error) {
	data, err := m.settingMgr.GetGeneralSetting(ctx)
	if err != nil {
		return nil, err
	}

	return &rest.GetGeneralSettingsResponse{
		GeneralSetting: m.settingMapper.ToDto(data),
	}, nil
}

func (m *SettingService) UpdateGeneralSettings(
	ctx context.Context,
	request *rest.UpdateGeneralSettingsRequest,
) (*rest.UpdateGeneralSettingsResponse, error) {
	if request == nil {
		return nil, apperrors.ErrBadRequest
	}

	patch := m.settingMapper.ToUpdateDomain(&request.GeneralSetting)
	data, err := m.settingMgr.UpdateGeneralSetting(ctx, patch)
	if err != nil {
		return nil, err
	}

	return &rest.UpdateGeneralSettingsResponse{
		GeneralSetting: m.settingMapper.ToDto(data),
	}, nil
}

// @Injectable
func NewSettingService(settingMapper *mappers.SettingMapper, settingMgr *settings.SettingManager) *SettingService {
	return &SettingService{
		settingMapper: settingMapper,
		settingMgr:    settingMgr,
	}
}
