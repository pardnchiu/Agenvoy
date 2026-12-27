# Agenvoy architecture: the Go AI agent runtime and MCP server

Last updated: 2026-12-28

> Back to [README](../README.md)

## Overview

Agenvoy is a local Go agent runtime. One execution engine powers the interactive TUI, browser dashboard, Telegram and Discord; the stdin MCP server is a separate, narrower surface that exposes only generated and extension tools. The engine routes each request to a configured model, runs Skills and sandboxed tools, persists session history, schedules, and usage locally, and can create tools when a capability is missing.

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

The `agen` binary opens the TUI by default. The local daemon serves the browser dashboard at `http://127.0.0.1:17989` (it also listens on `[::1]:17989`); Telegram and Discord connect outward from that daemon, so no inbound port or public host is required. When stdin is not a terminal, `agen` serves its generated and extension tools through newline-delimited JSON-RPC MCP instead of opening the TUI. `agen -p <prompt>` runs one request in its own process rather than over HTTP: it opens the local stores, starts the daemon when needed, and calls `app.Send` (the function behind the `/v1/send` handler) in a new `temp-` session with `-m/--model`, `-r/--reasoning`, `--stream`, `--work-dir`, `--allow-edit` and `--skip-sandbox`, then prints the reply, with model, tool and thinking lines on stderr when streaming. The daemon runs every other agent. The TUI is its client: runs, steer, cancels, confirmation and `ask_user` answers, `/pending` resumes and `/mcp` status, reconnect and tool listing go over the Unix socket `~/.config/agenvoy/daemon.sock` (mode 0600, newline-delimited JSON), and the TUI renders the events streamed back. A TUI run is tied to its connection: closing the TUI stops it and keeps it resumable from `/pending`. When the daemon is unreachable the TUI still opens, the status line shows `Connecting` while it retries every 5 seconds, and input that needs the daemon is held until it connects. When the TUI starts and the daemon is not running, it launches the daemon automatically with `--daemon`. When `config.json` cannot be loaded at TUI start, it asks whether to reset: `y` renames the file to `config.json.corrupt` and rebuilds the initial config, any other answer exits.

Every session-backed surface — TUI, dashboard `/send`, pending resume, Telegram, and Discord — enters execution through the same two steps: `exec.Prepare` rescans Skills, excludes TUI-only tools and Skills outside the TUI, and resolves a leading `/<skill_name>`; `exec.Run` then looks up a Skill passed by name, records the input, resolves the model through `exec/model.Route`, builds the session, and runs the agent; subagents and schedules call `exec.Run` directly with `isSub=true`, skipping `Prepare`. Entry points only handle their own transport, authorization, and rendering. Telegram and Discord share one reply pipeline for status updates, chunking, footers, error notices, and attachments. The TUI and the daemon both watch `config.json` and reload the model registry when it changes (the daemon also reconnects the chat bots), and the TUI subscribes to the daemon log so Telegram and Discord verification codes appear in the TUI notice box, which collects every log, warning and error line (last 4 shown, 32 kept, `Tab` scrolls up, `Esc` clears).

With an empty input box, `Shift+F` toggles fast mode for the current process only; the executor, dispatcher and summary calls pass the mode to `go-llm-router`.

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

