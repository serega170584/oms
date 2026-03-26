package metrics

import (
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

var camundaMessageLabels = []string{"message", "status", "order_type"}

func NewCamundaMessageLabels(message, status, orderType string) prometheus.Labels {
	return prometheus.Labels{
		camundaMessageLabels[0]: message,
		camundaMessageLabels[1]: status,
		camundaMessageLabels[2]: strings.ToUpper(orderType),
	}
}
