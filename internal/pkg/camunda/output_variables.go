package camunda

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	camundaclientgo "github.com/citilinkru/camunda-client-go/v3"
)

type CamundaVariable interface {
	toCamundaVariable() camundaclientgo.Variable
	toRawValue() any
}

type (
	OutputVariableName string
	OutputVariablesMap map[OutputVariableName]CamundaVariable
)

func (ovm *OutputVariablesMap) Scan(val any) error {
	var data []byte

	switch v := val.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("unsupported type: %T", v)
	}

	var rawMap map[string]any

	err := json.Unmarshal(data, &rawMap)
	if err != nil {
		return fmt.Errorf("unmarshal data: %w", err)
	}

	*ovm = make(OutputVariablesMap, len(rawMap))

	for k, v := range rawMap {
		var cVariable CamundaVariable

		switch val := v.(type) {
		case int64:
			cVariable = Int(val)
		case float64:
			cVariable = Int(int64(val))
		case time.Time:
			cVariable = Date(val)
		case bool:
			cVariable = Bool(val)
		case string:
			cVariable = String(val)
		default:
			return fmt.Errorf("unsupported variable type: %T", val)
		}

		(*ovm)[OutputVariableName(k)] = cVariable
	}

	return nil
}

func (ovm OutputVariablesMap) Value() (driver.Value, error) {
	rawMap := make(map[string]any, len(ovm))

	for k, v := range ovm {
		rawMap[k.String()] = v.toRawValue()
	}

	val, err := json.Marshal(rawMap)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal DBOrderBonus: %w", err)
	}

	return val, nil
}

// ---------------- Camunda String ----------------
type stringCamunda struct {
	value string
}

func String(v string) *stringCamunda {
	return &stringCamunda{value: v}
}

func (sc *stringCamunda) toCamundaVariable() camundaclientgo.Variable {
	return camundaclientgo.Variable{Value: sc.value, Type: "string"} //nolint:exhaustruct
}

func (sc *stringCamunda) toRawValue() any {
	return sc.value
}

// ---------------- Camunda Bool ----------------
type boolCamunda struct {
	value bool
}

func Bool(v bool) *boolCamunda {
	return &boolCamunda{value: v}
}

func (sc *boolCamunda) toCamundaVariable() camundaclientgo.Variable {
	return camundaclientgo.Variable{Value: sc.value, Type: "boolean"} //nolint:exhaustruct
}

func (sc *boolCamunda) toRawValue() any {
	return sc.value
}

// ---------------- Camunda Int ----------------
type intCamunda struct {
	value int64
}

func Int(v int64) *intCamunda {
	return &intCamunda{value: v}
}

func (sc *intCamunda) toCamundaVariable() camundaclientgo.Variable {
	return camundaclientgo.Variable{Value: sc.value, Type: "long"} //nolint:exhaustruct
}

func (sc *intCamunda) toRawValue() any {
	return sc.value
}

// ---------------- Camunda Date ----------------
type dateCamunda struct {
	value time.Time
}

func Date(v time.Time) *dateCamunda {
	return &dateCamunda{value: v}
}

func (sc *dateCamunda) toCamundaVariable() camundaclientgo.Variable {
	return camundaclientgo.Variable{Value: sc.value.UTC().Format(camundaclientgo.DefaultDateTimeFormat), Type: "date"} //nolint:exhaustruct
}

func (sc *dateCamunda) toRawValue() any {
	return sc.value
}

// ---------------- Output variable map to camunda variable map ----------------
func (ovm OutputVariablesMap) toCamundaVariablesMap() *map[string]camundaclientgo.Variable {
	camundaVariableMap := make(map[string]camundaclientgo.Variable, len(ovm))

	for k, v := range ovm {
		camundaVariableMap[k.String()] = v.toCamundaVariable()
	}

	return &camundaVariableMap
}

// ---------------- OutputVariableName to string name ----------------
func (ov OutputVariableName) String() string {
	return string(ov)
}