The runtime matches a request to a Skill when applicable, then selects the configured primary model and fallbacks. A leading `/<skill_name>` is the only inline syntax, and the matched Skill's description is passed to model selection as a routing hint; delegating to a named session goes through the `invoke_subagent` tool with a `self_id`. A model named explicitly by the caller (for example the `model` field of `/send`) is used as-is for that request and fails when it is not registered; `auto` goes to the dispatcher, and an omitted model falls back to the session-bound model, or the dispatcher when the session is `auto` or its model no longer exists. A request never writes its model or reasoning back to the session. Completion events carry the reasoning level actually used, shown as `model/reasoning` and recorded as `reasoning=` on the `action.log` `done` line. They carry no provider quota: the TUI and web chat fetch the remaining quota for the model that answered after the event arrives, without blocking it — a percentage for `claude-code` (read from `claude -p /usage`, never the API), `agy` (read from `agy -p /usage`, split into Gemini and other-model groups), `codex`, `grok`, and `copilot`, a balance for `openrouter` and `deepseek`. The TUI shows it at the right of the status line, the web chat as a badge on the reply; Telegram and Discord footers show none. Dispatcher, summary, image generation, speech-to-text (STT), and text-to-speech (TTS) are separate optional roles. Registered models keep a user-defined priority order that decides fallback, walked downward when the selected model fails or its stream stalls, skipping `pass`-tier models and models on the failed model's provider; each candidate first passes a 10-second health check, for at most 4 rounds, and a session pinned to a model does not fall back. Each model can carry a tier (`S` `A` `B` `C` `pass`) in `model_tag`; without one, the tier is inferred from the model name (for example opus→S, haiku→B, `-mini`→C), and only unrecognized names default to A. The dispatcher orders tiers by the kind of work, and inside a tier it puts the subscription providers `claude-code` and then `codex` first; when one model is registered under several providers, `config.OrderByRank` finally reorders them as `claude-code`, then `codex` / `grok` / `agy`, then `copilot`, then the direct API, then `openrouter` (a named or continued model stays first). Work kinds marked long-context — currently `research` — reverse that one step and push `copilot` behind the others at the same tier, because the provider resells a smaller context window for the same model. With a decision model set (`decision_model`, a TypeSafe or OpenRouter decision model), the decision model runs alongside the dispatcher model and the first valid answer wins. It classifies the request as `code`, `chat`, `fetch`, `research` or `work`, flags an explicitly named model, and asks whether the request continues the last one so the session's previous model and reasoning can be kept for cache reuse (the previous model is stored as `lastModel:<session>` in ToriiDB db_0 and kept for 5, 30 or 60 minutes depending on the provider); code then ranks models by the tier order for that work type (`research` S first, `work` A first), and a failed call, or no answer within 3 seconds, leaves the dispatcher model's answer. Whichever selector runs answers with a kind of work, which also sets the reasoning level (`xhigh`, `none`, `low`, `high`, `medium`); that level is used only when the session reasoning is `auto`, including sessions pinned to a model, and a level passed with the request still wins. Every subagent leg must name its `model` and may add `reasoning` (default `auto`). A named model is used directly, overriding the model the `self_id` session is pinned to; `auto` uses the session's pinned model instead, and only when the session is also `auto` does the normal dispatcher run. A reasoning of `auto` follows the session setting, and if that is still `auto` the model selector decides. The `subagent_dispatch` topic of `read_guides` gives the parent model each work kind's tier order stepped down one level as a whole (for example `code` as A > B > C > S and `work` as B > A > C > S) for reference; the code does not enforce it. Local OpenAI-compatible endpoints are registered as `<name>@<model>`; custom endpoint URLs are kept under `compats` in `config.json`, while the Ollama and llama.cpp defaults that `/model add` detects on their usual ports are built in. History is compacted once it reaches 80% of the model's input window. Window sizes come from `llm-io.agenvoy.com`, refreshed at most hourly before a run and keyed by vendor and model (`nvidia` and `openrouter` models resolve through the vendor inside the model name); `copilot@` models additionally warm a Copilot-specific model-limit cache from the GitHub Copilot models API asynchronously, refreshing at most every 24 hours, and use each chat model's reported `max_context_window_tokens` when available. Unknown Copilot models fall back to the general 128K window; other unlisted models also use 128K. The TUI reports current context tokens against the resolved input window, while compaction begins at 80% of that window. During prompt assembly it injects three layers of `official_guides/`: `_base.md` for every model, then `_vendor_<vendor>.md` when the model name contains that vendor (for example `_vendor_claude.md`, extracted from Anthropic's cross-model guide), then the model guide whose file name the model name contains (longest match wins). `_base_unlisted.md` replaces the last two when neither a model nor a vendor guide matches. Claude keys compare with `.` and `-` normalised to each other, so `claude-opus-5.5.md` matches both `claude-opus-5.5` and Anthropic's own `claude-opus-5-5`. The three layers are merged rather than concatenated: every `## Section` appears once, with the later layers' bullets appended under it and verbatim duplicates dropped. The lowest-cost recommended setup is GitHub Copilot ($10/mo); `gemma4:31b` on `ollama-cloud` is no longer recommended as a free start, since Ollama Cloud's Free plan became pay-as-you-go on 2026-11-09.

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

`internal/agents/exec` is split into sub-packages by responsibility; the main loop only assembles the prompt, sends it to the model and dispatches tools:

- **`exec/model`**: `Route` decides between the explicit model, the session model or a selector (`selectWithLLM` / `selectWithDecision`, raced when the decision dispatcher is on; the selection prompt from `config.SelectionPrompt` puts X-capable `grok` / `xai` models first for requests about X and `agy` models first for requests that need a web search) and builds the fallback list; `Next` picks the next candidate on failure and health-checks it with `CheckAlive` (compat endpoints hit `/models`, other providers go through a probe or health endpoint).
- **`exec/subagent`**: `Exec` creates or reattaches the child session (a `temp-` session reads no history), inherits the parent's work directory, allow-all (not limited to the work directory) and `DeliverTo`, excludes file-writing tools and tools with persistent side effects, then runs it through `exec.Run(..., isSub=true)`, at most `min(MAX_CONCURRENT_TOOLS, MAX_CONCURRENT_SUBAGENTS)` in parallel (half the CPU cores, at least 3); when a question is raised, `waitResume` waits for the answer.
- **`exec/hook`**: `Load` collects `<state>.py` / `<state>.js` from `~/.config/agenvoy/hooks` only (`.py` over `.js`; the work directory is never read) once per `exec.Run`; `Run` feeds the state's JSON on stdin through `go_pkg_sandbox.Wrap` with `HOOK_TIMEOUT` and parses the last stdout line `{success, debug, error}`. Only `success: 0` or a non-empty `error` counts as a block; a script that fails, times out, cannot be sandboxed or prints unparsable stdout is skipped and reported as a hook log, and the task continues. `before_user_send` (or `after_ask_user` on resume) cancels the task, `before_tool_call` fails only that call, `after_tool_call` steers the model off that tool, `after_tool_error` and `after_ask_user` stop the task through `StopError`, and `after_task_done` / `after_task_cancel` only notify; a passing hook's `debug` is emitted as `EventHookLog` for the TUI, Web chat and session log
- **`exec/chatbot`**: verification codes for new chats are written to the daemon log and also forwarded to the admin chat set in `config.json` (`tg@<id>` / `dc@<id>`, which must already be authorized).
- **`exec/summary` and `exec.Reset`**: the daemon builds a rolling summary every 15 minutes, preferring the summary model and falling back to the main model while it is cooling down or the content is too large; with a decision model set, noise exchanges and outdated `key_decisions` / `past_discussions` are dropped before the merge; `Reset(withSummary)` rebuilds the summary first and aborts if it cannot, so no context is lost.
- **`exec/compact`**: past the first turn, once the previous turn's input tokens reach 80% of the window, old history is extracted first and then tool history is compacted; a context-too-long error goes through `TrimRatio`, which first lets the decision model drop tool steps the request no longer needs (keeping the latest step and `write_todo`) and then trims oldest-first with `TrimFallback`, and a model switch tries `RawToolFallback` before clearing tool history.
- **Turn context and steer**: the work directory, `run_tool` tool list (MCP tools grouped by server prefix), Skill list, rolling summary, background tasks the same task still has running and `CLAUDE.md` / `AGENTS.md` (when guides are on) are injected every turn as one user message placed before the user input (templates in `configs/prompts/system_prompt/inject/`), so the system prompt stays stable; with a decision model set, the Skill list keeps only Skills relevant to the request, the rolling summary keeps only the `key_decisions` / `past_discussions` / `current_discussion` entries relevant to it (all entries are kept when no decision model is set or the check fails, and the summary is left out when none are relevant), and a tool-gap line points to the tool-building guide when no available tool covers it; steer sent during a run is queued over IPC and injected the next turn through `inject/steer.md`, and is cleared on session reset.
- **Background jobs**: `invoke_subagent` / `run_command` `background: true` legs started in the same turn form one job in `sessions/<id>/background/`, carrying `objective` and `next`; the starting task never stays pending for them. While its pending entry exists, the exec loop takes finished reports each turn (`TakeBackgroundReport`) or `LoadResumeMessage` carries them on resume; once it has ended, `SettleBackground` waits for the whole job, marks it as settling, appends follow-up output to leg logs, runs it as a new task with `objective`, `next`, the reports and the starting task id, and cleans up log files once follow-up completes. The TUI cancels a single leg over the `background_cancel` IPC frame.
- **`agents/decision`**: `Ready` and `Request` resolve the configured decision model and prepare the request text, `Decide` makes one call with a 3-second timeout, `Batch` splits large inputs by size and question count, and `Confident` accepts an answer at 0.7 or above; every caller keeps its previous behaviour when no decision model is set or a call fails. `Unrelated` asks whether a piece of content bears on the request, and `Withhold` adds a 16,384-character floor and withholds a given task at most once per session; `fetch_page`, `read_files` (files under 16,384 characters; longer files are judged block by block) and `read_history(target=chat, mode=read)` use them so content unrelated to the request never reaches the main model. The recommended model is `typesafe@jev-latest` (TypeSafe's Jev).
- **Repeat guard, adaptive temperature, small-model prompt and retries**: identical tool calls return a conflict error instead of cached output and increment repeat counters (`repeatLimit = 5` breaks the loop); near-repeat `run_command` calls are intercepted via normalized token Jaccard similarity (`>= 0.75`) and referenced file-content digests. Sampling temperature escalates across repeated turns (with separate thresholds for `< 100B` models detected by `isSmallModel`), and models under 100B receive the concise `system_prompt_small.md` template. Dropped connections (`ECONNRESET`, `EPIPE`, `io.ErrUnexpectedEOF`) retry the same model through the timeout retry path; in-turn `ReasoningContent` is preserved for providers that require it and stripped before indexing into `DBSessionHist`.
- **Error messages**: every error is built through `New` / `Wrap` / `Trace` in `internal/utils/msg` in the form `[Label] target: reason`; labels are limited to `Invalid`, `Not found`, `Denied`, `Conflict`, `Limit`, `Unavailable`, `Timeout`, `Upstream`, `Canceled`, `Internal`, and wrapping layers keep the innermost label so agents and logs can tell the category directly.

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

Built-in tools, generated script tools, installed extensions, and MCP tools share one registry. Every tool is sorted by name; the tool payload carries full schemas only for `find_tools`, `run_tool`, `run_command`, `read_guides`, `write_todo`, `ask_user`, `read_files` and `write_file`, while the other tools are listed by name in the TurnContext injected every turn, their schemas are delivered as tool output by `find_tools(mode=search)` rather than written back into the tool payload, and they are called through `run_tool(name, args)`, so the serialized tool block stays byte-identical for the whole session and the prompt cache survives. The `claude-code` and `agy` providers get no `run_tool`; they receive every tool name plus the full schemas of the same preloaded tools (`configs.PRELOAD_TOOLS`), call those directly, and call any other tool by name once `find_tools` has returned its schema; `find_tools` never returns a preloaded tool. Before execution, the executor checks denied and sensitive paths, command policy, confirmation requirements, argument validation, shell AST validation for `run_command`, and the OS sandbox. Commands run with networking denied; a call that has to reach a host sets `network: true`, which raises a confirmation and skips the read-only allowlist; with Command network turned off (`command_network_disabled`, `/config` → Command network, on by default) `network: true` is refused before confirmation, and a `network: false` failure whose output matches `configs/jsons/network_error.json` is reported as caused by that switch; argv `['sudo', ...]` and `sandbox: false` run outside the sandbox after a system-password confirmation, and `rm` moves files to the trash instead. Tool confirmation is decided in order: reads of sensitive paths always confirm, an allow-all for the current run skips confirmation, `restore_file(mode=restore)` and destructive modes (`mode=remove`) always confirm, `open_file` on a URL always confirms, read-only tools and read-only commands skip it (`write_skill`, `write_tool` and `write_hook` are not exempt), and finally the user's allow-list is checked (`~/.config/agenvoy/allow_tool` only, never the work directory, with entries written as `name` or `name(argGlob)`; the TUI `/tool` command and the dashboard's Feature → Tools tab toggle script tools in it, except those that set `always_allow` in their `tool.json`). A normal tool confirmation asks whether to allow that specific tool call. Restricted paths, `sudo` commands and `sandbox: false` commands additionally require system verification where the channel supports it, in every permission mode. A `run_command` prompt (foreground or background) carries a one-sentence explanation from the dispatcher model, produced by one call without session history; read-only `run_command` calls skip the prompt and run concurrently. Declining offers three exits: skip the call (with an optional reason for the agent), abort the task and keep its pending entry, or cancel it and delete the entry. Denied paths and configured denied commands are hard rejected; commands outside the denylist are not an allowlist failure, though they can still enter the normal confirmation flow.

File tools resolve paths through a shared boundary check. `find_files` supports directory listing, filename globbing, and regex content search. Glob results are ordered most recently modified first. Search is paged: `output=files` returns each matching path with its match count and the row numbers of its first five matches, so a precise query can go straight to `read_files`; `output=content` returns the matching lines with optional `context_lines`; `multiline` matches the regex against whole files so `.` crosses newlines while `^` and `$` still anchor lines. Serialized results are capped at 128 KiB. `read_files` handles text and supported document, image, and audio/video formats in batches, with text reads paged at 2048 lines by default. `write_file` writes and patches files and, with `mode=remove`, moves one file aside; `restore_file` lists recorded versions or diffs the newest against disk (`mode=list|read`), and puts back a recorded version or every file a task touched (`mode=restore`); removal and restore always raise a confirmation. For plain-text files, `lines` reads `context_lines` lines (64 by default) on both sides of given rows, merges overlapping windows, and marks skipped text with a `...` line; one path may appear several times in a call and its results are joined in order. With a decision model set, a file under 16,384 characters is judged whole and withheld when unrelated, a longer one is filtered block by block with each unrelated run replaced by a row-range marker, and `full: true` skips the filter; `write_file` refuses content that still carries a marker, so a rewrite never drops rows the agent did not see. `write_file` provides write, patch and remove modes, selected by the required `mode`. Writing or patching an existing file requires that `read_files` recorded its modification time earlier in the same run and that the on-disk modification time is still unchanged; successful writes refresh that mark, so consecutive patches need no re-read. When a patch anchor does not match exactly, it is retried with curly quotes treated as straight ones, and the replacement keeps the file's curly-quote style. File changes are recorded in SQLite history where available; a failed history record does not undo a completed filesystem write and is reported to the caller. Long-form deliverables go through `write_result` (HTML when the content starts with `<!DOCTYPE html>` or `<html>`, Markdown otherwise), which writes to the configured output directory (`output_dir`; `~/Downloads` by default, or `~/.config/agenvoy/download` when that folder does not exist) rather than the work directory; HTML is first validated for the QuickUI mount, inline script syntax and template bindings (including `{{ }}` and `:if` expressions that QuickUI does not evaluate), and on any failure it is not written and the list of problems is returned. Other files made for the user land there too unless the request names a location. `run_command` waits for the process to exit, so commands that start a file watcher (`--watch`, `chokidar`, or a package script that runs one, followed through `sh -c` and `package.json`) are refused before they run; those, and anything long, run with `background: true`, which returns a task id at once and resumes the task with the output. It always watches the output: a line hitting an error keyword (`keywords`, with a built-in default list) resumes the task with the last output while the command keeps running, and with a decision model set, benign hits and repeats of the last report are dropped first. Live output goes to `sessions/<id>/background/<task>.log` until the command ends. Long subagent legs go through `invoke_subagent` with `background: true` the same way; both are offered only to TUI requests and never in auto mode. With a decision model set, `search_web` drops results unrelated to the request and `fetch_page` strips page chrome from markdown before caching and, at delivery (fresh or cached), judges a short page whole and filters a long one block by block, withholding the page when nothing bears on the request. If live data needs a tool that does not exist, the agent first looks for a keyless public API through `read_public_apis` and calls it with `http_request`; it builds, tests and keeps a script tool only when no API fits or a user-supplied API needs a key. Web Search and file search provide live or local data directly; RAG has no built-in tool and comes from an external MCP server.

Skills are scanned in a fixed order and the first Skill with a given name wins (nothing is read from the work directory): `~/.config/agenvoy/skills/.system`, `~/.config/agenvoy/skills/.system_design`, `~/.config/agenvoy/skills`, then `~/.claude`, `~/.codex`, `~/.opencode`, `~/.copilot`, and `~/.agents` skills; `skill_source_disabled` in `config.json` disables individual sources. Other dot-folders inside a scanned directory are skipped. `.system` is rebuilt from `extensions/skills` on every `make app` or `make dev`. `.system_design` holds the official Skills that the TUI `/skill` command clones from `github.com/agenvoy/skill-<name>` (checked) or deletes (unchecked), so a rebuild never removes them. Skills in both folders report their source as `system`, and the dashboard cannot delete them. Inside the agent, `~/.config/agenvoy/skills` is written only through `write_skill` (write, patch, remove, or copy of a whole skill directory with its binary files); a write that touches a trusted skill drops it from `trust_skill` and tells the user to trust it again in `/skill`. Activating a Skill by `/<name>` adds a synthetic `run_skill` call whose tool result carries the execution rules and the resolved SKILL.md. The system prompt stays the same with or without a Skill, so switching between a Skill run and plain chat keeps the prompt cache. Compaction and a model switch clear tool history, so the Skill content goes with it; the todo list carries the remaining steps.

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

Skills, script tools and hooks are built through the same loop. The agent reads the matching guide (`skill_generate`, `tool_generate`, `hook_generate`) and writes with `write_skill`, `write_tool` or `write_hook`. Every write or patch, and `write_skill(mode=copy)`, runs the format check in-process right after writing (`skill.Validate` on `SKILL.md`, `toolAdapter.Validate` on the tool directory, `hook.Validate` on the hook script, which also runs a syntax check in the sandbox) and appends `valid: <path>` or `invalid: <path>` with every issue to the result. There is no separate validate mode: the agent patches until valid without asking the user. Skill files other than `SKILL.md` are not checked. The code then runs once: skill scripts through `run_command`, tools and hooks through `test_script`.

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

Every request belongs to a session. The session ID prefix marks its origin: `cli-`, `chat-`, `tg-`, `dc-`, or `temp-`. Session configuration, token usage (for `claude` and `claude-code`, input includes cache writes, matching how other providers report uncached input), action history and file history are stored in SQLite (`history.db`); session directories keep messages, summaries, `action.log`, and pending questions. Active tasks publish short-lived `action:<session>:<task>` markers in ToriiDB and refresh them while running, so pending lists expose only tasks that can actually be resumed. Pending requests have two routing keys: `Origin` selects the listener (CLI/TUI, web, Telegram, or Discord), while `DeliverTo` selects the session window that receives the prompt and result. A TUI connection only takes prompts raised by runs it started, matched by the window hash its runs carry, so several open TUIs never see each other's prompts; runs from other origins (a schedule on a `cli-` session, for example) have no listener and follow the timeout-to-pending path. A subagent runs in its own session but inherits the parent origin and delivers confirmations and `ask_user` prompts back to the parent session. An `ask_user` raised from the TUI is asked inline and the run stays alive; from every other origin the run stops and its state is written to a pending entry, with tool arguments capped at 4 KiB and results at 32 KiB (keeping the first 3/4 and the last 1/4), that a later answer resumes. Tasks are registered before they compete for a per-session concurrency slot, so queued work remains visible and cancellable. A user cancel (TUI cancel or `ctrl+c`, **Abort task**, the cancel API) discards the task's pending entry; a pause or any other interruption stops the run but keeps the entry resumable. The scheduler runs recurring or one-shot scheduler Skills directly as top-level tasks through `app.RunSkill` / `exec.Stream` (with `AllowAll` and management/TUI-only tools excluded, so they can dispatch `invoke_subagent` without subagent restrictions or the 30-minute timeout).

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

The daemon loads runtime settings, initializes ToriiDB, clears stale in-flight markers, and opens the SQLite history database and usage table, in that order. It then sets the STT transcriber and registers the chat tools (the other built-in tools, image and audio generation included, register at package init in every process), syncs web assets (each download must match its `sha384` in `page/vendor.json`, or the sync stops without writing it), checks the sandbox, and registers subagents and the Skill scanner, while MCP servers connect asynchronously in the background. Next it starts the scheduler and two system crons (a summary every 15 minutes, session cleanup every 30 minutes), the config and session watchers, and Telegram / Discord. Finally it registers the web confirmation listener, opens the IPC socket, and starts the HTTP API (10-second read-header timeout). Its dashboard is embedded in the binary and served from `/`; during development `AGENVOY_PAGE_DIR` makes it read from disk instead. Dashboard text comes from `GET /v1/i18n`, which picks one of the 16 dictionaries in `configs/jsons/locale/i18n` by `reply_lang` (`auto` follows the browser language; missing keys fall back to English). The HTTP API listens on `127.0.0.1` and `[::1]`; when LAN access is on (`lan_access_enabled`, `/config` → LAN access, off by default), `app.SyncLANListeners` also listens on port 17989 of every private or IPv4 link-local interface address, switched on and off live by a config watcher. With `lan_allowlist` set, `lanAllowed` runs before every route and refuses any non-loopback peer outside the list. Every route then passes `hostOnly`, which accepts only a `Host` of `localhost`, `127.0.0.1`, `::1` or, with LAN access on, an IP literal inside those interfaces' subnets; on top of that, `localhostOnly()` (loopback peers, plus those subnets with LAN access on) guards session management, model routing / tiers / priority, providers and credentials, MCP configuration, roles (`/v1/roles`, `/v1/role/*name`, `/v1/role`), script tools (`/v1/tools`, `/v1/tool/*name`, `/v1/tool/allow`), Skills, hooks, schedules, allowlists, runtime configuration, files, usage, channels, voice, error memory, the daemon log and system update. Agent execution (`/v1/send`), confirmation, cancellation, pending tasks, the session list, the model list (`/v1/models`), version, `/v1/i18n`, the SSE log, `/v1/mcp/tools` and the dashboard's static assets are left unguarded. The dashboard's System tab has a Security section for Command network, Hook network, LAN access and the LAN allowlist (`/v1/config/security`) and a third-party extension section for Computer use and App decompiler (`/v1/config/computer_use`, `/v1/config/ghidra`), and compares the running version with the latest GitHub release and can open a terminal running `agen update` (Terminal.app on macOS, `cmd.exe` into the WSL distro, or a Linux terminal emulator). Telegram and Discord require only their bot tokens because the daemon initiates the connection. Since **v0.34.4**, the default voice-input-to-voice-output loop is paused for those channels; STT/TTS tools can still generate audio files and send them through either channel.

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

Agenvoy connects to external MCP servers over stdio or streamable HTTP through the official `go-sdk` client, refreshes their tools when their catalog changes, adds their server instructions to the agent system prompt, and can complete OAuth sign-in while storing the token and client id in the keychain. Preset connectors (12 hosted services such as GitHub, Notion, Linear and Stripe; `configs/jsons/mcp_connectors.json`) add a hosted server with one OAuth login, through a bundled OAuth client for GitHub and a client ID metadata document for the others, and the agent can add, patch, remove or reconnect servers itself through `write_mcp`. Computer use registers CuaDriver as the stdio server `cua-driver` (`<absolute path> mcp`), installing the pinned, SHA-256-checked release first when the binary is missing; on Linux it starts with `--legacy-mcp` and Wayland support, and `mcp/linux_desktop.go` sets up window capture for KDE and GNOME 45–49; the agent drives it in the background and takes the foreground only after background input fails, per the `computer_use` guide. App decompiler (`runtime/ghidra`) is the other optional extension: it installs Ghidra through Homebrew when needed (on Linux, Homebrew itself too) and writes the embedded script tool `ghidra_analyze` to `~/.config/agenvoy/tools/.system`, which the daemon rewrites at startup while `ghidra_enabled` is on. `runtime/extension` switches both by name for the TUI (over IPC) and the dashboard; each install runs as a background job in the daemon and reports its step, latest output and elapsed time through `runtime/install`. In the other direction, running `agen` with non-terminal stdin serves an MCP server to Claude Code, Codex, OpenCode, and other MCP-compatible clients. It does not share the agent's tool registry or run the agent: it exposes only `script_*` and `ext_*` tools plus `tool_generate_guide`, `read_public_apis`, `list_tools`, `write_tool`, `test_script` and `store_secret`, so a client can find a public API, or build and call generated tools.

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

- The dashboard and HTTP API listen on `127.0.0.1` and `[::1]` only unless LAN access is compiled in (`make app ENABLE_LAN=1`, build tag `lan`) and turned on, every route checks the `Host` header (`hostOnly`) so a DNS-rebinding page cannot reach it through its own domain, and management routes additionally pass the `localhostOnly()` guard; the host is not exposed for normal browser or chatbot use. With LAN access on, devices in the private subnets reach the API and management routes without a password, while restricted approvals (system password) are still accepted only from loopback. Setting `lan_allowlist` narrows this to the listed IPs and CIDR ranges on every route.
- Telegram and Discord use outbound connections from the local daemon and need only a bot token.
- Denied paths and denied commands are hard rejected; `configs/jsons/denied_path.json` (`.store`, `.telegram` and `.discord` under `~/.config/agenvoy`, browser profiles, mail and password stores, other CLIs' credentials) is always merged into `denied_path`. The rest of `~/.config/agenvoy` is read-only: it can be read but not written, moved or removed, by `boundary.ResolveWrite` and inside the sandbox alike (macOS `deny file-write*`, Linux read-only binds), and so is the running `agen` executable, so a sandboxed command cannot swap the binary the next launch runs outside the sandbox; the deepest rule wins, so the built-in `configs/jsons/writable_path.json` (`~/.config/agenvoy/download`) stays writable, and neither list can be extended from `config.json`. These path rules load before the rest of `config.json`, so they hold even when that file is corrupt; on Linux, denied entries that are missing or are symlinks are left out of the `bwrap` binds. The agent therefore cannot loosen its own gates; Agenvoy's own writes (`write_skill`, `write_tool`, `write_hook`, configuration) run in-process outside the sandbox and the boundary. Sensitive paths inside `$HOME` require confirmation; file-tool reads and writes outside `$HOME` (`read_files`, `find_files`, `write_file`, `restore_file`, `open_file`), `sudo` and `sandbox: false` also require the system password; approval is scoped to the session and requested path or binary. `read_files` and `find_files` read the system and package locations on go-pkg's readable list and `readable_path` entries without a prompt.
- Hook scripts run in the same OS sandbox as `run_command` with a 30-second limit; network is allowed unless Hook network is turned off (`hook_network_disabled`, `/config` → Hook network, on by default), and a failure matching `network_error.json` then points to that switch.
- Confirmation follows three trust levels, decided per call in `toolCall`:
  - `⏸ safe` asks before every write, command and non-read-only tool.
  - `⏵⏵ auto` (only while the working directory is a non-sensitive subdirectory of `$HOME` outside `~/.config/agenvoy`, `filesystem.WorkDirAllowsAll`, which also picks the TUI's starting mode) and **Yes, allow this turn** (`allowTurn`, any working directory, persisted in the pending entry) run every tool. Three cases go to the decision model first (`unsafeByDecision`): write and command targets inside `$HOME` but outside the working directory (`boundary.OutsideWorkDir`), writes and commands touching a sensitive path, and irreversible commands (`isIrreversibleCommand`, aligned with Claude Code auto mode's default blocks and never skipped by an allow rule). A confident low-impact answer runs the call and grants its paths (`boundary.Grant`); anything else, including no decision model or a failed call, asks. Paths outside `$HOME`, `sudo` and `sandbox: false` still need the password.
  - `⚠ trust` mode (TUI `Shift+Tab`, the Web UI mode tag or `/v1/send` `mode: 2`, carried as `ExecuteMeta.Trust` and never written to pending entries or background jobs) and a trusted skill or schedule (`~/.config/agenvoy/trust_skill` only, with schedules keyed as `scheduler/<name>`, never the work directory; a legacy `allow_skill` file is renamed on first read; only when the request runs that skill or schedule) mark the run with `TrustCtxKey`. Every read and write passes and its paths are granted, including paths outside `$HOME`, sensitive paths and irreversible commands, with no decision-model call. `sandbox: false` runs too; only `sudo` (from `RestrictedRunCommand`) still asks for the password. Subagents inherit the context value.
  - Subagents are not limited to the working directory; denied paths and commands are refused in every level.
- Writes and patches to an existing file through `write_file` must follow a successful `read_files` of it in the same run, and fail if the file modification time changed afterward. New files do not require a prior read. This freshness check supplements path-boundary and permission checks; it does not replace them.
- Command execution goes through shell AST validation and is sandboxed (`sandbox-exec` on macOS and `bwrap` on Linux), with networking denied; it is opened only when the call sets `network: true`, which requires confirmation outside auto mode and is refused outright while Command network is off. A command that writes outside `$HOME` declares those paths through `write_paths` on that call; one that needs root uses argv `['sudo', ...]` (no sudo flags; never inside `sh -c`) and runs as `sudo -n` outside the sandbox, with cancellation relayed to it as SIGTERM through `sudo`; both are approved with the system password. A sandbox block with no path to grant returns a hint to re-run with `sandbox: false`. The script-tool sandbox keeps networking on and writes under `$HOME`. When the sandbox cannot start — `bwrap` is missing, or AppArmor blocks it, as on Ubuntu 24.04 — commands and script tools are refused with `[Unavailable] sandbox:` and the reason instead of running without it.
- The TUI removes control characters from events, confirmations, history and logs before drawing them (`tui/clean_text.go`), so external text cannot send commands to the terminal.
- `app.Send` (behind `/v1/send` and `agen -p`) runs in API auto mode when the request sets `enable_edit`, when no web confirmation listener is open, or under `agen -p` (always): it never prompts, is read-only unless `enable_edit` / `--allow-edit` is true, stays in the sandbox (no paths outside `$HOME`, `sudo` or `sandbox: false`) unless the run is `agen -p --skip-sandbox` or the request sets `mode: 2` (trust), excludes `ask_user`, `store_secret` and background tools, and clears the session's path grants at the start of every request so approvals never carry over; a blocked call is rejected with the flag that would allow it. The request's `mode` (`0` safe, `1` auto, `2` trust) sets `ExecuteMeta.AllowAll` / `Trust`. `--skip-sandbox` exists only in the terminal because sandboxed programs (hooks, script tools, `network: true` commands) can reach the loopback API; `mode: 2` lifts the sandbox over HTTP as well, so any loopback caller, sandboxed programs included, can do so (an accepted risk).
- Write requests (`POST`, `PUT`, `PATCH`, `DELETE`) carrying an `Origin` that is neither loopback nor a LAN-access subnet IP are rejected, and `/v1/send` accepts only JSON bodies, so a web page cannot start a run.
- `GET /v1/file` refuses denied and sensitive paths with no caller override. `GET /v1/file/open`, which launches the OS opener, accepts loopback connections only (LAN connections are refused too) and a `Sec-Fetch-Site` of `same-origin`, `none` or none at all, because the origin check covers write methods only and an `<img src>` on any page could otherwise trigger it; a sensitive path or `reveal=true` opens the containing folder instead. The two OAuth login streams (`GET /v1/provider/:provider/oauth`, `GET /v1/mcp/oauth`) apply the same `Sec-Fetch-Site` check.
- `http_request` refuses loopback and private addresses (`100.64.0.0/10` included) at connect time (every resolved IP) and on each redirect, so neither a redirect through an allowed host nor DNS rebinding reaches them; `net_white_list` hosts are exempt.
- Secrets in tool output are masked by format (`internal/utils/secret`, rules in `configs/jsons/secret_patterns.json`) before they reach the model, logs or history: results and errors in `toolregister.Dispatch`, streamed progress through `secret.Stream`, and background reports; `write_file` and `run_command` refuse arguments containing a masked value the daemon produced.
- Credentials, including provider and MCP OAuth tokens, are stored in the OS keychain (macOS Keychain, `secret-tool` on Linux) rather than the repository; when `secret-tool` fails, they fall back to `~/.config/agenvoy/.secrets` with mode 0600 (the daemon log, generated audio and images are 0600 too, and background log directories 0700); only when neither has it is the environment variable of the same name read as a last resort.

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
