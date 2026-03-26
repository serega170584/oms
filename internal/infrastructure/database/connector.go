package database

import (
	"context"
	"errors"
	"fmt"
	"oms_project/internal/infrastructure/omslogger"
	"time"

	"github.com/doug-martin/goqu/v9"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	pgxstdlib "github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"

	"oms_project/internal/infrastructure/pgxpoolotel"
)

const checkConnDuration = 10 * time.Second

var (
	errNoConnection        = errors.New("cannot connect to postgres")
	ErrConnectionCancelled = errors.New("connection canceled")
)

func NewConnection(ctx context.Context, cfg *Config) (*pgxpool.Pool, error) {
	databaseURL := fmt.Sprintf("host=%s port=%s dbname=%s user=%s password=%s sslmode=disable",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
		cfg.DBUser,
		cfg.DBPassword,
	)

	conf, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.ParseConfig: %w", err)
	}

	// при работе с PGBouncer обратить внимание сюда
	// https://pkg.go.dev/github.com/jackc/pgx/v5#hdr-PgBouncer
	conf.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	if cfg.Options.SessionAttr != nil {
		conf.ConnConfig.ValidateConnect = cfg.Options.SessionAttr
	}

	conn, err := newConnection(ctx, conf, cfg.Options.Retries, cfg.Options.RetryTimeout)
	if err != nil {
		return nil, fmt.Errorf("newConnection: %w", err)
	}

	go dbAlivePinger(ctx, conn, cfg.ConnName)

	return conn, nil
}

func CloseConnection(conn *pgxpool.Pool) {
	conn.Close()
}

func GetGoqu(conn *pgxpool.Pool) *goqu.Database {
	return goqu.New("postgres", pgxstdlib.OpenDBFromPool(conn))
}

func newConnection(ctx context.Context, source *pgxpool.Config, retries, timeout uint8) (*pgxpool.Pool, error) {
	var err error

	for i := uint8(0); i < retries; i++ {
		conn, cerr := pgxpoolotel.New(ctx, source)
		if cerr == nil {
			return conn, nil
		}

		err = cerr

		select {
		case <-ctx.Done():
			return nil, ErrConnectionCancelled
		case <-time.After(time.Second * time.Duration(timeout)):
		}
	}

	return nil, errors.Join(errNoConnection, err)
}

// dbAlivePinger рутина для замера латенси БД
func dbAlivePinger(ctx context.Context, conn *pgxpool.Pool, whoConnected string) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(checkConnDuration):
		}

		timeStart := time.Now()

		pingErr := conn.Ping(ctx)
		if pingErr != nil {
			omslogger.OtelZapLoggerFromContext(ctx).Error(
				"cannot ping DB",
				zap.String("who", whoConnected),
				zap.Error(pingErr),
			)

			continue
		}

		dbClientLatency.WithLabelValues(whoConnected).Observe(time.Since(timeStart).Seconds())
	}
}
