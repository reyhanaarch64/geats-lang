import std from "std:mcp";
import std from "std:httpServer";
import std from "std:string";

let helloSchema = std.mcp.schema.object({
    "name": std.mcp.schema.string({
        "description": "nama orang yang disapa",
        "minLength": 1
    })
}, ["name"]);

function jsonResponse(status, value) {
    return {
        "status": status,
        "headers": { "content-type": "application/json" },
        "body": std.mcp.encode(value)
    };
}

function handle(request) {
    if request.path != "/mcp" {
        return { "status": 404, "body": "gunakan endpoint /mcp" };
    }
    if request.method != "POST" {
        return {
            "status": 405,
            "headers": { "allow": "POST" },
            "body": "endpoint MCP hanya menerima POST"
        };
    }

    let message = null;
    try {
        message = std.mcp.parse(request.body);
    } catch (error) {
        return jsonResponse(400, std.mcp.error(null, -32700, "parse error"));
    }

    let id = message.id;
    let method = message.method;
    if method == null || id == null {
        return { "status": 202 };
    }

    if method == "initialize" {
        return jsonResponse(200, std.mcp.response(id, {
            "protocolVersion": std.mcp.protocolVersion,
            "capabilities": { "tools": { "listChanged": false } },
            "serverInfo": { "name": "geats-mcp-demo", "version": "1.0.0" }
        }));
    }
    if method == "ping" {
        return jsonResponse(200, std.mcp.response(id, {}));
    }
    if method == "tools/list" {
        return jsonResponse(200, std.mcp.response(id, {
            "tools": [{
                "name": "hello",
                "description": "menyapa seseorang",
                "inputSchema": helloSchema
            }]
        }));
    }
    if method == "tools/call" {
        let parameters = message.params;
        if parameters == null || parameters.name != "hello" {
            return jsonResponse(200, std.mcp.response(id, {
                "content": [{ "type": "text", "text": "tool tidak ditemukan" }],
                "isError": true
            }));
        }

        let arguments = parameters.arguments;
        if arguments == null || arguments.name == null {
            return jsonResponse(200, std.mcp.response(id, {
                "content": [{ "type": "text", "text": "parameter name wajib diisi" }],
                "isError": true
            }));
        }

        return jsonResponse(200, std.mcp.response(id, {
            "content": [{ "type": "text", "text": "halo, " + arguments.name }],
            "isError": false
        }));
    }

    if std.string.startsWith(method, "notifications/") {
        return { "status": 202 };
    }
    return jsonResponse(200, std.mcp.error(id, -32601, "method tidak ditemukan"));
}

let server = std.HttpServer(8080, handle);
print("MCP server listening at http://" + server.address + "/mcp");
