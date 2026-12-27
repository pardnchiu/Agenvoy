# Agenvoy 系統架構：Go 語言實作的 AI Agent 執行引擎與 MCP 伺服器

最後更新：2026-12-28

> 返回 [README](./README.zh.md)

## 概覽

Agenvoy 是以 Go 撰寫、在個人電腦上執行的本機 Agent 執行環境。它把 TUI、Web 儀表板、本機 HTTP API、Telegram／Discord 與 MCP client 整合到同一個執行引擎；stdin MCP server 是另一個較窄的介面，只提供生成與 extension 工具，不經過執行引擎。Agent 可依 Skill 與任務選擇模型、呼叫沙箱工具，並將 session、排程與歷史保留在本機。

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

`cmd/app` 預設開啟 TUI；除了 `agen -p`，所有 Agent 都在 daemon 執行，TUI 是它的用戶端：執行、steer、取消、確認與 `ask_user` 的回覆、`/pending` 接續，以及 `/mcp` 的狀態、重新連線與工具列表，都經 Unix socket `~/.config/agenvoy/daemon.sock`（權限 0600，newline-delimited JSON）送給 daemon，TUI 再渲染回傳的事件。TUI 發起的任務綁定該連線：關閉 TUI 即停止，可從 `/pending` 接續。連不上 daemon 時 TUI 仍可開啟，狀態列顯示 `Connecting` 並每 5 秒重連，需要 daemon 的輸入會暫停送出直到連上。TUI 啟動時若 daemon 未執行會自動以 `--daemon` 啟動它；`config.json` 無法載入時，TUI 啟動會詢問是否重置：回 `y` 把原檔改名為 `config.json.corrupt` 並重建初始 config，其他答案則退出。`agen stop` 停止 daemon，`agen update` 執行官方更新器，stdin 非 TTY 時則改為 stdio JSON-RPC MCP server。`agen -p <prompt>` 在自己的程序內執行一次請求，不經 HTTP：開啟本機 store、必要時啟動 daemon，以新的 `temp-` session 呼叫 `app.Send`（與 `/v1/send` handler 共用），旗標為 `-m/--model`、`-r/--reasoning`、`--stream`、`--work-dir`、`--allow-edit`、`--skip-sandbox`，再印出回覆；串流時 model、工具與 thinking 印到 stderr。Web 儀表板由 daemon 提供於 `http://127.0.0.1:17989`（同時監聽 `[::1]:17989`）。

所有使用 session 的入口（TUI、Web `/send`、pending 恢復、Telegram、Discord）都經過相同的兩步進入執行：`exec.Prepare` 重新掃描 Skill、在 TUI 以外排除 TUI 專用的工具與 Skill，並解析開頭的 `/<skill_name>`；接著 `exec.Run` 查找以名稱指定的 Skill、記錄輸入、經 `exec/model.Route` 選擇模型、建立 session 並執行 Agent；subagent 與排程以 `isSub=true` 直接呼叫 `exec.Run`，不經 `Prepare`。各入口只負責自己的傳輸、授權與呈現；Telegram 與 Discord 共用同一套回覆流程（狀態訊息、分段、footer、錯誤提示與附件）。TUI 與 daemon 都會監看 `config.json`，變更時重新載入模型註冊表（daemon 另會重新連線聊天 bot）；TUI 也會訂閱 daemon log，讓 Telegram 與 Discord 的驗證碼顯示在 TUI 的 notice 框；所有 log、警告與錯誤都集中在這個框（顯示最後 4 行、保留 32 行，`Tab` 往上捲，`Esc` 清除）。

輸入區為空時可按 `Shift+F` 切換只存在於目前行程的 fast mode；執行器、dispatcher 與 summary 呼叫會把模式傳給 `go-llm-router`。Runtime 支援多個模型 provider 與 `compat` 的 OpenAI 相容端點，並可獨立設定 dispatcher、summary、圖片生成、STT 與 TTS；已註冊模型的順序可自訂，選中的模型失敗或串流無回應時，依此順序往下找（略過 `pass` tier 與失敗模型同 provider 的模型），每個候選先做 10 秒健康檢查，最多 4 輪；session 固定模型時不 fallback。每個模型可在 `model_tag` 設定 tier（`S` `A` `B` `C` `pass`），未設定時依模型名稱推斷（例如 opus→S、haiku→B、`-mini`→C），無法辨識的才預設為 A；dispatcher 依工作類型排序 tier；已設定 decision model（`decision_model`，TypeSafe 或 OpenRouter 的 decision model）時，decision model 與 dispatcher 模型同時執行，先取得有效回答者勝出：它把請求分為 `code`、`chat`、`fetch`、`research`、`work` 並判斷是否點名模型、是否延續上一則請求（延續時沿用 session 前一個模型與 reasoning 以重用快取；前一個模型記在 ToriiDB db_0 的 `lastModel:<session>`，依 provider 保留 5／30／60 分鐘），再由程式依該類型的 tier 順序排序（`research` 先 S、`work` 先 A），呼叫失敗或 3 秒內沒回應時採用 dispatcher 模型的回答；selector 回的工作類型同時決定 reasoning 等級（`xhigh`、`none`、`low`、`high`、`medium`），僅在 session reasoning 設為 `auto` 時採用（固定模型的 session 也適用），請求自帶的等級仍優先；同一 tier 內先排訂閱制的 `claude-code`、其次 `codex`；同一模型註冊在多個 provider 時，最後由 `config.OrderByRank` 依 `claude-code`、`codex`／`grok`／`agy`、`copilot`、直接 API、`openrouter` 重排（點名或延續的模型維持在最前）；標記為長 context 的工作類型（目前是 `research`）反轉其中一段，同 tier 內把 `copilot` 排到最後，因為同一個模型經該 provider 轉售的 context window 較小。每條 subagent leg 都必須指定 `model`，可另帶 `reasoning`（預設 `auto`）。傳入具名模型時直接使用，會覆蓋 `self_id` session 自己固定的模型；傳 `auto` 時改用該 session 固定的模型，session 也是 `auto` 才走一般 dispatcher。reasoning 為 `auto` 時沿用 session 設定，仍為 `auto` 則由選模器決定。`read_guides` 的 `subagent_dispatch` 主題會把各工作類型的 tier 順序整體降一階（例如 `code` 為 A > B > C > S、`work` 為 B > A > C > S）提供給父模型參考，程式本身不強制。本機 OpenAI 相容端點以 `<name>@<model>` 註冊；自訂端點網址記錄在 `config.json` 的 `compats`，`/model add` 在預設 port 偵測到的 Ollama 與 llama.cpp 則為內建端點。最低成本的推薦配置是 GitHub Copilot（$10／月）；Ollama Cloud 的 Free 方案自 2026-11-09 起改為 pay-as-you-go，`ollama-cloud` 的 `gemma4:31b` 不再作為免費起點推薦。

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

