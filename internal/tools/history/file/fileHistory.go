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
		Mode     string   `json:"mode"`
		Filename string   `json:"filename"`
		Paths    []string `json:"paths"`
		TaskID   string   `json:"task_id"`
		From     string   `json:"from"`
		To       string   `json:"to"`
		Limit    int      `json:"limit"`
	}
	if len(args) > 0 {
		if err := json.Unmarshal(args, &params); err != nil {
			return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
		}
	}

	switch strings.TrimSpace(params.Mode) {
	case "list":
		path := strings.TrimSpace(params.Filename)
		if path == "" && len(params.Paths) == 1 {
			path = params.Paths[0]
		}
		if path == "" && len(params.Paths) > 1 {
			return "", msg.New(msg.Invalid, "paths", "mode=list takes one file; pass it as filename, or use mode=read for several")
		}
		return list(ctx, e, path, params.TaskID, params.From, params.To, params.Limit)
	case "read":
		paths := params.Paths
		if len(paths) == 0 && strings.TrimSpace(params.Filename) != "" {
			paths = []string{params.Filename}
		}
		if len(paths) == 0 {
			return "", msg.New(msg.Invalid, "paths", "required when mode=read")
		}
		return read(ctx, e, paths)
	}
	return "", msg.New(msg.Invalid, "mode", "unknown %q; available: list, read", params.Mode)
}
