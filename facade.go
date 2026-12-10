
package database

import (
	"context"
	"fmt"

	"lingoway/internal/config"

	"gorm.io/gorm"
)

// InitializeDatabase объединяет открытие подключения и миграцию базы данных.
func InitializeDatabase(ctx context.Context, cfg config.Config) (*gorm.DB, error) {
	db, err := Open(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if !cfg.Database.AutoMigrate {
		return db, nil
	}

	migrationCtx, cancel := context.WithTimeout(ctx, cfg.Database.MigrationTimeout)
	defer cancel()

	if err := Migrate(migrationCtx, db); err != nil {
		sqlDB, poolErr := db.DB()
		if poolErr == nil && sqlDB != nil {
			_ = sqlDB.Close()
		}

		return nil, fmt.Errorf("migrate database: %w", err)
	}

	return db, nil
}
