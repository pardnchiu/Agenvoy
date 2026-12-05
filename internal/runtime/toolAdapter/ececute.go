package toolAdapter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"time"

	go_pkg_sandbox "github.com/pardnchiu/go-pkg/sandbox"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
)

func (t *Translator) Execute(ctx context.Context, name string, args json.RawMessage, workDir string) (string, error) {
	key := strings.TrimPrefix(name, t.prefix)
	data, ok := t.scripts[key]
	if !ok {
		return "", msg.New(msg.NotFound, "script tool", "%s", key)
	}

	runtime := runtimeMap[data.language]
	if runtime == "" {
		return "", msg.New(msg.Invalid, "runtime", "unsupported: %s", data.language)
	}

	input := string(args)
	if input == "" || input == "null" {
		input = "{}"
	}

	timeout := configs.DEFAULT_TOOL_TIMEOUT
	if data.Doc.Timeout > 0 {
		timeout = time.Duration(data.Doc.Timeout) * time.Second
	}

	execCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd, err := go_pkg_sandbox.Wrap(execCtx, runtime, []string{data.scriptPath}, workDir, nil)
	if err != nil {
		return "", msg.Wrap(msg.Denied, "go_pkg_sandbox: Wrap", "", err)
	}

	cmd.Stdin = strings.NewReader(input)

	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return "", msg.Wrap(msg.Internal, "exec: Cmd.Start", "", err)
	}

	start := time.Now()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	for {
		select {
		case err := <-done:
			if err != nil {
				if execCtx.Err() == context.DeadlineExceeded {
					return "", msg.New(msg.Timeout, "script execution", "timeout: %s", timeout)
				}
				var exitErr *exec.ExitError
				if errors.As(err, &exitErr) || stderr.Len() > 0 {
					reason := strings.TrimSpace(stderr.String())
					if reason == "" {
						reason = strings.TrimSpace(stdout.String())
					}
					if reason == "" {
						reason = err.Error()
					}
					return "", msg.New(msg.Upstream, "script", "error: %s", reason)
				}
				return "", msg.Wrap(msg.Internal, "exec", "", err)
			}
			return strings.TrimSpace(stdout.String()), nil

		case <-ticker.C:
			slog.Debug("running",
				slog.String("name", key),
				slog.String("elapsed", fmt.Sprintf("%ds/%ds", int(time.Since(start).Seconds()), int(timeout.Seconds()))))
		}
	}
}
