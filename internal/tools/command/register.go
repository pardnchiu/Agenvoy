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
		Description: fmt.Sprintf(`Runs one binary in the work directory and returns combined stdout/stderr on exit; rm moves targets to trash.
Use for "run this", "build it", "run the tests", "lint / format the code", and local git (commit, branch, merge).
Several checks → one script that runs them all.
Searching which edits make a check pass → pick a fitting search for that script: greedy on a measurable score (e.g. total error size), beam search or random restarts / simulated annealing to escape a local optimum, binary search for a threshold, backtracking with pruning for hard constraints; print progress each step. Never brute-force all combinations — each candidate costs a full run.
"how far along is it?" on a running background task → read_files the log path from its start result, never guess from missing reports; cat / head / tail → read_files; ls / find / grep / rg → find_files; a URL → fetch_page or http_request; %s; opening a file or link in an app → open_file.`, systemPackageRoute),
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
			"description": "Command argv array; argv[0] is a binary name or executable path: ['git','status'], ['go','test','./...'], ['./prog'], ['/tmp/t/prog']; sh, bash, sudo, rm, cd, open require bare names only.\n- Pipe, redirect, glob, ~, && → ['sh','-c','<cmd>']; otherwise call the binary directly. Inside sh -c, command names must be literal (no $VAR or $(...) in command position); rm and sudo are refused.\n- Script file (including multi-line scripts you write first) → ['sh','<file>'], or sh <file> inside sh -c.\n- cd is refused → use absolute paths, or ['sh','-c','cd <dir> && <cmd>'].\n- Root → ['sudo','<binary>', ...]: no sudo flags, no nested sudo/su; runs unsandboxed.\n- Read-only inspection (git status/log/diff, du, which, docker ps, --version): separate call, never chained with && to a write, so it hits the read-only allowlist and skips confirmation.\n- Unknown binary for a capability → first ['sh','-c','command -v <candidates>'] (prints only installed ones) instead of guessing one per call.\n- Key/token in file or keychain → read and use in the same command, never print first (tool output redacts secrets to ********): ['sh','-c','set -a; . ./.env; set +a; curl -H \"Authorization: Bearer $API_TOKEN\" <url>'], or $(security find-generic-password -s agenvoy -a <KEY> -w) as an arg.",
			"items":       map[string]any{"type": "string"},
			"minItems":    1,
		},
		"network": map[string]any{
			"type":        "boolean",
			"description": "true when reaching a host (git clone/fetch/pull/push, npm/pnpm/yarn/pip install, go mod download, cargo fetch, curl, wget); without it DNS fails. Omit for local-only commands.",
		},
		"write_paths": map[string]any{
			"type":        "array",
			"description": "Absolute paths outside $HOME written by this command, e.g. ['/usr/local']. $HOME is writable without listing except read-only ~/.config/agenvoy (its download/ is writable; skills → write_skill), which cannot be listed. Missing entries fail with a misleading ownership-like permission error: list the path instead of chown/chmod. Still denied when listed → root-owned → argv ['sudo', ...]. Ignored with sudo.",
			"items":       map[string]any{"type": "string"},
		},
		"sandbox": map[string]any{
			"type":        "boolean",
			"description": "false runs unsandboxed with full user permissions (ignores network and write_paths). Use only after the sandbox blocked this exact command with an error network/write_paths cannot fix (diskutil -69863, operation not permitted on a system service); root-owned targets need argv ['sudo', ...] instead. Homebrew (brew install/upgrade/uninstall) nests its own sandbox and fails inside ours: pass false, never sudo.",
			"default":     true,
		},
	}
}
