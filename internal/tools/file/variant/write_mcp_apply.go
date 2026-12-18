package variant

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/pardnchiu/go-pkg/utils/msg"

	runtimemcp "github.com/pardnchiu/agenvoy/internal/runtime/mcp"
)

const MCP_CONNECT_TIMEOUT = 30 * time.Second

func writeMcpAdd(ctx context.Context, params writeMcpParams) (string, error) {
	cfg, err := runtimemcp.Load()
	if err != nil {
		return "", msg.Trace("runtime/mcp: Load", "", err)
	}
	if _, ok := cfg.Connectors[params.Name]; ok {
		return "", msg.New(msg.Conflict, "server", "%q is a connector; the user manages it with /connector", params.Name)
	}
	if _, ok := cfg.Servers[params.Name]; ok {
		return "", msg.New(msg.Conflict, "server", "%q already exists; use mode=patch to change it", params.Name)
	}

	server, err := applyMcpParams(runtimemcp.ServerConfig{}, params)
	if err != nil {
		return "", err
	}
	cfg.Servers[params.Name] = server
	if err := runtimemcp.Save(cfg); err != nil {
		return "", msg.Trace("runtime/mcp: Save", "", err)
	}
	return fmt.Sprintf("added: %s\n%s", params.Name, connectMcp(ctx, params.Name, server, "/mcp")), nil
}

func writeMcpPatch(ctx context.Context, params writeMcpParams) (string, error) {
	cfg, err := runtimemcp.Load()
	if err != nil {
		return "", msg.Trace("runtime/mcp: Load", "", err)
	}
	if _, ok := cfg.Connectors[params.Name]; ok {
		return "", msg.New(msg.Conflict, "server", "%q is a connector; the user manages it with /connector", params.Name)
	}
	current, ok := cfg.Servers[params.Name]
	if !ok {
		return "", msg.New(msg.NotFound, "server", "%q; use mode=add to create it", params.Name)
	}

	server, err := applyMcpParams(current, params)
	if err != nil {
		return "", err
	}
	cfg.Servers[params.Name] = server
	if err := runtimemcp.Save(cfg); err != nil {
		return "", msg.Trace("runtime/mcp: Save", "", err)
	}
	return fmt.Sprintf("patched: %s\n%s", params.Name, connectMcp(ctx, params.Name, server, "/mcp")), nil
}

func writeMcpRemove(name string) (string, error) {
	cfg, err := runtimemcp.Load()
	if err != nil {
		return "", msg.Trace("runtime/mcp: Load", "", err)
	}
	if _, ok := cfg.Connectors[name]; ok {
		return "", msg.New(msg.Conflict, "server", "%q is a connector; the user removes it with /connector", name)
	}
	if _, ok := cfg.Servers[name]; !ok {
		return "", msg.New(msg.NotFound, "server", "%q", name)
	}

	delete(cfg.Servers, name)
	if err := runtimemcp.Save(cfg); err != nil {
		return "", msg.Trace("runtime/mcp: Save", "", err)
	}
	runtimemcp.Manager().Disconnect(name)

	if err := runtimemcp.ClearOAuth(name); err != nil {
		slog.Warn(msg.Text(msg.Internal, "runtime/mcp: ClearOAuth"),
			slog.String("server", name),
			slog.String("error", err.Error()))
		return fmt.Sprintf("removed: %s\noauth token left in keychain: %v", name, err), nil
	}
	return fmt.Sprintf("removed: %s", name), nil
}

func writeMcpReconnect(ctx context.Context, name string) (string, error) {
	cfg, err := runtimemcp.Load()
	if err != nil {
		return "", msg.Trace("runtime/mcp: Load", "", err)
	}
	server, ok := cfg.All()[name]
	if !ok {
		return "", msg.New(msg.NotFound, "server", "%q; use mode=add to create it", name)
	}
	menu := "/mcp"
	if _, ok := cfg.Connectors[name]; ok {
		menu = "/connector"
	}
	return fmt.Sprintf("reconnect: %s\n%s", name, connectMcp(ctx, name, server, menu)), nil
}

func connectMcp(ctx context.Context, name string, server runtimemcp.ServerConfig, menu string) string {
	m := runtimemcp.Manager()
	if m == nil {
		return "status: not connected in this process; reconnect with " + menu + " → " + name + " → reconnect (WebUI: Config → Connector)"
	}
	if server.IsOAuth() && !runtimemcp.HasOAuth(name) {
		m.Disconnect(name)
		return "status: waiting for login; ask the user to sign in with " + menu + " → " + name + " → login (WebUI: Config → Connector)"
	}

	connectCtx, cancel := context.WithTimeout(ctx, MCP_CONNECT_TIMEOUT)
	defer cancel()
	if err := m.ReconnectServer(connectCtx, name); err != nil {
		return fmt.Sprintf("status: connect failed: %v\nnext: fix the config with write_mcp(mode=patch), or mode=remove if the server is not usable", err)
	}
	return fmt.Sprintf("status: connected; its tools are mcp__%s__<tool>, load them with find_tools", name)
}
