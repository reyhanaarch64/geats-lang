package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const mcpProtocolVersion = "2025-11-25"

func mcpModule(runtimeState *moduleRuntime) map[string]interface{} {
	return map[string]interface{}{
		"protocolVersion": mcpProtocolVersion,
		"parse":           mcpParseBuiltin,
		"encode":          mcpEncodeBuiltin,
		"request":         mcpRequestBuiltin,
		"notification":    mcpNotificationBuiltin,
		"response":        mcpResponseBuiltin,
		"error":           mcpErrorBuiltin,
		"read":            mcpReadBuiltin(runtimeState),
		"write":           mcpWriteBuiltin(runtimeState),
		"schema":          mcpSchemaModule(),
	}
}

func mcpParseBuiltin(args []interface{}) (interface{}, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("std.mcp.parse(text) requires exactly 1 argument")
	}
	text, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("std.mcp.parse() argument must be a string")
	}
	var value interface{}
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		var syntaxError *json.SyntaxError
		if errors.As(err, &syntaxError) {
			return nil, fmt.Errorf("invalid JSON-RPC JSON at byte %d: %w", syntaxError.Offset, err)
		}
		return nil, fmt.Errorf("invalid JSON-RPC JSON: %w", err)
	}
	value = normalizeJSONValue(value)
	if _, err := validateMCPMessage(value); err != nil {
		return nil, err
	}
	return value, nil
}

func mcpEncodeBuiltin(args []interface{}) (interface{}, error) {
	if len(args) != 1 {
		return nil, fmt.Errorf("std.mcp.encode(message) requires exactly 1 argument")
	}
	if _, err := validateMCPMessage(args[0]); err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(args[0])
	if err != nil {
		return nil, fmt.Errorf("cannot encode JSON-RPC message: %w", err)
	}
	return string(encoded), nil
}

func mcpRequestBuiltin(args []interface{}) (interface{}, error) {
	if len(args) < 2 || len(args) > 3 {
		return nil, fmt.Errorf("std.mcp.request(id, method, params?) requires 2 or 3 arguments")
	}
	if !validMCPID(args[0]) {
		return nil, fmt.Errorf("std.mcp.request() id must be a string, number, or null")
	}
	method, ok := args[1].(string)
	if !ok || method == "" {
		return nil, fmt.Errorf("std.mcp.request() method must be a non-empty string")
	}
	message := map[string]interface{}{"jsonrpc": "2.0", "id": args[0], "method": method}
	if len(args) == 3 {
		message["params"] = args[2]
	}
	if _, err := validateMCPMessage(message); err != nil {
		return nil, err
	}
	return message, nil
}

func mcpNotificationBuiltin(args []interface{}) (interface{}, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, fmt.Errorf("std.mcp.notification(method, params?) requires 1 or 2 arguments")
	}
	method, ok := args[0].(string)
	if !ok || method == "" {
		return nil, fmt.Errorf("std.mcp.notification() method must be a non-empty string")
	}
	message := map[string]interface{}{"jsonrpc": "2.0", "method": method}
	if len(args) == 2 {
		message["params"] = args[1]
	}
	if _, err := validateMCPMessage(message); err != nil {
		return nil, err
	}
	return message, nil
}

func mcpResponseBuiltin(args []interface{}) (interface{}, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("std.mcp.response(id, result) requires exactly 2 arguments")
	}
	if !validMCPID(args[0]) {
		return nil, fmt.Errorf("std.mcp.response() id must be a string, number, or null")
	}
	message := map[string]interface{}{"jsonrpc": "2.0", "id": args[0], "result": args[1]}
	return message, nil
}

func mcpErrorBuiltin(args []interface{}) (interface{}, error) {
	if len(args) < 3 || len(args) > 4 {
		return nil, fmt.Errorf("std.mcp.error(id, code, message, data?) requires 3 or 4 arguments")
	}
	if !validMCPID(args[0]) {
		return nil, fmt.Errorf("std.mcp.error() id must be a string, number, or null")
	}
	code, ok := mcpErrorCode(args[1])
	if !ok {
		return nil, fmt.Errorf("std.mcp.error() code must be an integer")
	}
	message, ok := args[2].(string)
	if !ok {
		return nil, fmt.Errorf("std.mcp.error() message must be a string")
	}
	errorObject := map[string]interface{}{"code": code, "message": message}
	if len(args) == 4 {
		errorObject["data"] = args[3]
	}
	return map[string]interface{}{"jsonrpc": "2.0", "id": args[0], "error": errorObject}, nil
}

