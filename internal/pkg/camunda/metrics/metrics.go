package metrics

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type metrics struct {
	// camunda handler
	camundaHandlerDuration *prometheus.HistogramVec
	camundaHandlerActive   *prometheus.GaugeVec
	camundaHandlerStatus   *prometheus.CounterVec
	camundaMessageStatus   *prometheus.CounterVec

	// bpmn models
	httpClientRequestDurationCamunda *prometheus.HistogramVec
}

var (
	camundaMetrics *metrics = nil
	once           sync.Once
)

func GetCamundaMetrics() *metrics {
	once.Do(func() {
		camundaMetrics = &metrics{
			camundaHandlerDuration: promauto.NewHistogramVec(
				// можно использовать как и штучную
				prometheus.HistogramOpts{ //nolint:exhaustruct
					Namespace: "camunda_client",
					Subsystem: "task",
					Name:      "duration_seconds",
					Help:      "The duration of camunda task performance time in seconds",
					Buckets:   prometheus.DefBuckets,
				},
				camundaHandlerLabels,
			),
			camundaHandlerActive: promauto.NewGaugeVec(
				prometheus.GaugeOpts{ //nolint:exhaustruct
					Namespace: "camunda_client",
					Subsystem: "task",
					Name:      "active",
					Help:      "Count of active tasks in work at the moment",
				},
				camundaHandlerLabels,
			),
			camundaHandlerStatus: promauto.NewCounterVec(
				prometheus.CounterOpts{ //nolint:exhaustruct,promlinter
					Namespace: "camunda_client",
					Subsystem: "task",
					Name:      "status",
					Help:      "Status for camunda task (completed, failed)",
				},
				camundaHandlerStatusLabels,
			),
			camundaMessageStatus: promauto.NewCounterVec(
				prometheus.CounterOpts{ //nolint:exhaustruct,promlinter
					Namespace: "camunda_client",
					Subsystem: "message",
					Name:      "status",
					Help:      "Status for camunda message (success, error)",
				},
				camundaMessageLabels,
			),
			httpClientRequestDurationCamunda: promauto.NewHistogramVec(
				prometheus.HistogramOpts{ //nolint:exhaustruct
					Namespace: "camunda_client",
					Subsystem: "http",
					Name:      "request_duration",
					Help:      "The duration of camunda http client requests in seconds",
					Buckets:   prometheus.DefBuckets,
				},
				httpClientLabels,
			),
		}
	})

	return camundaMetrics
}

func (m *metrics) CamundaHandlerTotalReqCountInc(labels prometheus.Labels, duration time.Duration) {
	m.camundaHandlerDuration.With(labels).Observe(duration.Seconds())
}

func (m *metrics) CamundaHandlerTotalActiveInc(labels prometheus.Labels) {
	m.camundaHandlerActive.With(labels).Inc()
}

func (m *metrics) CamundaHandlerTotalActiveDec(labels prometheus.Labels) {
	m.camundaHandlerActive.With(labels).Dec()
}

func (m *metrics) CamundaHandlerStatusInc(labels prometheus.Labels) {
	m.camundaHandlerStatus.With(labels).Inc()
}

func (m *metrics) CamundaMessageStatusInc(labels prometheus.Labels) {
	m.camundaMessageStatus.With(labels).Inc()
}

func (m *metrics) HTTPClientRequestsCamundaInc(labels map[string]string, duration time.Duration) {
	m.httpClientRequestDurationCamunda.With(labels).Observe(duration.Seconds())
}
