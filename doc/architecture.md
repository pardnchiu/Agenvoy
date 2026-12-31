# Agenvoy architecture: the Go AI agent runtime and MCP server

Last updated: 2027-01-01

> Back to [README](../README.md)

## Overview

Agenvoy is a Go agent runtime that runs on a personal computer.

- **Shared execution engine**: TUI, web dashboard, HTTP API, Telegram / Discord and MCP client
- **Separate surface**: the stdin MCP server only exposes generated and extension tools and does not go through the execution engine
- **Data stays local**: sessions, schedules and history

```mermaid
graph TB
    User[User] --> TUI[CLI / TUI]
    User --> Dashboard[Local Web Dashboard]
    User --> Channels[Telegram / Discord]
    Client[Claude Code / Codex / MCP Client] --> MCPServer[stdin MCP Server]
    TUI -->|daemon.sock| Daemon[Local Daemon]
    Dashboard --> Daemon
    Channels --> Daemon
    Daemon --> Exec[Agent Execution]
    MCPServer --> ToolBox[script_ / ext_ tools]
    Exec --> Router[Model Router]
    Exec --> Tools[Tool Registry]
    Exec --> Sessions[Sessions & Memory]
    Tools --> Guard[Permissions & Sandbox]
    Tools --> External[MCP / Web / Local Services]
```

## Module: Entry Points

| Entry point | Behaviour |
| --- | --- |
| `agen` | Opens the TUI; starts the daemon with `--daemon` when it is not running |
| `agen -p <prompt>` | Runs once in its own process, not over HTTP; calls `app.Send` (shared with `/v1/send`) in a `temp-` session |
| `agen stop` / `agen update` | Stops the daemon / runs the updater |
| Non-TTY stdin | Starts the stdio JSON-RPC MCP server |
| Web dashboard | Served by the daemon at `http://127.0.0.1:17989` and `[::1]:17989` |

**TUI and daemon**

- Every agent except `agen -p` runs in the daemon; the TUI sends commands and renders events over `~/.config/agenvoy/daemon.sock` (mode 0600, newline-delimited JSON)
- A task started from the TUI is tied to its connection: closing the TUI stops it, and it can be resumed from `/pending`
- When the daemon is unreachable the TUI shows `Connecting` and retries every 5 seconds; input that needs the daemon is held
- When `config.json` cannot be loaded, it asks whether to reset: `y` renames the file to `config.json.corrupt` and rebuilds it, any other answer exits
- All logs, warnings, errors and chat-channel verification codes appear in the notice box: 4 lines shown, 32 kept; `Tab` scrolls up, `Esc` clears

**Common execution path**

1. `exec.Prepare`: rescans Skills, excludes TUI-only items outside the TUI, resolves `/<skill_name>`
2. `exec.Run`: looks up the Skill, records the input, picks a model with `exec/model.Route`, builds the session and runs

Subagents call `exec.Run` directly with `isSub=true`; schedules run as top-level tasks. Entry points only handle transport, authorization and rendering; Telegram and Discord share one reply pipeline. The TUI and the daemon both watch `config.json` and reload models; the daemon also reconnects the chat bots.

```mermaid
graph LR
    CLI[agen] --> Mode{Invocation}
    Mode -->|terminal| TUI[Interactive TUI]
    Mode -->|--daemon| Daemon[Local daemon]
    Mode -->|non-TTY stdin| MCP[MCP server]
    Mode -->|stop / update| Maintenance[Lifecycle command]
    Dashboard[Browser] --> Daemon
    Telegram[Telegram] --> Daemon
    Discord[Discord] --> Daemon
```

## Module: Agent Execution and Model Routing

**Requests**

- A leading `/<skill_name>` is the only inline syntax; delegate to a specific session with the `self_id` of `invoke_subagent`
- A model named in a request applies to that request only and is never written back to the session; an unregistered model returns an error
- Completion events carry `model/reasoning`. The TUI and web also fetch the remaining quota asynchronously, without blocking the event; Telegram and Discord show no quota

**Model selection**