func mcpReadBuiltin(runtimeState *moduleRuntime) func([]interface{}) (interface{}, error) {
	return func(args []interface{}) (interface{}, error) {
		if len(args) != 0 {
			return nil, fmt.Errorf("std.mcp.read() does not accept arguments")
		}
		runtimeState.inputMu.Lock()
		line, readErr := runtimeState.inputReader.ReadString('\n')
		runtimeState.inputMu.Unlock()
		if readErr != nil && readErr != io.EOF {
			return nil, fmt.Errorf("failed to read MCP message: %w", readErr)
		}
		if readErr == io.EOF && line == "" {
			return nil, nil
		}
		line = strings.TrimSuffix(line, "\n")
		line = strings.TrimSuffix(line, "\r")
		return mcpParseBuiltin([]interface{}{line})
	}
}

func mcpWriteBuiltin(runtimeState *moduleRuntime) func([]interface{}) (interface{}, error) {
	return func(args []interface{}) (interface{}, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("std.mcp.write(message) requires exactly 1 argument")
		}
		encoded, err := mcpEncodeBuiltin(args)
		if err != nil {
			return nil, err
		}
		line := encoded.(string) + "\n"
		runtimeState.outputMu.Lock()
		written, writeErr := io.WriteString(runtimeState.stdout, line)
		runtimeState.outputMu.Unlock()
		if writeErr != nil {
			return nil, fmt.Errorf("failed to write MCP message: %w", writeErr)
		}
		if written != len(line) {
			return nil, fmt.Errorf("failed to write MCP message: %w", io.ErrShortWrite)
		}
		return nil, nil
	}
}

func validateMCPMessage(value interface{}) (map[string]interface{}, error) {
	message, ok := value.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid JSON-RPC message: expected an object")
	}
	version, ok := message["jsonrpc"].(string)
	if !ok || version != "2.0" {
		return nil, fmt.Errorf("invalid JSON-RPC message: jsonrpc must be \"2.0\"")
	}
	if rawMethod, hasMethod := message["method"]; hasMethod {
		method, ok := rawMethod.(string)
		if !ok || method == "" {
			return nil, fmt.Errorf("invalid JSON-RPC request: method must be a non-empty string")
		}
		if _, hasID := message["id"]; hasID {
			if !validMCPID(message["id"]) {
				return nil, fmt.Errorf("invalid JSON-RPC request: id must be a string, number, or null")
			}
			if _, hasResult := message["result"]; hasResult {
				return nil, fmt.Errorf("invalid JSON-RPC request: result is not allowed")
			}
			if _, hasError := message["error"]; hasError {
				return nil, fmt.Errorf("invalid JSON-RPC request: error is not allowed")
			}
		} else if _, hasResult := message["result"]; hasResult {
			return nil, fmt.Errorf("invalid JSON-RPC notification: result is not allowed")
		} else if _, hasError := message["error"]; hasError {
			return nil, fmt.Errorf("invalid JSON-RPC notification: error is not allowed")
		}
		if params, hasParams := message["params"]; hasParams {
			if _, ok := params.(map[string]interface{}); !ok {
				if _, ok := arrayValues(params); !ok {
					return nil, fmt.Errorf("invalid JSON-RPC request: params must be an object or array")
				}
			}
		}
		return message, nil
	}
	id, hasID := message["id"]
	if !hasID || !validMCPID(id) {
		return nil, fmt.Errorf("invalid JSON-RPC response: id must be present and be a string, number, or null")
	}
	_, hasResult := message["result"]
	errorValue, hasError := message["error"]
	if hasResult == hasError {
		return nil, fmt.Errorf("invalid JSON-RPC response: exactly one of result or error is required")
	}
	if hasError {
		errorObject, ok := errorValue.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid JSON-RPC error: error must be an object")
		}
		if _, ok := mcpErrorCode(errorObject["code"]); !ok {
			return nil, fmt.Errorf("invalid JSON-RPC error: code must be an integer")
		}
		if _, ok := errorObject["message"].(string); !ok {
			return nil, fmt.Errorf("invalid JSON-RPC error: message must be a string")
		}
	}
	return message, nil
}

func validMCPID(value interface{}) bool {
	if value == nil {
		return true
	}
	_, ok := value.(string)
	return ok || isNumeric(value)
}

func mcpErrorCode(value interface{}) (int, bool) {
	if !isNumeric(value) {
		return 0, false
	}
	number, err := numericValue(value)
	if err != nil {
		return 0, false
	}
	return exactIntFromFloat(number)
}

