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

type McpAddTransport struct {
	transport string
}

type McpAddAuthMethod struct {
	method string
}

type McpAddExtraHeaders struct {
	yes bool
}

type McpAddSaved struct {
	name  string
	oauth bool
	err   error
}

func (t TUI) commandMcpAdd() (TUI, tea.Cmd, bool) {
	t.mcpAdd = &mcpAddDraft{}
	next, cmd := t.openInput("MCP server name", "only [A-Za-z0-9_-]", "", inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		name := value
		if name == "" {
			t.mcpAdd = nil
			return t, notice(msgError("mcp name required") + "\n")
		}
		if !isValidMcpServerName(name) {
			t.mcpAdd = nil
			return t, notice(msgError("mcp name must match [A-Za-z0-9_-]") + "\n")
		}
		t.mcpAdd.name = name
		return t.openMcpAddTransport()
	})
	return next, cmd, true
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
	return t.openInput("Command (executable path or name)", "", "", inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		command := value
		if command == "" {
			t.mcpAdd = nil
			return t, notice(msgError("command required") + "\n")
		}
		t.mcpAdd.command = command
		return t.openMcpAddArgs()
	})
}

func (t TUI) openMcpAddArgs() (TUI, tea.Cmd) {
	return t.openInput("Args (comma-separated, blank to skip)", "example: --port,8080,--config,./cfg.json", "", inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		t.mcpAdd.args = parseArgsCSV(value)
		return t.openMcpAddEnv()
	})
}

func (t TUI) openMcpAddEnv() (TUI, tea.Cmd) {
	return t.openInput("Env (KEY=VALUE per line  ctrl+s submit  blank to skip)", "example:\nAPI_KEY=${MY_KEY}\nREGION=us-west-1", "", inputMultiline, func(t TUI, value string) (tea.Model, tea.Cmd) {
		t.mcpAdd.env = parseKV(value)
		return t.finalizeMcpAdd()
	})
}

func (t TUI) openMcpAddURL() (TUI, tea.Cmd) {
	return t.openInput("URL", "", "", inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		url := value
		if url == "" {
			t.mcpAdd = nil
			return t, notice(msgError("url required") + "\n")
		}
		t.mcpAdd.url = url
		return t.openMcpAddAuthMethod()
	})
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
	return t.openInput("Extra headers (KEY=VALUE per line  ctrl+s submit  blank to skip)", "example:\nX-Trace=1\nX-Client=agenvoy", "", inputMultiline, func(t TUI, value string) (tea.Model, tea.Cmd) {
		t.mcpAdd.headers = mergeMcpHeaders(t.mcpAdd.headers, parseKV(value))
		return t.finalizeMcpAdd()
	})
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
	return t.openInput("Bearer token", "raw token or ${TOKEN}; Bearer is added automatically", "", inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		t.mcpAdd.headers = bearerAuthorizationHeader(value)
		return t.openMcpAddExtraHeaders()
	})
}

func (t TUI) openMcpAddAPIKeyHeader() (TUI, tea.Cmd) {
	return t.openInput("API key header name", "blank uses X-API-Key", "", inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		t.mcpAdd.authHeaderName = value
		if t.mcpAdd.authHeaderName == "" {
			t.mcpAdd.authHeaderName = "X-API-Key"
		}
		return t.openMcpAddAPIKeyValue(t.mcpAdd.authHeaderName)
	})
}

func (t TUI) openMcpAddAPIKeyValue(header string) (TUI, tea.Cmd) {
	return t.openInput(fmt.Sprintf("%s value", header), "raw key or ${TOKEN}", "", inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		t.mcpAdd.headers = apiKeyHeader(t.mcpAdd.authHeaderName, value)
		return t.openMcpAddExtraHeaders()
	})
}

func (t TUI) openMcpAddBasicToken() (TUI, tea.Cmd) {
	return t.openInput("Basic auth token", "base64 user:pass or ${BASIC_TOKEN}; Basic is added automatically", "", inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		t.mcpAdd.headers = basicAuthorizationHeader(value)
		return t.openMcpAddExtraHeaders()
	})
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

	page := t.popupOrigin.page()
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
		return t, popupNext(page, func() any {
			return McpAddSaved{name: d.name, err: msg.Trace("runtime/mcp: Load", "", err)}
		})
	}
	existing.Servers[d.name] = cfg
	if err := mcp.Save(existing); err != nil {
		return t, popupNext(page, func() any {
			return McpAddSaved{name: d.name, err: msg.Trace("runtime/mcp: Save", "", err)}
		})
	}
	return t, popupNext(page, func() any { return McpAddSaved{name: d.name, oauth: cfg.IsOAuth()} })
}
