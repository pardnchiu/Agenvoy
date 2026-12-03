package file

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
	filehistory "github.com/pardnchiu/agenvoy/internal/tools/history/file"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func registRestoreFile() {
	toolregister.Regist(toolregister.Def{
		Name: "restore_file",
		Description: `Recorded versions of files the tools changed: lists them with version id, time, task and objective (list), diffs the newest one against disk (read), or puts one back, undoing a whole task or bringing back a file write_file(mode=remove) moved aside (restore).
Use for "what was the previous version", "what changed since then", "what was in the part that got deleted", "undo that", "revert to the previous version", "put the file back", "roll back what you just did".
Files as they are now → read_files; any other change → write_file.`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"mode": map[string]any{
					"type":        "string",
					"enum":        []string{"list", "read", "restore"},
					"description": "list: recorded versions, newest first. read: only the newest recorded version of each file in paths, diffed against what is on disk now. restore: put a version back (version) or undo a task (task_id).",
				},
				"filename": map[string]any{
					"type":        "string",
					"description": "Absolute, '~/...', or relative to the work directory, e.g. 'src/main.go'. mode=list: one file to look back over; omit to list changes to every file, narrowed by task_id / from / to. mode=restore with task_id: return only this file instead of every file the task touched; omit to undo every file.",
				},
				"paths": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "mode=read: files to compare, every path batched into one call.",
				},
				"version": map[string]any{
					"type":        "integer",
					"description": "mode=restore: version id from a list row, e.g. 42; enough on its own since it names both the file and the state, and wins over task_id.",
				},
				"task_id": map[string]any{
					"type":        "string",
					"description": "A task id from read_history(target=chat) or 'current' for the task running now. mode=list: only what that task changed. mode=restore without version: undo every file that task touched.",
				},
				"from": map[string]any{
					"type":        "string",
					"description": "mode=list: inclusive local start time: '2026-08-13' (that day at 00:00), '2026-08-13 15:04', '2026-08-13 15:04:05', or RFC3339.",
				},
				"to": map[string]any{
					"type":        "string",
					"description": "mode=list: exclusive local end time, same formats as from; '2026-08-14' ends just before that day starts.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"description": "mode=list: rows newest first (default 3, max 24).",
				},
			},
			"required": []string{"mode"},
		},
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Mode     string `json:"mode"`
				Version  int64  `json:"version"`
				TaskID   string `json:"task_id"`
				Filename string `json:"filename"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
			}

			switch strings.TrimSpace(params.Mode) {
			case "list", "read":
				return filehistory.Handle(ctx, e, args)

			case "restore":
				taskID := strings.TrimSpace(params.TaskID)
				if taskID == "" && params.Version == 0 {
					return "", msg.New(msg.Invalid, "task_id/version", "either task_id or version must be set")
				}

				var narrow []string
				if params.Version == 0 && params.Filename != "" {
					absPath, err := boundary.ResolveWriteIn(e.SessionID, e.WorkDir, params.Filename)
					if err != nil {
						return "", msg.Trace("tools/file/boundary: ResolveWriteIn", "", err)
					}
					narrow = []string{absPath}
				}
				return filehistory.Restore(ctx, e, params.Version, params.TaskID, narrow)
			}
			return "", msg.New(msg.Invalid, "mode", "unknown %q; available: list, read, restore", params.Mode)
		},
	})
}
