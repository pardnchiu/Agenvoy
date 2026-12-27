# Agenvoy のアーキテクチャ：Go 製 AI エージェントの実行基盤と MCPサーバー

最終更新：2026-12-28

> [README](./README.ja.md) に戻る

## 概要

Agenvoy は Go で書かれたローカルの Agent ランタイムです。1 つの実行エンジンが、対話型 TUI、ブラウザダッシュボード、Telegram と Discord を支えています。stdin MCP server はそれとは別の、より範囲の狭いインターフェースで、生成ツールと extension ツールのみを公開します。エンジンは各リクエストを設定済みのモデルへルーティングし、Skill とサンドボックス化されたツールを実行し、session 履歴・スケジュール・使用量をローカルに保存し、必要な機能がない場合はツールを作成できます。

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

`agen` バイナリはデフォルトで TUI を開きます。ローカル daemon はブラウザダッシュボードを `http://127.0.0.1:17989` で提供します（`[::1]:17989` でも待ち受けます）。Telegram と Discord はこの daemon から外向きに接続するため、受信ポートや公開ホストは不要です。stdin が端末でない場合、`agen` は TUI を開く代わりに、生成ツールと extension ツールを改行区切りの JSON-RPC MCP として提供します。`agen -p <prompt>` は HTTP を経由せず、自身のプロセス内で 1 件のリクエストを実行します。ローカルストアを開き、必要に応じて daemon を起動し、新しい `temp-` session で `app.Send`（`/v1/send` handler の実体となる関数）を `-m/--model`、`-r/--reasoning`、`--stream`、`--work-dir`、`--allow-edit`、`--skip-sandbox` とともに呼び出してから返信を出力します。ストリーミング時は model、ツール、thinking の行を stderr に出力します。それ以外のすべての Agent は daemon が実行します。TUI はそのクライアントです。実行、steer、キャンセル、確認と `ask_user` への回答、`/pending` の再開、`/mcp` のステータス・再接続・ツール一覧は、Unix socket `~/.config/agenvoy/daemon.sock`（モード 0600、改行区切り JSON）を経由して送られ、TUI はストリームで返されるイベントを描画します。TUI から開始した実行はその接続に紐づきます。TUI を閉じると実行は停止し、`/pending` から再開できる状態で保持されます。daemon に到達できない場合も TUI は開き、ステータス行に `Connecting` を表示しながら 5 秒ごとに再試行し、daemon を必要とする入力は接続されるまで保留されます。TUI 起動時に daemon が動作していなければ、`--daemon` で自動的に起動します。TUI 起動時に `config.json` を読み込めない場合は、リセットするかどうかを確認します。`y` ならファイルを `config.json.corrupt` に改名して初期 config を再作成し、それ以外の回答では終了します。

session を使うすべての入口（TUI、ダッシュボードの `/send`、pending の再開、Telegram、Discord）は、同じ 2 段階を経て実行に入ります。`exec.Prepare` が Skill を再スキャンし、TUI 以外では TUI 専用のツールと Skill を除外し、先頭の `/<skill_name>` を解決します。続いて `exec.Run` が名前で渡された Skill を検索し、入力を記録し、`exec/model.Route` でモデルを解決し、session を構築して Agent を実行します。subagent とスケジュールは `isSub=true` で `exec.Run` を直接呼び出し、`Prepare` を経由しません。各エントリーポイントは自身のトランスポート、認可、描画のみを担当します。Telegram と Discord は、ステータス更新、分割送信、フッター、エラー通知、添付ファイルのための 1 つの返信パイプラインを共有します。TUI と daemon はどちらも `config.json` を監視し、変更時にモデルレジストリを再読み込みします（daemon はチャットボットの再接続も行います）。TUI は daemon log を購読し、Telegram と Discord の認証コードを TUI の notice ボックスに表示します。このボックスにはすべての log、警告、エラー行が集約されます（直近 4 行を表示、32 行を保持、`Tab` で上へスクロール、`Esc` でクリア）。

入力欄が空のとき、`Shift+F` で現在のプロセスに限った fast mode を切り替えます。executor、dispatcher、summary の呼び出しはこのモードを `go-llm-router` に渡します。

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

