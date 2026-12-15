package variant

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	runtimemcp "github.com/pardnchiu/agenvoy/internal/runtime/mcp"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
	utilssecret "github.com/pardnchiu/agenvoy/internal/utils/secret"
)

var mcpServerNameRegex = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

type writeMcpParams struct {
	Mode    string             `json:"mode"`
	Name    string             `json:"name"`
	Command *string            `json:"command"`
	Args    *[]string          `json:"args"`
	Env     *map[string]string `json:"env"`
	URL     *string            `json:"url"`
	Headers *map[string]string `json:"headers"`
	Auth    *string            `json:"auth"`
}

func registWriteMcp() {
	toolregister.Regist(toolregister.Def{
		Name: "write_mcp",
		Description: `Adds, changes, removes or reconnects an MCP server in ~/.config/agenvoy/mcp.json, so its tools become callable.
Use for "add / connect this MCP server", "change the MCP URL / args / token", "remove that MCP", "the MCP disconnected, reconnect it".
Current servers → read_files on that mcp.json; script tools → write_tool; hooks → write_hook; any other file → write_file.`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"mode": map[string]any{
					"type":        "string",
					"enum":        []string{"add", "patch", "remove", "reconnect"},
					"description": "add: a name not yet in mcp.json, with command or url. patch: an existing server; only given fields are replaced, and an empty string, list or object clears one. remove: deletes the server, disconnects it and clears its OAuth token. reconnect: an existing server, unchanged, after it disconnected or the user finished OAuth login.",
				},
				"name": map[string]any{
					"type":        "string",
					"description": "Server name, [A-Za-z0-9_-] only, e.g. github, notion-api.",
				},
				"command": map[string]any{
					"type":        "string",
					"description": "Pairs with args, env (stdio server): executable name or path, e.g. npx, uvx. Mutually exclusive with url.",
				},
				"args": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Pairs with command: argv after it, e.g. [\"-y\", \"@modelcontextprotocol/server-github\"]; $VAR and ${VAR} expand from the daemon environment.",
				},
				"env": map[string]any{
					"type":                 "object",
					"additionalProperties": map[string]any{"type": "string"},
					"description":          "Pairs with command: extra environment variables; values expand $VAR like args.",
				},
				"url": map[string]any{
					"type":        "string",
					"description": "Pairs with headers, auth (streamable HTTP server): endpoint URL, http:// or https://. Mutually exclusive with command.",
				},
				"headers": map[string]any{
					"type":                 "object",
					"additionalProperties": map[string]any{"type": "string"},
					"description":          "Pairs with url: request headers; a bare Authorization token gets the Bearer prefix.",
				},
				"auth": map[string]any{
					"type":        "string",
					"enum":        []string{"", "oauth"},
					"description": "Pairs with url: oauth when the server requires browser login, else empty.",
				},
			},
			"required": []string{"mode", "name"},
		},
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params writeMcpParams
			if err := json.Unmarshal(args, &params); err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
			}

			params.Name = strings.TrimSpace(params.Name)
			if !mcpServerNameRegex.MatchString(params.Name) {
				return "", msg.New(msg.Invalid, "name", "%q must match [A-Za-z0-9_-]+", params.Name)
			}

			switch mode := strings.ToLower(strings.TrimSpace(params.Mode)); mode {
			case "add":
				return writeMcpAdd(ctx, params)
			case "patch":
				return writeMcpPatch(ctx, params)
			case "remove":
				return writeMcpRemove(params.Name)
			case "reconnect":
				return writeMcpReconnect(ctx, params.Name)
			default:
				return "", msg.New(msg.Invalid, "mode", "unknown %q; available: add, patch, remove, reconnect", mode)
			}
		},
	})
}

func applyMcpParams(server runtimemcp.ServerConfig, params writeMcpParams) (runtimemcp.ServerConfig, error) {
	raw, err := json.Marshal(params)
	if err != nil {
		return server, msg.Wrap(msg.Internal, "json: Marshal", "", err)
	}
	if masked := utilssecret.FindMasked(string(raw)); masked != "" {
		return server, msg.New(msg.Invalid, "server", "contains %q, a redacted value from a tool result, not the real one; omit that field to keep the stored value, or ask the user for the real value", masked)
	}

	if params.Command != nil {
		server.Command = strings.TrimSpace(*params.Command)
	}
	if params.Args != nil {
		server.Args = *params.Args
	}
	if params.Env != nil {
		server.Env = *params.Env
	}
	if params.URL != nil {
		server.URL = strings.TrimSpace(*params.URL)
	}
	if params.Headers != nil {
		server.Headers = *params.Headers
	}
	if params.Auth != nil {
		server.Auth = strings.ToLower(strings.TrimSpace(*params.Auth))
	}

	switch {
	case server.Command != "" && server.URL != "":
		return server, msg.New(msg.Invalid, "server", "command and url are mutually exclusive; clear one with an empty string")
	case server.Command == "" && server.URL == "":
		return server, msg.New(msg.Invalid, "server", "command (stdio) or url (streamable HTTP) is required")
	case server.URL != "" && !strings.HasPrefix(server.URL, "http://") && !strings.HasPrefix(server.URL, "https://"):
		return server, msg.New(msg.Invalid, "url", "%q must start with http:// or https://", server.URL)
	case server.Auth != "" && server.Auth != "oauth":
		return server, msg.New(msg.Invalid, "auth", "%q; available: oauth or empty", server.Auth)
	case server.Auth != "" && server.URL == "":
		return server, msg.New(msg.Invalid, "auth", "oauth applies to url servers only")
	}
	return server, nil
}
