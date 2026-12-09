#!/bin/sh
set -eu

endpoint="${MCP_URL:-http://127.0.0.1:8080/mcp}"
headers='Content-Type: application/json
Accept: application/json, text/event-stream'

printf '%s\n' '--- initialize ---'
curl --silent --show-error --include "$endpoint" \
    --header "$headers" \
    --data '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"curl-test","version":"1.0"}}}'
printf '\n%s\n' '--- tools/list ---'
curl --silent --show-error --include "$endpoint" \
    --header "$headers" \
    --data '{"jsonrpc":"2.0","id":2,"method":"tools/list"}'
printf '\n%s\n' '--- tools/call ---'
curl --silent --show-error --include "$endpoint" \
    --header "$headers" \
    --data '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"hello","arguments":{"name":"Geats"}}}'
printf '\n%s\n' '--- initialized notification ---'
curl --silent --show-error --include "$endpoint" \
    --header "$headers" \
    --data '{"jsonrpc":"2.0","method":"notifications/initialized"}'
