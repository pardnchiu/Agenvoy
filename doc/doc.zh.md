# Agenvoy 本機 AI 助理設定指南：Ollama、工作排程與 MCP 伺服器

最後更新：2027-01-01

> 返回 [README](./README.zh.md)

## 前置需求

- macOS 或 Linux；Windows 經 [WSL](#windows透過-wsl)，Android 經內建 Terminal 或 Termux 的 Ubuntu
- 至少一組模型供應商憑證
- 選用：Telegram／Discord bot token；STT、TTS、圖片生成各需對應模型與憑證
- 從原始碼建置：Go 1.26.12 以上與 C 工具鏈

## 安裝

### 官方安裝程式

```bash
curl -fsSL https://agenvoy.com/scripts/install.sh | bash
agen
```

### Windows（透過 WSL）

以一般權限的 PowerShell 執行：

```powershell
irm https://agenvoy.com/scripts/install.ps1 | iex
```

腳本會啟用 WSL、安裝 Ubuntu 並執行[官方安裝程式](#官方安裝程式)；需要重開機時，重新登入後自動接續。之後登入 Windows 即在背景啟動，桌面的 **Agenvoy CLI** 捷徑可開啟終端機介面。

### Android

Android 15 QPR2／16 以上且有內建 Terminal（Pixel、Galaxy Z Flip 7 等）：開啟**開發人員選項 → Linux 開發環境**，安裝 `curl` 後執行[官方安裝程式](#官方安裝程式)：

```bash
sudo apt update && sudo apt install -y curl
```

其他裝置：在 Termux 以 `proot-distro` 安裝並登入 Ubuntu：

```bash
pkg install proot-distro
proot-distro install ubuntu
proot-distro login ubuntu
```

再安裝 `curl`，執行[官方安裝程式](#官方安裝程式)：

```bash
apt update && apt install -y curl
```

### 從原始碼建置

```bash
git clone https://github.com/pardnchiu/agenvoy.git
cd agenvoy
go build -tags fts5 -ldflags "-X github.com/pardnchiu/agenvoy/internal/runtime.CurrentVersion=dev" -o agen ./cmd/app/
./agen
```

必須 `CGO_ENABLED=1`：`mattn/go-sqlite3`（FTS5）沒有 pure-Go 路徑。

### 使用 Makefile

```bash
make app
```

| Target | 作用 |
| --- | --- |
| `make app` | 停止 daemon → 建置（`HEAD` 在 tag 上時以該 tag 為版本，否則 `(dev)`）→ 安裝到 `~/.local/bin/agen`、重建內建 skill → 啟動 daemon 與 TUI |
| `make app ENABLE_LAN=1` | 同上，另編進 LAN access（build tag `lan`） |
| `make dev` | 同 `make app`，但前端直接讀 `../agenvoy-webui`（`WEBUI_DIR`），改動免重建；含 LAN access |
| `make stop` | 停止 daemon |
| `make update` | 執行內嵌的更新腳本 |
| `make test` | `go test -v -count=1 ./...` |

- 內建 skill 以 `extensions/skills` 重建到 `~/.config/agenvoy/skills/.system`
- script 工具只從 `~/.config/agenvoy/tools` 載入：使用者的在 `script/`，內建的在 `.system/`，同名時內建優先
- 內建 script 工具只有 `ghidra_analyze`，開啟 [App decompiler](#mcp-client) 時才寫入

### 直接執行

```bash
go run ./cmd/app/
```

## 設定

執行期資料存於 `~/.config/agenvoy/`，憑證存於作業系統 keychain。不要把 API key 或 token 寫入專案檔案或 Git。

### 常用憑證

| Keychain 項目 | 用途 |
| --- | --- |
| `OPENAI_API_KEY` | OpenAI 與 OpenAI 音訊模型 |
| `CLAUDE_API_KEY`、`XAI_API_KEY`、`DEEPSEEK_API_KEY`、`MISTRAL_API_KEY`、`NVIDIA_API_KEY` | 對應供應商（`xai` 仍會讀取舊的 `GROK_API_KEY`） |
| `OPENROUTER_API_KEY` | OpenRouter 與其音訊模型 |
| `TYPESAFE_API_KEY` | TypeSafe decision model；於 [TypeSafe Console](https://console.typesafe.ai/keys) 建立 |
| `CLOUDFLARE_API_KEY`、`CLOUDFLARE_ACCOUNT_ID` | Cloudflare，兩者必填；`CLOUDFLARE_GATEWAY_ID` 選填 |
| `TELEGRAM_TOKEN`、`DISCORD_TOKEN` | 聊天機器人 |
| `GEMINI_API_KEY` | Gemini 模型、音訊與語音功能 |
| `OLLAMA-CLOUD_API_KEY` | Ollama Cloud（連字號是名稱的一部分） |
| `COMPAT_<NAME>_API_KEY` | 名為 `<NAME>` 的 OpenAI 相容端點（選填） |

讀取順序：keychain（service `agenvoy`）→ Linux 的 `~/.config/agenvoy/.secrets`（`secret-tool` 不可用時的備援，權限 0600）→ 同名環境變數。

**不使用 API key 的 provider**（由 `/model add` 登入，時限 10 分鐘，`Esc` 取消）

- `copilot`：device code
- `codex`：同時提供瀏覽器與 device code 登入
- `grok`：瀏覽器登入，可貼回授權碼或 callback URL
- `claude-code`、`agy`（Antigravity）：使用本機的 `claude`、`agy` CLI；在 `PATH` 中才會列出

瀏覽器只在有圖形介面時自動開啟；SSH 或無 GUI 的機器請把連結拿到另一台裝置。

**v1.6.0 起的 xAI 前綴**：API key 為 `xai`（原 `grok`），Grok Build OAuth 為 `grok`（原 `grok-oauth`）。`config.json` 的既有名稱不會自動轉換，請先把 `grok@` 改成 `xai@`，再把 `grok-oauth@` 改成 `grok@`。

各 provider 的模型清單快取 15 分鐘，憑證變更時清除。

### 音訊與圖片模型路由

STT、TTS 與圖片模型各自獨立設定：`/model stt`、`/model tts`、`/model image`，選 `disable` 可停用。

- STT／TTS：OpenAI、Gemini、OpenRouter
- 圖片：OpenAI、Codex、xAI、Grok、Gemini、OpenRouter

自 **v0.34.4** 起，Telegram 與 Discord 不再自動以語音回覆語音；仍可用 `generate_audio` 產生音訊再傳送。

### 聊天機器人整合

支援 Telegram 與 Discord，只需 bot token。daemon 主動連線，不需入站連接埠或公開端點。

- **授權**：新對話須輸入驗證碼（5 分鐘內有效），顯示於 daemon log、TUI 與設定的 `admin` 對話
- **執行中的訊息**：併入目前任務（群組須 @bot）
- **`/new <訊息>`**：另開新任務，可含附件；Telegram 也接受 `/new@<bot>`

其他平台除非能帶來明確的安全性改善，否則不在規劃內。

### Runtime 設定

設定檔為 `~/.config/agenvoy/config.json`，手改存檔後即生效。`limits` 只能調高：取設定值與預設值的較大者。

| 設定 | 預設值 | 說明 |
| --- | ---: | --- |
| `limits.max_tool_iterations` | `256` | 單次任務的工具迭代上限 |
| `limits.agent_send_timeout_seconds` | `600` | 模型請求逾時秒數 |
| `limits.max_history_messages` | `16` | 保留的近期訊息數 |
| `limits.max_history_bytes` | `4194304` | 歷史訊息大小上限（位元組） |
| `reply_lang` | `"auto"` | 回覆語言；`auto` 跟隨使用者訊息，請求或 skill 可另外指定 |
| `output_dir` | `""` | 未指定位置時的產出資料夾；空值為 `~/Downloads`，不存在時為 `~/.config/agenvoy/download` |
| `model_tag` | `{}` | 模型 tier，`{"<model>": "S"\|"A"\|"B"\|"C"\|"pass"}`；見[模型 tier](#模型-tier) |
| `net_white_list` | `[]` | `http_request` 可連線的 loopback 或私有位址主機 |
| `readable_path` | `[]` | `read_files`、`find_files` 可免確認讀取的 `$HOME` 外路徑，加進內建的系統與套件位置；須為絕對路徑或以 `~/` 開頭 |
| `decision_model` | `""` | `typesafe@<model>` 或 `openrouter@<model>`；空字串或 `off` 為關閉。見 [Decision model](#decision-model) |
| `read_only_command` | `[]` | 追加的唯讀指令，執行時免確認；比對 `bin`、`bin subcommand` 或 `bin subcommand subcommand` |
| `command_network_disabled` | `false` | `true` 時拒絕 `run_command` 的 `network: true`。`/config` → **Command network** |
| `hook_network_disabled` | `false` | `true` 時 hook 禁網。`/config` → **Hook network** |
| `lan_access_enabled` | `false` | `true` 時對區網提供 API，只有 LAN build 有效；見 [HTTP API 參考](#http-api-參考)。`/config` → **LAN access** |
| `lan_allowlist` | `[]` | 可從區網連線的 IP 或 CIDR；留空為同網段皆可，無效項目略過但限制仍有效。`/config` → **LAN allowlist** |
| `ghidra_enabled` | `false` | 啟用 `script_ghidra_analyze`。`/config` → **App decompiler** |

- **`reply_lang`**：可填 `auto`、`en`、`zh-TW`、`zh-HK`、`zh-CN`、`ja`、`ko`、`es`、`fr`、`de`、`pt`、`it`、`ru`、`vi`、`th`、`id`、`ar` 或任意語言名稱；也決定後續建議、摘要與 Web UI 的語言
- **`output_dir`**：自動展開 `~` 並建立資料夾；無法建立時拒絕，之後失效則退回預設值
- **Config › System**（Web）：語言、輸出資料夾、更新、Security（網路與 LAN 開關）、第三方擴展（Computer use、App decompiler）
- **設定檔損壞**：內建路徑規則照常生效。TUI 詢問是否重置（`y` 把原檔改名為 `config.json.corrupt`），`agen -p` 直接報錯

固定的內建值：

| 常數 | 預設值 | 說明 |
| --- | ---: | --- |
| `MAX_SESSION_TASKS` | CPU 核心數的一半，至少 `3` | 每個 session 的並行任務數，超出則排隊 |
| `MAX_CONCURRENT_SUBAGENTS` | 同上 | 同時執行的 subagent leg，超出則排隊 |
| `MAX_CONCURRENT_TOOLS` | 同上 | 單一回合同時執行的工具呼叫，超出則排隊 |
| `MAX_SUBAGENT_TIMEOUT_MIN` | `30` | subagent 逾時分鐘數 |
| `MAX_RESUME_WAIT_MIN` | `60` | pending 等待回答的分鐘數 |

```json
{
  "limits": {
    "max_tool_iterations": 512,
    "agent_send_timeout_seconds": 900
  }
}
```

### TUI 執行模式

內建 13 個供應商（含 Ollama Cloud），另可使用 `claude-code`、`agy` 與 OpenAI 相容端點。

**本機與自訂端點**

- `/model add` 自動偵測 Ollama（`http://localhost:11434/v1`）與 llama.cpp（`http://localhost:8080/v1`），列在 **Custom** 分頁末端
- 其他 port 或主機由 **Local/Custom** 新增，網址存於 `compats`
- 模型名稱為 `<name>@<model>`，例如 `ollama@gemma3:4b`；舊的 `compat[NAME]@<model>` 自動改寫
- 只送 request body 與 `Authorization: Bearer <key>`，不支援需要私有 header 的端點，例如 opencode Go（`opencode.ai/zen/go/v1`，[2026-09-03 公告](https://x.com/opencode/status/2095410501400289576)起要求 `x-opencode-session`）

**Fast mode**：輸入區為空時按 `Shift+F`，向支援的 provider 要求更快的服務層級；標題列顯示 `[fast]`，只存在於目前行程。

### Agent 選擇與確認路由

**選擇**

- 以 `/<skill_name>` 執行時，Skill 說明會作為選模型的提示；以 `run_skill` 載入時不重新選模型
- 排程的 Skill 以頂層任務執行，可派發 `invoke_subagent`
- 100B 以下的模型使用精簡版 system prompt；`official_guide_enabled` 開啟時加入官方模型指引（預設關閉）

**確認**：回到請求的來源頻道；非 TUI 的確認 5 分鐘後逾時，任務保留為 pending。

| 選項 | 效果 |
| --- | --- |
| **Yes** | 允許這次 |
| **Yes, don't ask again** | 加入 allow rule |
| **Yes, allow this turn** | 本任務剩下的部分套用 auto 規則 |
| **No, skip this** | 跳過這次，可附理由給 agent |
| **Abort task** | 停止並保留 pending |
| **Cancel task** | 停止並刪除 pending |

`run_command` 的確認附 dispatcher model 寫的一句說明；10 秒內沒有回應則不顯示。

### 模型 tier

| Tier | 用途 |
| --- | --- |
| `S` | 最強；寫程式，或要求深度、精確 |
| `A` | 大部分工作的預設 |
| `B` | 主流中階 |
| `C` | 快又便宜，能穩定呼叫工具 |
| `pass` | 只有指定給 session 時使用；不自動分派、不 fallback，點名也不選 |

在 `/model` 對模型按 `t`，或於 **Config › Model › Fallback Priority** 設定；立即生效。未設定時依名稱推斷，例如 `claude-opus` 為 S、`claude-sonnet` 為 A、`claude-haiku` 為 B、`*-mini` 與 `gemma*`／`qwen*` 等開源模型為 C。

| 工作類型 | 涵蓋 | tier 順序 | reasoning |
| --- | --- | --- | --- |
| `code` | 寫、修、測試程式；要求深度或精確 | S>A>B>C | `xhigh` |
| `chat` | 打招呼、短答、翻譯 | B>C>A>S | `none` |
| `fetch` | 用工具取資料並原樣回傳 | C>B>A>S | `low` |
| `research` | 從多個來源蒐集並下結論 | S>A>B>C | `high` |
| `work` | 規劃、審閱、撰寫與其他 | A>S>B>C | `medium` |

**採用時機**

- session 模型為 `auto` 時採用排序；固定模型則不排序、不 fallback
- session reasoning 為 `auto` 時採用上表等級，沒有結果時為 `medium`；請求自帶的等級優先。新 session 預設 `medium`

**同 tier 的順序**

- 訂閱制優先：`claude-code`，其次 `codex`
- 同一模型有多個 provider：`claude-code` → `codex`／`grok`／`agy` → `copilot` → 直接 API → `openrouter`
- 長輸入或 `research` 優先選 `copilot` 以外的 provider，因其 context window 較小
- X 相關請求優先選 `grok`／`xai`（附 `x_search` 工具，由 xAI 計費）；其他需要網路搜尋的請求優先選 `agy`

**失敗處理**：同一模型最多重試 3 次，再依順序換下一個；略過失敗模型的 provider，候選先做 10 秒健康檢查，最多 4 輪。

**Context 上限**：取自 `llm-io.agenvoy.com`（快取 1 小時），`copilot@` 取自 GitHub API（24 小時），未知模型為 128K；達 80% 時開始 compact。

**Subagent**：每條 leg 只做一種工作，必填 `model`；未註冊或 `pass` 的模型會被拒絕。`auto` 依序採用 session 固定模型、dispatcher。`subagent_dispatch` guide 建議比上表低一階的 tier，程式不強制。報告寫入 `~/.config/agenvoy/download/temp-<report_name>.md`。

### Decision model

以不到一秒的時間回答選擇題並附信心值，用來分派請求，並過濾送進主模型的內容。

- **提供者**：`typesafe`（`TYPESAFE_API_KEY`）或 `openrouter`（`OPENROUTER_API_KEY`）；不支援 `cloudflare/clairic`、`respan/span-01*`、`scaledown/classify-1`
- **推薦**：`typesafe@jev-latest`（early access），輸入每十億 token $42、輸出免費（2026-11-11 [模型頁](https://docs.typesafe.ai/models)）；設定步驟與實測見[新手入門](https://agenvoy.com/zh/quickstart)
- **設定**：`/model add` → **API Key** → **TypeSafe** 存入 key，再以 `/model decision` 或 **Config › Model** 的 **Decision** 選擇
- **規則**：逾時 3 秒；除了分派與 skill 清單，信心值須達 0.7。失敗時視同沒有 decision model

| 用途 | 判斷內容 | 沒有回答時 |
| --- | --- | --- |
| 分派 | 工作類型、是否點名模型、是否延續上一則請求；與 dispatcher 模型同時執行，先有效回答者勝出 | 採用 dispatcher 的回答 |
| 監看（`run_command` 的 `background: true`） | 命中錯誤關鍵字的輸出是否真的失敗、是否重複 | 照常回報；每 30 秒最多一次，附最新至多 8 KiB |
| `search_web` | 剔除無關結果 | 保留全部 |
| `fetch_page` | 去除頁面雜訊；20,000 字元內整頁判斷，更長則逐區塊過濾；超過 1 MiB 只檢查前 1 MiB | 回傳完整頁面，最多 1 MiB |
| `read_files` | 16,384 字元內整檔判斷，更長則逐段判斷，無關段落以行號標記取代；`full: true` 跳過 | 回傳完整檔案 |
| `read_history` | 略過無關的 run（16,384 字元以上）；第二次讀取一定回傳 | 回傳全部 |
| Turn context | 只列相關的 skill 與摘要條目；沒有合適工具時提示建工具指南 | 列出全部 |
| Session 摘要 | 合併前移除雜訊對話與過時條目 | 保留全部 |
| Context 超長 | 先移除不需要的工具步驟；保留最新一步與 `write_todo` | 依最舊優先刪減 |

實測：[fetch_page](./decision/fetchPage.zh.md)、[read_files](./decision/readFiles.zh.md)。

分派時收到請求與最近 4 則訊息（每則截至 2,048 字元）。延續請求時沿用前一個模型與 reasoning，記錄保留時間為 `openai`／`codex` 30 分鐘、`gemini` 60 分鐘、其他 5 分鐘。

### 權限模式

| 層級 | 何時套用 | 行為 |
| --- | --- | --- |
| `⏸ safe` | 工作目錄是 `$HOME` 本身、`$HOME` 外、`~/.config/agenvoy` 內或敏感路徑 | 寫入、指令、非唯讀工具與敏感讀取都先詢問 |
| `⏵⏵ auto` | 工作目錄是 `$HOME` 底下的非敏感子目錄；或選 **Yes, allow this turn** | 專案內直接執行，超出專案由安全規則攔下 |
| `⚠ trust` | 手動切換，或以標為 `trust` 的 skill／排程執行 | 除了 `sudo` 全部放行 |

`denied_path` 與 `denied_command` 在任何層級都拒絕。

- **切換**：TUI 按 `Shift+Tab`；Web UI 點擊輸入框右上角的標籤；API 用 `/v1/send` 的 `mode`
- **預設**：依工作目錄決定；Web UI 的選擇依 session 記在 cookie `agenvoy_mode`
- **延續**：模式寫進 pending 與背景 job，恢復與接續時沿用；subagent 繼承

**Trusted skill 與排程**

- 設定：`/skill` 或 `/schedule` → `permission`（TUI）；**Skills** → **Trust** 或 **Schedule** → **Setting schedule**（Web）
- 清單：只有 `~/.config/agenvoy/trust_skill`，排程記為 `scheduler/<name>`
- 套用：請求以該 skill 或排程執行時，含其 subagent；以 `run_skill` 載入的不套用
- 撤銷：內容被修改或排程遭刪除時自動移除，需重新 trust
- **只對內容已逐一確認過的 skill 開啟**：它會不經詢問寫入任意路徑、執行不可逆指令

| 呼叫 | `⏸ safe` | `⏵⏵ auto` | `⚠ trust` |
| --- | --- | --- | --- |
| 唯讀工具、白名單內的唯讀指令 | 執行 | 執行 | 執行 |
| 工作目錄內的寫入與指令，含 `rm` | 確認 | 執行 | 執行 |
| 其他工具、`network: true` | 確認 | 執行 | 執行 |
| 讀取 `$HOME` 內的敏感路徑 | 確認 | 執行 | 執行 |
| 目標在 `$HOME` 內、工作目錄外 | 確認 | 確認* | 執行 |
| 寫入或指令碰到敏感路徑 | 確認 | 確認* | 執行 |
| 不可逆指令 | 確認 | 確認*，allow rule 不能略過 | 執行 |
| `$HOME` 外的路徑（可讀清單除外） | 密碼 | 密碼 | 執行 |
| `sandbox: false` | 密碼 | 密碼 | 執行 |
| `sudo` | 密碼 | 密碼 | 密碼 |

\* 有 [decision model](#decision-model) 且有把握判為低影響時直接執行；否則詢問。

執行或核准後，路徑在 daemon 存續期間對該 session 有效。`download_file`、`generate_image`、`generate_audio` 的 `output_file` 與寫入同規則；以相對路徑落在輸出資料夾時免確認。

**不可逆指令**

- Git：`git reset --hard`、`git clean`、force push、刪除遠端分支、`gh pr merge`、寫入型 `gh api`
- 基礎設施：`terraform`／`tofu`／`pulumi`／`cdk`／`kubectl`／`helm` 的套用與刪除，雲端 CLI 的刪除／部署／IAM 變更
- 部署：`firebase`、`vercel`、`netlify`、`wrangler`、`fly`、`serverless`
- 資料：資料庫 migration、破壞性 SQL
- 外洩與遠端執行：下載後接直譯器、同時連網與讀取密鑰、上傳敏感檔案

判斷只看工具參數，看不到腳本內部的行為。

### 受限路徑與受限指令

| 類別 | 範圍 | 處理 |
| --- | --- | --- |
| 禁止 | 內建清單（Agenvoy 歷史與頻道授權、瀏覽器、郵件、密碼管理器、其他 CLI 憑證）與 `denied_path`、`denied_command` | 一律拒絕，核准也解不開 |
| 唯讀 | `~/.config/agenvoy`（`download` 除外）與執行中的 `agen` | 可讀，不可寫入、搬移或刪除；skill 只能經 `write_skill` 修改 |
| 敏感 | 金鑰與憑證檔、`.git`、`.claude`、shell 啟動檔、`.mcp.json`；以 `sensitive_path` 擴充 | 需確認 |
| `$HOME` 外 | 系統與套件位置及 `readable_path` 可免確認讀取 | 其餘需系統密碼 |
| 提權 | argv `['sudo', ...]`、`sandbox: false` | 需系統密碼 |

- **密碼**：由 daemon 驗證，在 `sudo` 有效期間不重複詢問；錯誤可重試。這類確認不提供 **Yes, don't ask again** 與 **Yes, allow this turn**
- **頻道**：Telegram 與 Discord 無法輸入密碼，會引導至本機 TUI 或 Web UI；區網裝置可在 Web UI 核准
- **`$HOME` 外寫入**：agent 在該次呼叫附上 `write_paths`，核准後才放行；沒有對應的使用者設定
- **沙箱只限制寫入**：`run_command` 讀得到系統允許的路徑，但 argv 指向 `$HOME` 外且不在可讀清單的路徑時，不套用唯讀白名單
- **沙箱無法啟動**：缺少 `bwrap` 或被 AppArmor 擋下（如 Ubuntu 24.04）時，以 `[Unavailable] sandbox:` 拒絕並附設定指令；hook 則略過
- **密鑰遮蓋**：工具輸出依 `configs/jsons/secret_patterns.json` 遮成前後三字元加 `********`，較短的值遮更多，私鑰區塊整段遮蓋。需要金鑰的指令請在同一次 `run_command` 內讀取並使用（`set -a; . ./.env; set +a; curl ...`）；參數含遮罩值時拒絕

### MCP Client

在 `~/.config/agenvoy/mcp.json` 登錄 stdio 或 streamable HTTP server：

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

- `args`、`env`、`headers` 內的 `${VAR}` 會展開；`Authorization` 沒有 scheme 時補上 `Bearer `
- 其他欄位：`env`（stdio）、`auth: "oauth"` 與 `oauth_client_name`（HTTP）
- 工具清單變更時自動重新註冊（通知加每 60 秒輪詢）；server instructions 加入 system prompt
- agent 可用 `write_mcp`（`mode=add|patch|remove|reconnect`）管理；它新增的 stdio server 以你的身分在沙箱外執行，`⏸ safe` 下需確認

**Connector**：`/connector` 或 Web UI 的 **Config › Connector** 一步加入 12 個託管服務：GitHub、Cloudflare、Postman、Hugging Face、Notion、Linear、Sentry、Vercel、Supabase、Neon、PlanetScale、Stripe。加入後開始 OAuth 登入，移除時清除憑證。

> **內建的 GitHub OAuth client secret 可從執行檔讀出，這是刻意的設計。** 桌面程式藏不住 client secret，官方的 `gh` 也[直接內嵌](https://github.com/cli/cli/blob/trunk/internal/authflow/flow.go)。單靠它讀不到使用者資料，還需要該使用者的授權碼或 token。

**Computer use**：以 [CuaDriver](https://cua.ai/cua-driver) 操控桌面 App。

- 開啟：`/config` → **Computer use**，或 **Config › System › 第三方擴展**；支援 macOS 與 Linux，不支援 WSL
- 安裝：缺少或版本過舊（Linux）時，下載固定版本並核對 SHA-256，上限 10 分鐘；關閉時只移除 server，不解除安裝
- macOS：需要「輔助使用」與「螢幕錄製」權限，執行 `cua-driver permissions grant`
- Linux：需要圖形桌面，否則回報 `[Unavailable] graphical session`；自動設定 KDE 與 GNOME 45–49 的 Wayland 視窗擷取，GNOME 可能要重新登入
- GNOME 50 以上（Ubuntu 26.04、Fedora 44 起）暫時無法正常使用（[GitHub issue #3985](https://github.com/trycua/cua/issues/3985)）
- 行為：能用檔案、CLI、API 完成就不碰 GUI；預設在背景操作，失敗才改用前景，並先取得同意

**App decompiler**：以 [Ghidra](https://github.com/NationalSecurityAgency/ghidra) 逆向分析本機執行檔（ELF、Mach-O、PE、韌體）。

- 開啟：`/config` → **App decompiler** 或同一 Web 區塊；支援 macOS 與 Linux，需要 `python3`
- 安裝：以 `brew install --formula ghidra` 在背景安裝，上限 60 分鐘。macOS 須先有 Homebrew；Linux 會自動安裝，可能要求系統密碼，且不能以 root 執行
- 自備版本：設定 `GHIDRA_INSTALL_DIR` 與 `JAVA_HOME`
- 產出：`script_ghidra_analyze` 輸出 Markdown 報告（檔案資訊、區段、匯入匯出、字串、函式與反編譯 C），預設寫到工作目錄的 `<執行檔名稱>.ghidra.md`
- 關閉時移除該工具，保留 Ghidra

**作為 MCP server**：`agen` 的 stdin 不是 TTY 時啟動。寫入其他 agent 的設定檔即可使用——Claude Code 用 `~/.claude.json`、OpenCode 用 `~/.config/opencode/opencode.jsonc`、Codex 用 `~/.codex/config.toml`：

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

### 生命週期 Hook

在任務固定時間點執行的 Python 或 JavaScript 腳本，可中止任務。

- 位置：`~/.config/agenvoy/hooks/<state>.py` 或 `<state>.js`，兩者都有時執行 `.py`；不讀工作目錄
- 管理：請 agent 建立，或用 TUI 的 `/hook`、Web UI 的 **Hooks**

| State | 執行時機 | stdin 欄位 | `success: 0` 時 |
| --- | --- | --- | --- |
| `before_user_send` | 新請求執行前 | `session`、`task_hash`、`input`、`time` | 取消任務 |
| `before_tool_call` | 每次工具呼叫前 | `session`、`task_hash`、`tool_name`、`tool_args`、`input_totals`、`output_totals`、`hit_totals`、`time` | 該次呼叫失敗，任務繼續 |
| `after_tool_call` | 工具呼叫成功後 | 同上，另加 `tool_result`、`input_tokens`、`output_tokens`、`hit`、`during_ms` | 保留結果並把原因交給模型，任務繼續 |
| `after_tool_error` | 工具呼叫失敗後 | `session`、`task_hash`、`tool_name`、`tool_args`、`error`、`time` | 停止任務 |
| `after_ask_user` | `ask_user` 取得回答後；恢復 pending 時取代 `before_user_send` | `session`、`task_hash`、`answers`（`[{question, answer}]`）、`time` | 停止任務 |
| `before_task_done` | 任務結束前 | `session`、`task_hash`、`input`、`result`、`input_totals`、`output_totals`、`hit_totals`、`during_ms`、`time` | 把原因交回 agent 修正後再檢查，最多 3 次 |
| `after_task_done` | 任務完成後，在背景執行 | 同上 | 忽略 |
| `after_task_cancel` | 使用者取消後 | `session`、`task_hash`、`input`、`error`、`input_totals`、`output_totals`、`hit_totals`、`time` | 忽略 |

- **環境**：與 `run_command` 同一個沙箱，工作目錄為任務的工作目錄，時限 30 秒（`before_task_done`、`after_task_done` 為 5 分鐘），預設允許網路
- **輸出**：stdout 最後一行須為 `{"success": 1|0, "debug": "...", "error": "..."}`；`debug` 顯示在 TUI 與 Web 對話，其餘輸出寫入 daemon log
- **失敗**：崩潰、逾時或格式不符時略過該 hook 並顯示 `<state>: skipped: <錯誤>`，任務繼續

### 生成 Skill、Script tool 與 Hook

agent 先以 `read_guides` 讀對應 guide，再寫入。每次寫入後自動檢查格式，回傳 `valid: <path>`，或 `invalid: <path>` 加上所有問題；以 `mode=patch` 修到 valid，最後實際執行一次。

| 類型 | guide | 格式要求 | 執行測試 |
| --- | --- | --- | --- |
| Skill | `skill_generate` | `SKILL.md` 有 `name`（hyphen-case，等於目錄名）與 `description`（不超過 1024 字、不含角括號） | 每支腳本以 `run_command` 測正常與錯誤輸入 |
| Script tool | `tool_generate` | `tool.json` 的 `name` 為 snake_case 且等於目錄名、`parameters` 合理、腳本存在 | `test_script`，失敗則修正，最多 3 次 |
| Hook | `hook_generate` | 讀取 stdin、回傳 `success`／`debug`／`error`、通過語法檢查 | `test_script`，直到回傳預期的 `success` |

- 優先沿用既有 skill 與工具；script tool 只在沒有免金鑰的公開 API 時建立
- `write_skill` 的 `mode=copy` 從其他位置複製整個 skill 目錄

```mermaid
graph TB
    Guide[read_guides：skill_generate／tool_generate／hook_generate] --> Write[write_skill／write_tool／write_hook：write 或 patch]
    Copy[write_skill mode=copy] --> Check
    Write --> Check{格式檢查}
    Check -- invalid，列出所有問題 --> Patch[mode=patch]
    Patch --> Check
    Check -- valid --> Run[實際執行一次：skill 腳本用 run_command，tool 與 hook 用 test_script]
    Run -- 輸出不符 --> Patch
    Run -- 輸出符合 --> Done[回覆或呼叫新工具]
```

### Session 分類

| 前綴 | 來源 |
| --- | --- |
| `cli-` | 本機 CLI |
| `tg-`／`dc-` | Telegram／Discord |
| `chat-` | Web／API |
| `temp-` | 短期工作，不列入 `/session` |

`self_id` 為唯一的別名：小寫，最多 32 個 ASCII 字母、數字、`_` 或 `-`。舊版的 `bot.json`、`status.json` 自 v1.1.2 起不再自動遷移。

## 使用方式

### 啟動 TUI

```bash
agen
```

直接輸入文字即在目前 session 執行；輸入 `/` 開啟指令選單，也包含已安裝的 skill 與排程。

| 指令 | 用途 |
| --- | --- |
| `/model` | 分頁：**model**（Enter 套用、`d` 移除、`t` 設 tier、`w`／`s` 調整 fallback 順序）、**reasoning**、**dispatch**、**summary**、**decision**、**image**、**stt**、**tts**；`/model add` 新增 provider，`/model <分頁名>` 直接開啟 |
| `/mcp` | 新增、登入、重連、移除（`d`）server，並以 `tools` 設定免確認工具；`connector` 分頁也可用 `/connector` 開啟 |
| `/session` `/new` | 切換、刪除（`d`）或建立 session；`/session name\|id\|role` 編輯目前 session |
| `/compact` `/reset` | `summary` 檢視摘要；`compact` 移除冗餘對話；`reset` 重設（`summary` 保留摘要、`all` 一併清除） |
| `/tool` | script 工具：`enter` 切換 `allow`／`ask`、`o` 開啟資料夾、`d` 移到垃圾桶。`tool.json` 設 `always_allow` 者須改該檔；內建工具由 `/config` 關閉 |
| `/skill` | `permission`：切換 `trust`／`ask`、`o` 開啟資料夾、`d` 刪除；`system`：勾選官方 skill；`source`：選擇外部來源（`claude`、`codex`、`copilot`、`opencode`、`agents`） |
| `/role` | 管理 role（標題＋描述） |
| `/channel` | 啟用或停用 `telegram`／`discord`；`d` 撤銷已授權對話 |
| `/config` | 登入時啟動、語言、輸出資料夾、channel admin、official guide、command network、hook network、LAN access、LAN allowlist、computer use、app decompiler |
| `/schedule` | `schedule`：`enter` 立即執行、`d` 刪除；`permission`：切換 `auto`／`trust`。新增或編輯請交代 agent |
| `/pending` | 恢復或移除（`d`）中斷的任務 |
| `/background` | 跟隨背景工作的輸出 |
| `/hook` | `enter` 開啟、`d` 移到垃圾桶；`(primary)` 為實際執行的檔案。見[生命週期 Hook](#生命週期-hook) |
| `/resume` `/log` `/usage` | 重載對話；即時檢視 `daemon.log`；查看 token 用量（24h／7d／28d） |
| `/key` | 編輯或刪除（`d`）憑證 |
| `/update` | 停止 daemon、更新並離開 |
| `/clear` `/exit` `/quit` | 清除可見對話；離開 TUI（daemon 繼續執行） |
| `/<skill>` `/sched-<name>` | 執行 skill 或排程 |

輸入區為空時的快捷鍵：

| 按鍵 | 動作 |
| --- | --- |
| `Shift+W` / `Shift+S` | 切換 session 模型 |
| `Shift+A` / `Shift+D` | 切換 reasoning 等級 |
| `Shift+F` | 切換 fast mode |
| `Shift+U` | 顯示目前 provider 的剩餘額度；模型為 `auto` 時選擇 provider |
| `Shift+G` | 切換是否載入工作目錄的 `CLAUDE.md`／`AGENTS.md` |
| `Shift+Tab` | 切換[權限模式](#權限模式)；沒有任務執行時可用 |

**`esc`**

- 彈出視窗：回上一頁；確認、密碼與 `ask_user` 視窗須選擇選項
- 任務執行中：尚無輸出時直接取消，否則選 **No**／**Yes cancel**／**Pause keep pending**
- 沒有任務但有背景任務：列出可取消的背景任務

**任務**

- 執行中只能送一般文字，會併入目前任務
- 取消會結束任務並在歷史留下 `[Canceled]`；暫停、**Abort task**、逾時與視窗關閉則保留 pending
- 狀態列顯示 `Connecting` 時，訊息、Skill 與 `/pending` 不會送出

**顯示**：支援的終端機可點擊連結，其他則顯示為「文字 (網址)」；外部文字的控制字元會先移除。Linux 的 `sudo` 可能先等待指紋。

### 管理 daemon

```bash
agen stop
agen update
```

執行 `agen` 時自動啟動 daemon。

### 單次執行

```bash
agen -p "摘要這次 diff" --stream
git diff | agen -p "" --allow-edit -m auto -r high
```

以新的 `temp-` session 執行一則 prompt 並印出回覆，不跳確認；`-p` 為空時從 stdin 讀取。

| 旗標 | `/v1/send` 欄位 | 預設 |
| --- | --- | --- |
| `-m`, `--model` | `model` | `auto` |
| `-r`, `--reasoning` | `reasoning` | `medium` |
| `--stream` | `stream` | 關閉 |
| `--work-dir` | `work_dir` | 當前目錄 |
| `--allow-edit` | `enable_edit` | 關閉（唯讀） |
| `--skip-sandbox` | 無 | 關閉；**非常危險**：可不經確認使用 `sudo`、`$HOME` 外路徑與 `sandbox: false` |

`--stream` 把回覆串流到 stdout，模型、工具與 thinking 印到 stderr。錯誤 exit 1，取消 exit 130。prompt 請加引號。

### stdin MCP Server

stdin 不是終端機時，啟動 newline-delimited JSON-RPC MCP server：

```bash
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' | agen
```

支援 `initialize`、`notifications/initialized`、`notifications/cancelled`、`tools/list`、`tools/call` 與 `ping`。

### Web 與檔案回應顯示

- **檔案傳送**：回覆中的 `[SEND_FILE:...]` 標記供頻道傳檔，Web 不顯示；Telegram 與 Discord 只送出允許讀取的檔案
- **渲染**：`chartjs` 圖表、`mermaid` 圖、KaTeX 數學與語法高亮，無法解析時顯示原始碼；Telegram 與 Discord 只收 markdown
- **模型與 reasoning**：存在瀏覽器 cookie（`agenvoy_model`、`agenvoy_reasoning`），不寫入 session
- **頁面**：`/monitor/<tab>`（`usage`、`history`、`lessons`、`details`、`daemon`）、`/config/<tab>`（`model`、`connector`、`keychain`、`system`）、`/features/<tab>`（`roles`、`schedule`、`tools`、`skills`、`hooks`）
- **資源**：第三方檔案依 `vendor.json` 核對 `sha384` 後存到 `~/.config/agenvoy/vendor`；不符時中止同步

v1.3.4 改版比較見 [Web UI 介面差異比較](diff/README.zh.md)。

### HTTP API

固定監聽 `127.0.0.1:17989` 與 `[::1]:17989`：

```bash
curl --fail-with-body -sS \
  -H 'Content-Type: application/json' \
  -d '{"content":"列出目前可用工具","persist":false}' \
  http://127.0.0.1:17989/v1/send
```

## 命令列參考

| 指令 | 語法 | 說明 |
| --- | --- | --- |
| TUI | `agen` | 開啟 TUI |
| 停止 | `agen stop` | 停止 daemon |
| 更新 | `agen update` | 更新至最新版；移除舊的 `/usr/local/bin/agen`，LAN build 維持 LAN build |
| 單次執行 | `agen -p <prompt> [flags]` | 見[單次執行](#單次執行) |
| Daemon | `agen --daemon` | 直接啟動 daemon |
| MCP | 非 TTY stdin 的 `agen` | 提供 MCP JSON-RPC |

## HTTP API 參考

**存取規則**（不符回 403）

- `Host` 只收 `localhost`、`127.0.0.1`、`::1`
- 標示 **local** 的 endpoint 只收本機來源
- 寫入請求的 `Origin` 須為 loopback；`/v1/send` 只收 `Content-Type: application/json`（否則 415）

**LAN access**

- 只在 LAN build 提供：`make app ENABLE_LAN=1`、`make dev` 與檔名結尾為 `-lan` 的 release
- 開啟 `lan_access_enabled` 後，另在各私有或 IPv4 link-local 網卡位址監聽 `17989`，並接受這些子網的 IP
- 同網段裝置可免密碼使用 API，含 **local** endpoint，只應短暫開啟；以 `lan_allowlist` 限制來源
- 從區網核准需要 `password` 的呼叫時，每次都要輸入密碼，連續錯 3 次鎖 15 分鐘；`sudo` 免密碼或 daemon 以 root 執行時拒絕

**Agent 執行**

| Method | Path | 說明 |
| --- | --- | --- |
| `POST` | `/v1/send` | 執行 Agent，欄位見下表 |
| `GET` | `/v1/info/version` | `{version, dev}` |
| `GET` | `/v1/i18n` | Web UI 字典 `{lang, dict}`；`reply_lang` 為 `auto` 時取 `?lang=` |
| `GET` | `/v1/log` | SSE。預設送 daemon log（只給 loopback）；`?sessions=a,b` 加上 session 事件，`replay=0` 略過回放，`daemon=0` 去掉 daemon log。遠端必須帶 `sessions` |
| `GET` | `/v1/voice/live` | **local** — Gemini Live 語音 WebSocket；缺少 `GEMINI_API_KEY` 時以 4401 關閉 |
| `GET` | `/v1/mcp/tools` | 已連線 MCP server 的工具 |

`/v1/send` 欄位：

| 欄位 | 說明 |
| --- | --- |
| `content` | 必填；空值回 400 |
| `stream` | `true` 回 SSE |
| `session_id`、`persist` | 未帶 `session_id` 時建立 `temp-`，`persist:true` 為 `chat-`；該 session 執行中則併入目前任務，回 `{session_id}` |
| `model`、`reasoning` | 只作用於這次；`model` 為 `auto` 時交給 dispatcher，未帶則用 session 設定 |
| `work_dir`、`skill`、`rule` | 工作目錄、執行的 skill、額外系統指示 |
| `task_hash` | 接續仍有背景 job 的 pending 任務 |
| `exclude_tools` | 排除的工具 |
| `enable_edit` | 帶上即不跳確認；非 `true` 時唯讀 |
| `enable_markdown` | `false` 要求純文字回覆（預設 `true`） |
| `mode` | [權限模式](#權限模式)：`0` safe（預設）、`1` auto、`2` trust；其他值回 400 |

- 帶 `enable_edit` 或沒有網頁確認 listener 時不跳確認：一律留在沙箱，不提供 `ask_user`、`store_secret` 與背景工具，並清除先前的路徑授權；被擋的呼叫回傳放行方式
- `mode:2` 跳過所有確認並可離開沙箱；任何連得到 loopback 的程式都能送出，包括沙箱內可連網的程式

**模型**

| Method | Path | 說明 |
| --- | --- | --- |
| `GET` | `/v1/models` | 已註冊模型，含 `auto` |
| `POST` `DELETE` | `/v1/models` `/v1/models/*name` | **local** — `{prefix, models}` 整組取代該 prefix 的模型，回 `{ok, added, removed}`；`DELETE` 移除單一模型，使用中的 session 改為 `auto` |
| `GET` `POST` | `/v1/model` | **local** — `dispatcher`、`summary`、`image`、`decision`、`stt`、`tts`。`GET` 另回可用選項；`POST` 為部分更新，空字串清除，無效值拒絕 |
| `GET` | `/v1/model/audio` | **local** — `stt_options`、`tts_options` |
| `GET` `POST` | `/v1/model/priority` | **local** — fallback 順序；`GET` 另回 `tiers`、`tier_options`，`POST` `{models}` 把列出的移到最前 |
| `POST` | `/v1/model/tier` | **local** — `{model, tier}`；`""` 清除 |

**Session**

| Method | Path | 說明 |
| --- | --- | --- |
| `GET` | `/v1/sessions` | 清單與狀態；`?filter=all\|active\|permanent\|temporary` |
| `GET` | `/v1/usage` | **local** — 全部 session 的 24h／7d／28d 用量，含 `elapsed_ms`、`output_tps` |
| `POST` | `/v1/session` | **local** — `{prefix}`，預設 `cli-` |
| `GET` `POST` `DELETE` | `/v1/session/:id` | **local** — `self_id`、`name`、`role`、`model`、`reasoning` 等；`POST` 為部分更新，`self_id` 重複回 409。`GET` 可加 `?chat=1`（action log）與 `?usage=1`；`DELETE` 移除所有資料 |
| `GET` | `/v1/session/:id/task` | 可恢復的 pending，不含執行中的 |
| `GET` | `/v1/session/:id/task/:task_hash/questions` | pending 的問題 |
| `POST` | `/v1/session/:id/task/:task_hash/resume` | 回答並恢復 |
| `DELETE` | `/v1/session/:id/task/:task_hash` | 捨棄 pending |
| `POST` | `/v1/session/:id/cancel/:task_hash` | 取消任務並移除 pending；不在執行中時回 `cancelled:false, stale:true` |
| `POST` | `/v1/session/:id/confirm/:confirm_hash` | `{approve, remember?, allow_turn?, abort?, cancel?, reason?, password?}`；密碼錯誤或鎖定中 401、已處理或逾時 410 |
| `POST` | `/v1/session/:id/memory` | **local** — `action`：`summary` 重建摘要、`compact` 丟掉舊訊息、`reset` 清空（必帶 `mode`：`summary` 保留摘要、`all` 全清） |
| `POST` | `/v1/session/:id/followup` | **local** — 產生後續建議與標題 `{title, suggests}` |
| `GET` | `/v1/session/:id/task/history` | **local** — 已完成的任務；`?keyword=` 過濾 |
| `GET` | `/v1/session/:id/task/:task_hash/history` | **local** — 單一任務的 action 紀錄 |

**Channel**

| Method | Path | 說明 |
| --- | --- | --- |
| `GET` | `/v1/channel` | **local** — `telegram`、`discord` 狀態與 `admin` 設定 |
| `POST` | `/v1/channel/telegram` `/v1/channel/discord` | **local** — `{action:"enable"\|"disable", token?}`；不先驗證 token，daemon 自動重連 |
| `GET` | `/v1/channel/:channel/chats` | **local** — 已授權對話 |
| `DELETE` | `/v1/channel/:channel/chat` | **local** — `{id}`；撤銷授權 |
| `POST` | `/v1/channel/admin` | **local** — `{value:"tg@<chatID>"\|"dc@<channelID>"\|""}`；驗證碼轉發目標，空字串清除 |

**檔案與憑證**

| Method | Path | 說明 |
| --- | --- | --- |
| `GET` | `/v1/file` | **local** — 讀取 home 內的檔案；denied 與敏感路徑一律 403 |
| `GET` | `/v1/file/open` | **僅限 loopback** — 以預設程式開啟 `?path=`；敏感路徑或 `reveal=true` 改開所在資料夾 |
| `GET` | `/v1/file/locate` | **local** — 依檔名搜尋（`name`，可選 `dir=1`、`child`、`size`、`mtime`） |
| `GET` | `/v1/workdir` | **local** — 驗證 `?path=` 並回傳絕對路徑 |
| `GET` | `/v1/workdir/list` | **local** — 列出 `?path=` 底下可選的資料夾，限 `$HOME` 內 |
| `DELETE` | `/v1/key` | **local** — 刪除 `?key=`；沒有讀取端點 |
| `GET` `POST` | `/v1/keys` | **local** — 列出名稱，或以 `{key, value}` 寫入 |

**Provider**

| Method | Path | 說明 |
| --- | --- | --- |
| `GET` | `/v1/providers` | **local** — provider 與可用操作 |
| `GET` | `/v1/providers/quota` | **local** — 剩餘額度（`claude-code`、`agy`、`agy-claude`、`codex`、`grok`、`copilot`）或餘額（`openrouter`、`deepseek`）；快取 3 分鐘，`?refresh=1` 重讀 |
| `GET` | `/v1/model/quota?model=<name>` | **local** — 單一模型的最新額度，如 `61%/40%` 或 `$12.34` |
| `POST` | `/v1/provider/:provider/key` | **local** — `{api_key}`；`cloudflare` 另需 `account_id`，可選 `gateway_id`；`compat` 為 `{name, url, api_key?}` |
| `GET` | `/v1/provider/:provider/oauth` | **local** — SSE 登入：送出 `url`、`user_code`、`device_url`，結束為 `{done, ok, error?}` |
| `POST` | `/v1/provider/:provider/oauth/code` | **local** — `{code}`；僅 `grok`，貼回授權碼或 callback URL |
| `DELETE` | `/v1/provider/:provider/oauth` | **local** — 清除 `codex`、`copilot`、`grok` 登入 |
| `GET` | `/v1/provider/:provider/models` | **local** — `{models, windows}`，`windows` 為 context 大小；快取 15 分鐘 |
| `GET` | `/v1/provider/:provider/console` | **local** — 轉到主控台：`?page=key` 或 `plan` |

**MCP**

| Method | Path | 說明 |
| --- | --- | --- |
| `GET` `POST` | `/v1/mcp` | **local** — 列出或新增 server |
| `POST` | `/v1/mcp/remove` | **local** — 移除 server |
| `GET` | `/v1/mcp/status` | **local** — 連線狀態 |
| `POST` | `/v1/mcp/reconnect` | **local** — 全部重連並重新註冊工具 |
| `GET` | `/v1/mcp/oauth?name=X` | **local** — SSE 登入，10 分鐘逾時，斷線即中止 |
| `POST` | `/v1/mcp/oauth/callback` | **local** — `{name, url}`；瀏覽器連不到 `localhost:17988` 時貼回 redirect URL |
| `POST` | `/v1/mcp/oauth/client` | **local** — `{name, client_id, client_secret?, redirect_uri?}`；供拒絕動態註冊的 server 使用，`redirect_uri` 預設 `http://localhost:17988/callback` |
| `DELETE` | `/v1/mcp/oauth` | **local** — `{name}`；清除 token 與 client |
| `GET` | `/v1/mcp/connectors` | **local** — 預設 connector 與加入、登入狀態 |
| `POST` | `/v1/mcp/connector` | **local** — `{name, client_secret?}`；`needs_secret` 為 true 時才需 secret |
| `POST` | `/v1/mcp/connector/remove` | **local** — `{name}`；移除並清除憑證 |

**Rule、工具與 Skill**

| Method | Path | 說明 |
| --- | --- | --- |
| `GET` | `/v1/roles` | **local** — 列出 role |
| `GET` | `/v1/role/*name` | **local** — 讀取 role |
| `POST` `PATCH` `DELETE` | `/v1/role` | **local** — 建立、更新（可帶 `rename`）、刪除 |
| `GET` | `/v1/tools` | **local** — script 工具與 `allowed`、`always_allow` 狀態 |
| `GET` | `/v1/tool/*name` | **local** — 單一工具與檔案內容；略過 symlink、受限路徑、非 UTF-8 與超過 1 MiB 的檔案 |
| `POST` | `/v1/tool/allow` | **local** — `{name}`；切換免確認，設了 `always_allow` 時回 409 |
| `POST` | `/v1/tool/:tool_name` | **僅限 loopback** — 以 JSON 參數直接執行單一工具，不經 agent，回 `{result}`；需要確認的呼叫（`sudo`、`sandbox: false`、`$HOME` 外與敏感路徑）回 403 |
| `GET` | `/v1/skills` | **local** — 列出 skill |
| `GET` | `/v1/skill/*name` | **local** — 讀取 skill |
| `DELETE` | `/v1/skill` | **local** — 移除 skill |
| `GET` | `/v1/hooks` | **local** — 八個 state 與其檔案，`primary` 為實際執行者 |
| `GET` | `/v1/hook/*name` | **local** — 單一 state 的內容；不存在的檔案帶範例 |
| `PUT` | `/v1/hook` | **local** — `{name, ext, content}` |
| `DELETE` | `/v1/hook` | **local** — `{name, ext}`；移到 `hooks/.Trash` |

**排程與自動化**

| Method | Path | 說明 |
| --- | --- | --- |
| `GET` | `/v1/schedule` | **local** — 週期與單次排程；`?type=` 篩選 |
| `GET` | `/v1/schedule/*skill` | **local** — `name`、`body`、`files` |
| `POST` `PATCH` | `/v1/schedule` | **local** — 建立（同名 409）或更新（不存在 404）；切換 type 時刪除另一邊的排程 |
| `DELETE` | `/v1/schedule` | **local** — `{skill, type?}`；沒有其他綁定時 skill 移到 .Trash |
| `POST` | `/v1/schedule/run` | **local** — `{session_id, skill}`；立即執行，回 202 |

建立與更新的 body：`{type, name, content, expressions[], session_id?}`。`name` 須符合 `[A-Za-z0-9_-]{1,64}`；`expressions` 在 `type=cron` 時為 cron 字串，`type=task` 時為未來時間。

**白名單**

| Method | Path | 說明 |
| --- | --- | --- |
| `GET` `POST` | `/v1/allowlist` | **local** — `GET` 回 `skill` 與 `tool` 清單，`?prefix=` 篩選工具。`POST` 以 `{skill: {name}}`、`{schedule: {name}}` 切換信任，或以 `{tool: {prefix, entries}}` 取代該前綴的項目 |

**設定**

| Method | Path | 說明 |
| --- | --- | --- |
| `GET` `POST` | `/v1/config/startup` | **local** — `{enable}`；登入時啟動，下次登入生效。`enabled` 為設定值，`installed` 為 unit 檔是否存在 |
| `GET` `POST` | `/v1/config/system` | **local** — `{reply_lang}` 與語言選項 |
| `GET` | `/v1/config/reply_lang` | **local** — `{reply_lang, name, directive}`，供 prompt 使用 |
| `GET` `POST` | `/v1/config/output_dir` | **local** — `{output_dir}`；`resolved` 為實際資料夾 |
| `GET` `POST` | `/v1/config/official_guide` | **local** — `{enable}`；官方模型指引 |
| `GET` `POST` | `/v1/config/skill_source` | **local** — `{disabled:[...]}`；停用外部 skill 來源 |
| `GET` `POST` | `/v1/config/security` | **local** — `command_network`、`hook_network`、`lan_access`、`lan_allowlist`；非 LAN build 設定 LAN 回 403 |
| `GET` `POST` | `/v1/config/computer_use` | **local** — `{enable}`；背景安裝，以 `GET` 輪詢進度。不支援回 400，另一開關進行中回 409 |
| `GET` `POST` | `/v1/config/ghidra` | **local** — 同上；Linux 安裝 Homebrew 需要權限時另帶 `password`，否則回 401 |
| `GET` | `/v1/system/update` | **local** — `{version, latest, update_available}`；取不到 release 回 502 |
| `POST` | `/v1/cmd/update` | **local** — 開啟終端機執行 `agen update`；無法開啟回 501 |

**查閱**

| Method | Path | 說明 |
| --- | --- | --- |
| `GET` | `/v1/torii/error` | **local** — 工具錯誤記憶；`keyword` 搜尋，`tool`、`limit` 篩選 |
| `PATCH` | `/v1/torii/error` | **local** — `{id, action}` |
| `GET` | `/v1/daemon` | **local** — 近 28 天的 `daemon.log`；`from`／`to`（`yyyy-MM-dd-HH-mm`）與 `keyword` 過濾 |

## 工具參考

相關動作以 `mode` 參數區分。標 † 的工具在 `⏸ safe` 下需確認。

| 分類 | 工具 | 用途 |
| --- | --- | --- |
| 工具系統 | `find_tools` | 搜尋工具並取得 schema（`mode=search\|list`） |
| | `run_tool` | 執行清單中的工具；`claude-code` 與 `agy` 不提供 |
| | `write_tool` † | 建立、修改或移除 script 工具（`mode=write\|patch\|remove`） |
| | `test_script` | 在沙箱內以 JSON stdin 執行 `.py` 或 `.js`，上限 5 分鐘 |
| Skill | `run_skill` | 載入 skill |
| | `write_skill` † | 建立、修改、移除或複製 skill（`mode=write\|patch\|remove\|copy`）；改到已 trust 的 skill 會撤銷 trust |
| Hook | `write_hook` † | 建立、修改或移除 hook；預設 Python |
| MCP | `write_mcp` † | 新增、修改、移除或重連 server（`mode=add\|patch\|remove\|reconnect`） |
| 排程 | `find_schedules` | 列出本 session 的排程（`target=task\|cron\|all`） |
| | `write_schedule` † | 綁定、改期或取消排程（`mode=write\|patch\|remove`） |
| 檔案 | `find_files` | 列目錄、glob、內容搜尋（`mode=list\|glob\|search`）；search 每頁 256 筆，`output=files\|content`，可用 `context_lines`、`multiline`，略過敏感檔案 |
| | `read_files` | 文字、PDF、DOCX、PPTX、CSV／TSV、圖片與影音（逐字稿）；預設 2048 行，`lines` 讀指定行前後，`full: true` 不篩選 |
| | `write_file` | 寫入、修改或移除（`mode=write\|patch\|remove`）；移除一律確認，可還原 |
| | `restore_file` | 查看版本或還原（`mode=list\|read\|restore`），可依 `version` 或 `task_id`；還原一律確認 |
| | `write_result` | 長篇成果存為 `report-<時間>.md` 或 `.html`，放在輸出資料夾；HTML 先檢查 script 與模板 |
| 執行環境 | `run_command` | 在沙箱執行指令，見下方 |
| | `open_file` | 開啟檔案、URL 或系統設定；URL 一律確認，只收 `http`、`https`、`mailto`、`x-apple.systempreferences`、`ms-settings` |
| | `download_file` | 下載 URL 到 `output_file`；`timeout` 預設 120 秒、上限 600；`render=true` 以瀏覽器渲染後存檔 |
| Agent 協調 | `invoke_subagent` | 委派到獨立 session（`mode=invoke\|list`）；不能寫檔或產生持久副作用，可用 `background` |
| | `write_todo` | 即時任務清單 |
| | `ask_user` | 提問；TUI 內執行不中斷，其他頻道存為 pending |
| 網路 | `search_web` | DuckDuckGo 與 Google News |
| | `fetch_page` | 以帶 Chrome 登入的瀏覽器取得頁面（markdown／html／json）；快取 30 分鐘，`force` 重抓；失敗的 URL 會暫時略過 |
| | `http_request` | 原始 HTTP，含 multipart；拒絕 loopback 與私有位址，`net_white_list` 除外 |
| | `read_public_apis` | 免金鑰公開 API 目錄 |
| | `read_html_templates` | HTML 範例庫（`mode=list\|read`） |
| 狀態 | `read_history` | 執行紀錄與對話（`target=chat`），或工具失敗與解法（`target=error`） |
| | `store_error` | 儲存失敗與解法 |
| | `read_guides` | 依 `topics` 取得規則 |
| 基礎支援 | `calculate` | 數字運算；不支援單位、變數與日期，`^` 為次方 |
| | `store_secret` | 遮蔽輸入並存入 keychain |
| 條件註冊 | `generate_image` | 生成圖片；`reference` 支援 png、jpg、webp。需設定圖片模型 |
| | `generate_audio` | 文字轉語音。需設定 TTS 模型 |
| | `find_chatbots`、`send_to_chatbot` | 跨頻道推送。需啟用 Telegram 或 Discord |

**載入方式**：完整 schema 只預載 `find_tools`、`run_tool`、`run_command`、`read_guides`、`write_todo`、`ask_user`、`read_files`、`write_file`；其他先以 `find_tools` 取得，再經 `run_tool(name, args)` 呼叫。`claude-code` 與 `agy` 取得 schema 後直接以名稱呼叫。MCP 與 script 工具優先於 `system_default` 工具。

**`run_command`**

- **唯讀白名單**：命中 `configs/jsons/read_only_command.json`（523 條）免確認並可並行；`sh -c` 須每個內層指令都命中且不含變數賦值；參數碰到敏感路徑則取消
- **網路**：預設禁網，需要時帶 `network: true`
- **寫入**：只能寫 `$HOME`，其外以 `write_paths` 宣告
- **提權**：`['sudo', '<binary>', ...]` 以 root 執行；`sandbox: false` 以使用者身分在沙箱外執行（Homebrew 需要）
- **替代**：`rm` 移到垃圾桶（`sudo rm` 直接刪除）；macOS 的 `open` 改走 `open_file`
- **失敗**：回傳內容附上可用的重試方式

**`write_file` 的 patch**

- `patch_contents` 為多筆 `{old_string, new_string}`，可帶 `replace_all`；插入時在 `new_string` 重複 `old_string`
- 每筆都比對寫入前的內容，順序不影響結果；彎引號與直引號視為相同
- 找不到、比對到多處、互相重疊或會清空檔案時，整批拒絕
- 覆寫或修改前須在同一次執行讀過，且檔案之後未變

**錯誤與重複**

- 失敗結果附 `next:` 提示下一步，例如 `store_secret`、`write_tool(mode=patch)` 或 `store_error`
- 相同或近似的呼叫回傳衝突錯誤，5 次後中斷

### 背景任務

`invoke_subagent` 與 `run_command` 的 `background: true` 只提供給 TUI 請求，不跳確認的 API 執行與 `agen -p` 不可用。同一回合開的 leg 為一組，共用 `objective`（要達成什麼）與 `next`（拿到報告後做什麼）；發起的任務不等待。

| 發起的任務 | 回報方式 |
| --- | --- |
| 仍在執行 | 加入下一輪 |
| 暫停或等待 `ask_user` | 恢復時帶入 |
| 已結束 | 整組完成後，以 `objective`、`next` 與所有報告另開一輪 |

- 指令執行中若輸出命中錯誤關鍵字（`keywords`）也會回報；`timeout_min` 可提早停止
- 取消或暫停發起的任務會停止其 leg；單一 leg 從 `esc` 選單取消
- 每個 session 最多同時 `MAX_BACKGROUND_TASKS` 條（CPU 核心數的一半，至少 3）

## 架構

見[架構](./architecture.zh.md)或英文版 [Architecture](./architecture.md)。

## 開發輔助 Skills

以 LLM 驅動，用於開發與維護本專案：

### 文件生成

| Skill | 用途 |
| :-- | :-- |
| [skill-commit-generate](https://github.com/agenvoy/skill-commit-generate) | Commit message |
| [skill-version-generate](https://github.com/agenvoy/skill-version-generate) | Tag 與變更日誌 |
| [skill-readme-generate](https://github.com/agenvoy/skill-readme-generate) | README |
| [skill-wiki-generate](https://github.com/agenvoy/skill-wiki-generate) | 文件網站 |
| [skill-seo-optimize](https://github.com/agenvoy/skill-seo-optimize) | 關鍵字分析與 SEO |

### 專案優化

| Skill | 用途 |
| :-- | :-- |
| [skill-log-optimize](https://github.com/agenvoy/skill-log-optimize) | Log 與錯誤訊息格式 |
| [skill-extract-official-guide](https://github.com/agenvoy/skill-extract-official-guide) | 官方模型指南萃取 |
| [skill-prompt-optimize](https://github.com/agenvoy/skill-prompt-optimize) | System prompt、tool 與 skill description |

### 測試與審查

| Skill | 用途 |
| :-- | :-- |
| [skill-go-vuln-scan](https://github.com/agenvoy/skill-go-vuln-scan) | 漏洞分析 |
| [skill-go-test-generate](https://github.com/agenvoy/skill-go-test-generate) | Go 測試生成 |

## License

雙授權：開源使用適用 [AGPL-3.0](../LICENSE)；無法公開原始碼者可洽商業授權，見 [COMMERCIAL.zh.md](./COMMERCIAL.zh.md)。

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
