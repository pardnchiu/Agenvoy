<p align="center">
  <picture style="margin-down: 1rem">
    <img src="./logo.svg" alt="Agenvoy" width="320">
  </picture>
</p>

<p align="center">
  <strong>Agenvoy｜讓本機 AI 助理自動處理重複工作</strong>
</p>

<p align="center">
  單一 Go 執行檔，資料與憑證全留本機。<br>
  自動建立並沙箱測試工具，經 MCP 共享給 Claude Code 與 Codex。
</p>

<p align="center">
<a href="https://trendshift.io/repositories/41899?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-41899" target="_blank" rel="noopener noreferrer">
<img src="https://trendshift.io/api/badge/trendshift/repositories/41899/daily?language=Go" alt="agenvoy%2FAgenvoy | Trendshift" width="250" height="55"/>
</a>
</p>

<p align="center">
  <a href="https://github.com/pardnchiu/agenvoy/releases"><img src="https://img.shields.io/github/v/tag/pardnchiu/agenvoy?include_prereleases&style=for-the-badge" alt="Version"></a>
  <a href="../LICENSE"><img src="https://img.shields.io/github/license/pardnchiu/agenvoy?include_prereleases&style=for-the-badge" alt="License"></a>
</p>

<p align="center">
  <a href="../README.md">English</a> · <strong>繁體中文</strong> · <a href="./README.ja.md">日本語</a> · <a href="./README.ko.md">한국어</a> · <a href="https://agenvoy.com/zh/">文件</a>
</p>

