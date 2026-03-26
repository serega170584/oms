package config

import (
	"fmt"
	"os"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type OMSConfig struct {
	Hostname    string `envconfig:"OMS_SERVER_HOSTNAME"`
	ServiceName string `envconfig:"OMS_SERVER_SERVICE_NAME"`
}

type DBConfig struct {
	MasterDBConfig
}

type DBCommonConfig struct {
	Retries      uint8 `envconfig:"OMS_DB_MAX_RETRIES" default:"6"`
	RetryTimeout uint8 `envconfig:"OMS_DB_MAX_RETRY_TIMEOUT" default:"5"`
}

type MasterDBConfig struct {
	DBCommonConfig
	Host          string `envconfig:"OMS_DB_MASTER_HOST" required:"true"`
	Port          string `envconfig:"OMS_DB_MASTER_PORT" required:"true"`
	Name          string `envconfig:"OMS_DB_MASTER_DB_NAME" required:"true"`
	User          string `envconfig:"OMS_DB_MASTER_USER" required:"true"`
	Password      string `envconfig:"OMS_DB_MASTER_PASSWORD" required:"true"`
	ConnName      string `envconfig:"OMS_DB_MASTER_CONNECTION_NAME" default:"oms_service_master"`
	MigrationPath string `envconfig:"MIGRATE_PATH" default:"file:///migrations"`
}

type CamundaConfig struct {
	IsDeployChangedOnly              bool          `envconfig:"OMS_CAMUNDA_DEPLOY_CHANGED_ONLY" default:"true"`
	Address                          string        `envconfig:"OMS_CAMUNDA_ADDRESS" required:"true"`
	APIUser                          string        `envconfig:"OMS_CAMUNDA_API_USER" default:"demo"`
	APIPassword                      string        `envconfig:"OMS_CAMUNDA_API_PASSWORD" default:"demo"`
	ProcessMaxTasks                  int           `envconfig:"OMS_CAMUNDA_PROCESS_MAX_TASKS" default:"40"`
	Timeout                          time.Duration `envconfig:"OMS_CAMUNDA_TIMEOUT" default:"10s"`
	ProcessLockDuration              time.Duration `envconfig:"OMS_CAMUNDA_PROCESS_LOCK_DURATION" default:"30s"`
	ProcessAsyncResponseTimeout      time.Duration `envconfig:"OMS_CAMUNDA_PROCESS_ASYNC_RESPONSE_TIMEOUT" default:"2s"`
	ProcessMaxParallelTaskPerHandler MaxParallelTaskPerHandlerFromCamundaProcess
}

//nolint:lll
type MaxParallelTaskPerHandlerFromCamundaProcess struct {
	CamundaProcessProjectFlow                  int `envconfig:"OMS_CAMUNDA_PROCESS_MAX_PARALLEL_TASKS_PER_HANDLER_FLOW" default:"10"`
	CamundaProcessProjectCancelFlow            int `envconfig:"OMS_CAMUNDA_PROCESS_MAX_PARALLEL_TASKS_PER_HANDLER_CANCEL_FLOW" default:"10"`
	CamundaProcessProjectCollectorFlow         int `envconfig:"OMS_CAMUNDA_PROCESS_MAX_PARALLEL_TASKS_PER_HANDLER_COLLECTOR_FLOW" default:"10"`
	CamundaProcessProjectChangeOrderStatusFlow int `envconfig:"OMS_CAMUNDA_PROCESS_MAX_PARALLEL_TASKS_PER_HANDLER_CHANGE_ORDER_STATUS_FLOW" default:"10"`
	CamundaProcessProjectDepositRequest        int `envconfig:"OMS_CAMUNDA_PROCESS_MAX_PARALLEL_TASKS_PER_HANDLER_DEPOSIT_REQUEST" default:"10"`
	CamundaProcessProjectHoldCancelRequestFlow int `envconfig:"OMS_CAMUNDA_PROCESS_MAX_PARALLEL_TASKS_PER_HANDLER_HOLD_CANCEL_REQUEST_FLOW" default:"10"`
	CamundaProcessProjectRefundFlow            int `envconfig:"OMS_CAMUNDA_PROCESS_MAX_PARALLEL_TASKS_PER_HANDLER_REFUND_FLOW" default:"10"`
	CamundaProcessProjectAttributeRequestFlow  int `envconfig:"OMS_CAMUNDA_PROCESS_MAX_PARALLEL_TASKS_PER_HANDLER_ATTRIBUTE_REQUEST_FLOW" default:"10"`
	CamundaProcessProjectHoldRequestFlow       int `envconfig:"OMS_CAMUNDA_PROCESS_MAX_PARALLEL_TASKS_PER_HANDLER_HOLD_REQUEST" default:"10"`
	CamundaProcessProjectDeliveryFlow          int `envconfig:"OMS_CAMUNDA_PROCESS_MAX_PARALLEL_TASKS_PER_HANDLER_DELIVERY_FLOW" default:"10"`
}

type Config struct {
	OMS      OMSConfig
	DBConfig DBConfig
	Camunda  CamundaConfig
}

func FromEnv() (*Config, error) {
	cfg := new(Config)

	if hostname, err := os.Hostname(); err == nil {
		cfg.OMS.Hostname = hostname
	}

	if err := envconfig.Process("", cfg); err != nil {
		return nil, fmt.Errorf("error while parse env config | %w", err)
	}

	return cfg, nil
}