Daemon 依序載入 runtime 設定、初始化 ToriiDB、清除過期的執行中標記、開啟 SQLite 歷史資料庫與用量表；接著設定 STT 轉錄並註冊聊天工具（其餘內建工具含圖片與音訊生成，在每個程序的 package init 註冊）、同步 Web 資源（每個下載檔都要符合 `page/vendor.json` 記錄的 `sha384`，不符即中止、不寫檔）、檢查沙箱、註冊 subagent 與 Skill scanner，MCP 在背景非同步連線；再啟動排程器與兩個系統 cron（每 15 分鐘產生摘要、每 30 分鐘清理 session）、config 與 session 監看及 Telegram／Discord；最後依序註冊 Web 確認 listener、開啟 IPC socket 與 HTTP API（read-header 逾時 10 秒）。Dashboard 嵌入二進位檔後由 `/` 提供，開發時可用 `AGENVOY_PAGE_DIR` 改讀磁碟。介面字串取自 `GET /v1/i18n`，依 `reply_lang` 從 `configs/jsons/locale/i18n` 的 16 份字典擇一（`auto` 依瀏覽器語言，缺字回退英文）。HTTP API 監聽 `127.0.0.1` 與 `[::1]`；開啟 LAN access（`lan_access_enabled`，`/config` → LAN access，預設關閉）時，`app.SyncLANListeners` 另在每個私有或 IPv4 link-local 網卡位址的 17989 port 監聽，由 config 監看即時開關。設定 `lan_allowlist` 時，最前面的 `lanAllowed` 對所有路由拒絕清單以外的非 loopback 來源。接著所有路由都經 `hostOnly`：`Host` 只收 `localhost`、`127.0.0.1`、`::1`，開啟 LAN access 時另收落在這些網卡子網內的 IP 字面值；另外，`localhostOnly()`（loopback 來源，開啟 LAN access 時另含這些子網）保護 session 管理、模型路由／tier／優先序、provider 與憑證、MCP 設定、角色（`/v1/roles`、`/v1/role/*name`、`/v1/role`）、script 工具（`/v1/tools`、`/v1/tool/*name`、`/v1/tool/allow`）、Skill、hook、排程、白名單、runtime 設定、檔案、用量、頻道、語音、錯誤記憶、daemon log 與系統更新。Agent 執行（`/v1/send`）、確認、取消、pending 工作、session 清單、模型清單（`/v1/models`）、版本、`/v1/i18n`、SSE log、`/v1/mcp/tools` 與 Dashboard 靜態資源則不加守衛。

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

