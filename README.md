<p align="center">
  <picture style="margin-down: 1rem">
    <img src="./doc/logo.svg" alt="Agenvoy" width="320">
  </picture>
</p>

<p align="center">
  <strong>Agenvoy — a local AI agent for workflow automation</strong>
</p>

<p align="center">
  Single Go binary. All data and credentials stay on your machine.<br>
  Builds and sandbox-tests its own tools, shared with Claude Code and Codex over MCP.
</p>

<p align="center">
<a href="https://trendshift.io/repositories/41899?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-41899" target="_blank" rel="noopener noreferrer">
<img src="https://trendshift.io/api/badge/trendshift/repositories/41899/daily?language=Go" alt="agenvoy%2FAgenvoy | Trendshift" width="250" height="55"/>
</a>
</p>

<p align="center">
  <a href="https://github.com/pardnchiu/agenvoy/releases"><img src="https://img.shields.io/github/v/tag/pardnchiu/agenvoy?include_prereleases&style=for-the-badge" alt="Version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/pardnchiu/agenvoy?include_prereleases&style=for-the-badge" alt="License"></a>
</p>

<p align="center">
  <strong>English</strong> · <a href="./doc/README.zh.md">繁體中文</a> · <a href="./doc/README.ja.md">日本語</a> · <a href="./doc/README.ko.md">한국어</a> · <a href="https://agenvoy.com/">Docs</a>
</p>

