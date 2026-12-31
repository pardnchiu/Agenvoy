# Agenvoy のアーキテクチャ：Go 製 AI エージェントの実行基盤と MCPサーバー

最終更新：2027-01-01

> [README](./README.ja.md) に戻る

## 概要

Agenvoy は個人のパソコンで動く Go 製の Agent ランタイムです。

- **共通の実行エンジン**：TUI、Web ダッシュボード、HTTP API、Telegram / Discord、MCP client
- **独立したインターフェース**：stdin MCP server は生成ツールと extension ツールのみを提供し、実行エンジンを経由しない
- **データはローカルに保存**：session、スケジュール、履歴

```mermaid
graph TB
    User[ユーザー] --> TUI[CLI / TUI]
    User --> Dashboard[ローカル Web ダッシュボード]
    User --> Channels[Telegram / Discord]
    Client[Claude Code / Codex / MCP Client] --> MCPServer[stdin MCP Server]
    TUI -->|daemon.sock| Daemon[ローカル Daemon]
    Dashboard --> Daemon
    Channels --> Daemon
    Daemon --> Exec[Agent 実行]
    MCPServer --> ToolBox[script_ / ext_ ツール]
    Exec --> Router[モデルルーター]
    Exec --> Tools[ツールレジストリ]
    Exec --> Sessions[Session とメモリ]
    Tools --> Guard[権限とサンドボックス]
    Tools --> External[MCP / Web / ローカルサービス]
```

## モジュール：エントリーポイント

| エントリーポイント | 動作 |
| --- | --- |
| `agen` | TUI を開く。daemon が動いていなければ `--daemon` で自動起動 |
| `agen -p <prompt>` | 自身のプロセス内で 1 回実行し、HTTP を経由しない。`temp-` session で `app.Send`（`/v1/send` と共通）を呼び出す |
| `agen stop` / `agen update` | daemon を停止 / アップデーターを実行 |
| stdin が非 TTY | stdio JSON-RPC MCP server を起動 |
| Web ダッシュボード | daemon が `http://127.0.0.1:17989` と `[::1]:17989` で提供 |

**TUI と daemon**

- `agen -p` を除くすべての Agent は daemon で動く。TUI は `~/.config/agenvoy/daemon.sock`（モード 0600、newline-delimited JSON）経由で指示を送り、イベントを描画する
- TUI から開始したタスクは接続に紐づく。TUI を閉じると停止し、`/pending` から再開できる
- daemon に接続できない間は `Connecting` を表示し、5 秒ごとに再接続する。daemon が必要な入力は送信を保留する
- `config.json` を読み込めない場合はリセットするか確認する。`y` で元のファイルを `config.json.corrupt` に改名して再作成し、それ以外の回答では終了する
- log、警告、エラー、チャットチャンネルの認証コードはすべて notice ボックスに表示する（4 行を表示、32 行を保持。`Tab` で上へスクロール、`Esc` でクリア）

**共通の実行フロー**

1. `exec.Prepare`：Skill を再スキャンし、TUI 以外では TUI 専用の項目を除外し、`/<skill_name>` を解決する
2. `exec.Run`：Skill を検索し、入力を記録し、`exec/model.Route` でモデルを選び、session を構築して実行する

subagent は `isSub=true` で `exec.Run` を直接呼び出し、スケジュールはトップレベルタスクとして実行します。各エントリーポイントは転送、認可、表示のみを担当し、Telegram と Discord は返信フローを共有します。TUI と daemon はどちらも `config.json` を監視してモデルを再読み込みし、daemon はチャット bot の再接続も行います。

**モデル選択**