每個請求先檢查 Skill；開頭的 `/<skill_name>` 是唯一的行內語法，委派給特定 session 則透過 `invoke_subagent` 工具帶 `self_id`。Skill 描述會作為模型選擇提示。呼叫端明確指定的模型（例如 `/send` 的 `model` 欄位）只用於該次請求，未註冊時回傳錯誤；`auto` 交給 dispatcher，未指定時用 session 綁定的模型，session 為 `auto` 或其模型已不存在時交給 dispatcher。請求的模型與 reasoning 不回寫 session。完成事件帶有實際使用的 reasoning 等級，以 `model/reasoning` 顯示，並以 `reasoning=` 記錄在 `action.log` 的 `done` 行。事件不帶 provider 額度：TUI 與 Web 聊天在收到事件後，另外非同步查詢回答所用模型的剩餘額度，不阻塞事件（`claude-code`（讀 `claude -p /usage`，不打 API）、`agy`（讀 `agy -p /usage`，分 Gemini 與其他模型兩組）、`codex`、`grok`、`copilot` 為百分比，`openrouter`、`deepseek` 為餘額）。TUI 顯示在狀態列右側，Web 聊天顯示為回覆上的標籤；Telegram 與 Discord 的 footer 不顯示額度。執行器建立帶有來源、附件與 session context 的 prompt，依序加入 `official_guides/` 的三層：`_base.md`（一律注入）、模型名含該廠商字樣時的 `_vendor_<vendor>.md`（例如自 Anthropic 總表萃取的 `_vendor_claude.md`）、檔名被模型名包含的那份模型指引（最長 key 優先）；模型檔與 vendor 檔都沒命中時，後兩層改注入 `_base_unlisted.md`。`claude` 開頭的 key 比對時把 `.` 與 `-` 互換後再比，所以 `claude-opus-5.5.md` 同時吃 `claude-opus-5.5` 與 Anthropic 官方的 `claude-opus-5-5`。三層是合併而非串接：同名的 `## 區塊` 只出現一次，後面層的條目接在同一個標題下，逐字相同的條目去重，選定主要 Agent 後迭代執行模型回應與工具呼叫。歷史達模型輸入上限的 80% 時會 compact；上限值取自 `llm-io.agenvoy.com`，執行前最多每小時刷新一次，依 vendor 與模型查找（`nvidia`、`openrouter` 模型以模型名稱內的 vendor 解析），`copilot@` 模型另會非同步向 GitHub Copilot models API 暖機模型限制快取，最多每 24 小時刷新一次；若 API 回報 chat 模型的 `max_context_window_tokens`，就使用該值。未知 Copilot 模型退回一般 128K 上限，其他未列模型也使用 128K。TUI 會以解析出的輸入上限顯示目前 context token 用量，並在達上限 80% 時開始 compact。模型傳送失敗時會使用 fallback Agent。圖片生成、STT 與 TTS 是可各自設定的模型路由能力。

Skill 依固定順序掃描，同名時先找到的生效（不讀工作目錄）：`~/.config/agenvoy/skills/.system`、`~/.config/agenvoy/skills/.system_design`、`~/.config/agenvoy/skills`，最後是 `~/.claude`、`~/.codex`、`~/.opencode`、`~/.copilot`、`~/.agents` 的 skills；`config.json` 的 `skill_source_disabled` 可停用個別來源。掃描目錄內其他以 `.` 開頭的資料夾會被略過。`.system` 每次 `make app` 或 `make dev` 都會以 `extensions/skills` 重建；`.system_design` 存放 TUI `/skill` 指令管理的官方 Skill，勾選時從 `github.com/agenvoy/skill-<name>` clone、取消勾選時刪除，因此重建不會清掉它們。兩個資料夾中的 Skill 來源都標為 `system`，Web 介面無法刪除。Agent 只能經 `write_skill` 寫入 `~/.config/agenvoy/skills`（write、patch、remove，或以 copy 複製整個 skill 目錄含二進位檔）；改到已 trust 的 skill 時會從 `trust_skill` 移除，並告知使用者到 `/skill` 重新 trust。

Skill 以 `/<name>` 啟動時，歷史中補一組假的 `run_skill` 呼叫，執行規則與解析後的 SKILL.md 放在它的 tool result。system prompt 有無 Skill 都相同，Skill 與一般對話切換時 prompt cache 不會中斷。tool 歷史在 compact 或換模型時會被清空，Skill 內容隨之移除，後續步驟由 todo 清單承接。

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

`internal/agents/exec` 依職責拆成多個子套件，主迴圈只負責組 prompt、送模型與分派工具：

