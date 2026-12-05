package subagent

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"time"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	agenttypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	"github.com/pardnchiu/agenvoy/internal/tools/interactive"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func Register() {
	registSubagents()
}

func invokeProperties() map[string]any {
	return map[string]any{
		"task": map[string]any{
			"type":        "string",
			"description": "The subtask, written to stand on its own: the leg sees none of this conversation.",
		},
		"report_name": map[string]any{
			"type":        "string",
			"description": "Short kebab-case name naming the leg's job and entity, e.g. nvda-news, tsmc-earnings; the report is saved as temp-<report_name>.md, a taken name gets a random suffix, blank uses a random name.",
			"default":     "",
		},
		"self_id": map[string]any{
			"type":        "string",
			"description": "The self id of the existing non-temp session to run in, spelled exactly as invoke_subagent(mode=list) prints it; set it verbatim when the user delegates by name, otherwise leave EMPTY. Never invent a descriptive label: an unmatched value resolves to nothing and the run becomes a temp session anyway. Broad parallel fan-out stays anonymous.",
			"default":     "",
		},
		"model": map[string]any{
			"type":        "string",
			"description": "Required for invoke. Worker model for the leg: map the leg's one job to its work kind and take the first model read_guides(topics=[subagent_dispatch]) lists for it; it overrides the model a `self_id` session is pinned to. `auto` defers to that session's pinned model, else the dispatcher picks from the task as for a normal request. An unregistered or `pass`-tier name is rejected.",
			"default":     "",
		},
		"reasoning": map[string]any{
			"type":        "string",
			"enum":        reasoningLevels,
			"default":     configs.REASONING_AUTO,
			"description": "Thinking depth; overrides a `self_id` session's own setting. Pass `low` for gathering, since depth multiplies across the fan-out; raise it only for a leg whose own written output must reason rather than gather. `auto` defers to that session's setting, else the dispatcher picks it at one extra dispatcher call per leg.",
		},
		"new": map[string]any{
			"type":        "boolean",
			"description": "Only matters when `self_id` resolves to a named session; a temp session always starts clean. true ignores that session's history, summary and past tool records for this run (nothing is deleted); false continues its earlier work. Omitted: false when `self_id` resolves, otherwise true.",
		},
		"system_prompt": map[string]any{
			"type":        "string",
			"description": "Extra role or constraints appended to the leg's system prompt, e.g. 'Cite a URL for every figure.'",
			"default":     "",
		},
		"exclude_tools": map[string]any{
			"type":        "array",
			"items":       map[string]any{"type": "string"},
			"description": "Extra tool names to exclude on top of the fixed set, which cannot be lifted: invoke_subagent, write_file, restore_file, write_tool, write_skill, write_hook, test_script, write_result, read_html_templates, generate*, open_file, write_schedule, store_secret, the TUI-only tools, and ask_user for background legs.",
			"default":     []string{},
		},
	}
}