ランタイムは該当する場合にリクエストを Skill と照合し、設定済みのプライマリモデルとフォールバックを選択します。先頭の `/<skill_name>` が唯一のインライン構文で、一致した Skill の description はルーティングのヒントとしてモデル選択に渡されます。名前付き session への委譲は、`self_id` を指定した `invoke_subagent` ツールを経由します。呼び出し側が明示的に指定したモデル（たとえば `/send` の `model` フィールド）は、そのリクエストにそのまま使われ、登録されていなければ失敗します。`auto` は dispatcher に渡され、モデルを省略した場合は session に紐づくモデルにフォールバックし、session が `auto` であるかそのモデルがもう存在しない場合は dispatcher に渡されます。リクエストがモデルや reasoning を session に書き戻すことはありません。完了イベントは実際に使われた reasoning レベルを持ち、`model/reasoning` として表示され、`action.log` の `done` 行に `reasoning=` として記録されます。イベントは provider のクォータを持ちません。TUI と Web チャットは、イベント到着後に回答したモデルの残りクォータをイベントをブロックせずに取得します。`claude-code`（API ではなく `claude -p /usage` から取得）、`agy`（`agy -p /usage` から取得し、Gemini とその他のモデルのグループに分割）、`codex`、`grok`、`copilot` はパーセンテージ、`openrouter` と `deepseek` は残高です。TUI はステータス行の右側に、Web チャットは返信上のバッジとして表示し、Telegram と Discord のフッターには表示されません。dispatcher、summary、画像生成、音声認識（STT）、音声合成（TTS）は、それぞれ独立した任意のロールです。登録済みモデルはユーザー定義の優先順位を持ち、これがフォールバックを決定します。選択されたモデルが失敗するかストリームが停止すると、この順に下へたどり、`pass` tier のモデルと失敗したモデルと同じ provider のモデルはスキップします。各候補はまず 10 秒のヘルスチェックを通過する必要があり、最大 4 ラウンドまでです。モデルを固定した session はフォールバックしません。各モデルは `model_tag` に tier（`S` `A` `B` `C` `pass`）を持てます。指定がない場合、tier はモデル名から推定され（たとえば opus→S、haiku→B、`-mini`→C）、認識できない名前のみデフォルトで A になります。dispatcher は作業の種類ごとに tier を並べ、同じ tier 内ではサブスクリプション型 provider の `claude-code`、次に `codex` を先頭に置きます。1 つのモデルが複数の provider に登録されている場合、最後に `config.OrderByRank` が `claude-code`、次に `codex` / `grok` / `agy`、次に `copilot`、次に直接 API、次に `openrouter` の順に並べ替えます（指定されたモデルや継続中のモデルは先頭のままです）。長 context とマークされた作業の種類（現在は `research`）ではこの 1 段階を逆にし、同じ tier 内で `copilot` を他より後ろに回します。この provider は同じモデルをより小さい context window で再販しているためです。decision model（`decision_model`、TypeSafe または OpenRouter の decision model）を設定すると、decision model が dispatcher モデルと並行して動作し、最初に得られた有効な回答が採用されます。decision model はリクエストを `code`、`chat`、`fetch`、`research`、`work` に分類し、明示的に指定されたモデルにフラグを立て、リクエストが直前のものの続きかどうかを判断します。続きであれば、キャッシュ再利用のために session の直前のモデルと reasoning を維持できます（直前のモデルは ToriiDB db_0 に `lastModel:<session>` として保存され、provider に応じて 5、30、60 分間保持されます）。その後、コードがその作業の種類の tier 順でモデルを並べます（`research` は S が先頭、`work` は A が先頭）。呼び出しが失敗するか 3 秒以内に回答がない場合は、dispatcher モデルの回答が残ります。どちらのセレクターが動作しても作業の種類を回答し、それが reasoning レベル（`xhigh`、`none`、`low`、`high`、`medium`）も決定します。このレベルは session の reasoning が `auto` の場合にのみ使われ（モデルを固定した session も含む）、リクエストで渡されたレベルが引き続き優先されます。各 subagent leg は必ず `model` を指定し、`reasoning`（デフォルト `auto`）を追加できます。名前付きモデルはそのまま使われ、`self_id` session に固定されたモデルを上書きします。`auto` の場合は代わりにその session の固定モデルを使い、session も `auto` の場合にのみ通常の dispatcher が動作します。reasoning が `auto` の場合は session の設定に従い、それも `auto` ならモデルセレクターが決定します。`read_guides` の `subagent_dispatch` トピックは、各作業の種類の tier 順を全体として 1 段階下げたもの（たとえば `code` は A > B > C > S、`work` は B > A > C > S）を親モデルに参考として提供しますが、コードはこれを強制しません。ローカルの OpenAI 互換エンドポイントは `<name>@<model>` として登録されます。カスタムエンドポイントの URL は `config.json` の `compats` に保存され、`/model add` が通常のポートで検出する Ollama と llama.cpp のデフォルトは組み込みです。履歴はモデルの入力ウィンドウの 80% に達した時点で compact されます。ウィンドウサイズは `llm-io.agenvoy.com` から取得し、実行前に最大で 1 時間に 1 回更新され、vendor とモデルをキーとします（`nvidia` と `openrouter` のモデルはモデル名に含まれる vendor で解決されます）。`copilot@` モデルはさらに GitHub Copilot models API から Copilot 専用のモデル制限キャッシュを非同期にウォームアップし、最大で 24 時間に 1 回更新し、利用可能であれば各チャットモデルが報告する `max_context_window_tokens` を使います。未知の Copilot モデルは一般的な 128K ウィンドウにフォールバックし、その他の未掲載モデルも 128K を使います。TUI は解決された入力ウィンドウに対する現在の context トークン数を表示し、compact はそのウィンドウの 80% で開始されます。プロンプト組み立て時には `official_guides/` の 3 層を注入します。すべてのモデルに `_base.md`、次にモデル名にその vendor が含まれる場合は `_vendor_<vendor>.md`（たとえば Anthropic のモデル横断ガイドから抽出した `_vendor_claude.md`）、次にファイル名がモデル名に含まれるモデルガイド（最長一致が優先）です。モデルガイドも vendor ガイドも一致しない場合は、後ろの 2 層の代わりに `_base_unlisted.md` が使われます。Claude のキーは `.` と `-` を相互に正規化して比較するため、`claude-opus-5.5.md` は `claude-opus-5.5` と Anthropic 自身の `claude-opus-5-5` の両方に一致します。3 層は連結ではなくマージされます。各 `## Section` は 1 回だけ現れ、後の層の項目がその下に追加され、完全に同一の重複は除かれます。最も低コストな推奨構成は GitHub Copilot（$10/月）です。Ollama Cloud の Free プランが 2026-11-09 に従量課金制になったため、`ollama-cloud` の `gemma4:31b` は無料で始める選択肢としては推奨されなくなりました。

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

`internal/agents/exec` は責務ごとにサブパッケージに分割されています。メインループはプロンプトの組み立て、モデルへの送信、ツールのディスパッチのみを行います。

