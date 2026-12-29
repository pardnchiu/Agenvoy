package hook

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	go_pkg_sandbox "github.com/pardnchiu/go-pkg/sandbox"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/session/config"
	"github.com/pardnchiu/agenvoy/internal/utils"
)

func timeoutOf(state State) time.Duration {
	if state == BeforeTaskDone || state == AfterTaskDone {
		return configs.HOOK_TASK_DONE_TIMEOUT
	}
	return configs.HOOK_TIMEOUT
}

func withLimit(ctx context.Context, state State) (context.Context, context.CancelFunc) {
	if state != BeforeTaskDone && state != AfterTaskDone {
		ctx = context.WithoutCancel(ctx)
	}
	return context.WithTimeout(ctx, timeoutOf(state))
}

func call(ctx context.Context, script Script, meta any) (bool, string, error) {
	if !go_pkg_filesystem_reader.IsFile(script.Path) {
		return true, "", nil
	}

	var stdin []byte
	// NOTE: 每個 state 的 meta data 不一樣所以用 any
	if meta != nil {
		raw, err := json.Marshal(meta)
		if err != nil {
			return false, "", msg.Wrap(msg.Internal, "json: Marshal", script.Path, err)
		}
		stdin = raw
	}

	hookCtx, cancel := withLimit(ctx, script.State)
	defer cancel()

	var sandboxOpt *go_pkg_sandbox.Option
	netOff := false
	if cfg, cfgErr := config.Load(); cfgErr == nil && cfg.HookNetOff {
		netOff = true
		sandboxOpt = &go_pkg_sandbox.Option{Network: go_pkg_sandbox.NetworkDeny}
	}

	cmd, err := go_pkg_sandbox.Wrap(hookCtx, script.Runtime, []string{script.Path}, script.WorkDir, sandboxOpt)
	if err != nil {
		return false, "", msg.Wrap(msg.Denied, "go_pkg_sandbox: Wrap", script.Path, err)
	}
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()

	raw := strings.TrimSpace(stdout.String())
	if i := strings.LastIndexByte(raw, '\n'); i >= 0 {
		if logs := strings.TrimSpace(raw[:i]); logs != "" {
			slog.Debug("hook "+script.Path+": stdout", "log", logs)
		}
		raw = strings.TrimSpace(raw[i+1:])
	}
	if logs := strings.TrimSpace(stderr.String()); logs != "" {
		slog.Debug("hook "+script.Path+": stderr", "log", logs)
	}

	if err := runErr; err != nil {
		if hookCtx.Err() == context.DeadlineExceeded {
			return false, "", msg.New(msg.Timeout, "hook "+script.Path, "exceeded %s", timeoutOf(script.State))
		}
		if hookCtx.Err() != nil {
			return false, "", msg.New(msg.Canceled, "hook "+script.Path, "task was canceled")
		}

		reason := strings.TrimSpace(stderr.String())
		if reason == "" {
			reason = err.Error()
		}
		if netOff && utils.IsNetworkError(stdout.String()+"\n"+stderr.String()) {
			return false, "", msg.New(msg.Unavailable, "hook "+script.Path, "%s; Hook network is disabled, enable it in /config → Hook network if this hook needs network", reason)
		}
		return false, "", msg.New(msg.Upstream, "hook "+script.Path, "%s", reason)
	}

	var out struct {
		Success *int   `json:"success"`
		Debug   string `json:"debug"`
		Error   string `json:"error"`
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out.Success == nil {
		return false, "", msg.New(msg.Invalid, "hook "+script.Path, `stdout must be {"success": 1|0, "debug": string, "error": string}, got %q`, raw)
	}
	if out.Error != "" {
		return false, out.Error, nil
	}
	if *out.Success == 1 {
		return true, out.Debug, nil
	}
	return false, out.Debug, nil
}

func Test(ctx context.Context, name string, input json.RawMessage) (bool, string, error) {
	script, ok := Load("")[name]
	if !ok {
		return false, "", msg.New(msg.NotFound, "hook", "%q is not installed", name)
	}
	return call(ctx, script, input)
}
