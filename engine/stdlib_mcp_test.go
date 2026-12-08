package engine

import (
	"bytes"
	"strings"
	"testing"
)

func TestMCPJSONRPCHelpersAndInputSchemas(t *testing.T) {
	source := `
import std from "std:mcp";

if std.mcp.protocolVersion != "2025-11-25" {
    throw "unexpected MCP protocol version";
}

let request = std.mcp.request(12, "tools/call", {"name": "greet"});
let decoded = std.mcp.parse(std.mcp.encode(request));
if decoded.jsonrpc != "2.0" || decoded.id != 12 || decoded.method != "tools/call" ||
   decoded.params.name != "greet" {
    throw "JSON-RPC request did not round-trip";
}

let notification = std.mcp.notification("notifications/initialized");
if notification.id != null {
    throw "notification must not contain an id";
}

let response = std.mcp.parse(std.mcp.encode(std.mcp.response(12, {"ok": true})));
if response.id != 12 || response.result.ok != true {
    throw "JSON-RPC response did not round-trip";
}

let failure = std.mcp.parse(std.mcp.encode(std.mcp.error(12, -32602, "invalid params", {"field": "name"})));
if failure.error.code != -32602 || failure.error.message != "invalid params" ||
   failure.error.data.field != "name" {
    throw "JSON-RPC error did not round-trip";
}

let schema = std.mcp.schema.object({
    "name": std.mcp.schema.string({"minLength": 1}),
    "age": std.mcp.schema.integer({"minimum": 0}),
    "tags": std.mcp.schema.array(std.mcp.schema.string())
}, ["name"]);
let optionalSchema = std.mcp.schema.object({"active": std.mcp.schema.boolean()});
if schema.type != "object" || schema.additionalProperties != false ||
   schema.properties.name.type != "string" || schema.properties.name.minLength != 1 ||
   schema.properties.age.type != "integer" || schema.required != ["name"] ||
   schema.properties.tags.items.type != "string" ||
   optionalSchema.properties.active.type != "boolean" {
    throw "input schema helper returned an invalid schema";
}
`
	if err := Run(source, "mcp-helpers.gts"); err != nil {
		t.Fatal(err)
	}
}

func TestMCPParsingRejectsInvalidJSONRPCMessages(t *testing.T) {
	tests := []struct {
		name        string
		message     string
		wantMessage string
	}{
		{name: "invalid version", message: `{"jsonrpc":"1.0","method":"ping"}`, wantMessage: `jsonrpc must be "2.0"`},
		{name: "invalid params", message: `{"jsonrpc":"2.0","method":"ping","params":1}`, wantMessage: "params must be an object or array"},
		{name: "missing response result", message: `{"jsonrpc":"2.0","id":1}`, wantMessage: "exactly one of result or error"},
		{name: "invalid error object", message: `{"jsonrpc":"2.0","id":1,"error":{"code":-1}}`, wantMessage: "message must be a string"},
		{name: "batch unsupported", message: `[{"jsonrpc":"2.0","method":"ping"}]`, wantMessage: "expected an object"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := `import std from "std:mcp"; std.mcp.parse(` + quoteGeatsString(test.message) + `);`
			err := Run(source, "mcp-parse-error.gts")
			if err == nil || !strings.Contains(err.Error(), test.wantMessage) {
				t.Fatalf("got %v, want error containing %q", err, test.wantMessage)
			}
		})
	}
}

func TestMCPStdioReadsAndWritesMessages(t *testing.T) {
	stdin := strings.NewReader("{\"jsonrpc\":\"2.0\",\"id\":7,\"method\":\"ping\"}\n")
	var stdout, stderr bytes.Buffer
	session, err := NewSessionWithIO("mcp-stdio.gts", nil, stdin, &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	if err := session.Eval(`
import std from "std:mcp";
let request = std.mcp.read();
if request.id != 7 || request.method != "ping" {
    throw "MCP stdio input was not parsed";
}
std.mcp.write(std.mcp.response(request.id, {"alive": true}));
`); err != nil {
		t.Fatal(err)
	}
	if got, want := stdout.String(), "{\"id\":7,\"jsonrpc\":\"2.0\",\"result\":{\"alive\":true}}\n"; got != want {
		t.Fatalf("MCP stdio output = %q, want %q", got, want)
	}
	if err := session.Eval(`if std.mcp.read() != null { throw "expected EOF"; }`); err != nil {
		t.Fatalf("MCP stdio EOF handling failed: %v", err)
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr output: %q", stderr.String())
	}
}
