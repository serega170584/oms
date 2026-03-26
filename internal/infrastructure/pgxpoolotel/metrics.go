package pgxpoolotel

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type dbStatsInstruments struct {
	acquireCount            metric.Int64ObservableCounter
	acquireDuration         metric.Int64ObservableCounter
	acquiredConns           metric.Int64ObservableGauge
	canceledAcquireCount    metric.Int64ObservableCounter
	constructingConns       metric.Int64ObservableGauge
	emptyAcquireCount       metric.Int64ObservableCounter
	idleConns               metric.Int64ObservableGauge
	maxConns                metric.Int64ObservableGauge
	totalConns              metric.Int64ObservableGauge
	newConnsCount           metric.Int64ObservableCounter
	maxLifetimeDestroyCount metric.Int64ObservableCounter
	maxIdleDestroyCount     metric.Int64ObservableCounter
}

func newDBStatsInstruments(meter metric.Meter) (*dbStatsInstruments, error) {
	var (
		instruments dbStatsInstruments
		err         error
	)

	if instruments.acquireCount, err = meter.Int64ObservableCounter(
		"pgxpool_acquire_count",
		metric.WithDescription("Cumulative count of successful acquires from the pool"),
	); err != nil {
		return nil, fmt.Errorf("failed to create acquireCount instrument, %w", err)
	}

	if instruments.acquireDuration, err = meter.Int64ObservableCounter(
		"pgxpool_acquire_duration_ms",
		metric.WithDescription("Total duration of all successful acquires from the pool in milliseconds"),
	); err != nil {
		return nil, fmt.Errorf("failed to create acquireDuration instrument, %w", err)
	}

	if instruments.acquiredConns, err = meter.Int64ObservableGauge(
		"pgxpool_acquired_conns",
		metric.WithDescription("Number of currently acquired connections in the pool"),
	); err != nil {
		return nil, fmt.Errorf("failed to create acquiredConns instrument, %w", err)
	}

	if instruments.canceledAcquireCount, err = meter.Int64ObservableCounter(
		"pgxpool_canceled_acquire_count",
		metric.WithDescription("Cumulative count of acquires from the pool that were canceled by a context"),
		metric.WithUnit("ms"),
	); err != nil {
		return nil, fmt.Errorf("failed to create canceledAcquireCount instrument, %w", err)
	}

	if instruments.constructingConns, err = meter.Int64ObservableGauge(
		"pgxpool_constructing_conns",
		metric.WithDescription("Number of conns with construction in progress in the pools"),
	); err != nil {
		return nil, fmt.Errorf("failed to create constructingConns instrument, %w", err)
	}

	if instruments.emptyAcquireCount, err = meter.Int64ObservableCounter(
		"pgxpool_empty_acquire",
		metric.WithDescription(
			"Cumulative count of successful acquires from the pool that waited for a resource to be released or "+
				"constructed because the pool was empty"),
	); err != nil {
		return nil, fmt.Errorf("failed to create emptyAcquireCount instrument, %w", err)
	}

	if instruments.idleConns, err = meter.Int64ObservableGauge(
		"pgxpool_idle_conns",
		metric.WithDescription("Number of currently idle conns in the pool"),
	); err != nil {
		return nil, fmt.Errorf("failed to create idleConns instrument, %w", err)
	}

	if instruments.maxConns, err = meter.Int64ObservableGauge(
		"pgxpool_max_conns",
		metric.WithDescription("Maximum size of the pool"),
	); err != nil {
		return nil, fmt.Errorf("failed to create maxConns instrument, %w", err)
	}

	if instruments.totalConns, err = meter.Int64ObservableGauge(
		"pgxpool_total_conns",
		metric.WithDescription("Total number of resources currently in the pool. The value is the sum of "+
			"ConstructingConns, AcquiredConns, and IdleConns"),
	); err != nil {
		return nil, fmt.Errorf("failed to create totalConns instrument, %w", err)
	}

	if instruments.newConnsCount, err = meter.Int64ObservableCounter(
		"pgxpool_new_conns_count",
		metric.WithDescription("Cumulative count of new connections opened"),
	); err != nil {
		return nil, fmt.Errorf("failed to create newConnsCount instrument, %w", err)
	}

	if instruments.maxLifetimeDestroyCount, err = meter.Int64ObservableCounter(
		"pgxpool_max_lifetime_destroy_count",
		metric.WithDescription("Cumulative count of connections destroyed because they exceeded MaxConnLifetime"),
	); err != nil {
		return nil, fmt.Errorf("failed to create maxLifetimeDestroyCount instrument, %w", err)
	}

	if instruments.maxIdleDestroyCount, err = meter.Int64ObservableCounter(
		"pgxpool_max_idle_destroy_count",
		metric.WithDescription("Cumulative count of connections destroyed because they exceeded MaxConnIdleTime"),
	); err != nil {
		return nil, fmt.Errorf("failed to create maxIdleDestroyCount instrument, %w", err)
	}

	return &instruments, nil
}