- **`exec/model`**：`Route` は明示モデル、session モデル、セレクター（`selectWithLLM` / `selectWithDecision`。decision dispatcher が有効な場合は並行して競わせます。`config.SelectionPrompt` が生成する選択プロンプトは、X に関するリクエストでは X を扱える `grok` / `xai` モデルを、Web 検索が必要なリクエストでは `agy` モデルを先頭に置きます）のいずれを使うかを決め、フォールバックリストを構築します。`Next` は失敗時に次の候補を選び、`CheckAlive` でヘルスチェックします（compat エンドポイントは `/models` を叩き、その他の provider は probe またはヘルスエンドポイントを経由します）。
- **`exec/subagent`**：`Exec` は子 session を作成または再接続し（`temp-` session は履歴を読みません）、親の作業ディレクトリ、allow-all（作業ディレクトリに限定されない）、`DeliverTo` を継承し、ファイル書き込みツールと永続的な副作用を持つツールを除外したうえで `exec.Run(..., isSub=true)` で実行します。並列数は最大 `min(MAX_CONCURRENT_TOOLS, MAX_CONCURRENT_SUBAGENTS)`（CPU コア数の半分、最低 3）です。質問が発生した場合は `waitResume` が回答を待ちます。
- **`exec/hook`**：`Load` は `exec.Run` ごとに 1 回、`~/.config/agenvoy/hooks` のみから `<state>.py` / `<state>.js` を収集します（`.js` より `.py` を優先し、作業ディレクトリは読みません）。`Run` は `go_pkg_sandbox.Wrap` を通して `HOOK_TIMEOUT` 付きで state の JSON を stdin に渡し、stdout の最終行 `{success, debug, error}` を解析します。ブロックとみなされるのは `success: 0` または空でない `error` のみです。失敗した、タイムアウトした、サンドボックス化できなかった、あるいは解析できない stdout を出力したスクリプトはスキップされて hook log として報告され、タスクは継続します。`before_user_send`（再開時は `after_ask_user`）はタスクをキャンセルし、`before_tool_call` はその呼び出しのみを失敗させ、`after_tool_call` はモデルをそのツールから遠ざけ、`after_tool_error` と `after_ask_user` は `StopError` でタスクを停止し、`after_task_done` / `after_task_cancel` は通知のみを行います。通過した hook の `debug` は、TUI、Web チャット、session log 向けに `EventHookLog` として送出されます
- **`exec/chatbot`**：新しいチャットの認証コードは daemon log に書き込まれ、`config.json` で設定された管理者チャット（`tg@<id>` / `dc@<id>`。認可済みである必要があります）にも転送されます。
- **`exec/summary` と `exec.Reset`**：daemon は 15 分ごとにローリングサマリーを構築します。summary モデルを優先し、クールダウン中や内容が大きすぎる場合はメインモデルにフォールバックします。decision model が設定されている場合、マージ前にノイズとなるやり取りと古くなった `key_decisions` / `past_discussions` を除去します。`Reset(withSummary)` はまずサマリーを再構築し、できなければ中止するため、context が失われることはありません。
- **`exec/compact`**：最初のターン以降、前のターンの入力トークンがウィンドウの 80% に達すると、まず古い履歴を抽出し、次にツール履歴を compact します。context 長超過エラーは `TrimRatio` を経由します。まず decision model に、リクエストにもう不要なツールステップを削除させ（最新のステップと `write_todo` は保持）、その後 `TrimFallback` で古いものから順に削ります。モデル切り替え時は、ツール履歴をクリアする前に `RawToolFallback` を試します。
- **ターン context と steer**：作業ディレクトリ、`run_tool` のツール一覧（MCP ツールは server プレフィックスでグループ化）、Skill 一覧、ローリングサマリー、同じタスクでまだ実行中のバックグラウンドタスク、`CLAUDE.md` / `AGENTS.md`（ガイド有効時）は、毎ターン 1 件の user メッセージとしてユーザー入力の前に注入されます（テンプレートは `configs/prompts/system_prompt/inject/`）。これにより system prompt は安定したまま保たれます。decision model が設定されている場合、Skill 一覧はリクエストに関連する Skill のみを残し、ローリングサマリーはリクエストに関連する `key_decisions` / `past_discussions` / `current_discussion` の項目のみを残します（decision model が未設定または判定に失敗した場合はすべての項目を残し、関連する項目がなければサマリーは含めません）。また、利用可能なツールがリクエストをカバーしない場合は、ツール構築ガイドを指す行が追加されます。実行中に送られた steer は IPC 経由でキューに入り、次のターンで `inject/steer.md` を通して注入され、session のリセット時にクリアされます。
- **バックグラウンドジョブ**：同じターンで開始された `invoke_subagent` / `run_command` `background: true` の leg は、`sessions/<id>/background/` 内の 1 つのジョブを構成し、`objective` と `next` を持ちます。開始元のタスクがそのために pending のまま残ることはありません。開始元の pending エントリーが存在する間は、exec ループが毎ターン完了したレポートを受け取る（`TakeBackgroundReport`）か、再開時に `LoadResumeMessage` がそれらを持ち込みます。開始元のタスクが終了した後は、`SettleBackground` がジョブ全体の完了を待ち、終了処理中としてマークし、follow-up 出力を各 leg の log に追記し、`objective`、`next`、レポート、開始元のタスク id を持つ新しいタスクとして実行して、follow-up 完了後に log ファイルを削除します。TUI は `background_cancel` IPC フレームで単一の leg をキャンセルします。
- **`agents/decision`**：`Ready` と `Request` は設定済みの decision model を解決してリクエストテキストを準備し、`Decide` は 3 秒のタイムアウトで 1 回呼び出し、`Batch` は大きな入力をサイズと質問数で分割し、`Confident` は 0.7 以上の回答を採用します。decision model が未設定または呼び出しが失敗した場合、各呼び出し元は従来の動作を維持します。`Unrelated` はある内容がリクエストに関係するかを判断し、`Withhold` は 16,384 文字の下限を加え、1 つの session で特定のタスクを保留するのは最大 1 回までとします。`fetch_page`、`read_files`（16,384 文字未満のファイル。それより長いファイルはブロックごとに判断）、`read_history(target=chat, mode=read)` はこれらを使い、リクエストに無関係な内容がメインモデルに届かないようにします。推奨モデルは `typesafe@jev-latest`（TypeSafe の Jev）です。
- **重複ガード、適応温度調整、小型モデル向けプロンプト、接続切断リトライ**：同一のツール呼び出しにはキャッシュ内容ではなく競合エラーを返して重複回数を加算し、`repeatLimit = 5` でループを打ち切ります。類似の `run_command` 呼び出しは正規化トークンの Jaccard 類似度（`>= 0.75`）と参照ファイルのダイジェストで検出します。重複に応じてサンプリング温度を段階的に引き上げ（`isSmallModel` で判定される 100B 未満モデルには専用しきい値を適用）、100B 未満モデルには簡潔な `system_prompt_small.md` を使用します。接続切断（`ECONNRESET`、`EPIPE`、`io.ErrUnexpectedEOF`）はタイムアウトリトライ経路で同一モデルを再試行し、ターン内の `ReasoningContent` は必要な provider のために保持した上で `DBSessionHist` へのインデックス前に除去します。
- **エラーメッセージ**：すべてのエラーは `internal/utils/msg` の `New` / `Wrap` / `Trace` を通して `[Label] target: reason` の形式で構築されます。ラベルは `Invalid`、`Not found`、`Denied`、`Conflict`、`Limit`、`Unavailable`、`Timeout`、`Upstream`、`Canceled`、`Internal` に限られ、ラップする層は最も内側のラベルを保持するため、Agent と log がカテゴリを直接判別できます。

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

