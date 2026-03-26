package dbmigrator

import (
	"context"
	"errors"
	"fmt"
	"oms_project/internal/infrastructure/omslogger"

	"github.com/golang-migrate/migrate"
	"github.com/golang-migrate/migrate/database/postgres"
	"github.com/golang-migrate/migrate/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	pgxstdlib "github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"
)

type migrateLogger struct {
	logger *zap.Logger
}

func (ml migrateLogger) Printf(format string, v ...any) {
	l, _ := zap.NewStdLogAt(ml.logger, zap.InfoLevel)
	l.Printf(format, v...)
}

func (migrateLogger) Verbose() bool {
	return true
}

type migrator struct {
	m *migrate.Migrate
}

func newMigrator(ctx context.Context, dbConn *pgxpool.Pool, migrationsPath string) (*migrator, error) {
	dbDriver, err := postgres.WithInstance(pgxstdlib.OpenDBFromPool(dbConn), &postgres.Config{}) //nolint:exhaustruct
	if err != nil {
		omslogger.OtelZapLoggerFromContext(ctx).Error("instance error", zap.Error(err))

		return nil, fmt.Errorf("newMigrator: postgres.WithInstance: %w", err)
	}

	fileSource, err := (&file.File{}).Open(migrationsPath)
	if err != nil {
		omslogger.OtelZapLoggerFromContext(ctx).Error("opening file error", zap.Error(err))

		return nil, fmt.Errorf("newMigrator: fileSource.Open: %w", err)
	}

	m, err := migrate.NewWithInstance("file", fileSource, dbConn.Config().ConnConfig.Database, dbDriver)
	if err != nil {
		omslogger.OtelZapLoggerFromContext(ctx).Error("migrate error", zap.Error(err))

		return nil, fmt.Errorf("newMigrator: migrate.NewWithInstance: %w", err)
	}

	m.Log = migrateLogger{logger: omslogger.OtelZapLoggerFromContext(ctx).ZapLogger()}

	return &migrator{
		m: m,
	}, nil
}

func (mg *migrator) Up(ctx context.Context) error {
	defer func() {
		sourceErr, dbErr := mg.m.Close()
		if sourceErr != nil {
			omslogger.OtelZapLoggerFromContext(ctx).Error("migrate up close source", zap.Error(sourceErr))
		}

		if dbErr != nil {
			omslogger.OtelZapLoggerFromContext(ctx).Error("migrate up close database close", zap.Error(sourceErr))
		}
	}()

	if err := mg.m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		omslogger.OtelZapLoggerFromContext(ctx).Error("up error", zap.Error(err))

		return fmt.Errorf("migrator.Up : %w", err)
	}

	omslogger.OtelZapLoggerFromContext(ctx).Info("migrate up done with success")

	return nil
}

func (mg *migrator) down(ctx context.Context) error {
	defer func() {
		sourceErr, dbErr := mg.m.Close()
		if sourceErr != nil {
			omslogger.OtelZapLoggerFromContext(ctx).Error("migrate up close source", zap.Error(sourceErr))
		}

		if dbErr != nil {
			omslogger.OtelZapLoggerFromContext(ctx).Error("migrate up close database close", zap.Error(sourceErr))
		}
	}()

	if err := mg.m.Down(); err != nil {
		omslogger.OtelZapLoggerFromContext(ctx).Error("down error", zap.Error(err))

		return fmt.Errorf("migrator.Down : %w", err)
	}

	omslogger.OtelZapLoggerFromContext(ctx).Info("migrate down done with success")

	return nil
}
