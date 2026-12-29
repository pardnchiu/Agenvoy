package provider

import (
	"context"
	"strings"
	"time"

	go_llm_router "github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-llm-router/core/api_key/claude"
	"github.com/pardnchiu/go-llm-router/core/api_key/cloudflare"
	"github.com/pardnchiu/go-llm-router/core/api_key/deepseek"
	"github.com/pardnchiu/go-llm-router/core/api_key/gemini"
	"github.com/pardnchiu/go-llm-router/core/api_key/mistral"
	"github.com/pardnchiu/go-llm-router/core/api_key/nvidia"
	"github.com/pardnchiu/go-llm-router/core/api_key/ollamacloud"
	"github.com/pardnchiu/go-llm-router/core/api_key/openai"
	"github.com/pardnchiu/go-llm-router/core/api_key/openrouter"
	"github.com/pardnchiu/go-llm-router/core/grok"
	"github.com/pardnchiu/go-llm-router/core/oauth/binary/agy"
	"github.com/pardnchiu/go-llm-router/core/oauth/binary/claudecode"
	"github.com/pardnchiu/go-llm-router/core/oauth/codex"
	"github.com/pardnchiu/go-llm-router/core/oauth/copilot"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	agentkeychain "github.com/pardnchiu/agenvoy/internal/agents/keychain"
	"github.com/pardnchiu/agenvoy/internal/runtime/torii"
)

type listFn func(context.Context, go_llm_router.Config) ([]string, error)

func lookup(prov string) listFn {
	filter := go_llm_router.ModelFilter{TextOnly: true}
	switch prov {
	case "claude-code":
		return claudecode.Models
	case "agy":
		return agy.Models
	case "openai":
		return func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return openai.Models(ctx, cfg, filter)
		}
	case "codex":
		return func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return codex.Models(ctx, cfg, filter)
		}
	case "claude":
		return func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return claude.Models(ctx, cfg, filter)
		}
	case "gemini":
		return func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return gemini.Models(ctx, cfg, filter)
		}
	case "xai":
		return func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return grok.Models(ctx, cfg, filter)
		}
	case "grok":
		return func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return grok.Models(ctx, cfg, filter)
		}
	case "copilot":
		return func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return copilot.Models(ctx, cfg, filter)
		}
	case "deepseek":
		return func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return deepseek.Models(ctx, cfg, filter)
		}
	case "mistral":
		return func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return mistral.Models(ctx, cfg, filter)
		}
	case "nvidia":
		return func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return nvidia.Models(ctx, cfg, filter)
		}
	case "openrouter":
		return func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return openrouter.Models(ctx, cfg, filter)
		}
	case "ollama-cloud":
		return func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return ollamacloud.Models(ctx, cfg, filter)
		}
	case "cloudflare":
		return func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return cloudflare.Models(ctx, cfg, filter)
		}
	default:
		return nil
	}
}

func Supports(prov string) bool {
	return lookup(prov) != nil
}

func Models(ctx context.Context, name string) ([]string, error) {
	prov := Name(name)
	fn := lookup(prov)
	if fn == nil {
		if _, ok := agentkeychain.CompatInstance(name); !ok {
			return nil, msg.New(msg.Invalid, "provider", "%q does not support model listing", prov)
		}
		fn = func(ctx context.Context, cfg go_llm_router.Config) ([]string, error) {
			return CompatModels(ctx, cfg.BaseURL, cfg.APIKey)
		}
	}
	return torii.CachedList(ctx, torii.ModelsCacheKey("list", strings.TrimSuffix(name, "@")), configs.TTL_MODELS_CACHE_SEC, func() ([]string, error) {
		cfg, err := agentkeychain.Config(ctx, name)
		if err != nil {
			return nil, err
		}
		return fn(ctx, cfg)
	})
}

func Name(name string) string {
	providerFull, _, _ := strings.Cut(name, "@")
	prov, _, _ := strings.Cut(providerFull, "[")
	return prov
}

func Alive(ctx context.Context, name string, timeout time.Duration) bool {
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	models, err := Models(probeCtx, name)
	return err == nil && len(models) > 0
}