組み込みツール、生成された script ツール、インストール済みの extension、MCP ツールは 1 つのレジストリを共有します。すべてのツールは名前順に並べられます。ツールペイロードが完全なスキーマを持つのは `find_tools`、`run_tool`、`run_command`、`read_guides`、`write_todo`、`ask_user`、`read_files`、`write_file` のみで、その他のツールは毎ターン注入される TurnContext に名前だけが列挙されます。それらのスキーマはツールペイロードに書き戻されるのではなく `find_tools(mode=search)` のツール出力として渡され、呼び出しは `run_tool(name, args)` を経由します。これにより、シリアライズされたツールブロックは session 全体を通じてバイト単位で同一に保たれ、プロンプトキャッシュが維持されます。`claude-code` と `agy` provider には `run_tool` がありません。すべてのツール名と、同じ事前読み込みツール（`configs.PRELOAD_TOOLS`）の完全なスキーマを受け取ってそれらを直接呼び出し、その他のツールは `find_tools` がスキーマを返した後に名前で呼び出します。`find_tools` が事前読み込みツールを返すことはありません。実行前に、executor は denied path と機密パス、コマンドポリシー、確認要件、引数の検証、`run_command` に対するシェル AST 検証、OS サンドボックスをチェックします。コマンドはネットワークを拒否した状態で実行されます。ホストへの接続が必要な呼び出しは `network: true` を設定し、これにより確認が発生し、読み取り専用の allowlist はスキップされます。Command network をオフにしている場合（`command_network_disabled`、`/config` → Command network、デフォルトはオン）、`network: true` は確認前に拒否され、出力が `configs/jsons/network_error.json` に一致する `network: false` の失敗は、そのスイッチが原因であると報告されます。argv `['sudo', ...]` と `sandbox: false` はシステムパスワードによる確認の後にサンドボックス外で実行され、`rm` は代わりにファイルをゴミ箱へ移動します。ツールの確認は次の順で決まります。機密パスの読み取りは常に確認し、現在の実行に対する allow-all は確認をスキップし、`restore_file(mode=restore)` と破壊的なモード（`mode=remove`）は常に確認し、URL に対する `open_file` は常に確認し、読み取り専用のツールと読み取り専用のコマンドはスキップし（`write_skill`、`write_tool`、`write_hook` は免除されません）、最後にユーザーの allow-list を照合します（`~/.config/agenvoy/allow_tool` のみで作業ディレクトリは読まず、エントリーは `name` または `name(argGlob)` と記述します。TUI の `/tool` コマンドとダッシュボードの Feature → Tools タブで、その中の script ツールを切り替えられます。ただし `tool.json` で `always_allow` を設定したものは除きます）。通常のツール確認では、その特定のツール呼び出しを許可するかを尋ねます。制限パス、`sudo` コマンド、`sandbox: false` コマンドは、チャンネルが対応していればさらにシステム認証が必要で、これはどの権限モードでも同じです。`run_command` の確認（フォアグラウンドまたはバックグラウンド）には、session 履歴なしの 1 回の呼び出しで dispatcher モデルが生成した 1 文の説明が付きます。読み取り専用の `run_command` 呼び出しは確認をスキップし、並行して実行されます。拒否時の選択肢は 3 つです。その呼び出しをスキップする（Agent への理由を任意で付けられます）、タスクを中止して pending エントリーを保持する、またはキャンセルしてエントリーを削除する、のいずれかです。denied path と設定された denied command は即座に拒否されます。denylist に含まれないコマンドは allowlist の失敗ではありませんが、通常の確認フローに入ることはあります。

