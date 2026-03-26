package formatters

import (
	"oms_project/internal/config"
	"oms_project/internal/pkg/camunda"
)

func ProjectOMSConfigToCamundaConfig(cfg *config.CamundaConfig) *camunda.Config {
	return &camunda.Config{
		IsDeployChangedOnly:         cfg.IsDeployChangedOnly,
		Address:                     cfg.Address,
		APIUser:                     cfg.APIUser,
		APIPassword:                 cfg.APIPassword,
		ProcessMaxTasks:             cfg.ProcessMaxTasks,
		Timeout:                     cfg.Timeout,
		ProcessLockDuration:         cfg.ProcessLockDuration,
		ProcessAsyncResponseTimeout: cfg.ProcessAsyncResponseTimeout,
	}
}
