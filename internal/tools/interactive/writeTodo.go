package interactive

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	"github.com/pardnchiu/go-pkg/utils/msg"

	agenttypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

type todoInput struct {
	Content    string `json:"content"`
	Status     string `json:"status"`
	ActiveForm string `json:"active_form,omitempty"`
}

func registWriteTodo() {
	toolregister.Regist(toolregister.Def{
		Name:        "write_todo",
		AlwaysAllow: true,
		Concurrent:  true,
		Description: `Shows a live task checklist; records progress and runs nothing.
Use for analysis gathering data across several sources or rounds before concluding ("analyze ...", "research ...", "compare ...", "evaluate ...", weekly report, pre-market brief), or a multi-step active Skill: call before the first tool call; N fanned-out searches/subagents = N steps.
Smalltalk, single lookup, or direct work (fix, edit, build, run commands) of any length → skip.`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"todos": map[string]any{
					"type":        "array",
					"description": "Full ordered list each call (replaces previous): exactly one in_progress, or none when all completed; completing a step marks it completed and the next in_progress in the same call. Tell the user before changing remaining steps mid-run; a new objective after a completed list starts fresh. When the task writes or ports a file, the first step writes that file (a rough version), before any probing or testing; checks and fixes follow — a rough file beats running out of turns with none.",
					"minItems":    1,
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"content": map[string]any{
								"type":        "string",
								"description": "Imperative step title, e.g. 'Add lang toggle to nav'.",
							},
							"status": map[string]any{
								"type":        "string",
								"enum":        []string{agenttypes.TodoPending, agenttypes.TodoInProgress, agenttypes.TodoCompleted},
								"description": "pending, in_progress (the single active step), or completed.",
							},
							"active_form": map[string]any{
								"type":        "string",
								"description": "Running-state label, e.g. 'Adding lang toggle'; omitted → content.",
							},
						},
						"required": []string{"content", "status"},
					},
				},
			},
			"required": []string{"todos"},
		},
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Todos []todoInput `json:"todos"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
			}
			if len(params.Todos) == 0 {
				return "", msg.New(msg.Invalid, "todos", "must contain at least one item")
			}

			todos := make([]agenttypes.TodoItem, 0, len(params.Todos))
			var done, doing, pending int
			for i, in := range params.Todos {
				content := strings.TrimSpace(in.Content)
				if content == "" {
					return "", msg.New(msg.Invalid, "todos", "#%d has empty content", i+1)
				}
				status := strings.TrimSpace(in.Status)
				switch status {
				case agenttypes.TodoCompleted:
					done++
				case agenttypes.TodoInProgress:
					doing++
				case agenttypes.TodoPending, "":
					status = agenttypes.TodoPending
					pending++
				default:
					return "", msg.New(msg.Invalid, "todos", "#%d has invalid status %q (want pending / in_progress / completed)", i+1, in.Status)
				}
				todos = append(todos, agenttypes.TodoItem{
					Content:    content,
					Status:     status,
					ActiveForm: strings.TrimSpace(in.ActiveForm),
				})
			}
			if doing > 1 {
				return "", msg.New(msg.Invalid, "todos", "only one may be in_progress at a time, got %d", doing)
			}

			sessionID, taskHash := "", ""
			if e != nil {
				sessionID, taskHash = e.SessionID, e.PendingTask
			}
			if taskHash != "" {
				if err := WriteTodos(sessionID, taskHash, todos); err != nil {
					return "", msg.Trace("WriteTodos", "", err)
				}
			}

			result := fmt.Sprintf("checklist saved: %d step(s) — %d done, %d in progress, %d pending", len(todos), done, doing, pending)
			if doing == 0 && pending == 0 && !reportWritten(e) {
				result += "\nplan complete, no report written this task: long-form deliverable (analysis / research / comparison, past ~400 words, or a table plus commentary) → call write_result with every detail now, and reply with the key-point overview in that same message; short answer → reply directly"
			}
			return result, nil
		},
	})
}

func reportWritten(e *tooltypes.Executor) bool {
	for _, path := range e.EditedFiles() {
		name := filepath.Base(path)
		if strings.HasPrefix(name, "report-") && (strings.HasSuffix(name, ".md") || strings.HasSuffix(name, ".html")) {
			return true
		}
	}
	return false
}

func WriteTodos(sessionID, taskHash string, todos []agenttypes.TodoItem) error {
	if taskHash == "" {
		return nil
	}
	pendingMu.Lock()
	defer pendingMu.Unlock()

	path := filesystem.PendingMetaPath(sessionID, taskHash)
	if !go_pkg_filesystem_reader.Exists(path) {
		return nil
	}
	meta, err := go_pkg_filesystem.ReadJSON[pendingMeta](path)
	if err != nil {
		meta = pendingMeta{}
	}
	meta.Todos = todos
	if writeErr := writePending(sessionID, taskHash, &meta); writeErr != nil {
		return msg.Trace("writePending", "", writeErr)
	}
	return nil
}

func LoadTodos(sessionID, taskHash string) []agenttypes.TodoItem {
	if taskHash == "" {
		return nil
	}
	meta, err := go_pkg_filesystem.ReadJSON[pendingMeta](filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		return nil
	}
	return meta.Todos
}
