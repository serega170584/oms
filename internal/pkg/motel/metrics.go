package motel

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	prommetrics "go.opentelemetry.io/otel/exporters/prometheus"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.18.0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

type MetricsPushConfig struct {
	// OTLP Exporter; example: 10.1.30.53:4317
	Endpoint string
	// example: auth-v2
	ServiceName string
	// example: dev
	Environment string
}

type metricsPushClientConfig struct {
	// default 30 seconds
	PushInterval time.Duration

	// default insecure.NewCredentials()
	Cred credentials.TransportCredentials

	// default []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10}
	Buckets []float64
}
type metricsPrometheusClientConfig struct {
	// default []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10}
	Buckets []float64
}

type MetricsPushClientOption func(*metricsPushClientConfig)
type MetricsPrometheusClientOption func(*metricsPrometheusClientConfig)

func WithPushInterval(i time.Duration) MetricsPushClientOption {
	return func(config *metricsPushClientConfig) {
		config.PushInterval = i
	}
}

func WithPushTLS() MetricsPushClientOption {
	return func(config *metricsPushClientConfig) {
		config.Cred = credentials.NewTLS(&tls.Config{}) //nolint:gosec,exhaustruct // берем настройки из OS
	}
}

func WithPushBuckets(buckets []float64) MetricsPushClientOption {
	return func(config *metricsPushClientConfig) {
		config.Buckets = buckets
	}
}

func WithPrometheusBuckets(buckets []float64) MetricsPrometheusClientOption {
	return func(config *metricsPrometheusClientConfig) {
		config.Buckets = buckets
	}
}

var metricsOnce sync.Once

// InitOpentelemetryMetricsPrometheus инициализация OTLP метрик и настройка экспорта в формате prometheus (pull-модель)
func InitOpentelemetryMetricsPrometheus(ctx context.Context, opts ...MetricsPrometheusClientOption) (func(context.Context) error, error) { //nolint:funlen
	var rErr error

	var shutdown = func(ctx context.Context) error { return nil }

	metricsOnce.Do(func() {
		optCfg := metricsPrometheusClientConfig{
			Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
		}

		for _, opt := range opts {
			opt(&optCfg)
		}

		r, err := prommetrics.New(
			prommetrics.WithoutUnits(),
			prommetrics.WithoutCounterSuffixes(),
			prommetrics.WithoutScopeInfo(),
			prommetrics.WithAggregationSelector(
				// see sdkmetric.DefaultAggregationSelector
				func(ik sdkmetric.InstrumentKind) sdkmetric.Aggregation {
					switch ik {
					case sdkmetric.InstrumentKindCounter,
						sdkmetric.InstrumentKindUpDownCounter,
						sdkmetric.InstrumentKindObservableCounter,
						sdkmetric.InstrumentKindObservableUpDownCounter:
						return sdkmetric.AggregationSum{}
					case sdkmetric.InstrumentKindObservableGauge, sdkmetric.InstrumentKindGauge:
						return sdkmetric.AggregationLastValue{}
					case sdkmetric.InstrumentKindHistogram:
						return sdkmetric.AggregationExplicitBucketHistogram{
							Boundaries: optCfg.Buckets,
							NoMinMax:   false,
						}
					}
					panic("unknown instrument kind")
				},
			),
		)
		if err != nil {
			rErr = fmt.Errorf("prometheus exporter init error | %w", err)

			return
		}

		mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(r))

		otel.SetMeterProvider(mp)

		shutdown = func(ctx context.Context) error {
			if err := mp.ForceFlush(ctx); err != nil {
				return err
			}

			if err := mp.Shutdown(ctx); err != nil {
				return err
			}

			return nil
		}
	})

	return shutdown, rErr
}

// InitOpentelemetryMetricsPush инициализация OTLP метрик и конфигурация отправки метрик в otlp-collector по протоколу gRPC (push-модель)
// Можно использовать, например, для отправки метрик из cronjob.
func InitOpentelemetryMetricsPush(ctx context.Context, cfg MetricsPushConfig, opts ...MetricsPushClientOption) (func(context.Context) error, error) { //nolint:funlen
	var rErr error

	var shutdown = func(ctx context.Context) error { return nil }

	metricsOnce.Do(func() {
		optCfg := metricsPushClientConfig{
			PushInterval: 0,
			Cred:         insecure.NewCredentials(),
			Buckets:      []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
		}

		for _, opt := range opts {
			opt(&optCfg)
		}

		conn, err := grpc.NewClient(cfg.Endpoint, grpc.WithTransportCredentials(optCfg.Cred))
		if err != nil {
			rErr = fmt.Errorf("grpc new client error | %w", err)

			return
		}

		r, err := otlpmetricgrpc.New(
			ctx,
			otlpmetricgrpc.WithGRPCConn(conn),
			otlpmetricgrpc.WithAggregationSelector(
				// see sdkmetric.DefaultAggregationSelector
				func(ik sdkmetric.InstrumentKind) sdkmetric.Aggregation {
					switch ik {
					case sdkmetric.InstrumentKindCounter,
						sdkmetric.InstrumentKindUpDownCounter,
						sdkmetric.InstrumentKindObservableCounter,
						sdkmetric.InstrumentKindObservableUpDownCounter:
						return sdkmetric.AggregationSum{}
					case sdkmetric.InstrumentKindObservableGauge, sdkmetric.InstrumentKindGauge:
						return sdkmetric.AggregationLastValue{}
					case sdkmetric.InstrumentKindHistogram:
						return sdkmetric.AggregationExplicitBucketHistogram{
							Boundaries: optCfg.Buckets,
							NoMinMax:   false,
						}
					}
					panic("unknown instrument kind")
				},
			),
		)

		if err != nil {
			rErr = fmt.Errorf("otlp exporter init error | %w", err)

			return
		}

		if optCfg.PushInterval <= time.Second {
			optCfg.PushInterval = 30 * time.Second
		}

		hostname, err := os.Hostname()
		if err != nil {
			rErr = fmt.Errorf("os.Hostname error | %w", err)

			return
		}

		mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(
			sdkmetric.NewPeriodicReader(r, sdkmetric.WithInterval(optCfg.PushInterval)),
		),
			sdkmetric.WithResource(resource.NewWithAttributes(
				semconv.SchemaURL,
				attribute.String("pod", hostname),
				attribute.String("cluster", cfg.Environment),
				attribute.String("container", cfg.ServiceName),
				attribute.String("job", cfg.ServiceName),
				attribute.String("service", cfg.ServiceName),
			)),
		)

		otel.SetMeterProvider(mp)

		shutdown = func(ctx context.Context) error {
			var errs error

			if err := mp.ForceFlush(ctx); err != nil {
				errs = errors.Join(err)
			}

			if err := mp.Shutdown(ctx); err != nil {
				errs = errors.Join(err)
			}

			if err := conn.Close(); err != nil {
				errs = errors.Join(err)
			}

			return errs
		}
	})

	return shutdown, rErr
}