- **`exec/model`**：`Route` 決定指定模型、session 模型或選模器（`selectWithLLM`／`selectWithDecision`，開啟 decision dispatcher 時兩者同時執行；`config.SelectionPrompt` 產生的選模 prompt 會讓與 X 相關的請求優先選可搜尋 X 的 `grok`／`xai` 模型，需要網路搜尋的請求優先選 `agy` 模型），並建立 fallback 清單；`Next` 在失敗時挑下一個候選並以 `CheckAlive` 做健康檢查（compat 端點打 `/models`，其他 provider 走 probe 或 health endpoint）。
- **`exec/subagent`**：`Exec` 建立或接回子 session（`temp-` session 不讀歷史）、繼承父層工作目錄、allow-all（不受工作目錄限制）與 `DeliverTo`，排除寫檔與有持久副作用的工具後以 `exec.Run(..., isSub=true)` 執行，最多 `min(MAX_CONCURRENT_TOOLS, MAX_CONCURRENT_SUBAGENTS)` 條並行（CPU 核心數的一半，至少 3）；遇到提問時由 `waitResume` 等待回答。
- **`exec/hook`**：每次 `exec.Run` 由 `Load` 只收集 `~/.config/agenvoy/hooks` 的 `<state>.py`／`<state>.js`（`.py` 優先於 `.js`，不讀工作目錄）；`Run` 經 `go_pkg_sandbox.Wrap` 以 stdin 傳入該 state 的 JSON、套用 `HOOK_TIMEOUT`，並解析 stdout 最後一行 `{success, debug, error}`。只有 `success: 0` 或非空的 `error` 才算攔下；腳本執行失敗、逾時、無法套用沙箱或 stdout 無法解析時略過該 hook，以 hook log 回報後任務繼續。`before_user_send`（恢復時為 `after_ask_user`）取消任務，`before_tool_call` 只讓該次呼叫失敗，`after_tool_call` 引導模型停用該工具，`after_tool_error` 與 `after_ask_user` 以 `StopError` 停止任務，`after_task_done`／`after_task_cancel` 僅通知；通過的 hook 的 `debug` 以 `EventHookLog` 送到 TUI、Web 對話與 session log
- **`exec/chatbot`**：新對話的驗證碼除了寫入 daemon log，也會轉發到 `config.json` 設定的 admin 對話（`tg@<id>`／`dc@<id>`，須已授權）。
- **`exec/summary` 與 `exec.Reset`**：daemon 每 15 分鐘產生滾動摘要，優先用 summary 模型，冷卻中或內容過大時退回主模型；有 decision model 時，合併前先移除雜訊對話與過時的 `key_decisions`／`past_discussions`；`Reset(withSummary)` 先重建摘要，產生不了就中止以免遺失 context。
- **`exec/compact`**：非第一輪且上一輪 input tokens 達上限 80% 時，先萃取舊歷史再壓縮工具歷史；context 超長錯誤走 `TrimRatio`：先由 decision model 移除請求已不需要的工具步驟（保留最新一步與 `write_todo`），再以 `TrimFallback` 依最舊優先刪減；換模型時先試 `RawToolFallback`，不行才清空工具歷史。
- **Turn context 與 steer**：工作目錄、`run_tool` 工具名單（MCP 工具依 server 前綴分組）、Skill 清單、滾動摘要、同一 task 仍在執行的背景任務與 `CLAUDE.md`／`AGENTS.md`（開啟 guide 時）每輪以一則 user 訊息注入在使用者輸入之前（模板位於 `configs/prompts/system_prompt/inject/`），system prompt 因此保持穩定；有 decision model 時，Skill 清單只保留與請求相關的 Skill，滾動摘要只保留與請求相關的 `key_decisions`／`past_discussions`／`current_discussion` 條目（未設 decision model 或判斷失敗時全數保留，全部無關時不放摘要），現有工具都不涵蓋請求時另加一行提示查閱建工具指南；執行中送入的 steer 經 IPC 進入佇列，下一輪以 `inject/steer.md` 注入，session reset 時清除。
- **背景 job**：同一回合開的 `invoke_subagent`／`run_command` `background: true` leg 組成一個 job，存於 `sessions/<id>/background/`，帶 `objective` 與 `next`；發起的任務不會因此維持 pending。發起任務的 pending 仍在時，exec 迴圈每輪以 `TakeBackgroundReport` 收取已完成的報告，或在恢復時由 `LoadResumeMessage` 帶入；發起任務結束後，`SettleBackground` 等整個 job 完成、標記為收尾中、將 follow-up 輸出附加至各 leg log，以 `objective`、`next`、報告與發起任務 id 另開一輪，並於 follow-up 結束後清理 log 檔案。TUI 經 `background_cancel` IPC frame 取消單一 leg。
- **`agents/decision`**：`Ready` 與 `Request` 取得已設定的 decision model 並整理請求文字，`Decide` 以 3 秒逾時呼叫一次，`Batch` 依字數與題數切分大量輸入，`Confident` 在信心值達 0.7 時採用回答；未設定 decision model 或呼叫失敗時，各呼叫端維持原本的行為。`Unrelated` 判斷一段內容是否與請求相關，`Withhold` 再加上 16,384 字元門檻，且同一 session 中同一 task 最多略過一次；`fetch_page`、`read_files`（16,384 字元以下的檔案；較長的檔案逐段判斷）與 `read_history(target=chat, mode=read)` 以此確保與請求無關的內容不進入主模型。推薦使用 `typesafe@jev-latest`（TypeSafe 的 Jev）。
- **重複防護、自適應升溫、小模型提示與斷線重試**：相同工具呼叫改回傳衝突錯誤而非快取內容，並累計重複次數（達 `repeatLimit = 5` 即中斷迴圈）；近似的 `run_command` 呼叫透過正規化 token Jaccard 相似度（`>= 0.75`）與參考檔案內容摘要攔截。採樣溫度隨重複次數逐步拉升（`isSmallModel` 偵測到的 `< 100B` 模型採獨立門檻），且 100B 以下模型改用精簡版 `system_prompt_small.md`。連線中斷（`ECONNRESET`、`EPIPE`、`io.ErrUnexpectedEOF`）沿用逾時重試流程重試同一模型；同輪 `ReasoningContent` 會為需要的 provider 保留，寫入 `DBSessionHist` 向量歷史前再清除。
- **錯誤訊息**：錯誤一律經 `internal/utils/msg` 的 `New`／`Wrap`／`Trace` 建立，格式為 `[Label] target: reason`；標示限 `Invalid`、`Not found`、`Denied`、`Conflict`、`Limit`、`Unavailable`、`Timeout`、`Upstream`、`Canceled`、`Internal`，包裝層保留最底層的標示，讓 agent 與 log 能直接判斷類別。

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

