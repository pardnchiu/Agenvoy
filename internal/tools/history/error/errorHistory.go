package errorHistory

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/agents/exec/memory"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

const (
	defaultSearchLimit = 4
	maxSearchLimit     = 16
)

func init() {
	registWriteError()
}

func Handle(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
	var params struct {
		Mode    string `json:"mode"`
		Keyword string `json:"keyword"`
		Limit   int    `json:"limit"`
		Hash    string `json:"hash"`
	}
	if len(args) > 0 {
		if err := json.Unmarshal(args, &params); err != nil {
			return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
		}
	}

	params.Mode = strings.TrimSpace(params.Mode)
	params.Hash = strings.TrimSpace(params.Hash)
	if params.Mode == "" {
		params.Mode = "search"
		if params.Hash != "" {
			params.Mode = "read"
		}
	}

	switch params.Mode {
	case "search":
		keyword := strings.TrimSpace(params.Keyword)
		if keyword == "" {
			return "", msg.New(msg.Invalid, "keyword", "required when mode=search")
		}
		limit := params.Limit
		if limit <= 0 {
			limit = defaultSearchLimit
		}
		return memory.Search(ctx, "", keyword, min(limit, maxSearchLimit)), nil

	case "read":
		if params.Hash == "" {
			return "", msg.New(msg.Invalid, "hash", "required when mode=read")
		}
		return memory.Read(params.Hash), nil
	}
	return "", msg.New(msg.Invalid, "mode", "unknown %q; available: search, read", params.Mode)
}
