package camunda

import (
	"context"
	"fmt"
	"net/http"
	"oms_project/internal/infrastructure/omslogger"
	"oms_project/internal/pkg/camunda/interceptor"
	"oms_project/internal/pkg/camunda/metrics"
	"oms_project/internal/pkg/camunda/tracing"
	"strconv"

	camundaclientgo "github.com/citilinkru/camunda-client-go/v3"
	"github.com/citilinkru/camunda-client-go/v3/processor"
	"go.uber.org/zap"
)

type Camunda interface {
	AddNewProcessor(processName Process, maxParallelTaskPerHandler int) *processor.Processor
	ProcessDeploy(deployment camundaclientgo.ReqDeploymentCreate) error
	SendMessage(ctx context.Context, orderID, orderType string, messageType MessageType, outputVariables OutputVariablesMap) error
	IsProcessInstanceExists(processName Process, orderID string) (bool, error)
	GetInstancesList(processName Process, orderID string) ([]*camundaclientgo.ResProcessInstance, error)
	GetInstanceID(processName Process, orderID string) (string, error)
	GetProcessInstancesInfo(processDefinitionKeys []string, processInstanceIDs []string) ([]*camundaclientgo.ResProcessInstance, error)
	IsProcessInstanceExistsForAnyProcess(orderID string, processNames ...Process) (bool, error)
	StartProcessInstance(ctx context.Context, orderID string, processName Process, variables OutputVariablesMap) (string, error)
}

type camunda struct {
	config *Config
	client *camundaclientgo.Client
	logger func(err error)
}

func New(ctx context.Context, cfg *Config) *camunda {
	client := camundaclientgo.NewClient(camundaclientgo.ClientOptions{ //nolint:exhaustruct
		EndpointUrl: cfg.Address + "/engine-rest",
		ApiUser:     cfg.APIUser,
		ApiPassword: cfg.APIPassword,
		Timeout:     cfg.Timeout,
	})

	client.SetCustomTransport(&interceptor.RoundTripper{
		Proxied: http.DefaultTransport,
	})

	return &camunda{
		client: client,
		logger: func(err error) {
			omslogger.OtelZapLoggerFromContext(ctx).Error(err.Error())
		},
		config: cfg,
	}
}

func (c *camunda) AddNewProcessor(processName Process, maxParallelTaskPerHandler int) *processor.Processor {
	proc := processor.NewProcessor(c.client, &processor.Options{ //nolint:exhaustruct
		WorkerId:                  string(processName),
		LockDuration:              c.config.ProcessLockDuration,
		MaxTasks:                  c.config.ProcessMaxTasks,
		MaxParallelTaskPerHandler: maxParallelTaskPerHandler,
		LongPollingTimeout:        c.config.ProcessAsyncResponseTimeout,
	}, c.logger)

	return proc
}

func (c *camunda) StartProcessInstance(
	ctx context.Context,
	orderID string,
	processName Process,
	variables OutputVariablesMap,
) (string, error) {
	ctx, span := tracing.CamundaTracer.Start(ctx, "StartProcessInstance", tracing.CamundaSpanAttributes(orderID)...)
	defer span.End()

	omslogger.OtelZapLoggerFromContext(ctx).Info(
		"camunda StartProcessInstance",
		zap.String("processName", string(processName)),
		zap.String("orderID", orderID),
		zap.String("plugin", "camunda_client"),
		zap.Any("variables", variables),
	)

	result, err := c.client.ProcessDefinition.StartInstance(
		camundaclientgo.QueryProcessDefinitionBy{Key: processName.PointerString()}, //nolint:exhaustruct
		camundaclientgo.ReqStartInstance{ //nolint:exhaustruct
			BusinessKey: &orderID,
			Variables:   variables.toCamundaVariablesMap(),
		},
	)

	tracing.SetStatus(span, err)

	if err != nil {
		return "", fmt.Errorf("couldn't start process with name %q: %w", processName, err)
	}

	return result.Id, nil
}

func (c *camunda) IsProcessInstanceExists(processName Process, orderID string) (bool, error) {
	count, err := c.client.ProcessInstance.GetCountPost(camundaclientgo.ReqProcessInstanceQuery{ //nolint:exhaustruct
		BusinessKey:          &orderID,
		ProcessDefinitionKey: processName.PointerString(),
	})

	if err != nil {
		return false, fmt.Errorf("failed to get info from camunda: %w", err)
	}

	return count > 0, nil
}

func (c *camunda) IsProcessInstanceExistsForAnyProcess(orderID string, processNames ...Process) (bool, error) {
	processNamesString := make([]string, 0, len(processNames))

	for _, proc := range processNames {
		processNamesString = append(processNamesString, proc.String())
	}

	count, err := c.client.ProcessInstance.GetCountPost(camundaclientgo.ReqProcessInstanceQuery{ //nolint:exhaustruct
		BusinessKey:            &orderID,
		ProcessDefinitionKeyIn: processNamesString,
	})

	if err != nil {
		return false, fmt.Errorf("failed to get info from camunda: %w", err)
	}

	return count > 0, nil
}