ファイルツールは共通の境界チェックを通してパスを解決します。`find_files` はディレクトリ一覧、ファイル名の glob、正規表現による内容検索に対応しています。glob の結果は更新日時の新しい順に並びます。検索はページングされます。`output=files` は一致した各パスとその一致数、最初の 5 件の一致の行番号を返すため、精度の高いクエリならそのまま `read_files` に進めます。`output=content` は一致した行を返し、任意で `context_lines` を付けられます。`multiline` は正規表現をファイル全体に対して照合し、`.` が改行をまたぐ一方で `^` と `$` は引き続き行にアンカーします。シリアライズされた結果の上限は 128 KiB です。`read_files` はテキストと対応するドキュメント、画像、音声／動画形式をバッチで処理し、テキストはデフォルトで 2048 行ずつページングして読み取ります。`write_file` はファイルの書き込みとパッチを行い、`mode=remove` では 1 つのファイルを退避させます。`restore_file` は記録されたバージョンを一覧表示するか最新のものをディスクと比較し（`mode=list|read`）、記録されたバージョン、またはあるタスクが触れたすべてのファイルを元に戻します（`mode=restore`）。削除と復元では常に確認が発生します。プレーンテキストファイルでは、`lines` が指定した行の前後それぞれ `context_lines` 行（デフォルト 64）を読み取り、重なるウィンドウをマージし、省略したテキストを `...` の行で示します。1 回の呼び出しで同じパスを複数回指定でき、その結果は順に連結されます。decision model が設定されている場合、16,384 文字未満のファイルは全体で判断されて無関係なら保留され、それより長いファイルはブロックごとにフィルタリングされて、無関係な連続部分は行範囲マーカーに置き換えられます。`full: true` でフィルタをスキップします。`write_file` はマーカーが残った内容を拒否するため、書き直しで Agent が見ていない行が失われることはありません。`write_file` は write、patch、remove のモードを提供し、必須の `mode` で選択します。既存ファイルの書き込みやパッチには、同じ実行の中で事前に `read_files` がその更新日時を記録しており、かつディスク上の更新日時が変わっていないことが必要です。書き込みに成功するとこの記録が更新されるため、連続したパッチで再読み込みは不要です。パッチのアンカーが完全に一致しない場合は、カーリークォートをストレートクォートとして扱って再試行し、置換内容はファイルのカーリークォートのスタイルを維持します。ファイルの変更は、利用可能な場合 SQLite の履歴に記録されます。履歴の記録に失敗しても完了したファイルシステムへの書き込みは取り消されず、呼び出し元に報告されます。長文の成果物は `write_result` を経由し（内容が `<!DOCTYPE html>` または `<html>` で始まる場合は HTML、それ以外は Markdown）、作業ディレクトリではなく設定された出力ディレクトリ（`output_dir`。デフォルトは `~/Downloads`、そのフォルダが存在しない場合は `~/.config/agenvoy/download`）に書き込みます。HTML はまず QuickUI のマウント、インラインスクリプトの構文、テンプレートバインディング（QuickUI が評価しない `{{ }}` と `:if` の式を含む）について検証され、失敗があれば書き込まずに問題の一覧を返します。ユーザー向けに作成されたその他のファイルも、リクエストで場所が指定されていなければここに置かれます。`run_command` はプロセスの終了を待つため、ファイルウォッチャーを起動するコマンド（`--watch`、`chokidar`、またはそれを起動する package script。`sh -c` と `package.json` を経由するものも追跡します）は実行前に拒否されます。それらや長時間かかるものは `background: true` で実行します。これは即座にタスク id を返し、出力とともにタスクを再開します。出力は常に監視されます。エラーキーワード（`keywords`。組み込みのデフォルトリストあり）に一致する行があると、コマンドの実行を続けたまま直近の出力とともにタスクを再開します。decision model が設定されている場合は、無害な一致と前回の報告の繰り返しが先に除外されます。実行中の出力は、コマンドが終了するまで `sessions/<id>/background/<task>.log` に書き込まれます。長時間の subagent leg も同様に `invoke_subagent` の `background: true` を経由します。どちらも TUI からのリクエストにのみ提供され、auto モードでは提供されません。decision model が設定されている場合、`search_web` はリクエストに無関係な結果を除外し、`fetch_page` はキャッシュ前に markdown からページの装飾部分を取り除き、配信時（新規取得でもキャッシュでも）には短いページを全体で判断し、長いページをブロックごとにフィルタリングし、リクエストに関係する部分がなければページを保留します。リアルタイムのデータに存在しないツールが必要な場合、Agent はまず `read_public_apis` でキー不要の公開 API を探し、`http_request` で呼び出します。script ツールを構築・テストして保持するのは、適合する API がない場合か、ユーザーが提供した API にキーが必要な場合のみです。Web Search とファイル検索はリアルタイムまたはローカルのデータを直接提供します。RAG には組み込みツールがなく、外部の MCP server から提供されます。

Skill は固定の順序でスキャンされ、同じ名前では最初に見つかった Skill が採用されます（作業ディレクトリからは何も読みません）。順序は `~/.config/agenvoy/skills/.system`、`~/.config/agenvoy/skills/.system_design`、`~/.config/agenvoy/skills`、その後 `~/.claude`、`~/.codex`、`~/.opencode`、`~/.copilot`、`~/.agents` の skills です。`config.json` の `skill_source_disabled` で個別のソースを無効にできます。スキャン対象ディレクトリ内のその他のドットフォルダはスキップされます。`.system` は `make app` または `make dev` のたびに `extensions/skills` から再構築されます。`.system_design` には、TUI の `/skill` コマンドが `github.com/agenvoy/skill-<name>` から clone（チェック時）または削除（チェック解除時）する公式 Skill が置かれるため、再構築で消えることはありません。どちらのフォルダの Skill もソースを `system` として報告し、ダッシュボードからは削除できません。Agent 内部では、`~/.config/agenvoy/skills` への書き込みは `write_skill`（write、patch、remove、またはバイナリファイルを含む skill ディレクトリ全体の copy）を通してのみ行われます。trust 済みの skill に触れる書き込みは、その skill を `trust_skill` から外し、`/skill` で再度 trust するようユーザーに伝えます。`/<name>` で Skill を起動すると、合成された `run_skill` 呼び出しが追加され、そのツール結果に実行ルールと解決済みの SKILL.md が含まれます。system prompt は Skill の有無にかかわらず同じであるため、Skill 実行と通常のチャットを切り替えてもプロンプトキャッシュは維持されます。compact とモデル切り替えはツール履歴をクリアするため、Skill の内容もそれとともに消えます。残りのステップは todo リストが引き継ぎます。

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

Skill、script tool、フックは同じ流れで作成されます。エージェントは対応するガイド（`skill_generate`、`tool_generate`、`hook_generate`）を読み、`write_skill`、`write_tool`、`write_hook` で書き込みます。write、patch、`write_skill(mode=copy)` は書き込み直後にプロセス内で形式を確認し（`SKILL.md` は `skill.Validate`、ツールディレクトリは `toolAdapter.Validate`、フックスクリプトは `hook.Validate` で、後者はサンドボックス内で構文チェックも行う）、結果に `valid: <path>`、または `invalid: <path>` とすべての問題を付けます。独立した validate モードはなく、エージェントはユーザーに確認せず valid になるまで patch で修正します。`SKILL.md` 以外の skill ファイルは確認しません。その後コードを 1 回実行します。skill のスクリプトは `run_command`、ツールとフックは `test_script` で実行します。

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

