# Agenvoy 本機 AI 助理設定指南：Ollama、工作排程與 MCP 伺服器

最後更新：2026-12-28

> 返回 [README](./README.zh.md)

## 前置需求

- Go 1.26.12 或更新版本
- macOS 或 Linux；Windows 由 [PowerShell 安裝腳本](#windows透過-wsl)設定 WSL，並在其中執行 Agenvoy；Android 請在內建 Terminal（Android 15 QPR2／16 以上）或 Termux 以 `proot-distro` 安裝的 Ubuntu 內執行 Agenvoy
- 至少一組模型供應商憑證；Telegram 與 Discord 需要各自的 bot token。語音轉文字、文字轉語音與圖片生成各需選定對應模型／provider 及其憑證

## 安裝

### 官方安裝程式

```bash
curl -fsSL https://agenvoy.com/scripts/install.sh | bash
agen
```

### Windows（透過 WSL）

開啟 PowerShell（一般視窗，不要用系統管理員身分），執行：

```powershell
irm https://agenvoy.com/scripts/install.ps1 | iex
```

腳本會在 WSL 未啟用時將它開啟、安裝 Ubuntu，並在裡面執行[官方安裝程式](#官方安裝程式)。需要重新開機時，重新登入後會接續安裝。之後每次登入 Windows，Agenvoy 都會在背景啟動，桌面上的 **Agenvoy CLI** 捷徑可開啟終端機介面。

### Android

Android 15 QPR2／Android 16 以上且有內建 Terminal 的裝置（Pixel、Galaxy Z Flip 7 等），請開啟**開發人員選項 → Linux 開發環境**，進入 Terminal 安裝 `curl` 後執行[官方安裝程式](#官方安裝程式)：

```bash
sudo apt update && sudo apt install -y curl
```

其他裝置請改用 Termux。Termux 無法直接執行 Linux 執行檔，請先在 Termux 裡用 `proot-distro` 安裝並登入 Ubuntu：

```bash
pkg install proot-distro
proot-distro install ubuntu
proot-distro login ubuntu
```

進入 Ubuntu 後安裝 `curl`，再執行[官方安裝程式](#官方安裝程式)：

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

從原始碼建置需要 C 工具鏈：`mattn/go-sqlite3`（FTS5）沒有 pure-Go 路徑，必須 `CGO_ENABLED=1`。

### 使用 Makefile

```bash
make app
```

`make app` 會先停止執行中的 daemon，將二進位檔安裝至 `~/.local/bin/agen`（不需要 `sudo`），再啟動 daemon 並開啟 TUI；同時以 `extensions/skills` 的內容重建 `~/.config/agenvoy/skills/.system`。script 工具只從 `~/.config/agenvoy/tools` 載入，不讀工作目錄：使用者的在 `script/`，內建的在 `.system/`，同名時內建優先。內建只有 `ghidra_analyze`，編進 binary，開啟 [App decompiler](#mcp-client) 時才寫入該處。

| Target                                  | 作用                                                                          |
| --------------------------------------- | ----------------------------------------------------------------------------- |
| `make app`                              | 停止 daemon → 建置（`HEAD` 剛好落在 tag 上時以該 tag 為版本，否則為 `(dev)`）→ 安裝到 `~/.local/bin/agen` 並更新內建 skill → 啟動 daemon 與 TUI |
| `make app ENABLE_LAN=1`                 | 同 `make app`，另編進 LAN access（build tag `lan`）；預設 build 無法對區網開放 API |
| `make dev`                              | 同 `make app`，但 `page/` 直接讀磁碟（`AGENVOY_PAGE_DIR`），前端改動免重建；同時編進 LAN access |
| `make stop`                             | 停止 daemon                                                                   |
| `make update`                           | 執行內嵌在 binary 中的更新腳本                                                |
| `make test`                             | `go test -v -count=1 ./...`                                                   |

### 直接執行

```bash
go run ./cmd/app/
```

## 設定

Agenvoy 使用 `~/.config/agenvoy/` 保存執行期資料，並將憑證存放於作業系統 keychain；不要將 API key 或 token 寫入專案檔案或 Git。

### 常用憑證

| Keychain 項目                                        | 用途                                               |
| ---------------------------------------------------- | -------------------------------------------------- |
| `OPENAI_API_KEY`                                     | OpenAI 與 OpenAI 音訊模型                          |
| `CLAUDE_API_KEY`、`XAI_API_KEY`、`DEEPSEEK_API_KEY`、`MISTRAL_API_KEY`、`NVIDIA_API_KEY` | 對應模型供應商（`xai` 仍會讀取舊版存成 `GROK_API_KEY` 的金鑰） |
| `OPENROUTER_API_KEY` | OpenRouter 模型與 OpenRouter 音訊模型 |
| `TYPESAFE_API_KEY` | TypeSafe decision model；於 [TypeSafe Console](https://console.typesafe.ai/keys) 建立 |
| `CLOUDFLARE_API_KEY`、`CLOUDFLARE_ACCOUNT_ID` | Cloudflare（兩者皆必填；`CLOUDFLARE_GATEWAY_ID` 選填） |
| `TELEGRAM_TOKEN`、`DISCORD_TOKEN`                    | 聊天機器人整合                                     |
| `GEMINI_API_KEY`                                     | Gemini 模型供應商、Gemini 音訊模型與語音功能       |
| `OLLAMA-CLOUD_API_KEY`                               | Ollama Cloud（連字號是名稱的一部分）               |
| `COMPAT_<NAME>_API_KEY`                              | 名為 `<NAME>` 的本機／自訂 OpenAI 相容端點（選填） |

`copilot`、`codex` 與 `grok` 不使用 API key，而是從 `/model add` 發起 OAuth 登入。登入視窗會倒數 10 分鐘時限，按 `Esc` 會取消登入並關閉視窗。只有在有圖形介面時才自動開啟瀏覽器（SSH 不開；Linux 需有 `DISPLAY`／`WAYLAND_DISPLAY`，或在 WSL 且有可用的開啟程式），無 GUI 的機器改把連結拿到另一台裝置：`codex` 同時進行瀏覽器登入與 device code 登入，並顯示 device URL 與使用者代碼；`grok` 可在同一視窗貼回 xAI 顯示的授權碼或 callback URL。`claude-code` 與 `agy`（Antigravity）改用本機的 `claude` 與 `agy` CLI，同樣不需 API key；CLI 在 `PATH` 中時才會出現在 `/model add`、模型清單與 Web UI。

自 v1.6.0 起，xAI 的 provider 前綴對齊 go-llm-router v1.0.0：API key 為 `xai`（原 `grok`），Grok Build OAuth 為 `grok`（原 `grok-oauth`）。`config.json` 中既有的模型名稱不會自動轉換；請先把 `grok@` 改成 `xai@`，再把 `grok-oauth@` 改成 `grok@`，因為 router 只依前綴選擇 provider。

憑證依序從作業系統 keychain（service `agenvoy`）、Linux 的 `~/.config/agenvoy/.secrets`（`secret-tool` 不可用時的備援，權限 0600）與同名環境變數讀取，先找到者生效。

**Config › Model** 中，API key 類 provider 卡片附上 key 頁面連結（`Create one in the <provider> Console.`），OAuth 卡片附上訂閱頁連結（`Subscribe on the <provider> Plans page.`）。provider 模型清單，以及圖片、STT、TTS 模型清單都快取在 ToriiDB 15 分鐘。某 provider 的 key 儲存、OAuth 登入完成或清除時，會清掉它的快取清單。

### 音訊與圖片模型路由

語音轉文字（STT）、文字轉語音（TTS）與圖片生成模型，分別獨立於 session、dispatcher 與 summary 模型設定。在 TUI 中使用 `/model stt`、`/model tts` 與 `/model image` 設定；選擇列在最上方的 `disable` 可停用對應能力。開啟選單時 TUI 會先顯示 `loading...`，STT／TTS 可用模型會並行向已設定的 OpenAI、Gemini 與 OpenRouter provider 取得；圖片生成支援 OpenAI、Codex、Grok、Grok OAuth、Gemini 與 OpenRouter，沒有任何具憑證的 provider 時顯示 `no provider with credentials`。

自 **v0.34.4** 起，Telegram 與 Discord 暫停「收到語音輸入後自動產生並回傳語音輸出」的預設流程；本機 `generate_audio` 工具與音訊模型設定仍可使用，並可將產生的音訊檔傳送到任一頻道。

### 聊天機器人整合

Agenvoy 目前支援 Telegram 與 Discord。兩者都由本機 daemon 主動向外連線，因此主機不需要開放入站連接埠或公開端點；設定時只需要提供對應的 bot token；新對話之後須通過驗證碼（5 分鐘內有效），驗證碼會寫入 daemon log、顯示於 TUI，並在有設定時轉發到 `admin` 對話。其他聊天機器人平台除非能帶來明確的安全性改善，否則不在目前規劃內。

對話中有任務正在執行時，新的訊息（群組中須 @bot）會以 steer 方式併入該任務，不另開任務。訊息以 `/new` 開頭（Telegram 也接受 `/new@<bot>`）時，改以其後內容（含附件）另開新任務；沒有任務在執行時，每則訊息照常開新任務。Telegram 會在啟動時把 `/new` 註冊到 bot 的指令選單。

### Runtime 設定

主要設定檔是 `~/.config/agenvoy/config.json`。`limits` 欄位只能調高上限：每個值取「設定值」與「內建預設值」的較大者，低於預設的設定會被忽略；缺漏欄位直接採用預設值，不會寫回 `config.json`。

| 設定                                |    預設值 | 說明                                                                                                                                                                                    |
| ----------------------------------- | --------: | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `limits.max_tool_iterations`        |     `256` | 單次 Agent 工作的工具迭代上限                                                                                                                                                           |
| `limits.agent_send_timeout_seconds` |     `600` | 模型請求逾時秒數                                                                                                                                                                        |
| `limits.max_history_messages`       |      `16` | 保留的近期歷史訊息數                                                                                                                                                                    |
| `limits.max_history_bytes`          | `4194304` | 歷史訊息大小上限（位元組）                                                                                                                                                              |
| `reply_lang`                        |  `"auto"` | 回覆語言。`auto` 跟隨使用者訊息的語言；其他值為預設語言，不因使用者用什麼語言寫而改變；請求或 skill 指定其他語言時，該部分輸出改用指定的語言 |
| `output_dir`                        |      `""` | 請求沒指定位置時，替使用者產生的檔案放在哪：`write_result` 的輸出，以及 agent 預設要放到這裡的文件、匯出檔與圖片。空值為 `~/Downloads`，該資料夾不存在時為 `~/.config/agenvoy/download` |
| `model_tag`                         |      `{}` | 各模型的 tier，`{"<model>": "S"\|"A"\|"B"\|"C"\|"pass"}`；見[模型 tier](#模型-tier)                                                                                                     |
| `net_white_list`                    |      `[]` | 即使解析為 loopback 或私有位址，`http_request` 仍可連線的主機 |
| `readable_path`                     |      `[]` | `read_files` 與 `find_files` 可免確認讀取的 `$HOME` 外絕對路徑，加進內建的系統與套件位置（`/usr`、`/bin`、`/etc`、`/opt`、`/Library`、`/Applications` 等）；項目須為絕對路徑或以 `~/` 開頭。被拒絕或屬敏感的路徑仍受限 |
| `decision_model`                    |      `""` | 供分派、監看檢查與內容過濾使用的 decision model，寫成 `typesafe@<model>` 或 `openrouter@<model>`；空字串或 `off` 為關閉。見 [Decision model](#decision-model) |
| `read_only_command`                 |      `[]` | 追加到內建唯讀白名單的指令，比對 `bin`、`bin subcommand` 或 `bin subcommand subcommand`（最長優先）；`run_command` 執行時不需確認 |
| `command_network_disabled`          |   `false` | `true` 時 `run_command`（前景或 `background: true`）的 `network: true` 在確認前即拒絕，並要求模型只用 `network: false` 重試；在沙箱內以 `network: false` 執行失敗，或輸出命中網路錯誤（`configs/jsons/network_error.json`）時，結果告知模型：若是網路造成，`network: true` 會被拒絕，需由使用者開啟 Command network。`/config` → **Command network** |
| `hook_network_disabled`             |   `false` | `true` 時 hook 以禁網方式執行；hook 因網路錯誤失敗時，錯誤提示到 `/config` → **Hook network** 開啟 |
| `lan_access_enabled`                |   `false` | `true` 時另在每個私有或 IPv4 link-local 網卡位址的 `17989` 提供 API；只有 LAN build 會讀取；見 [HTTP API 參考](#http-api-參考)。`/config` → **LAN access** |
| `lan_allowlist` | `[]` | 除本機外可從區網連線的 IP 或 CIDR 網段（如 `192.168.1.20`、`192.168.2.0/24`）；留空則同網段任何裝置都能連。無效項目會略過並寫入警告，限制仍然有效。`/config` → **LAN allowlist**，開啟 LAN access 後才列出 |
| `ghidra_enabled` | `false` | `true` 時保留內建的 `script_ghidra_analyze` 工具；由 `/config` → **App decompiler** 設定，開啟時一併安裝 Ghidra |

`reply_lang` 可填 `auto`、`configs/jsons/reply_lang.json` 內建的語言代碼（`en`、`zh-TW`、`zh-HK`、`zh-CN`、`ja`、`ko`、`es`、`fr`、`de`、`pt`、`it`、`ru`、`vi`、`th`、`id`、`ar`），或任意語言名稱（未列在內建清單時原字串交給模型）。`zh-TW` 與 `zh-HK` 分開：台灣與香港的繁體中文用詞與語法不同。作用範圍包含 agent system prompt、後續問題建議與 session 摘要。也決定 Web UI 的介面語言（見 `GET /v1/i18n`）。由 **Config › System** 設定會立即套用到執行中的 daemon；daemon 也會監看 `config.json`，手改存檔後即生效。

`output_dir` 儲存時會展開 `~` 並建立資料夾；建立不了的路徑會被拒絕，之後變得無法使用時則退回預設值。由 **Config › System** 設定會立即套用到執行中的 daemon。同一分頁會並列目前版本與最新 release，只有兩者不同時才顯示 **update** 按鈕，按下後開啟終端機執行 `agen update`。License 卡片附上 GitHub 原始碼連結。TUI 的 `/config`（回覆語言、輸出資料夾、網路與 LAN 開關）寫入 `config.json` 的方式與手改相同。同一分頁的 **Security** 區塊可切換 Command network、Hook network 與 LAN access，並編輯 LAN 白名單（`/v1/config/security`）；**第三方擴展**區塊則有 Computer use（`/v1/config/computer_use`）與 App decompiler（`/v1/config/ghidra`），並即時顯示安裝進度。LAN 設定只在 LAN build 顯示，Computer use 只在 WSL 以外的 macOS 與 Linux 顯示，App decompiler 在 macOS 與 Linux 顯示。

`config.json` 無法解析時，內建的路徑規則（denied path、唯讀的 `~/.config/agenvoy`）照常生效。TUI 啟動時會詢問是否重置：`y` 把原檔改名為 `config.json.corrupt` 並寫入新的初始設定，其他答案直接離開；`agen -p` 則直接報錯結束。`denied_path` 不是字串陣列時會記一筆 warning 並略過使用者項目，內建清單照常套用。

套件內建預設值（目前不會從 `config.json` 讀取）：

| 常數                       | 預設值 | 說明                                                      |
| -------------------------- | -----: | --------------------------------------------------------- |
| `MAX_SESSION_TASKS`        | CPU 核心數的一半，至少 `3` | 每個 session 的並行工作數上限；超出的任務排隊等待而非失敗 |
| `MAX_CONCURRENT_SUBAGENTS` | CPU 核心數的一半，至少 `3` | 同時執行的 subagent leg 數（同時受 `MAX_CONCURRENT_TOOLS` 限制），其餘排隊 |
| `MAX_SUBAGENT_TIMEOUT_MIN` |   `30` | Subagent 逾時分鐘數                                       |
| `MAX_RESUME_WAIT_MIN`      |   `60` | Pending resume 等待回答的分鐘數                           |
| `MAX_CONCURRENT_TOOLS`     | CPU 核心數的一半，至少 `3` | 單一模型回合內同時執行的 tool call 數，其餘排隊           |

```json
{
  "limits": {
    "max_tool_iterations": 512,
    "agent_send_timeout_seconds": 900
  }
}
```

範例值須高於內建預設值才會生效。

### TUI 執行模式

目前 runtime 內建 13 個模型供應商（含 Ollama Cloud），`claude` 或 `agy` CLI 在 `PATH` 中時另有 `claude-code` 與 `agy`（Antigravity）；另有 `compat` 項目可接本機或自訂的 OpenAI 相容端點（Ollama、LM Studio、自架 gateway）。

`/model add` 會以 `GET /models` 偵測本機的 Ollama（`http://localhost:11434/v1`）與 llama.cpp（`http://localhost:8080/v1`），有回應的會以 **Ollama Local**／**Llama.cpp Local** 附加在 `/model add` 的 **Custom** 分頁末端（偵測逾時 500ms），選取後直接進入模型挑選，不再詢問網址或 key。這兩個端點是內建的（`configs/jsons/local_compat.json`），不會寫入任何設定。其他 port 或主機走 **Local/Custom** 新增，網址會記錄到 `config.json` 的 `compats`。兩種情況的模型清單都由端點自己的 `GET /models` 取得。端點模型以 `<name>@<model>` 註冊，端點名稱轉小寫（`ollama@gemma3:4b`）；舊的 `compat[NAME]@<model>` 寫法仍可使用，`config.json` 每次載入或儲存時會改寫成新格式。

compat 通道只送 request body 與 `Authorization: Bearer <key>`，不夾帶任何廠商私有 header，因此要求私有 header 的端點不在支援範圍。收錄範圍限三類：自營模型的供應商、相容 OpenAI API 的 NIM，以及 Cloudflare。opencode Go（`opencode.ai/zen/go/v1`）依此排除——自 [2026-09-03 公告](https://x.com/opencode/status/2095410501400289576)起，未帶依對話變動的 `x-opencode-session` 會被拒絕（`400 MissingSessionID`）；Chat Completions 本身無狀態，要求 client 依對話追蹤並輪替廠商私有 header 已非 OpenAI 相容行為。

當輸入區為空時，按下 `Shift+F` 可切換 fast mode。啟用時，標題列會顯示 `[fast]`。Fast mode 只存在於目前行程，不會保存至 `config.json`；它會透過 `go-llm-router` 傳遞 `core.ModeFast`，讓支援的 provider backend 要求更快速的服務層級。關閉 fast mode 時則使用預設模式。

### Agent 選擇與確認路由

請求以 `/<skill_name>` 開頭或符合 Skill 時，dispatcher 會收到該 Skill 的說明作為選擇提示；排程觸發的 Skill 直接以頂層任務執行（不走 subagent 路徑），以 Skill 內容作為請求、不帶此提示，因此內容可直接派發 `invoke_subagent`，而模型在對話中以 `run_skill` 載入的 Skill 也不會重新選模型。因此模型選擇會反映目前任務契約，而不只依賴使用者輸入文字。建立 prompt 時，Agenvoy 會為 100B 以下小型模型切換為精簡版 `system_prompt_small.md`，並在啟用時（預設關閉，由 `official_guide_enabled` 控制）加入官方操作指南與符合所選模型的專屬指南。

### 模型 tier

每個已註冊模型都可以在 `model_tag` 設定 tier：

| Tier   | 意義                                                                      |
| ------ | ------------------------------------------------------------------------- |
| `S`    | 最強；寫程式，或明確要求深度、精確的工作                                  |
| `A`    | 大部分工作的預設，比旗艦低一階                                            |
| `B`    | 主流中階                                                                  |
| `C`    | 快又便宜，能照指示穩定呼叫工具                                            |
| `pass` | 不被自動分派、subagent 與 fallback 選中，請求點名也不選；只有指定給某個 session 時使用 |

在 TUI 的 `/model` 對模型列按 `t`，或在 **Config › Model › Fallback Priority** 每張卡片的 tier 按鈕設定。tier 每次請求都重新讀取，改完不需重啟。

session 固定了模型就不排序也不 fallback；但 session reasoning 為 `auto` 時仍會呼叫 selector 取得 reasoning 等級。否則 dispatcher 會收到每個已註冊模型解析後的 tier；沒設 tier 的模型依名稱判斷（`claude-opus` 為 S、`claude-sonnet` 為 A、`claude-haiku` 為 B、`*-mini` 與 `gemma*`／`qwen*` 等開源模型為 C 等）。排序依工作類型決定：寫程式或明確要求深度、精確 → S 優先；從多個來源蒐集再綜整的研究 → S 優先；審閱、規劃、撰寫與其餘工作 → A 優先；打招呼、短答、閒聊、翻譯 → B 優先；用工具取資料並原樣回傳 → C 優先。LLM dispatcher、decision model 與 subagent planner 共用同一張工作類型表與同一套名稱規則，排序結果一致。同一 tier 內，訂閱制 provider `claude-code`、其次 `codex` 的模型排在其他 provider 之前。同一個模型註冊在多個 provider 時，順序為 `claude-code`、`codex`／`grok`／`agy`、`copilot`、直接 API、`openrouter`（比對時 `openrouter` 的模型名去掉 vendor 前綴）；點名或延續的模型維持在最前面，只重排其後的候選。`copilot` 轉售的 context window 較小，長輸入或 `research` 類工作會優先選其他 provider。`pass` 同時由 prompt 與 fallback 規範：dispatcher 被要求一律不回傳 `pass` 模型，selector 回傳的 `pass` 名稱也會被剔除；fallback 依優先順序嘗試其他已註冊模型（排除 `pass`），跳過失敗模型的 provider，並逐一以健康檢查（10 秒）確認可用；整輪皆失敗時最多重試 4 輪才失敗。串流沒有回應時，由 go-llm-router 的串流 idle 逾時結束該次請求；同一模型重試最多 3 次後才切換到下一個模型。context 上限取自 `llm-io.agenvoy.com`，快取 1 小時；`copilot@` 模型會非同步向 GitHub Copilot models API 暖機專用模型限制快取，最多每 24 小時刷新一次；若 chat 模型有回報 `max_context_window_tokens`，就採用該值。未知 Copilot 模型與其他未列模型使用一般 128K 輸入上限。TUI 顯示目前 context token 相對於解析出的輸入上限；歷史達上限 80% 時開始 compact。

主 agent 一旦分派，只負責拆分任務、呼叫 leg 與綜整結果；每條 leg 只做一種工作——collect、analyze、compare、review、transform 或 code。`read_guides` 的 `subagent_dispatch` 主題會把同一套 tier 整體降一階（S→A、A→B、B→C）提供給主 agent 參考：collect → fetch（C>B>A>S）、transform → chat（C>B>A>S）、analyze／compare／review → work（B>A>C>S）、程式碼或高精確工作 → code（A>B>C>S）；這是給主 agent 的選模建議，程式本身不強制。每條 leg 的 `model` 為必填，以即時的 registry 驗證，啟動後新增的模型也能使用，未註冊或 `pass` 模型會被拒絕。明確指定的模型會覆蓋 `self_id` session 自己固定的模型；傳 `auto` 時先沿用該 session 固定的模型，沒有才由 dispatcher 依 leg 的任務選模。`reasoning` 預設 `auto`（沿用 session 設定，仍為 `auto` 時由 selector 決定），不合法的值直接回傳錯誤並列出可用等級。最多同時執行 `MAX_CONCURRENT_SUBAGENTS` 條 leg，報告寫入 `~/.config/agenvoy/download/temp-<report_name>.md`。

### Decision model

decision model 以不到一秒的時間回答型別化的問題（從選項中挑一個並附信心值），Agenvoy 用它分派請求，並過濾送進主模型的內容。提供者有兩個：`typesafe`（`TYPESAFE_API_KEY`）與 `openrouter`（`OPENROUTER_API_KEY`，輸出為 decisions 的模型；`cloudflare/clairic`、`respan/span-01*` 與 `scaledown/classify-1` 不接受 Agenvoy 的請求格式，因此不列入）。可選清單快取 15 分鐘，provider key 變更時清除。在 TUI 以 `/model decision`、或在 **Config › Model** 的 **Decision** 卡片選擇模型；設定存於 `decision_model`，`off`（或空字串）會關閉下列所有用途。TypeSafe key 的新增方式與其他 API key 相同：TUI 為 `/model add` → **API Key** → **TypeSafe**，Web 為 **API Key** 分頁的 TypeSafe 卡片；存檔只會儲存 key，模型再到 Decision 選擇。TypeSafe 的模型也不會出現在 OpenRouter 的聊天模型清單中。

推薦的 decision model 是 `typesafe@jev-latest`，也就是 TypeSafe 的 Jev（early access），會跟著最新的 Jev 版本；TypeSafe 只依輸入 token 計費（每十億 $42，輸出不收費，依 2026-11-11 的[模型頁](https://docs.typesafe.ai/models)）。[新手入門](https://agenvoy.com/zh/quickstart)有金鑰設定步驟與實際安裝環境的實測效果。

每次呼叫逾時 3 秒。除了分派與 skill 清單，回答的信心值須達 0.7 才會採用；呼叫失敗時，行為與沒有 decision model 時相同。

| 用途 | 判斷內容 | 沒有回答時 |
| --- | --- | --- |
| 分派 | 工作類型、是否明確點名模型、是否延續上一則請求；與 dispatcher 模型同時執行，先取得有效回答者勝出 | 採用 dispatcher 模型的回答 |
| 監看（`run_command` 的 `background: true`） | 命中錯誤關鍵字的輸出是否真的是失敗，以及是否只是重複上次的回報；誤判與重複都不回報 | 照常回報該段輸出並註明檢查失敗。未設定 decision model 時，每次命中關鍵字都會回報：等輸出穩定（靜止 2 秒，最多等 10 秒）、每 30 秒最多一次，附最新至多 8 KiB 輸出 |
| `search_web` | 哪些結果標題與請求相關，其餘剔除 | 保留全部結果 |
| `fetch_page`（markdown、json） | Markdown：哪些區塊是頁面雜訊，存快取前移除（帶 `keep_links` 或超過 1 MiB 時不做）。交付時不論新抓或快取一律：20,000 字元（扣掉請求長度）以內的頁面整頁判斷，不相關則不交給模型；更長的頁面逐區塊過濾（保留表格，1 MiB 以內的頁面另保留標題），沒有任何區塊相關時不交給模型。超過 1 MiB 只檢查前 1 MiB，且只保留直接陳述答案的區塊 | 回傳完整頁面；超過 1 MiB 時回傳前 1 MiB（markdown 附 `download_file` 提示） |
| `read_files` | 16,384 字元以下的檔案整檔判斷，與請求無關時不交給模型；較長的檔案依空行切段逐段判斷，連續的無關段落以行號範圍標記取代，沒有任何相關段落時整檔不交給模型。`full: true` 跳過判斷；`write_file` 拒絕仍含標記的內容 | 回傳完整檔案 |
| `read_history`（`target=chat`，`mode=read`） | 16,384 字元以上的每個 run 是否與請求相關，不相關則換成附目標的一行說明；同一 task 第二次讀取一定回傳 | 回傳全部 run |
| Turn context | 現有工具是否涵蓋這個請求，否則提示查閱建工具指南；哪些 skill 相關，其餘不列入清單；session 摘要的哪些條目（`key_decisions`／`past_discussions`／`current_discussion`）與請求相關，其餘不帶入，全部無關時不放摘要 | 不提示；列出全部 skill；帶入完整摘要 |
| Session 摘要 | 哪些對話是雜訊、哪些 `key_decisions`／`past_discussions` 已過時，合併前一併移除 | 保留全部對話與條目 |
| Context 超長 | 哪些工具步驟對請求已不需要，在依最舊優先刪減前先移除；最新一步與 `write_todo` 一律保留 | 只做最舊優先刪減 |

`fetch_page` 過濾在加入 decision model 前後的實測效果：[fetch_page：加入 decision 前後比較](./decision/fetchPage.zh.md)。`read_files` 過濾在有無 decision model 下的實測效果：[read_files：有無 decision model 的比較](./decision/readFiles.zh.md)。

只要設定了 `decision_model`，分派就會使用 decision model；它與 dispatcher 模型同時執行，先取得有效回答者勝出。分派時 decision model 會收到請求內容與最近至多四則 user／assistant 訊息，每則截至 2,048 字元。它會把請求歸成一種工作類型，模型排序與 reasoning 等級都依這個結果。另一題判斷請求是否明確指定「使用／用 <模型>」（不含 `pass` 模型），是的話把該模型排第一。session 的前一個模型仍在候選內時，第三題判斷請求是否延續上一則使用者訊息；是的話把該模型排在點名模型之後，且除非點名了其他模型，reasoning 等級沿用前一次的等級（取代本次分類結果）。前一個模型在每次成功回覆後記錄於 ToriiDB db_0 的 `lastModel:<session>`，`openai`／`codex` 保留 30 分鐘、`gemini` 60 分鐘、其他 provider 5 分鐘。

| 工作類型 | 涵蓋 | tier 順序 | reasoning |
| --- | --- | --- | --- |
| `code` | 寫、修、除錯、測試程式；明確要求深度或精確 | S>A>B>C | `xhigh` |
| `chat` | 打招呼、短答、翻譯 | B>C>A>S | `none` |
| `fetch` | 用工具取資料並原樣回傳，不做判斷 | C>B>A>S | `low` |
| `research` | 從多個來源蒐集並下結論：研究、分析、比較、報告 | S>A>B>C | `high` |
| `work` | 規劃、review、起草或整理使用者手上的內容，及其他 | A>S>B>C | `medium` |

Grok 文字模型（`imagine` 圖片模型以外的所有 `grok-*`）在帶工具的請求中都會附上 xAI 伺服器端的 `x_search` 工具，可自行搜尋 X 的貼文、帳號與串文（由 xAI 依抓取的貼文與帳號數計費）。有註冊這類、且不是 `pass` 的 `grok` 或 `xai` 模型時，dispatcher prompt 另會要求：凡是與 X 相關的請求，不論工作類型都優先選這些模型。同樣地，有註冊不是 `pass` 的 `agy` 模型時，需要網路搜尋且與 X 無關的請求會優先選它，因為 Antigravity 原生支援網路搜尋。

tier 取自 `model_tag`，沒設定的依模型名稱判斷；`pass` 模型不參與此排序，也不進入 fallback，請求點名也不選；只有指定給某個 session 時才會使用。預設 dispatcher 的 prompt 使用同樣五種工作類型與 tier 順序：第一行回工作類型、第二行回模型名單，因此不需要 decision model 也能取得上表的 reasoning 等級。三件事各自獨立：**用哪個 selector**（已設定 decision model → decision model 與 dispatcher 模型同時執行，否則只用 dispatcher 模型）、**用哪個模型**（session 模型為 `auto` 時才採用 selector 的排序，指定模型則維持）、**用哪個 reasoning 等級**（session reasoning 為 `auto` 時才採用 selector 的等級，selector 沒給時退回 `medium`，其他等級維持）。請求自帶的等級（例如 `reasoning_effort`）仍優先於兩者。新 session（含 `temp-`）預設 reasoning 為 `medium`，需改為 `auto` 才會採用 selector 的等級。

TUI、Web、Telegram 與 Discord 的回覆 footer 以 `model/reasoning` 顯示實際使用的等級。`action.log` 的 `done` 行會記錄 `reasoning=<level>`，Web 聊天重新整理後仍會顯示。Web 的 reasoning 紀錄開頭為 `Model(<model> <level>)`，之後換模型時加上 `Switch(...)`；已完成的那一輪重新整理後不再顯示這些行。

互動請求也會攜帶來源前綴。CLI 確認僅由 TUI 接收，Web 請求由 Web 確認串流處理，Telegram 與 Discord 則由各自對應的頻道 listener 接收。非 TUI 確認會在五分鐘後逾時，該任務取消並保留為 pending，可稍後恢復，避免某個頻道攔截或長期占用其他頻道的提示。

各介面的選項一致：**Yes**、**Yes, don't ask again**、**Yes, allow this turn**、**No, skip this**（可附選填理由回給 agent，agent 會收到「使用者拒絕了這次呼叫，繼續下一步」）、**Abort task**（停止任務並保留 pending 供接續）與 **Cancel task**（停止任務並刪除 pending）。`run_command` 的確認（前景或背景）另附一句由 dispatcher model 寫的說明：只在實際跳出確認時呼叫一次（唯讀指令不會詢問），只帶請求與該次呼叫，不寫入 session 歷史；未設定 dispatcher model 或 10 秒內未取得回應時不顯示。

### 權限模式

三種信任層級決定哪些呼叫不必詢問就執行。不論哪一層，`denied_path` 的路徑與 `denied_command` 的指令一律直接拒絕，任何核准都解不開。

| 層級 | 何時套用 | 行為 |
| --- | --- | --- |
| `⏸ safe` | 工作目錄是 `$HOME` 本身、在 `$HOME` 以外、位於 `~/.config/agenvoy` 內或為敏感路徑 | 寫入、指令、非唯讀工具與敏感路徑的讀取都先詢問 |
| `⏵⏵ auto`／Yes, allow this turn | 工作目錄是 `$HOME` 底下的非敏感子目錄；或在確認框選 **Yes, allow this turn** | 專案內直接執行；超出專案的呼叫由安全規則擋下並詢問，有設定 decision model 時由它減少規則誤擋 |
| `⚠ trust`／Trusted skill（原 allow skill） | 切換到 `⚠ trust`（TUI `Shift+Tab`、網頁聊天輸入框的模式標籤，或 `/v1/send` 帶 `mode: 2`）；或以標為 `trust` 的 skill 執行 | 所有讀寫與 `sandbox: false` 都放行，只有 `sudo` 仍會詢問 |

**模式切換**：TUI 啟動時依工作目錄決定預設模式（`filesystem.WorkDirAllowsAll`），之後隨時可用 `Shift+Tab` 依 `⏸ safe` → `⏵⏵ auto` → `⚠ trust` → `⏸ safe` 循環切換；auto 只在工作目錄符合條件時生效，trust 不限工作目錄。Web UI 在聊天輸入框右上角有模式標籤（`safe` 綠、`auto` 藍、`trust` 紅），點擊依同樣順序循環；每個對話預設 `safe`，選擇依 session 記在 cookie `agenvoy_mode`（`{session_id: mode}`，safe 不記），每次 `/v1/send` 以 `mode` 帶出。trust 不寫進 pending 與背景 job：接續時依送出當下選的模式執行，背景工作完成後自動開的下一輪最多以 auto 執行。**Yes, allow this turn** 讓該任務剩下的部分套用 auto 的規則，不受工作目錄限制，並寫進 pending 供接續時沿用。

**Trusted skill 與排程**：一般 skill 在 `/skill` → `permission`（TUI）或 **Skills** → **Trust**（Web）調整，排程在 `/schedule` → `permission`（TUI）或 **Schedule** → **Setting schedule**（Web）調整，清單只存於 `~/.config/agenvoy/trust_skill`（排程以 `scheduler/<name>` 記錄；不讀工作目錄的 `.agenvoy/trust_skill`）；舊版的 `allow_skill` 檔在第一次讀取時改名為 `trust_skill`。`write_skill` 改到已 trust 的 skill 或排程（以目錄名與 frontmatter `name` 判斷，該 skill 的 `.doc/` 除外），或排程內容在 Web UI 被修改、排程遭刪除時，會自動把它從清單移除並在結果中提示需重新 trust。請求以該 skill 或排程執行時套用：`/<skill>`、`/v1/send` 的 `skill` 欄位、排程 skill；回合中以 `run_skill` 載入的 skill 不套用，其中啟動的 subagent 會繼承。**只對內容已逐一確認過的 skill 開啟**：它的指令會在不詢問的情況下寫入任意路徑、執行不可逆指令。

| 呼叫 | `⏸ safe` | `⏵⏵ auto`／本輪放行 | `⚠ trust`／Trusted skill |
| --- | --- | --- | --- |
| 唯讀工具、白名單內的唯讀指令 | 執行 | 執行 | 執行 |
| 目標都在工作目錄內的寫入與指令，含 `rm`（移到垃圾桶） | 確認 | 執行 | 執行 |
| 其他工具（`http_request` 寫入、MCP 工具、script 工具、下載、生成）、`network: true` | 確認 | 執行 | 執行 |
| `read_files`／`find_files` 讀 `$HOME` 內的敏感路徑 | 確認 | 執行並授權該路徑 | 執行並授權該路徑 |
| 寫入、指令或 `rm` 的目標在 `$HOME` 內、工作目錄外 | 確認 | 確認（decision model 可放行） | 執行並授權該路徑 |
| 寫入或指令碰到 `$HOME` 內的敏感路徑 | 確認 | 確認（decision model 可放行） | 執行並授權該路徑 |
| 不可逆指令 | 確認 | 確認（decision model 可放行）；allow rule 不能略過 | 執行 |
| `$HOME` 以外的路徑（可讀系統清單除外） | 密碼 | 密碼 | 執行並授權該路徑 |
| `sandbox: false` | 密碼 | 密碼 | 執行 |
| `sudo` | 密碼 | 密碼 | 密碼 |

auto 欄的「確認」來自寫死的安全規則（工作目錄外的目標、敏感路徑、不可逆指令），規則寧可多擋。有設定 [decision model](#decision-model) 時，會先把請求、目標與各目標是否已存在交給它判斷：有把握判為低影響就直接執行，並在此 session 授權相關路徑，減少規則誤擋；沒把握、判為危險或呼叫失敗時照常跳出確認。未設定 decision model 時一律確認。已授權的路徑在 daemon 存續期間對該 session 有效。

不可逆指令對齊 Claude Code auto mode 預設擋的類別：`git reset --hard`、`git clean`、force push 與刪除遠端分支、下載後接直譯器執行、同時連網與讀取密鑰的腳本、上傳敏感檔案、`terraform`／`tofu`／`pulumi`／`cdk`／`kubectl`／`helm` 的套用與刪除、雲端 CLI 的刪除／部署／IAM 變更、部署 CLI（`firebase`、`vercel`、`netlify`、`wrangler`、`fly`、`serverless`）、資料庫 migration、破壞性 SQL、`gh pr merge` 與寫入型 `gh api`。目標取自 `write_file` 的 path 與 `run_command` 的 argv（絕對路徑、`~`、`..`、`write_paths`、`rm` 的目標），腳本內部的行為看不到。Subagent 以全部放行執行，不受工作目錄限制。

### 受限路徑與受限指令

`$HOME` 以外的路徑與敏感清單內的路徑（go-pkg `filesystem/jsons/sensitive_path.json`，可由 `config.json` 的 `sensitive_path` 擴充；涵蓋金鑰與憑證檔、`.git`、`.claude`、shell 啟動檔與 `.mcp.json`）不會直接被拒絕：`boundary.Restricted` 會收集它們並發出確認。`$HOME` 以外的路徑另要求作業系統密碼（TUI 與 Web 確認框皆為密碼欄，由 daemon 驗證），`$HOME` 內的敏感路徑只需確認；`run_command`（前景或背景）以 argv `['sudo', ...]` 或 `sandbox: false` 執行時也走同一道關卡，任何權限模式都一樣；驗證通過後 `sudo` 以 `sudo -n` 沿用驗證留下的授權執行。TUI 的 `!` shell 指令含 `sudo` 且沒有有效授權時，會先跳出密碼框。核准綁定該 session 與該路徑，於 daemon 存續期間有效；密碼欄是否出現依 sudo 自己的 timestamp（`sudo -n -v`），該 ticket 仍有效時彈窗不會再出現密碼欄。密碼錯誤時彈窗保留並顯示錯誤，可重新輸入，驗證成功才關閉。需要密碼的確認不提供 **Yes, don't ask again** 與 **Yes, allow this turn**。`config.json` 的 `denied_path` 與 `denied_command` 為硬拒，任何核准都解不開；另有內建清單（`configs/jsons/denied_path.json`）固定併入 `denied_path`：Agenvoy 的歷史儲存與頻道授權（`~/.config/agenvoy/.store`、`.telegram`、`.discord`）、瀏覽器設定檔與 cookie、Mail 與 Messages、密碼管理器，以及其他 CLI 的憑證檔；不在 `denied_command` 的指令一律可執行，但仍會經過 `run_command` 的一般確認。Linux 上不存在或為 symlink 的 denied path 不會套進沙箱。沙箱無法啟動時（缺少 `bwrap`，或像 Ubuntu 24.04 那樣被 AppArmor 擋下），指令與 script tool 會以 `[Unavailable] sandbox:` 附上原因拒絕執行，不會改成沒有沙箱直接執行；被 AppArmor 擋下時，錯誤會附上在終端機執行一次即可的設定指令。hook 因此無法執行時只記錄，任務繼續。

`~/.config/agenvoy` 其餘部分對 agent 唯讀：檔案工具可讀，但 `write_file`（含 `mode=remove`）、`download_file`、`generate_image`、`generate_audio`、`rm`、`write_paths` 與 `run_command` 沙箱（macOS `deny file-write*`、Linux 唯讀 bind）都拒絕在其中寫入、搬移或刪除，任何核准都解不開。只有 `~/.config/agenvoy/download` 維持可寫；skill 只能經 `write_skill` 修改，`write_hook`、`write_tool`、`write_skill` 在程序內寫入，不經這些檢查。此規則為內建、不開放設定，避免沙箱內的指令改寫 `mcp.json`、`config.json`、hook 或權限清單來放寬自己的閘門。執行中的 `agen` 執行檔同樣唯讀，避免沙箱內的指令換掉下次啟動時在沙箱外執行的 binary。

自動化之前要知道的事項：

- 一般工具確認會回到原始 CLI、Web、Telegram 或 Discord 頻道；TUI 只監聽 CLI 來源的請求。
- Telegram 與 Discord 無法收集系統密碼，受限確認不提供 **Yes**，並引導至本機的 TUI 或 Web UI。Web UI 只接受本機來源的核准，否則保留確認卡片並顯示錯誤。
- `run_command` 的沙箱只約束寫入不約束讀取，因此指令只有在作業系統本身拒絕時才會在某個路徑上失敗；檔案工具（`read_files`、`find_files`、`open_file`、`restore_file`）讀取 `$HOME` 以外或敏感路徑時仍需確認，`denied_path` 讀寫皆拒。`read_files` 與 `find_files` 讀取可讀清單內的系統與套件位置及 `readable_path` 項目時不需確認；`run_command` 的 argv 中存在、位於 `$HOME` 外且不在該清單的絕對路徑，會取消唯讀白名單的放行。
- 工具輸出中的密鑰不會進入模型、log 與歷史：工具結果與錯誤、指令串流輸出與背景報告，都依 `configs/jsons/secret_patterns.json` 的格式規則比對，命中的值保留前後三字元、中間換成 `********`（短於 9 字元只留前三字元；3 字元以內整段遮蓋；私鑰區塊整段視為一個值）。需要金鑰的指令在同一次 `run_command` 內讀取並使用（`set -a; . ./.env; set +a; curl ...`）。`write_file` 與 `run_command` 的參數含本 daemon 產生過的遮罩值時直接拒絕，避免把遮罩值當成金鑰寫回。

`$HOME` 可寫（上述 `~/.config/agenvoy` 除外），不需要任何設定，也沒有額外可寫路徑的使用者設定。指令要寫到 `$HOME` 以外時，agent 會在**那一次呼叫**自己附上 `write_paths`，你會看到確認框並輸入系統密碼，核准後那幾個路徑才額外綁進沙箱。

### MCP Client

MCP client 與 server 位於 `internal/runtime/mcp`，並使用官方 [`modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk)。在 `~/.config/agenvoy/mcp.json` 登錄 stdio 或 streamable HTTP MCP server。Client 會訂閱工具清單變更通知，並每 60 秒輪詢一次（單次逾時 30 秒），遠端 server 更新目錄時會重新註冊工具；`headers` 的 `Authorization` 值沒有 scheme 時會自動補上 `Bearer `；server instructions 會注入 agent system prompt；工具結果中的圖片會以 data URL（`image_0`、`image_1`...）連同文字交給 agent。server 項目另可設定 `env`（stdio）、`auth: "oauth"` 與 `oauth_client_name`（HTTP）；`args`、`env` 與 `headers` 內的 `${VAR}` 會展開：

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

預設 connector 一步設定託管 server：`/mcp` 的 `connector` 分頁（或 `/connector`）列出 12 個託管服務並可搜尋：GitHub、Cloudflare、Postman、Hugging Face、Notion、Linear、Sentry、Vercel、Supabase、Neon、PlanetScale 與 Stripe（`configs/jsons/mcp_connectors.json`）。Web UI 的 **Config › Connector** 依序列出自訂 MCP 來源、已加入的 connector、其餘 connector，每張卡片附一行用途說明。加入後以名稱存在 `mcp.json` 的 `connectors` 底下並開始 OAuth 登入——GitHub 使用內建的 OAuth client，其餘以 client ID metadata document 取代動態註冊；移除時一併清除其 OAuth 憑證。agent 也能以 `write_mcp`（`mode=add|patch|remove|reconnect`）自行管理 server；它新增的 stdio server 會以你的身分在沙箱外執行，因此 `write_mcp` 在 `⏸ safe` 下需確認。

> **內建的 GitHub OAuth client secret 可從執行檔讀出，這是刻意的設計。** 發給使用者的桌面程式本來就藏不住 client secret，GitHub 官方的 `gh` 也是[直接內嵌](https://github.com/cli/cli/blob/trunk/internal/authflow/flow.go)。單靠它讀不到任何使用者的 GitHub 資料，還需要該使用者的授權碼或 token，因此 Agenvoy 不特別隱藏它。

**Computer use** 讓 agent 透過 [CuaDriver](https://cua.ai/cua-driver) 操控桌面 App。在 `/config` → **Computer use** 或 Web UI 的 **Config › System › 第三方擴展** 開啟；只支援 macOS 與 Linux，不支援 WSL。GNOME 50 以上（Ubuntu 26.04、Fedora 44 起）暫時無法正常使用（[GitHub issue #3985](https://github.com/trycua/cua/issues/3985)）。`PATH`、`~/.local/bin` 與 `/Applications/CuaDriver.app` 都找不到 `cua-driver` 時，Agenvoy 先下載 `configs/jsons/cua_driver.json` 為該平台固定的版本，核對 SHA-256 後安裝（上限 10 分鐘）；Linux 上已安裝的版本比固定版本舊時也會升級。接著把 stdio server `cua-driver` 以 `<絕對路徑> mcp` 寫入 `mcp.json` 並連線；關閉時移除該 server 並中斷連線，CuaDriver 本身保留不解除安裝。安裝與連線在 daemon 背景進行，兩個介面都會顯示進度。macOS 上 CuaDriver 需要「輔助使用」與「螢幕錄製」權限，執行 `cua-driver permissions grant` 即可允許這兩項。agent 第一次呼叫 `mcp__cua-driver__*` 前會讀取 `computer_use` guide：能用檔案、CLI、API 完成就不碰 GUI，預設在背景操作，只有該動作在背景確認失敗（或視窗是 Stage Manager 縮圖）才改用前景，且除非你要求操作該 App，否則先以 `ask_user` 取得同意。

Linux 上的 Computer use 需要圖形桌面：daemon 沒有 `DISPLAY`／`WAYLAND_DISPLAY` 時會從 systemd 使用者環境取得，仍沒有就無法啟用，並回報 `[Unavailable] graphical session`。server 以 `<絕對路徑> mcp --legacy-mcp` 加上 `CUA_DRIVER_RS_ENABLE_WAYLAND=1` 註冊，才列得出 Wayland 原生視窗。啟用時也會設定 Wayland 的視窗擷取：KDE 執行 `cua-driver kwin-capture on`；GNOME 45–49 安裝並啟用內附的 `winrects@cua` 擴充，可能要登出再登入後 GNOME 才會載入。關閉時還原 KDE 設定或停用該擴充。GNOME 50 以上不安裝該擴充，因為用它擷取視窗會讓 GNOME Shell 當掉。

**App decompiler** 讓 agent 以 [Ghidra](https://github.com/NationalSecurityAgency/ghidra) 逆向分析本機執行檔（ELF、Mach-O、PE 或韌體）。在 `/config` → **App decompiler** 或 Web UI 的同一區塊開啟；支援 macOS 與 Linux，需要 `python3`。找不到可用的 Ghidra 時，Agenvoy 在背景執行 `brew install --formula ghidra`（上限 60 分鐘）。Linux 上缺少 Homebrew 時會先自動安裝，安裝腳本固定 commit 並核對 SHA-256；需要建立 `/home/linuxbrew/.linuxbrew` 或補裝 `git` 時會要求系統密碼。Homebrew 不能以 root 執行，請以一般使用者執行 Agenvoy。macOS 需先自行安裝 Homebrew。要使用自己安裝的版本，請設定 `GHIDRA_INSTALL_DIR` 與 `JAVA_HOME`。完成後加入內建工具 `script_ghidra_analyze`，產出 Markdown 報告：檔案資訊與雜湊、區段、匯入、匯出、字串、函式清單與主要函式的反編譯 C 程式碼。未指定 `output` 時，報告寫到工作目錄的 `<執行檔名稱>.ghidra.md`；會覆蓋執行檔本身的路徑一律拒絕。關閉時移除該工具，Ghidra 本身保留不解除安裝。

Agenvoy 本身也是 MCP server，走 stdio：`agen` 的 stdin 不是 TTY（有管線輸入）時就啟動 MCP server 而非 TUI。要掛進其他 agent 請自行寫入該 agent 的設定檔——Claude Code 用 `~/.claude.json`、OpenCode 用 `~/.config/opencode/opencode.jsonc`、Codex 用 `~/.codex/config.toml`：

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

Hook 是在任務固定時間點執行的 Python 或 JavaScript 腳本，可以中止任務。檔名為 `<state>.py` 或 `<state>.js`，只從 `~/.config/agenvoy/hooks/` 讀取（不讀工作目錄的 `.config/agenvoy/hooks/`，clone 下來的 repo 無法帶入會自動執行的 hook）；兩者都有時執行 `.py`。可直接請 agent 新增或修改（讀 `hook_generate` guide 取得各 state 與其 stdin 欄位，以 `write_hook` 寫入（每次寫入後自動檢查格式）、`test_script` 執行一次），或在 TUI 的 `/hook`、Web UI 的 **Hooks** 管理檔案。原本放在 `hooks/demo` 的各 state 範例腳本已移除（Removed after v1.6.1 (unreleased)），改由 `hook_generate` guide 列出各 state 的欄位。

| State | 執行時機 | stdin 欄位 | `success: 0` 時 |
| --- | --- | --- | --- |
| `before_user_send` | 新請求執行前 | `session`、`task_hash`、`input`、`time` | 以該原因取消任務 |
| `before_tool_call` | 每次工具呼叫前 | `session`、`task_hash`、`tool_name`、`tool_args`、`input_totals`、`output_totals`、`hit_totals`、`time` | 該次呼叫以該原因失敗，任務繼續 |
| `after_tool_call` | 工具呼叫成功後 | `before_tool_call` 的欄位，另加 `tool_result`、`input_tokens`、`output_tokens`、`hit`、`during_ms` | 告知模型停止呼叫該工具，任務繼續 |
| `after_tool_error` | 工具呼叫失敗後 | `session`、`task_hash`、`tool_name`、`tool_args`、`error`、`time` | 停止任務 |
| `after_ask_user` | `ask_user` 取得回答後；pending 任務恢復時取代 `before_user_send` | `session`、`task_hash`、`answers`（`[{question, answer}]`）、`time` | 停止任務 |
| `after_task_done` | 任務完成後 | `session`、`task_hash`、`input`、`result`、`input_totals`、`output_totals`、`hit_totals`、`during_ms`、`time` | 忽略 |
| `after_task_cancel` | 使用者取消任務後 | `session`、`task_hash`、`input`、`error`、`input_totals`、`output_totals`、`hit_totals`、`time` | 忽略 |

腳本從 stdin 讀取上述 JSON，在 `run_command` 的沙箱中執行，工作目錄為任務的工作目錄（沒有時為 `$HOME`），時限 30 秒（`HOOK_TIMEOUT`）；未設 `hook_network_disabled` 時允許網路。stdout 最後一行必須是 `{"success": 1|0, "debug": "...", "error": "..."}`；只有 `success: 0` 或 `error` 非空才會中止。崩潰、逾時、沙箱失敗或最後一行格式不符時略過該 hook：任務照通過繼續，並顯示 `<state>: skipped: <錯誤>` 的 hook 行。之前的 stdout 行與 stderr 以 `DEBUG` 寫入 daemon log。通過的 hook 若有 `debug`，會以 hook 行顯示在 TUI 與 Web 對話中，並保存在 session log。沒有腳本或檔案已移除的 state 一律通過。

### 生成 Skill、Script tool 與 Hook

請 agent 建立時，它會先讀對應的 guide（`read_guides` 的 `skill_generate`、`tool_generate` 或 `hook_generate`），再以 `write_skill`、`write_tool` 或 `write_hook` 寫入。每次 write 或 patch 寫入後立即檢查格式，回傳 `valid: <path>`，或 `invalid: <path>` 加上所有問題；agent 以 `mode=patch` 修到 valid，不詢問使用者。沒有獨立的 validate 步驟。

- **Skill**：整理會觸發它的需求（不清楚時以一次 `ask_user` 問完）→ 優先沿用既有 skill 與工具 → 寫入 `SKILL.md` 與需要的 `scripts/`、`references/` → 檢查 `SKILL.md` frontmatter（`name` 為 hyphen-case 且等於目錄名、有 `description`、不超過 1024 字、不含角括號；可帶其他 key）→ 每支腳本以 `run_command` 跑一次正常與錯誤輸入。`mode=copy` 從其他位置複製 skill 目錄進來，之後同樣檢查 `SKILL.md`。
- **Script tool**：只在沒有免金鑰的公開 API 可用時建立 → 寫入 `tool.json`，再寫 `script.py`（第一次寫入會回報另一個檔案不存在）→ 檢查工具目錄（只有已知 key、`name` 為 snake_case 且等於目錄名、`parameters` schema 合理、腳本存在）→ 以對應輸入跑 `test_script`，失敗則 patch 後重測，最多 3 次 → 呼叫新工具。
- **Hook**：選定 state → 已安裝時 patch 既有的 `<state>.py`／`.js`，否則依範本 write → 檢查（讀取 stdin、提到 `success`／`debug`／`error`、通過 sandbox 內的語法檢查、沒有被 `.py` 蓋掉的 `.js`）→ 以能觸發規則的輸入跑 `test_script`，直到回傳預期的 `success`。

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

TUI 的 `/session` 選擇器會依 ID 前綴分類：`cli-` 代表本機 CLI、`tg-` 代表 Telegram、`dc-` 代表 Discord、`chat-` 代表 Web／API；`temp-`（短期工作）的 session 不會列出。偵測到至少兩個群組時，選擇器會顯示 `all` 與各前綴分頁，並將目前 session 排在最前。Daemon 會以 `fsnotify` 監看新建立的 session 目錄，將 session ID 與設定名稱寫入 daemon log。

Session persona 現存於 history SQLite 資料庫。`self_id` 會正規化為小寫，只接受最多 32 個 ASCII 字母、數字、`_` 或 `-`，非空值必須唯一。舊版每個 session 的 `bot.json`、`status.json` 等檔案自 v1.1.2 起不再自動遷移。

## 使用方式

### 啟動 TUI

```bash
agen
```

尚無任何 session 時，TUI 啟動會直接建立一個隨機 id 的 session，不再詢問。直接輸入文字即在當前 session 執行；配色依終端的亮／暗背景調整，啟動時偵測一次，每次按 Enter 送出時再檢查。其餘皆為斜線指令，只打 `/` 會開啟選單，其中也包含已安裝的 skill 與排程項目。

開頭區塊顯示 Web UI 網址，Telegram 與 Discord 只在啟用時顯示。回覆中的 `[文字](https://...)`、`<https://...>` 與純網址，在支援的終端機（VS Code、Zed、iTerm2、WezTerm、Ghostty、Warp、kitty、Alacritty、Windows Terminal 與 VTE 系列）可以點擊；其他終端機以及 tmux、screen 內，連結顯示為「文字 (網址)」。指令輸出、回覆、確認視窗與記錄中的控制字元在顯示前會移除，外部文字無法改寫畫面或剪貼簿；`!` 指令輸出的顏色也一併去除。系統密碼依輸入內容原樣驗證，包含空白；Linux 的 `sudo` 可能先等待指紋，密碼頁會提示。

| 指令                       | 用途                                                                                                                                                                                                                                                                                                |
| -------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `/model`                   | 八個分頁，每個路由角色一個：**model** 挑選 session 模型（`auto` 或已註冊模型；Enter 原地套用不關閉視窗、`d` 移除游標所在模型並把使用它的 session 改回 `auto`、`t` 設定其 tier、`w`／`s` 上下移動調整 fallback 順序並以 `Enter:confirm` 儲存）與 `add` 新增 provider（`o` 開啟 provider 主控台），**reasoning** 挑選該 session 的等級（`auto` 或固定等級），**dispatch** 挑選路由模型或 `Decision Model`，**summary** 挑選摘要模型（`auto` 清除），**decision** 挑選 decision model（`disable` 關閉），**image**／**stt**／**tts** 各自挑選該角色的模型或 provider（`disable` 清除）。`/model <分頁名>` 或 `/model add` 可直接開啟對應畫面 |
| `/mcp`                     | 列出 MCP server（`d` 移除）並 `add` 新增；單一 server 可登入、設定 OAuth client、以 `tools` 多選設定免確認工具（第一列為 `all`）、重連；可搜尋的 `connector` 分頁一步加入 12 個預設 server 之一，也可用 `/connector` 開啟 |
| `/session` `/new`          | 以 self id 切換 session（`d` 刪除）或建立新的；清單橫跨兩種以上前綴時依 `all`／`cli-`／`tg-`／`dc-`／`chat-`／`temp-` 分頁；`/session` 清單下方可編輯當前 session 的 `name`／`self id`／`role`（`/session name\|id\|role` 直接開啟） |
| `/compact` `/reset`        | 同一個彈窗含三個分頁：`summary` 唯讀檢視目前滾動摘要；`compact` 以 LLM 分析移除冗餘對話；`reset` 重設 session（需二次確認）：`summary` 先重建摘要並保留，`all` 連摘要一併清除。`/compact` 開在 compact 分頁、`/reset` 開在 reset 分頁 |
| `/tool`                    | `~/.config/agenvoy/tools/script` 底下的 script 工具；`enter` 切換游標所在工具為 `allow`（免確認執行）或 `ask`，存於 `~/.config/agenvoy/allow_tool`，`o` 開啟工具資料夾，`d` 經確認後移至工具垃圾桶。`tool.json` 設了 `always_allow` 的工具顯示 `allow  tool.json`，只能改該檔。內建工具（`tools/.system`）也會列出，但不能以 `d` 移除，需到 `/config` 關閉 |
| `/skill`                   | 三個 tab。`permission`：Enter 切換目前這個 skill 的 `trust`／`ask`（見[信任層級](#權限模式)），`o` 開啟該 skill 所在資料夾，`d` 刪除 user 來源的 skill；`system`：多選官方 skill（按 Space 即時套用），勾選將 `github.com/agenvoy/skill-<name>` clone 至 `~/.config/agenvoy/skills/.system_design/<name>`，取消勾選則刪除；`source`：多選要讀取的外部 skill 來源（`claude`、`codex`、`copilot`、`opencode`、`agents`，即 `~/.<source>/skills`，按 Space 即時套用），取消勾選則略過 |
| `/role`                    | 列出、新增、編輯或刪除（`d`）role（標題＋描述）                                                                                                                                                                                                                                                     |
| `/channel`                 | 兩個分頁 `telegram`／`discord`：啟用（token 先驗證再存入）或停用該頻道，`d` 撤銷已授權對話                                                                                                                                                                                                          |
| `/config`                  | 可搜尋的設定清單，`enter` 修改游標所在項目：登入時自動啟動 daemon（macOS 走 launchd agent，Linux 走 systemd user unit）、回覆／WebUI 語言（`auto` 跟隨每則訊息，Web UI 則跟隨瀏覽器語言）、輸出資料夾（產生的檔案存放位置；留空為 `~/Downloads`）、channel admin（接收新對話驗證碼的已授權對話；留空則只寫 log）、official guide（是否注入官方模型指引）、command network（`command_network_disabled`）、hook network（`hook_network_disabled`）、LAN access（`lan_access_enabled`，只在 LAN build 列出；開啟前會先跳確認）、LAN allowlist（`lan_allowlist`，開啟 LAN access 後才列出）、computer use（安裝並連線 CuaDriver；WSL 不列出）與 app decompiler（安裝 Ghidra 並加入 `script_ghidra_analyze`） |
| `/schedule`                | 兩個分頁：`schedule` 合併列出週期（cron）與單次（task）排程（`enter` 立即執行、`d` 刪除），`permission` 切換排程信任狀態（`enter` 切換 `auto`／`trust`）；新增或編輯請直接交代 agent |
| `/pending`                 | 列出並恢復中斷的任務（`ask_user`、錯誤復原）；`d` 經確認後移除                                                                                                                                                                                                                                      |
| `/background`              | 即時跟隨執行中背景工作的 log 輸出                                                                                                                                                                                                                                                                   |
| `/hook`                    | 列出已安裝的 hook 腳本（`.py` 與 `.js`；同一 state 兩者都有時，以 `(primary)` 標出實際執行的 `.py`）；`enter` 開啟檔案，`d` 移到 `~/.config/agenvoy/hooks/.Trash`；尚未安裝任何 hook 時，`enter` 開啟 hooks 資料夾。見[生命週期 Hook](#生命週期-hook) |
| `/resume` `/log` `/usage`  | 重載可見對話；以 popup 開啟 `daemon.log`（最後 256 KiB、最多 2000 筆，解析成時間／層級／訊息，換行對齊訊息欄，層級配色與 Web UI 一致；開啟期間即時串流新行，未往上捲時停在最底）；查看各模型 token 用量（上方為本 session、下方為全部 session，24h／7d／28d） |
| `/key`                     | 編輯已儲存的憑證（`d` 刪除）                                                                                                                                                                                                                                                                        |
| `/update`                  | 確認後停止 daemon、執行 `agen update`（下載最新預先建置的 release）並離開                                                                                                                                                                                                                           |
| `/clear` `/exit` `/quit`   | 清除可見對話，或離開 TUI（`/quit` 為 `/exit` 的別名；daemon 繼續執行）                                                                                                                                                                                                                              |
| `/<skill>` `/sched-<name>` | 直接執行已安裝的 skill 或排程項目                                                                                                                                                                                                                                                                   |

輸入區為空時可用的快捷鍵：

| 按鍵                  | 動作                        |
| --------------------- | --------------------------- |
| `Shift+W` / `Shift+S` | 反向／正向切換 session 模型 |
| `Shift+A` / `Shift+D` | 切換 reasoning 等級（含 `auto`） |
| `Shift+F`             | 切換 fast mode              |
| `Shift+U`             | 在狀態列右下角顯示目前 session 模型所屬 provider 的額度（載入時顯示 spinner）；模型為 `auto` 或沒有額度來源時，跳出可查額度的 provider 選單，`agy` 分為 `agy`（Gemini 模型）與 `agy-claude`（其他模型） |
| `Shift+G`             | 切換是否載入工作目錄的 `CLAUDE.md`／`AGENTS.md` 專案指引；開啟時狀態列顯示檔名 |
| `Shift+Tab`           | 依 `⏸ safe` → `⏵⏵ auto` → `⚠ trust` 循環切換（見[權限模式](#權限模式)）；只要沒有任務在執行且未開啟指令選單即可使用 |

需要讀取資料的彈出視窗會先開啟並顯示 `loading...`，讀取完成後填入內容，沒有資料時直接在視窗內說明。在彈出視窗中，`esc` 會回到開啟它的上一頁，只有第一頁才會關閉；確認、密碼與 `ask_user` 視窗不理會 `esc`，須選擇選項；`/usage` 這類純列表視窗以 ↑／↓ 捲動而非選取。

任務執行中按 `esc`：尚未輸出任何內容時直接取消，否則詢問 **No**／**Yes cancel**／**Pause keep pending**。取消（含 `ctrl+c`、確認框中的 **Cancel task**，以及 `POST /v1/session/:id/cancel/:task_hash`）會結束任務，並以 `[Canceled]` 回覆保留在對話歷史中（任務原本失敗時附上最後的錯誤）；取消背景 job 不會影響仍在執行的母任務；暫停、確認框中的 **Abort task** 與其他中斷（逾時、視窗關閉等）只停止執行並保留 pending，可從 `/pending` 恢復。任務執行中只能送一般文字作為 steer，`/` 指令不會列出也不會送出。非彈窗狀態下 `esc` 依序為：先關閉 `/` 指令選單，再關閉 notice 區塊，再取消任務，再清空輸入，最後開啟背景任務選單。本 session 有背景任務在跑時，輸入框上方顯示 `N background task(s) running`；輸入框為空且沒有任務執行時按 `esc` 會列出 **No**、各背景任務與 **All**（兩個以上才有），選定後再確認一次即取消，其輸出不再回報。狀態列顯示 `Connecting` 時，一般訊息、Skill、`/pending` 與 cron 派發都不會送出；本機 `/` 指令照常可用。

### 管理 daemon

```bash
agen stop
agen update
```

執行 `agen` 時，若本機 daemon 尚未執行會自動啟動。

### 單次執行

```bash
agen -p "摘要這次 diff" --stream
git diff | agen -p "" --allow-edit -m auto -r high
```

`agen -p` 以新的 `temp-` session 在自己的程序內執行一則 prompt（與 `/v1/send` 共用同一段程式，不經 HTTP；必要時仍會自動啟動 daemon）並印出回覆；`-p` 為空時從 stdin 讀取。一律以 auto mode 執行，不會跳出確認。`config.json` 無法解析時直接報錯結束，請執行 `agen` 重置。

| 旗標 | `/v1/send` 欄位 | 預設 |
| --- | --- | --- |
| `-m`, `--model` | `model` | `auto` |
| `-r`, `--reasoning` | `reasoning` | `medium` |
| `--stream` | `stream` | 關閉 |
| `--work-dir` | `work_dir` | 當前目錄（相對路徑以此解析） |
| `--allow-edit` | `enable_edit` | 關閉（唯讀） |
| `--skip-sandbox` | 無；僅限 `agen -p` | 關閉（留在沙箱）；非常危險：agent 可不經確認使用 `sudo`、`$HOME` 外路徑與 `sandbox: false` |

加上 `--stream` 時，model、工具呼叫與 thinking 以 `⏵ Model(...)`、`⏵ Tool(...)`、`✻ ...` 印到 stderr，回覆串流到 stdout。錯誤 exit 1，取消 exit 130；`-p <prompt>` 之後若有多餘參數會直接報錯，prompt 請加引號。

### stdin MCP Server

當 stdin 不是終端機時，Agenvoy 會啟動 newline-delimited JSON-RPC MCP server：

```bash
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' | agen
```

支援 `initialize`、`notifications/initialized`、`notifications/cancelled`、`tools/list`、`tools/call` 與 `ping`。

### Web 與檔案回應顯示

後端會在 result、SSE、pending 與 multilog handler 間保留 `[SEND_FILE:...]` 標記，讓頻道 consumer 仍可取得檔案傳遞 metadata。Web dashboard 只在顯示訊息文字時移除標記，因此使用者看到的是回應內容，不會看到內部傳輸標記。 Telegram 與 Discord 送出前，會以與 `read_files` 相同的讀取規則檢查每個標記的檔案；不允許讀取的檔案不會送出，改在訊息中附上提示。

Web 對話以豐富格式渲染回覆：```` ```chartjs ```` 區塊顯示為圖表（bar、line、pie、doughnut、radar、polarArea、scatter、bubble），```` ```mermaid ```` 區塊顯示為圖（flowchart、sequenceDiagram、stateDiagram-v2、classDiagram、erDiagram、gantt、timeline），```` ```math ```` 區塊與行內 `$...$` 以 KaTeX 顯示數學公式，其餘程式碼區塊套用語法高亮；無法解析的區塊改顯示原始碼。Telegram 與 Discord 只收到純 markdown。Web 對話的模型與 reasoning 選擇存在瀏覽器 cookie（`agenvoy_model`、`agenvoy_reasoning`），每次 `/v1/send` 隨請求送出，不寫入 session；載入時顯示 session 的預設值，cookie 內的值仍可選時以 cookie 為準。檔案預覽標題列附帶鎖頭按鈕（狀態記於 cookie），開啟後僅允許預覽讀取敏感檔案，其他檔案路由仍維持封鎖。

Monitor、Config、Features 是獨立頁面：`/monitor/<tab>`（`usage`、`history`、`lessons`、`details`、`daemon`）、`/config/<tab>`（`model`、`connector`、`keychain`、`system`）與 `/features/<tab>`（`roles`、`schedule`、`tools`、`skills`、`hooks`）；`/monitor`、`/config`、`/features` 與未知分頁以 302 轉到該組第一個分頁。

Web UI 文字取自 `configs/jsons/locale/i18n/<lang>.json`（16 種語言），經 `GET /v1/i18n` 載入。第三方 script、樣式與字型列在 `page/vendor.json`，每個版本下載一次到 `~/.config/agenvoy/vendor`；每個檔案都須符合其 `sha384`，不符時中止同步、不寫入該檔。

v1.3.4 介面改版的逐頁比較見 [Web UI 介面差異比較](diff/README.zh.md)。

### HTTP API

Daemon 監聽 `127.0.0.1:17989` 與 `[::1]:17989`（`lan_access_enabled` 開啟時另加 LAN 位址），連接埠固定不可調整：

```bash
curl --fail-with-body -sS \
  -H 'Content-Type: application/json' \
  -d '{"content":"列出目前可用工具","persist":false}' \
  http://127.0.0.1:17989/v1/send
```

## 命令列參考

| 指令   | 語法                   | 說明                               |
| ------ | ---------------------- | ---------------------------------- |
| TUI    | `agen`                 | 開啟或連接本機 daemon 的互動式 TUI |
| 停止   | `agen stop`            | 停止 daemon                        |
| 更新   | `agen update`          | 執行內嵌在 binary 中的更新腳本；並移除殘留的 `/usr/local/bin/agen`（必要時使用 `sudo`），把登入啟動設定改指向 `~/.local/bin/agen`；LAN build 會下載 `-lan` 版本，更新後仍是 LAN build |
| 單次執行 | `agen -p <prompt> [flags]` | 在本程序內執行一則 prompt 並印出回覆（見[單次執行](#單次執行)） |
| Daemon | `agen --daemon`        | 直接啟動 daemon                    |
| MCP    | 非 TTY stdin 的 `agen` | 從 stdin 提供 MCP JSON-RPC         |

## HTTP API 參考

Daemon 綁定 loopback（`127.0.0.1` 與 `[::1]`），讀取 header 逾時 10 秒。所有路由先檢查 `Host`：只收 `localhost`、`127.0.0.1` 或 `::1`（任意 port），其餘一律 403，DNS rebinding 的網頁無法透過自己的網域連到 API。標示 **local** 的 endpoint 另外要求請求來源必須是 `127.0.0.1`／`::1`（`localhostOnly()` 守衛）——這些會動到 credential、設定檔或行程生命週期，設計上是給同機器的 dashboard 用，不是給遠端 client 呼叫。帶非 loopback `Origin` 標頭的 `POST`、`PUT`、`PATCH`、`DELETE` 一律回 403；`/v1/send` 只接受 `Content-Type: application/json`（否則回 415），網頁無法用表單或 `text/plain` 請求觸發執行。

LAN access 只編進 LAN build（build tag `lan`），包括 `make app ENABLE_LAN=1`、`make dev` 與檔名結尾為 `-lan` 的 release；預設 build 一律不聽區網、TUI 與 Web UI 不顯示此設定，`POST /v1/config/security` 帶 `lan_access` 回 403。LAN build 開啟 `lan_access_enabled`（`/config` → **LAN access**，預設關閉；daemon 免重啟即套用）時，daemon 另在各私有或 IPv4 link-local 網卡位址聽 `17989`，`Host`、`Origin` 與 **local** 守衛另收落在這些網卡子網內的 IP 字面值（不收網域名稱）。此時同網段任何裝置都能免密碼使用 API，含 **local** endpoint，只應短暫開啟。要限制來源時設定 `lan_allowlist`（`/config` → **LAN allowlist**，或 Web UI 的 **Config › System › 區網白名單**）：清單以外的其他位址，不論哪個路由一律回 403。核准受限確認（`password`）仍只接受本機來源。

**Agent 執行**

| Method | Path                   | 說明                                                                                                                                                                                                                                                                                         |
| ------ | ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `POST` | `/v1/send`             | 執行 Agent：`{content, stream?, session_id?, persist?, model?, reasoning?, work_dir?, skill?, rule?, task_hash?, exclude_tools?, enable_edit?, enable_markdown?, mode?}`。`model` 與 `reasoning` 只作用於這次請求，不改 session 預設：未帶 `model` 用 session 模型，`auto` 即使 session 已固定模型仍交給 dispatcher，未帶 `reasoning` 用 session 等級。`stream:true` 回 SSE 事件；`rule` 附加額外系統指示；`task_hash` 在該 pending 任務仍有背景 job 時接續它。未帶 `session_id` 時建立 `temp-`（`persist:true` 則 `chat-`）session；該 session 已在執行時改為 steer，回 `{session_id}`；`content` 為空回 400。帶 `enable_edit`，或沒有網頁確認 listener 時以 auto mode 執行：一律不跳確認；未設 `enable_edit:true` 時唯讀（擋寫入與非唯讀指令），且除非 `mode:2` 都留在沙箱（拒絕 `$HOME` 外路徑、`sudo`、`sandbox:false`）；不提供 `ask_user`、`store_secret` 與背景工具，開始時清除該 session 的路徑授權；被擋的呼叫回傳放行所需的方式。`mode` 指定[權限模式](#權限模式)：`0` safe（預設）、`1` auto、`2` trust，其他值回 400。不再接受 `enable_sandbox`；除了 `mode:2`，只有在終端機執行 `agen -p --skip-sandbox` 才能離開沙箱。`mode:2` 會跳過所有確認（含 `sandbox:false`），且任何連得到 loopback 的程式都能送出，包括沙箱內的 hook、script 工具與 `network: true` 指令。`enable_markdown:false`（預設 `true`）要求不含 markdown 語法的純文字回覆 |
| `GET`  | `/v1/info/version`     | 編譯時寫入的版本（`{version, dev}`）；未帶 tag 的建置 `dev` 為 true                                                                                                                                                                                                                          |
| `GET`  | `/v1/i18n`             | Web UI 字典，回 `{lang, dict}`。語言依 `reply_lang`；`auto` 時取 `?lang=`（瀏覽器語言，空值或未知時為 `en`）。該語言缺少的 key 以英文補上 |
| `GET`  | `/v1/log`              | SSE：不帶參數時只送 daemon `slog`（`EventDaemonLog`，`source` 為層級），與 TUI 標題列同一份來源；內含新對話驗證碼，故 daemon frame 僅對 loopback 來源附加。`?sessions=a,b` 於同一條連線加上該些 session 的事件，`replay=0` 略過回放，`daemon=0` 去掉 daemon frame。遠端來源必須帶 `sessions`。session 事件附後端格式化好的文字：`trace`（思考或工具呼叫行）、`tool_display`（工具呼叫與確認），確認事件另附 `confirm_title`、`restricted_lines`、`restricted_note`，各介面顯示的用詞一致 |
| `GET`  | `/v1/voice/live`       | **local** — WebSocket，轉接 Gemini Live 即時語音（需 `GEMINI_API_KEY`，缺少時以 close code 4401 關閉）；模型可透過 `send_to_chat`、`read_history`、`read_task` 與主對話互動 |
| `GET`  | `/v1/mcp/tools`        | 列出已連線 MCP server 註冊的工具（`mcp__*`）                                                                                                                                                                                                                                                 |

**模型**

| Method          | Path                            | 說明                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| --------------- | ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `GET`           | `/v1/models`                    | 列出已註冊模型（`{"models": [...]}` 名稱陣列，含 `auto`） |
| `POST` `DELETE` | `/v1/models` `/v1/models/*name` | **local** — `POST` 收 `{prefix, models}`，以 `models` 整組取代該 prefix 底下的已註冊模型（未列出的會被移除），回 `{ok, added, removed}`；`prefix` 須為 `GET /v1/providers` 的 provider id，或本機／自訂端點的名稱（`ollama`、`llama.cpp`，或經 `POST /v1/provider/compat/key` 記錄的名稱）。`DELETE` 移除單一模型，不存在回 404，使用中的 session 重設為 `auto` |
| `GET` `POST`    | `/v1/model`                     | **local** — 讀取或設定模型路由：`dispatcher`、`summary`、`image`、`decision`、`stt`、`tts`；讀取時另回傳 `image_options`、`image_providers`、`decision_options`、`audio_providers`。`dispatcher` 與 `summary` 使用已註冊模型名稱（`prefix@model`）；`image` 使用 provider 名稱（`openai`、`codex`、`xai`、`grok`、`gemini`、`openrouter`）；`decision` 必須是 `decision_options` 中的模型；`stt`、`tts` 必須是 `GET /v1/model/audio` 回傳的可用選項。`POST` 為部分更新，未帶或 `null` 不變，空字串清除設定，`off` 僅可作為清除 `image` 的別名。無效模型、provider 或音訊選項會被拒絕，且不會寫入。`dispatcher_beta` 為布林值；尚未設定 decision model 卻設為 `true` 時回 400。 |
| `GET`           | `/v1/model/audio`               | **local** — 列出由已設定 OpenAI、Gemini 與 OpenRouter provider 取得的 `stt_options`、`tts_options`；各清單快取 15 分鐘。                                                                                                                                                                                                                                                                                                                                                                                                                     |
| `GET` `POST`    | `/v1/model/priority`            | **local** — 讀取／調整已註冊模型的順序。順序決定 fallback 優先度，選中的模型失敗後，其餘模型由上而下依序嘗試（排除 `pass`），最後一個非 `pass` 模型為最後防線。`GET` 另回傳 `tiers`（`{model: tier}`）與 `tier_options`（`[{tier, detail}]`，空 tier 排在第一個）。`POST` `{models}` 依序把列出的名稱移到最前面，其餘接在後面；未知名稱回 400                                                                                                                                                                                            |
| `POST`          | `/v1/model/tier`                | **local** — `{model, tier}` 設定單一模型的 tier（`S` `A` `B` `C` `pass`）；`""` 清除。未註冊的模型或未知 tier 回 400                                                                                                                                                                                                                                                                                                                                                                                         |

**Session**

| Method                | Path                                        | 說明                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| --------------------- | ------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET`                 | `/v1/sessions`                              | 列出 session 與狀態；`?filter=all\|active\|permanent\|temporary` 篩選 |
| `GET`                 | `/v1/usage`                                 | **local** — 所有 session 在 24h／7d／28d 的 token 用量合計；每個模型另帶 `elapsed_ms`（模型送出耗時合計）與 `output_tps`（每秒輸出 token，僅計有量到耗時的紀錄）                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `POST`                | `/v1/session`                               | **local** — 建立 session，`{prefix}` 預設 `cli-`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `GET` `POST` `DELETE` | `/v1/session/:id`                           | **local** — 單一 session 的完整狀態：`id`／`self_id`／`name`／`role`（同時以 `rule` 回傳供舊客戶端使用）／`state`／`model`／`reasoning`／`levels`／`count`。`POST` 為部分更新，`self_id`／`name`／`role`（仍接受舊的 `rule`）／`model`／`reasoning` 皆選填，未帶（或 `null`）的欄位不動；`model: ""` 重設為 `auto`，`reasoning` 須為 `levels` 之一（`levels` 第一項為 `auto`）。`GET` 與 `POST` 回傳同一種物件，`self_id` 重複回 409。`DELETE` 移除 session 目錄、歷史、狀態與向量。`GET` 另接受 `?chat=1` 附上原始 action log（放在 `chat`）與 `?usage=1` 附上 24h/7d/28d 各模型 token 用量（放在 `usage`，與 TUI `/usage` 畫面同一套聚合邏輯，含 `elapsed_ms` 與 `output_tps`）；兩者預設關閉，因為 log 可能很大 |
| `GET`                 | `/v1/session/:id/task`                      | 列出可恢復的待完成（`ask_user`／confirm）工作；仍在執行中的不列入——執行期間每 55 秒刷新 ToriiDB 的 `action:<session_id>:<task_hash>`（TTL 60 秒），視窗關閉或程序被砍的任務一分鐘內會重新出現                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `GET`                 | `/v1/session/:id/task/:task_hash/questions` | 取得待完成工作的問題內容                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `POST`                | `/v1/session/:id/task/:task_hash/resume`    | 回答待完成工作並恢復執行                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `DELETE`              | `/v1/session/:id/task/:task_hash`           | 直接捨棄待完成工作，不回答                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `POST`                | `/v1/session/:id/cancel/:task_hash`         | 以使用者取消的方式取消單一執行中的任務，並一併移除其 pending，回 `{ok, cancelled:true}`；該 hash 不在本行程執行中時仍回 200 `{ok, cancelled:false, stale:true}`，並向該 session 發布取消事件 |
| `POST`                | `/v1/session/:id/confirm/:confirm_hash`     | 回覆等待中的工具確認：`{approve, remember?, allow_turn?, abort?, cancel?, reason?, password?}`：`abort` 停止任務並保留 pending，`cancel` 停止任務並刪除 pending，`approve: false` 時 `reason` 會回給 agent。核准受限路徑、`sudo` 指令或 `sandbox: false` 指令須帶 `password`，且只接受本機來源（否則 403），系統密碼錯誤回 401；確認已處理或逾時回 410                                                                                                                                                                                                                                                                                                                                                                                                              |
| `POST`                | `/v1/session/:id/memory`                    | **local** — 對該 session 執行一項記憶操作，由 `action` 決定：`summary` 重建滾動摘要並回 `count`；`compact` 丟掉較舊的訊息並回 `removed`；`reset` 清空對話並回 `removed`，且必須帶 `mode`——`summary` 保留滾動摘要（摘要無法產生時中止，避免遺失 context），`all` 連摘要一起清。session 不存在回 404，`action`／`mode` 不合法回 400                                                                                                                                                                                                                                                                                                                                                                                          |
| `POST`                | `/v1/session/:id/followup`                  | **local** — 依對話產生後續建議 `suggests`，session 尚無標題時一併產生並寫入 `title`，回 `{title, suggests}`；無歷史時回空值，session 不存在回 404 |
| `GET`                 | `/v1/session/:id/task/history`              | **local** — 該 session 已完成的任務清單（新到舊），每列 `{task_hash, end_at, objective, model, reasoning}`；`?keyword=` 對 objective 與紀錄內容做過濾                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `GET`                 | `/v1/session/:id/task/:task_hash/history`   | **local** — 單一已完成任務的完整 action 紀錄，以 JSON 字串放在 `content`；該 hash 沒有紀錄時回 404                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |

**Channel**

| Method   | Path                                         | 說明                                                                                                                                                                                                                                                                                                                                        |
| -------- | -------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET`    | `/v1/channel`                                | **local** — 所有 channel 讀取合在同一個物件：`telegram` 與 `discord` 各帶 `{enabled, username, has_token}`，`admin` 帶 `{channel, authorized, chats:[{value,type,id,name}]}`。`chats` 取自 `.telegram` / `.discord` 授權檔（先 tg 後 dc），`value` 可直接回送 `POST`；`authorized` 標示現行轉發目標是否仍在名單內（手打的 ID 會是 `false`） |
| `POST`   | `/v1/channel/telegram` `/v1/channel/discord` | **local** — `{action:"enable"\|"disable", token?}`。disable 會從 keychain 刪除 token 並清除使用者名稱；enable 只存 token 並切換設定 flag,刻意不做 TUI 那套 `GetMe` 驗證——daemon 既有的設定檔監看機制會自動重連 bot 並填回使用者名稱                                                                                                                                                            |
| `GET`    | `/v1/channel/:channel/chats`                 | **local** — `telegram` / `discord` 已完成驗證的對話，回 `{chats:[{value,type,id,name}]}`，來源是 `.telegram` / `.discord` 授權檔；未知頻道回 400。只有 bot 執行中才有意義，建議在 `GET /v1/channel` 回報 `enabled` 後才取用 |
| `DELETE` | `/v1/channel/:channel/chat`                  | **local** — `{id}`。從該授權檔移除一筆對話,該對話需重新驗證才能再與 bot 對話。id 不在名單上回 404                                                                                                                                                                                                                                           |
| `POST`   | `/v1/channel/admin`                          | **local** — `{value:"tg@<chatID>"\|"dc@<channelID>"\|""}`。設定新對話驗證碼的轉發目標,空字串清除;`value` 必填(省略回 400,避免誤送空 body 靜默清除)。只驗格式,不檢查該 ID 是否已在授權名單——未授權時 `NotifyAdminCode` 會 log warning 並讓驗證碼留在日誌                                                                                     |

**檔案與憑證**

| Method         | Path              | 說明                                                                                   |
| -------------- | ----------------- | -------------------------------------------------------------------------------------- |
| `GET`          | `/v1/file`        | **local** — 讀取 home 內的檔案；denied 與敏感路徑回 403，沒有參數可解除（`allow_sensitive` 移除於 v1.6.11；`PUT` 移除於 v1.3.15） |
| `GET`          | `/v1/file/open`   | **僅限 loopback**（LAN 拒絕；`Sec-Fetch-Site` 不是 `same-origin` 或 `none` 時拒絕）— 以系統預設程式開啟 `?path=` 指定、位於 home 內的檔案；帶 `reveal=true` 或為敏感路徑時改為開啟所在資料夾（目錄直接開啟）；denied 路徑回 403；不接受 URL |
| `GET`          | `/v1/file/locate` | **local** — 依純檔名搜尋候選路徑（`name`,可選 `dir=1`、`child`、`size`、`mtime` 過濾） |
| `GET`          | `/v1/workdir`     | **local** — 解析並驗證工作目錄（`?path=`）,回傳絕對路徑                                |
| `DELETE`       | `/v1/key`         | **local** — 依 `?key=` 刪除 keychain 中單一憑證，並從已記錄的鍵名清單移除。沒有讀取端點：憑證只能寫入與列出名稱 |
| `GET` `POST`   | `/v1/keys`        | **local** — 列出已記錄的憑證名稱，或以 `{key, value}` 寫入 keychain                    |

**Provider**

| Method   | Path                             | 說明                                                                                                                                                                                                                                                                                                                                                                     |
| -------- | -------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `GET`    | `/v1/providers`                  | **local** — 列出 provider 及其可用操作                                                                                                                                                                                                                                                                                                                                   |
| `GET`    | `/v1/providers/quota`            | **local** — `claude-code`（解析 `claude -p /usage`，不打 API）、`agy` 與 `agy-claude`（Antigravity 的 Gemini 與其他模型兩組，解析 `agy -p /usage`）、`codex`、`grok`、`copilot` 的剩餘額度與 `openrouter`、`deepseek` 的剩餘餘額，回 `{quota:{<id>:{remaining:{five_hour?,week?,total?,balance?}}}}`，平行取得，上限 10 秒。成功的結果在 ToriiDB 快取 3 分鐘並帶 `cached:true`；`?refresh=1` 清除快取重讀，存入 API key 或完成 OAuth 也會自動清掉該 provider 的快取。取不到的 provider 回 `error` 而非 `remaining`，且不進快取 |
| `GET`    | `/v1/model/quota?model=<name>`   | **local** — 單一模型所屬 provider 的最新剩餘額度，每次呼叫都重新查詢（逾時 15 秒）：`{"quota":"61%/40%"}`（5h／週／總額度百分比以 `/` 串接，餘額型為 `$12.34`），provider 不提供額度時回 `""`。Web 聊天在每次完成後呼叫 |
| `POST`   | `/v1/provider/:provider/key`     | **local** — 設定 API key。其他 provider 的 body 為 `{api_key}`，存為 `<PROVIDER>_API_KEY`；`cloudflare` 另需 `account_id`（可選 `gateway_id`）；`compat` 的 body 為 `{name, url, api_key?}`：網址記錄到 `compats`，有帶 key 時存為 `COMPAT_<NAME>_API_KEY`；不支援 API key 的 provider 回 400                                                                                                                                                                                                                                     |
| `GET`    | `/v1/provider/:provider/oauth`   | **local** — SSE OAuth 登入（帶有 `same-origin`、`none` 以外的 `Sec-Fetch-Site` 時拒絕）：`copilot` 為 device code（送 `{url, user_code}`）；`codex` 送瀏覽器 `{url}`，並由同時進行的 device code 登入送 `{device_url, user_code}`；`grok` 送瀏覽器 `{url}`；`claude-code` 與 `agy` 只檢查各自的執行檔；結束送 `{done, ok, error?}`，不支援 OAuth 的 provider 回 400 |
| `POST`   | `/v1/provider/:provider/oauth/code` | **local** — `{code}`，僅 `grok`。瀏覽器連不到 loopback listener 時，以 xAI 顯示的授權碼或 callback URL 完成等待中的登入；其他 provider、空值或驗證失敗回 400 |
| `DELETE` | `/v1/provider/:provider/oauth`   | **local** — 清除已儲存的 provider 登入（`codex`、`copilot`、`grok`）。token 的 keychain 鍵名由 OAuth 套件自己持有（`CODEX_OAUTH_TOKEN` 與各自的舊名）,因此改走它們的 `ClearToken`,而非 `DELETE /v1/key`                                                                                                                                                            |
| `GET`    | `/v1/provider/:provider/models`  | **local** — 以該 provider 的憑證向其官方端點列出可用模型（`claude-code` 與 `agy` 透過各自的本機 CLI），回 `{models, windows}`；`windows` 為 model id 對 `{in, out}` context 大小的對照，取自 `llm-io.agenvoy.com`，查無資料的模型不會出現。本機／自訂端點名稱（`ollama`、`llama.cpp` 或已記錄的名稱）會向該端點的 `GET /models` 查詢。上游失敗回 502，不支援列模型的 provider 回 400；清單快取 15 分鐘 |
| `GET`    | `/v1/provider/:provider/console` | **local** — 以 302 導向 provider 的主控台：`?page=key` 為 API key 頁、`plan` 為訂閱方案頁；provider 有方案頁時預設 `plan`，否則 `key`；該頁不存在時回 404                                                                                                                                                                                                                |

**MCP**

| Method       | Path                     | 說明                                                                                                                                                                                                                            |
| ------------ | ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET` `POST` | `/v1/mcp`                | **local** — 列出／新增 MCP server。`GET` 另回 `oauth: {name: bool}`,標示各 HTTP server 是否已持有 token                                                                                                                         |
| `POST`       | `/v1/mcp/remove`         | **local** — 移除 MCP server                                                                                                                                                                                                     |
| `GET`        | `/v1/mcp/status`         | **local** — 各 server 連線狀態                                                                                                                                                                                                  |
| `POST`       | `/v1/mcp/reconnect`      | **local** — 重連全部 MCP client 並重新註冊工具                                                                                                                                                                                  |
| `GET`        | `/v1/mcp/oauth?name=X`   | **local** — 單一 HTTP MCP server 的 SSE OAuth 登入（帶有 `same-origin`、`none` 以外的 `Sec-Fetch-Site` 時拒絕）,與 `/v1/provider/:provider/oauth` 同形狀:先送 `{"url":...}` 供瀏覽器開啟,結束送 `{"done":true,"ok":...}`(登入後重連失敗時附 `reconnect_error`)。10 分鐘逾時,客戶端斷線即中止 |
| `POST`       | `/v1/mcp/oauth/callback` | **local** — `{name, url}`。瀏覽器連不到 daemon 的 `localhost:17988` loopback listener 時,把 redirect URL 貼回來,code 由 query 取出。該 server 沒有等待中的登入回 400                                                            |
| `POST`       | `/v1/mcp/oauth/client`   | **local** — `{name, client_id, client_secret?, redirect_uri?}`。給拒絕動態註冊的 server 用的預先註冊 client;`redirect_uri` 預設 `http://localhost:17988/callback`,須與 provider console 完全一致。寫入前先清掉既有 token        |
| `DELETE`     | `/v1/mcp/oauth`          | **local** — `{name}`。同時清除該 server 的 token 與 client 註冊                                                                                                                                                                 |
| `GET`        | `/v1/mcp/connectors`     | **local** — 預設 connector 清單：`{connectors:[{name, label, description, url, added, oauth, needs_secret}]}`，`oauth` 表示已加入者是否已有 token |
| `POST`       | `/v1/mcp/connector`      | **local** — `{name, client_secret?}`。依名稱加入預設 connector（未知名稱回 404，同名 server 已存在回 409）；只有 `needs_secret` 為 true 時才需要 `client_secret`。之後經 `/v1/mcp/oauth` 進行 OAuth 登入 |
| `POST`       | `/v1/mcp/connector/remove` | **local** — `{name}`。移除 connector、中斷連線並清除其 OAuth 憑證 |

**Rule、工具與 Skill**

| Method                  | Path              | 說明                                                            |
| ----------------------- | ----------------- | --------------------------------------------------------------- |
| `GET`                   | `/v1/roles`       | **local** — 列出 `prompts/` 底下的 session prompt role（`.md`）；payload 同時放在 `roles` 與相容用的 `rules` |
| `GET`                   | `/v1/role/*name`  | **local** — 讀取單一 role                                                                                     |
| `POST` `PATCH` `DELETE` | `/v1/role`        | **local** — 建立／更新（可帶 `rename`）／刪除 role                                                            |
| `GET`                   | `/v1/tools`       | **local** — `~/.config/agenvoy/tools/script` 底下與內建（`tools/.system`）的 script 工具，回 `{tools:[{name, description, allowed, always_allow, files}], allow_path}`；`files` 為各工具的檔案路徑，工具在 `allow_tool` 內或其 `tool.json` 設了 `always_allow` 時 `allowed` 為 true，`allow_path` 為 `allow_tool` 檔案路徑 |
| `GET`                   | `/v1/tool/*name`  | **local** — 單一 script 工具（`script_<name>`），回 `{name, description, path, allowed, always_allow, files:[{path, content}]}`，`tool.json` 排第一；略過 dotfile、symlink、denied 或敏感路徑、非 UTF-8 與超過 1 MiB 的檔案。未帶名稱回 400，工具不存在回 404 |
| `POST`                  | `/v1/tool/allow`  | **local** — `{name}` 在 `allow_tool` 切換單一 script 工具，回 `{ok, allowed}`；工具不存在回 404，其 `tool.json` 設了 `always_allow` 時回 409 |
| `GET`                   | `/v1/skills`      | **local** — 列出已安裝的 skill                                  |
| `GET`                   | `/v1/skill/*name` | **local** — 讀取單一已安裝的 skill                              |
| `DELETE`                | `/v1/skill`       | **local** — 移除單一已安裝的 skill                              |
| `GET`                   | `/v1/hooks`       | **local** — 全部七個 hook state，格式為 `{name, label, files}`；`files` 含 `py` 與 `js` 兩筆，各帶 `path`、`exists` 與 `primary`（實際執行的那一個） |
| `GET`                   | `/v1/hook/*name`  | **local** — 單一 state，附各檔案的 `content`；尚不存在的檔案帶入其範例腳本。不存在的 state 回 404 |
| `PUT`                   | `/v1/hook`        | **local** — `{name, ext, content}` 寫入 `~/.config/agenvoy/hooks/<name>.<ext>`；state 或副檔名不合法、`content` 為空時回 400 |
| `DELETE`                | `/v1/hook`        | **local** — `{name, ext}` 將該腳本移到 `hooks/.Trash`；不存在時回 404 |

**排程與自動化**

| Method         | Path                  | 說明                                                                                                                                                                                            |
| -------------- | --------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET`          | `/v1/schedule`        | **local** — 以單一 `schedules` 陣列列出 cron 與單次任務，每筆帶 `type=cron\|task` 與 `trusted`；`?type=` 可只取其一                                                                              |
| `GET`          | `/v1/schedule/*skill` | **local** — 讀取 scheduler skill，回 `name`／`body`（SKILL.md 原文，含 frontmatter）／`files`（該資料夾內的其他檔案）                                                                           |
| `POST` `PATCH` | `/v1/schedule`        | **local** — 由 `name`／`content` 建立／更新 scheduler skill（`content` 自帶 frontmatter 則原樣寫入，否則由後端組出）並整組重綁到 `type=cron\|task`；切換 type 時同步刪除該 skill 在另一邊的排程 |
| `DELETE`       | `/v1/schedule`        | **local** — 刪除該 skill 的排程（帶 `type` 只刪一邊，不帶則兩邊都刪）；刪除後若無其他綁定則將 skill 移入 .Trash                                                                                 |
| `POST`         | `/v1/schedule/run`    | **local** — 立即觸發排程（`202 Accepted`）                                                                                                                                                      |

建立與更新的 body 為 `{type, name, content, expressions[], session_id?}`：`name` 須符合 `[A-Za-z0-9_-]{1,64}`；`type=cron` 時 `expressions` 為 cron 字串，`type=task` 時為未來的時間點。`POST` 遇到同名回 409，`PATCH` 找不到回 404；`DELETE` 收 `{skill, type?}`，沒有刪到任何排程回 404，否則回 `{removed, trashed}`；`run` 收 `{session_id, skill}`。

**白名單**

| Method       | Path            | 說明                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| ------------ | --------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET` `POST` | `/v1/allowlist` | **local** — 兩份白名單合在同一個物件，鍵為 `skill` 與 `tool`。skill 區塊為全域 `trust_skill` 的 `{skills, allowed, source}`；`GET` 以 `?prefix=` 縮小 tool 區塊。`POST` 收 `{skill: {name}}` 切換單一 skill、`{schedule: {name}}` 切換已綁定排程的信任狀態，與／或 `{tool: {prefix, entries}}` 只替換該前綴底下的免確認項目（與 TUI `/mcp` → tools 同一支），其餘規則不受影響；每個 entry 必須以 `prefix` 開頭，出現 `prefix*` 時收斂成單一項。未帶的區塊不動 |

**設定**

| Method       | Path                    | 說明                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| ------------ | ----------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `GET` `POST` | `/v1/config/startup`    | **local** — 讀取／設定登入時啟動。`POST` `{enable}` 寫入或刪除 launchd agent（macOS）／systemd user unit（Linux）；不會啟動或停止當前 daemon，下次登入才生效。兩個動詞都回 `enabled`（設定值，每次變更時記錄於 `config.json` 的 `startup` 鍵）與 `installed`（unit 檔目前是否真的存在）——unit 被 Agenvoy 以外的方式移除時兩者會不一致                                                                                                                                                                                                                                          |
| `GET` `POST` | `/v1/config/system`     | **local** — 讀取／設定 System 分頁。`GET` 回 `{reply_lang, languages:[{code,label}]}`，`languages` 為 select 選項且 `auto` 排第一。`POST` `{reply_lang}` 會將已知代碼正規化、寫入 `config.json` 並立即套用到執行中的 daemon；空字串等同 `auto`，未知值原樣保留並當作語言名稱交給模型                                                                                                                                                                                                                                                                                           |
| `GET`        | `/v1/config/reply_lang` | **local** — 唯讀取得已設定的回應語言，形狀直接供 prompt 使用。回 `{reply_lang, name, directive}`：`reply_lang` 為儲存的代碼、`name` 為人類可讀語言名稱（`auto` 時為空）、`directive` 為現成的指示句並含地區用詞注記（`auto` 時為空，代表跟隨每則訊息的語言）。設定值請走 `POST /v1/config/system`                                                                                                                                                                                                                                                                              |
| `GET` `POST` | `/v1/config/output_dir` | **local** — 讀取／設定 `output_dir`。`GET` 回 `{output_dir, resolved}`，`resolved` 為實際使用中的資料夾。`POST` `{output_dir}` 會展開 `~`、建立資料夾、寫入 `config.json` 並立即套用到執行中的 daemon，回 `{ok, output_dir, resolved}`；空字串恢復預設值，建立不了的路徑回 400                                                                                                                                                                                                                                                                                                 |
| `GET` `POST` | `/v1/config/official_guide` | **local** — 讀取／設定是否注入官方模型指引（預設關閉）。`GET` 回 `{enabled}`；`POST` `{enable}` 寫入 `config.json` 的 `official_guide_enabled` |
| `GET` `POST` | `/v1/config/skill_source` | **local** — 讀取／設定外部 skill 來源。`GET` 回 `{sources, disabled}`；`POST` `{disabled:[...]}`，未知來源回 400，儲存後重新掃描 skill |
| `GET` `POST` | `/v1/config/security` | **local** — 讀取／設定 Security 開關。`GET` 回 `{command_network, hook_network, lan_access, lan_available, lan_allowlist}`（`true` 表示允許網路／開啟 LAN；`lan_available` 表示此 build 是否編進 LAN access，未編進時 `lan_access` 恆為 `false`）。`POST` 可帶三個布林值與 `lan_allowlist`（IP 或 CIDR 陣列）中的任意幾個，寫入 `config.json` 的 `command_network_disabled`、`hook_network_disabled`、`lan_access_enabled`、`lan_allowlist`，回 `{ok}`；皆未帶或清單有無效項目時回 400，未編進 LAN access 的 build 帶 `lan_access` 或 `lan_allowlist` 回 403 |
| `GET` `POST` | `/v1/config/computer_use` | **local** — `GET` 回 `{supported, enabled, busy, step?, detail?, lines, elapsed, error?, grant_command?}`：`step` 為 `download`、`install` 或 `connect`，`lines` 為最後 8 行輸出，`elapsed` 為秒數。`POST` `{enable:true}` 啟動背景工作（上限 10 分鐘）：缺少時安裝 CuaDriver，再註冊並連線 `cua-driver` server，且立即回傳相同物件，結果以 `GET` 輪詢；`{enable:false}` 將其移除並中斷連線。不支援的平台回 400，另一個開關仍在進行時回 409 |
| `GET` `POST` | `/v1/config/ghidra` | **local** — App decompiler，請求與回應格式同 `computer_use`。`POST` `{enable:true}` 缺少時以 Homebrew 安裝 Ghidra（背景執行，上限 60 分鐘）並加入 `script_ghidra_analyze`；Linux 上安裝 Homebrew 需要 root 權限時，body 須另帶 `password`，缺少或錯誤時回 401 與 `need_password: true`；`{enable:false}` 移除該工具，保留 Ghidra |
| `GET`        | `/v1/system/update`     | **local** — 回 `{version, latest, update_available}`，`latest` 為 GitHub latest release 轉址指向的 tag，兩者不同即 `update_available` 為 true；取不到 release 時回 502 `{version, error}` |
| `POST`       | `/v1/cmd/update`        | **local** — 開啟終端機執行 `agen update`，回 202 `{status:"opened"}`（v1.5.1 起由 `POST /v1/system/update` 移至此）：macOS 透過 `osascript` 開 Terminal.app，WSL 以 `cmd.exe start wsl.exe` 進入目前的 distro，Linux 使用第一個可用的終端機模擬器（需要 `DISPLAY` 或 `WAYLAND_DISPLAY`，daemon 環境缺少時從 systemd user environment 取得）。更新失敗時視窗保持開啟直到按 Enter。無法開啟終端機時回 501 `[Unavailable] terminal`，請手動執行 `agen update` |

設定路由實際為單一的 `GET`／`POST /v1/config/:target`；未知的 target 回 404 `{"error":"unknown config target"}`，`reply_lang` 只能讀取。

**查閱**

| Method  | Path              | 說明                                                                                                                                                                                 |
| ------- | ----------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `GET`   | `/v1/torii/error` | **local** — 查閱工具錯誤記憶（Web 的 **Lessons** 分頁）。未帶 `keyword` 時列出紀錄，可用 `tool` 縮小範圍（`limit` 預設 50）；帶 `keyword` 時走與 agent 相同的搜尋（`limit` 預設 16） |
| `PATCH` | `/v1/torii/error` | **local** — `{id, action}`。改寫單筆 lesson 的 action；id 已不存在時回 404                                                                                                           |
| `GET`   | `/v1/daemon`      | **local** — 近 28 天的 `daemon.log`，放在 `content`；可用 `from`／`to`（`yyyy-MM-dd-HH-mm`）與 `keyword` 過濾                                                                        |

## 工具參考

註冊表有 35 個工具（含內部用的 `run_tool`）；`generate_image`、`generate_audio`、`find_chatbots` 與 `send_to_chatbot` 依前置條件註冊或從執行中排除，auto mode 另排除 `ask_user` 與 `store_secret`。涵蓋多種相關動作的工具以 `mode` 參數區分，而不是拆成多個名稱。

| 分類       | 工具                              | 用途                                                                                                                                                                                                                                                                                      |
| ---------- | --------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 工具系統   | `find_tools`                      | 發現既有工具並以工具回傳交付其 schema（`mode=search\|list`） |
|            | `run_tool`                        | 依名稱與 args 執行 TurnContext 工具清單中的工具（呼叫前先以 `find_tools` 取 schema）；`claude-code` 與 `agy` provider 不提供 |
|            | `write_tool`                      | 在 `~/.config/agenvoy/tools/script` 建立、修正或丟棄 script 工具的 `tool.json`／`script.py`（`mode=write\|patch\|remove`），每次寫入或修改後檢查格式並列出所有問題。`⏸ safe` 下需確認 |
|            | `test_script`                     | 在沙箱內以 stdin 傳入 JSON 執行單一 `.py` 或 `.js` 腳本（上限 60 秒）並回傳其 stdout——上線前的 script 工具 `script.py`，或 hook 檔 |
| Skill      | `run_skill`                       | 載入具名 skill 的參考素材                                                                                                                                                                                                                                                                 |
|            | `write_skill`                     | 修改 `~/.config/agenvoy/skills` 的唯一途徑：寫入、修改或丟棄 skill（`mode=write\|patch\|remove`），或從其他位置整個複製含 `SKILL.md` 的 skill 目錄進來，含二進位檔（`mode=copy`；略過 symlink 與敏感檔，名稱已存在時拒絕）；寫入、修改或複製 `SKILL.md` 後檢查其 frontmatter 並列出所有問題。改到已 trust 的 skill 會撤銷其 trust。`⏸ safe` 下需確認 |
| Hook       | `write_hook`                      | 在 `~/.config/agenvoy/hooks/` 建立、修改或移除 hook 腳本（`mode=write\|patch\|remove`），每次寫入或修改後檢查格式；新 hook 預設為 Python，指定時才用 JavaScript。`⏸ safe` 下需確認 |
| MCP        | `write_mcp`                       | 在 `~/.config/agenvoy/mcp.json` 新增、修改、移除或重連 MCP server（`mode=add\|patch\|remove\|reconnect`）；`command`（stdio，搭配 `args`／`env`）與 `url`（HTTP，搭配 `headers`／`auth`）互斥，值含遮罩密鑰時拒絕，`remove` 一併清除該 server 的 OAuth token。`⏸ safe` 下需確認 |
| 排程         | `find_schedules`                  | 列出本 session 的單次（`task`）與週期（`cron`）排程（`target=task\|cron\|all`） |
|            | `write_schedule`                  | 把排程改到新時間（`mode=patch`）、取消排程（`mode=remove`），或把排程 skill 綁定到時間（`mode=write`，只用於 `cron_generate` 流程）；`target=task\|cron`。`⏸ safe` 下需確認 |
| 檔案       | `find_files`                      | 以目錄、檔名樣式或內容定位（`mode=list\|glob\|search`）；glob 依修改時間由新到舊排列；search 以 `offset`／`limit` 分頁（每頁 256），回傳符合的路徑、次數與前 5 個命中行號（`output=files`），或帶行號的符合行，可加 `context_lines` 前後文（`output=content`）；`multiline` 讓 regex 可跨行比對 |
|            | `read_files`                      | 批次讀取文字、PDF、DOCX、PPTX、CSV／TSV、圖片與音訊／影片（回傳逐字稿）；預設 2048 行，文字檔被截斷時結尾會標示下一個 `offset`；`lines` 讀取文字檔指定行號前後各 `context_lines` 行（預設 64）；`full: true` 回傳完整檔案，不經 decision model 篩選；同一路徑可在一次呼叫中重複出現 |
|            | `write_file`                      | 建立、修改或移除檔案（`filename` 與 `mode=write\|patch\|remove` 必填；整份內容放 `write_content`，修改放 `patch_contents`）；覆寫或修改既有檔案前，必須在同一次執行中先以 `read_files` 讀過，且檔案之後未在磁碟上被改動；仍含 `read_files` 行號範圍標記的內容會被拒絕。`mode=remove` 把檔案移到暫存而非直接刪除（可用 `restore_file` 找回），一律要求確認；一次移除多個檔案改用 `run_command` 的 `rm` |
|            | `restore_file`                    | 工具改過的每個檔案的版本紀錄（`mode=list\|read`），或還原（`mode=restore`）：`list` 取得的 `version`，或把某個 task 動過的檔案全部還原到執行前（`task_id`，可用 `filename` 限定單檔；以 `version` 還原時忽略 `filename`）。`mode=restore` 一律要求確認 |
|            | `write_result`                    | 將長篇成果存為 `report-<時間>.md` 或 `.html`，放在輸出資料夾（`output_dir`；預設 `~/Downloads`，不存在時為 `~/.config/agenvoy/download`）；模型只提供內容，內容以 `<!DOCTYPE html>` 或 `<html>` 開頭時存成 `.html`，其餘存成 `.md`；同一秒內檔名已存在時依序加上 `-1`、`-2`... 流水號。`html` 寫入前會先檢查：inline script 須可解析、每個 `T.init` 目標 id 須存在；有載入 QuickUI（`@pardnchiu/quickui@`）的頁面，`{{ }}` 與 `:if` 不得含運算式（`&&`、`\|\|`、`=>`、三元運算、`.toFixed(`）；任一不符即不寫入並回傳問題清單 |
| 執行環境       | `run_command`                     | 在工作目錄以沙箱約束執行二進位並等待結束；watcher（`--watch`、`chokidar`，或會啟動 watcher 的 package script，含經 `sh -c` 與 `package.json` 展開者）在前景執行時拒絕，只能以 `background: true` 執行。argv 命中唯讀白名單（`configs/jsons/read_only_command.json`，523 條，可用 `read_only_command` 追加）時不需確認，並與其他唯讀呼叫並行執行；`sh -c`／`bash -c` 腳本須每個內層指令都命中，且不含變數賦值、`export`、`printf -v`、算術與參數展開；版本查詢條目（`--version`、`-v`）須整個 argv 相符，git 全域旗標只收明列項；其餘除非命中使用者的 allow 規則、本輪全部允許，或處於 [auto 模式](#權限模式)，否則跳確認。argv 任一參數落在敏感路徑（`sensitive_path.json`）即取消命中，所以 `cat` 雖在清單內，`cat ~/.aws/credentials` 仍會跳確認。條目以 `bin`、`bin sub`、`bin sub sub` 三種形式比對，第四段永不參與比對，更長的形式只能收斂成這三種。沙箱禁網，`git clone`／`fetch`／`push`、`npm install`、`pip install`、`go mod download`、`curl`、`wget` 都會解析不到主機，除非該次呼叫帶 `network: true`；在 `⏸ safe` 下帶了就跳確認，也不再比對唯讀白名單。沙箱只允許寫入 `$HOME`，需寫入其外的絕對路徑時於 `write_paths` 宣告；root 擁有的目標以 argv `['sudo', '<binary>', ...]` 執行（不接受 sudo 參數，也不可放在 `sh -c` 內），會以 `sudo -n` 在沙箱外執行，取消時由 `sudo` 轉送 SIGTERM，root 程序會一併結束；`sandbox: false` 以使用者身分在沙箱外執行（Homebrew 需要，且不可加 sudo）。三者都須經使用者以系統密碼核准。執行失敗，或輸出看起來是網路或權限錯誤時，回傳內容附上重試提示：`network: true`（Command network 關閉時改為請使用者開啟）、對寫不進的路徑宣告 `write_paths`，最後才是 `sandbox: false`。`rm` 改為移至垃圾桶（`sudo rm` 會直接刪除）；macOS 的 `open` 改走 `open_file`。單純抓 URL 走 `fetch_page`／`http_request`；裝系統套件用 `sudo` 加 system prompt Host OS 行列出的套件管理器（該行也列出作業系統版本），或以 `sandbox: false` 執行 `brew`。`background: true`（僅限 TUI 請求，auto mode 下不可用）在背景啟動指令並立即回傳 task id：結束時回報輸出，輸出行命中錯誤關鍵字（`keywords`，內建預設清單）時，指令執行中也會回報；`timeout_min` 可提早停止。回報方式見[背景任務](#背景任務)，執行期間的輸出寫在 `sessions/<id>/background/<task>.log`，結束後刪除 |
|            | `open_file`                       | 以系統預設處理程式開啟檔案、URL 或系統設定（如 `x-apple.systempreferences:`）；URL 只接受 `http`、`https`、`mailto`、`x-apple.systempreferences` 或 `ms-settings` scheme（其餘拒絕）；本機檔案免確認，URL 一律跳確認 |
|            | `download_file`                   | 將 URL 存到 `output_file`（相對路徑放在輸出目錄下）。預設把原始回應串流寫入暫存檔再改名就位（`timeout` 預設 120 秒，上限 600），回傳 `url`、`output_file`、`size_bytes`，伺服器有送 `X-Sha256` 時另附 `sha256`；`render=true` 以帶使用者 Chrome 登入的瀏覽器渲染頁面，依 `output_type`（markdown／html／json）整頁存檔，不限大小。覆蓋既有檔案前會先記錄原內容，可用 `restore_file` 還原；結果會註明是否記錄成功 |
| Agent 協調   | `invoke_subagent`                 | 將子任務委派到獨立 session（`mode=invoke\|list`）；invoke 必填 `model`（可為 `auto`，未註冊或 `pass` 層級的模型會被拒絕），`reasoning` 預設 `auto`，不合法的值直接報錯；子 session 固定排除 `invoke_subagent`、`write_file`、`restore_file`、`write_result`、`read_html_templates`、`generate_*`、`open_file`、`write_schedule`、`store_secret` 等寫檔或有持久副作用的工具 |
|            | `write_todo`                      | 使用者即時看得到的任務清單                                                                                                                                                                                                                                                                |
|            | `ask_user`                        | 暫停提問。TUI 為 inline 提問：執行不中斷、該次工具呼叫不設逾時，回答後接著跑。其他頻道則中止執行並把狀態寫成 pending 快照，由回答續跑（快照中 args 截 4 KiB、tool result 截 32 KiB） |
| 網路       | `search_web`                      | DuckDuckGo 結果與 Google News 標題一次取得；有 decision model 時剔除與請求無關的結果                                                                                                                                                                                                                                                |
|            | `fetch_page`                      | 以帶使用者 Chrome 登入的瀏覽器取得頁面內容（`output_type`：markdown／html／json；另有 `same_session`、`headless`、`scroll`）；`http://` 會改為 `https://`；agent 會先查看網站的 `/llms.txt`，有列出對應的 `.md` 頁面就優先抓取。結果跨 session 快取 30 分鐘（`force` 重新抓取）；HTTP 狀態 400 以上、標題顯示找不到頁面或內容為空時，該 URL 標記為失敗，之後的呼叫直接略過（5xx 12 小時、空內容 72 小時、其餘 90 天），帶 `force` 除外。markdown 與 json 超過 1 MiB 只保留前 1 MiB，html 超過 1 MiB 直接拒絕；json 以節點陣列回傳。有 decision model 時，markdown 會去除頁面雜訊，與請求無關的內容會被過濾或不交給模型（見 [Decision model](#decision-model)）                                                                                                                                                                                                                                                  |
|            | `http_request`                    | 原始 HTTP 呼叫，含 multipart 上傳；連線時（每個解析出的 IP）與每次重新導向（最多 10 次）都拒絕 loopback 與私有位址（含 `100.64.0.0/10`），重新導向與 DNS rebinding 都到不了；`net_white_list` 主機不受此限                                                                                                                                                                                                                                                         |
|            | `read_public_apis`                | 免金鑰公開 API 目錄：列出分類，或某分類下每個 API 的說明、HTTPS 標記與文件網址；找到合適的就以 `fetch_page` 讀文件、`http_request` 呼叫，不建工具。需求明確對應分類時直接查該分類；分類不存在時錯誤附上分類清單 |
|            | `read_html_templates`             | HTML 頁面範例庫（`mode=list\|read`） |
| 狀態         | `read_history`                    | 本 session 的執行紀錄與對話（`target=chat`，`mode=list\|tool_list\|tool\|read\|search`），或跨 session 保留的工具失敗紀錄與對應解法（`target=error`，`mode=search\|read`） |
|            | `store_error`                     | 儲存工具失敗與解決它的方法；只保留 `outcome=resolved` |
|            | `read_guides`                     | 依 `topics` 一次取得多個主題的完整推理規則 |
| 基礎支援   | `calculate`                       | 對字面數字做算術與數學函式；不支援單位、變數與日期（匯率以數字傳入）。只接受十進位字面值，`^` 為次方（優先序最高、右結合），整數維持精確，任一運算元為浮點數時結果為 float64，NaN／Inf 視為錯誤                                                                                                                                                                                                                                                                      |
|            | `store_secret`                    | 遮蔽輸入並存入 keychain                                                                                                                                                                                                                                                                   |
| 條件註冊   | `generate_image`                  | 文字生成圖片並存檔；`reference` 圖片經讀取邊界檢查，內容須為 png、jpg 或 webp——image generator 為 off 時排除                                                                                                                                                                                                                                         |
|            | `generate_audio`                  | 文字轉語音並存檔——未選 TTS 模型時排除                                                                                                                                                                                                                                                     |
|            | `find_chatbots`、`send_to_chatbot` | 跨頻道推送——daemon 啟動時有啟用 Telegram 或 Discord 才註冊 |
|            | `invoke_subagent` (`background`)  | 在背景啟動 subagent，完成時回報存好的報告路徑，用於很可能超過 5 分鐘、或使用者要求晚點再通知的子任務；回報方式見[背景任務](#背景任務)；與 `run_command` 的 `background: true` 共用每個 session 的背景任務上限——非 TUI 請求與 auto mode 下拒絕 |

工具依名稱排序，tool payload 只帶 `find_tools`、`run_tool`、`run_command`、`read_guides`、`write_todo`、`ask_user`、`read_files`、`write_file` 八個完整 schema，其餘工具只以名稱列在每輪注入的 TurnContext；模型先以 `find_tools` 取得 schema（以工具回傳內容交付，不寫回 tool payload），再經 `run_tool(name, args)` 呼叫。`find_tools` 會把通用的備援工具（`search_web`、`fetch_page`、`download_file`、`http_request`、`generate_image`、`generate_audio`）排在其他命中結果之後並標記 `system_default`，有合適的 MCP 或 script 工具時優先選它。未先取 schema 就呼叫時，執行器會自動回傳該 schema 並要求重新呼叫；直接以名稱呼叫這八個以外的工具會被拒絕。相同工具呼叫改回傳衝突錯誤而非快取內容，近似的 `run_command` 呼叫會依正規化 token 相似度與檔案內容摘要攔截，`run_command` 失敗時改回傳結構化 `msg.Upstream`／`msg.Timeout` 錯誤；重複命中會逐步拉升採樣溫度並於 5 次後中斷迴圈。`write_file(mode=write)` 覆寫既有檔案時回報 `overwrite`，`mode=patch` 回報磁碟大小、總行數與合併後的改動行號區間及增減行數，`read_files` 快取清除改以 `AbsPath` 與 `RealPath` 正規化比對。工具失敗的結果末尾附 `next:` 提示：錯誤指向憑證缺漏或被拒時指向 `store_secret`，沙箱無法啟動時附上要交給使用者的設定指令，可修改的 script tool 失敗時指向 `write_tool(mode=patch)` 再 `test_script`，其他情況提示改用別的方法成功後以 `store_error` 記錄。因此整個 session 的工具序列化結果逐位元組不變，prompt 快取得以保留。`claude-code` 與 `agy` provider 不使用 `run_tool`：收到所有工具名稱與同一組預載工具（`configs.PRELOAD_TOOLS`，不含 `run_tool`）的完整 schema，預載工具直接呼叫，其他工具待 `find_tools` 回傳 schema 後以名稱呼叫。`find_tools` 不會回傳預載工具。`write_file` 的 patch 模式以 `patch_contents` 傳入多筆 `{old_string, new_string}`（另可帶 `replace_all`）；`new_string` 取代 `old_string`，插入則是在 `new_string` 開頭重複 `old_string`。每一筆都對寫入前的磁碟原始內容比對，因此列出順序不影響結果。任一筆 `old_string` 為空或在磁碟上找不到（彎引號與直引號視為相同），整批都會拒絕，因為只要一個錨點不符，就代表模型對檔案的認知已過時；`old_string` 在未帶 `replace_all` 時比對到多處、兩筆覆蓋同一段，或整批套用後會讓非空檔案變成空白，也同樣整批拒絕。以上情況都不寫入。`old_string` 與 `new_string` 相同的筆會直接略過、不另回報，全部都被略過時不寫檔。刪除文字（`new_string` 為空）時，每個命中處後面緊接的換行也會一併刪除。

### 背景任務

`invoke_subagent` 與 `run_command` 的 `background: true` 只在 TUI 請求時可用，auto mode 下不可用。每次呼叫開一條 leg；同一回合開的 leg 自成一組，存於 `sessions/<id>/background/job_*.json`，整組保留第一個非空的 `objective`（這組要達成什麼，需能獨立閱讀）與 `next`（拿到報告後要做什麼）。發起的任務不會等待：照常結束並寫入任務歷史。leg 回報時：

| 發起的任務 | 處理方式 |
| --- | --- |
| 仍在執行 | 報告加入它的下一輪；在它即將結束時才送到的報告會讓它多跑一輪 |
| 暫停或等待 `ask_user` | 報告先保留，任務恢復時一併帶入 |
| 已結束 | 等整組 leg 全部完成，才以 `objective`、`next`、所有報告與發起任務的 id（可用 `read_history` 讀取）另開一輪，只執行一次；報告已全部被發起任務收走的組不會執行 |

取消或暫停發起的任務會停止它的 leg；單一 leg 可從 TUI 背景任務選單（`esc`）取消。每個 session 最多同時執行 `MAX_BACKGROUND_TASKS` 條 leg，兩種合計。

## 架構

請參閱完整的 [Architecture](./architecture.md) 與繁體中文 [架構](./architecture.zh.md)。

## 開發輔助 Skills

用於輔助本專案開發與維護的 skill，皆以 LLM 驅動：

### 文件生成

| Skill | 用途 |
| :-- | :-- |
| [skill-commit-generate](https://github.com/agenvoy/skill-commit-generate) | Commit message 生成 |
| [skill-version-generate](https://github.com/agenvoy/skill-version-generate) | Tag 與變更日誌內容生成 |
| [skill-readme-generate](https://github.com/agenvoy/skill-readme-generate) | README 文件生成 |
| [skill-wiki-generate](https://github.com/agenvoy/skill-wiki-generate) | 文件網站生成 |
| [skill-seo-optimize](https://github.com/agenvoy/skill-seo-optimize) | 關鍵字分析與 SEO 優化 |

### 專案優化

| Skill | 用途 |
| :-- | :-- |
| [skill-log-optimize](https://github.com/agenvoy/skill-log-optimize) | Log 與錯誤訊息格式優化 |
| [skill-extract-official-guide](https://github.com/agenvoy/skill-extract-official-guide) | 官方模型指南萃取 |
| [skill-prompt-optimize](https://github.com/agenvoy/skill-prompt-optimize) | System prompt / tool description / skill description 優化 |

### 測試與審查

| Skill | 用途 |
| :-- | :-- |
| [skill-go-vuln-scan](https://github.com/agenvoy/skill-go-vuln-scan) | 漏洞分析 |
| [skill-go-test-generate](https://github.com/agenvoy/skill-go-test-generate) | Go 測試檔生成 |

## License

本專案採雙授權：開源使用適用 [AGPL-3.0](../LICENSE)，無法滿足其原始碼公開義務者可洽詢商業授權，詳見 [COMMERCIAL.zh.md](./COMMERCIAL.zh.md)。

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