內建工具、script／extension 工具及外部 MCP 工具都進入同一份註冊表。所有工具依名稱排序；tool payload 只帶 `find_tools`、`run_tool`、`run_command`、`read_guides`、`write_todo`、`ask_user`、`read_files`、`write_file` 的完整 schema，其餘工具以名稱列在每輪注入的 TurnContext，schema 由 `find_tools(mode=search)` 以工具回傳內容交付、不寫回 tool payload，呼叫則經 `run_tool(name, args)`，因此整個 session 的工具序列化結果逐位元組不變，prompt 快取得以保留。`claude-code` 與 `agy` provider 不帶 `run_tool`，收到所有工具名稱與同一組預載工具（`configs.PRELOAD_TOOLS`）的完整 schema，預載工具直接呼叫，其他工具待 `find_tools` 回傳 schema 後以名稱呼叫；`find_tools` 不會回傳預載工具。執行前，工具執行器會檢查 denied path、敏感路徑、命令政策、確認需求、參數驗證、`run_command` 的 shell AST validation 及作業系統沙箱。指令一律在禁網下執行，需要連線的呼叫帶 `network: true`，帶了就跳確認且不比對唯讀白名單；關閉 Command network（`command_network_disabled`，`/config` → Command network，預設開啟）時，`network: true` 在確認前即拒絕，`network: false` 執行失敗且輸出命中 `configs/jsons/network_error.json` 時，結果註明是因該開關而失敗；argv `['sudo', ...]` 與 `sandbox: false` 經系統密碼確認後在沙箱外執行，`rm` 改為移至垃圾桶。工具確認依序判斷：讀取敏感路徑一律確認、本輪全部允許則略過、`restore_file(mode=restore)` 與破壞性 mode（`mode=remove`）一律確認、`open_file` 開 URL 一律確認、唯讀工具與唯讀指令略過（`write_skill`、`write_tool`、`write_hook` 不在此列），最後比對使用者的 allow-list（只有 `~/.config/agenvoy/allow_tool`，不讀工作目錄，條目可寫 `name` 或 `name(argGlob)`；TUI `/tool` 指令與 Dashboard 的 Feature → Tools 分頁可切換其中的 script 工具，`tool.json` 設了 `always_allow` 的除外）。一般工具確認會詢問是否允許該次工具呼叫；受限路徑、`sudo` 指令與 `sandbox: false` 指令在支援的頻道還需要系統驗證，任何權限模式都一樣。`run_command` 的確認（前景或背景）附一句由 dispatcher model 以單次、不帶 session 歷史的呼叫產生的說明；唯讀的 `run_command` 免確認且並行執行。拒絕時有三種退出：跳過該次呼叫（可附理由給 agent）、中止任務並保留 pending，或取消任務並刪除 pending。命中 denied path 或使用者設定的 denied command 會直接拒絕；不在 denied command 清單不代表失敗，但仍可能進入一般確認流程。

檔案工具透過共用的邊界檢查解析路徑。`find_files` 支援列出目錄、檔名 glob 與 regex 內容搜尋。glob 結果依修改時間由新到舊排列。search 採分頁：`output=files` 回傳每個符合的路徑、命中次數與前 5 個命中行號，查詢夠精準時可直接接 `read_files`；`output=content` 回傳符合的行，可加 `context_lines` 前後文；`multiline` 讓 regex 對整份檔案比對，`.` 可跨行，`^` 與 `$` 仍為行錨點。序列化結果上限為 128 KiB。`read_files` 批次處理文字與支援的文件、圖片、音訊／影片格式，文字預設每次讀 2048 行。`write_file` 負責寫入與修改，`mode=remove` 時把單一檔案移到暫存；`restore_file` 列出版本紀錄或將最新版本與磁碟比對（`mode=list|read`），並還原紀錄中的版本或某個 task 動過的所有檔案（`mode=restore`）；移除與還原一律要求確認。純文字檔可用 `lines` 讀取指定行號前後各 `context_lines` 行（預設 64），重疊的窗口會合併，略過的內容以一行 `...` 標示；同一路徑可在一次呼叫中出現多次，結果依序串接。設定 decision model 時，16,384 字元以下的檔案整檔判斷，無關則不交給模型；較長的檔案逐段篩選，連續的無關段落以行號範圍標記取代；`full: true` 跳過篩選。`write_file` 拒絕仍含標記的內容，整檔覆寫時不會丟掉 agent 沒看到的行。`write_file` 提供 write、patch 與 remove 三種模式，以必填的 `mode` 選擇。寫入或修改既有檔案時，`read_files` 必須已在同一次執行中記錄過它的修改時間，且磁碟上的修改時間之後未變；寫入成功會更新這個記錄，因此連續 patch 不需重讀。patch 的 anchor 無法精確比對時，會把彎引號視為直引號再比對一次，替換內容也會沿用檔案原本的彎引號樣式。檔案變更在可用時記錄於 SQLite 歷史；歷史記錄失敗不會撤銷已完成的寫入，並會回報給呼叫端。長篇成果經 `write_result` 寫入設定的輸出資料夾（內容以 `<!DOCTYPE html>` 或 `<html>` 開頭時存成 HTML，其餘為 Markdown）；HTML 寫入前會先驗證 QuickUI 掛載、inline script 語法與模板綁定（含 QuickUI 不會求值的 `{{ }}` 與 `:if` 運算式），不符即不寫入並回傳問題清單（`output_dir`；預設 `~/Downloads`，不存在時為 `~/.config/agenvoy/download`），不寫入工作目錄，其他替使用者產生的檔案在請求沒指定位置時也放在這裡。`run_command` 會等待程序結束，因此會啟動 file watcher 的命令（`--watch`、`chokidar`，或會啟動 watcher 的 package script，含經 `sh -c` 與 `package.json` 展開者）在執行前即拒絕；這類命令與長時間工作改以 `background: true` 執行，它立即回傳 task id，結束時帶著輸出接續任務。它一律監看輸出：輸出行命中錯誤關鍵字（`keywords`，內建預設清單）時，會在指令繼續執行的同時帶著最新輸出接續任務；有 decision model 時，誤判與重複上次回報的會先被濾掉。執行期間的輸出寫在 `sessions/<id>/background/<task>.log`，指令結束後刪除。耗時的 subagent 以同樣方式走 `invoke_subagent` 的 `background: true`；兩者只提供給 TUI 請求，auto mode 下不可用。有 decision model 時，`search_web` 剔除與請求無關的結果，`fetch_page` 在存快取前去除 markdown 的頁面雜訊，交付時（不論新抓或快取）短頁面整頁判斷、長頁面逐區塊過濾，沒有任何內容相關時不交給模型。缺少即時資料工具時，Agent 先以 `read_public_apis` 找免金鑰的公開 API 並用 `http_request` 呼叫；只有找不到合適的 API，或使用者提供的 API 需要金鑰時，才建立、測試並保留 script 工具。Web Search 與檔案搜尋可直接提供即時或本機資料；RAG 沒有內建工具，需由外部 MCP server 提供。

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

