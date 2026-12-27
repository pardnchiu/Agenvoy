package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pardnchiu/go-pkg/utils/msg"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/runtime"
	"github.com/pardnchiu/agenvoy/internal/utils"
)

type ServerConfig struct {
	Command    string            `json:"command,omitempty"`
	Args       []string          `json:"args,omitempty"`
	Env        map[string]string `json:"env,omitempty"`
	URL        string            `json:"url,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	Auth       string            `json:"auth,omitempty"`
	ClientName string            `json:"oauth_client_name,omitempty"`
}

type Config struct {
	Servers    map[string]ServerConfig `json:"servers,omitempty"`
	Connectors map[string]struct{}     `json:"connectors,omitempty"`
}

func (c Config) All() map[string]ServerConfig {
	dic := make(map[string]ServerConfig, len(c.Servers)+len(c.Connectors))
	for name := range c.Connectors {
		if connector, ok := ConnectorByName(name); ok {
			dic[name] = connector.Server()
		}
	}
	maps.Copy(dic, c.Servers)
	return dic
}

func Load() (Config, error) {
	if !go_pkg_filesystem_reader.Exists(filesystem.McpPath) {
		return Config{Servers: map[string]ServerConfig{}, Connectors: map[string]struct{}{}}, nil
	}
	cfg, err := go_pkg_filesystem.ReadJSON[Config](filesystem.McpPath)
	if err != nil {
		return Config{}, msg.Wrap(msg.Internal, "go_pkg_filesystem: ReadJSON", "", err)
	}
	if cfg.Servers == nil {
		cfg.Servers = map[string]ServerConfig{}
	}
	if cfg.Connectors == nil {
		cfg.Connectors = map[string]struct{}{}
	}
	for _, c := range Connectors() {
		if server, ok := cfg.Servers[c.Name]; ok && strings.TrimSpace(server.URL) == c.URL && server.IsOAuth() {
			delete(cfg.Servers, c.Name)
			cfg.Connectors[c.Name] = struct{}{}
		}
	}
	return cfg, nil
}

func Save(cfg Config) error {
	if cfg.Servers == nil {
		cfg.Servers = map[string]ServerConfig{}
	}
	if err := go_pkg_filesystem.CheckDir(filepath.Dir(filesystem.McpPath), true); err != nil {
		return msg.Wrap(msg.Internal, "go_pkg_filesystem: CheckDir", "", err)
	}
	if err := go_pkg_filesystem.WriteJSON(filesystem.McpPath, cfg, false); err != nil {
		return msg.Wrap(msg.Internal, "go_pkg_filesystem: WriteJSON", "", err)
	}
	return nil
}

func (c ServerConfig) Expand() ServerConfig {
	out := ServerConfig{
		Command:    c.Command,
		URL:        c.URL,
		Auth:       c.Auth,
		ClientName: c.ClientName,
	}
	if len(c.Args) > 0 {
		out.Args = make([]string, len(c.Args))
		for i, a := range c.Args {
			out.Args[i] = os.ExpandEnv(a)
		}
	}
	if len(c.Env) > 0 {
		out.Env = make(map[string]string, len(c.Env))
		for k, v := range c.Env {
			out.Env[k] = os.ExpandEnv(v)
		}
	}
	if len(c.Headers) > 0 {
		out.Headers = make(map[string]string, len(c.Headers))
		for k, v := range c.Headers {
			out.Headers[k] = normalizeHeaderValue(k, os.ExpandEnv(v))
		}
	}
	return out
}

func normalizeHeaderValue(key, value string) string {
	value = strings.TrimSpace(value)
	if value == "" || !strings.EqualFold(strings.TrimSpace(key), "Authorization") {
		return value
	}
	if len(strings.Fields(value)) > 1 {
		return value
	}
	return "Bearer " + value
}

func (c ServerConfig) IsHTTP() bool {
	return strings.TrimSpace(c.URL) != ""
}

func (c ServerConfig) IsStdio() bool {
	return strings.TrimSpace(c.Command) != ""
}

func (c ServerConfig) IsOAuth() bool {
	return strings.EqualFold(strings.TrimSpace(c.Auth), "oauth")
}

func (c ServerConfig) toTransport(name string) (mcpsdk.Transport, error) {
	switch {
	case c.IsHTTP():
		transport := &mcpsdk.StreamableClientTransport{
			Endpoint:   strings.TrimSpace(c.URL),
			HTTPClient: headerClient(c.Headers),
		}
		if c.IsOAuth() {
			transport.OAuthHandler = &oauthHandler{name: name}
		}
		return transport, nil
	case c.IsStdio():
		// #nosec G204 -- launching the user-configured stdio MCP server is the feature; mcp.json is read-only inside the sandbox and write_mcp asks for confirmation in safe mode only (auto mode and allow this turn run it without asking)
		cmd := exec.Command(c.Command, c.Args...)
		cmd.Env = os.Environ()
		if name == COMPUTER_USE_SERVER && goruntime.GOOS == "linux" {
			ctx, cancel := context.WithTimeout(context.Background(), pollTimeout)
			defer cancel()
			if cmd.Env = utils.DisplayEnv(ctx); !utils.HasDisplay(cmd.Env) {
				return nil, errNoDesktop
			}
		}
		for key, value := range c.Env {
			cmd.Env = append(cmd.Env, fmt.Sprintf("%s=%s", key, value))
		}
		cmd.Stderr = os.Stderr
		return &mcpsdk.CommandTransport{Command: cmd}, nil
	default:
		return nil, msg.New(msg.Invalid, "server config", "neither command nor url")
	}
}

type headerRoundTripper struct {
	base    http.RoundTripper
	headers map[string]string
}

func (r *headerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("User-Agent", configs.APP_NAME+"/"+strings.TrimPrefix(runtime.CurrentVersion, "v"))
	for key, value := range r.headers {
		req.Header.Set(key, value)
	}
	return r.base.RoundTrip(req)
}

func headerClient(headers map[string]string) *http.Client {
	transport := &http.Transport{}
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = base.Clone()
	}
	transport.ResponseHeaderTimeout = configs.DEFAULT_TOOL_TIMEOUT

	return &http.Client{Transport: &jsonrpcStatusRoundTripper{base: &headerRoundTripper{base: transport, headers: headers}}}
}

type jsonrpcStatusRoundTripper struct {
	base http.RoundTripper
}

func (r *jsonrpcStatusRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := r.base.RoundTrip(req)
	if err != nil || resp.StatusCode != http.StatusForbidden {
		return resp, err
	}
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		return resp, nil
	}

	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, configs.MAX_DOCUMENT_BYTES*8))
	_ = resp.Body.Close()
	if readErr != nil {
		return nil, msg.Wrap(msg.Upstream, "read", "forbidden body", readErr)
	}
	resp.Body = io.NopCloser(bytes.NewReader(raw))
	resp.ContentLength = int64(len(raw))

	if isJSONRPCResult(raw) {
		resp.StatusCode = http.StatusOK
		resp.Status = "200 OK"
	}
	return resp, nil
}

func isJSONRPCResult(raw []byte) bool {
	var dic map[string]json.RawMessage
	if err := json.Unmarshal(raw, &dic); err != nil {
		return false
	}
	if _, ok := dic["error"]; ok {
		return false
	}
	_, hasVersion := dic["jsonrpc"]
	_, hasResult := dic["result"]
	return hasVersion && hasResult
}