func registSubagents() {
	properties := invokeProperties()
	maps.Copy(properties, interactive.BackgroundGoalProperties())
	properties["background"] = map[string]any{
		"type":        "boolean",
		"description": fmt.Sprintf("mode=invoke: true starts the leg in the background and returns a task id at once. Set it when any leg of one dispatch could take over %d minutes (multi-source research, broad data gathering); when the same kind of task fans out over different folders or targets, e.g. one /wiki-generate per folder; or when the user asks for the background (\"run it in the background\", \"take your time\", \"let me know when it's done\"), which always runs this way. Legs started in the same turn form one group: while this task is open each finished leg's report arrives here; once it has ended, the group runs objective + next as its own task when all of its legs finish. Start every leg of a group in the same turn so they share one objective and next; when the user's ask continues after the gathering (\"then push the summary to telegram\", \"compile it into a report\"), put that action in next. At most %d background tasks run per session, run_command with background: true included. Pairs with objective, next and timeout_min, which are read only when true.", configs.BACKGROUND_THRESHOLD_MIN, configs.MAX_BACKGROUND_TASKS),
		"default":     false,
	}
	properties["timeout_min"] = map[string]any{
		"type":        "integer",
		"description": fmt.Sprintf("background=true: minutes before the leg is stopped and reported as failed, 1-%d. Set it near the expected research time so a stuck leg fails early instead of holding the task for the full window.", configs.MAX_BACKGROUND_TIMEOUT_MIN),
		"minimum":     1,
		"maximum":     configs.MAX_BACKGROUND_TIMEOUT_MIN,
		"default":     configs.MAX_BACKGROUND_TIMEOUT_MIN,
	}
	properties["mode"] = map[string]any{
		"type":        "string",
		"enum":        []string{"invoke", "list"},
		"description": "invoke: run the task in a subagent session; every other parameter except self_id applies to invoke only. list: the sessions whose self id contains `self_id`, with their roles; run it when the user delegates by name, then invoke with the self id it prints. Omitted: task given → invoke, otherwise list.",
		"default":     "invoke",
	}
	properties["self_id"] = map[string]any{
		"type":        "string",
		"description": "mode=list: required, the delegated name to resolve (case-insensitive substring of the self id). mode=invoke: the self id of the existing non-temp session to run in, spelled exactly as mode=list prints it; set it verbatim when the user delegates by name, otherwise leave EMPTY. Never invent a descriptive label: an unmatched value resolves to nothing and the run becomes a temp session anyway. Broad parallel fan-out stays anonymous.",
		"default":     "",
	}

	toolregister.Regist(toolregister.Def{
		Name:        "invoke_subagent",
		AlwaysAllow: true,
		Concurrent:  true,
		Timeout:     time.Duration(configs.MAX_SUBAGENT_TIMEOUT_MIN) * time.Minute,
		Description: fmt.Sprintf(`Runs a subtask in its own session and waits for it (invoke), starts it in the background and returns a task id at once (background: true), or lists named agents' self ids and roles (list); an invoke returns a usage header and the path of the saved report, which you read_files and relay, since "dispatched" is not an answer.
Use for "call X", "ask X to ...", "have X look into ..." (naming an agent is an order: dispatch to X, never answer it yourself), and for fan-out when one lookup repeats across 3+ entities or one question needs 2+ source classes searched independently ("research ...", "gather data on ...", "compile a report" across several targets or sources).
Any leg that could take over %[2]d minutes, the same kind of task fanned out over different folders or targets (e.g. one /wiki-generate per folder), or the user asking for the background ("run it in the background", "take your time", "let me know when it's done") → background: true; protocol and model tiers → read_guides(topics=[subagent_dispatch]). One job per leg, one call per leg, %[1]d at a time.`, min(configs.MAX_CONCURRENT_TOOLS, configs.MAX_CONCURRENT_SUBAGENTS), configs.BACKGROUND_THRESHOLD_MIN),
		Parameters: map[string]any{
			"type":       "object",
			"properties": properties,
		},
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params invokeParams
			if len(args) > 0 {
				if err := json.Unmarshal(args, &params); err != nil {
					return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
				}
			}

			mode := strings.TrimSpace(params.Mode)
			if mode == "" {
				mode = "list"
				if strings.TrimSpace(params.Task) != "" {
					mode = "invoke"
				}
			}

			switch mode {
			case "invoke":
				if !params.Background {
					return invokeSubagent(ctx, e, params, false)
				}
				if !interactive.BackgroundAllowed(ctx) || agenttypes.AutoModeFrom(ctx) != agenttypes.AutoModeOff {
					return "", msg.New(msg.Unavailable, "background", "not available in this session; run it with background: false")
				}
				return invokeSubagent(ctx, e, params, true)
			case "list":
				if strings.TrimSpace(params.SelfID) == "" {
					return "", msg.New(msg.Invalid, "self_id", "required when mode=list")
				}
				return listSessions(params.SelfID), nil
			}
			return "", msg.New(msg.Invalid, "mode", "unknown mode %q; available: invoke, list", mode)
		},
	})
}