Skill、script tool 與 hook 走同一套建立流程：agent 先讀對應的 guide（`skill_generate`、`tool_generate`、`hook_generate`），再以 `write_skill`、`write_tool` 或 `write_hook` 寫入。每次 write、patch 與 `write_skill(mode=copy)` 寫入後立即在程序內檢查格式（`SKILL.md` 用 `skill.Validate`、工具目錄用 `toolAdapter.Validate`、hook 腳本用 `hook.Validate`，後者另在 sandbox 內跑語法檢查），結果後附 `valid: <path>`，或 `invalid: <path>` 加上所有問題。沒有獨立的 validate mode：agent 依結果以 patch 修到 valid，不詢問使用者。`SKILL.md` 以外的 skill 檔案不檢查。接著實際執行一次：skill 腳本經 `run_command`，tool 與 hook 經 `test_script`。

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

Session ID 前綴代表來源：`cli-`、`chat-`、`tg-`、`dc-` 與 `temp-`。Session 設定、token 用量（`claude` 與 `claude-code` 的 input 含 cache 寫入量，與其他 provider 回報「未命中 cache 的 input」一致）、action history 與檔案歷史存於 SQLite（`history.db`）；訊息、摘要、`action.log` 與 pending 工作依 session 目錄保存。執行中的工作會在 ToriiDB 寫入短效 `action:<session>:<task>` 標記並定期刷新，因此 pending 清單只會顯示可恢復的工作。工具確認與 `ask_user` 提問依 `Origin` 導向對應 listener，`DeliverTo` 決定哪個 session 視窗接收提問與結果；TUI 連線只接自己發起的任務的提問（以任務帶的 window hash 比對），多個 TUI 同時開著也不會收到彼此的提問；其他來源的任務（例如跑在 `cli-` session 的排程）沒有 listener，走逾時轉 pending 的路徑；subagent 在自己的 session 執行，但繼承父層的 `Origin`，並透過 `DeliverTo` 把提問送回父層 session。TUI 發出的 `ask_user` 為 inline 提問，執行不中斷；其他來源則中止執行並寫入 pending（其中 tool args 截 4 KiB、result 截 32 KiB，保留前 3/4 與後 1/4），由之後的回答續跑。工作會先註冊再競爭每個 session 的併發名額，因此排隊中的工作仍可見、可取消。使用者取消（TUI 取消或 `ctrl+c`、**Abort task**、cancel API）會移除該任務的 pending；暫停與其他中斷只停止執行，pending 保留可恢復。排程器透過 `app.RunSkill`／`exec.Stream` 直接以頂層任務執行週期或單次的 scheduler skill（帶 `AllowAll` 並排除管理類與 TUI 專用工具，可直接派發 `invoke_subagent`，不受 subagent 工具限制與 30 分鐘逾時約束）。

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

Dashboard 的 System 分頁有 Security 區塊，可切換 Command network、Hook network 、LAN access 與 LAN 白名單（`/v1/config/security`，LAN 設定只在 LAN build 顯示），另有第三方擴展區塊放 Computer use 與 App decompiler（`/v1/config/computer_use`、`/v1/config/ghidra`），並會比對目前版本與 GitHub 最新 release，並可開啟終端機執行 `agen update`（macOS 為 Terminal.app，WSL 經 `cmd.exe` 進入 distro，Linux 為終端機模擬器）。Telegram 與 Discord 由本機 daemon 主動連線，因此不需開放入站連接埠或公開主機；設定只需要對應 bot token。兩個頻道都支援附件保存與選擇性 STT 轉錄、依來源配對的確認、格式化回覆及音訊檔傳送。自 **v0.34.4** 起，暫停「收到語音輸入後自動產生並回傳語音輸出」的預設流程；本機仍可使用 STT／TTS 生成音訊並將檔案傳送到頻道。

