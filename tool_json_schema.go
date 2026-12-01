package agentsdk

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"time"
)

// toolJSONSchemaForGoValue derives the executable input contract sent to a
// model for tool calling. This is runtime protocol data, not API
// documentation; it intentionally stays local to the Agent SDK.
func toolJSONSchemaForGoValue(value any) map[string]any {
	state := &toolJSONSchemaState{stack: map[reflect.Type]bool{}}
	var schema map[string]any
	if value == nil {
		schema = state.jsonValueReference()
	} else {
		schema = toolJSONSchemaForGoType(reflect.TypeOf(value), state)
	}
	if state.generic {
		schema["$defs"] = map[string]any{"jsonValue": toolJSONValueDefinition()}
	}
	return schema
}

type toolJSONSchemaState struct {
	stack   map[reflect.Type]bool
	generic bool
}

func (s *toolJSONSchemaState) jsonValueReference() map[string]any {
	s.generic = true
	return map[string]any{"$ref": "#/$defs/jsonValue"}
}

// JSON values carried inside structured-input and verification envelopes are
// explicit recursive unions, not the unconstrained {} schema. Their semantic
// contract is supplied alongside them and compiled again by Agent before use.
func toolJSONValueDefinition() map[string]any {
	reference := func() map[string]any { return map[string]any{"$ref": "#/$defs/jsonValue"} }
	return map[string]any{"oneOf": []any{
		map[string]any{"type": "null"},
		map[string]any{"type": "boolean"},
		map[string]any{"type": "number"},
		map[string]any{"type": "string", "maxLength": 16384},
		map[string]any{"type": "array", "maxItems": 1024, "items": reference()},
		map[string]any{"type": "object", "maxProperties": 256, "additionalProperties": reference()},
	}}
}

func toolJSONSchemaForGoType(value reflect.Type, state *toolJSONSchemaState) map[string]any {
	for value.Kind() == reflect.Pointer {
		value = value.Elem()
	}
	if value == reflect.TypeOf(time.Time{}) {
		return map[string]any{"type": "string", "format": "date-time"}
	}
	if value == reflect.TypeOf(json.RawMessage{}) {
		return state.jsonValueReference()
	}
	switch value.Kind() {
	case reflect.String:
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Interface:
		return state.jsonValueReference()
	case reflect.Slice, reflect.Array:
		return map[string]any{"type": "array", "items": toolJSONSchemaForGoType(value.Elem(), state)}
	case reflect.Map:
		return map[string]any{"type": "object", "additionalProperties": toolJSONSchemaForGoType(value.Elem(), state)}
	case reflect.Struct:
		if state.stack[value] {
			return map[string]any{"type": "object"}
		}
		state.stack[value] = true
		defer delete(state.stack, value)
		properties := map[string]any{}
		required := []string{}
		for index := 0; index < value.NumField(); index++ {
			field := value.Field(index)
			if field.PkgPath != "" {
				continue
			}
			tag := field.Tag.Get("json")
			name, options, _ := strings.Cut(tag, ",")
			if name == "-" {
				continue
			}
			if name == "" {
				name = field.Name
			}
			properties[name] = toolJSONSchemaForGoType(field.Type, state)
			if !strings.Contains(options, "omitempty") {
				required = append(required, name)
			}
		}
		sort.Strings(required)
		result := map[string]any{"type": "object", "properties": properties, "additionalProperties": false}
		if len(required) != 0 {
			result["required"] = required
		}
		return result
	default:
		return state.jsonValueReference()
	}
}