すべてのリクエストは session に属します。session ID のプレフィックスはその起点を示し、`cli-`、`chat-`、`tg-`、`dc-`、`temp-` のいずれかです。session の設定、トークン使用量（`claude` と `claude-code` では、他の provider がキャッシュされていない入力を報告する方法に合わせ、入力にキャッシュ書き込みを含めます）、action history、ファイル履歴は SQLite（`history.db`）に保存されます。session ディレクトリにはメッセージ、サマリー、`action.log`、pending の質問が保存されます。アクティブなタスクは ToriiDB に短命の `action:<session>:<task>` マーカーを公開し、実行中はそれを更新し続けるため、pending 一覧には実際に再開できるタスクのみが表示されます。pending リクエストには 2 つのルーティングキーがあります。`Origin` はリスナー（CLI/TUI、Web、Telegram、Discord）を選び、`DeliverTo` はプロンプトと結果を受け取る session ウィンドウを選びます。TUI の接続は、自身が開始した実行で発生したプロンプトのみを受け取り（実行が持つウィンドウハッシュで照合）、複数の TUI を開いていても互いのプロンプトを見ることはありません。その他の起点からの実行（たとえば `cli-` session 上のスケジュール）にはリスナーがなく、タイムアウトして pending に移る経路をたどります。subagent は自身の session で実行されますが、親の origin を継承し、確認と `ask_user` のプロンプトを親 session に返します。TUI から発生した `ask_user` はインラインで尋ねられ、実行は継続します。その他のすべての起点では実行が停止し、その状態が pending エントリーに書き込まれます（ツール引数は 4 KiB、結果は 32 KiB に制限され、先頭 3/4 と末尾 1/4 を保持します）。後の回答でそこから再開します。タスクは session ごとの並行実行スロットを奪い合う前に登録されるため、待機中の作業も可視でキャンセル可能なままです。ユーザーによるキャンセル（TUI のキャンセルまたは `ctrl+c`、**Abort task**、キャンセル API）はタスクの pending エントリーを破棄します。一時停止やその他の中断は実行を止めますが、エントリーは再開可能なまま保持されます。スケジューラーは、定期実行または単発の scheduler Skill を `app.RunSkill` / `exec.Stream` 経由でトップレベルタスクとして直接実行します（`AllowAll` を有効にし、管理系および TUI 専用ツールを除外するため、subagent 制限や 30 分タイムアウトなしで `invoke_subagent` をディスパッチできます）。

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

daemon はランタイム設定の読み込み、ToriiDB の初期化、古い実行中マーカーのクリア、SQLite 履歴データベースと使用量テーブルのオープンを、この順に行います。続いて STT 文字起こしを設定してチャットツールを登録し（画像と音声の生成を含むその他の組み込みツールは、各プロセスの package init で登録されます）、Web アセットを同期し（各ダウンロードは `page/vendor.json` の `sha384` と一致する必要があり、一致しなければ書き込まずに同期を中止します）、サンドボックスを確認し、subagent と Skill スキャナーを登録します。その間、MCP server はバックグラウンドで非同期に接続します。次にスケジューラーと 2 つのシステム cron（15 分ごとのサマリー、30 分ごとの session クリーンアップ）、config と session のウォッチャー、Telegram / Discord を起動します。最後に Web の確認リスナーを登録し、IPC socket を開き、HTTP API（read-header タイムアウト 10 秒）を起動します。ダッシュボードはバイナリに埋め込まれ `/` から提供されます。開発中は `AGENVOY_PAGE_DIR` を使うとディスクから読み込みます。ダッシュボードの文言は `GET /v1/i18n` から取得し、`reply_lang` に応じて `configs/jsons/locale/i18n` の 16 個の辞書から 1 つを選びます（`auto` はブラウザの言語に従い、欠けているキーは英語にフォールバックします）。HTTP API は `127.0.0.1` と `[::1]` で待ち受けます。LAN access が有効な場合（`lan_access_enabled`、`/config` → LAN access、デフォルトはオフ）、`app.SyncLANListeners` はすべてのプライベートまたは IPv4 リンクローカルのインターフェースアドレスのポート 17989 でも待ち受け、config ウォッチャーによって即時にオン・オフが切り替わります。`lan_allowlist` を設定すると、すべてのルートの前に `lanAllowed` が実行され、リストにない loopback 以外の接続元を拒否します。続いてすべてのルートは `hostOnly` を通過します。これは `Host` として `localhost`、`127.0.0.1`、`::1`、または LAN access が有効な場合はそれらのインターフェースのサブネット内の IP リテラルのみを受け付けます。それに加えて、`localhostOnly()`（loopback のピア、LAN access が有効な場合はそれらのサブネットも含む）が、session 管理、モデルルーティング / tier / 優先順位、provider と認証情報、MCP 設定、ロール（`/v1/roles`、`/v1/role/*name`、`/v1/role`）、script ツール（`/v1/tools`、`/v1/tool/*name`、`/v1/tool/allow`）、Skill、hook、スケジュール、allowlist、ランタイム設定、ファイル、使用量、チャンネル、音声、エラーメモリ、daemon log、システム更新を保護します。Agent 実行（`/v1/send`）、確認、キャンセル、pending タスク、session 一覧、モデル一覧（`/v1/models`）、バージョン、`/v1/i18n`、SSE log、`/v1/mcp/tools`、ダッシュボードの静的アセットは保護されません。ダッシュボードの System タブには Command network、Hook network、LAN access、LAN 許可リスト（`/v1/config/security`）のための Security セクションと、Computer use と App decompiler（`/v1/config/computer_use`、`/v1/config/ghidra`）のためのサードパーティ拡張機能セクションがあり、実行中のバージョンを GitHub の最新リリースと比較し、`agen update` を実行するターミナルを開くことができます（macOS では Terminal.app、WSL ディストリビューションへは `cmd.exe`、Linux ではターミナルエミュレーター）。Telegram と Discord は daemon 側から接続を開始するため、必要なのはそれぞれの bot トークンのみです。**v0.34.4** 以降、これらのチャンネルではデフォルトの「音声入力から音声出力へ」のループが一時停止されています。STT/TTS ツールは引き続き音声ファイルを生成し、どちらのチャンネルにも送信できます。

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