外部 MCP server 可經 stdio 或 streamable HTTP 連接；工具清單變更時會重新註冊工具，server instructions 會加入 Agent system prompt。HTTP MCP server 可走 OAuth，token 與 client id 會存於 keychain。預設 connector（GitHub、Notion、Linear、Stripe 等 12 個託管服務；`configs/jsons/mcp_connectors.json`）只需一次 OAuth 登入即可加入託管 server，GitHub 使用內建的 OAuth client，其餘使用 client ID metadata document；agent 也能經 `write_mcp` 自行新增、修改、移除或重連 server。Computer use 把 CuaDriver 註冊為 stdio server `cua-driver`（`<絕對路徑> mcp`），缺少執行檔時先安裝固定版本（核對 SHA-256）；Linux 以 `--legacy-mcp` 與 Wayland 支援啟動，並由 `mcp/linux_desktop.go` 設定 KDE 與 GNOME 45–49 的視窗擷取；agent 依 `computer_use` guide 在背景操作，背景輸入失敗後才改用前景。 App decompiler（`runtime/ghidra`）是另一個選用擴展：需要時以 Homebrew 安裝 Ghidra（Linux 缺少 Homebrew 時一併安裝），並把內嵌的 script 工具 `ghidra_analyze` 寫入 `~/.config/agenvoy/tools/.system`；`ghidra_enabled` 開啟時 daemon 啟動會重新寫入。`runtime/extension` 以名稱切換兩者，供 TUI（經 IPC）與 Dashboard 共用；安裝在 daemon 背景執行，由 `runtime/install` 回報步驟、最新輸出與耗時。Agenvoy 本身也能以 stdin JSON-RPC MCP server 服務 Claude Code、Codex、OpenCode 與其他 MCP Client；它不共用 Agent 的工具註冊表，也不執行 Agent，只提供 `script_*`、`ext_*` 工具，加上 `tool_generate_guide`、`read_public_apis`、`list_tools`、`write_tool`、`test_script` 與 `store_secret`，讓 client 能找公開 API，或建立並呼叫生成的工具。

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

- LAN access 只編進 `make app ENABLE_LAN=1`（build tag `lan`）建置的 binary；未編進或未開啟時 daemon 只監聽 `127.0.0.1` 與 `[::1]`；每條路由都檢查 `Host` header（`hostOnly`），DNS rebinding 的網頁無法以自己的網域連入；管理類 endpoint 另有 `localhostOnly()` 守衛。開啟 LAN access 時，私有子網內的裝置不需密碼即可使用 API 與管理類 endpoint，但需要系統密碼的 restricted 確認仍只接受 loopback。 設定 `lan_allowlist` 後，所有路由只接受清單內的 IP 與 CIDR 網段。
- 內建的 `configs/jsons/denied_path.json`（`~/.config/agenvoy` 底下的 `.store`、`.telegram`、`.discord`，瀏覽器設定檔、郵件與密碼管理器、其他 CLI 的憑證）固定併入 `denied_path`。`~/.config/agenvoy` 其餘部分為唯讀：可讀，但不可寫入、搬移或刪除，`boundary.ResolveWrite` 與沙箱（macOS `deny file-write*`、Linux 唯讀 bind）都擋，執行中的 `agen` 執行檔亦同，避免沙箱內的指令換掉下次啟動時在沙箱外執行的 binary；以最深的規則為準，因此內建的 `configs/jsons/writable_path.json`（`~/.config/agenvoy/download`）仍可寫，兩份清單都不開放從 `config.json` 擴充。這些路徑規則在解析 `config.json` 其他設定之前套用，檔案損壞時照常生效；Linux 上不存在或為 symlink 的 denied 項目不放進 `bwrap` bind。agent 因此無法放寬自己的閘門；Agenvoy 自己的寫入（`write_skill`、`write_tool`、`write_hook`、設定）在程序內進行，不經沙箱與 boundary。
- Hook 腳本與 `run_command` 在同一個 OS 沙箱中執行（時限 30 秒）；除非關閉 Hook network（`hook_network_disabled`，`/config` → Hook network，預設開啟），否則允許網路，關閉後失敗輸出命中 `network_error.json` 時會提示該開關。
- denied path 與 denied command 會直接拒絕；`$HOME` 內的敏感路徑要求確認，檔案工具在 `$HOME` 外的讀取與寫入（`read_files`、`find_files`、`write_file`、`restore_file`、`open_file`）、`sudo` 與 `sandbox: false` 另要求系統密碼；核准範圍限於該 session 與所請求的路徑或執行檔。`read_files` 與 `find_files` 讀取 go-pkg 可讀清單內的系統與套件位置及 `readable_path` 項目時不需確認。
- 確認依三種信任層級，由 `toolCall` 逐次判斷：
  - `⏸ safe`：寫入、指令與非唯讀工具都先詢問。
  - `⏵⏵ auto`（只在工作目錄是 `$HOME` 底下、`~/.config/agenvoy` 以外的非敏感子目錄時生效，`filesystem.WorkDirAllowsAll`，TUI 啟動時也依它決定預設模式）與 **Yes, allow this turn**（`allowTurn`，不限工作目錄，寫進 pending 供接續）：所有工具直接執行。三種情況先交給 decision model 判斷（`unsafeByDecision`）：目標在 `$HOME` 內、工作目錄外的寫入與指令（`boundary.OutsideWorkDir`）、碰到敏感路徑的寫入與指令，以及不可逆指令（`isIrreversibleCommand`，對齊 Claude Code auto mode 預設擋的類別，allow rule 不能略過）。有把握判為低影響時直接執行並授權路徑（`boundary.Grant`）；其餘情況，包括未設定 decision model 或呼叫失敗，一律詢問。`$HOME` 以外的路徑、`sudo` 與 `sandbox: false` 仍要密碼。
  - `⚠ trust` 模式（TUI `Shift+Tab`、Web UI 模式標籤或 `/v1/send` 的 `mode: 2`，以 `ExecuteMeta.Trust` 傳遞，不寫進 pending 與背景 job）與 Trusted skill／排程（只有 `~/.config/agenvoy/trust_skill`，排程以 `scheduler/<name>` 儲存，不讀工作目錄；舊版 `allow_skill` 檔在第一次讀取時改名；只在請求以該 skill 或排程執行時）：以 `TrustCtxKey` 標記整次執行。所有讀寫一律放行並授權路徑，含 `$HOME` 以外、敏感路徑與不可逆指令，不呼叫 decision model；`sandbox: false` 也直接執行；只有 `sudo`（取自 `RestrictedRunCommand`）仍要密碼。subagent 經 context 繼承。
  - subagent 不受工作目錄限制；denied path 與 denied command 在任何層級都直接拒絕。