- モデルを固定した session は dispatcher を通らず、fallback もしない
- `auto`：dispatcher が作業の種類（`code`、`chat`、`fetch`、`research`、`work`）と tier（`S` `A` `B` `C` `pass`）で順位を付ける。tier 未設定なら名前から推定し、判別できなければ A
- `decision_model` を設定すると dispatcher モデルと並行して動き、先に有効な回答を得た方を採用する。3 秒以内に応答がなければ dispatcher の回答を使う
- 直前のリクエストの続きであれば、前回のモデルと reasoning を引き継いでキャッシュを再利用する
- 同じ tier では `claude-code`、`codex` の順。同じモデルに複数の provider がある場合は `claude-code`、`codex` / `grok` / `agy`、`copilot`、直接 API、`openrouter` の順。`research` では context の小さい `copilot` を最後に回す
- reasoning が `auto` なら作業の種類で決まる。リクエストで指定したレベルが優先される
- 失敗またはストリームが応答しない場合は、登録順に次を探す。`pass` と同じ provider のモデルは飛ばす。候補はまず 10 秒のヘルスチェックを受け、最大 4 ラウンド
- subagent の各 leg は `model` が必須。`auto` は session の固定モデル、dispatcher の順に採用する
- dispatcher、summary、画像、STT、TTS のモデルは個別に設定する。`Shift+F` の fast mode は現在のプロセスにのみ有効

