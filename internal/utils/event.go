package utils

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	go_llm_router "github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-llm-router/core/api_key/deepseek"
	"github.com/pardnchiu/go-llm-router/core/api_key/openrouter"
	"github.com/pardnchiu/go-llm-router/core/grok"
	"github.com/pardnchiu/go-llm-router/core/oauth/binary/agy"
	"github.com/pardnchiu/go-llm-router/core/oauth/binary/claudecode"
	"github.com/pardnchiu/go-llm-router/core/oauth/codex"
	"github.com/pardnchiu/go-llm-router/core/oauth/copilot"
	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"

	agentkeychain "github.com/pardnchiu/agenvoy/internal/agents/keychain"
	agenttypes "github.com/pardnchiu/agenvoy/internal/agents/types"
)

func FormatEventFooter(duration, outputElapsed time.Duration, usage *go_llm_router.Usage, finishedAt string) string {
	var parts []string
	if duration > 0 {
		elapsed := duration.Round(100 * time.Millisecond).String()
		if outputElapsed > 0 && usage != nil && usage.Output > 0 {
			elapsed += fmt.Sprintf("(%.1ft/s)", float64(usage.Output)/outputElapsed.Seconds())
		}
		parts = append(parts, elapsed)
	}

	if in := agenttypes.FormatInput(agenttypes.InputTotals(usage)); in != "" {
		parts = append(parts, "↑ "+in, "↓ "+go_pkg_utils.CompactNumber(usage.Output))
	}

	if finishedAt != "" {
		parts = append(parts, finishedAt)
	}
	return strings.Join(parts, "  ")
}

type QuotaSource struct {
	ID string
	Fn func(context.Context, go_llm_router.Config) (go_llm_router.UsageRemaining, error)
}

var QuotaSources = []QuotaSource{
	{"codex", codex.Usage},
	{"grok", grok.Usage},
	{"copilot", copilot.Usage},
	{"openrouter", openrouter.Usage},
	{"deepseek", deepseek.Usage},
	{"claude-code", claudecode.Usage},
	{"agy", func(ctx context.Context, cfg go_llm_router.Config) (go_llm_router.UsageRemaining, error) {
		if cfg.Model == "" {
			cfg.Model = "gemini"
		}
		return agy.Usage(ctx, cfg)
	}},
	{"agy-claude", func(ctx context.Context, cfg go_llm_router.Config) (go_llm_router.UsageRemaining, error) {
		cfg.Model = "claude"
		return agy.Usage(ctx, cfg)
	}},
}

func (s QuotaSource) Provider() string {
	if s.ID == "agy-claude" {
		return "agy"
	}
	return s.ID
}

func FormatQuota(remaining go_llm_router.UsageRemaining) string {
	if remaining.Balance != nil {
		return fmt.Sprintf("$%.2f", *remaining.Balance)
	}
	list := []string{}
	for _, value := range []*float64{remaining.FiveHour, remaining.Week, remaining.Total} {
		if value != nil {
			list = append(list, fmt.Sprintf("%.0f%%", *value))
		}
	}
	return strings.Join(list, "/")
}

func ModelQuota(ctx context.Context, model string) string {
	prefix, name, ok := strings.Cut(strings.TrimSpace(model), "@")
	if !ok {
		return ""
	}
	i := slices.IndexFunc(QuotaSources, func(source QuotaSource) bool {
		return source.ID == prefix
	})
	if i < 0 {
		return ""
	}
	source := QuotaSources[i]

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cfg, err := agentkeychain.Config(ctx, source.ID)
	if err != nil {
		return ""
	}
	cfg.Model = name
	remaining, err := source.Fn(ctx, cfg)
	if err != nil {
		return ""
	}
	return FormatQuota(remaining)
}
