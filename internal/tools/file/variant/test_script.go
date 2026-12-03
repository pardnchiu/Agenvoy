package variant

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"time"

	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	go_pkg_sandbox "github.com/pardnchiu/go-pkg/sandbox"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

var scriptRuntime = map[string]string{
	".py": "python3",
	".js": "node",
}

func registTestScript() {
	toolregister.Regist(toolregister.Def{
		Name: "test_script",
		Description: `Runs one .py or .js script in the sandbox (60s limit) with JSON on stdin and returns its stdout, or its stderr as the error; a script tool's tool.json is not checked (write_tool(mode=validate) does that).
Use for "test this script", "check the script works", and after every write_tool or write_hook write or patch before the tool or hook is used for real.
It fails → fix it with write_tool(mode=patch) or write_hook(mode=patch), then test again; checking tool.json → write_tool(mode=validate); checking a hook's format → write_hook(mode=validate).`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "One script ending in .py (run with python3) or .js (run with node), absolute, ~ or relative to the work directory, e.g. '~/.config/agenvoy/tools/script/ip_geolocation_lookup/script.py', '~/.config/agenvoy/hooks/before_tool_call.js', 'scripts/check.js'.",
				},
				"input": map[string]any{
					"type":        "string",
					"description": "JSON string fed to the script on stdin, e.g. '{\"ip\":\"8.8.8.8\"}'; for a script tool, shaped like its parameters; for a hook, the fields its state receives, listed in reasoning_guide(hook_generate).",
					"default":     "{}",
				},
			},
			"required": []string{"path"},
		},
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Path  string `json:"path"`
				Input string `json:"input"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
			}

			var sessionID, workDir string
			if e != nil {
				sessionID, workDir = e.SessionID, e.WorkDir
			}
			return testScript(ctx, sessionID, workDir, params.Path, params.Input)
		},
	})
}

func testScript(ctx context.Context, sessionID, workDir, path, input string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", msg.New(msg.Invalid, "path", "required")
	}

	runtime, ok := scriptRuntime[strings.ToLower(filepath.Ext(path))]
	if !ok {
		return "", msg.New(msg.Invalid, "path", "%q is not a .py or .js script", path)
	}

	input = strings.TrimSpace(input)
	if input == "" {
		input = "{}"
	}

	baseDir := boundary.BaseDir(workDir)
	absPath, err := boundary.ResolveRead(sessionID, baseDir, path)
	if err != nil {
		return "", msg.Trace("tools/file/boundary: ResolveRead", "", err)
	}
	if !go_pkg_filesystem_reader.IsFile(absPath) {
		return "", msg.New(msg.NotFound, "script", "%s", absPath)
	}

	execCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	cmd, err := go_pkg_sandbox.Wrap(execCtx, runtime, []string{absPath}, baseDir, nil)
	if err != nil {
		return "", msg.Wrap(msg.Internal, "go_pkg_sandbox: Wrap", "", err)
	}

	cmd.Stdin = strings.NewReader(input)

	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := go_pkg_sandbox.Run(cmd); err != nil {
		if stderr.Len() > 0 {
			return "", msg.New(msg.Upstream, "script", "error: %s", strings.TrimSpace(stderr.String()))
		}
		return "", msg.Wrap(msg.Internal, "go_pkg_sandbox: Run", "", err)
	}

	return strings.TrimSpace(stdout.String()), nil
}
