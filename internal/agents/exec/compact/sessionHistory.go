package compact

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"

	go_llm_router "github.com/pardnchiu/go-llm-router/core"
	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/agents"
	agentsummary "github.com/pardnchiu/agenvoy/internal/agents/exec/summary"
	agenttypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	sessionhistory "github.com/pardnchiu/agenvoy/internal/session/history"
	sessionlog "github.com/pardnchiu/agenvoy/internal/session/log"
)

type compactExchange struct {
	start int
	end   int
}

var (
	compactJSONRegex = regexp.MustCompile(`\{[^{}]*"remove"\s*:\s*\[[^]]*\][^{}]*\}`)
)

func SessionHistory(ctx context.Context, sessionID string) (int, error) {
	if sessionID == "" {
		return 0, msg.New(msg.Invalid, "session id", "required")
	}

	compactCtx, cancel := context.WithTimeout(
		agenttypes.WithSessionID(ctx, sessionID),
		2*time.Duration(configs.AGENT_SEND_TIMEOUT_SEC)*time.Second,
	)
	defer cancel()

	old, _ := sessionhistory.Get(sessionID)
	if len(old) < 4 {
		syncActionLog(sessionID, old)
		return 0, nil
	}

	agent := agents.ModelSet().Fallback
	if agent == nil {
		return 0, msg.New(msg.Unavailable, "compact agent", "none available")
	}

	exchanges := groupExchanges(old)
	if len(exchanges) < 2 {
		syncActionLog(sessionID, old)
		return 0, nil
	}

	removeSet := preFilter(old, exchanges)

	var remaining []int
	for i := range exchanges {
		if !removeSet[i] {
			remaining = append(remaining, i)
		}
	}

	if len(remaining) >= 2 {
		llmRemove, err := identifyRemovable(compactCtx, agent, old, exchanges, remaining)
		if err != nil {
			slog.Debug("compact: LLM pass failed, using pre-filter only",
				slog.String("session", sessionID),
				slog.String("error", err.Error()))
		} else {
			for idx := range llmRemove {
				removeSet[idx] = true
			}
		}
	}

	if len(removeSet) == 0 {
		syncActionLog(sessionID, old)
		return 0, nil
	}

	kept := make([]sessionhistory.Record, 0, len(old))
	removed := 0
	for i, ex := range exchanges {
		if removeSet[i] {
			removed += ex.end - ex.start
			continue
		}
		kept = append(kept, old[ex.start:ex.end]...)
	}
	if removed == 0 {
		syncActionLog(sessionID, old)
		return 0, nil
	}

	if err := sessionhistory.Replace(sessionID, kept); err != nil {
		return 0, msg.Trace("session/history: Replace", "", err)
	}

	syncActionLog(sessionID, kept)
	return removed, nil
}

func syncActionLog(sessionID string, messages []sessionhistory.Record) {
	var keptContents []string
	for _, msg := range messages {
		if msg.Role == "user" {
			keptContents = append(keptContents, msg.Text())
		}
	}
	sessionlog.RetainExchanges(sessionID, keptContents)
}

func groupExchanges(messages []sessionhistory.Record) []compactExchange {
	var list []compactExchange
	current := -1
	for i, msg := range messages {
		if msg.Role == "user" {
			if current >= 0 {
				list = append(list, compactExchange{start: current, end: i})
			}
			current = i
		}
	}
	if current >= 0 {
		list = append(list, compactExchange{start: current, end: len(messages)})
	}
	return list
}

func preFilter(messages []sessionhistory.Record, exchanges []compactExchange) map[int]bool {
	removeSet := make(map[int]bool)
	seen := make(map[string]bool)

	for i, one := range slices.Backward(exchanges) {
		content := strings.TrimSpace(messages[one.start].Text())
		key := messages[one.start].Path + "\n" + content
		if content == "" || seen[key] {
			removeSet[i] = true
			continue
		}
		seen[key] = true
	}

	return removeSet
}

func identifyRemovable(ctx context.Context, agent agenttypes.Agent, messages []sessionhistory.Record, exchanges []compactExchange, indices []int) (map[int]bool, error) {
	var sb strings.Builder
	for _, i := range indices {
		ex := exchanges[i]
		fmt.Fprintf(&sb, "=== Exchange %d ===\n", i)
		for _, msg := range messages[ex.start:ex.end] {
			fmt.Fprintf(&sb, "[%s] %s\n", msg.Role, go_pkg_utils.TruncateString(msg.Text(), 512))
		}
		sb.WriteString("\n")
	}

	str := agentsummary.Send(ctx, agent, agenttypes.SessionIDFrom(ctx), nil, []go_llm_router.Message{
		{Role: "system", Content: strings.TrimSpace(configs.CompactHistoryPrompt)},
		{Role: "user", Content: sb.String()},
	}, go_llm_router.ReasoningMedium, CheckThreshold)
	if str == "" {
		return nil, msg.New(msg.Upstream, "compact response", "no usable response")
	}

	return parseRemoveIndices(str, len(exchanges))
}

func parseRemoveIndices(raw string, exchangeCount int) (map[int]bool, error) {
	match := compactJSONRegex.FindString(raw)
	if match == "" {
		return nil, msg.New(msg.Upstream, "compact response", "no JSON found")
	}

	var result struct {
		Remove []int `json:"remove"`
	}
	if err := json.Unmarshal([]byte(match), &result); err != nil {
		return nil, msg.Wrap(msg.Upstream, "json: Unmarshal", "compact response", err)
	}

	dic := make(map[int]bool, len(result.Remove))
	for _, idx := range result.Remove {
		if idx < 0 || idx >= exchangeCount {
			slog.Debug("compact: out-of-range index ignored", slog.Int("index", idx))
			continue
		}
		dic[idx] = true
	}
	return dic, nil
}
