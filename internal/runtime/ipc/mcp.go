package ipc

import (
	"context"
	"errors"
	"time"

	"github.com/pardnchiu/go-pkg/utils/msg"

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

	opCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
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
	case "computer_use", "computer_use_enable", "computer_use_disable":
		if f.MCP.Action != "computer_use" {
			enable := f.MCP.Action == "computer_use_enable"
			if err = mcp.SetComputerUse(enable); enable && errors.Is(err, mcp.ErrComputerUseBusy) {
				err = nil
			}
		}
		state := mcp.ComputerUseStatus()
		result.MCP.ComputerUse = &state
	default:
		err = msg.New(msg.Invalid, "mcp action", "unknown %q", f.MCP.Action)
	}
	if err != nil {
		result.Error = err.Error()
	}
	c.write(result)
}
