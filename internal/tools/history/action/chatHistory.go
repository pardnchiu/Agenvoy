package actionHistory

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

const (
	defaultListLimit  = 10
	defaultToolsLimit = 16
	listArgsRunes     = 256
)

func Handle(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
	var params struct {
		Mode      string          `json:"mode"`
		Scope     string          `json:"scope"`
		TaskID    json.RawMessage `json:"task_id"`
		Keyword   string          `json:"keyword"`
		Match     string          `json:"match"`
		TimeRange string          `json:"time_range"`
		Name      string          `json:"name"`
		Args      string          `json:"args"`
		Limit     int             `json:"limit"`
	}
	if len(args) > 0 {
		if err := json.Unmarshal(args, &params); err != nil {
			return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
		}
	}

	params.Mode = strings.TrimSpace(params.Mode)
	taskIDs := parseTaskIDs(params.TaskID)

	full := false
	switch strings.TrimSpace(params.Scope) {
	case "", "reference":
	case "full":
		full = true
	default:
		return "", msg.New(msg.Invalid, "scope", "unknown %q; available: reference, full", params.Scope)
	}
	if params.Mode == "" {
		params.Mode = "list"
		switch {
		case len(taskIDs) > 0 && strings.TrimSpace(params.Name) != "":
			params.Mode = "tool"
		case len(taskIDs) > 0:
			params.Mode = "read"
		case strings.TrimSpace(params.Keyword) != "":
			params.Mode = "search"
		}
	}

	switch params.Mode {
	case "list":
		return list(e, params.Limit)
	case "tool_list":
		return toolList(e, params.Limit)
	case "tool":
		return toolContent(e, taskIDs, strings.TrimSpace(params.Name), params.Args)
	case "read":
		if len(taskIDs) == 0 {
			return "", msg.New(msg.Invalid, "task_id", "required when mode=read")
		}
		return read(ctx, e, taskIDs, full)
	case "search":
		return searchMessages(ctx, e, params.Keyword, params.Match, params.TimeRange, params.Limit)
	}
	return "", msg.New(msg.Invalid, "mode", "unknown %q; available: list, tool_list, tool, read, search", params.Mode)
}

func parseTaskIDs(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}

	var list []string
	if err := json.Unmarshal(raw, &list); err != nil {
		var one string
		if err := json.Unmarshal(raw, &one); err != nil {
			return nil
		}
		list = []string{one}
	}

	ids := make([]string, 0, len(list))
	seen := make(map[string]bool, len(list))
	for _, id := range list {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids
}
