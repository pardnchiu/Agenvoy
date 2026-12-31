WEBUI_DIR ?= $(CURDIR)/../agenvoy-webui

.PHONY: help _build app dev stop update test

help:
	@echo "How to use:"
	@echo "  make app                Stop the daemon, build and install to ~/.local/bin/agen, then start the daemon (HTTP + Discord + Telegram + LINE) and attach TUI"
	@echo "  make app ENABLE_LAN=1   Same, with LAN access compiled in (off by default, unauthenticated API on the LAN)"
	@echo "  make dev                Same as app, but serves ../agenvoy-webui (WEBUI_DIR) from disk so index.html/public edits need no rebuild; LAN access compiled in"
	@echo "  make stop               Stop the running server daemon"
	@echo "  make update             Update agen to the latest release (always overwrite)"
	@echo "  make test               Run all unit tests"

_build:
	@$(MAKE) stop
	@git fetch --tags --force 2>/dev/null || true
	@ver=$$(git describe --tags --exact-match 2>/dev/null || echo '(dev)'); \
	secret=$${MCP_GITHUB_CLIENT_SECRET:-$$([ -f .env ] && sed -n 's/^MCP_GITHUB_CLIENT_SECRET=//p' .env | tail -1)}; \
	go build -tags "fts5$(if $(ENABLE_LAN), lan)" -ldflags "-X github.com/pardnchiu/agenvoy/internal/runtime.CurrentVersion=$$ver -X github.com/pardnchiu/agenvoy/internal/runtime/mcp.GitHubClientSecret=$$secret" -o agen ./cmd/app/ && mkdir -p "$$HOME/.local/bin" && mv agen "$$HOME/.local/bin/agen"
	@rm -rf "$$HOME/.config/agenvoy/skills/.system" "$$HOME/.config/agenvoy/vendor"
	@mkdir -p "$$HOME/.config/agenvoy/skills/.system"
	@[ -d extensions/skills ] && cp -R extensions/skills/. "$$HOME/.config/agenvoy/skills/.system/" || true
	@find "$$HOME/.config/agenvoy/skills/.system" -name __pycache__ -prune -exec rm -rf {} + 2>/dev/null || true

app:
	@$(MAKE) _build
	@"$$HOME/.local/bin/agen"

dev:
	@$(MAKE) _build ENABLE_LAN=1
	@AGENVOY_PAGE_DIR=$(WEBUI_DIR) "$$HOME/.local/bin/agen"

stop:
	go run ./cmd/app/ stop

update:
	@go run ./cmd/app/ update

test:
	@go test -v -count=1 ./...
