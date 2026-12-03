package tui

import (
	"fmt"
	"maps"
	"regexp"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
)

var (
	mcpServerNameRegex = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
)

func isValidMcpServerName(name string) bool {
	return name != "" && mcpServerNameRegex.MatchString(name)
}

type mcpAddDraft struct {
	name           string
	transport      string
	command        string
	args           []string
	env            map[string]string
	url            string
	headers        map[string]string
	authHeaderName string
	auth           string
}

type McpAddName struct {
	name string
}

type McpAddTransport struct {
	transport string
}

type McpAddCommand struct {
	command string
}

type McpAddArgs struct {
	raw string
}

type McpAddEnv struct {
	raw string
}

type McpAddURL struct {
	url string
}

type McpAddAuthMethod struct {
	method string
}

type McpAddBearerToken struct {
	token string
}

type McpAddAPIKeyHeader struct {
	header string
}

type McpAddAPIKeyValue struct {
	value string
}

type McpAddBasicToken struct {
	token string
}

type McpAddExtraHeaders struct {
	yes bool
}

type McpAddHeaders struct {
	raw string
}

type McpAddSaved struct {
	name  string
	oauth bool
	err   error
}

func (t TUI) commandMcpAdd() (TUI, tea.Cmd, bool) {
	t.mcpAdd = &mcpAddDraft{}
	t.popup = &Popup{
		kind:     popupText,
		title:    "MCP server name",
		subtitle: "only [A-Za-z0-9_-]",
		input:    newPopupInput("", false),
		onConfirm: func(value string) any {
			return McpAddName{name: strings.TrimSpace(value)}
		},
	}
	return t, nil, true
}

func (t TUI) openMcpAddTransport() (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:    popupSingleSelect,
		title:   "Transport",
		options: []string{"stdio            local command", "streamable-http  remote server"},
		values:  []string{"stdio", "streamable-http"},
		onConfirm: func(chosen string) any {
			return McpAddTransport{transport: chosen}
		},
	}
	return t, nil
}

func (t TUI) openMcpAddCommand() (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:  popupText,
		title: "Command (executable path or name)",
		input: newPopupInput("", false),
		onConfirm: func(value string) any {
			return McpAddCommand{command: strings.TrimSpace(value)}
		},
	}
	return t, nil
}

func (t TUI) openMcpAddArgs() (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:     popupText,
		title:    "Args (comma-separated, blank to skip)",
		subtitle: "example: --port,8080,--config,./cfg.json",
		input:    newPopupInput("", false),
		onConfirm: func(value string) any {
			return McpAddArgs{raw: value}
		},
	}
	return t, nil
}

func (t TUI) openMcpAddEnv() (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:      popupText,
		multiline: true,
		title:     "Env (KEY=VALUE per line  ctrl+s submit  blank to skip)",
		subtitle:  "example:\nAPI_KEY=${MY_KEY}\nREGION=us-west-1",
		input:     newPopupInput("", true),
		onConfirm: func(value string) any {
			return McpAddEnv{raw: value}
		},
	}
	return t, nil
}

func (t TUI) openMcpAddURL() (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:  popupText,
		title: "URL",
		input: newPopupInput("", false),
		onConfirm: func(value string) any {
			return McpAddURL{url: strings.TrimSpace(value)}
		},
	}
	return t, nil
}

func (t TUI) openMcpAddExtraHeaders() (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:    popupSingleSelect,
		title:   "Extra headers?",
		options: []string{"no", "yes"},
		values:  []string{"no", "yes"},
		onConfirm: func(chosen string) any {
			return McpAddExtraHeaders{yes: chosen == "yes"}
		},
	}
	return t, nil
}

func (t TUI) openMcpAddHeaders() (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:      popupText,
		multiline: true,
		title:     "Extra headers (KEY=VALUE per line  ctrl+s submit  blank to skip)",
		subtitle:  "example:\nX-Trace=1\nX-Client=agenvoy",
		input:     newPopupInput("", true),
		onConfirm: func(value string) any {
			return McpAddHeaders{raw: value}
		},
	}
	return t, nil
}

