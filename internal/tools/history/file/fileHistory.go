package fileHistory

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

const (
	maxHistoryRows = 24
	defaultRows    = 3
)

func Handle(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
	var params struct {
		Mode   string          `json:"mode"`
		Path   string          `json:"path"`
		Paths  []string        `json:"paths"`
		TaskID json.RawMessage `json:"task_id"`
		From   string          `json:"from"`
		To     string          `json:"to"`
		Limit  int             `json:"limit"`
	}
	if len(args) > 0 {
		if err := json.Unmarshal(args, &params); err != nil {
			return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
		}
	}

	params.Mode = strings.TrimSpace(params.Mode)
	if params.Mode == "" {
		params.Mode = "list"
		if len(params.Paths) > 0 {
			params.Mode = "read"
		}
	}

	switch params.Mode {
	case "list":
		path := strings.TrimSpace(params.Path)
		if path == "" && len(params.Paths) == 1 {
			path = params.Paths[0]
		}
		if path == "" && len(params.Paths) > 1 {
			return "", msg.New(msg.Invalid, "paths", "mode=list takes one path; pass them as paths with mode=read, or call once per file")
		}
		taskID := ""
		var ids []string
		if json.Unmarshal(params.TaskID, &ids) == nil && len(ids) > 0 {
			taskID = ids[0]
		} else {
			_ = json.Unmarshal(params.TaskID, &taskID)
		}
		return list(ctx, e, path, taskID, params.From, params.To, params.Limit)
	case "read":
		paths := params.Paths
		if len(paths) == 0 && strings.TrimSpace(params.Path) != "" {
			paths = []string{params.Path}
		}
		if len(paths) == 0 {
			return "", msg.New(msg.Invalid, "paths", "required when mode=read")
		}
		return read(ctx, e, paths)
	}
	return "", msg.New(msg.Invalid, "mode", "unknown %q; available: list, read", params.Mode)
}
