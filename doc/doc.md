# Agenvoy setup guide: Ollama, task scheduling and MCP server configuration

Last updated: 2027-01-01

> Back to [README](../README.md)

## Prerequisites

- macOS or Linux; Windows through [WSL](#windows-via-wsl), Android through the built-in Terminal or Ubuntu in Termux
- At least one model provider credential
- Optional: Telegram / Discord bot token; STT, TTS and image generation each need a matching model and credential
- To build from source: Go 1.26.12 or later and a C toolchain

## Installation

### Official installer

```bash
curl -fsSL https://agenvoy.com/scripts/install.sh | bash
agen
```

### Windows (via WSL)

Run in PowerShell with normal privileges:

```powershell
irm https://agenvoy.com/scripts/install.ps1 | iex
```

The script enables WSL, installs Ubuntu and runs the [official installer](#official-installer); if a restart is needed, it continues after you sign in again. From then on it starts in the background at Windows sign-in, and the **Agenvoy CLI** desktop shortcut opens the terminal interface.

### Android

Android 15 QPR2 / 16 or later with the built-in Terminal (Pixel, Galaxy Z Flip 7 and others): turn on **Developer options → Linux development environment**, install `curl`, then run the [official installer](#official-installer):

```bash
sudo apt update && sudo apt install -y curl
```

Other devices: install and log in to Ubuntu with `proot-distro` in Termux:

```bash
pkg install proot-distro
proot-distro install ubuntu
proot-distro login ubuntu
```

Then install `curl` and run the [official installer](#official-installer):

```bash
apt update && apt install -y curl
```

### Build from source

```bash
git clone https://github.com/pardnchiu/agenvoy.git
cd agenvoy
go build -tags fts5 -ldflags "-X github.com/pardnchiu/agenvoy/internal/runtime.CurrentVersion=dev" -o agen ./cmd/app/
./agen
```

`CGO_ENABLED=1` is required: `mattn/go-sqlite3` (FTS5) has no pure-Go path.

### Using Makefile

```bash
make app
```

| Target | What it does |
| --- | --- |
| `make app` | Stop the daemon → build, versioned as the tag when `HEAD` is on one, otherwise `(dev)` → install to `~/.local/bin/agen` and rebuild the built-in skills → start the daemon and TUI |
| `make app ENABLE_LAN=1` | Same, with LAN access compiled in (build tag `lan`) |
| `make dev` | Same as `make app`, but the frontend is read directly from `../agenvoy-webui` (`WEBUI_DIR`), so edits need no rebuild; includes LAN access |
| `make stop` | Stop the daemon |
| `make update` | Run the embedded updater script |
| `make test` | `go test -v -count=1 ./...` |

- Built-in skills are rebuilt from `extensions/skills` into `~/.config/agenvoy/skills/.system`
- Script tools load only from `~/.config/agenvoy/tools`: yours in `script/`, built-in ones in `.system/`; built-in wins on the same name
- The only built-in script tool is `ghidra_analyze`, written when [App decompiler](#mcp-client-configuration) is turned on

### Run without installing

```bash
go run ./cmd/app/
```

## Configuration

Runtime data lives in `~/.config/agenvoy/`, credentials in the OS keychain. Do not put API keys or tokens in project files or Git.

### Common credentials

| Keychain entry | Used by |
| --- | --- |
| `OPENAI_API_KEY` | OpenAI and OpenAI audio models |
| `CLAUDE_API_KEY`, `XAI_API_KEY`, `DEEPSEEK_API_KEY`, `MISTRAL_API_KEY`, `NVIDIA_API_KEY` | The matching providers (`xai` still reads the old `GROK_API_KEY`) |
| `OPENROUTER_API_KEY` | OpenRouter and its audio models |
| `TYPESAFE_API_KEY` | TypeSafe decision models; create one in the [TypeSafe Console](https://console.typesafe.ai/keys) |
| `CLOUDFLARE_API_KEY`, `CLOUDFLARE_ACCOUNT_ID` | Cloudflare, both required; `CLOUDFLARE_GATEWAY_ID` is optional |
| `TELEGRAM_TOKEN`, `DISCORD_TOKEN` | Chat bots |
| `GEMINI_API_KEY` | Gemini models, audio and voice features |
| `OLLAMA-CLOUD_API_KEY` | Ollama Cloud (the hyphen is part of the name) |
| `COMPAT_<NAME>_API_KEY` | The OpenAI-compatible endpoint named `<NAME>` (optional) |

Read order: keychain (service `agenvoy`) → `~/.config/agenvoy/.secrets` on Linux, mode 0600, the fallback when `secret-tool` is unavailable → the environment variable of the same name.

**Providers without an API key** (log in through `/model add`, 10-minute limit, `Esc` cancels)

- `copilot`: device code
- `codex`: browser and device code login side by side
- `grok`: browser login; you can paste back the authorization code or callback URL
- `claude-code`, `agy` (Antigravity): use the local `claude` and `agy` CLIs; listed only when they are on `PATH`

The browser opens automatically only with a graphical session; over SSH or without a GUI, open the link on another device.

**xAI prefixes since v1.6.0**: the API key is `xai` (was `grok`) and Grok Build OAuth is `grok` (was `grok-oauth`). Existing names in `config.json` are not converted: change `grok@` to `xai@` first, then `grok-oauth@` to `grok@`.

Each provider's model list is cached for 15 minutes and cleared when credentials change.

### Audio and image model routing

STT, TTS and image models are set separately: `/model stt`, `/model tts`, `/model image`; choose `disable` to turn one off.

- STT / TTS: OpenAI, Gemini, OpenRouter
- Images: OpenAI, Codex, xAI, Grok, Gemini, OpenRouter

Since **v0.34.4**, Telegram and Discord no longer answer voice with voice automatically; audio can still be made with `generate_audio` and sent.

### Chatbot integrations

Telegram and Discord are supported and need only a bot token. The daemon connects outward, so no inbound port or public endpoint is needed.

- **Authorization**: a new chat must enter a verification code, valid for 5 minutes, shown in the daemon log, the TUI and the configured `admin` chat
- **Messages during a run**: join the current task (in groups, @mention the bot)
- **`/new <message>`**: starts a separate task, attachments allowed; Telegram also accepts `/new@<bot>`

Other platforms are not planned unless they bring a clear security improvement.

### Runtime configuration

The config file is `~/.config/agenvoy/config.json`; manual edits take effect on save. `limits` can only be raised: the larger of your value and the default is used.

| Setting | Default | Description |
| --- | ---: | --- |
| `limits.max_tool_iterations` | `256` | Maximum tool iterations per task |
| `limits.agent_send_timeout_seconds` | `600` | Model request timeout in seconds |
| `limits.max_history_messages` | `16` | Recent messages kept |
| `limits.max_history_bytes` | `4194304` | History size limit in bytes |
| `reply_lang` | `"auto"` | Reply language; `auto` follows the user's message, and a request or skill can name another |
| `output_dir` | `""` | Output folder when no location is named; empty means `~/Downloads`, or `~/.config/agenvoy/download` if that does not exist |
| `model_tag` | `{}` | Model tiers, `{"<model>": "S"\|"A"\|"B"\|"C"\|"pass"}`; see [Model tiers](#model-tiers) |
| `net_white_list` | `[]` | Loopback or private hosts `http_request` may reach |
| `readable_path` | `[]` | Paths outside `$HOME` that `read_files` and `find_files` read without confirmation, added to the built-in system and package locations; must be absolute or start with `~/` |
| `decision_model` | `""` | `typesafe@<model>` or `openrouter@<model>`; an empty string or `off` turns it off. See [Decision model](#decision-model) |
| `read_only_command` | `[]` | Extra read-only commands that run without confirmation; matched as `bin`, `bin subcommand` or `bin subcommand subcommand` |
| `command_network_disabled` | `false` | `true` refuses `network: true` on `run_command`. `/config` → **Command network** |
| `hook_network_disabled` | `false` | `true` denies hooks network access. `/config` → **Hook network** |
| `lan_access_enabled` | `false` | `true` serves the API to the LAN, LAN builds only; see [HTTP API Reference](#http-api-reference). `/config` → **LAN access** |
| `lan_allowlist` | `[]` | IPs or CIDRs allowed to connect from the LAN; empty allows the whole subnet, and invalid entries are skipped while the restriction stays. `/config` → **LAN allowlist** |
| `ghidra_enabled` | `false` | Enables `script_ghidra_analyze`. `/config` → **App decompiler** |

- **`reply_lang`**: `auto`, `en`, `zh-TW`, `zh-HK`, `zh-CN`, `ja`, `ko`, `es`, `fr`, `de`, `pt`, `it`, `ru`, `vi`, `th`, `id`, `ar` or any language name; it also sets the language of follow-up suggestions, summaries and the Web UI
- **`output_dir`**: expands `~` and creates the folder; refused if it cannot be created, and falls back to the default if it later becomes unusable
- **Config › System** (web): language, output folder, updates, Security (network and LAN switches), third-party extensions (Computer use, App decompiler)
- **Corrupt config file**: built-in path rules still apply. The TUI asks whether to reset (`y` renames the file to `config.json.corrupt`); `agen -p` reports an error

Fixed built-in values:

| Constant | Default | Description |
| --- | ---: | --- |
| `MAX_SESSION_TASKS` | Half the CPU cores, at least `3` | Concurrent tasks per session; the rest queue |
| `MAX_CONCURRENT_SUBAGENTS` | Same | Subagent legs running at once; the rest queue |
| `MAX_CONCURRENT_TOOLS` | Same | Tool calls running at once in one turn; the rest queue |
| `MAX_SUBAGENT_TIMEOUT_MIN` | `30` | Subagent timeout in minutes |
| `MAX_RESUME_WAIT_MIN` | `60` | Minutes a pending task waits for an answer |

```json
{
  "limits": {
    "max_tool_iterations": 512,
    "agent_send_timeout_seconds": 900
  }
}
```

### TUI execution modes

13 providers are built in (including Ollama Cloud), plus `claude-code`, `agy` and OpenAI-compatible endpoints.

**Local and custom endpoints**

- `/model add` detects Ollama (`http://localhost:11434/v1`) and llama.cpp (`http://localhost:8080/v1`) and lists them at the end of the **Custom** tab
- Add other ports or hosts with **Local/Custom**; URLs are stored in `compats`
- Models are named `<name>@<model>`, such as `ollama@gemma3:4b`; the old `compat[NAME]@<model>` is rewritten automatically
- Only the request body and `Authorization: Bearer <key>` are sent, so endpoints that need private headers are not supported, such as opencode Go at `opencode.ai/zen/go/v1`, which requires `x-opencode-session` since the [2026-09-03 announcement](https://x.com/opencode/status/2095410501400289576)

**Fast mode**: with an empty input box, press `Shift+F` to ask supporting providers for a faster service tier; the title bar shows `[fast]`, and it lasts only for the current process.

### Agent selection and confirmation routing

**Selection**

- When run with `/<skill_name>`, the Skill description is a hint for model selection; loading with `run_skill` does not reselect the model
- Scheduled Skills run as top-level tasks and can dispatch `invoke_subagent`
- Models under 100B use a shorter system prompt; with `official_guide_enabled` on, official model guides are added (off by default)

**Confirmation**: returns to the channel the request came from; outside the TUI it times out after 5 minutes and the task stays pending.

| Option | Effect |
| --- | --- |
| **Yes** | Allow this call |
| **Yes, don't ask again** | Add an allow rule |
| **Yes, allow this turn** | Apply auto rules for the rest of this task |
| **No, skip this** | Skip this call, with an optional reason for the agent |
| **Abort task** | Stop and keep the pending entry |
| **Cancel task** | Stop and delete the pending entry |

A `run_command` confirmation carries a one-sentence explanation from the dispatcher model; it is left out if there is no answer within 10 seconds.

### Model tiers

| Tier | Meaning |
| --- | --- |
| `S` | Strongest; coding, or work that asks for depth and precision |
| `A` | Default for most work |
| `B` | Mainstream mid tier |
| `C` | Fast and cheap, calls tools reliably |
| `pass` | Used only when set on a session; never dispatched, never a fallback, not picked even when named |

Press `t` on a model in `/model`, or set it in **Config › Model › Fallback Priority**; it applies at once. When unset, the tier is inferred from the name: `claude-opus` is S, `claude-sonnet` is A, `claude-haiku` is B, and `*-mini` and open models such as `gemma*` / `qwen*` are C.

| Work | Covers | Tier order | Reasoning |
| --- | --- | --- | --- |
| `code` | Writing, fixing and testing code; requests for depth or precision | S>A>B>C | `xhigh` |
| `chat` | Greetings, short answers, translation | B>C>A>S | `none` |
| `fetch` | Fetching data with tools and returning it as is | C>B>A>S | `low` |
| `research` | Gathering from several sources and drawing conclusions | S>A>B>C | `high` |
| `work` | Planning, review, writing and anything else | A>S>B>C | `medium` |

**When it applies**

- The order applies when the session model is `auto`; a pinned model is neither ranked nor given a fallback
- The levels above apply when the session reasoning is `auto`, or `medium` when there is no result; a level passed with the request wins. New sessions default to `medium`

**Order within a tier**

- Subscriptions first: `claude-code`, then `codex`
- One model under several providers: `claude-code` → `codex` / `grok` / `agy` → `copilot` → direct API → `openrouter`
- Long input or `research` prefers providers other than `copilot`, whose context window is smaller
- Requests about X prefer `grok` / `xai` (with the `x_search` tool, billed by xAI); other requests that need a web search prefer `agy`

**On failure**: the same model is retried up to 3 times, then the next in order is used; the failed model's provider is skipped, and each candidate first passes a 10-second health check, for at most 4 rounds.

**Context limits**: from `llm-io.agenvoy.com` (cached 1 hour), `copilot@` from the GitHub API (24 hours), 128K for unknown models; compaction starts at 80%.

**Subagents**: each leg does one kind of work and must name a `model`; unregistered or `pass` models are refused. `auto` uses the session's pinned model, then the dispatcher. The `subagent_dispatch` guide suggests a tier one step below the table above; the code does not enforce it. Reports are written to `~/.config/agenvoy/download/temp-<report_name>.md`.

### Decision model

Answers multiple-choice questions in under a second with a confidence value; used to dispatch requests and to filter what reaches the main model.

- **Providers**: `typesafe` (`TYPESAFE_API_KEY`) or `openrouter` (`OPENROUTER_API_KEY`); `cloudflare/clairic`, `respan/span-01*` and `scaledown/classify-1` are not supported
- **Recommended**: `typesafe@jev-latest` (early access), $42 per billion input tokens, output free (2026-11-11, [model page](https://docs.typesafe.ai/models)); for setup steps and measurements, see the [quickstart](https://agenvoy.com/quickstart)
- **Setup**: save the key with `/model add` → **API Key** → **TypeSafe**, then choose it with `/model decision` or **Decision** in **Config › Model**
- **Rules**: 3-second timeout; except for dispatch and the skill list, confidence must reach 0.7. A failure counts as having no decision model

| Use | What it decides | When there is no answer |
| --- | --- | --- |
| Dispatch | Kind of work, whether a model is named, whether it continues the last request; runs alongside the dispatcher model, and the first valid answer wins | The dispatcher's answer is used |
| Watch (`background: true` on `run_command`) | Whether output that hit an error keyword is a real failure, and whether it is a repeat | Reported as usual; at most once every 30 seconds, with up to the latest 8 KiB |
| `search_web` | Drops unrelated results | Keeps all |
| `fetch_page` | Strips page noise; up to 20,000 characters the page is judged whole, longer ones block by block; over 1 MiB only the first 1 MiB is checked | Returns the full page, up to 1 MiB |
| `read_files` | Up to 16,384 characters the file is judged whole, longer ones block by block, with unrelated blocks replaced by row markers; `full: true` skips it | Returns the full file |
| `read_history` | Leaves out unrelated runs of 16,384 characters or more; a second read always returns them | Returns all |
| Turn context | Lists only relevant skills and summary entries; points to the tool-building guide when no tool fits | Lists all |
| Session summary | Drops noise exchanges and outdated entries before merging | Keeps all |
| Context overflow | Drops tool steps no longer needed first; keeps the latest step and `write_todo` | Trims oldest-first |

Measurements: [fetch_page](./decision/fetchPage.md), [read_files](./decision/readFiles.md).

Dispatch receives the request and the last 4 messages, each cut at 2,048 characters. A continued request keeps the previous model and reasoning, remembered for 30 minutes on `openai` / `codex`, 60 minutes on `gemini` and 5 minutes elsewhere.

### Permission modes

| Level | When | Behaviour |
| --- | --- | --- |
| `⏸ safe` | The working directory is `$HOME` itself, outside `$HOME`, inside `~/.config/agenvoy` or a sensitive path | Writes, commands, non-read-only tools and sensitive reads ask first |
| `⏵⏵ auto` | The working directory is a non-sensitive subdirectory of `$HOME`; or you chose **Yes, allow this turn** | Runs directly inside the project; safety rules stop what reaches beyond it |
| `⚠ trust` | Switched manually, or running a skill / schedule marked `trust` | Everything passes except `sudo` |

`denied_path` and `denied_command` are refused at every level.

- **Switching**: `Shift+Tab` in the TUI; click the tag at the top right of the input box in the Web UI; `mode` on `/v1/send` in the API
- **Default**: decided by the working directory; the Web UI remembers your choice per session in the `agenvoy_mode` cookie
- **Carry-over**: the mode is written to pending entries and background jobs and kept on resume and follow-up; subagents inherit it

**Trusted skills and schedules**

- Set: `/skill` or `/schedule` → `permission` (TUI); **Skills** → **Trust** or **Schedule** → **Setting schedule** (web)
- List: only `~/.config/agenvoy/trust_skill`; schedules are recorded as `scheduler/<name>`
- Applies: when the request runs as that skill or schedule, including its subagents; not when loaded with `run_skill`
- Revoked: automatically when the content is changed or the schedule is deleted; trust it again afterwards
- **Turn it on only for skills whose content you have checked line by line**: it writes to any path and runs irreversible commands without asking

| Call | `⏸ safe` | `⏵⏵ auto` | `⚠ trust` |
| --- | --- | --- | --- |
| Read-only tools, allowlisted read-only commands | Run | Run | Run |
| Writes and commands inside the working directory, including `rm` | Confirm | Run | Run |
| Other tools, `network: true` | Confirm | Run | Run |
| Reading a sensitive path inside `$HOME` | Confirm | Run | Run |
| Target inside `$HOME`, outside the working directory | Confirm | Confirm* | Run |
| A write or command touching a sensitive path | Confirm | Confirm* | Run |
| Irreversible commands | Confirm | Confirm*, an allow rule cannot skip it | Run |
| Paths outside `$HOME` (except the readable list) | Password | Password | Run |
| `sandbox: false` | Password | Password | Run |
| `sudo` | Password | Password | Password |

\* Runs directly when a [decision model](#decision-model) is set and is confident the call is low impact; otherwise it asks.

After a run or an approval, the path stays allowed for that session while the daemon is running. `output_file` of `download_file`, `generate_image` and `generate_audio` follows the same rules as writes; a relative path that lands in the output folder needs no confirmation.

**Irreversible commands**

- Git: `git reset --hard`, `git clean`, force push, deleting remote branches, `gh pr merge`, writing `gh api` calls
- Infrastructure: apply and delete with `terraform` / `tofu` / `pulumi` / `cdk` / `kubectl` / `helm`; delete / deploy / IAM changes with cloud CLIs
- Deployment: `firebase`, `vercel`, `netlify`, `wrangler`, `fly`, `serverless`
- Data: database migrations, destructive SQL
- Exfiltration and remote execution: piping a download into an interpreter, using the network while reading secrets, uploading sensitive files

The check only sees the tool arguments, not what happens inside a script.

### Restricted paths and commands

| Category | Scope | Handling |
| --- | --- | --- |
| Denied | The built-in list (Agenvoy history and channel authorization, browsers, mail, password managers, other CLI credentials) plus `denied_path` and `denied_command` | Always refused; approval cannot unlock it |
| Read-only | `~/.config/agenvoy` (except `download`) and the running `agen` | Readable, but cannot be written, moved or deleted; skills change only through `write_skill` |
| Sensitive | Key and credential files, `.git`, `.claude`, shell startup files, `.mcp.json`; extend with `sensitive_path` | Needs confirmation |
| Outside `$HOME` | System and package locations and `readable_path` can be read without confirmation | The rest needs the system password |
| Elevation | argv `['sudo', ...]`, `sandbox: false` | Needs the system password |

- **Password**: verified by the daemon and not asked again while `sudo` is still valid; a wrong one can be retried. These prompts do not offer **Yes, don't ask again** or **Yes, allow this turn**
- **Channels**: Telegram and Discord cannot take a password and point you to the local TUI or Web UI; LAN devices can approve in the Web UI
- **Writes outside `$HOME`**: the agent adds `write_paths` to that call, and they pass only after approval; there is no matching user setting
- **The sandbox only limits writes**: `run_command` can read what the OS allows, but when argv points outside `$HOME` to a path not on the readable list, the read-only allowlist does not apply
- **Sandbox cannot start**: when `bwrap` is missing or blocked by AppArmor, as on Ubuntu 24.04, calls are refused with `[Unavailable] sandbox:` and the setup commands; hooks are skipped
- **Secret masking**: tool output is masked by `configs/jsons/secret_patterns.json` to the first and last three characters plus `********`; shorter values are masked more, and private key blocks entirely. A command that needs a key should read and use it in the same `run_command` (`set -a; . ./.env; set +a; curl ...`); arguments containing a masked value are refused

### MCP client configuration

Register stdio or streamable HTTP servers in `~/.config/agenvoy/mcp.json`:

```json
{
  "servers": {
    "local-tools": {
      "command": "node",
      "args": ["/absolute/path/server.js"]
    },
    "remote-tools": {
      "url": "http://127.0.0.1:8000/mcp",
      "headers": { "Authorization": "Bearer ${MCP_TOKEN}" }
    }
  }
}
```

- `${VAR}` expands in `args`, `env` and `headers`; an `Authorization` without a scheme gets `Bearer ` added
- Other fields: `env` (stdio), `auth: "oauth"` and `oauth_client_name` (HTTP)
- Tools re-register automatically when the list changes (notifications plus polling every 60 seconds); server instructions join the system prompt
- The agent can manage servers with `write_mcp` (`mode=add|patch|remove|reconnect`); a stdio server it adds runs as you, outside the sandbox, and needs confirmation under `⏸ safe`

**Connectors**: `/connector` or **Config › Connector** in the Web UI adds any of 12 hosted services in one step: GitHub, Cloudflare, Postman, Hugging Face, Notion, Linear, Sentry, Vercel, Supabase, Neon, PlanetScale, Stripe. Adding one starts the OAuth login; removing it clears the credentials.

> **The built-in GitHub OAuth client secret can be read from the binary; this is by design.** A desktop program cannot hide a client secret, and the official `gh` also [embeds its own](https://github.com/cli/cli/blob/trunk/internal/authflow/flow.go). On its own it cannot read user data; that also takes the user's authorization code or token.

**Computer use**: controls desktop apps with [CuaDriver](https://cua.ai/cua-driver).

- Turn on: `/config` → **Computer use**, or **Config › System › Third-party extensions**; supports macOS and Linux, not WSL
- Install: when missing or outdated (Linux), downloads a pinned version and checks its SHA-256, 10-minute limit; turning it off only removes the server and does not uninstall
- macOS: needs the Accessibility and Screen Recording permissions; run `cua-driver permissions grant`
- Linux: needs a graphical desktop, otherwise it reports `[Unavailable] graphical session`; Wayland window capture is set up automatically for KDE and GNOME 45–49, and GNOME may need you to log in again
- GNOME 50 or later, shipped since Ubuntu 26.04 and Fedora 44, does not work properly for now; see [GitHub issue #3985](https://github.com/trycua/cua/issues/3985)
- Behaviour: leaves the GUI alone when files, a CLI or an API can do the job; works in the background by default, and uses the foreground only when that fails, after asking you

**App decompiler**: reverse-engineers local executables (ELF, Mach-O, PE, firmware) with [Ghidra](https://github.com/NationalSecurityAgency/ghidra).

- Turn on: `/config` → **App decompiler** or the same web section; supports macOS and Linux, needs `python3`
- Install: runs `brew install --formula ghidra` in the background, 60-minute limit. macOS needs Homebrew first; Linux installs it automatically, may ask for the system password, and cannot run as root
- Your own copy: set `GHIDRA_INSTALL_DIR` and `JAVA_HOME`
- Output: `script_ghidra_analyze` writes a Markdown report (file info, sections, imports and exports, strings, functions and decompiled C), by default to the working directory, as `<executable name>.ghidra.md`
- Turning it off removes the tool and keeps Ghidra

**As an MCP server**: starts when the stdin of `agen` is not a TTY. Add it to another agent's config file to use it: `~/.claude.json` for Claude Code, `~/.config/opencode/opencode.jsonc` for OpenCode, `~/.codex/config.toml` for Codex:

```json
{
  "mcpServers": {
    "agenvoy": { "command": "agen" }
  }
}
```

```toml
[mcp_servers.agenvoy]
command = "agen"
```

### Lifecycle hooks

Python or JavaScript scripts that run at fixed points of a task and can stop it.

- Location: `~/.config/agenvoy/hooks/<state>.py` or `<state>.js`; `.py` runs when both exist; the working directory is not read
- Manage: ask the agent to create one, or use `/hook` in the TUI or **Hooks** in the Web UI

| State | Runs | stdin fields | On `success: 0` |
| --- | --- | --- | --- |
| `before_user_send` | Before a new request runs | `session`, `task_hash`, `input`, `time` | The task is cancelled |
| `before_tool_call` | Before each tool call | `session`, `task_hash`, `tool_name`, `tool_args`, `input_totals`, `output_totals`, `hit_totals`, `time` | That call fails; the task goes on |
| `after_tool_call` | After a tool call succeeds | Same, plus `tool_result`, `input_tokens`, `output_tokens`, `hit`, `during_ms` | The result is kept and the reason goes to the model; the task goes on |
| `after_tool_error` | After a tool call fails | `session`, `task_hash`, `tool_name`, `tool_args`, `error`, `time` | The task stops |
| `after_ask_user` | After `ask_user` is answered; replaces `before_user_send` when a pending task resumes | `session`, `task_hash`, `answers` (`[{question, answer}]`), `time` | The task stops |
| `before_task_done` | Before a task ends | `session`, `task_hash`, `input`, `result`, `input_totals`, `output_totals`, `hit_totals`, `during_ms`, `time` | The reason goes back to the agent to fix, then it is checked again, up to 3 times |
| `after_task_done` | After a task finishes, in the background | Same | Ignored |
| `after_task_cancel` | After the user cancels | `session`, `task_hash`, `input`, `error`, `input_totals`, `output_totals`, `hit_totals`, `time` | Ignored |

- **Environment**: the same sandbox as `run_command`, in the task's working directory, 30-second limit (5 minutes for `before_task_done` and `after_task_done`), network allowed by default
- **Output**: the last stdout line must be `{"success": 1|0, "debug": "...", "error": "..."}`; `debug` shows in the TUI and web chat, and other output goes to the daemon log
- **Failure**: on a crash, timeout or bad format, the hook is skipped with `<state>: skipped: <error>` and the task goes on

### Generating skills, script tools and hooks

The agent reads the matching guide with `read_guides`, then writes. Every write checks the format and returns `valid: <path>`, or `invalid: <path>` with all problems; patch with `mode=patch` until valid, then run it once for real.

| Type | guide | Format requirements | Run test |
| --- | --- | --- | --- |
| Skill | `skill_generate` | `SKILL.md` has `name` (hyphen-case, same as the directory) and `description`, at most 1024 characters with no angle brackets | Each script with valid and invalid input through `run_command` |
| Script tool | `tool_generate` | `name` in `tool.json` is snake_case and matches the directory, `parameters` make sense, the script exists | `test_script`; fix on failure, up to 3 times |
| Hook | `hook_generate` | Reads stdin, returns `success` / `debug` / `error`, passes the syntax check | `test_script` until it returns the expected `success` |

- Existing skills and tools are reused first; a script tool is built only when no keyless public API fits
- `mode=copy` of `write_skill` copies a whole skill directory from another location

```mermaid
graph TB
    Guide[read_guides: skill_generate / tool_generate / hook_generate] --> Write[write_skill / write_tool / write_hook: write or patch]
    Copy[write_skill mode=copy] --> Check
    Write --> Check{Format check}
    Check -- invalid, every issue listed --> Patch[mode=patch]
    Patch --> Check
    Check -- valid --> Run[Run once: run_command for skill scripts, test_script for tools and hooks]
    Run -- wrong output --> Patch
    Run -- expected output --> Done[Reply or call the new tool]
```

### Session Classification

| Prefix | Source |
| --- | --- |
| `cli-` | Local CLI |
| `tg-` / `dc-` | Telegram / Discord |
| `chat-` | Web / API |
| `temp-` | Short-lived work, not listed in `/session` |

`self_id` is a unique alias: lowercase, up to 32 ASCII letters, digits, `_` or `-`. The old `bot.json` and `status.json` are no longer migrated since v1.1.2.

## Usage

### Interactive TUI

```bash
agen
```

Type text to run it in the current session; type `/` to open the command menu, which also lists installed skills and schedules.

| Command | Purpose |
| --- | --- |
| `/model` | Tabs: **model** (Enter applies, `d` removes, `t` sets the tier, `w` / `s` change the fallback order), **reasoning**, **dispatch**, **summary**, **decision**, **image**, **stt**, **tts**; `/model add` adds a provider, and `/model <tab name>` opens that tab |
| `/mcp` | Add, log in to, reconnect or remove (`d`) servers, and pick confirmation-free tools with `tools`; the `connector` tab also opens with `/connector` |
| `/session` `/new` | Switch, delete (`d`) or create sessions; `/session name\|id\|role` edits the current one |
| `/compact` `/reset` | `summary` shows the summary; `compact` drops redundant exchanges; `reset` resets (`summary` keeps the summary, `all` clears it too) |
| `/tool` | Script tools: `enter` toggles `allow` / `ask`, `o` opens the folder, `d` moves to the trash. Tools with `always_allow` in `tool.json` must be changed in that file; built-in tools are turned off in `/config` |
| `/skill` | `permission`: toggle `trust` / `ask`, `o` opens the folder, `d` deletes; `system`: check official skills; `source`: choose external sources (`claude`, `codex`, `copilot`, `opencode`, `agents`) |
| `/role` | Manage roles (title + description) |
| `/channel` | Enable or disable `telegram` / `discord`; `d` revokes an authorized chat |
| `/config` | Startup on login, language, output folder, channel admin, official guide, command network, hook network, LAN access, LAN allowlist, computer use, app decompiler |
| `/schedule` | `schedule`: `enter` runs now, `d` deletes; `permission`: toggle `auto` / `trust`. Ask the agent to add or edit |
| `/pending` | Resume or remove (`d`) interrupted tasks |
| `/background` | Follow the output of background work |
| `/hook` | `enter` opens, `d` moves to the trash; `(primary)` marks the file that runs. See [Lifecycle hooks](#lifecycle-hooks) |
| `/resume` `/log` `/usage` | Reload the conversation; watch `daemon.log` live; view token usage (24h / 7d / 28d) |
| `/key` | Edit or delete (`d`) credentials |
| `/update` | Stop the daemon, update and quit |
| `/clear` `/exit` `/quit` | Clear the visible conversation; leave the TUI (the daemon keeps running) |
| `/<skill>` `/sched-<name>` | Run a skill or schedule |

Shortcuts when the input box is empty:

| Key | Action |
| --- | --- |
| `Shift+W` / `Shift+S` | Cycle the session model |
| `Shift+A` / `Shift+D` | Cycle the reasoning level |
| `Shift+F` | Toggle fast mode |
| `Shift+U` | Show the current provider's remaining quota; pick a provider when the model is `auto` |
| `Shift+G` | Toggle loading `CLAUDE.md` / `AGENTS.md` from the working directory |
| `Shift+Tab` | Cycle the [permission mode](#permission-modes); works when no task is running |

**`esc`**

- Popups: go back a page; confirmation, password and `ask_user` popups need a choice
- While a task runs: cancels at once if there is no output yet, otherwise choose **No** / **Yes cancel** / **Pause keep pending**
- No task but background tasks: lists the background tasks you can cancel

**Tasks**

- Only plain text can be sent during a run; it joins the current task
- Cancelling ends the task and leaves `[Canceled]` in the history; pausing, **Abort task**, timeouts and closing the window keep it pending
- While the status line shows `Connecting`, messages, Skills and `/pending` are not sent

**Display**: links are clickable in supporting terminals and shown as "text (URL)" elsewhere; control characters in external text are stripped first. `sudo` on Linux may wait for a fingerprint first.

### Managing the daemon

```bash
agen stop
agen update
```

Running `agen` starts the daemon automatically.

### One-shot prompt

```bash
agen -p "Summarize the diff" --stream
git diff | agen -p "" --allow-edit -m auto -r high
```

Runs one prompt in a new `temp-` session and prints the reply, with no confirmation prompts; an empty `-p` reads from stdin.

| Flag | `/v1/send` field | Default |
| --- | --- | --- |
| `-m`, `--model` | `model` | `auto` |
| `-r`, `--reasoning` | `reasoning` | `medium` |
| `--stream` | `stream` | off |
| `--work-dir` | `work_dir` | current directory |
| `--allow-edit` | `enable_edit` | off (read-only) |
| `--skip-sandbox` | none | off; **very dangerous**: allows `sudo`, paths outside `$HOME` and `sandbox: false` without confirmation |

`--stream` streams the reply to stdout and prints model, tool and thinking lines to stderr. Errors exit 1, cancellation exits 130. Quote the prompt.

### Web and file-response rendering

- **File delivery**: `[SEND_FILE:...]` markers in a reply let channels send files and are hidden on the web; Telegram and Discord only send files that may be read
- **Rendering**: `chartjs` charts, `mermaid` diagrams, KaTeX math and syntax highlighting, with the source shown when it cannot be parsed; Telegram and Discord only get markdown
- **Model and reasoning**: kept in browser cookies (`agenvoy_model`, `agenvoy_reasoning`), not written to the session
- **Pages**: `/monitor/<tab>` (`usage`, `history`, `lessons`, `details`, `daemon`), `/config/<tab>` (`model`, `connector`, `keychain`, `system`), `/features/<tab>` (`roles`, `schedule`, `tools`, `skills`, `hooks`)
- **Assets**: third-party files are checked against the `sha384` in `vendor.json` and stored in `~/.config/agenvoy/vendor`; a mismatch aborts the sync

For the v1.3.4 redesign, see the [Web UI comparison](diff/README.md).

### Local HTTP API

Always listens on `127.0.0.1:17989` and `[::1]:17989`:

```bash
curl --fail-with-body -sS \
  -H 'Content-Type: application/json' \
  -d '{"content":"List the available tools","persist":false}' \
  http://127.0.0.1:17989/v1/send
```

### MCP server mode

When stdin is not a terminal, a newline-delimited JSON-RPC MCP server starts:

```bash
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' \
  | agen
```

Supports `initialize`, `notifications/initialized`, `notifications/cancelled`, `tools/list`, `tools/call` and `ping`.

## CLI Reference

| Command | Syntax | Description |
| --- | --- | --- |
| TUI | `agen` | Open the TUI |
| Stop | `agen stop` | Stop the daemon |
| Update | `agen update` | Update to the latest version; removes the old `/usr/local/bin/agen`, and a LAN build stays a LAN build |
| Prompt | `agen -p <prompt> [flags]` | See [One-shot prompt](#one-shot-prompt) |
| Daemon | `agen --daemon` | Start the daemon directly |
| MCP | `agen` with non-TTY stdin | Serve MCP JSON-RPC |

## HTTP API Reference

**Access rules** (otherwise 403)

- `Host` must be `localhost`, `127.0.0.1` or `::1`
- Endpoints marked **local** accept only local sources
- The `Origin` of write requests must be loopback; `/v1/send` only accepts `Content-Type: application/json`, otherwise 415

**LAN access**

- Only in LAN builds: `make app ENABLE_LAN=1`, `make dev` and releases whose file name ends in `-lan`
- With `lan_access_enabled` on, it also listens on `17989` of each private or IPv4 link-local interface address and accepts IPs in those subnets
- Devices on the same network can use the API without a password, **local** endpoints included, so turn it on only briefly; limit sources with `lan_allowlist`
- Approving a call that needs `password` from the LAN asks for it every time and locks for 15 minutes after 3 failures in a row; it is refused when `sudo` needs no password or the daemon runs as root

**Agent runs**

| Method | Path | Description |
| --- | --- | --- |
| `POST` | `/v1/send` | Run an agent; fields are in the table below |
| `GET` | `/v1/info/version` | `{version, dev}` |
| `GET` | `/v1/i18n` | Web UI dictionary `{lang, dict}`; uses `?lang=` when `reply_lang` is `auto` |
| `GET` | `/v1/log` | SSE. Sends the daemon log by default (loopback only); `?sessions=a,b` adds session events, `replay=0` skips the replay, `daemon=0` drops the daemon log. Remote callers must pass `sessions` |
| `GET` | `/v1/voice/live` | **local** — Gemini Live voice WebSocket; closes with 4401 when `GEMINI_API_KEY` is missing |
| `GET` | `/v1/mcp/tools` | Tools of connected MCP servers |

`/v1/send` fields:

| Field | Description |
| --- | --- |
| `content` | Required; empty returns 400 |
| `stream` | `true` returns SSE |
| `session_id`, `persist` | Without `session_id`, creates a `temp-` session, or `chat-` with `persist:true`; if the session is running, the message joins the current task and returns `{session_id}` |
| `model`, `reasoning` | This request only; `auto` for `model` goes to the dispatcher, and omitting it uses the session setting |
| `work_dir`, `skill`, `rule` | Working directory, skill to run, extra system instructions |
| `task_hash` | Continue a pending task that still has a background job |
| `exclude_tools` | Tools to exclude |
| `enable_edit` | Skips confirmation when present; read-only unless `true` |
| `enable_markdown` | `false` asks for a plain-text reply (default `true`) |
| `mode` | [Permission mode](#permission-modes): `0` safe (default), `1` auto, `2` trust; other values return 400 |

- With `enable_edit`, or without a web confirmation listener, there are no prompts: always sandboxed, no `ask_user`, `store_secret` or background tools, and earlier path grants are cleared; a blocked call returns how to allow it
- `mode:2` skips every confirmation and can leave the sandbox; any program that can reach loopback can send it, including sandboxed programs with network access

**Models**

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/v1/models` | Registered models, including `auto` |
| `POST` `DELETE` | `/v1/models` `/v1/models/*name` | **local** — `{prefix, models}` replaces all models of that prefix and returns `{ok, added, removed}`; `DELETE` removes one model and sets sessions using it to `auto` |
| `GET` `POST` | `/v1/model` | **local** — `dispatcher`, `summary`, `image`, `decision`, `stt`, `tts`. `GET` also returns the options; `POST` is a partial update, an empty string clears, invalid values are refused |
| `GET` | `/v1/model/audio` | **local** — `stt_options`, `tts_options` |
| `GET` `POST` | `/v1/model/priority` | **local** — fallback order; `GET` also returns `tiers` and `tier_options`, `POST` `{models}` moves the listed ones to the front |
| `POST` | `/v1/model/tier` | **local** — `{model, tier}`; `""` clears |

**Session**

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/v1/sessions` | List and status; `?filter=all\|active\|permanent\|temporary` |
| `GET` | `/v1/usage` | **local** — 24h / 7d / 28d usage of all sessions, with `elapsed_ms` and `output_tps` |
| `POST` | `/v1/session` | **local** — `{prefix}`, default `cli-` |
| `GET` `POST` `DELETE` | `/v1/session/:id` | **local** — `self_id`, `name`, `role`, `model`, `reasoning` and more; `POST` is a partial update, a duplicate `self_id` returns 409. `GET` takes `?chat=1` (action log) and `?usage=1`; `DELETE` removes all data |
| `GET` | `/v1/session/:id/task` | Resumable pending tasks, excluding running ones |
| `GET` | `/v1/session/:id/task/:task_hash/questions` | Questions of a pending task |
| `POST` | `/v1/session/:id/task/:task_hash/resume` | Answer and resume |
| `DELETE` | `/v1/session/:id/task/:task_hash` | Discard a pending task |
| `POST` | `/v1/session/:id/cancel/:task_hash` | Cancel a task and remove its pending entry; returns `cancelled:false, stale:true` when it is not running |
| `POST` | `/v1/session/:id/confirm/:confirm_hash` | `{approve, remember?, allow_turn?, abort?, cancel?, reason?, password?}`; wrong password or locked 401, already handled or timed out 410 |
| `POST` | `/v1/session/:id/memory` | **local** — `action`: `summary` rebuilds the summary, `compact` drops old messages, `reset` clears (`mode` required: `summary` keeps the summary, `all` clears everything) |
| `POST` | `/v1/session/:id/followup` | **local** — generate follow-up suggestions and a title, `{title, suggests}` |
| `GET` | `/v1/session/:id/task/history` | **local** — finished tasks; filter with `?keyword=` |
| `GET` | `/v1/session/:id/task/:task_hash/history` | **local** — action records of one task |

**Channel**

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/v1/channel` | **local** — `telegram` and `discord` status and the `admin` setting |
| `POST` | `/v1/channel/telegram` `/v1/channel/discord` | **local** — `{action:"enable"\|"disable", token?}`; the token is not validated first, and the daemon reconnects automatically |
| `GET` | `/v1/channel/:channel/chats` | **local** — authorized chats |
| `DELETE` | `/v1/channel/:channel/chat` | **local** — `{id}`; revoke authorization |
| `POST` | `/v1/channel/admin` | **local** — `{value:"tg@<chatID>"\|"dc@<channelID>"\|""}`; where verification codes are forwarded, an empty string clears |

**Files and credentials**

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/v1/file` | **local** — read a file inside home; denied and sensitive paths always return 403 |
| `GET` | `/v1/file/open` | **loopback only** — open `?path=` with the default app; a sensitive path or `reveal=true` opens the containing folder instead |
| `GET` | `/v1/file/locate` | **local** — search by file name (`name`, optional `dir=1`, `child`, `size`, `mtime`) |
| `GET` | `/v1/workdir` | **local** — validate `?path=` and return the absolute path |
| `GET` | `/v1/workdir/list` | **local** — list the selectable folders under `?path=`, inside `$HOME` only |
| `DELETE` | `/v1/key` | **local** — delete `?key=`; there is no read endpoint |
| `GET` `POST` | `/v1/keys` | **local** — list names, or write with `{key, value}` |

**Provider**

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/v1/providers` | **local** — providers and their available actions |
| `GET` | `/v1/providers/quota` | **local** — remaining quota (`claude-code`, `agy`, `agy-claude`, `codex`, `grok`, `copilot`) or balance (`openrouter`, `deepseek`); cached 3 minutes, `?refresh=1` rereads |
| `GET` | `/v1/model/quota?model=<name>` | **local** — latest quota of one model, such as `61%/40%` or `$12.34` |
| `POST` | `/v1/provider/:provider/key` | **local** — `{api_key}`; `cloudflare` also needs `account_id`, with optional `gateway_id`; `compat` takes `{name, url, api_key?}` |
| `GET` | `/v1/provider/:provider/oauth` | **local** — SSE login: sends `url`, `user_code`, `device_url`, ending with `{done, ok, error?}` |
| `POST` | `/v1/provider/:provider/oauth/code` | **local** — `{code}`; `grok` only, paste back the authorization code or callback URL |
| `DELETE` | `/v1/provider/:provider/oauth` | **local** — clear the `codex`, `copilot` or `grok` login |
| `GET` | `/v1/provider/:provider/models` | **local** — `{models, windows}`, where `windows` is the context size; cached 15 minutes |
| `GET` | `/v1/provider/:provider/console` | **local** — redirect to the console: `?page=key` or `plan` |

**MCP**

| Method | Path | Description |
| --- | --- | --- |
| `GET` `POST` | `/v1/mcp` | **local** — list or add servers |
| `POST` | `/v1/mcp/remove` | **local** — remove a server |
| `GET` | `/v1/mcp/status` | **local** — connection status |
| `POST` | `/v1/mcp/reconnect` | **local** — reconnect all and re-register tools |
| `GET` | `/v1/mcp/oauth?name=X` | **local** — SSE login, 10-minute timeout, aborted on disconnect |
| `POST` | `/v1/mcp/oauth/callback` | **local** — `{name, url}`; paste back the redirect URL when the browser cannot reach `localhost:17988` |
| `POST` | `/v1/mcp/oauth/client` | **local** — `{name, client_id, client_secret?, redirect_uri?}`; for servers that refuse dynamic registration, `redirect_uri` defaults to `http://localhost:17988/callback` |
| `DELETE` | `/v1/mcp/oauth` | **local** — `{name}`; clear the token and client |
| `GET` | `/v1/mcp/connectors` | **local** — preset connectors with their added and login status |
| `POST` | `/v1/mcp/connector` | **local** — `{name, client_secret?}`; the secret is needed only when `needs_secret` is true |
| `POST` | `/v1/mcp/connector/remove` | **local** — `{name}`; remove and clear credentials |

**Rules, tools and Skills**

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/v1/roles` | **local** — list roles |
| `GET` | `/v1/role/*name` | **local** — read a role |
| `POST` `PATCH` `DELETE` | `/v1/role` | **local** — create, update (optional `rename`), delete |
| `GET` | `/v1/tools` | **local** — script tools with their `allowed` and `always_allow` status |
| `GET` | `/v1/tool/*name` | **local** — one tool and its file contents; skips symlinks, restricted paths, non-UTF-8 files and files over 1 MiB |
| `POST` | `/v1/tool/allow` | **local** — `{name}`; toggle confirmation-free use, 409 when `always_allow` is set |
| `POST` | `/v1/tool/:tool_name` | **loopback only** — run one tool directly with JSON arguments, without an agent, returns `{result}`; calls that need confirmation (`sudo`, `sandbox: false`, paths outside `$HOME` and sensitive paths) return 403 |
| `GET` | `/v1/skills` | **local** — list skills |
| `GET` | `/v1/skill/*name` | **local** — read a skill |
| `DELETE` | `/v1/skill` | **local** — remove a skill |
| `GET` | `/v1/hooks` | **local** — the eight states and their files; `primary` is the one that runs |
| `GET` | `/v1/hook/*name` | **local** — the content of one state; missing files come with an example |
| `PUT` | `/v1/hook` | **local** — `{name, ext, content}` |
| `DELETE` | `/v1/hook` | **local** — `{name, ext}`; moved to `hooks/.Trash` |

**Schedules and automation**

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/v1/schedule` | **local** — recurring and one-shot schedules; filter with `?type=` |
| `GET` | `/v1/schedule/*skill` | **local** — `name`, `body`, `files` |
| `POST` `PATCH` | `/v1/schedule` | **local** — create, 409 on a duplicate name, or update, 404 when missing; switching type deletes the schedule on the other side |
| `DELETE` | `/v1/schedule` | **local** — `{skill, type?}`; the skill moves to .Trash when nothing else is bound to it |
| `POST` | `/v1/schedule/run` | **local** — `{session_id, skill}`; run now, returns 202 |

Body for create and update: `{type, name, content, expressions[], session_id?}`. `name` must match `[A-Za-z0-9_-]{1,64}`; `expressions` are cron strings for `type=cron` and future times for `type=task`.

**Allowlist**

| Method | Path | Description |
| --- | --- | --- |
| `GET` `POST` | `/v1/allowlist` | **local** — `GET` returns the `skill` and `tool` lists, `?prefix=` filters tools. `POST` toggles trust with `{skill: {name}}` or `{schedule: {name}}`, or replaces the entries of a prefix with `{tool: {prefix, entries}}` |

**Settings**

| Method | Path | Description |
| --- | --- | --- |
| `GET` `POST` | `/v1/config/startup` | **local** — `{enable}`; start on login, effective at the next login. `enabled` is the setting, `installed` is whether the unit file exists |
| `GET` `POST` | `/v1/config/system` | **local** — `{reply_lang}` and the language options |
| `GET` | `/v1/config/reply_lang` | **local** — `{reply_lang, name, directive}`, for prompts |
| `GET` `POST` | `/v1/config/output_dir` | **local** — `{output_dir}`; `resolved` is the actual folder |
| `GET` `POST` | `/v1/config/official_guide` | **local** — `{enable}`; official model guides |
| `GET` `POST` | `/v1/config/skill_source` | **local** — `{disabled:[...]}`; disable external skill sources |
| `GET` `POST` | `/v1/config/security` | **local** — `command_network`, `hook_network`, `lan_access`, `lan_allowlist`; setting LAN on a non-LAN build returns 403 |
| `GET` `POST` | `/v1/config/computer_use` | **local** — `{enable}`; installs in the background, poll progress with `GET`. Unsupported returns 400, another toggle in progress returns 409 |
| `GET` `POST` | `/v1/config/ghidra` | **local** — same; when installing Homebrew on Linux needs privileges, also pass `password`, otherwise 401 |
| `GET` | `/v1/system/update` | **local** — `{version, latest, update_available}`; 502 when the release cannot be fetched |
| `POST` | `/v1/cmd/update` | **local** — open a terminal running `agen update`; 501 when it cannot be opened |

**Lookup**

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/v1/torii/error` | **local** — tool error memory; search with `keyword`, filter with `tool` and `limit` |
| `PATCH` | `/v1/torii/error` | **local** — `{id, action}` |
| `GET` | `/v1/daemon` | **local** — `daemon.log` of the last 28 days; filter with `from` / `to` (`yyyy-MM-dd-HH-mm`) and `keyword` |

## Tool Reference

Related actions are told apart by the `mode` parameter. Tools marked † need confirmation under `⏸ safe`.

| Category | Tool | Purpose |
| --- | --- | --- |
| Tool system | `find_tools` | Search tools and get their schemas (`mode=search\|list`) |
| | `run_tool` | Run a listed tool; not offered to `claude-code` and `agy` |
| | `write_tool` † | Create, change or remove script tools (`mode=write\|patch\|remove`) |
| | `test_script` | Run a `.py` or `.js` in the sandbox with JSON stdin, up to 5 minutes |
| Skill | `run_skill` | Load a skill |
| | `write_skill` † | Create, change, remove or copy skills (`mode=write\|patch\|remove\|copy`); changing a trusted skill revokes its trust |
| Hook | `write_hook` † | Create, change or remove hooks; Python by default |
| MCP | `write_mcp` † | Add, change, remove or reconnect servers (`mode=add\|patch\|remove\|reconnect`) |
| Schedule | `find_schedules` | List this session's schedules (`target=task\|cron\|all`) |
| | `write_schedule` † | Bind, reschedule or cancel schedules (`mode=write\|patch\|remove`) |
| Files | `find_files` | List directories, glob, search content (`mode=list\|glob\|search`); search returns 256 per page, `output=files\|content`, with optional `context_lines` and `multiline`, and skips sensitive files |
| | `read_files` | Text, PDF, DOCX, PPTX, CSV / TSV, images, and audio and video (transcripts); 2048 lines by default, `lines` reads around given rows, `full: true` skips filtering |
| | `write_file` | Write, change or remove (`mode=write\|patch\|remove`); removal always confirms and can be restored |
| | `restore_file` | View versions or restore (`mode=list\|read\|restore`), by `version` or `task_id`; restoring always confirms |
| | `write_result` | Saves long deliverables as `report-<time>.md` or `.html` in the output folder; HTML scripts and templates are checked first |
| Execution | `run_command` | Run commands in the sandbox, see below |
| | `open_file` | Open files, URLs or system settings; URLs always confirm, and only `http`, `https`, `mailto`, `x-apple.systempreferences`, `ms-settings` are accepted |
| | `download_file` | Download a URL to `output_file`; `timeout` defaults to 120 seconds, up to 600; `render=true` saves the page after browser rendering |
| Agent coordination | `invoke_subagent` | Delegate to a separate session (`mode=invoke\|list`); cannot write files or cause persistent side effects, supports `background` |
| | `write_todo` | Live task list |
| | `ask_user` | Ask questions; does not interrupt the run in the TUI, saved as pending in other channels |
| Network | `search_web` | DuckDuckGo and Google News |
| | `fetch_page` | Get a page through a browser with your Chrome logins (markdown / html / json); cached 30 minutes, `force` refetches; failed URLs are skipped for a while |
| | `http_request` | Raw HTTP, including multipart; refuses loopback and private addresses, except `net_white_list` |
| | `read_public_apis` | Catalog of keyless public APIs |
| | `read_html_templates` | HTML example library (`mode=list\|read`) |
| State | `read_history` | Run records and conversations (`target=chat`), or tool failures and fixes (`target=error`) |
| | `store_error` | Save a failure and its fix |
| | `read_guides` | Get rules by `topics` |
| Basic support | `calculate` | Arithmetic; no units, variables or dates, `^` is power |
| | `store_secret` | Hides the input and saves it to the keychain |
| Conditional | `generate_image` | Generate images; `reference` takes png, jpg, webp. Needs an image model |
| | `generate_audio` | Text to speech. Needs a TTS model |
| | `find_chatbots`, `send_to_chatbot` | Push across channels. Needs Telegram or Discord enabled |

**Loading**: full schemas are preloaded only for `find_tools`, `run_tool`, `run_command`, `read_guides`, `write_todo`, `ask_user`, `read_files` and `write_file`; get others with `find_tools`, then call them through `run_tool(name, args)`. `claude-code` and `agy` call by name once they have the schema. MCP and script tools take priority over `system_default` tools.

**`run_command`**

- **Read-only allowlist**: matches in `configs/jsons/read_only_command.json`, 523 entries, need no confirmation and can run concurrently; `sh -c` requires every inner command to match and no variable assignment; an argument touching a sensitive path cancels it
- **Network**: off by default; pass `network: true` when needed
- **Writes**: only `$HOME`; declare anything else with `write_paths`
- **Elevation**: `['sudo', '<binary>', ...]` runs as root; `sandbox: false` runs as you, outside the sandbox (Homebrew needs it)
- **Replacements**: `rm` moves to the trash (`sudo rm` deletes directly); `open` on macOS goes through `open_file`
- **Failure**: the result includes the retry that would work

**`write_file` patch**

- `patch_contents` is a list of `{old_string, new_string}`, with optional `replace_all`; to insert, repeat `old_string` in `new_string`
- Each entry is matched against the content before the write, so order does not matter; curly and straight quotes are equal
- The whole batch is refused when an entry is missing, matches several places, overlaps another or would empty the file
- Overwriting or changing a file requires having read it in the same run, with no change since

**Errors and repeats**

- Failed results carry `next:` with the next step, such as `store_secret`, `write_tool(mode=patch)` or `store_error`
- Identical or near-identical calls return a conflict error, and the run ends after 5

### Background tasks

`background: true` on `invoke_subagent` and `run_command` is offered only to TUI requests, not to API runs without confirmation or `agen -p`. Legs started in the same turn form one group sharing `objective` (what to achieve) and `next` (what to do with the reports); the starting task does not wait.

| Starting task | How it reports |
| --- | --- |
| Still running | Added to the next turn |
| Paused or waiting on `ask_user` | Included on resume |
| Ended | After the whole group finishes, a new run starts with `objective`, `next` and all reports |

- A running command also reports when its output hits an error keyword (`keywords`); `timeout_min` can stop it early
- Cancelling or pausing the starting task stops its legs; cancel a single leg from the `esc` menu
- Each session runs at most `MAX_BACKGROUND_TASKS` at once (half the CPU cores, at least 3)

## Architecture

See [Architecture](./architecture.md) or the Traditional Chinese version, [架構](./architecture.zh.md).

## Development skills

LLM-driven, used to develop and maintain this project:

### Documentation generation

| Skill | Purpose |
| :-- | :-- |
| [skill-commit-generate](https://github.com/agenvoy/skill-commit-generate) | Commit message |
| [skill-version-generate](https://github.com/agenvoy/skill-version-generate) | Tags and changelog |
| [skill-readme-generate](https://github.com/agenvoy/skill-readme-generate) | README |
| [skill-wiki-generate](https://github.com/agenvoy/skill-wiki-generate) | Documentation site |
| [skill-seo-optimize](https://github.com/agenvoy/skill-seo-optimize) | Keyword analysis and SEO |

### Project optimization

| Skill | Purpose |
| :-- | :-- |
| [skill-log-optimize](https://github.com/agenvoy/skill-log-optimize) | Log and error message format |
| [skill-extract-official-guide](https://github.com/agenvoy/skill-extract-official-guide) | Official model guide extraction |
| [skill-prompt-optimize](https://github.com/agenvoy/skill-prompt-optimize) | System prompt, tool and skill descriptions |

### Testing & review

| Skill | Purpose |
| :-- | :-- |
| [skill-go-vuln-scan](https://github.com/agenvoy/skill-go-vuln-scan) | Vulnerability analysis |
| [skill-go-test-generate](https://github.com/agenvoy/skill-go-test-generate) | Go test generation |

## License

Dual-licensed: [AGPL-3.0](../LICENSE) for open source use; a commercial license is available if you cannot publish your source, see [COMMERCIAL.md](../COMMERCIAL.md).

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