> [!NOTE]
> WebUI (v1.5.0+) and TUI (v1.6.4+) are AI-assisted; from v1.7.0, the AgenvoyGuard framework extends this to all modules, automatically adding the test files and verification each change needs. See [Automated development progress](#automated-development-progress).

## Benchmark

4 [Terminal-Bench](https://www.tbench.ai/) tasks, 3 runs each (6 for `qwen4-35b-a3b`). Mean time and cost per run; solve counts shown where not all passed. [Test setup](https://agenvoy.com/benchmark-terminal-bench-2026-12-14)

| Harness | `claude-opus-5-5` | `gpt-6.2-sol` | `gemini-4-neon` | `grok-4.7` | `deepseek-flash` | `qwen4-35b-a3b` |
| --- | --: | --: | --: | --: | --: | --: |
| Claude Code | 1:53<br>$0.2856 | — | — | — | 2:28<br>$0.0209 | 5:08<br>$0.0342<br>20/24 |
| Codex | — | 0:59<br>$0.1229 | — | — | 1:57<br>$0.0120 | 3:37<br>$0.0172<br>22/24 |
| agy | — | — | 1:15<br>$0.2355 | — | — | — |
| Grok Build | — | — | — | 4:40<br>$0.9428<br>10/12 | 1:33<br>$0.0163 | 4:11<br>$0.0653<br>21/24 |
| **Agenvoy** | <mark>1:21</mark><br>$0.2153 | <mark>0:40</mark><br><mark>$0.0561</mark> | <mark>0:59</mark><br><mark>$0.1774</mark> | <mark>2:51</mark><br>$0.4441 | <mark>1:03</mark><br>$0.0068 | <mark>1:17</mark><br><mark>$0.0059</mark><br>23/24 |
| pi | 1:45<br><mark>$0.2065</mark> | 0:56<br>$0.0562 | 1:08<br>$0.1999 | 3:52<br>$0.4759<br>11/12 | 1:20<br>$0.0069<br>11/12 | 2:20<br>$0.0113<br>22/24 |
| opencode | 2:28<br>$0.2892 | 1:36<br>$0.1082 | 1:42<br>$0.2051 | 2:55<br><mark>$0.3109</mark> | 2:26<br><mark>$0.0058</mark><br>10/12 | 4:48<br>$0.0238<br>20/24 |

<table style="width:100%;table-layout:fixed">
  <tr>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/benchmark-terminal-bench-2026-12-10#claude-opus-5-5"><img src="./doc/benchmark-claude-opus-5-5.svg" alt="Claude Code vs Agenvoy vs pi vs opencode on claude-opus-5-5" width="100%"></a></td>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/benchmark-terminal-bench-2026-12-10#gpt-62-sol"><img src="./doc/benchmark-gpt-6.2-sol.svg" alt="Codex vs Agenvoy vs pi vs opencode on gpt-6.2-sol" width="100%"></a></td>
  </tr>
  <tr>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/benchmark-terminal-bench-2026-12-14#gemini-4-neon"><img src="./doc/benchmark-gemini-4-neon.svg" alt="agy vs Agenvoy vs pi vs opencode on gemini-4-neon" width="100%"></a></td>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/benchmark-terminal-bench-2026-12-14#grok-47"><img src="./doc/benchmark-grok-4.7.svg" alt="Grok Build vs Agenvoy vs pi vs opencode on grok-4.7" width="100%"></a></td>
  </tr>
  <tr>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/benchmark-terminal-bench-2026-12-14#deepseek-flash"><img src="./doc/benchmark-deepseek-flash-grok.svg" alt="Claude Code vs Codex vs Grok Build vs Agenvoy vs pi vs opencode on deepseek-flash" width="100%"></a></td>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/benchmark-terminal-bench-2026-12-14#qwen4-35b-a3b"><img src="./doc/benchmark-qwen4-35b-a3b-grok.svg" alt="Claude Code vs Codex vs Grok Build vs Agenvoy vs pi vs opencode on qwen4-35b-a3b" width="100%"></a></td>
  </tr>
</table>

## Quick start

1. **Install** (macOS / Linux; see Windows & Android below):

   ```bash
   curl -fsSL https://agenvoy.com/scripts/install.sh | bash
   ```

   Opens the TUI; run `agen` to reopen.
2. **Add a model** — `/model add`: sign in (Copilot, ChatGPT, Claude) or paste an API key.

Guide: [5-minute quickstart](https://agenvoy.com/quickstart-install).

<details>
<summary><strong>macOS</strong></summary>

Keep schedules running by disabling sleep:

```bash
sudo pmset -c sleep 0
```

</details>

<details>
<summary><strong>Windows (via WSL)</strong></summary>

In a non-admin PowerShell:

```powershell
irm https://agenvoy.com/scripts/install.ps1 | iex
```

Installs WSL, Ubuntu, and Agenvoy, resuming after reboot. Starts at sign-in and adds an **Agenvoy CLI** shortcut. New WSL setups are limited to 1 CPU / 1 GB (`%USERPROFILE%\.wslconfig`).

</details>

<details>
<summary><strong>Android</strong></summary>

Android 15 QPR2 / 16+ with built-in Terminal: enable **Developer options → Linux development environment**, install `curl`, then run the Linux command above:

```bash
sudo apt update && sudo apt install -y curl
```

Other devices: install Ubuntu in Termux:

```bash
pkg install proot-distro
proot-distro install ubuntu
proot-distro login ubuntu
```

Then install `curl` and run the Linux command above:

```bash
apt update && apt install -y curl
```

</details>

## What a session looks like

```text
❯ What's the weather in Taipei?

⏺ Checking for an existing weather tool, then fetching current conditions.

  Ran 2 tool calls

⏺ Currently 28°C in Taipei, partly cloudy with 72% humidity.
  Wind from the northeast at 12 km/h.
  ⎿ 3.2s(41.5t/s)  ↑ 21.4K(11%) ↓ 133  08:12

❯ Report TSMC stock price every morning at 8am on Telegram

⏺ Loading the finance tool and creating a daily 08:00 schedule.

  Ran 3 tool calls

⏺ Done. Scheduled daily at 08:00 — results push to Telegram.
  ⎿ 5.8s(36.2t/s)  ↑ 34.0K(17%) ↓ 210  08:13
```

The first reuses an existing tool; the second schedules one and pushes to Telegram.

## Taiwan-developed AI Agent Harness

By [Pardn Chiu](https://pardn.io/). The web UI supports hands-free voice: wake word and interruptible replies.

### Why Agenvoy

- **Execution, not just chat** — Live research, file work, and multi-step tasks.
- **Self-extending tools** — Uses keyless public APIs first, or builds, tests, and saves a tool.
- **Shared tool library** — One sandboxed set for Agenvoy, Claude Code, Codex, and any MCP client.
- **One-sentence schedules** — Runs locally and pushes results.
- **Visible and gated** — Live command output; sensitive paths and restricted actions need confirmation.
- **Integrations** — Task-based model routing, image generation, STT/TTS, MCP with OAuth, 12 one-step connectors (GitHub, Notion, Linear, Stripe...), CuaDriver desktop control, Ghidra decompilation.
- **No inbound ports** — Telegram and Discord use outbound connections only.

### Keep your keys and data on your machine

Runs on your own hardware, unlike cloud-VM agents (Meta Muse, OpenAI dots, Grok Bot).

| Guarantee | Details |
| :-- | :-- |
| **Data on disk** | SQLite under `~/.config/agenvoy`. No account, no hosted copy. |
| **Keychain credentials** | API keys and OAuth tokens stay in the OS keychain; secrets in tool output are masked before reaching models or logs. |
| **Default sandbox** | `sandbox-exec` (macOS) / `bwrap` (Linux); network needs approval, or block it in `/config` → Command network. Management API is localhost-only; LAN needs `make app ENABLE_LAN=1` and `/config`, with optional IP allowlist. |
| **Any model** | Any provider you trust, or fully offline with Ollama / LM Studio. |

## What you can do with it

<details>
<summary><strong>Ask live questions and get live answers (Web Search / Tool Generate)</strong></summary>

> What's the weather in Taipei?
>
> Fetches live data; if no tool exists, calls a public API or builds one.

<p align="center">
  <a href="https://youtu.be/floMBsAfziY">
    <img src="https://img.youtube.com/vi/floMBsAfziY/maxresdefault.jpg" alt="Web Search / Tool Generate demo" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>Turn one sentence into automation (Scheduler)</strong></summary>

> Report TSMC stock price every morning at 8am
>
> Confirms destination, format, and time, then creates the schedule.

<p align="center">
  <a href="https://youtu.be/5To3joKlFpU">
    <img src="https://img.youtube.com/vi/5To3joKlFpU/maxresdefault.jpg" alt="Scheduler demo" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>Ask questions about your local files (File Search / RAG)</strong></summary>

> Find all invoices from last year
>
> Which document mentions Prompt guide?
>
> Searches local files and answers.

<p align="center">
  <a href="https://youtu.be/vqoQ6Qvl8qU">
    <img src="https://img.youtube.com/vi/vqoQ6Qvl8qU/maxresdefault.jpg" alt="File Search / RAG demo" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>Finish multi-step work (Skills / Sub-agents)</strong></summary>

> Summarize today's GitHub commits and generate a progress report
>
> Splits the task, calls tools, and combines the results.

<p align="center">
  <a href="https://youtu.be/nIV1xz_HIJg">
    <img src="https://img.youtube.com/vi/nIV1xz_HIJg/maxresdefault.jpg" alt="Skills / Sub-agents demo" width="640">
  </a>
</p>

</details>

## No plugin to wait for — it builds the tool

Calls a **keyless public API** first; if none fits or auth is needed, writes, sandbox-tests, and registers a reusable script tool.

```mermaid
flowchart LR
  A[Detect gap] --> B[Find API]
  B -->|fits| D[Call and share]
  B -->|none fits or needs a key| C[Write and test]
  C --> D
```

### Give other agents the same ability (MCP Server)

Claude Code, Codex, OpenCode, and other clients can:

- Run every sandboxed tool
- Build missing tools
- Share one tool library

Demo tools: [`fetch_weather`](doc/demo/fetch_weather/) · [`fetch_crypto_price`](doc/demo/fetch_crypto_price/)

<details>
<summary><strong>1. Claude Code creates a weather tool</strong></summary>

<p align="center">
  <a href="https://youtu.be/on5IaoxBO1E">
    <img src="https://img.youtube.com/vi/on5IaoxBO1E/maxresdefault.jpg" alt="Claude Code creates a weather tool" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>2. Codex reuses it and creates a crypto tool</strong></summary>

<p align="center">
  <a href="https://youtu.be/2DDFCIcbnso">
    <img src="https://img.youtube.com/vi/2DDFCIcbnso/maxresdefault.jpg" alt="Codex creates a crypto tool" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>3. Agenvoy tests both tools</strong></summary>

<p align="center">
  <a href="https://youtu.be/KPs4o9xDFjM">
    <img src="https://img.youtube.com/vi/KPs4o9xDFjM/maxresdefault.jpg" alt="Agenvoy tests both tools" width="640">
  </a>
</p>

</details>

## Everything in one Go binary

One Go core, unlike TypeScript/Python harnesses (OpenClaw, Hermes Agent, DeepSeek Harness, pi).

| Capability | What it does |
| :-- | :-- |
| Auto tool generation | Calls a public API, or writes, tests, and registers a tool |
| MCP server & client | Shares tools; connects to stdio/HTTP servers with live refresh and OAuth |
| Multi-model dispatch | 11 providers + OpenAI-compatible endpoints, routed by task |
| Scheduler | One-shot and cron tasks bound to skills |
| 3-tier memory | Context window, vector search, SQLite FTS archive; tool fixes persist across sessions |
| Sandboxed execution | `bwrap` (Linux), `sandbox-exec` (macOS); refuses to run if unavailable |
| Skills & sub-agents | Markdown instruction packs and delegation |
| Lifecycle hooks | Agent-written Python/JS at 7 points (before send, around tools, after `ask_user`, on done/cancel); can block or abort |
| Self-improvement | Rewrites and retries failing tools; versions changed files for per-file or per-task restore |
| Realtime voice | Gemini Live in the web UI, interruptible |
| Live output & rich chat | Streams to TUI and web; web renders charts, Mermaid, math, and code |
| Secret masking | Masks keys and tokens before they reach models or logs |
| Transcription & images | Audio/video to text; image generation |

**41 built-in tools**: 8 schemas load upfront, the rest on demand, preserving the prompt cache. See [Built-in Tools](https://agenvoy.com/built-in-tools-overview).

### Core packages

7 standalone MIT packages by the same author:

| Package | Role |
| :-- | :-- |
| [go-llm-router](https://github.com/pardnchiu/go-llm-router) | Unified LLM provider client (OAuth, streaming) |
| [ToriiDB](https://github.com/pardnchiu/ToriiDB) | Embedded KV + vector store for memory and caches |
| [go-scheduler](https://github.com/pardnchiu/go-scheduler) | Cron scheduler |
| [go-browser](https://github.com/pardnchiu/go-browser) | JS-rendered web fetcher and HTML-to-Markdown converter |
| [go-bot](https://github.com/pardnchiu/go-bot) | Telegram and Discord adapters |
| [QuickUI](https://github.com/pardnchiu/QuickUI) | Plain-HTML Web dashboard renderer |
| [NanoMD](https://github.com/pardnchiu/NanoMD) | Markdown, charts, Mermaid, and math renderer |

## Talk to your agent anywhere

Every channel shares one agent, tool library, and memory.

| Channel | How it works |
| :-- | :-- |
| TUI | Slash commands and session switching |
| Web dashboard | `http://127.0.0.1:17989`; sessions, tools, schedules, memory; 16 languages |
| Telegram / Discord | No inbound port or proxy; messages steer the running task, `/new <message>` starts another |
| REST API | `POST /v1/send` (SSE); one-shot CLI: `agen -p` |
| MCP server | Claude Code, Codex, OpenCode, Cursor |

## Recommended setup

> [!NOTE]
> **No free plan recommended.** Ollama Cloud Free became pay-as-you-go on 2026-11-09, 5:40 PM PT (`gemma4:31b`, `gpt-oss:120b`, `gpt-oss:20b`, `nemotron-3-super`, `nemotron-3-ultra` need credits). Local Ollama is free, but small models call tools unreliably. Cheapest pick: GitHub Copilot ($10/mo).
>
> NVIDIA NIM is also out: `gpt-oss-120b` was removed on 2026-09-04, and the rest are too slow or unreliable.

1. Pick a primary subscription:
   - GitHub Copilot ($10/mo) — use `luna`: low quota burn, enough for daily work
   - X Premium ($8/mo) — for trial; check the quota
   - Google AI Pro ($19.99/mo) — needs `agy` CLI, signed in
   - OpenAI ChatGPT Plus ($20/mo)
   - Claude Pro ($20/mo) — needs Claude Code, signed in
   - SuperGrok ($30/mo)

2. **Strongly recommended:** use TypeSafe Jev as the decision model. Create a key in [TypeSafe Console](https://console.typesafe.ai/keys), add it via `/model add` → **API Key** → **TypeSafe**, then select `typesafe@jev-latest` under `/model` → **decision**. It filters out irrelevant skills (95.8% on the author's machine), memory, search results, page boilerplate, and file/history reads. $42 per billion input tokens, output free ([TypeSafe](https://docs.typesafe.ai/models), 2026-11-11). Details: [Quickstart](https://agenvoy.com/quickstart-decision), [fetch_page](doc/decision/fetchPage.md), [read_files](doc/decision/readFiles.md).

## Validated designs

Designs Agenvoy shipped before others adopted the same direction, with public commits or releases.

<details>
<summary><strong>Show the timeline</strong></summary>

| Shipped in Agenvoy | Design | Same direction elsewhere |
| :-- | :-- | :-- |
| 2025-06-28 [Implement core application](https://github.com/agenvoy/cim-prototype/commit/df4fa95a01)<br>2025-06-29 [add traditional memory structure](https://github.com/agenvoy/cim-prototype/commit/d9a109c270) | Summary-based memory for unbounded context | 2025-11-24 [Claude client-side compaction](https://platform.claude.com/docs/en/release-notes/overview#november-24-2025) |
| 2026-01-04 [bubblewrap sandbox](https://github.com/pardnchiu/HakoRun/commit/87af1ba486)<br>2026-02-01 [harden bubblewrap sandbox](https://github.com/pardnchiu/HakoRun/commit/0cae0ed8c5)<br>2026-03-07 [block sensitive paths and credentials](https://github.com/agenvoy/Agenvoy/commit/fdaaa62b3b)<br>2026-03-18 [sandbox execution with bubblewrap](https://github.com/agenvoy/Agenvoy/commit/1f458d3596) | Sandbox mode for secure agents | 2026-03-16 [NVIDIA NemoClaw](https://blogs.nvidia.com.tw/blog/nvidia-announces-nemoclaw) |
| 2026-02-07 [Copilot device code login](https://github.com/agenvoy/Agenvoy/commit/3d4020dfb2)<br>2026-04-04 [OpenAI Codex (OAuth) provider](https://github.com/agenvoy/Agenvoy/commit/748b551ce1) | Sign in with an existing AI subscription | 2026-09-29 [Pi 0.99.0 Sign in with ChatGPT](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/providers.md#authenticate-interactively) |
| 2026-02-27 [LLM-driven agent routing](https://github.com/agenvoy/Agenvoy/commit/0514cc1127)<br>2026-03-10 [configurable dispatcher model selection](https://github.com/agenvoy/Agenvoy/commit/e4274818e7)<br>2026-04-15 [strengthen agent tier routing](https://github.com/agenvoy/Agenvoy/commit/055af67e44)<br>2026-06-10 [tiered routing across providers](https://github.com/agenvoy/Agenvoy/commit/d3c5d9f63a)<br>2026-09-11 [configurable model tiers for agent and subagent routing](https://github.com/agenvoy/Agenvoy/commit/2032737d23)<br>2026-09-11 [model tier controls on fallback priority](https://github.com/agenvoy/Agenvoy/commit/b393d22f12) | Route each task to the model best suited to it | 2026-09-14 [Copilot auto model selection tiers: efficiency / balance / intelligence](https://github.blog/changelog/2026-09-14-configure-cost-and-quality-in-copilot-auto-model-selection/)<br>2026-09-29 [Pi 0.99.0 virtual models: per-request model and thinking level](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/virtual-models.md)<br>2026-09-29 [Pi 0.99.0 classifier models](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/llama-cpp.md#classification) |
| 2026-03-23 [script tool support with sandboxed execution](https://github.com/agenvoy/Agenvoy/commit/eb789ef4be)<br>2026-05-14 [script tool scaffolding skill](https://github.com/agenvoy/Agenvoy/commit/33a62c9161)<br>2026-06-05 [script tool runtime metadata](https://github.com/agenvoy/Agenvoy/commit/74ac5bf7eb) | Custom JS / Python tools run in the sandbox | 2026-09-29 [Pi 0.99.0 codemode: model-written JavaScript in a QuickJS sandbox](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/cli.md#enable-codemode) |
| 2026-04-02 [deferred tool loading with search_tools](https://github.com/agenvoy/Agenvoy/commit/650711b764)<br>2026-05-05 [MCP client adapter with stdio/HTTP transports](https://github.com/agenvoy/Agenvoy/commit/bda9b15a08)<br>2026-06-07 [tool search registry](https://github.com/agenvoy/Agenvoy/commit/679d5544c7)<br>2026-08-08 [MCP OAuth flow](https://github.com/agenvoy/Agenvoy/commit/751e97c541) | Load tools on demand instead of declaring them all | 2026-09-29 [Pi 0.99.0 built-in MCP + tool_search](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/mcp.md) |
| 2026-04-17 [invoke_subagent tool](https://github.com/agenvoy/Agenvoy/commit/db690a51d4)<br>2026-04-25 [session action logs](https://github.com/agenvoy/Agenvoy/commit/a78ae4e4c1)<br>2026-04-25 [session log streaming endpoint](https://github.com/agenvoy/Agenvoy/commit/78806be270)<br>2026-04-28 [subagent name dispatch](https://github.com/agenvoy/Agenvoy/commit/fb20bab34a) | Invoke sub-agents and track their logs | 2026-08-03 [Claude Code cross-session messaging](https://code.claude.com/docs/en/whats-new/2026-w32) |
| 2026-05-28 [extension tool loading](https://github.com/agenvoy/Agenvoy/commit/d92d37512b)<br>2026-05-28 [extension install and upload skills](https://github.com/agenvoy/Agenvoy/commit/4566ef49ae)<br>2026-05-29 [extension marketplace](https://github.com/agenvoy/Agenvoy/commit/ddc9b02903)<br>2026-06-08 [ext_ extension tools and scaffolding](https://github.com/agenvoy/Agenvoy/commit/2f2ba6e3ae) | Everything is a plugin | 2026-08-13 [DeepSeek Harness: everything is a plugin](https://www.deepseek.com/harness/en/) |
| 2026-06-03 [ask_user interruption async resume](https://github.com/agenvoy/Agenvoy/commit/137b322243)<br>2026-06-04 [preserve in-progress action memory across interruptions](https://github.com/agenvoy/Agenvoy/commit/a6b5e98f39)<br>2026-06-29 [pending task resume](https://github.com/agenvoy/Agenvoy/commit/757493e53b)<br>2026-07-03 [write_todo checklist flow](https://github.com/agenvoy/Agenvoy/commit/3b7c69cd05) | Resume long tasks from a checkpoint | 2026-08-04 [pi harness v2 in-memory storage](https://github.com/earendil-works/pi/commit/1d0c974713)<br>2026-08-05 [pi indexed harness recovery queries](https://github.com/earendil-works/pi/commit/591f22a618)<br>2026-08-05 [pi validate harness recovery record logs](https://github.com/earendil-works/pi/commit/a5953d2e15)<br>2026-08-05 [pi harness v2 jsonl backend](https://github.com/earendil-works/pi/commit/651d5d6a53)<br>2026-08-06 [pi atomic writes + torn-tail truncation](https://github.com/earendil-works/pi/commit/a838c069e6)<br>2026-08-14 [pi AgentHarness R3 generation recovery](https://github.com/earendil-works/pi/commit/a606448360)<br>2026-08-14 [pi AgentHarness R4 tool execution](https://github.com/earendil-works/pi/commit/d411d7b05e) |

</details>

## Automated development progress

Generate → verify → fix → verify; a senior developer signs off.

| Version | Scope | Status |
| :-- | :-- | :-- |
| v1.5.0 | AI-assisted WebUI ([before / after AI](./doc/diff/README.md)) | Adopted |
| v1.6.4 | AI-assisted TUI | Adopted |
| v1.7.0 | AgenvoyGuard for all modules (first: Ghidra extension, read-only command allowlist) | Adopted |
| Future release | Coding Mode with AgenvoyGuard by default | Planned |

## License

Dual-licensed:

- **Open source** — [AGPL-3.0](LICENSE). Derivative works and network-accessible services must be released under the same license with source.
- **Commercial** — For uses that cannot meet AGPL-3.0 source disclosure. Covers software rights only; custom work is billed separately. See [COMMERCIAL.md](COMMERCIAL.md).

Under AGPL-3.0 §7(b) and §13, the **License** and **Source** entries in Web UI `Config > System` → `Other` (carrying copyright, disclaimer, license, and source link) may be relocated or restyled if kept prominent, but not removed or hidden. Waived by a commercial license.

## Author

Ideas? [Open an issue](https://github.com/pardnchiu/agenvoy/issues/new).

<a href="https://github.com/pardnchiu/agenvoy/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=pardnchiu/agenvoy&cache_bust=2026-05-12" alt="Agenvoy contributors" />
</a>

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
