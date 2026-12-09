import std from "std:mcp";
import std from "std:string";

let helloSchema = std.mcp.schema.object({
    "name": std.mcp.schema.string({
        "description": "nama orang yang disapa",
        "minLength": 1
    })
}, ["name"]);

while true {
    let message = std.mcp.read();
    if message == null {
        break;
    }

    let method = message.method;
    if method == null {
        continue;
    }
    if method == "notifications/initialized" || method == "notifications/cancelled" {
        continue;
    }

    if method == "initialize" {
        std.mcp.write(std.mcp.response(message.id, {
            "protocolVersion": std.mcp.protocolVersion,
            "capabilities": { "tools": { "listChanged": false } },
            "serverInfo": { "name": "geats-mcp-demo", "version": "1.0.0" }
        }));
        continue;
    }
    if method == "ping" {
        std.mcp.write(std.mcp.response(message.id, {}));
        continue;
    }
    if method == "tools/list" {
        std.mcp.write(std.mcp.response(message.id, {
            "tools": [{
                "name": "hello",
                "description": "menyapa seseorang",
                "inputSchema": helloSchema
            }]
        }));
        continue;
    }
    if method == "tools/call" {
        let parameters = message.params;
        if parameters == null || parameters.name != "hello" {
            std.mcp.write(std.mcp.response(message.id, {
                "content": [{ "type": "text", "text": "tool tidak ditemukan" }],
                "isError": true
            }));
            continue;
        }

        let arguments = parameters.arguments;
        if arguments == null || arguments.name == null {
            std.mcp.write(std.mcp.response(message.id, {
                "content": [{ "type": "text", "text": "parameter name wajib diisi" }],
                "isError": true
            }));
            continue;
        }

        std.mcp.write(std.mcp.response(message.id, {
            "content": [{ "type": "text", "text": "halo, " + arguments.name }],
            "isError": false
        }));
        continue;
    }

    if std.string.startsWith(method, "notifications/") {
        continue;
    }
    std.mcp.write(std.mcp.error(message.id, -32601, "method tidak ditemukan"));
}
