package ipc

import (
	"context"
	"errors"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/agents/sudo"
	"github.com/pardnchiu/agenvoy/internal/runtime/extension"
	"github.com/pardnchiu/agenvoy/internal/runtime/install"
	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
)

func (c *conn) mcp(ctx context.Context, f Frame) {
	result := Frame{Type: FrameMCP, UUID: f.UUID, MCP: &MCP{}}
	m := mcp.Manager()
	if f.MCP == nil || m == nil {
		result.Error = "mcp manager unavailable"
		c.write(result)
		return
	}

	opCtx, cancel := context.WithTimeout(ctx, configs.MCP_CONNECT_TIMEOUT)
	defer cancel()

	var err error
	switch f.MCP.Action {
	case "status":
		result.MCP.Servers = m.Status("")
	case "reconnect":
		err = m.ReconnectServer(opCtx, f.MCP.Server)
	case "tools":
		result.MCP.Tools, err = m.Tools(opCtx, f.MCP.Server)
	case "disconnect":
		m.Disconnect(f.MCP.Server)
	case "extension", "extension_enable", "extension_disable":
		if f.MCP.Action != "extension" {
			enable := f.MCP.Action == "extension_enable"
			if enable && extension.NeedsPassword(f.MCP.Server) {
				if verifyErr := sudo.Verify(ctx, f.MCP.Password); verifyErr != nil {
					result.MCP.NeedPassword = true
					if f.MCP.Password != "" {
						err = verifyErr
					}
					break
				}
			}
			if err = extension.Set(f.MCP.Server, enable); enable && errors.Is(err, install.ErrBusy) {
				err = nil
			}
		}
		state := extension.Status(f.MCP.Server)
		result.MCP.Extension = &state
	default:
		err = msg.New(msg.Invalid, "mcp action", "unknown %q", f.MCP.Action)
	}
	if err != nil {
		result.Error = err.Error()
	}
	c.write(result)
}