Agenvoy は公式の `go-sdk` クライアントを通して stdio または streamable HTTP で外部 MCP server に接続し、カタログが変わるとツールを更新し、server instructions を Agent の system prompt に追加し、OAuth サインインを完了してトークンと client id を keychain に保存できます。プリセットのコネクタ（GitHub、Notion、Linear、Stripe など 12 のホスト型サービス。`configs/jsons/mcp_connectors.json`）は、1 回の OAuth ログインでホスト型 server を追加します。GitHub には同梱の OAuth クライアント、その他には client ID metadata document を使います。Agent は `write_mcp` を通して server の追加、パッチ、削除、再接続を自分で行えます。Computer use は CuaDriver を stdio server `cua-driver`（`<絶対パス> mcp`）として登録し、バイナリがなければ先に固定されたリリースを SHA-256 で照合してインストールします。Linux では `--legacy-mcp` と Wayland 対応で起動し、`mcp/linux_desktop.go` が KDE と GNOME 45–49 のウィンドウキャプチャを設定します。Agent は `computer_use` ガイドに従ってバックグラウンドで操作し、バックグラウンド入力が失敗した後にのみ前面に切り替えます。 App decompiler（`runtime/ghidra`）はもう一つの任意の拡張機能です。必要に応じて Homebrew で Ghidra をインストールし（Linux では Homebrew 自体も）、埋め込みの script ツール `ghidra_analyze` を `~/.config/agenvoy/tools/.system` に書き込みます。`ghidra_enabled` がオンの間は daemon の起動時に書き直されます。`runtime/extension` が TUI（IPC 経由）とダッシュボードの両方に対して名前で切り替えを行い、インストールは daemon のバックグラウンドジョブとして動作し、`runtime/install` を通じて手順、最新の出力、経過時間を報告します。逆方向では、stdin を端末以外にして `agen` を実行すると、Claude Code、Codex、OpenCode、その他の MCP 互換クライアント向けに MCP server を提供します。これは Agent のツールレジストリを共有せず、Agent も実行しません。公開するのは `script_*` と `ext_*` ツール、および `tool_generate_guide`、`read_public_apis`、`list_tools`、`write_tool`、`test_script`、`store_secret` のみで、クライアントは公開 API を探したり、生成ツールを構築して呼び出したりできます。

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

- ダッシュボードと HTTP API は、LAN access がコンパイルに含まれ（`make app ENABLE_LAN=1`、build tag `lan`）かつ有効化されていない限り、`127.0.0.1` と `[::1]` でのみ待ち受けます。すべてのルートが `Host` ヘッダーをチェックするため（`hostOnly`）、DNS rebinding を行うページが自身のドメイン経由で到達することはできず、管理用ルートはさらに `localhostOnly()` ガードを通過します。通常のブラウザやチャットボットの利用でホストが公開されることはありません。LAN access が有効な場合、プライベートサブネット内のデバイスはパスワードなしで API と管理用ルートに到達できますが、制限付きの承認（システムパスワード）は引き続き loopback からのみ受け付けます。 `lan_allowlist` を設定すると、すべてのルートでリスト内の IP と CIDR 範囲だけに絞られます。
- Telegram と Discord はローカル daemon からの外向き接続を使い、bot トークンのみを必要とします。
- denied path と denied command は即座に拒否されます。`configs/jsons/denied_path.json`（`~/.config/agenvoy` 配下の `.store`、`.telegram`、`.discord`、ブラウザプロファイル、メールとパスワードのストア、他の CLI の認証情報）は常に `denied_path` にマージされます。`~/.config/agenvoy` のその他の部分は読み取り専用です。読み取りはできますが、書き込み、移動、削除はできず、これは `boundary.ResolveWrite` でもサンドボックス内（macOS の `deny file-write*`、Linux の読み取り専用 bind）でも同様です。実行中の `agen` 実行ファイルも同様に読み取り専用であり、サンドボックス内のコマンドが、次回起動時にサンドボックス外で実行されるバイナリを差し替えることはできません。最も深いルールが優先されるため、組み込みの `configs/jsons/writable_path.json`（`~/.config/agenvoy/download`）は書き込み可能なままで、どちらのリストも `config.json` から拡張することはできません。これらのパスルールは `config.json` の他の部分より先に読み込まれるため、そのファイルが破損していても有効です。Linux では、存在しない、またはシンボリックリンクである denied エントリーは `bwrap` の bind から除外されます。そのため Agent が自身のゲートを緩めることはできません。Agenvoy 自身の書き込み（`write_skill`、`write_tool`、`write_hook`、設定）はプロセス内でサンドボックスと境界の外で実行されます。`$HOME` 内の機密パスには確認が必要です。`$HOME` 外でのファイルツールの読み書き（`read_files`、`find_files`、`write_file`、`restore_file`、`open_file`）、`sudo`、`sandbox: false` にはさらにシステムパスワードが必要です。承認の範囲はその session と、要求されたパスまたはバイナリに限られます。`read_files` と `find_files` は、go-pkg の読み取り可能リストにあるシステムとパッケージの場所、および `readable_path` のエントリーをプロンプトなしで読み取ります。
- hook スクリプトは `run_command` と同じ OS サンドボックスで、30 秒の制限付きで実行されます。Hook network をオフにしない限り（`hook_network_disabled`、`/config` → Hook network、デフォルトはオン）ネットワークは許可され、オフの場合は `network_error.json` に一致する失敗がそのスイッチを案内します。
- 確認は 3 つの信頼レベルに従い、`toolCall` で呼び出しごとに決まります。
  - `⏸ safe` は、すべての書き込み、コマンド、読み取り専用でないツールの前に確認します。
  - `⏵⏵ auto`（作業ディレクトリが `~/.config/agenvoy` 外にある `$HOME` の機密でないサブディレクトリである間のみ。`filesystem.WorkDirAllowsAll` で判定し、TUI の開始モードもこれで決まります）と **Yes, allow this turn**（`allowTurn`。作業ディレクトリを問わず、pending エントリーに保存されます）は、すべてのツールを実行します。3 つのケースはまず decision model に渡されます（`unsafeByDecision`）。`$HOME` 内だが作業ディレクトリ外を対象とする書き込みとコマンド（`boundary.OutsideWorkDir`）、機密パスに触れる書き込みとコマンド、そして不可逆なコマンド（`isIrreversibleCommand`。Claude Code の auto mode がデフォルトでブロックするものに合わせており、allow ルールでスキップされることはありません）です。確信度の高い低影響の回答であれば呼び出しを実行してそのパスを付与し（`boundary.Grant`）、それ以外は decision model がない場合や呼び出しが失敗した場合も含め、確認します。`$HOME` 外のパス、`sudo`、`sandbox: false` には引き続きパスワードが必要です。
  - `⚠ trust` モード（TUI の `Shift+Tab`、Web UI のモードタグ、または `/v1/send` の `mode: 2`。`ExecuteMeta.Trust` で渡され、pending エントリやバックグラウンドジョブには書き込まれません）と trust 済みの skill・スケジュール（`~/.config/agenvoy/trust_skill` のみでスケジュールは `scheduler/<name>` として保存、作業ディレクトリは読みません。レガシーの `allow_skill` ファイルは初回読み取り時に改名されます。リクエストがその skill やスケジュールを実行する場合のみ）は、`TrustCtxKey` で実行をマークします。すべての読み書きが通過してそのパスが付与され、これには `$HOME` 外のパス、機密パス、不可逆なコマンドも含まれ、decision model は呼び出しません。`sandbox: false` も実行され、`sudo`（`RestrictedRunCommand` から）のみが引き続きパスワードを求めます。subagent はこの context 値を継承します。
  - subagent は作業ディレクトリに限定されません。denied path と denied command はどのレベルでも拒否されます。
