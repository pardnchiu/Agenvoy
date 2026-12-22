package compact

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	go_pkg_http "github.com/pardnchiu/go-pkg/http"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
)

const (
	limitTTL     = time.Hour
	limitTimeout = 5 * time.Second
	limitRetry   = 5 * time.Minute
)

type modelLimit struct {
	In  int `json:"in"`
	Out int `json:"out"`
}

var (
	limitMu     sync.RWMutex
	limitDic    map[string]map[string]modelLimit
	limitAt     time.Time
	limitFailAt time.Time
	warmMu      sync.Mutex
)

var vendorAlias = map[string]string{
	"google":    "gemini",
	"x-ai":      "grok",
	"mistralai": "mistral",
	"anthropic": "claude",
}

var providerVendor = map[string]string{
	"openai":      "openai",
	"codex":       "openai",
	"claude":      "claude",
	"claude-code": "claude",
	"gemini":      "gemini",
	"xai":         "grok",
	"grok":        "grok",
	"mistral":     "mistral",
	"deepseek":    "deepseek",
}

// * deepseek offical models not fit deepseek-v*-flash name, fix this by using hardcode
var fixedLimit = map[string]map[string]modelLimit{
	"deepseek": {
		"deepseek-flash": {In: 1048576, Out: 393216},
	},
	// NOTE: 先寫死，因為 openrouter 清單沒有
	"gemini": {
		"gemini-pro-orchestrator":       {In: 1048576, Out: 943718},
		"gemini-pro-orchestrator-neon":  {In: 1048576, Out: 943718},
		"gemini-pro-orchestrator-argon": {In: 1048576, Out: 943718},
		"gemini-4-helium":               {In: 1048576, Out: 65536},
	},
}

var vendorInModel = map[string]bool{
	"nvidia":     true,
	"openrouter": true,
}

func limitPair(modelName string) (string, string) {
	prefix, model, ok := strings.Cut(strings.TrimSpace(modelName), "@")
	if !ok || model == "" {
		return "", ""
	}

	if vendorInModel[prefix] {
		vendor, rest, ok := strings.Cut(model, "/")
		if !ok || rest == "" {
			return "", ""
		}
		vendor = strings.TrimPrefix(vendor, "~")
		if alias, ok := vendorAlias[vendor]; ok {
			vendor = alias
		}
		return vendor, claudeVersion(vendor, rest)
	}

	if prefix == "agy" {
		vendor, _, _ := strings.Cut(model, "-")
		if vendor != "gemini" && vendor != "claude" {
			return "", ""
		}
		return vendor, claudeVersion(vendor, model)
	}

	vendor, ok := providerVendor[prefix]
	if !ok {
		return "", ""
	}
	if prefix == "claude-code" {
		model = claudeDateSuffix.ReplaceAllString(model, "")
	}
	return vendor, claudeVersion(vendor, model)
}

var claudeDashVersion = regexp.MustCompile(`^(claude-.*-\d+)-(\d{1,2})$`)

var claudeDateSuffix = regexp.MustCompile(`-\d{8}$`)

func claudeVersion(vendor, model string) string {
	if vendor != "claude" {
		return model
	}
	return claudeDashVersion.ReplaceAllString(model, "$1.$2")
}

func limitSkip() bool {
	limitMu.RLock()
	defer limitMu.RUnlock()
	return (limitDic != nil && time.Since(limitAt) < limitTTL) || time.Since(limitFailAt) < limitRetry
}

func Warm(ctx context.Context) {
	if limitSkip() {
		return
	}
	warmMu.Lock()
	defer warmMu.Unlock()
	if limitSkip() {
		return
	}

	client := &http.Client{Timeout: limitTimeout}
	dic, status, err := go_pkg_http.GET[map[string]map[string]modelLimit](ctx, client, configs.ENDPOINT_LLM_WINDOW, map[string]string{"User-Agent": configs.APP_NAME})
	if err != nil || status != http.StatusOK || len(dic) == 0 {
		if ctx.Err() != nil {
			return
		}
		limitMu.Lock()
		limitFailAt = time.Now()
		limitMu.Unlock()
		if err != nil {
			slog.Debug(msg.Text(msg.Unavailable, "agents/exec/compact: Warm: retry after "+limitRetry.String()), slog.String("error", err.Error()))
			return
		}
		slog.Debug(msg.Text(msg.Upstream, "agents/exec/compact: Warm: retry after "+limitRetry.String()),
			slog.Int("status", status),
			slog.Int("vendors", len(dic)))
		return
	}

	limitMu.Lock()
	limitDic = dic
	limitAt = time.Now()
	limitMu.Unlock()
}

func Window(ctx context.Context, modelName string) (int, int, bool) {
	Warm(ctx)

	vendor, model := limitPair(modelName)
	if vendor == "" || model == "" {
		return 0, 0, false
	}

	limit, ok := findLimit(vendor, model)
	if !ok || (limit.In <= 0 && limit.Out <= 0) {
		return 0, 0, false
	}
	return limit.In, limit.Out, true
}

func lookupLimit(modelName string) (int, bool) {
	vendor, model := limitPair(modelName)
	if vendor == "" || model == "" {
		return 0, false
	}

	limit, ok := findLimit(vendor, model)
	if !ok || limit.In <= 0 {
		return 0, false
	}
	return limit.In, true
}

func findLimit(vendor, model string) (modelLimit, bool) {
	if limit, ok := fixedLimit[vendor][model]; ok {
		return limit, true
	}
	limitMu.RLock()
	defer limitMu.RUnlock()
	limit, ok := limitDic[vendor][model]
	return limit, ok
}