- 透過 `write_file` 寫入或修改既有檔案前，必須在同一次執行中成功以 `read_files` 讀過該檔，且之後修改時間未變，否則拒絕；新檔案不需事先讀取。這項新鮮度檢查是路徑邊界與權限檢查的補充，不取代它們。
- 命令執行受 shell AST validation 及 OS 沙箱限制（macOS 的 `sandbox-exec`、Linux 的 `bwrap`），且預設禁網；該次呼叫帶 `network: true` 才開放，auto 模式以外要求確認，Command network 關閉時直接拒絕。需要寫入 `$HOME` 以外的命令，要在該次呼叫以 `write_paths` 宣告路徑；需要 root 的命令以 argv `['sudo', ...]` 執行（不接受 sudo 參數，也不可放在 `sh -c` 內），以 `sudo -n` 在沙箱外執行，取消時經 `sudo` 轉送 SIGTERM；兩者都由使用者輸入系統密碼核准。被沙箱擋住且找不到可放行的路徑時，回傳內容會提示改用 `sandbox: false` 重跑。script 工具的沙箱保持網路開啟，只能寫入 `$HOME`。沙箱無法啟動時（缺少 `bwrap`，或像 Ubuntu 24.04 那樣被 AppArmor 擋下），指令與 script tool 會以 `[Unavailable] sandbox:` 附上原因拒絕執行，不會改成沒有沙箱直接執行；被 AppArmor 擋下時，錯誤會附上在終端機執行一次即可的設定指令。
- TUI 在顯示事件、確認視窗、歷史與記錄前，會先移除其中的控制字元（`tui/clean_text.go`），外部文字無法對終端機下命令。
- `app.Send`（`/v1/send` 與 `agen -p` 共用）在請求帶 `enable_edit`、沒有開啟中的網頁確認 listener，或由 `agen -p` 呼叫（一律如此）時以 API auto mode 執行：不跳確認；未設 `enable_edit`／`--allow-edit` 為 true 時唯讀；除非是 `agen -p --skip-sandbox` 或請求帶 `mode: 2`（trust），一律留在沙箱（不得存取 `$HOME` 外路徑、`sudo`、`sandbox: false`）；不提供 `ask_user`、`store_secret` 與背景工具；每次請求開始時清除該 session 的路徑授權，核准不會延續；被擋的呼叫會回傳可放行的參數。請求的 `mode`（`0` safe、`1` auto、`2` trust）決定 `ExecuteMeta.AllowAll`／`Trust`。`--skip-sandbox` 只在終端機提供，因為沙箱內的程式（hook、script 工具、`network: true` 的指令）連得到 loopback API；`mode: 2` 讓 HTTP 也能解除沙箱，任何 loopback 呼叫者（含沙箱內的程式）都做得到，屬已接受的風險。
- `Origin` 既非 loopback 也非 LAN access 子網 IP 的寫入請求（`POST`、`PUT`、`PATCH`、`DELETE`）一律拒絕，`/v1/send` 只接受 JSON body，網頁無法發起執行。
- `GET /v1/file` 一律拒絕 denied 與敏感路徑，不提供呼叫端放行參數。`GET /v1/file/open` 會啟動系統開啟程式，只接受 loopback 連線（LAN 連線也拒絕），且 `Sec-Fetch-Site` 只收 `same-origin`、`none` 或不帶，因為 origin 檢查只涵蓋寫入方法，否則任何網頁一個 `<img src>` 即可觸發；敏感路徑或 `reveal=true` 改為開啟所在資料夾。 兩個 OAuth 登入串流（`GET /v1/provider/:provider/oauth`、`GET /v1/mcp/oauth`）套用相同的 `Sec-Fetch-Site` 檢查。
- `http_request` 在連線時（每個解析出的 IP）與每次重新導向都拒絕 loopback 與私有位址（含 `100.64.0.0/10`），經允許主機的重新導向與 DNS rebinding 都到不了；`net_white_list` 主機不受此限。
- 工具輸出中的密鑰在進入模型、log 與歷史前依格式遮蓋（`internal/utils/secret`，規則在 `configs/jsons/secret_patterns.json`）：結果與錯誤在 `toolregister.Dispatch`、串流進度經 `secret.Stream`、背景報告亦同；`write_file` 與 `run_command` 的參數含 daemon 產生過的遮罩值時直接拒絕。
- 憑證與 provider、MCP 的 OAuth token 存在作業系統 keychain（macOS Keychain、Linux `secret-tool`），不寫入 repository；`secret-tool` 失敗時改存 `~/.config/agenvoy/.secrets`（權限 0600；daemon log、生成的音訊與圖片同為 0600，背景 log 目錄為 0700）；都查無時最後才讀同名環境變數。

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