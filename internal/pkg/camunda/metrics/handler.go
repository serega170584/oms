package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var camundaHandlerLabels = []string{"task_name", "process_name"}

func NewCamundaHandlerLabels(taskName, processName string) prometheus.Labels {
	return prometheus.Labels{
		camundaHandlerLabels[0]: taskName,
		camundaHandlerLabels[1]: processName,
	}
}

var camundaHandlerStatusLabels = []string{"task_name", "process_name", "status"}

func NewCamundaHandleStatusLabels(taskName, processName, status string) prometheus.Labels {
	return prometheus.Labels{
		camundaHandlerStatusLabels[0]: taskName,
		camundaHandlerStatusLabels[1]: processName,
		camundaHandlerStatusLabels[2]: status,
	}
}
