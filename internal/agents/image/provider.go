// * last modified: 26/11/18
package image

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"sync"

	go_llm_router "github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-llm-router/core/api_key/gemini"
	"github.com/pardnchiu/go-llm-router/core/api_key/openai"
	"github.com/pardnchiu/go-llm-router/core/api_key/openrouter"
	"github.com/pardnchiu/go-llm-router/core/grok"
	"github.com/pardnchiu/go-llm-router/core/router"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/agents/keychain"
	"github.com/pardnchiu/agenvoy/internal/runtime/torii"
	"github.com/pardnchiu/agenvoy/internal/session/config"
)

var Providers = []string{"openai", "codex", "xai", "grok", "gemini", "openrouter"}

func Model() string {
	cfg, err := config.Load()
	if err != nil || cfg == nil {
		return ""
	}

	name := strings.TrimSpace(cfg.ImageGenerator)
	if name == "off" {
		return ""
	}
	return name
}

func Options(ctx context.Context) []string {
	filter := go_llm_router.ModelFilter{ImageOnly: true}
	found := make([][]string, len(Providers))

	var wg sync.WaitGroup
	for i, name := range Providers {
		wg.Go(func() {
			// NOTE: 檢查 keychain 是否存在
			cfg, err := keychain.Config(ctx, name+"@")
			if err != nil {
				return
			}

			// NOTE: codex 沒有 list
			if name == "codex" {
				found[i] = []string{name}
				return
			}

			base := go_llm_router.Config{APIKey: cfg.APIKey, Token: cfg.Token, AccountID: cfg.AccountID}
			models, err := torii.CachedList(ctx, torii.ModelsCacheKey("image", name), configs.TTL_MODELS_CACHE_SEC, func() ([]string, error) {
				switch name {
				case "openai":
					return openai.Models(ctx, base, filter)
				case "xai":
					return grok.Models(ctx, base, filter)
				case "grok":
					return grok.Models(ctx, base, filter)
				case "gemini":
					return gemini.Models(ctx, base, filter)
				case "openrouter":
					return openrouter.Models(ctx, base, filter)
				}
				return nil, nil
			})
			if err != nil {
				slog.Debug(msg.Text(msg.Upstream, "runtime/torii: CachedList"),
					slog.String("provider", name),
					slog.String("error", err.Error()))
				return
			}

			for _, model := range models {
				found[i] = append(found[i], name+"@"+model)
			}
		})
	}
	wg.Wait()

	// NOTE: 統整並行搜集結果
	list := []string{}
	for _, models := range found {
		list = append(list, models...)
	}
	return list
}

func Prune(ctx context.Context) {
	name := Model()
	if name == "" {
		return
	}
	if !strings.Contains(name, "@") {
		if _, err := keychain.Config(ctx, name+"@"); err == nil {
			return
		}
	} else if slices.Contains(Options(ctx), name) {
		return
	}

	cfg, err := config.Load()
	if err != nil || cfg == nil {
		return
	}
	cfg.ImageGenerator = ""
	if err := config.Save(cfg); err != nil {
		slog.Warn(msg.Text(msg.Internal, "session/config: Save"),
			slog.String("provider", name),
			slog.String("error", err.Error()))
	}
}

func newAgent(ctx context.Context, name string) (go_llm_router.Agent, error) {
	cfg, err := keychain.Config(ctx, name)
	if err != nil {
		return nil, msg.Trace("agents/keychain: Config", name, err)
	}

	agent, err := router.New(router.Config{
		Name:      name,
		APIKey:    cfg.APIKey,
		Token:     cfg.Token,
		BaseURL:   cfg.BaseURL,
		AccountID: cfg.AccountID,
		GatewayID: cfg.GatewayID,
	})
	if err != nil {
		return nil, msg.Wrap(msg.Invalid, "router: New", name, err)
	}
	return agent, nil
}
