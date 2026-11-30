package settings

import (
	"context"
	"strconv"

	"github.com/smtdfc/nagare/core/datastore/database/repositories"
	"github.com/smtdfc/nagare/core/domains"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/modelprovider"
	"github.com/smtdfc/nagare/pkgs/logger"
)

const generalSettingScope = "general_setting"

const (
	keyDefaultChatModel         = "default_chat_model"
	keyDefaultChatModelProvider = "default_chat_model_provider"
	keyMaxOutputToken           = "max_output_token"
	keySummaryModel             = "summary_model"
	keySummaryModelProvider     = "summary_model_provider"
)

var generalSettingKeys = []string{
	keyDefaultChatModel,
	keyDefaultChatModelProvider,
	keyMaxOutputToken,
	keySummaryModel,
	keySummaryModelProvider,
}

type SettingManager struct {
	logger      *logger.Logger
	kvRepo      *repositories.KVRepository
	providerMgr *modelprovider.Manager
}

func (m *SettingManager) logError(message string, args ...any) {
	if m.logger == nil {
		return
	}
	m.logger.Error(message, args...)
}

func (m *SettingManager) GetGeneralSetting(ctx context.Context) (*domains.GeneralSetting, error) {
	values, err := m.kvRepo.Get(ctx, generalSettingScope, generalSettingKeys)
	if err != nil {
		m.logError("get general setting failed", "err", err)
		return nil, apperrors.ErrGetSettingsFailed
	}

	setting := &domains.GeneralSetting{
		DefaultChatModel:         values[keyDefaultChatModel],
		DefaultChatModelProvider: values[keyDefaultChatModelProvider],
		SummaryModel:             values[keySummaryModel],
		SummaryModelProvider:     values[keySummaryModelProvider],
	}

	if raw, ok := values[keyMaxOutputToken]; ok && raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil {
			m.logError("parse max output token failed", "err", err, "value", raw)
			return nil, apperrors.ErrGetSettingsFailed
		}
		setting.MaxOutputToken = &value
	}

	return setting, nil
}

func (m *SettingManager) validateProvider(ctx context.Context, id string) error {
	if id == "" {
		return nil
	}
	if m.providerMgr == nil {
		return apperrors.ErrGetModelProviderFailed
	}

	_, err := m.providerMgr.GetProvider(ctx, id)
	return err
}

func (m *SettingManager) UpdateGeneralSetting(
	ctx context.Context,
	patch *domains.GeneralSettingUpdate,
) (*domains.GeneralSetting, error) {
	if patch != nil {
		for _, id := range []*string{patch.DefaultChatModelProvider, patch.SummaryModelProvider} {
			if id == nil {
				continue
			}
			if err := m.validateProvider(ctx, *id); err != nil {
				return nil, err
			}
		}
	}

	values := make(map[string]string)
	if patch != nil {
		if patch.DefaultChatModel != nil {
			values[keyDefaultChatModel] = *patch.DefaultChatModel
		}
		if patch.DefaultChatModelProvider != nil {
			values[keyDefaultChatModelProvider] = *patch.DefaultChatModelProvider
		}
		if patch.MaxOutputToken != nil {
			values[keyMaxOutputToken] = strconv.Itoa(*patch.MaxOutputToken)
		}
		if patch.SummaryModel != nil {
			values[keySummaryModel] = *patch.SummaryModel
		}
		if patch.SummaryModelProvider != nil {
			values[keySummaryModelProvider] = *patch.SummaryModelProvider
		}
	}

	if err := m.kvRepo.Update(ctx, generalSettingScope, values); err != nil {
		m.logError("update general setting failed", "err", err)
		return nil, apperrors.ErrUpdateSettingsFailed
	}

	return m.GetGeneralSetting(ctx)
}

// @Injectable
func NewSettingManager(
	logger *logger.Logger,
	kvRepo *repositories.KVRepository,
	providerMgr *modelprovider.Manager,
) *SettingManager {
	return &SettingManager{
		logger:      logger,
		kvRepo:      kvRepo,
		providerMgr: providerMgr,
	}
}