モデル設定と tier のルールは[ドキュメント](./doc.ja.md#モデルティア)を参照してください。

```mermaid
graph LR
    CLI[agen] --> Mode{起動方法}
    Mode -->|terminal| TUI[対話型 TUI]
    Mode -->|--daemon| Daemon[ローカル daemon]
    Mode -->|非 TTY stdin| MCP[MCP server]
    Mode -->|stop / update| Maintenance[ライフサイクルコマンド]
    Dashboard[ブラウザ] --> Daemon
    Telegram[Telegram] --> Daemon
    Discord[Discord] --> Daemon
```

## モジュール：Agent 実行とモデルルーティング

**リクエスト**

- 先頭の `/<skill_name>` が唯一のインライン構文。特定の session への委譲は `invoke_subagent` の `self_id` を使う
- リクエストで指定したモデルはその回にのみ使い、session には書き戻さない。未登録ならエラーを返す
- 完了イベントは `model/reasoning` を持つ。TUI と Web は残りクォータを別途非同期で取得し、イベントをブロックしない。Telegram と Discord はクォータを表示しない

**公式モデルガイド**（`official_guides/`、設定で有効化）は次の順にマージし、同名のセクションは 1 回だけ現れ、重複項目は除去します：

1. `_base.md`
2. `_vendor_<vendor>.md`：モデル名にその vendor 名が含まれる場合
3. モデルガイド：ファイル名がモデル名に含まれるもの。最長一致を優先。`claude` では `.` と `-` を同一とみなす

後ろの 2 層がどちらも一致しない場合は `_base_unlisted.md` を使います。

**Context の上限**

- `llm-io.agenvoy.com` から取得し、更新は最大で 1 時間に 1 回。未掲載のモデルは 128K
- `copilot@` モデルは GitHub Copilot models API の `max_context_window_tokens` を使い、更新は最大で 24 時間に 1 回
- 上限の 80% に達すると compact を開始する

**Skill の読み込み元**（同名なら先に見つかったものが有効。作業ディレクトリは読まない）

1. `~/.config/agenvoy/skills/.system`：`make app` / `make dev` のたびに `extensions/skills` から再構築
2. `~/.config/agenvoy/skills/.system_design`：TUI の `/skill` で選択した公式 Skill。`github.com/agenvoy/skill-<name>` から clone
3. `~/.config/agenvoy/skills`：Agent は `write_skill` 経由でのみ書き込める。trust 済みの Skill を変更すると trust を取り消す
4. `~/.claude`、`~/.codex`、`~/.opencode`、`~/.copilot`、`~/.agents` の skills：`skill_source_disabled` で個別に無効化

最初の 2 つは `system` と表示され、Web 画面では削除できません。

`/<name>` で起動すると、SKILL.md は履歴に補った `run_skill` の tool result に入ります。system prompt は変わらないため、prompt cache は途切れません。compact やモデル変更でツール履歴が消えた後は、todo リストが以降の手順を引き継ぎます。

```mermaid
graph TB
    Input[ユーザーリクエスト] --> Prepare[Prepare：Skill を再スキャン、TUI 専用を除外]
    Prepare --> Skill{/skill_name または指定 Skill？}
    Skill --> Select[明示モデル、session モデル、dispatcher または decision model を解決]
    Select --> Session[Session context を構築]
    Session --> Prompt[system prompt＋公式モデルガイド＋ツールを構成]
    Prompt --> Model[選択されたモデル]
    Model --> Result{レスポンス}
    Result -->|ツール呼び出し| ToolExec[ツール実行器]
    ToolExec --> Model
    Result -->|context 上限| Compact[履歴を compact]
    Compact --> Model
    Result -->|送信失敗| Fallback[フォールバックモデル]
    Fallback --> Model
    Result -->|最終回答| Output[チャンネル / TUI / ダッシュボードへ返信]
```

## モジュール：Executor サブパッケージ

`internal/agents/exec` のメインループは prompt の組み立て、モデルへの送信、ツールのディスパッチのみを行い、残りはサブパッケージに分かれています：

- **`exec/model`**：`Route` がモデルを選び fallback リストを作る。`Next` が失敗時に次の候補を選び、`CheckAlive` でヘルスチェックする
- **`exec/subagent`**：`Exec` が子 session を作成または再接続し、作業ディレクトリ、allow-all、`DeliverTo` を継承し、ファイル書き込みと永続的な副作用を持つツールを除外する。並列数の上限は `min(MAX_CONCURRENT_TOOLS, MAX_CONCURRENT_SUBAGENTS)`
- **`exec/hook`**：`Load` は `~/.config/agenvoy/hooks` の `<state>.py` / `<state>.js` のみを読む（`.py` を優先）。`Run` はサンドボックス内で実行する。止めるのは `success: 0` または空でない `error` のみで、スクリプト自体のエラーはスキップして記録する。各 state の効果は[ライフサイクルフック](./doc.ja.md#ライフサイクルフック)を参照
- **`exec/chatbot`**：新しいチャットの認証コードを daemon log に書き込み、設定した admin チャットにも転送する
- **`exec/summary`、`exec.Reset`**：15 分ごとにローリングサマリーを生成し、summary モデルを優先する。`Reset(withSummary)` はサマリーを生成できなければ中止し、context の喪失を防ぐ
- **`exec/compact`**：80% に達すると、古い履歴を抽出してからツール履歴を圧縮する。context 超過時は decision model が不要なステップを先に除き、その後古い順に削る。モデル変更時はまず `RawToolFallback` を試し、だめならクリアする
- **ターン context**：作業ディレクトリ、ツール一覧、Skill 一覧、サマリー、実行中のバックグラウンドタスク、`CLAUDE.md` / `AGENTS.md` を、毎ターン 1 件の user メッセージとしてユーザー入力の前に置く。system prompt は変わらない。decision model があれば、関連する Skill とサマリー項目のみを残す
- **Steer**：実行中に送られたメッセージは IPC 経由でキューに入り、次のターンで注入される
- **バックグラウンドジョブ**：同じターンで開始した leg は 1 つの job になり、`sessions/<id>/background/` に保存される。開始元のタスクがまだあればそこへ渡し、終了済みならグループ全体の完了後に `objective`、`next`、レポートで新しいターンを開始する
- **`agents/decision`**：`Decide` は 3 秒でタイムアウトし、信頼度 0.7 以上の回答のみ採用する。未設定または失敗時は元の動作を維持する。用途は[判定モデル](./doc.ja.md#判定モデル)を参照
- **重複ガード**：同一のツール呼び出しには競合エラーを返し、類似の `run_command`（類似度 `>= 0.75`）も止める。温度は重複回数に応じて上がり、`repeatLimit = 5` で打ち切る
- **小型モデル**：`< 100B` のモデルは `system_prompt_small.md` と専用の昇温しきい値を使う
- **切断時のリトライ**：接続切断はタイムアウトのリトライと同じ経路で、同じモデルを再試行する
- **エラーメッセージ**：`utils/msg` で作り、形式は `[Label] target: reason`。ラベルは `Invalid`、`Not found`、`Denied`、`Conflict`、`Limit`、`Unavailable`、`Timeout`、`Upstream`、`Canceled`、`Internal` に限り、ラップ時は最も内側のラベルを保持する

```mermaid
graph TB
    Run[exec.Run] --> Route[exec/model.Route]
    Route --> Selector{モデルセレクター}
    Selector --> LLM[dispatcher モデル]
    Selector --> Decision[Decision model]
    Run --> Execute[exec.Execute メインループ]
    Execute --> Turn[ターン context と steer の注入]
    Execute --> Compact[exec/compact]
    Execute --> Next[exec/model.Next フォールバック]
    Execute --> Tools[ツール実行]
    Tools --> Sub[exec/subagent.Exec]
    Sub -->|isSub=true| Run
    Cron[システム cron] --> Summary[exec/summary]
    Execute --> Msg[utils/msg エラーラベル]
    Execute --> Hook[exec/hook ライフサイクルスクリプト]
    Tools --> Hook
```

## モジュール：ツール、Skill、サンドボックス

**登録と読み込み**

- 組み込み、script / extension、外部 MCP のツールは 1 つのレジストリを共有し、名前順に並ぶ
- tool payload が完全な schema を持つのは `configs.PRELOAD_TOOLS` のみ：`find_tools`、`run_tool`、`run_command`、`read_guides`、`write_todo`、`ask_user`、`read_files`、`write_file`
- その他のツールは名前だけを列挙する。`find_tools(mode=search)` で schema を取得し、`run_tool(name, args)` で呼び出す。payload はバイト単位で変わらず、prompt キャッシュが維持される
- `claude-code` と `agy` には `run_tool` がなく、schema 取得後に名前で直接呼び出す

**実行前のチェック**：denied path、機密パス、コマンドポリシー、確認、引数の検証、shell AST validation、OS サンドボックス。

**確認の順序**

1. 機密パスの読み取り：確認
2. このターンをすべて許可済み：スキップ
3. `restore_file(mode=restore)`、`mode=remove`、`open_file` で URL を開く：確認
4. 読み取り専用のツールとコマンド：スキップ
5. allow-list（`~/.config/agenvoy/allow_tool`、エントリーは `name` または `name(argGlob)`）：一致すればスキップ

制限パス、`sudo`、`sandbox: false` にはさらにシステムパスワードが必要です。拒否時は、その呼び出しをスキップする、中止して pending を残す、キャンセルして pending を削除する、のいずれかを選べます。denied path と denied command は即座に拒否します。権限モードの違いは[セキュリティ境界](#セキュリティ境界)を参照してください。

**コマンド**

- デフォルトでネットワークを拒否する。`network: true` は確認が必要で、読み取り専用の許可リストとは照合しない。Command network がオフなら即座に拒否する
- `sudo` と `sandbox: false` はパスワードで承認した後、サンドボックス外で実行する。`rm` はゴミ箱への移動に置き換える
- 読み取り専用コマンドは確認なしで並行実行できる。確認画面には dispatcher model が生成した 1 文の説明が付く
- file watcher は `background: true` でのみ実行できる。task id を即座に返し、終了時または出力がエラーキーワードに一致した時に報告する。バックグラウンド実行は TUI のリクエストにのみ提供する

**ファイル**

| ツール | 要点 |
| --- | --- |
| `find_files` | ディレクトリ一覧、glob（新しい順）、regex 検索（ページング）。結果の上限は 128 KiB。拒否パスは表示せず、search は機密ファイルを飛ばす |
| `read_files` | テキスト、ドキュメント、画像、音声・動画。デフォルトは 2048 行。decision model があれば無関係な内容を省き、`full: true` でフィルタリングをスキップ |
| `write_file` | write、patch、remove。既存ファイルは先に読み取り、その後変更されていないことが必要。省略マーカーが残る内容は拒否 |
| `restore_file` | バージョンまたは task 全体を単位に復元。変更は SQLite に記録し、記録に失敗しても書き込みは取り消さない |
| `write_result` | 長い成果物を `output_dir` に保存。HTML はまず QuickUI、inline script、テンプレートのバインディングを検証 |

**ネットワークとリアルタイムデータ**

- decision model があれば、`search_web` は無関係な結果を除き、`fetch_page` はページのノイズと無関係なブロックを除く
- ツールがない場合は、まず `read_public_apis` でキー不要の API を探し、`http_request` で呼び出す。見つからないかキーが必要な場合にのみ script ツールを作る
- RAG の組み込みツールはなく、外部 MCP server が提供する

```mermaid
graph TB
    Builtin[組み込みツール] --> Registry[ツールレジストリ]
    Generated[生成された script ツール] --> Registry
    Bundled[内蔵 script ツール tools/.system] --> Registry
    Extension[Extension] --> Registry
    Remote[外部 MCP ツール] --> Registry
    Skill[Skill] --> Agent[Agent 実行]
    Registry --> Agent
    Agent --> Check[権限 / 確認 / 検証]
    Check --> Sandbox[OS サンドボックス]
    Sandbox --> Result[ツール結果]
```

**Skill、script tool、hook の作成**：対応する guide を読んでから書き込みます。書き込みのたびに形式を自動でチェックしてすべての問題を列挙し、`valid` になるまで patch で修正し、最後に実際に 1 回実行します。

```mermaid
graph TB
    Guide[read_guides：skill_generate / tool_generate / hook_generate] --> Write[write_skill / write_tool / write_hook：write または patch]
    Copy[write_skill mode=copy] --> Check
    Write --> Check{形式チェック}
    Check -- invalid、すべての問題を列挙 --> Patch[mode=patch]
    Patch --> Check
    Check -- valid --> Run[1 回実行：skill のスクリプトは run_command、ツールとフックは test_script]
    Run -- 出力が想定と違う --> Patch
    Run -- 想定どおりの出力 --> Done[回答、または新しいツールを呼び出す]
```

## モジュール：Session、メモリ、タスクのライフサイクル

| データ | 場所 |
| --- | --- |
| Session 設定、token 使用量、action とファイルの履歴 | SQLite `history.db` |
| メッセージ、サマリー、`action.log`、pending | session ディレクトリ |
| 実行中マーカー `action:<session>:<task>` | ToriiDB（短命、定期的に更新） |

- **起点**：session ID のプレフィックスは `cli-`、`chat-`、`tg-`、`dc-`、`temp-`
- **質問の配信先**：`Origin` に応じて対応する listener へ送り、`DeliverTo` が受け取る session を決める。TUI は自身が開始したタスクのみを受け取る。listener がなければタイムアウトして pending になる。subagent の質問は親へ返す
- **`ask_user`**：TUI では inline で表示し、実行は中断しない。その他の起点では pending に書き込み、回答で再開する（args は 4 KiB、result は 16 KiB で切り詰め）
- **並行実行**：タスクは登録してから session の枠を奪い合うため、待機中でも表示・キャンセルできる
- **キャンセルと一時停止**：キャンセルは pending を削除する。一時停止とその他の中断は pending を残す
- **スケジュール**：`app.RunSkill` がトップレベルタスクとして実行する。`AllowAll` を付け、管理系と TUI 専用のツールを除外する。`invoke_subagent` をディスパッチでき、subagent のツール制限と 30 分制限を受けない

```mermaid
graph TB
    Request[リクエスト] --> Session[Session]
    Session --> History[履歴＋サマリー]
    Session --> Logs[action.log＋SQLite 使用量]
    Session --> Pending[pending の質問 / 確認]
    Pending --> Routing{Origin＋DeliverTo}
    Routing --> CLI[CLI / TUI]
    Routing --> Web[ダッシュボード]
    Routing --> TG[Telegram]
    Routing --> DC[Discord]
    Subagent[Subagent session] -->|親へ配信| Pending
    Request --> Register[タスクを登録]
    Register --> Gate{Session スロットに空きあり？}
    Gate -->|はい| Execute[Agent を実行]
    Gate -->|いいえ| Queue[待機中・キャンセル可能]
    Queue --> Execute
    Execute --> Finish[完了 / 失敗 / キャンセル]
    Execute -->|一時停止 / 中断| Pending
```

## モジュール：Daemon、ダッシュボード、チャットチャンネル

**起動順序**

1. ランタイム設定、ToriiDB、古い実行中マーカーのクリア、SQLite の履歴と使用量テーブル
2. STT 文字起こし、チャットツール、Web アセット、サンドボックスの確認、subagent と Skill scanner。MCP はバックグラウンドで接続
3. スケジューラー、システム cron（15 分ごとにサマリー、30 分ごとに session をクリーンアップ）、config / session の監視、Telegram / Discord
4. Web の確認 listener、IPC socket、HTTP API（read-header タイムアウト 10 秒）

**Web アセット**

- フロントエンドは独立した module `github.com/pardnchiu/agenvoy-webui` にあり、バイナリに組み込んで `/` から提供する。開発時は `AGENVOY_PAGE_DIR` でディスクから読み込む
- サードパーティのファイルはその module の `vendor.json` の `sha384` と一致する必要があり、一致しなければ中止してファイルを書き込まない
- `GET /v1/i18n` は `reply_lang` に応じて 16 言語を提供する。`auto` はブラウザの言語に従い、欠けている文言は英語にフォールバックする

**アクセス制限**

| チェック | 対象 | ルール |
| --- | --- | --- |
| `lanAllowed` | すべてのルート | `lan_allowlist` を設定すると、リスト外の非 loopback の接続元を拒否 |
| `hostOnly` | すべてのルート | `Host` は `localhost`、`127.0.0.1`、`::1` のみ受け付ける。LAN access が有効ならインターフェースのサブネット内の IP も受け付ける |
| `localhostOnly()` | session 管理、モデルルーティング、認証情報、MCP、ロール、ツール、Skill、hook、スケジュール、設定、ファイル、使用量、チャンネル、音声、log、更新 | loopback の接続元のみ受け付ける。LAN access が有効なら上記のサブネットも含む |

Agent 実行、確認、キャンセル、pending、session / モデル一覧、バージョン、i18n、SSE log、`/v1/mcp/tools`、静的アセットには `localhostOnly()` を適用しません。LAN access はデフォルトでオフです。有効にすると `app.SyncLANListeners` が各プライベートまたは IPv4 リンクローカルのインターフェースアドレスのポート 17989 で待ち受けます。

**Telegram / Discord**

- daemon から接続を開始するため、受信ポートは不要。必要なのは bot token のみ
- 添付ファイル、任意の STT 文字起こし、起点に対応した確認、書式付きの返信、音声ファイルに対応する
- **v0.34.4** 以降、音声への自動音声返信は行わない。TTS で音声を生成して送ることは引き続き可能

**ダッシュボード › System**：Security のスイッチ、サードパーティ拡張機能、バージョン更新（ターミナルを開いて `agen update` を実行）。

```mermaid
graph TB
    Daemon[ローカル daemon] --> API["127.0.0.1 / [::1]:17989 の HTTP API"]
    Daemon -.->|LAN build＋LAN access オン| LAN[プライベート NIC リスナー :17989]
    LAN --> API
    API --> Host[hostOnly Host チェック]
    Host --> Guard[localhostOnly ガード]
    API --> Dashboard[埋め込みダッシュボード]
    API --> OpenAPI[モデル / session 一覧、バージョン、SSE log、MCP ツール一覧]
    Daemon --> SysCron[システム cron：サマリー 15 分 / クリーンアップ 30 分]
    Daemon --> IPC[daemon.sock IPC]
    Daemon --> Scheduler[スケジュール]
    Daemon --> Telegram[Telegram bot]
    Daemon --> Discord[Discord bot]
    Telegram --> Attachment[添付ファイル＋任意の STT]
    Discord --> Attachment
    Attachment --> ChannelRun[Agent 実行]
    ChannelRun --> Delivery[テキスト / ファイル配信]
    Scheduler -->|app.RunSkill / exec.Stream| ScheduledRun[スケジュールされたトップレベル実行]
```

## モジュール：MCP Client と Server

**MCP client**

- stdio と streamable HTTP に対応する。ツール一覧が変わると再登録し、server instructions を system prompt に加える
- HTTP server は OAuth を使える。token と client id は keychain に保存する
- 12 のプリセット connector（`configs/jsons/mcp_connectors.json`）は 1 回のログインで使える。agent は `write_mcp` で server を管理できる

**任意の拡張機能**：`runtime/extension` が TUI とダッシュボードに切り替えを提供し、daemon のバックグラウンドでインストールして進行状況を報告します。

- **Computer use**：CuaDriver を stdio server `cua-driver` として登録し、なければ固定バージョンをインストールして SHA-256 を照合する。Linux ではさらに Wayland、KDE、GNOME 45–49 のウィンドウキャプチャを設定する。デフォルトではバックグラウンドで操作し、失敗した場合のみ前面に切り替える
- **App decompiler**：Homebrew で Ghidra をインストールし、`ghidra_analyze` を `~/.config/agenvoy/tools/.system` に書き込む

**MCP server**：stdin JSON-RPC で Claude Code、Codex、OpenCode などの client に提供します。Agent は実行せず、`script_*`、`ext_*`、`tool_generate_guide`、`read_public_apis`、`list_tools`、`write_tool`、`test_script`、`store_secret` のみを公開します。

```mermaid
graph LR
    Config[mcp.json] --> MCPClient[MCP client]
    MCPClient --> Stdio[stdio MCP server]
    MCPClient --> HTTP[HTTP MCP server]
    Stdio --> Registry[ツールレジストリ]
    HTTP --> Registry
    External[Claude Code / Codex / OpenCode] --> MCPServer[agen stdin MCP server]
    MCPServer --> ToolBox[script_ / ext_ ツール＋ツールビルダー]
    OAuth[OAuth コールバック] --> Keychain[Keychain]
    Keychain --> MCPClient
```

## データフロー

```mermaid
sequenceDiagram
    participant User as ユーザー
    participant Entry as TUI / Web / チャンネル
    participant Exec as Agent 実行器
    participant Router as モデルルーター
    participant Tools as ツール実行器
    participant Store as Session ストア

    User->>Entry: リクエストを送信
    Entry->>Exec: Prepare（Skill 照合）後、origin と session を付けて開始
    Exec->>Store: 履歴と設定を読み込み
    Exec->>Router: プロンプトと利用可能なツールを送信
    Router-->>Exec: モデルのレスポンス
    alt ツール呼び出し
        Exec->>Tools: 検証して実行
        Tools-->>Exec: 結果
        Exec->>Router: 続行
    else 最終レスポンス
        Exec->>Store: 履歴、log、使用量を追記
        Exec-->>Entry: 結果を発行
        Entry-->>User: テキストを描画またはファイルを配信
    end
```

## セキュリティ境界

**ネットワークアクセス**

- デフォルトでは `127.0.0.1` と `[::1]` のみで待ち受ける。LAN access は build tag `lan` の binary にのみ組み込まれる
- LAN access を有効にすると、同じサブネットのデバイスはパスワードなしで API と管理用 endpoint を使える。システムパスワードが必要な確認は毎回入力が必要で、`sudo` の有効期間は使わず、3 回連続で間違えると 15 分間ロックする。`lan_allowlist` で接続元を制限する
- `hostOnly` は DNS rebinding を防ぐ。書き込みリクエストの `Origin` は loopback または LAN サブネットの IP に限り、`/v1/send` は JSON のみ受け付ける
- `GET /v1/file` は denied path と機密パスを常に拒否する。`GET /v1/file/open` は loopback のみ受け付け、機密パスまたは `reveal=true` では代わりに格納フォルダーを開く
- `/v1/file/open` と 2 つの OAuth ログインストリームは、`Sec-Fetch-Site` が `same-origin`、`none`、または未送信の場合のみ受け付け、Web ページの `<img src>` による起動を防ぐ
- `http_request` は接続時とリダイレクトのたびに loopback とプライベートアドレス（`100.64.0.0/10` を含む）を拒否する。`net_white_list` は対象外

**パス**

- 読み書き禁止：組み込みの `configs/jsons/denied_path.json`（Agenvoy の履歴とチャンネル認可、ブラウザ、メール、パスワードマネージャー、他の CLI の認証情報）とユーザーの `denied_path`
- 読み取り専用：`~/.config/agenvoy` と実行中の `agen`。書き込めるのは `~/.config/agenvoy/download` のみ。`write_skill`、`write_tool`、`write_hook` はプロセス内で書き込むため、この制限を受けない。agent が自身のゲートを緩めることを防ぐのが目的
- 機密パス（`$HOME` 内）は確認が必要。`$HOME` 外の読み書きにはさらにシステムパスワードが必要。システムとパッケージの場所、および `readable_path` は確認なしで読み取れる
- 承認はその session とそのパスに限る。パスのルールは `config.json` の他の設定より先に適用され、ファイルが破損していても有効

**信頼レベル**

| モード | 動作 |
| --- | --- |
| `⏸ safe` | 書き込み、コマンド、読み取り専用でないツールはすべて先に確認 |
| `⏵⏵ auto`、**Yes, allow this turn** | そのまま実行。作業ディレクトリ外の対象、機密パス、不可逆なコマンドは、decision model が確信を持って低影響と判断した場合のみ許可し、それ以外は確認。`$HOME` 外、`sudo`、`sandbox: false` は引き続きパスワードが必要 |
| `⚠ trust`、Trusted skill / スケジュール | すべて許可してパスを付与し、decision model は呼び出さない。`sudo` のみパスワードが必要 |

- auto は作業ディレクトリが `$HOME` 配下の機密でないサブディレクトリの場合にのみ有効。`~/.config/agenvoy` は除く
- モードは pending とバックグラウンド job に書き込まれ、再開・継続時に引き継がれる。subagent は継承し、作業ディレクトリの制限を受けない
- 信頼リストは `~/.config/agenvoy/trust_skill` のみで、スケジュールは `scheduler/<name>` として記録する
- denied path と denied command はどのレベルでも拒否する

**サンドボックス**

- `run_command`、script ツール、hook はすべて OS サンドボックスで実行する（macOS は `sandbox-exec`、Linux は `bwrap`）。起動できなければ `[Unavailable] sandbox:` で拒否し、サンドボックスなしでは実行しない
- `run_command` はデフォルトでネットワークを拒否する。script ツールと hook はデフォルトで許可し、hook は Hook network でオフにできる
- 書き込めるのは `$HOME` のみ。それ以外は `write_paths` で宣言し、システムパスワードが必要
- `sudo` は argv `['sudo', ...]` で実行する。sudo のフラグは受け付けず、`sh -c` 内にも置けない

**API 実行**：`app.Send` は、リクエストに `enable_edit` がある場合、Web の確認 listener がない場合、または `agen -p` から呼び出された場合に確認を表示しません。

- 編集を有効にしなければ読み取り専用。`ask_user`、`store_secret`、バックグラウンドツールは提供しない。リクエストごとに以前のパス付与をクリアする
- `agen -p --skip-sandbox` または `mode: 2`（trust）でない限り、常にサンドボックス内に留まる
- 受け入れ済みのリスク：サンドボックス内でネットワークを使えるプログラムを含め、loopback に到達できるすべてのプログラムが `mode: 2` を送信できる

**データ**

- 既存ファイルの上書きには、同じ実行内で読み取り済みで、更新日時が変わっていないことが必要
- ツール出力、ストリーム進捗、バックグラウンドレポート内のシークレットは、モデル、log、履歴に入る前に `configs/jsons/secret_patterns.json` に従ってマスクする。引数にマスク値を含む書き込みとコマンドは拒否する
- 認証情報は keychain に保存する。Linux で `secret-tool` が失敗した場合は `~/.config/agenvoy/.secrets`（0600）に保存し、最後に同名の環境変数を読む
- TUI は表示前に制御文字を取り除くため、外部のテキストがターミナルに命令を送ることはできない

## 永続化レイアウト

```mermaid
flowchart LR
    Config[~/.config/agenvoy/config.json] --> Runtime[ランタイム設定]
    Config --> Sessions[Session ディレクトリ]
    Sessions --> History[history.json]
    Sessions --> Summary[summary.json]
    Sessions --> Pending[Pending タスク]
    SQLite[~/.config/agenvoy/.store/history.db] --> Search[履歴検索]
    SQLite --> SessionConfig[Session 設定]
    SQLite --> Usage[トークン使用量＋ツール呼び出し id]
    SQLite --> ActionHistory[Action＋ファイル履歴]
    Torii0[~/.config/agenvoy/.store/db_0] --> ToolCache[ツールキャッシュ、provider クォータ、15 分のモデル一覧、lastModel 継続]
    Torii1[~/.config/agenvoy/.store/db_1] --> SessionMemory[Session 会話ベクトル]
    Torii2[~/.config/agenvoy/.store/db_2] --> ErrorMemory[エラーメモリ]
    Torii3[~/.config/agenvoy/.store/db_3] --> Online[実行中タスクマーカー]
    Tools[~/.config/agenvoy/tools] --> Registry[ツールレジストリ]
    Skills[~/.config/agenvoy/skills] --> Scanner[Skill スキャナー]
    SystemSkills[skills/.system] -->|make app| Scanner
    DesignSkills[skills/.system_design] -->|/skill| Scanner
    Hooks[~/.config/agenvoy/hooks] --> HookRun[exec/hook]
    MCP[~/.config/agenvoy/mcp.json] --> MCPClient[MCP クライアント]
    Schedules[crons.json / tasks.json] --> Scheduler[スケジューラー]
    Auth[.telegram / .discord] --> Channels[認可済みチャット]
    Allow[trust_skill / allow_tool] --> Confirm[確認不要ルール]
```

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