func (t TUI) openMcpAddAuthMethod() (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:  popupSingleSelect,
		title: "Authentication",
		options: optionColumn(
			[]string{"none", "oauth", "bearer", "api key", "basic"},
			[]string{
				"no auth",
				"browser login, dynamic client registration",
				"Authorization: Bearer token",
				"custom header token",
				"Authorization: Basic token",
			},
		),
		values: []string{"none", "oauth", "bearer", "apikey", "basic"},
		onConfirm: func(chosen string) any {
			return McpAddAuthMethod{method: chosen}
		},
	}
	return t, nil
}

func (t TUI) openMcpAddBearerToken() (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:     popupText,
		title:    "Bearer token",
		subtitle: "raw token or ${TOKEN}; Bearer is added automatically",
		input:    newPopupInput("", false),
		onConfirm: func(value string) any {
			return McpAddBearerToken{token: strings.TrimSpace(value)}
		},
	}
	return t, nil
}

func (t TUI) openMcpAddAPIKeyHeader() (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:     popupText,
		title:    "API key header name",
		subtitle: "blank uses X-API-Key",
		input:    newPopupInput("", false),
		onConfirm: func(value string) any {
			return McpAddAPIKeyHeader{header: strings.TrimSpace(value)}
		},
	}
	return t, nil
}

func (t TUI) openMcpAddAPIKeyValue(header string) (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:     popupText,
		title:    fmt.Sprintf("%s value", header),
		subtitle: "raw key or ${TOKEN}",
		input:    newPopupInput("", false),
		onConfirm: func(value string) any {
			return McpAddAPIKeyValue{value: strings.TrimSpace(value)}
		},
	}
	return t, nil
}

func (t TUI) openMcpAddBasicToken() (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:     popupText,
		title:    "Basic auth token",
		subtitle: "base64 user:pass or ${BASIC_TOKEN}; Basic is added automatically",
		input:    newPopupInput("", false),
		onConfirm: func(value string) any {
			return McpAddBasicToken{token: strings.TrimSpace(value)}
		},
	}
	return t, nil
}

func parseKV(raw string) map[string]string {
	out := map[string]string{}
	for line := range strings.SplitSeq(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		if key == "" {
			continue
		}
		out[key] = val
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func mergeMcpHeaders(base, extra map[string]string) map[string]string {
	if len(base) == 0 && len(extra) == 0 {
		return nil
	}
	out := make(map[string]string, len(base)+len(extra))
	maps.Copy(out, base)
	maps.Copy(out, extra)
	return out
}

func bearerAuthorizationHeader(token string) map[string]string {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil
	}
	if strings.Contains(token, " ") {
		return map[string]string{"Authorization": token}
	}
	return map[string]string{"Authorization": "Bearer " + token}
}

func apiKeyHeader(header, value string) map[string]string {
	header = strings.TrimSpace(header)
	value = strings.TrimSpace(value)
	if header == "" {
		header = "X-API-Key"
	}
	if value == "" {
		return nil
	}
	return map[string]string{header: value}
}

func basicAuthorizationHeader(token string) map[string]string {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil
	}
	if strings.Contains(token, " ") {
		return map[string]string{"Authorization": token}
	}
	return map[string]string{"Authorization": "Basic " + token}
}

func parseArgsCSV(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func (t TUI) finalizeMcpAdd() (TUI, tea.Cmd) {
	d := t.mcpAdd
	t.mcpAdd = nil
	if d == nil {
		return t, nil
	}

	cfg := mcp.ServerConfig{}
	switch d.transport {
	case "stdio":
		cfg.Command = d.command
		cfg.Args = d.args
		cfg.Env = d.env
	case "streamable-http":
		cfg.URL = d.url
		cfg.Headers = d.headers
		cfg.Auth = d.auth
	}

	existing, err := mcp.Load()
	if err != nil {
		return t, func() tea.Msg {
			return McpAddSaved{name: d.name, err: msg.Trace("runtime/mcp: Load", "", err)}
		}
	}
	existing.Servers[d.name] = cfg
	if err := mcp.Save(existing); err != nil {
		return t, func() tea.Msg {
			return McpAddSaved{name: d.name, err: msg.Trace("runtime/mcp: Save", "", err)}
		}
	}
	return t, func() tea.Msg { return McpAddSaved{name: d.name, oauth: cfg.IsOAuth()} }
}