> [!NOTE]
> WebUI（v1.5.0+）與 TUI（v1.6.4+）採 AI 協作開發；v1.7.0 起導入 AgenvoyGuard 框架，擴及所有模組，自動補齊修改後的測試檔與驗證。見[自動化開發導入進度](#自動化開發導入進度)。

## 基準測試

4 題 [Terminal-Bench](https://www.tbench.ai/)，每題 3 次（`qwen4-35b-a3b` 6 次）。數值為單次平均時間與花費，未全數解出者另標次數。[測試條件](https://agenvoy.com/zh/benchmark-terminal-bench-2026-12-14)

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
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/zh/benchmark-terminal-bench-2026-12-10#claude-opus-5-5"><img src="./benchmark-claude-opus-5-5.svg" alt="Claude Code、Agenvoy、pi、opencode 在 claude-opus-5-5 的比較" width="100%"></a></td>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/zh/benchmark-terminal-bench-2026-12-10#gpt-62-sol"><img src="./benchmark-gpt-6.2-sol.svg" alt="Codex、Agenvoy、pi、opencode 在 gpt-6.2-sol 的比較" width="100%"></a></td>
  </tr>
  <tr>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/zh/benchmark-terminal-bench-2026-12-14#gemini-4-neon"><img src="./benchmark-gemini-4-neon.svg" alt="agy、Agenvoy、pi、opencode 在 gemini-4-neon 的比較" width="100%"></a></td>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/zh/benchmark-terminal-bench-2026-12-14#grok-47"><img src="./benchmark-grok-4.7.svg" alt="Grok Build、Agenvoy、pi、opencode 在 grok-4.7 的比較" width="100%"></a></td>
  </tr>
  <tr>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/zh/benchmark-terminal-bench-2026-12-14#deepseek-flash"><img src="./benchmark-deepseek-flash-grok.svg" alt="Claude Code、Codex、Grok Build、Agenvoy、pi、opencode 在 deepseek-flash 的比較" width="100%"></a></td>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/zh/benchmark-terminal-bench-2026-12-14#qwen4-35b-a3b"><img src="./benchmark-qwen4-35b-a3b-grok.svg" alt="Claude Code、Codex、Grok Build、Agenvoy、pi、opencode 在 qwen4-35b-a3b 的比較" width="100%"></a></td>
  </tr>
</table>

## 快速開始

1. **安裝**（macOS／Linux；Windows 與 Android 見下方）：

   ```bash
   curl -fsSL https://agenvoy.com/scripts/install.sh | bash
   ```

   安裝後開啟 TUI；之後執行 `agen` 重開。
2. **加入模型** — `/model add`：登入訂閱（Copilot、ChatGPT、Claude）或貼上 API key。

指南：[五分鐘新手入門](https://agenvoy.com/zh/quickstart-install)。

<details>
<summary><strong>macOS</strong></summary>

關閉休眠，避免排程中斷：

```bash
sudo pmset -c sleep 0
```

</details>

<details>
<summary><strong>Windows（透過 WSL）</strong></summary>

以一般權限 PowerShell 執行：

```powershell
irm https://agenvoy.com/scripts/install.ps1 | iex
```

安裝 WSL、Ubuntu 與 Agenvoy，重開機後自動續裝；登入即啟動，並建立 **Agenvoy CLI** 捷徑。新裝的 WSL 限制 1 CPU／1 GB（`%USERPROFILE%\.wslconfig`）。

</details>

<details>
<summary><strong>Android</strong></summary>

Android 15 QPR2／16+ 內建 Terminal：開啟**開發人員選項 → Linux 開發環境**，安裝 `curl` 後執行上方 Linux 指令：

```bash
sudo apt update && sudo apt install -y curl
```

其他裝置：在 Termux 安裝 Ubuntu：

```bash
pkg install proot-distro
proot-distro install ubuntu
proot-distro login ubuntu
```

再安裝 `curl`，執行上方 Linux 指令：

```bash
apt update && apt install -y curl
```

</details>

## 實際對話長這樣

```text
❯ 台北現在天氣如何？

⏺ 先查有沒有現成的天氣工具，再取得目前天氣。

  Ran 2 tool calls

⏺ 台北目前 28°C，多雲，濕度 72%。
  東北風，風速每小時 12 公里。
  ⎿ 3.2s(41.5t/s)  ↑ 21.4K(11%) ↓ 133  08:12

❯ 每天早上 8 點在 Telegram 回報台積電股價

⏺ 載入股價工具，並建立每天 08:00 的排程。

  Ran 3 tool calls

⏺ 完成。已排程每天 08:00 — 結果推送到 Telegram。
  ⎿ 5.8s(36.2t/s)  ↑ 34.0K(17%) ↓ 210  08:13
```

第一句重用既有工具；第二句建立排程並推送至 Telegram。

## 台灣自研 AI Agent Harness

由[邱敬幃](https://pardn.io/)開發。Web 介面支援免持語音：喚醒詞、可打斷回覆。

### 為什麼選擇 Agenvoy

- **實際執行，不只聊天** — 查即時資料、整理檔案、完成多步驟任務。
- **自補工具缺口** — 優先用免金鑰公開 API，否則自行建立、測試並保存工具。
- **跨 Agent 共享工具庫** — Agenvoy、Claude Code、Codex 與所有 MCP 客戶端共用。
- **一句話建排程** — 本機執行，推送結果。
- **全程可見可控** — 即時顯示指令輸出；敏感路徑與受限操作須確認。
- **廣泛整合** — 依任務選模型、生圖、STT／TTS、MCP（OAuth）、12 個一步 connector（GitHub、Notion、Linear、Stripe...）、CuaDriver 桌面操控、Ghidra 反編譯。
- **無須開入站埠** — 主動連線 Telegram 與 Discord。

### 把你的密鑰與資料留在本地

直接跑在本機，不同於雲端 VM 代理（Meta Muse、OpenAI dots、Grok Bot）。

| 保證 | 說明 |
| :-- | :-- |
| **資料留本機** | 存於 `~/.config/agenvoy` 的 SQLite，無帳號、無雲端副本。 |
| **憑證存 keychain** | API key 與 OAuth token 存於系統 keychain；工具輸出的密鑰先遮罩，才進入模型或 log。 |
| **預設沙箱** | macOS `sandbox-exec`／Linux `bwrap`；連網須核准，或於 `/config` → Command network 全域封鎖。管理 API 僅限 localhost；LAN 需 `make app ENABLE_LAN=1` 並於 `/config` 開啟，可設 IP 白名單。 |
| **模型自選** | 自選供應商，或以 Ollama／LM Studio 全離線執行。 |

## 你可以用它做什麼

<details>
<summary><strong>問即時問題，拿到即時答案（Web Search／Tool Generate）</strong></summary>

> 台北現在天氣如何？
>
> 查詢即時資料；缺工具就呼叫公開 API 或自行建立。

<p align="center">
  <a href="https://youtu.be/floMBsAfziY">
    <img src="https://img.youtube.com/vi/floMBsAfziY/maxresdefault.jpg" alt="網路搜尋／工具生成示範" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>一句話變成自動化流程（Scheduler）</strong></summary>

> 每天早上 8 點回報台積電股價
>
> 確認推送位置、格式與時間後，建立排程。

<p align="center">
  <a href="https://youtu.be/5To3joKlFpU">
    <img src="https://img.youtube.com/vi/5To3joKlFpU/maxresdefault.jpg" alt="排程示範" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>直接詢問你的本機檔案（File Search／RAG）</strong></summary>

> 找出去年所有發票
>
> 哪份文件提到 Prompt guide？
>
> 搜尋本機檔案後回答。

<p align="center">
  <a href="https://youtu.be/vqoQ6Qvl8qU">
    <img src="https://img.youtube.com/vi/vqoQ6Qvl8qU/maxresdefault.jpg" alt="檔案搜尋／RAG 示範" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>完成多步驟工作（Skills／Sub-agents）</strong></summary>

> 幫我整理今天的 GitHub commits，並生成進度報告
>
> 拆解任務、呼叫工具、整合結果。

<p align="center">
  <a href="https://youtu.be/nIV1xz_HIJg">
    <img src="https://img.youtube.com/vi/nIV1xz_HIJg/maxresdefault.jpg" alt="Skill／子代理示範" width="640">
  </a>
</p>

</details>

## 不用等外掛 —— 它自己打造工具

先呼叫**免金鑰公開 API**；不適用或需驗證時，自行撰寫、沙箱測試並註冊腳本工具。

```mermaid
flowchart LR
  A[偵測缺口] --> B[尋找 API]
  B -->|有合適的| D[呼叫與共享]
  B -->|沒有合適的或需要金鑰| C[撰寫與測試]
  C --> D
```

### 讓其他 Agent 也能自己打造工具（MCP Server）

Claude Code、Codex、OpenCode 等客戶端可以：

- 執行所有沙箱工具
- 建立缺少的工具
- 共用工具庫

示範工具：[`fetch_weather`](demo/fetch_weather/) · [`fetch_crypto_price`](demo/fetch_crypto_price/)

<details>
<summary><strong>1. Claude Code 建立天氣工具</strong></summary>

<p align="center">
  <a href="https://youtu.be/on5IaoxBO1E">
    <img src="https://img.youtube.com/vi/on5IaoxBO1E/maxresdefault.jpg" alt="Claude Code 建立天氣工具" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>2. Codex 重用它並建立加密貨幣工具</strong></summary>

<p align="center">
  <a href="https://youtu.be/2DDFCIcbnso">
    <img src="https://img.youtube.com/vi/2DDFCIcbnso/maxresdefault.jpg" alt="Codex 建立加密貨幣工具" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>3. Agenvoy 測試兩個工具</strong></summary>

<p align="center">
  <a href="https://youtu.be/KPs4o9xDFjM">
    <img src="https://img.youtube.com/vi/KPs4o9xDFjM/maxresdefault.jpg" alt="Agenvoy 測試兩個工具" width="640">
  </a>
</p>

</details>

## 單一 Go 執行檔，滿足所有需求

單一 Go 核心，不同於 TS／Python 專案（OpenClaw、Hermes Agent、DeepSeek Harness、pi）。

| 能力 | 內容 |
| :-- | :-- |
| 自動生成工具 | 呼叫公開 API，或撰寫、測試並註冊工具 |
| MCP 伺服器與客戶端 | 共享工具；連接 stdio／HTTP 伺服器（即時刷新、OAuth） |
| 多模型調度 | 11 家供應商＋OpenAI 相容端點，依任務選用 |
| 排程器 | 綁定 skill 的單次或 cron 任務 |
| 三層記憶 | Context window、向量搜尋、SQLite 全文封存；工具修正跨 session 保留 |
| 沙箱執行 | Linux `bwrap`、macOS `sandbox-exec`；無法啟動則拒絕執行 |
| Skill 與子代理 | Markdown 指令包與任務委派 |
| 生命週期 Hook | agent 撰寫的 Python／JS，7 個節點（送出前、工具前後、`ask_user` 後、完成／取消），可阻擋或中止 |
| 自我修正 | 重寫並重試失敗工具；檔案異動留版本，可單檔或整次還原 |
| 即時語音 | Web 介面的 Gemini Live，可中途插話 |
| 即時輸出與豐富顯示 | 串流至 TUI／Web；Web 渲染圖表、Mermaid、數學公式與程式碼 |
| 密鑰遮罩 | 密鑰進入模型或 log 前先遮罩 |
| 語音轉錄與圖片 | 影音轉文字、生成圖片 |

**41 個內建工具**：預載 8 個 schema，其餘按需載入，維持 prompt cache。見[內建工具](https://agenvoy.com/zh/built-in-tools-overview)。

### 核心套件

同作者的 7 個 MIT 獨立套件：

| 套件 | 用途 |
| :-- | :-- |
| [go-llm-router](https://github.com/pardnchiu/go-llm-router) | 統一 LLM 介面（OAuth、串流） |
| [ToriiDB](https://github.com/pardnchiu/ToriiDB) | 內嵌 KV＋向量資料庫（記憶與快取） |
| [go-scheduler](https://github.com/pardnchiu/go-scheduler) | Cron 排程器 |
| [go-browser](https://github.com/pardnchiu/go-browser) | JS 渲染網頁抓取與 HTML 轉 Markdown |
| [go-bot](https://github.com/pardnchiu/go-bot) | Telegram／Discord 串接 |
| [QuickUI](https://github.com/pardnchiu/QuickUI) | 純 HTML 模板 Web 儀表板渲染 |
| [NanoMD](https://github.com/pardnchiu/NanoMD) | Markdown、圖表、Mermaid 與數學渲染 |

## 隨處都能與你的 Agent 對話

所有管道共用同一代理、工具庫與記憶。

| 管道 | 使用方式 |
| :-- | :-- |
| TUI | 斜線指令與 session 切換 |
| Web 儀表板 | `http://127.0.0.1:17989`；管理 session、工具、排程與記憶，16 語 |
| Telegram／Discord | 無須入站埠或反向代理；新訊息調整執行中任務，`/new <訊息>` 開新任務 |
| REST API | `POST /v1/send`（SSE）；單次 CLI：`agen -p` |
| MCP 伺服器 | Claude Code、Codex、OpenCode、Cursor |

## 建議的模型設定

> [!NOTE]
> **不再推薦免費方案。** Ollama Cloud Free 自 2026-11-09（PT 17:40）改為按量付費（`gemma4:31b`、`gpt-oss:120b`、`gpt-oss:20b`、`nemotron-3-super`、`nemotron-3-ultra` 須購 credits）；本機 Ollama 免費，但小模型 tool calling 不穩定。最低成本推薦 GitHub Copilot（$10／月）。
>
> NVIDIA NIM 亦不推薦：`gpt-oss-120b` 已於 2026-09-04 移除，其餘速度與穩定度不足。

1. 選一個主力訂閱：
   - GitHub Copilot（$10／月）— 選 `luna`，省額度、日常夠用
   - X Premium（$8／月）— 適合試用，額度需自行評估
   - Google AI Pro（$19.99／月）— 需登入 `agy` CLI
   - OpenAI ChatGPT Plus（$20／月）
   - Claude Pro（$20／月）— 需登入 Claude Code
   - SuperGrok（$30／月）

2. **強力推薦：** 以 TypeSafe Jev 為 decision model。於 [TypeSafe Console](https://console.typesafe.ai/keys) 建金鑰，`/model add` → **API Key** → **TypeSafe** 加入，再於 `/model` → **decision** 選 `typesafe@jev-latest`。過濾無關的 skill（作者實測 95.8%）、記憶、搜尋結果、網頁樣板與檔案／歷史讀取。輸入每十億 token $42、輸出免費（[TypeSafe](https://docs.typesafe.ai/models)，2026-11-11）。詳見[新手入門](https://agenvoy.com/zh/quickstart-decision)、[fetch_page](decision/fetchPage.zh.md)、[read_files](decision/readFiles.zh.md)。

## 被驗證的設計

Agenvoy 先實作、其他團隊後續同方向採用的設計，附公開 commit 或發布紀錄。

<details>
<summary><strong>展開時間軸</strong></summary>

| Agenvoy 首次推出 | 設計 | 同方向的實作 |
| :-- | :-- | :-- |
| 2025-06-28 [Implement core application](https://github.com/agenvoy/cim-prototype/commit/df4fa95a01)<br>2025-06-29 [add traditional memory structure](https://github.com/agenvoy/cim-prototype/commit/d9a109c270) | 概要式記憶，實現無限上下文 | 2025-11-24 [Claude client-side compaction](https://platform.claude.com/docs/en/release-notes/overview#november-24-2025) |
| 2026-01-04 [bubblewrap sandbox](https://github.com/pardnchiu/HakoRun/commit/87af1ba486)<br>2026-02-01 [harden bubblewrap sandbox](https://github.com/pardnchiu/HakoRun/commit/0cae0ed8c5)<br>2026-03-07 [block sensitive paths and credentials](https://github.com/agenvoy/Agenvoy/commit/fdaaa62b3b)<br>2026-03-18 [sandbox execution with bubblewrap](https://github.com/agenvoy/Agenvoy/commit/1f458d3596) | 沙盒模式，實現安全 Agent | 2026-03-16 [NVIDIA NemoClaw](https://blogs.nvidia.com.tw/blog/nvidia-announces-nemoclaw) |
| 2026-02-07 [Copilot device code login](https://github.com/agenvoy/Agenvoy/commit/3d4020dfb2)<br>2026-04-04 [OpenAI Codex (OAuth) provider](https://github.com/agenvoy/Agenvoy/commit/748b551ce1) | 用既有 AI 訂閱直接登入 | 2026-09-29 [Pi 0.99.0 Sign in with ChatGPT](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/providers.md#authenticate-interactively) |
| 2026-02-27 [LLM-driven agent routing](https://github.com/agenvoy/Agenvoy/commit/0514cc1127)<br>2026-03-10 [configurable dispatcher model selection](https://github.com/agenvoy/Agenvoy/commit/e4274818e7)<br>2026-04-15 [strengthen agent tier routing](https://github.com/agenvoy/Agenvoy/commit/055af67e44)<br>2026-06-10 [tiered routing across providers](https://github.com/agenvoy/Agenvoy/commit/d3c5d9f63a)<br>2026-09-11 [configurable model tiers for agent and subagent routing](https://github.com/agenvoy/Agenvoy/commit/2032737d23)<br>2026-09-11 [model tier controls on fallback priority](https://github.com/agenvoy/Agenvoy/commit/b393d22f12) | 依任務把工作路由到最合適的模型 | 2026-09-14 [Copilot auto model selection 三級 tier：efficiency／balance／intelligence](https://github.blog/changelog/2026-09-14-configure-cost-and-quality-in-copilot-auto-model-selection/)<br>2026-09-29 [Pi 0.99.0 virtual models: per-request model and thinking level](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/virtual-models.md)<br>2026-09-29 [Pi 0.99.0 classifier models](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/llama-cpp.md#classification) |
| 2026-03-23 [script tool support with sandboxed execution](https://github.com/agenvoy/Agenvoy/commit/eb789ef4be)<br>2026-05-14 [script tool scaffolding skill](https://github.com/agenvoy/Agenvoy/commit/33a62c9161)<br>2026-06-05 [script tool runtime metadata](https://github.com/agenvoy/Agenvoy/commit/74ac5bf7eb) | 沙盒工具：自訂 JS / Python 在沙盒內執行 | 2026-09-29 [Pi 0.99.0 codemode: model-written JavaScript in a QuickJS sandbox](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/cli.md#enable-codemode) |
| 2026-04-02 [deferred tool loading with search_tools](https://github.com/agenvoy/Agenvoy/commit/650711b764)<br>2026-05-05 [MCP client adapter with stdio/HTTP transports](https://github.com/agenvoy/Agenvoy/commit/bda9b15a08)<br>2026-06-07 [tool search registry](https://github.com/agenvoy/Agenvoy/commit/679d5544c7)<br>2026-08-08 [MCP OAuth flow](https://github.com/agenvoy/Agenvoy/commit/751e97c541) | 工具按需載入，不全數塞進 context | 2026-09-29 [Pi 0.99.0 built-in MCP + tool_search](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/mcp.md) |
| 2026-04-17 [invoke_subagent tool](https://github.com/agenvoy/Agenvoy/commit/db690a51d4)<br>2026-04-25 [session action logs](https://github.com/agenvoy/Agenvoy/commit/a78ae4e4c1)<br>2026-04-25 [session log streaming endpoint](https://github.com/agenvoy/Agenvoy/commit/78806be270)<br>2026-04-28 [subagent name dispatch](https://github.com/agenvoy/Agenvoy/commit/fb20bab34a) | 呼叫子代理並追蹤其日誌 | 2026-08-03 [Claude Code 跨工作階段傳訊](https://code.claude.com/docs/zh-TW/whats-new/2026-w32) |
| 2026-05-28 [extension tool loading](https://github.com/agenvoy/Agenvoy/commit/d92d37512b)<br>2026-05-28 [extension install and upload skills](https://github.com/agenvoy/Agenvoy/commit/4566ef49ae)<br>2026-05-29 [extension marketplace](https://github.com/agenvoy/Agenvoy/commit/ddc9b02903)<br>2026-06-08 [ext_ extension tools and scaffolding](https://github.com/agenvoy/Agenvoy/commit/2f2ba6e3ae) | 一切皆插件 | 2026-08-13 [DeepSeek Harness 一切皆插件](https://www.deepseek.com/harness/en/) |
| 2026-06-03 [ask_user interruption async resume](https://github.com/agenvoy/Agenvoy/commit/137b322243)<br>2026-06-04 [preserve in-progress action memory across interruptions](https://github.com/agenvoy/Agenvoy/commit/a6b5e98f39)<br>2026-06-29 [pending task resume](https://github.com/agenvoy/Agenvoy/commit/757493e53b)<br>2026-07-03 [write_todo checklist flow](https://github.com/agenvoy/Agenvoy/commit/3b7c69cd05) | 長任務定點恢復 | 2026-08-04 [pi harness v2 in-memory storage](https://github.com/earendil-works/pi/commit/1d0c974713)<br> 2026-08-05 [pi indexed harness recovery queries](https://github.com/earendil-works/pi/commit/591f22a618)<br>2026-08-05 [pi validate harness recovery record logs](https://github.com/earendil-works/pi/commit/a5953d2e15)<br>2026-08-05 [pi harness v2 jsonl backend](https://github.com/earendil-works/pi/commit/651d5d6a53)<br>2026-08-06 [pi atomic writes + torn-tail truncation](https://github.com/earendil-works/pi/commit/a838c069e6)<br>2026-08-14 [pi AgentHarness R3 generation recovery](https://github.com/earendil-works/pi/commit/a606448360)<br>2026-08-14 [pi AgentHarness R4 tool execution](https://github.com/earendil-works/pi/commit/d411d7b05e) |

</details>

## 自動化開發導入進度

生成 → 驗證 → 修正 → 再驗證，由資深開發者定奪。

| 版本 | 範圍 | 狀態 |
| :-- | :-- | :-- |
| v1.5.0 | AI 協作 WebUI（[AI 前後差異](./diff/README.zh.md)） | 已導入 |
| v1.6.4 | AI 協作 TUI | 已導入 |
| v1.7.0 | AgenvoyGuard 擴及全模組（首批：Ghidra 擴充、唯讀指令白名單） | 已導入 |
| 後續版本 | 預設導入 AgenvoyGuard 的 Coding Mode | 規劃中 |

## License

採雙授權：

- **開源授權** — [AGPL-3.0](../LICENSE)。衍生作品與網路服務須以同授權公開原始碼。
- **商業授權** — 供無法滿足 AGPL-3.0 開源義務者使用；僅含軟體授權，客製開發另計。見 [COMMERCIAL.zh.md](./COMMERCIAL.zh.md)。

依 AGPL-3.0 第 7(b) 與 13 條，Web 介面 `Config > System` → `Other` 的 **License** 與 **Source** 卡片（含著作權、無擔保、授權與原始碼連結）可調位或改樣式但須維持顯眼，不得移除或隱藏。商業授權免除此義務。

## Author

有想法就[開 issue](https://github.com/pardnchiu/agenvoy/issues/new)。

<a href="https://github.com/pardnchiu/agenvoy/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=pardnchiu/agenvoy&cache_bust=2026-05-12" alt="Agenvoy contributors" />
</a>

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