func mcpSchemaModule() map[string]interface{} {
	return map[string]interface{}{
		"string":  mcpTypedSchemaBuiltin("string"),
		"number":  mcpTypedSchemaBuiltin("number"),
		"integer": mcpTypedSchemaBuiltin("integer"),
		"boolean": mcpTypedSchemaBuiltin("boolean"),
		"array":   mcpArraySchemaBuiltin,
		"object":  mcpObjectSchemaBuiltin,
		"enum":    mcpEnumSchemaBuiltin,
	}
}

func mcpTypedSchemaBuiltin(schemaType string) func([]interface{}) (interface{}, error) {
	return func(args []interface{}) (interface{}, error) {
		if len(args) > 1 {
			return nil, fmt.Errorf("std.mcp.schema.%s(options?) accepts at most 1 argument", schemaType)
		}
		options, err := mcpSchemaOptions(schemaType, nil, args)
		if err != nil {
			return nil, err
		}
		return options, nil
	}
}

func mcpArraySchemaBuiltin(args []interface{}) (interface{}, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, fmt.Errorf("std.mcp.schema.array(items, options?) requires 1 or 2 arguments")
	}
	items, ok := args[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("std.mcp.schema.array() items must be a schema object")
	}
	options, err := mcpSchemaOptions("array", map[string]interface{}{"items": items}, args[1:])
	if err != nil {
		return nil, err
	}
	return options, nil
}

func mcpObjectSchemaBuiltin(args []interface{}) (interface{}, error) {
	if len(args) < 1 || len(args) > 3 {
		return nil, fmt.Errorf("std.mcp.schema.object(properties, required?, options?) requires 1 to 3 arguments")
	}
	properties, ok := args[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("std.mcp.schema.object() properties must be an object of schemas")
	}
	for name, property := range properties {
		if _, ok := property.(map[string]interface{}); !ok {
			return nil, fmt.Errorf("std.mcp.schema.object() property %q must be a schema object", name)
		}
	}
	schema := map[string]interface{}{
		"type":                 "object",
		"properties":           properties,
		"additionalProperties": false,
	}
	if len(args) > 1 {
		required, ok := arrayValues(args[1])
		if !ok {
			return nil, fmt.Errorf("std.mcp.schema.object() required must be an array of property names")
		}
		requiredNames := make([]interface{}, len(required))
		for index, value := range required {
			name, ok := value.(string)
			if !ok {
				return nil, fmt.Errorf("std.mcp.schema.object() required item %d must be a string", index+1)
			}
			if _, exists := properties[name]; !exists {
				return nil, fmt.Errorf("std.mcp.schema.object() required property %q is not defined", name)
			}
			requiredNames[index] = name
		}
		if len(requiredNames) > 0 {
			schema["required"] = newGeatsArray(requiredNames)
		}
	}
	var schemaOptions []interface{}
	if len(args) == 3 {
		schemaOptions = args[2:]
	}
	options, err := mcpSchemaOptions("object", schema, schemaOptions)
	if err != nil {
		return nil, err
	}
	return options, nil
}

func mcpEnumSchemaBuiltin(args []interface{}) (interface{}, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, fmt.Errorf("std.mcp.schema.enum(values, options?) requires 1 or 2 arguments")
	}
	values, ok := arrayValues(args[0])
	if !ok || len(values) == 0 {
		return nil, fmt.Errorf("std.mcp.schema.enum() values must be a non-empty array")
	}
	options, err := mcpSchemaOptions("enum", map[string]interface{}{"enum": args[0]}, args[1:])
	if err != nil {
		return nil, err
	}
	return options, nil
}

func mcpSchemaOptions(schemaType string, base map[string]interface{}, args []interface{}) (map[string]interface{}, error) {
	schema := make(map[string]interface{}, len(base)+2)
	for key, value := range base {
		schema[key] = value
	}
	if _, hasType := schema["type"]; !hasType && schemaType != "enum" {
		schema["type"] = schemaType
	}
	if len(args) == 0 {
		return schema, nil
	}
	options, ok := args[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("std.mcp.schema.%s() options must be an object", schemaType)
	}
	for key, value := range options {
		if key == "type" || (schemaType == "object" && (key == "properties" || key == "required")) ||
			(schemaType == "array" && key == "items") || (schemaType == "enum" && key == "enum") {
			return nil, fmt.Errorf("std.mcp.schema.%s() options cannot override %q", schemaType, key)
		}
		schema[key] = value
	}
	return schema, nil
}
