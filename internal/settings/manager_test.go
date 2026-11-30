package settings

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/smtdfc/nagare/core/datastore/database"
	"github.com/smtdfc/nagare/core/datastore/database/repositories"
	"github.com/smtdfc/nagare/core/datastore/filesystem"
	"github.com/smtdfc/nagare/core/domains"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/modelprovider"
	"github.com/smtdfc/nagare/pkgs/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
)

func newTestSettingManager(t *testing.T) (*SettingManager, *bun.DB, *repositories.KVRepository) {
	t.Helper()
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(t.TempDir(), "settings.db"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	kvRepo := repositories.NewKVRepository(db)
	providerMgr := modelprovider.NewModelProviderManager(logger.NewLogger(), repositories.NewModelProviderRepository(db))
	return NewSettingManager(logger.NewLogger(), kvRepo, providerMgr), db, kvRepo
}

func TestSettingManager_GetEmptySettings(t *testing.T) {
	manager, _, _ := newTestSettingManager(t)

	got, err := manager.GetGeneralSetting(context.Background())

	require.NoError(t, err)
	assert.Equal(t, &domains.GeneralSetting{}, got)
	assert.Nil(t, got.MaxOutputToken)
}

func TestSettingManager_UpdateGeneralSettings_PartialPatch(t *testing.T) {
	manager, db, repo := newTestSettingManager(t)
	ctx := context.Background()
	provider := &domains.ModelProvider{Name: "OpenAI", BaseURL: "https://api.openai.com/v1", Compatible: domains.OpenAI}
	require.NoError(t, repositories.NewModelProviderRepository(db).Create(ctx, provider))

	initial := map[string]string{
		keyDefaultChatModel:         "gpt-4",
		keyDefaultChatModelProvider: provider.ID,
		keyMaxOutputToken:           "4096",
		keySummaryModel:             "gpt-4o-mini",
		keySummaryModelProvider:     provider.ID,
	}
	require.NoError(t, repo.Update(ctx, generalSettingScope, initial))
	maxTokens := 8192
	newModel := "gpt-4.1"

	got, err := manager.UpdateGeneralSetting(ctx, &domains.GeneralSettingUpdate{
		DefaultChatModel: &newModel,
		MaxOutputToken:   &maxTokens,
	})

	require.NoError(t, err)
	assert.Equal(t, newModel, got.DefaultChatModel)
	assert.Equal(t, provider.ID, got.DefaultChatModelProvider)
	require.NotNil(t, got.MaxOutputToken)
	assert.Equal(t, maxTokens, *got.MaxOutputToken)
	assert.Equal(t, "gpt-4o-mini", got.SummaryModel)
	assert.Equal(t, provider.ID, got.SummaryModelProvider)
}

func TestSettingManager_UpdateValidatesProvider(t *testing.T) {
	manager, _, _ := newTestSettingManager(t)
	missingProvider := "missing-provider"
	model := "gpt-4"

	got, err := manager.UpdateGeneralSetting(context.Background(), &domains.GeneralSettingUpdate{
		DefaultChatModel:         &model,
		DefaultChatModelProvider: &missingProvider,
	})

	assert.Nil(t, got)
	assert.Equal(t, apperrors.ErrModelProviderNotFound, err)
}

func TestSettingManager_GetInvalidMaxOutputToken(t *testing.T) {
	manager, _, repo := newTestSettingManager(t)
	require.NoError(t, repo.Update(context.Background(), generalSettingScope, map[string]string{
		keyMaxOutputToken: "not-an-int",
	}))

	got, err := manager.GetGeneralSetting(context.Background())

	assert.Nil(t, got)
	assert.Equal(t, apperrors.ErrGetSettingsFailed, err)
}

func TestSettingManager_EmptyPatch(t *testing.T) {
	manager, _, _ := newTestSettingManager(t)

	got, err := manager.UpdateGeneralSetting(context.Background(), &domains.GeneralSettingUpdate{})

	require.NoError(t, err)
	assert.Equal(t, &domains.GeneralSetting{}, got)
}

func TestSettingManager_ClosedDatabaseMapsErrors(t *testing.T) {
	manager, db, _ := newTestSettingManager(t)
	require.NoError(t, db.Close())

	_, err := manager.GetGeneralSetting(context.Background())
	assert.Equal(t, apperrors.ErrGetSettingsFailed, err)

	value := "gpt-4"
	_, err = manager.UpdateGeneralSetting(context.Background(), &domains.GeneralSettingUpdate{DefaultChatModel: &value})
	assert.Equal(t, apperrors.ErrUpdateSettingsFailed, err)
}