func (c *camunda) GetProcessInstancesInfo(
	processDefinitionKeys,
	processInstanceIDs []string,
) ([]*camundaclientgo.ResProcessInstance, error) {
	processesInfo, err := c.client.ProcessInstance.GetListPost(
		map[string]string{
			"firstResult": "0",
			"maxResults":  strconv.Itoa(len(processInstanceIDs)),
		},
		camundaclientgo.ReqProcessInstanceQuery{ //nolint:exhaustruct
			ProcessInstanceIds:     processInstanceIDs,
			ProcessDefinitionKeyIn: processDefinitionKeys,
		},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get info for processes from camunda: %w", err)
	}

	return processesInfo, nil
}

func (c *camunda) IsProcessInstanceExistsByInstanceID(processName Process, processInstanceID string) (bool, error) {
	count, err := c.client.ProcessInstance.GetCountPost(camundaclientgo.ReqProcessInstanceQuery{ //nolint:exhaustruct
		ProcessInstanceIds:   []string{processInstanceID},
		ProcessDefinitionKey: processName.PointerString(),
	})

	if err != nil {
		return false, fmt.Errorf("failed to get info from camunda: %w", err)
	}

	return count > 0, nil
}

func (c *camunda) GetInstancesList(processName Process, orderID string) ([]*camundaclientgo.ResProcessInstance, error) {
	res, err := c.client.ProcessInstance.GetList(map[string]string{
		"businessKey":          orderID,
		"processDefinitionKey": *processName.PointerString(),
	})

	if err != nil {
		return res, fmt.Errorf("failed to get info from camunda: %w", err)
	}

	return res, nil
}

func (c *camunda) GetInstanceID(processName Process, orderID string) (string, error) {
	instances, err := c.GetInstancesList(processName, orderID)
	if err != nil {
		return "", err
	}

	if len(instances) == 0 {
		return "", fmt.Errorf("no instances found for process name %q, orderID %q", processName, orderID)
	}

	return instances[0].Id, nil
}

func (c *camunda) ProcessDeploy(deployment camundaclientgo.ReqDeploymentCreate) error {
	_, err := c.client.Deployment.Create(deployment)
	if err != nil {
		return fmt.Errorf("error deploy process with name %s: %w", deployment.DeploymentName, err)
	}

	return nil
}

func (c *camunda) ProcessDelete(by camundaclientgo.QueryProcessDefinitionBy, query map[string]string) error {
	err := c.client.ProcessDefinition.Delete(by, query)
	if err != nil {
		return fmt.Errorf("ProcessDelete: %w", err)
	}

	return nil
}

func (c *camunda) GetAllProcesses(query map[string]string) ([]*camundaclientgo.ResProcessDefinition, error) {
	resProcess, err := c.client.ProcessDefinition.GetList(query)
	if err != nil {
		return nil, fmt.Errorf("GetAllProcesses: %w", err)
	}

	return resProcess, nil
}

func (c *camunda) SendMessage(
	ctx context.Context,
	orderID string,
	orderType string,
	messageType MessageType,
	outputVariables OutputVariablesMap,
) error {
	ctx, span := tracing.CamundaTracer.Start(ctx, "SendMessage", tracing.CamundaSpanAttributes(orderID)...)
	defer span.End()

	status := "success"

	omslogger.OtelZapLoggerFromContext(ctx).Info(
		"camunda SendMessage started",
		zap.String("orderID", orderID),
		zap.String("plugin", "camunda_client"),
		zap.String("messageName", string(messageType)),
		zap.Any("outputVariables", outputVariables.toCamundaVariablesMap()),
	)

	err := c.client.Message.SendMessage(&camundaclientgo.ReqMessage{
		BusinessKey:      orderID,
		MessageName:      string(messageType),
		ProcessVariables: outputVariables.toCamundaVariablesMap(),
	})

	tracing.SetStatus(span, err)

	defer func() {
		omslogger.OtelZapLoggerFromContext(ctx).Info(
			"camunda SendMessage finished",
			zap.String("orderID", orderID),
			zap.String("plugin", "camunda_client"),
			zap.String("messageName", string(messageType)),
			zap.String("status", status),
			zap.Error(err),
		)

		metrics.GetCamundaMetrics().CamundaMessageStatusInc(metrics.NewCamundaMessageLabels(string(messageType), status, orderType))
	}()

	if err != nil {
		status = "failed"

		return fmt.Errorf("failed to send message %q for order %q: %w", string(messageType), orderID, err)
	}

	return nil
}
