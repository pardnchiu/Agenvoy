# Agenvoy 系統架構：Go 語言實作的 AI Agent 執行引擎與 MCP 伺服器

最後更新：2027-01-01

> 返回 [README](./README.zh.md)

## 概覽

Agenvoy 是在個人電腦上執行的 Go Agent 執行環境。

- **共用執行引擎**：TUI、Web 儀表板、HTTP API、Telegram／Discord 與 MCP client
- **獨立介面**：stdin MCP server 只提供生成與 extension 工具，不經過執行引擎
- **資料留在本機**：session、排程與歷史

```mermaid
graph TB
    User[使用者] --> TUI[CLI／TUI]
    User --> Web[Web API／聊天頻道]
    Client[MCP Client] --> MCPServer[stdin MCP Server]
    TUI -->|daemon.sock| Daemon[本機 Daemon]
    Web --> Daemon
    Daemon --> Exec[Agent 執行器]
    MCPServer --> ToolBox[script_／ext_ 工具]
    Exec --> Router[模型路由器]
    Exec --> Skills[Skill 比對]
    Exec --> Tools[工具註冊表]
    Exec --> Sessions[Session／歷史／記憶]
    Tools --> Guard[確認、權限與沙箱]
    Daemon --> Channels[Telegram／Discord]
    Daemon --> Scheduler[排程器]
    Tools --> MCPClient[外部 MCP Server]
```

## 模組：進入點與執行模式

| 進入點 | 行為 |
| --- | --- |
| `agen` | 開啟 TUI；daemon 未執行時自動以 `--daemon` 啟動 |
| `agen -p <prompt>` | 在自己的程序內執行一次，不經 HTTP；以 `temp-` session 呼叫 `app.Send`（與 `/v1/send` 共用） |
| `agen stop`／`agen update` | 停止 daemon／執行更新器 |
| stdin 非 TTY | 啟動 stdio JSON-RPC MCP server |
| Web 儀表板 | daemon 提供於 `http://127.0.0.1:17989` 與 `[::1]:17989` |

**TUI 與 daemon**

- 除了 `agen -p`，所有 Agent 都在 daemon 執行；TUI 經 `~/.config/agenvoy/daemon.sock`（權限 0600，newline-delimited JSON）送出指令並渲染事件
- TUI 發起的任務綁定連線：關閉 TUI 即停止，可從 `/pending` 接續
- 連不上 daemon 時顯示 `Connecting`，每 5 秒重連；需要 daemon 的輸入暫停送出
- `config.json` 無法載入時詢問是否重置：`y` 把原檔改名為 `config.json.corrupt` 並重建，其他答案退出
- 所有 log、警告、錯誤與聊天頻道驗證碼都顯示在 notice 框（顯示 4 行、保留 32 行；`Tab` 往上捲，`Esc` 清除）

**共同執行流程**

1. `exec.Prepare`：重新掃描 Skill、在 TUI 以外排除 TUI 專用項目、解析 `/<skill_name>`
2. `exec.Run`：查找 Skill、記錄輸入、以 `exec/model.Route` 選模型、建立 session 並執行

subagent 以 `isSub=true` 直接呼叫 `exec.Run`；排程以頂層任務執行。各入口只負責傳輸、授權與呈現；Telegram 與 Discord 共用回覆流程。TUI 與 daemon 都監看 `config.json` 並重新載入模型；daemon 另會重連聊天 bot。

**選模型**

- 固定模型的 session 不走 dispatcher，也不 fallback
- `auto`：dispatcher 依工作類型（`code`、`chat`、`fetch`、`research`、`work`）與 tier（`S` `A` `B` `C` `pass`）排序；未設 tier 時依名稱推斷，無法辨識為 A
- 設定 `decision_model` 時與 dispatcher 模型同時執行，先取得有效回答者勝出；3 秒沒回應即採用 dispatcher 的回答
- 延續上一則請求時沿用前一個模型與 reasoning，以重用快取
- 同 tier 依序為 `claude-code`、`codex`；同一模型有多個 provider 時依 `claude-code`、`codex`／`grok`／`agy`、`copilot`、直接 API、`openrouter`。`research` 類把 context 較小的 `copilot` 排到最後
- reasoning 為 `auto` 時由工作類型決定；請求自帶的等級優先
- 失敗或串流無回應時依已註冊順序往下找，略過 `pass` 與同 provider 的模型；候選先做 10 秒健康檢查，最多 4 輪
- subagent 每條 leg 必填 `model`，`auto` 依序採用 session 固定模型、dispatcher
- dispatcher、summary、圖片、STT 與 TTS 模型各自設定；`Shift+F` 的 fast mode 只存在於目前行程