- A session pinned to a model skips the dispatcher and does not fall back
- `auto`: the dispatcher ranks by kind of work (`code`, `chat`, `fetch`, `research`, `work`) and tier (`S` `A` `B` `C` `pass`); without a tier it is inferred from the name, and unrecognized names count as A
- With `decision_model` set, it runs alongside the dispatcher model and the first valid answer wins; after 3 seconds without an answer, the dispatcher's is used
- A request that continues the last one keeps the previous model and reasoning, to reuse the cache
- Within a tier: `claude-code`, then `codex`; for one model under several providers: `claude-code`, `codex` / `grok` / `agy`, `copilot`, the direct API, `openrouter`. `research` work puts `copilot` last because of its smaller context
- With reasoning on `auto`, the kind of work decides it; a level passed with the request wins
- On failure or a stalled stream, it walks down the registered order, skipping `pass` and models on the same provider; each candidate first passes a 10-second health check, for at most 4 rounds
- Every subagent leg must name a `model`; `auto` uses the session's pinned model, then the dispatcher
- The dispatcher, summary, image, STT and TTS models are set separately; fast mode (`Shift+F`) lasts only for the current process

For model settings and tier rules, see the [documentation](./doc.md#model-tiers).

**Official model guides** (`official_guides/`, enabled in settings) are merged in order; each section appears once and duplicate bullets are dropped:

1. `_base.md`
2. `_vendor_<vendor>.md`: when the model name contains that vendor
3. The model guide: its file name is contained in the model name, longest match first; `.` and `-` are equivalent for `claude`

When neither of the last two matches, `_base_unlisted.md` is used instead.

**Context limits**

- Taken from `llm-io.agenvoy.com`, refreshed at most once per hour; unlisted models use 128K
- `copilot@` models use `max_context_window_tokens` from the GitHub Copilot models API, refreshed at most once every 24 hours
- Compaction starts at 80% of the limit

```mermaid
graph TB
    Input[User request] --> Prepare[Prepare: rescan Skills, exclude TUI-only]
    Prepare --> Skill{/skill_name or named Skill?}
    Skill --> Select[Resolve explicit model, session model, dispatcher, or decision model]
    Select --> Session[Build session context]
    Session --> Prompt[Compose system prompt + official model guide + tools]
    Prompt --> Model[Selected model]
    Model --> Result{Response}
    Result -->|tool call| ToolExec[Tool executor]
    ToolExec --> Model
    Result -->|context limit| Compact[Compact history]
    Compact --> Model
    Result -->|send failure| Fallback[Fallback model]
    Fallback --> Model
    Result -->|final answer| Output[Channel / TUI / dashboard reply]
```

## Module: Executor Sub-packages

The main loop in `internal/agents/exec` only assembles the prompt, calls the model and dispatches tools; the rest is split into sub-packages:

- **`exec/model`**: `Route` picks the model and builds the fallback list; `Next` picks the next candidate on failure and health-checks it with `CheckAlive`
- **`exec/subagent`**: `Exec` creates or reattaches the child session, inherits the work directory, allow-all and `DeliverTo`, and excludes tools that write files or have persistent side effects; concurrency is capped at `min(MAX_CONCURRENT_TOOLS, MAX_CONCURRENT_SUBAGENTS)`
- **`exec/hook`**: `Load` only reads `<state>.py` / `<state>.js` from `~/.config/agenvoy/hooks` (`.py` first); `Run` executes them in the sandbox. Only `success: 0` or a non-empty `error` blocks; a script that itself fails is skipped and logged. For the effect of each state, see [Lifecycle hooks](./doc.md#lifecycle-hooks)
- **`exec/chatbot`**: verification codes for new chats go to the daemon log and to the configured admin chat
- **`exec/summary`, `exec.Reset`**: builds a rolling summary every 15 minutes, preferring the summary model; `Reset(withSummary)` aborts when it cannot produce a summary, so no context is lost
- **`exec/compact`**: at 80%, extracts old history first, then compacts tool history; when the context is too long, the decision model first drops steps no longer needed, then trimming goes oldest-first; a model switch tries `RawToolFallback` before clearing
- **Turn context**: the work directory, tool list, Skill list, summary, running background tasks and `CLAUDE.md` / `AGENTS.md` go in one user message before the user input every turn, so the system prompt stays unchanged; with a decision model, only relevant Skills and summary entries are kept
- **Steer**: messages sent during a run are queued over IPC and injected the next turn
- **Background jobs**: legs started in the same turn form one job, stored in `sessions/<id>/background/`. It reports to the starting task while that exists; once it has ended, the whole job finishes first, then a new run starts with `objective`, `next` and the reports
- **`agents/decision`**: `Decide` times out after 3 seconds and accepts an answer at confidence 0.7 or above; when unset or failing, behaviour is unchanged. For its uses, see [Decision model](./doc.md#decision-model)
- **Repeat guard**: identical tool calls return a conflict error, and near-identical `run_command` calls (similarity `>= 0.75`) are blocked too; temperature rises with repeats, and `repeatLimit = 5` ends the run
- **Small models**: models `< 100B` use `system_prompt_small.md` and separate temperature thresholds
- **Dropped connections**: retried on the same model through the timeout retry path
- **Error messages**: built through `utils/msg` as `[Label] target: reason`; labels are limited to `Invalid`, `Not found`, `Denied`, `Conflict`, `Limit`, `Unavailable`, `Timeout`, `Upstream`, `Canceled`, `Internal`, and wrapping keeps the innermost label

```mermaid
graph TB
    Run[exec.Run] --> Route[exec/model.Route]
    Route --> Selector{Model selector}
    Selector --> LLM[Dispatcher model]
    Selector --> Decision[Decision model]
    Run --> Execute[exec.Execute main loop]
    Execute --> Turn[Turn context and steer injection]
    Execute --> Compact[exec/compact]
    Execute --> Next[exec/model.Next fallback]
    Execute --> Tools[Tool execution]
    Tools --> Sub[exec/subagent.Exec]
    Sub -->|isSub=true| Run
    Cron[System cron] --> Summary[exec/summary]
    Execute --> Msg[utils/msg error labels]
    Execute --> Hook[exec/hook lifecycle scripts]
    Tools --> Hook
```

## Module: Tools, Skills, and Sandbox

**Registration and loading**

- Built-in, script / extension and external MCP tools share one registry, sorted by name
- The tool payload always carries full schemas only for `configs.PRELOAD_TOOLS`: `find_tools`, `run_tool`, `run_command`, `read_guides`, `write_todo`, `ask_user`, `read_files`, `write_file`
- Other tools are listed by name only: get the schema with `find_tools(mode=search)`, then call through `run_tool(name, args)`. The payload stays byte-identical, which preserves the prompt cache
- `claude-code` and `agy` get no `run_tool`; they call a tool by name once they have its schema

**Checks before execution**: denied paths, sensitive paths, command policy, confirmation, argument validation, shell AST validation, OS sandbox.

**Confirmation order**

1. Reading a sensitive path: confirm
2. Everything allowed for this turn: skip
3. `restore_file(mode=restore)`, `mode=remove`, opening a URL with `open_file`: confirm
4. Read-only tools and read-only commands: skip
5. Allow-list in `~/.config/agenvoy/allow_tool`, with entries `name` or `name(argGlob)`: skip on a match

Restricted paths, `sudo` and `sandbox: false` also need the system password. When declining, you can skip the call, abort and keep the pending entry, or cancel and delete it. Denied paths and denied commands are rejected outright. For how permission modes differ, see [Security Boundaries](#security-boundaries).

**Commands**

- Networking is off by default; `network: true` needs confirmation and skips the read-only allowlist. With Command network turned off, it is refused outright
- `sudo` and `sandbox: false` run outside the sandbox after password approval; `rm` moves files to the trash instead
- Read-only commands need no confirmation and can run concurrently; the prompt carries a one-sentence explanation from the dispatcher model
- File watchers can only run with `background: true`: it returns a task id at once and reports when the command ends or its output hits an error keyword. Background runs are offered only to TUI requests

**Files**

| Tool | Key points |
| --- | --- |
| `find_files` | Directory listing, glob (newest first), regex search (paged); results capped at 128 KiB; denied paths are not listed, and search skips sensitive files |
| `read_files` | Text, documents, images, audio and video; 2048 lines by default. With a decision model, unrelated content is left out; `full: true` skips the filter |
| `write_file` | write, patch, remove; an existing file must have been read first and be unchanged since; content that still carries an omission marker is refused |
| `restore_file` | Restores by version or by whole task; changes are recorded in SQLite, and a failed record does not undo the write |
| `write_result` | Saves long deliverables to `output_dir`; HTML is first validated for QuickUI, inline scripts and template bindings |

**Network and live data**

- With a decision model, `search_web` drops unrelated results and `fetch_page` strips page noise and unrelated blocks
- When a tool is missing, the agent first finds a keyless API with `read_public_apis` and calls it with `http_request`; it builds a script tool only when none fits or a key is needed
- RAG has no built-in tool; it comes from an external MCP server

```mermaid
graph TB
    Builtin[Built-in tools] --> Registry[Tool registry]
    Generated[Generated script tools] --> Registry
    Bundled[Built-in script tools in tools/.system] --> Registry
    Extension[Extensions] --> Registry
    Remote[External MCP tools] --> Registry
    Skill[Skills] --> Agent[Agent execution]
    Registry --> Agent
    Agent --> Check[Permission / confirmation / validation]
    Check --> Sandbox[OS sandbox]
    Sandbox --> Result[Tool result]
```

**Skill sources** (the first match wins for a name; the work directory is not read)

1. `~/.config/agenvoy/skills/.system`: rebuilt from `extensions/skills` on every `make app` / `make dev`
2. `~/.config/agenvoy/skills/.system_design`: official Skills checked in the TUI `/skill`, cloned from `github.com/agenvoy/skill-<name>`
3. `~/.config/agenvoy/skills`: the agent can only write here through `write_skill`; changing a trusted Skill revokes its trust
4. Skills in `~/.claude`, `~/.codex`, `~/.opencode`, `~/.copilot`, `~/.agents`: disabled individually with `skill_source_disabled`

The first two are marked `system` and cannot be deleted in the web UI.

When started with `/<name>`, SKILL.md goes into the tool result of a `run_skill` call added to the history; the system prompt is unchanged, so the prompt cache is not broken. After compaction or a model switch clears tool history, the todo list carries the remaining steps.

**Creating Skills, script tools and hooks**: read the matching guide, then write; every write checks the format and lists all problems, patch until `valid`, then run it once for real.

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

## Module: Sessions, Memory, and Task Lifecycle

| Data | Location |
| --- | --- |
| Session settings, token usage, action and file history | SQLite `history.db` |
| Messages, summary, `action.log`, pending | Session directory |
| Running marker `action:<session>:<task>` | ToriiDB (short-lived, refreshed periodically) |

- **Sources**: session ID prefixes `cli-`, `chat-`, `tg-`, `dc-`, `temp-`
- **Question routing**: delivered to the listener matching `Origin`, and `DeliverTo` decides the receiving session; the TUI only takes tasks it started. Without a listener, it times out into pending; subagent questions go back to the parent
- **`ask_user`**: inline in the TUI, without interrupting the run; elsewhere it is written to pending and the answer resumes it (args cut at 4 KiB, results at 16 KiB)
- **Concurrency**: tasks register before competing for a session slot, so queued tasks are visible and can be cancelled
- **Cancel and pause**: cancelling deletes the pending entry; pausing and other interruptions keep it
- **Schedules**: `app.RunSkill` runs them as top-level tasks with `AllowAll`, excluding management and TUI-only tools; they can dispatch `invoke_subagent` and are not bound by the subagent tool and 30-minute limits

```mermaid
graph TB
    Request[Request] --> Session[Session]
    Session --> History[History + summary]
    Session --> Logs[action.log + SQLite usage]
    Session --> Pending[Pending question / confirmation]
    Pending --> Routing{Origin + DeliverTo}
    Routing --> CLI[CLI / TUI]
    Routing --> Web[Dashboard]
    Routing --> TG[Telegram]
    Routing --> DC[Discord]
    Subagent[Subagent session] -->|deliver to parent| Pending
    Request --> Register[Register task]
    Register --> Gate{Session slot free?}
    Gate -->|yes| Execute[Run agent]
    Gate -->|no| Queue[Queued & cancellable]
    Queue --> Execute
    Execute --> Finish[Completed / failed / canceled]
    Execute -->|pause / interruption| Pending
```

## Module: Daemon, Dashboard, and Chat Channels

**Startup order**

1. Runtime settings, ToriiDB, clearing stale running markers, SQLite history and usage tables
2. STT transcription, chat tools, web assets, sandbox check, subagent and Skill scanner; MCP connects in the background
3. Scheduler, system cron (summary every 15 minutes, session cleanup every 30), config / session watchers, Telegram / Discord
4. Web confirmation listener, IPC socket, HTTP API (read-header timeout 10 seconds)

**Web assets**

- The frontend lives in the separate module `github.com/pardnchiu/agenvoy-webui`, is compiled into the binary and served at `/`; during development `AGENVOY_PAGE_DIR` reads it from disk
- Third-party files must match the `sha384` in that module's `vendor.json`; a mismatch aborts without writing files
- `GET /v1/i18n` serves 16 languages by `reply_lang`; `auto` follows the browser language, and missing keys fall back to English

**Access limits**

| Check | Scope | Rule |
| --- | --- | --- |
| `lanAllowed` | All routes | With `lan_allowlist` set, rejects non-loopback sources not on the list |
| `hostOnly` | All routes | `Host` must be `localhost`, `127.0.0.1` or `::1`; with LAN access on, also IPs inside the interface subnets |
| `localhostOnly()` | Session management, model routing, credentials, MCP, roles, tools, Skills, hooks, schedules, settings, files, usage, channels, voice, logs and updates | Loopback sources only; with LAN access on, also the subnets above |

Agent runs, confirmations, cancels, pending, session / model lists, version, i18n, SSE logs, `/v1/mcp/tools` and static assets do not use `localhostOnly()`. LAN access is off by default; when on, `app.SyncLANListeners` listens on port 17989 of each private or IPv4 link-local interface address.

**Telegram / Discord**

- The daemon connects outward, so no inbound port is needed; only a bot token is required
- Supports attachments, optional STT transcription, confirmations matched to their source, formatted replies and audio files
- Since **v0.34.4**, voice messages no longer get automatic voice replies; audio can still be generated with TTS and sent

```mermaid
graph TB
    Daemon[Local daemon] --> API["HTTP API on 127.0.0.1 / [::1]:17989"]
    Daemon -.->|LAN build + LAN access on| LAN[Private-NIC listeners :17989]
    LAN --> API
    API --> Host[hostOnly Host check]
    Host --> Guard[localhostOnly guard]
    API --> Dashboard[Embedded dashboard]
    API --> OpenAPI[Model / session lists, version, SSE log, MCP tool list]
    Daemon --> SysCron[System cron: summary 15 min / cleanup 30 min]
    Daemon --> IPC[daemon.sock IPC]
    Daemon --> Scheduler[Schedules]
    Daemon --> Telegram[Telegram bot]
    Daemon --> Discord[Discord bot]
    Telegram --> Attachment[Attachments + optional STT]
    Discord --> Attachment
    Attachment --> ChannelRun[Agent execution]
    ChannelRun --> Delivery[Text / file delivery]
    Scheduler -->|app.RunSkill / exec.Stream| ScheduledRun[Scheduled top-level run]
```

## Module: MCP Client and Server

**MCP client**

- Supports stdio and streamable HTTP; tools re-register when the list changes, and server instructions join the system prompt
- HTTP servers can use OAuth; the token and client id are kept in the keychain
- 12 preset connectors (`configs/jsons/mcp_connectors.json`) work after one login; the agent can manage servers with `write_mcp`

**Optional extensions**: `runtime/extension` lets the TUI and Dashboard toggle them; they install in the daemon's background and report progress.

- **Computer use**: registers CuaDriver as the stdio server `cua-driver`, installing a pinned version and checking its SHA-256 when missing; on Linux it also sets up window capture for Wayland, KDE and GNOME 45–49. It works in the background by default and uses the foreground only when that fails
- **App decompiler**: installs Ghidra with Homebrew and writes `ghidra_analyze` to `~/.config/agenvoy/tools/.system`

**MCP server**: serves clients such as Claude Code, Codex and OpenCode over stdin JSON-RPC; it runs no agent and only exposes `script_*`, `ext_*`, `tool_generate_guide`, `read_public_apis`, `list_tools`, `write_tool`, `test_script` and `store_secret`.

**Dashboard › System**: Security switches, third-party extensions and version updates (opens a terminal running `agen update`).

```mermaid
graph LR
    Config[mcp.json] --> MCPClient[MCP client]
    MCPClient --> Stdio[stdio MCP server]
    MCPClient --> HTTP[HTTP MCP server]
    Stdio --> Registry[Tool registry]
    HTTP --> Registry
    External[Claude Code / Codex / OpenCode] --> MCPServer[agen stdin MCP server]
    MCPServer --> ToolBox[script_ / ext_ tools + tool builder]
    OAuth[OAuth callback] --> Keychain[Keychain]
    Keychain --> MCPClient
```

## Data Flow

```mermaid
sequenceDiagram
    participant User
    participant Entry as TUI / Web / Channel
    participant Exec as Agent executor
    participant Router as Model router
    participant Tools as Tool executor
    participant Store as Session store

    User->>Entry: Submit request
    Entry->>Exec: Prepare (Skill match) and start with origin and session
    Exec->>Store: Load history and configuration
    Exec->>Router: Send prompt and available tools
    Router-->>Exec: Model response
    alt Tool call
        Exec->>Tools: Validate and execute
        Tools-->>Exec: Result
        Exec->>Router: Continue
    else Final response
        Exec->>Store: Append history, logs, and usage
        Exec-->>Entry: Publish result
        Entry-->>User: Render text or deliver file
    end
```

## Security Boundaries

**Network access**

- Listens only on `127.0.0.1` and `[::1]` by default; LAN access is compiled only into binaries with the build tag `lan`
- With LAN access on, devices on the same subnet use the API and management endpoints without a password; confirmations that need the system password ask for it every time, never reuse the `sudo` cache, and lock for 15 minutes after 3 failures in a row. Limit sources with `lan_allowlist`
- `hostOnly` stops DNS rebinding; the `Origin` of write requests must be loopback or a LAN subnet IP, and `/v1/send` accepts JSON only
- `GET /v1/file` always refuses denied and sensitive paths. `GET /v1/file/open` accepts loopback only; a sensitive path or `reveal=true` opens the containing folder instead
- `/v1/file/open` and the two OAuth login streams accept `Sec-Fetch-Site` only as `same-origin`, `none` or absent, so a web page cannot trigger them with `<img src>`
- `http_request` refuses loopback and private addresses (including `100.64.0.0/10`) on connect and on every redirect; `net_white_list` is exempt

**Paths**

- No read or write: the built-in `configs/jsons/denied_path.json` (Agenvoy history and channel authorization, browsers, mail, password managers, other CLI credentials) and the user's `denied_path`
- Read-only: `~/.config/agenvoy` and the running `agen`; only `~/.config/agenvoy/download` is writable. `write_skill`, `write_tool` and `write_hook` write in-process and are not affected. This keeps an agent from loosening its own gates
- Sensitive paths (inside `$HOME`) need confirmation; reads and writes outside `$HOME` also need the system password. System and package locations and `readable_path` can be read without confirmation
- Approval covers only that session and that path; path rules apply before other `config.json` settings and still hold when the file is corrupt

**Trust levels**

| Mode | Behaviour |
| --- | --- |
| `⏸ safe` | Writes, commands and non-read-only tools ask first |
| `⏵⏵ auto`, **Yes, allow this turn** | Runs directly; targets outside the work directory, sensitive paths and irreversible commands pass only when the decision model is confident they are low impact, otherwise it asks. Outside `$HOME`, `sudo` and `sandbox: false` still need the password |
| `⚠ trust`, trusted Skill / schedule | Everything passes and paths are granted, without calling the decision model; only `sudo` needs the password |

- auto applies only when the work directory is a non-sensitive subdirectory of `$HOME`, except `~/.config/agenvoy`
- The mode is written to pending entries and background jobs and kept on resume and follow-up; subagents inherit it and are not limited to the work directory
- The only trust list is `~/.config/agenvoy/trust_skill`; schedules are recorded as `scheduler/<name>`
- Denied paths and denied commands are refused at every level

**Sandbox**

- `run_command`, script tools and hooks all run in the OS sandbox (macOS `sandbox-exec`, Linux `bwrap`); when it cannot start, the call is refused with `[Unavailable] sandbox:` and never runs unsandboxed
- `run_command` has no network by default; script tools and hooks do, and Hook network can turn it off for hooks
- Only `$HOME` is writable; declare anything else with `write_paths`, which needs the system password
- `sudo` runs as argv `['sudo', ...]`; sudo options are not accepted, and it cannot go inside `sh -c`

**API runs**: `app.Send` skips confirmation when the request carries `enable_edit`, there is no web confirmation listener, or `agen -p` calls it.

- Read-only unless editing is enabled; `ask_user`, `store_secret` and background tools are not offered; each request clears earlier path grants
- Always sandboxed, except with `agen -p --skip-sandbox` or `mode: 2` (trust)
- Accepted risk: any program that can reach loopback, including sandboxed programs with network access, can send `mode: 2`

**Data**

- Overwriting an existing file requires having read it in the same run, with its modification time unchanged
- Secrets in tool output, streamed progress and background reports are masked by `configs/jsons/secret_patterns.json` before reaching the model, logs and history; writes and commands whose arguments contain a masked value are refused
- Credentials live in the keychain; when Linux `secret-tool` fails they go to `~/.config/agenvoy/.secrets` with mode 0600, and the environment variable of the same name is read last
- The TUI strips control characters before display, so external text cannot issue terminal commands

## Persistence Layout

```mermaid
flowchart LR
    Config[~/.config/agenvoy/config.json] --> Runtime[Runtime settings]
    Config --> Sessions[Session directories]
    Sessions --> History[history.json]
    Sessions --> Summary[summary.json]
    Sessions --> Pending[Pending tasks]
    SQLite[~/.config/agenvoy/.store/history.db] --> Search[History search]
    SQLite --> SessionConfig[Session config]
    SQLite --> Usage[Token usage + tool call ids]
    SQLite --> ActionHistory[Action + file history]
    Torii0[~/.config/agenvoy/.store/db_0] --> ToolCache[Tool cache, provider quota, 15-min model lists, lastModel continuation]
    Torii1[~/.config/agenvoy/.store/db_1] --> SessionMemory[Session conversation vectors]
    Torii2[~/.config/agenvoy/.store/db_2] --> ErrorMemory[Error memory]
    Torii3[~/.config/agenvoy/.store/db_3] --> Online[In-flight task markers]
    Tools[~/.config/agenvoy/tools] --> Registry[Tool registry]
    Skills[~/.config/agenvoy/skills] --> Scanner[Skill scanner]
    SystemSkills[skills/.system] -->|make app| Scanner
    DesignSkills[skills/.system_design] -->|/skill| Scanner
    Hooks[~/.config/agenvoy/hooks] --> HookRun[exec/hook]
    MCP[~/.config/agenvoy/mcp.json] --> MCPClient[MCP clients]
    Schedules[crons.json / tasks.json] --> Scheduler[Scheduler]
    Auth[.telegram / .discord] --> Channels[Authorized chats]
    Allow[trust_skill / allow_tool] --> Confirm[No-confirmation rules]
```

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
