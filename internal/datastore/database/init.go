package database

import (
	"context"
	"database/sql"
	"net/url"

	"github.com/smtdfc/nagare/core/datastore/database/models"
	"github.com/smtdfc/nagare/core/datastore/filesystem"
	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"github.com/uptrace/bun/driver/sqliteshim"
)

func ensureColumns(ctx context.Context, db *bun.DB, table string, columns map[string]string) error {
	for name, definition := range columns {
		var count int
		err := db.NewRaw("SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?", table, name).Scan(ctx, &count)
		if err != nil {
			return err
		}
		if count > 0 {
			continue
		}

		_, err = db.ExecContext(ctx, "ALTER TABLE "+table+" ADD COLUMN "+name+" "+definition)
		if err != nil {
			return err
		}
	}
	return nil
}

func RunMigration(db *bun.DB) error {
	ctx := context.Background()
	models := []interface{}{
		(*models.ModelProvider)(nil),
		(*models.Session)(nil),
		(*models.Message)(nil),
		(*models.KV)(nil),
		(*models.Plugin)(nil),
		(*models.CronJob)(nil),
	}

	for _, model := range models {
		_, err := db.NewCreateTable().
			Model(model).
			IfNotExists().
			Exec(ctx)
		if err != nil {
			return err
		}
	}

	return ensureColumns(ctx, db, "sessions", map[string]string{
		"current_model":    "VARCHAR",
		"current_provider": "uuid",
		"channel_id":       "VARCHAR NOT NULL DEFAULT ''",
	})
}

// @Injectable
func InitDatabase(paths *filesystem.DataPaths) (*bun.DB, error) {
	if paths == nil || paths.MainDatabaseFile == "" {
		return nil, apperrors.ErrDatabasePathEmpty
	}

	dsn := url.URL{
		Scheme:   "file",
		Path:     paths.MainDatabaseFile,
		RawQuery: "cache=shared&mode=rwc",
	}

	sqldb, err := sql.Open(sqliteshim.ShimName, dsn.String())
	if err != nil {
		return nil, err
	}

	db := bun.NewDB(sqldb, sqlitedialect.New())

	err = RunMigration(db)
	if err != nil {
		return nil, err
	}

	return db, nil
}