func registerDBStatsMetrics(db *pgxpool.Pool, attrs ...attribute.KeyValue) error {
	meter := otel.Meter("pgxpool")

	instruments, err := newDBStatsInstruments(meter)
	if err != nil {
		return err
	}

	_, err = meter.RegisterCallback(func(_ context.Context, observer metric.Observer) error {
		dbStats := db.Stat()

		recordDBStatsMetrics(dbStats, instruments, observer, attrs...)
		return nil
	}, instruments.acquireCount,
		instruments.acquireDuration,
		instruments.acquiredConns,
		instruments.canceledAcquireCount,
		instruments.constructingConns,
		instruments.emptyAcquireCount,
		instruments.idleConns,
		instruments.maxConns,
		instruments.totalConns,
		instruments.newConnsCount,
		instruments.maxLifetimeDestroyCount,
		instruments.maxIdleDestroyCount,
	)
	if err != nil {
		return err
	}
	return nil
}

func recordDBStatsMetrics(
	dbStats *pgxpool.Stat, instruments *dbStatsInstruments, observer metric.Observer, attrs ...attribute.KeyValue,
) {
	observer.ObserveInt64(instruments.acquireCount,
		dbStats.AcquireCount(),
		metric.WithAttributes(attrs...),
	)
	observer.ObserveInt64(instruments.acquireDuration,
		dbStats.AcquireDuration().Milliseconds(),
		metric.WithAttributes(attrs...),
	)
	observer.ObserveInt64(instruments.acquiredConns,
		int64(dbStats.AcquiredConns()),
		metric.WithAttributes(attrs...),
	)
	observer.ObserveInt64(instruments.canceledAcquireCount,
		dbStats.CanceledAcquireCount(),
		metric.WithAttributes(attrs...),
	)
	observer.ObserveInt64(instruments.constructingConns,
		int64(dbStats.ConstructingConns()),
		metric.WithAttributes(attrs...),
	)
	observer.ObserveInt64(instruments.emptyAcquireCount,
		dbStats.EmptyAcquireCount(),
		metric.WithAttributes(attrs...),
	)
	observer.ObserveInt64(instruments.idleConns,
		int64(dbStats.IdleConns()),
		metric.WithAttributes(attrs...),
	)
	observer.ObserveInt64(instruments.maxConns,
		int64(dbStats.MaxConns()),
		metric.WithAttributes(attrs...),
	)
	observer.ObserveInt64(instruments.totalConns,
		int64(dbStats.TotalConns()),
		metric.WithAttributes(attrs...),
	)
	observer.ObserveInt64(instruments.newConnsCount,
		dbStats.NewConnsCount(),
		metric.WithAttributes(attrs...),
	)
	observer.ObserveInt64(instruments.maxLifetimeDestroyCount,
		dbStats.MaxLifetimeDestroyCount(),
		metric.WithAttributes(attrs...),
	)
	observer.ObserveInt64(instruments.maxIdleDestroyCount,
		dbStats.MaxIdleDestroyCount(),
		metric.WithAttributes(attrs...),
	)
}
