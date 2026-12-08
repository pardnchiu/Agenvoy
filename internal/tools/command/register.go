package command

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"

	"github.com/pardnchiu/agenvoy/configs"
	agenttypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	"github.com/pardnchiu/agenvoy/internal/tools/interactive"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
	"github.com/pardnchiu/go-pkg/utils/msg"
)

func Register() {
	properties := commandProperties()
	maps.Copy(properties, backgroundProperties())

	toolregister.Regist(toolregister.Def{
		Name:    "run_command",
		Timeout: configs.RUN_COMMAND_TIMEOUT,
		Description: fmt.Sprintf(`Runs one binary in the work directory and returns its combined stdout/stderr once it exits; networking is off unless network: true, and rm moves its targets to the trash.
Use for "run this", "build it", "run the tests", "lint / format the code", and local git work (commit, branch, merge).
A job that could take over %d minutes, a watcher (--watch, chokidar, npm run sass/build/dev), the same command across different folders,
or the user asking for the background ("run it in the background", "take your time", "let me know when it's done") → background: true; anything else runs in the foreground;
"how far along is it?" on a running background task → read_files the log path its start result gave, never guess from missing reports; cat / head / tail → read_files; ls / find / grep / rg → find_files;
a URL → fetch_page or http_request; %s; opening a file or link in an app → open_file.`, configs.BACKGROUND_THRESHOLD_MIN, systemPackageRoute),
		Parameters: map[string]any{
			"type":       "object",
			"properties": properties,
			"required":   []string{"argv"},
		},
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				commandParams
				Background bool     `json:"background"`
				TimeoutMin int      `json:"timeout_min"`
				Keywords   []string `json:"keywords"`
				Objective  string   `json:"objective"`
				Next       string   `json:"next"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
			}
			unsandboxed := params.unsandboxed() || agenttypes.AutoModeFrom(ctx)&agenttypes.AutoModeSkipSandbox != 0
			if !params.Background {
				return runCommand(ctx, e, params.Argv, params.WritePaths, params.Network, unsandboxed, nil)
			}
			if !interactive.BackgroundAllowed(ctx) || agenttypes.AutoModeFrom(ctx) != agenttypes.AutoModeOff {
				return "", msg.New(msg.Unavailable, "background", "not available in this session; run it with background: false")
			}
			return runCommand(ctx, e, params.Argv, params.WritePaths, params.Network, unsandboxed, &backgroundSpec{
				timeoutMin: params.TimeoutMin,
				watch:      newWatch(params.Keywords),
				goal:       interactive.BackgroundGoal{Objective: params.Objective, Next: params.Next},
			})
		},
	})
}

type commandParams struct {
	Argv       []string `json:"argv"`
	Sandbox    *bool    `json:"sandbox"`
	Network    bool     `json:"network"`
	WritePaths []string `json:"write_paths"`
}

func (p commandParams) unsandboxed() bool {
	return p.Sandbox != nil && !*p.Sandbox
}

func commandProperties() map[string]any {
	return map[string]any{
		"argv": map[string]any{
			"type":        "array",
			"description": "The command as an argv array; the first item is a bare binary name, not a path: ['git','status'], ['go','test','./...'].\n- Pipe, redirect, glob, ~ or && → ['sh','-c','<full command>']; otherwise call the binary directly. Inside sh -c, command names are literal (no $VAR or $(...) in command position); rm and sudo are refused there.\n- Script file, including a multi-line script you write first → ['sh','<file>'], or sh <file> inside sh -c; ./<file> is refused like any path in command position.\n- cd is refused → absolute paths, or ['sh','-c','cd <dir> && <command>'].\n- Root → ['sudo','<binary>', ...]: no sudo flags, no nested sudo or su; runs outside the sandbox.\n- Related steps go in one ['sh','-c','<step>; <step> && <step>'] call instead of one call per step; every call is a full model round trip. Exception: read-only inspection (git status / log / diff, du, which, docker ps, --version) chained to a command that writes loses the read-only allowlist, so when writes ask for confirmation, keep that inspection in its own call.\n- A capability rather than an exact binary → first ['sh','-c','command -v <every candidate>'], which prints only the installed ones, instead of guessing one name per call.\n- A key or token in a file or the keychain → read and use it in the same command, never read it out first, since secrets in tool output come back as ********: ['sh','-c','set -a; . ./.env; set +a; curl -H \"Authorization: Bearer $API_TOKEN\" <url>'], or $(security find-generic-password -s agenvoy -a <KEY> -w) as an argument.",
			"items":       map[string]any{"type": "string"},
			"minItems":    1,
		},
		"network": map[string]any{
			"type":        "boolean",
			"description": "true when the command has to reach a host: git clone / fetch / pull / push, npm / pnpm / yarn / pip install, go mod download, cargo fetch, curl, wget. Without it these fail to resolve the host; leave it out for anything that only touches local files.",
		},
		"write_paths": map[string]any{
			"type":        "array",
			"description": "Absolute paths outside $HOME this command writes to, e.g. ['/usr/local'] for a system install; paths under $HOME are writable and need not be listed, except ~/.config/agenvoy, which is read-only (its download/ stays writable; skills go through write_skill) and cannot be listed. The sandbox only allows writes under $HOME, so a missing entry fails with a permission error that looks like file ownership and is not one: list the path here instead of running chown or chmod. A path still denied while listed is root-owned → argv ['sudo', ...]. Ignored when argv starts with sudo.",
			"items":       map[string]any{"type": "string"},
		},
		"sandbox": map[string]any{
			"type":        "boolean",
			"description": "false runs the command outside the sandbox with the user's full permissions; network and write_paths are then ignored. Use it only after the sandbox blocked this exact command with an error network or write_paths cannot fix (diskutil -69863, operation not permitted on a system service); a root-owned target needs argv ['sudo', ...] instead. Homebrew (brew install / upgrade / uninstall) runs its own sandbox, which cannot nest: pass false, never sudo.",
			"default":     true,
		},
	}
}
