package database

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	onceMetricsRegister sync.Once
	dbClientLatency     *prometheus.HistogramVec
)

func initDBMetrics() {
	onceMetricsRegister.Do(func() {
		dbClientLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{ //nolint:exhaustruct
			Namespace: "go_db",
			Subsystem: "",
			Name:      "client_latency_seconds",
			Help:      "DB client latency in seconds",
			Buckets:   prometheus.DefBuckets,
		},
			[]string{"db_name"},
		)
	})
}
