package history

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	actionhistory "github.com/pardnchiu/agenvoy/internal/tools/history/action"
	errorhistory "github.com/pardnchiu/agenvoy/internal/tools/history/error"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func init() {
	toolregister.Regist(toolregister.Def{
		Name:        "read_history",
		SystemUse:   true,
		AlwaysAllow: true,
		Concurrent:  true,
		Description: `Looks back over what happened before, picked by target: this session's past runs with their tool calls, outputs, replies and messages (chat); tool failures kept across sessions, each with the fix that resolved it (error).
Use for "what did we just do", "have we handled this before", "what did that search find", "show the report from earlier", "what did we talk about yesterday", and before re-running a fetch, search or report this session may already have (chat); "this tool keeps failing", "how did we fix this error last time", before a second retry with no error hint injected, or a tool reply "no data: {hash}" (error).
Files in the workspace → read_files; past versions of a file or putting one back → restore_file; storing a confirmed fix → write_error; the full recovery loop → read_guides(topics=[tool_error]).`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"target": map[string]any{
					"type":        "string",
					"enum":        []string{"chat", "error"},
					"description": "chat: this session's runs and messages. error: tool failures and their fixes across sessions. Decides which modes and parameters apply.",
				},
				"mode": map[string]any{
					"type":        "string",
					"enum":        []string{"list", "tool_list", "tool", "read", "search"},
					"description": "target=chat: list = recent runs, newest first; tool_list = reusable outputs across recent runs (fetch_page, search_web, http_request, download_file, generate_image, invoke_subagent, mcp__/script_/ext_ tools), check it before fetching anything; tool = one call's raw output; read = whole runs; search = past messages. Omitted: task_id + name → tool, task_id → read, keyword → search, otherwise list. target=error: search = past records matching keyword, each with the fix that worked, apply it; read = one record by hash. Omitted: hash → read, otherwise search.",
				},
				"task_id": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "target=chat: task ids from list or tool_list rows; mode=read takes several, mode=tool uses only the first.",
				},
				"scope": map[string]any{
					"type":        "string",
					"enum":        []string{"reference", "full"},
					"description": "target=chat, mode=read: reference keeps the outputs tool_list covers and lists other calls by name only; full keeps every call's arguments and output.",
					"default":     "reference",
				},
				"name": map[string]any{
					"type":        "string",
					"description": "target=chat, mode=tool: the tool name exactly as in the tool_list row, e.g. 'fetch_page'.",
				},
				"args": map[string]any{
					"type":        "string",
					"description": "target=chat, mode=tool: that row's arguments string, matched exactly; needed only when the run called the tool more than once.",
				},
				"keyword": map[string]any{
					"type":        "string",
					"description": "mode=search. target=chat: the core noun to look for, e.g. 'redis TTL'. target=error, required: tool name, error symptom or parameter trait, e.g. 'fetch_page 403', 'run_command network'.",
				},
				"match": map[string]any{
					"type":        "string",
					"enum":        []string{"semantic", "keyword"},
					"description": "target=chat, mode=search: semantic matches meaning in recent messages; keyword matches exact text across the full history, archive included.",
					"default":     "semantic",
				},
				"time_range": map[string]any{
					"type":        "string",
					"enum":        slices.Sorted(maps.Keys(configs.TIME_RANGES)),
					"description": "target=chat, mode=search: how far back to look; an unknown value falls back to the default.",
				},
				"hash": map[string]any{
					"type":        "string",
					"description": "target=error, mode=read: error hash, 8-char hex from a search row or a \"no data: {hash}\" reply, e.g. 'a1b2c3d4'.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "target=chat: list = runs shown (default 10), tool_list = runs scanned (default 16), search = hits per source (default 8, max 32). target=error, mode=search: max records (default 4, max 16).",
				},
			},
			"required": []string{"target"},
		},
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Target string `json:"target"`
			}
			if len(args) > 0 {
				if err := json.Unmarshal(args, &params); err != nil {
					return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
				}
			}

			switch strings.TrimSpace(params.Target) {
			case "chat":
				return actionhistory.Handle(ctx, e, args)

			case "error":
				return errorhistory.Handle(ctx, e, args)
			}
			return "", msg.New(msg.Invalid, "target", "unknown %q; available: chat, error", params.Target)
		},
	})
}
