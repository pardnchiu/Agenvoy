package ipc

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"maps"
	"net"
	"os"
	"slices"
	"sync"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/agents/exec"
	"github.com/pardnchiu/agenvoy/internal/agents/sudo"
	agenttypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/runtime"
	"github.com/pardnchiu/agenvoy/internal/runtime/pubsub"
	sessionlog "github.com/pardnchiu/agenvoy/internal/session/log"
	"github.com/pardnchiu/agenvoy/internal/tools/interactive"
)

func Listen(ctx context.Context) (func(), error) {
	path := filesystem.DaemonSocketPath
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, msg.Wrap(msg.Internal, "os: Remove", "", err)
	}
	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, msg.Wrap(msg.Internal, "net: Listen", "", err)
	}
	if err := os.Chmod(path, 0600); err != nil {
		_ = listener.Close()
		return nil, msg.Wrap(msg.Internal, "os: Chmod", "", err)
	}

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go serve(ctx, conn)
		}
	}()

	return func() {
		_ = listener.Close()
		_ = os.Remove(path)
	}, nil
}

type conn struct {
	writeMu sync.Mutex
	enc     *json.Encoder
	askMu   sync.Mutex
	asks    map[string]runtime.Request
	windows map[string]bool
	tasks   map[string]bool
}

var errDisconnected = errors.New("client disconnected")

var (
	runningMu   sync.Mutex
	runningConn = map[string]*conn{}
)

func serve(ctx context.Context, raw net.Conn) {
	c := &conn{
		enc:     json.NewEncoder(raw),
		asks:    map[string]runtime.Request{},
		windows: map[string]bool{},
		tasks:   map[string]bool{},
	}

	connCtx, cancel := context.WithCancelCause(ctx)
	defer func() {
		cancel(errDisconnected)
		_ = raw.Close()
		c.resolveAll(errDisconnected)
	}()
	go c.askUser(connCtx)

	dec := json.NewDecoder(raw)
	for {
		var f Frame
		if err := dec.Decode(&f); err != nil {
			return
		}
		switch f.Type {
		case FrameRun:
			go c.run(connCtx, f)
		case FrameCancel:
			waiting := f.SessionID != "" && interactive.HasBackground(f.SessionID, f.TaskHash)
			window := interactive.LoadPendingWindow(f.SessionID, f.TaskHash)
			if f.SessionID != "" {
				if f.Pause {
					interactive.PauseTask(f.SessionID, f.TaskHash)
				} else {
					interactive.CancelTask(f.SessionID, f.TaskHash)
				}
			}
			c.askMu.Lock()
			own := c.tasks[f.TaskHash]
			c.askMu.Unlock()
			if !own {
				if waiting {
					event := agenttypes.Event{Type: agenttypes.EventCanceled, TaskHash: f.TaskHash, WindowHash: window}
					sessionlog.Record(f.SessionID, event)
					pubsub.Pub(f.SessionID, event)
				}
				continue
			}
			cause := runtime.ErrUserCanceled
			if f.Pause {
				cause = nil
			}
			exec.Cancel(f.TaskHash, cause)
		case FrameSteer:
			if f.Rayload != nil {
				exec.RaiseMode(f.SessionID, f.Rayload.Mode)
				exec.AppendSteer(f.SessionID, f.Rayload.WindowHash, f.Rayload.Input)
			}
		case FramePending:
			go c.pending(connCtx, f)
		case FrameMCP:
			go c.mcp(connCtx, f)
		case FrameBackgroundCancel:
			if err := interactive.CancelBackgroundLeg(f.SessionID, f.TaskHash, f.LegID); err != nil {
				slog.Warn("interactive.CancelBackgroundLeg",
					slog.String("session", f.SessionID),
					slog.String("job", f.TaskHash),
					slog.String("leg", f.LegID),
					slog.String("error", err.Error()))
			}
		case FrameReply:
			if f.Reply != nil {
				go c.reply(ctx, f.Reply)
			}
		}
	}
}

func (c *conn) write(f Frame) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_ = c.enc.Encode(f)
}

func (c *conn) addWindow(windowHash string) {
	if windowHash == "" {
		return
	}
	c.askMu.Lock()
	c.windows[windowHash] = true
	c.askMu.Unlock()
}

func (c *conn) owns(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	c.askMu.Lock()
	defer c.askMu.Unlock()
	return c.windows[agenttypes.WindowHash(ctx)]
}

func (c *conn) reply(ctx context.Context, r *Reply) {
	c.askMu.Lock()
	req, ok := c.asks[r.ID]
	delete(c.asks, r.ID)
	c.askMu.Unlock()
	if !ok {
		return
	}

	reply := runtime.Reply{
		Approve:   r.Approve,
		Remember:  r.Remember,
		AllowTurn: r.AllowTurn,
		Skip:      r.Skip,
		Reason:    r.Reason,
		Answers:   r.Answers,
	}
	if r.Abort {
		reply.Error = runtime.ErrUserCanceled
	}
	if r.Keep {
		reply.Error = runtime.ErrUserAborted
	}
	if reply.Approve && len(req.Restricted) > 0 {
		err := sudo.Verify(ctx, r.Password)
		if err != nil {
			c.askMu.Lock()
			c.asks[r.ID] = req
			c.askMu.Unlock()
			c.write(Frame{Type: FrameVerify, Error: err.Error()})
			return
		} else {
			reply.Verified = true
			if r.Password != "" {
				c.write(Frame{Type: FrameVerify})
			}
		}
	}
	runtime.Resolve(r.ID, reply)
}

func (c *conn) resolveAll(err error) {
	c.askMu.Lock()
	ids := slices.Collect(maps.Keys(c.asks))
	clear(c.asks)
	c.askMu.Unlock()
	for _, id := range ids {
		runtime.Resolve(id, runtime.Reply{Error: err})
	}
}