模型設定與 tier 規則見[使用文件](./doc.zh.md#模型-tier)。

```mermaid
graph TB
    Input[CLI／TUI 輸入] --> Mode{啟動模式}
    Mode --> TUI[互動式 TUI]
    Mode --> DaemonCmd[Daemon]
    Mode --> MCP[非 TTY stdin：MCP Server]
    TUI --> Fast{輸入區為空時 Shift+F}
    Fast --> Default[預設模式]
    Fast --> FastMode[Fast mode]
    Default --> Calls[模型呼叫]
    FastMode --> Calls
    Calls --> Router[go-llm-router]
```

## 模組：Daemon、Web 與 HTTP API

**啟動順序**

1. runtime 設定、ToriiDB、清除過期的執行中標記、SQLite 歷史與用量表
2. STT 轉錄、聊天工具、Web 資源、沙箱檢查、subagent 與 Skill scanner；MCP 在背景連線
3. 排程器、系統 cron（每 15 分鐘摘要、每 30 分鐘清理 session）、config／session 監看、Telegram／Discord
4. Web 確認 listener、IPC socket、HTTP API（read-header 逾時 10 秒）

**Web 資源**

- 前端在獨立 module `github.com/pardnchiu/agenvoy-webui`，編進執行檔後由 `/` 提供；開發時以 `AGENVOY_PAGE_DIR` 改讀磁碟
- 第三方檔案須符合該 module `vendor.json` 的 `sha384`，不符即中止且不寫檔
- `GET /v1/i18n` 依 `reply_lang` 提供 16 種語言；`auto` 依瀏覽器語言，缺字回退英文

**存取限制**

| 檢查 | 範圍 | 規則 |
| --- | --- | --- |
| `lanAllowed` | 所有路由 | 設定 `lan_allowlist` 時，拒絕清單外的非 loopback 來源 |
| `hostOnly` | 所有路由 | `Host` 只收 `localhost`、`127.0.0.1`、`::1`；開啟 LAN access 時另收網卡子網內的 IP |
| `localhostOnly()` | session 管理、模型路由、憑證、MCP、角色、工具、Skill、hook、排程、設定、檔案、用量、頻道、語音、log 與更新 | 只收 loopback 來源；開啟 LAN access 時另含上述子網 |

Agent 執行、確認、取消、pending、session／模型清單、版本、i18n、SSE log、`/v1/mcp/tools` 與靜態資源不套 `localhostOnly()`。LAN access 預設關閉；開啟後 `app.SyncLANListeners` 在各私有或 IPv4 link-local 網卡位址的 17989 port 監聽。

```mermaid
graph TB
    subgraph Daemon[Daemon 執行環境]
        Init[初始化] --> Store[SQLite／ToriiDB／Session Store]
        Store --> Register[工具、Agent、Skill 註冊（MCP 背景連線）]
        Register --> Services[排程器與頻道整合]
        Services --> SysCron[系統 cron：摘要 15 分／清理 30 分]
        Services --> IPC[daemon.sock IPC]
        Services --> Routes[Gin Routes]
        Config[config.json 監看] --> Reload[重新載入設定與整合]
        Reload --> Register
    end
    LAN[LAN build＋LAN access：私有網卡 listener :17989] -.-> Routes
    Routes --> Host[hostOnly Host 檢查]
    Routes --> Dashboard[內嵌 Web Dashboard]
    Routes --> ExecAPI[Agent 執行、確認、取消 API]
    Routes --> OpenAPI[模型／session 清單、版本、SSE log、MCP 工具清單]
    Routes --> ConfigAPI[session、模型路由與設定／管理 API]
    ConfigAPI --> LocalGuard[localhostOnly 守衛]
```

## 模組：Agent 執行、Skill 與模型路由

**請求**

- 開頭的 `/<skill_name>` 是唯一的行內語法；委派給特定 session 用 `invoke_subagent` 的 `self_id`
- 請求指定的模型只用於該次，不回寫 session；未註冊時回錯誤
- 完成事件帶 `model/reasoning`。TUI 與 Web 另外非同步查詢剩餘額度，不阻塞事件；Telegram 與 Discord 不顯示額度

**官方模型指引**（`official_guides/`，由設定開啟）依序合併，同名區塊只出現一次，重複條目去除：

1. `_base.md`
2. `_vendor_<vendor>.md`：模型名含該廠商字樣時
3. 模型指引：檔名被模型名包含，最長者優先；`claude` 的 `.` 與 `-` 視為相同

後兩層都沒命中時改用 `_base_unlisted.md`。

**Context 上限**

- 取自 `llm-io.agenvoy.com`，每小時最多刷新一次；未列模型用 128K
- `copilot@` 模型採用 GitHub Copilot models API 的 `max_context_window_tokens`，每 24 小時最多刷新一次
- 達上限 80% 時開始 compact

**Skill 來源**（同名時先找到的生效，不讀工作目錄）

1. `~/.config/agenvoy/skills/.system`：每次 `make app`／`make dev` 以 `extensions/skills` 重建
2. `~/.config/agenvoy/skills/.system_design`：TUI `/skill` 勾選的官方 Skill，從 `github.com/agenvoy/skill-<name>` clone
3. `~/.config/agenvoy/skills`：Agent 只能經 `write_skill` 寫入；改到已 trust 的 Skill 會撤銷 trust
4. `~/.claude`、`~/.codex`、`~/.opencode`、`~/.copilot`、`~/.agents` 的 skills：以 `skill_source_disabled` 個別停用

前兩者標為 `system`，Web 介面無法刪除。

以 `/<name>` 啟動時，SKILL.md 放進歷史中補上的 `run_skill` tool result，system prompt 不變，prompt cache 因此不中斷。compact 或換模型清空工具歷史後，由 todo 清單承接後續步驟。

```mermaid
graph TB
    Request[使用者請求] --> Prepare[Prepare：重新掃描 Skill、排除 TUI 專用]
    Prepare --> Match[比對 /skill_name 或指定 Skill]
    Match --> Resolve[指定模型、session 模型、dispatcher 或 decision model]
    Resolve --> Session[建立 Agent Session]
    Session --> Prompt[建立 Prompt、官方模型指南與工具定義]
    Prompt --> Model[模型呼叫]
    Model --> Result{回應}
    Result -->|工具呼叫| ToolExec[工具執行器]
    ToolExec --> Model
    Result -->|Context 限制| Compact[裁剪／摘要]
    Compact --> Model
    Result -->|傳送失敗| Fallback[Fallback Agent]
    Fallback --> Model
    Result -->|最終回應| Events[回傳事件與結果]
```

## 模組：執行器子套件

`internal/agents/exec` 的主迴圈只組 prompt、送模型與分派工具，其餘拆成子套件：

- **`exec/model`**：`Route` 選模型並建立 fallback 清單；`Next` 在失敗時挑下一個候選，以 `CheckAlive` 做健康檢查
- **`exec/subagent`**：`Exec` 建立或接回子 session，繼承工作目錄、allow-all 與 `DeliverTo`，排除寫檔與有持久副作用的工具；並行上限為 `min(MAX_CONCURRENT_TOOLS, MAX_CONCURRENT_SUBAGENTS)`
- **`exec/hook`**：`Load` 只讀 `~/.config/agenvoy/hooks` 的 `<state>.py`／`<state>.js`（`.py` 優先）；`Run` 在沙箱內執行。只有 `success: 0` 或非空的 `error` 才攔下，腳本本身出錯則略過並記錄。各 state 的效果見[生命週期 Hook](./doc.zh.md#生命週期-hook)
- **`exec/chatbot`**：新對話的驗證碼寫入 daemon log，並轉發到設定的 admin 對話
- **`exec/summary`、`exec.Reset`**：每 15 分鐘產生滾動摘要，優先用 summary 模型；`Reset(withSummary)` 產生不了摘要時中止，避免遺失 context
- **`exec/compact`**：達 80% 時先萃取舊歷史再壓縮工具歷史；context 超長時先由 decision model 移除不需要的步驟，再依最舊優先刪減；換模型時先試 `RawToolFallback`，不行才清空
- **Turn context**：工作目錄、工具名單、Skill 清單、摘要、執行中的背景任務與 `CLAUDE.md`／`AGENTS.md`，每輪以一則 user 訊息放在使用者輸入之前，system prompt 保持不變；有 decision model 時只留相關的 Skill 與摘要條目
- **Steer**：執行中送入的訊息經 IPC 排隊，下一輪注入
- **背景 job**：同一回合開的 leg 組成一個 job，存於 `sessions/<id>/background/`。發起任務仍在時交給它，已結束則等整組完成後以 `objective`、`next` 與報告另開一輪
- **`agents/decision`**：`Decide` 逾時 3 秒，信心值達 0.7 才採用；未設定或失敗時維持原本行為。用途見 [Decision model](./doc.zh.md#decision-model)
- **重複防護**：相同工具呼叫回傳衝突錯誤，近似的 `run_command`（相似度 `>= 0.75`）也攔截；溫度隨重複次數提高，達 `repeatLimit = 5` 即中斷
- **小模型**：`< 100B` 的模型改用 `system_prompt_small.md` 與獨立的升溫門檻
- **斷線重試**：連線中斷沿用逾時重試，重試同一模型
- **錯誤訊息**：經 `utils/msg` 建立，格式 `[Label] target: reason`；標示限 `Invalid`、`Not found`、`Denied`、`Conflict`、`Limit`、`Unavailable`、`Timeout`、`Upstream`、`Canceled`、`Internal`，包裝時保留最底層的標示

```mermaid
graph TB
    Run[exec.Run] --> Route[exec/model.Route]
    Route --> Selector{選模器}
    Selector --> LLM[dispatcher 模型]
    Selector --> Decision[Decision model]
    Run --> Execute[exec.Execute 主迴圈]
    Execute --> Turn[Turn context 與 steer 注入]
    Execute --> Compact[exec/compact]
    Execute --> Next[exec/model.Next fallback]
    Execute --> Tools[工具執行]
    Tools --> Sub[exec/subagent.Exec]
    Sub -->|isSub=true| Run
    Cron[系統 cron] --> Summary[exec/summary]
    Execute --> Msg[utils/msg 錯誤標示]
    Execute --> Hook[exec/hook 生命週期腳本]
    Tools --> Hook
```

## 模組：工具註冊表與沙箱

**註冊與載入**

- 內建、script／extension 與外部 MCP 工具共用一份註冊表，依名稱排序
- tool payload 固定只帶 `configs.PRELOAD_TOOLS` 的完整 schema：`find_tools`、`run_tool`、`run_command`、`read_guides`、`write_todo`、`ask_user`、`read_files`、`write_file`
- 其他工具只列名稱：先以 `find_tools(mode=search)` 取 schema，再經 `run_tool(name, args)` 呼叫。payload 因此逐位元組不變，prompt 快取得以保留
- `claude-code` 與 `agy` 不帶 `run_tool`，取得 schema 後直接以名稱呼叫

**執行前檢查**：denied path、敏感路徑、命令政策、確認、參數驗證、shell AST validation、OS 沙箱。

**確認順序**

1. 讀取敏感路徑：確認
2. 本輪全部允許：略過
3. `restore_file(mode=restore)`、`mode=remove`、以 `open_file` 開 URL：確認
4. 唯讀工具與唯讀指令：略過
5. allow-list（`~/.config/agenvoy/allow_tool`，條目為 `name` 或 `name(argGlob)`）：命中則略過

受限路徑、`sudo` 與 `sandbox: false` 另需系統密碼。拒絕時可跳過該次呼叫、中止並保留 pending，或取消並刪除 pending。denied path 與 denied command 直接拒絕。權限模式的差異見[安全邊界](#安全邊界)。

**指令**

- 預設禁網；`network: true` 需確認，且不比對唯讀白名單。關閉 Command network 時直接拒絕
- `sudo` 與 `sandbox: false` 經密碼核准後在沙箱外執行；`rm` 改為移至垃圾桶
- 唯讀指令免確認並可並行；確認框附 dispatcher model 產生的一句說明
- file watcher 只能以 `background: true` 執行：立即回傳 task id，結束或輸出命中錯誤關鍵字時回報。背景執行只提供給 TUI 請求

**檔案**

| 工具 | 重點 |
| --- | --- |
| `find_files` | 列目錄、glob（新到舊）、regex 搜尋（分頁）；結果上限 128 KiB；不列出禁止路徑，search 略過敏感檔案 |
| `read_files` | 文字、文件、圖片、影音；預設 2048 行。有 decision model 時略過無關內容，`full: true` 跳過篩選 |
| `write_file` | write、patch、remove；既有檔案須先讀過且之後未變，仍含省略標記的內容會被拒絕 |
| `restore_file` | 依版本或整個 task 還原；變更記錄於 SQLite，記錄失敗不撤銷寫入 |
| `write_result` | 長篇成果存到 `output_dir`；HTML 先驗證 QuickUI、inline script 與模板綁定 |

**網路與即時資料**

- 有 decision model 時，`search_web` 剔除無關結果，`fetch_page` 去除頁面雜訊與無關區塊
- 缺少工具時先以 `read_public_apis` 找免金鑰 API 並用 `http_request` 呼叫；找不到或需要金鑰時才建立 script 工具
- RAG 沒有內建工具，由外部 MCP server 提供

```mermaid
graph TB
    Builtins[內建工具] --> Registry[工具註冊表]
    Local[Script／Extension 工具] --> Registry
    Bundled[內建 script 工具 tools/.system] --> Registry
    Remote[MCP 工具] --> Registry
    Registry --> Discover[find_tools 以工具回傳交付 schema]
    Discover --> Execute[工具執行器]
    Execute --> Check[路徑、允許規則與確認]
    Check --> Shell[Shell AST 驗證]
    Shell --> Sandbox[OS 沙箱]
    Sandbox --> Result[工具結果]
    Missing[缺少工具] --> Generate[Tool Generate：建立、測試、保存]
    Generate --> Registry
```

**建立 Skill、script tool 與 hook**：先讀對應 guide，再寫入；每次寫入後自動檢查格式並列出所有問題，以 patch 修到 `valid`，最後實際執行一次。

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

## 模組：Session、歷史與排程

| 資料 | 位置 |
| --- | --- |
| Session 設定、token 用量、action 與檔案歷史 | SQLite `history.db` |
| 訊息、摘要、`action.log`、pending | session 目錄 |
| 執行中標記 `action:<session>:<task>` | ToriiDB（短效，定期刷新） |

- **來源**：session ID 前綴 `cli-`、`chat-`、`tg-`、`dc-`、`temp-`
- **提問導向**：依 `Origin` 送到對應 listener，`DeliverTo` 決定接收的 session；TUI 只接自己發起的任務。沒有 listener 時逾時轉 pending；subagent 的提問送回父層
- **`ask_user`**：TUI 為 inline，執行不中斷；其他來源寫入 pending 後由回答續跑（args 截 4 KiB、result 截 16 KiB）
- **並行**：任務先註冊再競爭 session 名額，排隊中也可見、可取消
- **取消與暫停**：取消會刪除 pending；暫停與其他中斷保留 pending
- **排程**：`app.RunSkill` 以頂層任務執行，帶 `AllowAll` 並排除管理類與 TUI 專用工具；可派發 `invoke_subagent`，不受 subagent 的工具與 30 分鐘限制

```mermaid
graph TB
    Request[請求] --> Session[Session 設定]
    Request --> History[history.json]
    History --> SQLite[SQLite 搜尋索引]
    History --> Summary[滾動摘要]
    Request --> Logs[action.log／SQLite 用量]
    Pending[ask_user／工具確認] --> Origin[來源前綴]
    Origin --> Listener[對應頻道 Listener]
    Listener --> Resume[恢復執行]
    Execute -->|暫停／中斷| Pending
    Scheduler[Scheduler Skill] -->|app.RunSkill / exec.Stream| Execute[Agent 執行]
```

## 模組：聊天頻道與 MCP 整合

**Telegram／Discord**

- daemon 主動連線，不需入站連接埠；只需 bot token
- 支援附件、選擇性 STT 轉錄、依來源配對的確認、格式化回覆與音訊檔
- 自 **v0.34.4** 起不再自動以語音回覆語音；仍可用 TTS 產生音訊再傳送

**MCP client**

- 支援 stdio 與 streamable HTTP；工具清單變更時重新註冊，server instructions 加入 system prompt
- HTTP server 可走 OAuth，token 與 client id 存於 keychain
- 12 個預設 connector（`configs/jsons/mcp_connectors.json`）登入一次即可使用；agent 可經 `write_mcp` 管理 server

**選用擴展**：由 `runtime/extension` 供 TUI 與 Dashboard 切換，在 daemon 背景安裝並回報進度。

- **Computer use**：把 CuaDriver 註冊為 stdio server `cua-driver`，缺少時安裝固定版本並核對 SHA-256；Linux 另設定 Wayland、KDE 與 GNOME 45–49 的視窗擷取。預設在背景操作，失敗才改用前景
- **App decompiler**：以 Homebrew 安裝 Ghidra，並把 `ghidra_analyze` 寫入 `~/.config/agenvoy/tools/.system`

**MCP server**：以 stdin JSON-RPC 服務 Claude Code、Codex、OpenCode 等 client；不執行 Agent，只提供 `script_*`、`ext_*`、`tool_generate_guide`、`read_public_apis`、`list_tools`、`write_tool`、`test_script` 與 `store_secret`。

**Dashboard › System**：Security 開關、第三方擴展與版本更新（開啟終端機執行 `agen update`）。

```mermaid
graph TB
    Telegram[Telegram] --> Auth[授權與來源比對]
    Discord[Discord] --> Auth
    Auth --> Attachments[附件保存／選擇性 STT]
    Attachments --> ChatExec[執行 Agent]
    ChatExec --> Format[頻道格式化]
    Format --> Reply[文字或檔案回覆]

    MCPConfig[mcp.json] --> Transport{stdio／HTTP}
    Transport --> MCPClient[官方 go-sdk Client]
    MCPClient --> RemoteTools[MCP 工具註冊]
    MCPClient --> OAuth[OAuth／Keychain]
    External[外部 MCP Client] --> LocalMCP[stdin JSON-RPC MCP Server]
    LocalMCP --> ToolBox[script_／ext_ 工具與工具建立]
```

## 資料流

```mermaid
sequenceDiagram
    participant User as 使用者／頻道
    participant Entry as TUI／Web／聊天整合
    participant Exec as Agent 執行器
    participant Router as 模型路由器
    participant Tools as 工具執行器
    participant Store as Session Store

    User->>Entry: 提交請求
    Entry->>Exec: Prepare（Skill 比對）後帶來源與 Session context 執行
    Exec->>Store: 載入歷史與摘要
    Exec->>Router: Prompt、Skill 提示與工具定義
    Router-->>Exec: 模型回應
    alt 工具呼叫
        Exec->>Tools: 驗證並執行
        Tools-->>Exec: 工具結果
        Exec->>Router: 繼續執行
    else 最終回應
        Exec->>Store: 追加歷史與用量
        Exec-->>Entry: 發布事件與結果
        Entry-->>User: 顯示回覆或傳送檔案
    end
```

## 安全邊界

**網路存取**

- 預設只監聽 `127.0.0.1` 與 `[::1]`；LAN access 只編進 build tag `lan` 的 binary
- 開啟 LAN access 後，同子網裝置免密碼使用 API 與管理 endpoint；需要系統密碼的確認每次都要輸入，不沿用 `sudo` 有效期，連續錯 3 次鎖 15 分鐘。以 `lan_allowlist` 限制來源
- `hostOnly` 擋下 DNS rebinding；寫入請求的 `Origin` 須為 loopback 或 LAN 子網 IP，`/v1/send` 只收 JSON
- `GET /v1/file` 一律拒絕 denied 與敏感路徑。`GET /v1/file/open` 只收 loopback；敏感路徑或 `reveal=true` 改開所在資料夾
- `/v1/file/open` 與兩個 OAuth 登入串流的 `Sec-Fetch-Site` 只收 `same-origin`、`none` 或不帶，避免網頁以 `<img src>` 觸發
- `http_request` 在連線與每次重新導向時都拒絕 loopback 與私有位址（含 `100.64.0.0/10`）；`net_white_list` 除外

**路徑**

- 禁止讀寫：內建的 `configs/jsons/denied_path.json`（Agenvoy 歷史與頻道授權、瀏覽器、郵件、密碼管理器、其他 CLI 憑證）與使用者的 `denied_path`
- 唯讀：`~/.config/agenvoy` 與執行中的 `agen`；只有 `~/.config/agenvoy/download` 可寫。`write_skill`、`write_tool`、`write_hook` 在程序內寫入，不受此限。目的是避免 agent 放寬自己的閘門
- 敏感路徑（`$HOME` 內）需確認；`$HOME` 外的讀寫另需系統密碼。系統與套件位置及 `readable_path` 可免確認讀取
- 核准限於該 session 與該路徑；路徑規則先於 `config.json` 其他設定套用，檔案損壞時仍生效

**信任層級**

| 模式 | 行為 |
| --- | --- |
| `⏸ safe` | 寫入、指令與非唯讀工具都先詢問 |
| `⏵⏵ auto`、**Yes, allow this turn** | 直接執行；工作目錄外的目標、敏感路徑與不可逆指令，須由 decision model 有把握判為低影響才放行，否則詢問。`$HOME` 外、`sudo`、`sandbox: false` 仍要密碼 |
| `⚠ trust`、Trusted skill／排程 | 全部放行並授權路徑，不呼叫 decision model；只有 `sudo` 要密碼 |

- auto 只在工作目錄是 `$HOME` 底下的非敏感子目錄時生效，`~/.config/agenvoy` 除外
- 模式寫進 pending 與背景 job，恢復與接續時沿用；subagent 繼承，且不受工作目錄限制
- 信任清單只有 `~/.config/agenvoy/trust_skill`，排程以 `scheduler/<name>` 記錄
- denied path 與 denied command 在任何層級都拒絕

**沙箱**

- `run_command`、script 工具與 hook 都在 OS 沙箱執行（macOS `sandbox-exec`、Linux `bwrap`）；無法啟動時以 `[Unavailable] sandbox:` 拒絕，不改成無沙箱執行
- `run_command` 預設禁網；script 工具與 hook 預設允許，hook 可由 Hook network 關閉
- 只能寫入 `$HOME`；其外以 `write_paths` 宣告，需系統密碼
- `sudo` 以 argv `['sudo', ...]` 執行，不接受 sudo 參數，也不可放在 `sh -c` 內

**API 執行**：`app.Send` 在請求帶 `enable_edit`、沒有網頁確認 listener，或由 `agen -p` 呼叫時不跳確認。

- 未開啟編輯時唯讀；不提供 `ask_user`、`store_secret` 與背景工具；每次請求清除先前的路徑授權
- 一律留在沙箱，除非 `agen -p --skip-sandbox` 或 `mode: 2`（trust）
- 已接受的風險：任何連得到 loopback 的程式，包含沙箱內可連網的程式，都能送出 `mode: 2`

**資料**

- 覆寫既有檔案前須在同一次執行讀過，且修改時間未變
- 工具輸出、串流進度與背景報告中的密鑰，在進入模型、log 與歷史前依 `configs/jsons/secret_patterns.json` 遮蓋；參數含遮罩值的寫入與指令會被拒絕
- 憑證存於 keychain；Linux `secret-tool` 失敗時改存 `~/.config/agenvoy/.secrets`（0600），最後才讀同名環境變數
- TUI 顯示前移除控制字元，外部文字無法對終端機下命令

## 持久化結構

```mermaid
flowchart LR
    Config[~/.config/agenvoy/config.json] --> Runtime[Runtime 設定]
    Config --> Sessions[Session 目錄]
    Sessions --> History[history.json]
    Sessions --> Summary[summary.json]
    Sessions --> Pending[Pending 工作]
    SQLite[~/.config/agenvoy/.store/history.db] --> Search[歷史／Session 搜尋]
    SQLite --> SessionConfig[Session 設定]
    SQLite --> Usage[Token 用量與工具呼叫 id]
    SQLite --> ActionHistory[Action 與檔案歷史]
    Torii0[~/.config/agenvoy/.store/db_0] --> ToolCache[工具快取、provider 額度、15 分鐘模型清單、lastModel 延續]
    Torii1[~/.config/agenvoy/.store/db_1] --> SessionMemory[對話向量]
    Torii2[~/.config/agenvoy/.store/db_2] --> ErrorMemory[錯誤記憶]
    Torii3[~/.config/agenvoy/.store/db_3] --> Online[執行中標記]
    MCP[~/.config/agenvoy/mcp.json] --> MCPClients[MCP Clients]
    Tools[~/.config/agenvoy/tools] --> Registry[工具註冊表]
    Skills[~/.config/agenvoy/skills] --> Scanner[Skill Scanner]
    SystemSkills[skills/.system] -->|make app| Scanner
    DesignSkills[skills/.system_design] -->|/skill| Scanner
    Hooks[~/.config/agenvoy/hooks] --> HookRun[exec/hook]
    Schedules[crons.json／tasks.json] --> Scheduler[Scheduler]
    Auth[.telegram／.discord] --> Channels[已授權頻道]
    Allow[trust_skill／allow_tool] --> Confirm[免確認規則]
```

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