- `write_file` による既存ファイルへの書き込みとパッチは、同じ実行の中でそのファイルに対する `read_files` が成功した後でなければならず、その後にファイルの更新日時が変わっていれば失敗します。新規ファイルには事前の読み取りは不要です。この鮮度チェックはパス境界と権限チェックを補完するものであり、それらに代わるものではありません。
- コマンド実行はシェル AST 検証を経てサンドボックス化され（macOS では `sandbox-exec`、Linux では `bwrap`）、ネットワークは拒否されます。ネットワークが開かれるのは呼び出しが `network: true` を設定した場合のみで、auto mode 以外では確認が必要で、Command network がオフの間は即座に拒否されます。`$HOME` 外に書き込むコマンドは、その呼び出しで `write_paths` によりパスを宣言します。root が必要なコマンドは argv `['sudo', ...]`（sudo のフラグなし。`sh -c` 内では不可）を使い、サンドボックス外で `sudo -n` として実行され、キャンセルは `sudo` を通して SIGTERM として中継されます。どちらもシステムパスワードで承認されます。付与できるパスのないサンドボックスによるブロックは、`sandbox: false` で再実行するようヒントを返します。script ツールのサンドボックスは、ネットワークを有効にしたまま `$HOME` 配下に書き込みます。サンドボックスを起動できない場合（`bwrap` がない、または Ubuntu 24.04 のように AppArmor がブロックする場合）、コマンドと script ツールはサンドボックスなしで実行されるのではなく、`[Unavailable] sandbox:` と理由を付けて拒否されます。
- TUI はイベント、確認画面、履歴、ログを描画する前に制御文字を取り除く（`tui/clean_text.go`）ため、外部のテキストがターミナルに命令を送ることはできません。
- `app.Send`（`/v1/send` と `agen -p` の実体）は、リクエストが `enable_edit` を設定した場合、Web の確認リスナーが開いていない場合、または `agen -p` の下では（常に）、API auto mode で実行されます。確認は一切行わず、`enable_edit` / `--allow-edit` が true でない限り読み取り専用で、実行が `agen -p --skip-sandbox` でもリクエストが `mode: 2`（trust）でもない限りサンドボックス内に留まり（`$HOME` 外のパス、`sudo`、`sandbox: false` は不可）、`ask_user`、`store_secret`、バックグラウンドツールを除外し、承認が持ち越されないよう各リクエストの開始時に session のパス付与をクリアします。ブロックされた呼び出しは、それを許可するフラグとともに拒否されます。リクエストの `mode`（`0` は safe、`1` は auto、`2` は trust）が `ExecuteMeta.AllowAll` / `Trust` を決めます。`--skip-sandbox` がターミナルにのみ存在するのは、サンドボックス化されたプログラム（hook、script ツール、`network: true` のコマンド）が loopback API に到達できるためです。`mode: 2` は HTTP からもサンドボックスを解除できるため、サンドボックス内のプログラムを含むあらゆる loopback の呼び出し元がそれを行えます（受け入れ済みのリスク）。
- loopback でも LAN access サブネットの IP でもない `Origin` を持つ書き込みリクエスト（`POST`、`PUT`、`PATCH`、`DELETE`）は拒否され、`/v1/send` は JSON の body のみを受け付けるため、Web ページが実行を開始することはできません。
- `GET /v1/file` は denied path と機密パスを拒否し、呼び出し側による上書きはありません。OS のオープナーを起動する `GET /v1/file/open` は loopback 接続のみ（LAN 接続も拒否）、かつ `Sec-Fetch-Site` が `same-origin`、`none`、または未送信の場合のみ受け付けます。origin チェックは書き込みメソッドのみが対象で、そうしなければ任意のページの `<img src>` で起動できてしまうためです。機密パスまたは `reveal=true` の場合は、代わりに格納フォルダーを開きます。 2 つの OAuth ログインストリーム（`GET /v1/provider/:provider/oauth`、`GET /v1/mcp/oauth`）にも同じ `Sec-Fetch-Site` チェックが適用されます。
- `http_request` は loopback とプライベートアドレス（`100.64.0.0/10` を含む）を、接続時（解決されたすべての IP）とリダイレクトのたびに拒否するため、許可されたホスト経由のリダイレクトでも DNS rebinding でもそこには到達できません。`net_white_list` のホストは対象外です。
- ツール出力内のシークレットは、モデル、log、履歴に届く前に形式に基づいてマスクされます（`internal/utils/secret`、ルールは `configs/jsons/secret_patterns.json`）。結果とエラーは `toolregister.Dispatch` で、ストリームされる進捗は `secret.Stream` で、バックグラウンドレポートも同様です。`write_file` と `run_command` は、daemon が生成したマスク値を含む引数を拒否します。
- provider や MCP の OAuth トークンを含む認証情報は、リポジトリではなく OS の keychain（macOS Keychain、Linux では `secret-tool`）に保存されます。`secret-tool` が失敗した場合はモード 0600 の `~/.config/agenvoy/.secrets` にフォールバックし（daemon log、生成された音声と画像も 0600、バックグラウンドの log ディレクトリは 0700）、どちらにもない場合に限り、最後の手段として同名の環境変数を読み取ります。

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
