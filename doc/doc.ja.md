# Agenvoy の設定方法：Ollama でのローカルLLMの利用、タスクの予約、MCPサーバーの設定

最終更新：2027-01-01

> [README](./README.ja.md) に戻る

## 前提条件

- macOS または Linux。Windows は [WSL](#windowswsl-経由) 経由、Android は内蔵の Terminal または Termux の Ubuntu 経由
- モデルプロバイダーの認証情報が少なくとも 1 つ
- 任意：Telegram / Discord の bot token。STT、TTS、画像生成にはそれぞれ対応するモデルと認証情報が必要
- ソースからのビルド：Go 1.26.12 以降と C ツールチェーン

## インストール

### 公式インストーラー

```bash
curl -fsSL https://agenvoy.com/scripts/install.sh | bash
agen
```

### Windows（WSL 経由）

通常権限の PowerShell で実行します：

```powershell
irm https://agenvoy.com/scripts/install.ps1 | iex
```

スクリプトは WSL を有効にし、Ubuntu をインストールして[公式インストーラー](#公式インストーラー)を実行します。再起動が必要な場合は、再サインイン後に自動で続行します。以後は Windows にサインインするとバックグラウンドで起動し、デスクトップの **Agenvoy CLI** ショートカットからターミナル画面を開けます。

### Android

Android 15 QPR2 / 16 以降で内蔵の Terminal がある場合（Pixel、Galaxy Z Flip 7 など）：**開発者向けオプション → Linux 開発環境**を有効にし、`curl` をインストールしてから[公式インストーラー](#公式インストーラー)を実行します：

```bash
sudo apt update && sudo apt install -y curl
```

その他のデバイス：Termux で `proot-distro` を使って Ubuntu をインストールし、ログインします：

```bash
pkg install proot-distro
proot-distro install ubuntu
proot-distro login ubuntu
```

続いて `curl` をインストールし、[公式インストーラー](#公式インストーラー)を実行します：

```bash
apt update && apt install -y curl
```

### ソースからビルド

```bash
git clone https://github.com/pardnchiu/agenvoy.git
cd agenvoy
go build -tags fts5 -ldflags "-X github.com/pardnchiu/agenvoy/internal/runtime.CurrentVersion=dev" -o agen ./cmd/app/
./agen
```

`CGO_ENABLED=1` が必須です。`mattn/go-sqlite3`（FTS5）には pure-Go の経路がありません。

### Makefile を使う

```bash
make app
```

| ターゲット | 内容 |
| --- | --- |
| `make app` | デーモンを停止 → ビルド（`HEAD` がタグ上にあればそのタグ、なければ `(dev)` をバージョンとする）→ `~/.local/bin/agen` にインストールし、内蔵 skill を再構築 → デーモンと TUI を起動 |
| `make app ENABLE_LAN=1` | 同上。さらに LAN access を組み込む（build tag `lan`） |
| `make dev` | `make app` と同じだが、フロントエンドを `../agenvoy-webui`（`WEBUI_DIR`）から直接読み込むため、変更時の再ビルドは不要。LAN access を含む |
| `make stop` | デーモンを停止 |
| `make update` | 埋め込みの更新スクリプトを実行 |
| `make test` | `go test -v -count=1 ./...` |

- 内蔵 skill は `extensions/skills` から `~/.config/agenvoy/skills/.system` に再構築される
- script ツールは `~/.config/agenvoy/tools` からのみ読み込む。ユーザーのものは `script/`、内蔵のものは `.system/` にあり、同名なら内蔵を優先する
- 内蔵の script ツールは `ghidra_analyze` のみで、[App decompiler](#mcp-クライアント設定) を有効にしたときだけ書き込まれる

### インストールせずに実行

```bash
go run ./cmd/app/
```

## 設定

ランタイムデータは `~/.config/agenvoy/`、認証情報は OS の keychain に保存します。API key や token をプロジェクトのファイルや Git に書き込まないでください。

### 共通の認証情報

| Keychain の項目 | 用途 |
| --- | --- |
| `OPENAI_API_KEY` | OpenAI と OpenAI の音声モデル |
| `CLAUDE_API_KEY`、`XAI_API_KEY`、`DEEPSEEK_API_KEY`、`MISTRAL_API_KEY`、`NVIDIA_API_KEY` | 対応するプロバイダー（`xai` は旧 `GROK_API_KEY` も読み込む） |
| `OPENROUTER_API_KEY` | OpenRouter とその音声モデル |
| `TYPESAFE_API_KEY` | TypeSafe の判定モデル。[TypeSafe Console](https://console.typesafe.ai/keys) で作成 |
| `CLOUDFLARE_API_KEY`、`CLOUDFLARE_ACCOUNT_ID` | Cloudflare。両方必須で、`CLOUDFLARE_GATEWAY_ID` は任意 |
| `TELEGRAM_TOKEN`、`DISCORD_TOKEN` | チャットボット |
| `GEMINI_API_KEY` | Gemini のモデル、音声モデル、音声機能 |
| `OLLAMA-CLOUD_API_KEY` | Ollama Cloud（ハイフンも名前の一部） |
| `COMPAT_<NAME>_API_KEY` | `<NAME>` という名前の OpenAI 互換エンドポイント（任意） |

読み込み順：keychain（service `agenvoy`）→ Linux の `~/.config/agenvoy/.secrets`（`secret-tool` が使えない場合の予備、権限 0600）→ 同名の環境変数。

**API key を使わないプロバイダー**（`/model add` からログイン。制限時間は 10 分、`Esc` でキャンセル）

- `copilot`：device code
- `codex`：ブラウザと device code のログインを同時に提供
- `grok`：ブラウザでログイン。認可コードまたは callback URL を貼り付けられる
- `claude-code`、`agy`（Antigravity）：ローカルの `claude`、`agy` CLI を使う。`PATH` にある場合のみ表示

ブラウザが自動で開くのは GUI がある場合だけです。SSH や GUI のないマシンでは、リンクを別のデバイスで開いてください。

**v1.6.0 以降の xAI プレフィックス**：API key は `xai`（旧 `grok`）、Grok Build OAuth は `grok`（旧 `grok-oauth`）です。`config.json` の既存の名前は自動変換されません。先に `grok@` を `xai@` に、次に `grok-oauth@` を `grok@` に変更してください。

各プロバイダーのモデル一覧は 15 分間キャッシュし、認証情報が変わるとクリアします。

### 音声・画像モデルのルーティング

STT、TTS、画像モデルはそれぞれ独立して設定します：`/model stt`、`/model tts`、`/model image`。`disable` を選ぶと無効になります。

- STT / TTS：OpenAI、Gemini、OpenRouter
- 画像：OpenAI、Codex、xAI、Grok、Gemini、OpenRouter

**v0.34.4** 以降、Telegram と Discord は音声に自動で音声返信しません。`generate_audio` で音声を生成して送ることは引き続き可能です。

### チャットボット連携

Telegram と Discord に対応し、必要なのは bot token だけです。デーモンから接続を開始するため、受信ポートや公開エンドポイントは不要です。

- **認可**：新しいチャットでは検証コード（5 分間有効）の入力が必要。コードはデーモンの log、TUI、設定した `admin` チャットに表示される
- **実行中のメッセージ**：現在のタスクに追加される（グループでは bot への @ が必要）
- **`/new <メッセージ>`**：別のタスクを開始する。添付ファイルも可。Telegram では `/new@<bot>` も使える

その他のプラットフォームは、明確なセキュリティ向上がない限り対応予定はありません。

### ランタイム設定

設定ファイルは `~/.config/agenvoy/config.json` で、手で編集しても保存時に反映されます。`limits` は引き上げのみ可能で、設定値とデフォルト値の大きい方を使います。

| 設定 | デフォルト | 説明 |
| --- | ---: | --- |
| `limits.max_tool_iterations` | `256` | 1 タスクあたりのツール反復回数の上限 |
| `limits.agent_send_timeout_seconds` | `600` | モデルリクエストのタイムアウト（秒） |
| `limits.max_history_messages` | `16` | 保持する直近のメッセージ数 |
| `limits.max_history_bytes` | `4194304` | 履歴メッセージのサイズ上限（バイト） |
| `reply_lang` | `"auto"` | 応答言語。`auto` はユーザーのメッセージに従う。リクエストや skill で別の言語を指定できる |
| `output_dir` | `""` | 場所の指定がない場合の出力フォルダ。空なら `~/Downloads`、それがなければ `~/.config/agenvoy/download` |
| `model_tag` | `{}` | モデルのティア、`{"<model>": "S"\|"A"\|"B"\|"C"\|"pass"}`。[モデルティア](#モデルティア)を参照 |
| `net_white_list` | `[]` | `http_request` が接続できる loopback またはプライベートアドレスのホスト |
| `readable_path` | `[]` | `read_files`、`find_files` が確認なしで読み取れる `$HOME` 外のパス。組み込みのシステム・パッケージの場所に追加される。絶対パスまたは `~/` で始まる必要がある |
| `decision_model` | `""` | `typesafe@<model>` または `openrouter@<model>`。空文字列または `off` で無効。[判定モデル](#判定モデル)を参照 |
| `read_only_command` | `[]` | 追加の読み取り専用コマンド。確認なしで実行する。`bin`、`bin subcommand`、`bin subcommand subcommand` で照合 |
| `command_network_disabled` | `false` | `true` なら `run_command` の `network: true` を拒否。`/config` → **Command network** |
| `hook_network_disabled` | `false` | `true` なら hook のネットワークを遮断。`/config` → **Hook network** |
| `lan_access_enabled` | `false` | `true` なら LAN に API を提供。LAN build でのみ有効。[HTTP API リファレンス](#http-api-リファレンス)を参照。`/config` → **LAN access** |
| `lan_allowlist` | `[]` | LAN から接続できる IP または CIDR。空なら同じネットワークのすべてを許可。無効な項目は飛ばすが、制限は有効なまま。`/config` → **LAN allowlist** |
| `ghidra_enabled` | `false` | `script_ghidra_analyze` を有効化。`/config` → **App decompiler** |

- **`reply_lang`**：`auto`、`en`、`zh-TW`、`zh-HK`、`zh-CN`、`ja`、`ko`、`es`、`fr`、`de`、`pt`、`it`、`ru`、`vi`、`th`、`id`、`ar`、または任意の言語名を指定できる。フォローアップの提案、要約、Web UI の言語もこれで決まる
- **`output_dir`**：`~` を展開し、フォルダを自動で作成する。作成できなければ拒否し、後で使えなくなった場合はデフォルトに戻る
- **Config › System**（Web）：言語、出力フォルダ、更新、Security（ネットワークと LAN のスイッチ）、サードパーティ拡張機能（Computer use、App decompiler）
- **設定ファイルが破損した場合**：組み込みのパスルールは引き続き有効。TUI はリセットするか確認し（`y` で元のファイルを `config.json.corrupt` に改名）、`agen -p` はエラーで終了する

固定の組み込み値：

| 定数 | デフォルト | 説明 |
| --- | ---: | --- |
| `MAX_SESSION_TASKS` | CPU コア数の半分、最低 `3` | セッションごとの並行タスク数。超過分はキューに入る |
| `MAX_CONCURRENT_SUBAGENTS` | 同上 | 同時に実行する subagent の leg 数。超過分はキューに入る |
| `MAX_CONCURRENT_TOOLS` | 同上 | 1 ターン内で同時に実行するツール呼び出し数。超過分はキューに入る |
| `MAX_SUBAGENT_TIMEOUT_MIN` | `30` | subagent のタイムアウト（分） |
| `MAX_RESUME_WAIT_MIN` | `60` | pending が回答を待つ時間（分） |

```json
{
  "limits": {
    "max_tool_iterations": 512,
    "agent_send_timeout_seconds": 900
  }
}
```

### TUI 実行モード

Ollama Cloud を含む 13 のプロバイダーを内蔵し、さらに `claude-code`、`agy`、OpenAI 互換エンドポイントを使えます。

**ローカルとカスタムのエンドポイント**

- `/model add` は Ollama（`http://localhost:11434/v1`）と llama.cpp（`http://localhost:8080/v1`）を自動検出し、**Custom** タブの末尾に表示する
- その他のポートやホストは **Local/Custom** から追加し、URL は `compats` に保存する
- モデル名は `<name>@<model>`（例：`ollama@gemma3:4b`）。旧形式の `compat[NAME]@<model>` は自動で書き換える
- 送信するのは request body と `Authorization: Bearer <key>` のみ。独自ヘッダーが必要なエンドポイントには対応しない。例：opencode Go（`opencode.ai/zen/go/v1`、[2026-09-03 の告知](https://x.com/opencode/status/2095410501400289576)以降 `x-opencode-session` が必要）

**Fast mode**：入力欄が空のときに `Shift+F` を押すと、対応するプロバイダーにより高速なサービスティアを要求します。ヘッダーに `[fast]` を表示し、現在のプロセスでのみ有効です。

### エージェント選択と確認のルーティング

**選択**

- `/<skill_name>` で実行すると、Skill の説明をモデル選択のヒントに使う。`run_skill` で読み込んだ場合はモデルを選び直さない
- スケジュールされた Skill はトップレベルタスクとして実行し、`invoke_subagent` をディスパッチできる
- 100B 未満のモデルには簡潔版の system prompt を使う。`official_guide_enabled` を有効にすると公式モデルガイドを加える（デフォルトはオフ）

**確認**：リクエストの発信元チャネルに返します。TUI 以外の確認は 5 分でタイムアウトし、タスクは pending として残ります。

| 選択肢 | 効果 |
| --- | --- |
| **Yes** | 今回のみ許可 |
| **Yes, don't ask again** | allow rule に追加 |
| **Yes, allow this turn** | このタスクの残りに auto のルールを適用 |
| **No, skip this** | 今回をスキップ。エージェントに理由を伝えられる |
| **Abort task** | 停止して pending を残す |
| **Cancel task** | 停止して pending を削除 |

`run_command` の確認には dispatcher model が書いた 1 文の説明が付きます。10 秒以内に応答がなければ表示しません。

### モデルティア

| ティア | 用途 |
| --- | --- |
| `S` | 最も強力。コーディング、または深さや精度が必要な作業 |
| `A` | ほとんどの作業のデフォルト |
| `B` | 主流の中位モデル |
| `C` | 高速で安価。ツールを安定して呼び出せる |
| `pass` | セッションに指定した場合のみ使用。自動で割り当てず、fallback せず、名指しされても選ばない |

`/model` でモデルに対して `t` を押すか、**Config › Model › Fallback Priority** で設定します。変更は即座に反映されます。未設定なら名前から推定します。例：`claude-opus` は S、`claude-sonnet` は A、`claude-haiku` は B、`*-mini` と `gemma*` / `qwen*` などのオープンモデルは C。

| 作業の種類 | 対象 | ティア順 | reasoning |
| --- | --- | --- | --- |
| `code` | コードの作成、修正、テスト。深さや精度を求める作業 | S>A>B>C | `xhigh` |
| `chat` | 挨拶、短い回答、翻訳 | B>C>A>S | `none` |
| `fetch` | ツールでデータを取得し、そのまま返す | C>B>A>S | `low` |
| `research` | 複数の情報源から集めて結論を出す | S>A>B>C | `high` |
| `work` | 計画、レビュー、執筆、その他 | A>S>B>C | `medium` |

**適用される条件**

- セッションのモデルが `auto` ならこの順序を使う。固定モデルでは順位付けも fallback もしない
- セッションの reasoning が `auto` なら上の表のレベルを使い、結果がなければ `medium`。リクエストで指定したレベルが優先される。新しいセッションのデフォルトは `medium`

**同じティア内の順序**

- サブスクリプション型を優先：`claude-code`、次に `codex`
- 同じモデルに複数のプロバイダーがある場合：`claude-code` → `codex` / `grok` / `agy` → `copilot` → 直接 API → `openrouter`
- 長い入力や `research` では、context window が小さい `copilot` 以外のプロバイダーを優先する
- X 関連のリクエストは `grok` / `xai` を優先する（`x_search` ツール付き、xAI が課金）。その他の Web 検索が必要なリクエストは `agy` を優先する

**失敗時の処理**：同じモデルを最大 3 回再試行してから、順に次へ切り替えます。失敗したモデルのプロバイダーは飛ばし、候補はまず 10 秒のヘルスチェックを受け、最大 4 ラウンドです。

**Context の上限**：`llm-io.agenvoy.com` から取得し（1 時間キャッシュ）、`copilot@` は GitHub API から取得します（24 時間）。未知のモデルは 128K です。80% に達すると compact を開始します。

**Subagent**：各 leg は 1 種類の作業のみを行い、`model` は必須です。未登録または `pass` のモデルは拒否します。`auto` はセッションの固定モデル、dispatcher の順に採用します。`subagent_dispatch` guide は上の表より一段低いティアを勧めますが、コードでは強制しません。レポートは `~/.config/agenvoy/download/temp-<report_name>.md` に書き込みます。

### 判定モデル

選択式の質問に 1 秒未満で信頼度付きの回答を返します。リクエストの振り分けと、メインモデルに送る内容のフィルタリングに使います。

- **プロバイダー**：`typesafe`（`TYPESAFE_API_KEY`）または `openrouter`（`OPENROUTER_API_KEY`）。`cloudflare/clairic`、`respan/span-01*`、`scaledown/classify-1` には対応しない
- **推奨**：`typesafe@jev-latest`（early access）。入力は 10 億 token あたり $42、出力は無料（2026-11-11 の[モデルページ](https://docs.typesafe.ai/models)）。設定手順と実測は [Quickstart](https://agenvoy.com/quickstart) を参照
- **設定**：`/model add` → **API Key** → **TypeSafe** で key を保存し、`/model decision` または **Config › Model** の **Decision** で選択する
- **ルール**：3 秒でタイムアウト。ディスパッチと skill 一覧を除き、信頼度 0.7 以上が必要。失敗時は判定モデルがない場合と同じ扱い

| 用途 | 判定する内容 | 回答がない場合 |
| --- | --- | --- |
| ディスパッチ | 作業の種類、モデルの名指しの有無、直前のリクエストの続きかどうか。dispatcher モデルと同時に実行し、先に有効な回答を返した方を採用 | dispatcher の回答を採用 |
| 監視（`run_command` の `background: true`） | エラーキーワードに一致した出力が本当に失敗か、重複か | 通常どおり報告。30 秒に最大 1 回、最新の出力を最大 8 KiB 添付 |
| `search_web` | 無関係な結果を除外 | すべて保持 |
| `fetch_page` | ページのノイズを除去。20,000 文字以内はページ全体で判定し、それより長ければブロックごとにフィルタリング。1 MiB 超は先頭 1 MiB のみ確認 | ページ全体を返す（最大 1 MiB） |
| `read_files` | 16,384 文字以内はファイル全体で判定し、それより長ければ段落ごとに判定して、無関係な段落を行番号マーカーに置き換える。`full: true` でスキップ | ファイル全体を返す |
| `read_history` | 無関係な run を省く（16,384 文字以上）。2 回目の読み取りでは必ず返す | すべて返す |
| ターンコンテキスト | 関連する skill と要約の項目のみ列挙。適したツールがなければツール作成ガイドを案内 | すべて列挙 |
| セッション要約 | マージ前にノイズの会話と古い項目を除去 | すべて保持 |
| Context 超過 | 不要なツールステップを先に除去。最新のステップと `write_todo` は保持 | 古い順に削る |

実測：[fetch_page](./decision/fetchPage.md)、[read_files](./decision/readFiles.md)。

ディスパッチ時はリクエストと直近 4 件のメッセージ（各 2,048 文字で切り詰め）を受け取ります。続きのリクエストでは前回のモデルと reasoning を引き継ぎます。記録の保持時間は `openai` / `codex` が 30 分、`gemini` が 60 分、その他が 5 分です。

### 権限モード

| レベル | 適用される条件 | 動作 |
| --- | --- | --- |
| `⏸ safe` | 作業ディレクトリが `$HOME` そのもの、`$HOME` の外、`~/.config/agenvoy` の中、または機密パス | 書き込み、コマンド、読み取り専用でないツール、機密パスの読み取りはすべて先に確認 |
| `⏵⏵ auto` | 作業ディレクトリが `$HOME` 配下の機密でないサブディレクトリ、または **Yes, allow this turn** を選択した場合 | プロジェクト内ではそのまま実行し、プロジェクト外は安全ルールで止める |
| `⚠ trust` | 手動で切り替えた場合、または `trust` にした skill / スケジュールで実行した場合 | `sudo` を除きすべて許可 |

`denied_path` と `denied_command` はどのレベルでも拒否します。

- **切り替え**：TUI は `Shift+Tab`、Web UI は入力欄右上のタグをクリック、API は `/v1/send` の `mode`
- **デフォルト**：作業ディレクトリで決まる。Web UI の選択はセッションごとに cookie `agenvoy_mode` に保存する
- **引き継ぎ**：モードは pending とバックグラウンド job に書き込まれ、再開・継続時に使われる。subagent も継承する

**信頼済み skill とスケジュール**

- 設定：`/skill` または `/schedule` → `permission`（TUI）。**Skills** → **Trust** または **Schedule** → **Setting schedule**（Web）
- リスト：`~/.config/agenvoy/trust_skill` のみ。スケジュールは `scheduler/<name>` として記録する
- 適用：リクエストがその skill またはスケジュールで実行される場合。その subagent も含む。`run_skill` で読み込んだものには適用しない
- 取り消し：内容が変更されるか、スケジュールが削除されると自動で外れ、再度 trust が必要
- **内容をすべて確認した skill に対してのみ有効にする**：確認なしで任意のパスに書き込み、不可逆なコマンドを実行する

| 呼び出し | `⏸ safe` | `⏵⏵ auto` | `⚠ trust` |
| --- | --- | --- | --- |
| 読み取り専用ツール、許可リストにある読み取り専用コマンド | 実行 | 実行 | 実行 |
| 作業ディレクトリ内の書き込みとコマンド（`rm` を含む） | 確認 | 実行 | 実行 |
| その他のツール、`network: true` | 確認 | 実行 | 実行 |
| `$HOME` 内の機密パスの読み取り | 確認 | 実行 | 実行 |
| 対象が `$HOME` 内で作業ディレクトリ外 | 確認 | 確認* | 実行 |
| 書き込みまたはコマンドが機密パスに触れる | 確認 | 確認* | 実行 |
| 不可逆なコマンド | 確認 | 確認*。allow rule ではスキップできない | 実行 |
| `$HOME` 外のパス（読み取り可能リストを除く） | パスワード | パスワード | 実行 |
| `sandbox: false` | パスワード | パスワード | 実行 |
| `sudo` | パスワード | パスワード | パスワード |

\* [判定モデル](#判定モデル)があり、確信を持って低影響と判定した場合はそのまま実行し、それ以外は確認します。

実行または承認した後、そのパスはデーモンの稼働中そのセッションで有効です。`download_file`、`generate_image`、`generate_audio` の `output_file` は書き込みと同じルールに従い、相対パスで出力フォルダ内に収まる場合は確認不要です。

**不可逆なコマンド**

- Git：`git reset --hard`、`git clean`、force push、リモートブランチの削除、`gh pr merge`、書き込みを伴う `gh api`
- インフラ：`terraform` / `tofu` / `pulumi` / `cdk` / `kubectl` / `helm` の適用と削除、クラウド CLI の削除 / デプロイ / IAM 変更
- デプロイ：`firebase`、`vercel`、`netlify`、`wrangler`、`fly`、`serverless`
- データ：データベースの migration、破壊的な SQL
- 漏洩とリモート実行：ダウンロードしてインタープリターに渡す、ネットワーク接続とシークレットの読み取りを同時に行う、機密ファイルのアップロード

判定はツールの引数だけを見ており、スクリプト内部の動作は見えません。

### 制限付きパスとコマンド

| 種類 | 範囲 | 処理 |
| --- | --- | --- |
| 禁止 | 組み込みリスト（Agenvoy の履歴とチャネル認可、ブラウザ、メール、パスワードマネージャー、他の CLI の認証情報）と `denied_path`、`denied_command` | 常に拒否。承認しても解除できない |
| 読み取り専用 | `~/.config/agenvoy`（`download` を除く）と実行中の `agen` | 読み取りは可、書き込み・移動・削除は不可。skill は `write_skill` でのみ変更できる |
| 機密 | 鍵と認証情報のファイル、`.git`、`.claude`、シェルの起動ファイル、`.mcp.json`。`sensitive_path` で追加できる | 確認が必要 |
| `$HOME` 外 | システム・パッケージの場所と `readable_path` は確認なしで読み取れる | それ以外はシステムパスワードが必要 |
| 権限昇格 | argv `['sudo', ...]`、`sandbox: false` | システムパスワードが必要 |

- **パスワード**：デーモンが検証し、`sudo` の有効期間中は再度尋ねない。間違えても再試行できる。この確認では **Yes, don't ask again** と **Yes, allow this turn** を提供しない
- **チャネル**：Telegram と Discord ではパスワードを入力できず、このマシンの TUI または Web UI を案内する。LAN のデバイスは Web UI で承認できる
- **`$HOME` 外への書き込み**：エージェントがその呼び出しに `write_paths` を付け、承認後にのみ許可する。対応するユーザー設定はない
- **サンドボックスが制限するのは書き込みのみ**：`run_command` は OS が許可するパスを読み取れる。ただし argv が `$HOME` 外で読み取り可能リストにないパスを指す場合、読み取り専用の許可リストは適用しない
- **サンドボックスを起動できない場合**：`bwrap` がない、または AppArmor がブロックする場合（Ubuntu 24.04 など）、`[Unavailable] sandbox:` で拒否し、設定コマンドを添える。hook はスキップする
- **シークレットのマスク**：ツール出力は `configs/jsons/secret_patterns.json` に従い、前後 3 文字と `********` に置き換える。短い値はより多く隠し、秘密鍵ブロックは全体をマスクする。鍵が必要なコマンドは、同じ `run_command` 内で読み込んで使う（`set -a; . ./.env; set +a; curl ...`）。引数にマスク値が含まれる場合は拒否する

### MCP クライアント設定

`~/.config/agenvoy/mcp.json` に stdio または streamable HTTP server を登録します：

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

- `args`、`env`、`headers` 内の `${VAR}` は展開される。`Authorization` に scheme がなければ `Bearer ` を補う
- その他のフィールド：`env`（stdio）、`auth: "oauth"` と `oauth_client_name`（HTTP）
- ツール一覧が変わると自動で再登録する（通知に加え 60 秒ごとのポーリング）。server instructions は system prompt に加わる
- エージェントは `write_mcp`（`mode=add|patch|remove|reconnect`）で管理できる。追加した stdio server はユーザーの権限でサンドボックス外で動くため、`⏸ safe` では確認が必要

**Connector**：`/connector` または Web UI の **Config › Connector** から、12 のホスト型サービスを 1 ステップで追加できます：GitHub、Cloudflare、Postman、Hugging Face、Notion、Linear、Sentry、Vercel、Supabase、Neon、PlanetScale、Stripe。追加すると OAuth ログインが始まり、削除すると認証情報も消去します。

> **同梱の GitHub OAuth client secret はバイナリから読み取れますが、これは意図した設計です。** デスクトップアプリでは client secret を隠せず、公式の `gh` も[直接埋め込んでいます](https://github.com/cli/cli/blob/trunk/internal/authflow/flow.go)。これだけではユーザーのデータを読み取れず、そのユーザーの認可コードまたは token も必要です。

**Computer use**：[CuaDriver](https://cua.ai/cua-driver) でデスクトップアプリを操作します。

- 有効化：`/config` → **Computer use**、または **Config › System › サードパーティ拡張機能**。macOS と Linux に対応し、WSL には対応しない
- インストール：ない場合や古い場合（Linux）は、固定バージョンをダウンロードして SHA-256 を照合する。上限は 10 分。無効化では server のみを外し、アンインストールはしない
- macOS：「アクセシビリティ」と「画面収録」の権限が必要。`cua-driver permissions grant` を実行する
- Linux：グラフィカルなデスクトップが必要で、なければ `[Unavailable] graphical session` を返す。KDE と GNOME 45–49 の Wayland ウィンドウキャプチャを自動で設定する。GNOME は再ログインが必要な場合がある
- GNOME 50 以降（Ubuntu 26.04、Fedora 44 から）では、現在一時的に正常に使用できない（[GitHub issue #3985](https://github.com/trycua/cua/issues/3985)）
- 動作：ファイル、CLI、API で済むなら GUI に触れない。デフォルトではバックグラウンドで操作し、失敗した場合のみ、先に同意を得て前面に切り替える

**App decompiler**：[Ghidra](https://github.com/NationalSecurityAgency/ghidra) でローカルのバイナリ（ELF、Mach-O、PE、ファームウェア）をリバースエンジニアリングします。

- 有効化：`/config` → **App decompiler** または Web の同じセクション。macOS と Linux に対応し、`python3` が必要
- インストール：`brew install --formula ghidra` をバックグラウンドで実行し、上限は 60 分。macOS では先に Homebrew が必要。Linux では自動でインストールし、システムパスワードを求める場合がある。root では実行できない
- 自前のバージョン：`GHIDRA_INSTALL_DIR` と `JAVA_HOME` を設定する
- 出力：`script_ghidra_analyze` が Markdown レポート（ファイル情報、セクション、インポートとエクスポート、文字列、関数、逆コンパイルした C）を出力する。デフォルトの出力先は作業ディレクトリの `<バイナリ名>.ghidra.md`
- 無効化するとこのツールを削除し、Ghidra は残す

**MCP server として使う**：`agen` の stdin が TTY でないときに起動します。他のエージェントの設定ファイルに書き込めば使えます。Claude Code は `~/.claude.json`、OpenCode は `~/.config/opencode/opencode.jsonc`、Codex は `~/.codex/config.toml` です：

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

### ライフサイクルフック

タスクの決まった時点で実行される Python または JavaScript のスクリプトで、タスクを止めることもできます。

- 場所：`~/.config/agenvoy/hooks/<state>.py` または `<state>.js`。両方あれば `.py` を実行する。作業ディレクトリは読まない
- 管理：エージェントに作成を依頼するか、TUI の `/hook`、Web UI の **Hooks** を使う

| State | 実行タイミング | stdin のフィールド | `success: 0` の場合 |
| --- | --- | --- | --- |
| `before_user_send` | 新しいリクエストの実行前 | `session`、`task_hash`、`input`、`time` | タスクをキャンセル |
| `before_tool_call` | 各ツール呼び出しの前 | `session`、`task_hash`、`tool_name`、`tool_args`、`input_totals`、`output_totals`、`hit_totals`、`time` | その呼び出しは失敗し、タスクは続行 |
| `after_tool_call` | ツール呼び出しの成功後 | 同上に加え `tool_result`、`input_tokens`、`output_tokens`、`hit`、`during_ms` | 結果を保持して理由をモデルに伝え、タスクは続行 |
| `after_tool_error` | ツール呼び出しの失敗後 | `session`、`task_hash`、`tool_name`、`tool_args`、`error`、`time` | タスクを停止 |
| `after_ask_user` | `ask_user` が回答を得た後。pending の再開時は `before_user_send` の代わりに実行 | `session`、`task_hash`、`answers`（`[{question, answer}]`）、`time` | タスクを停止 |
| `before_task_done` | タスクの終了前 | `session`、`task_hash`、`input`、`result`、`input_totals`、`output_totals`、`hit_totals`、`during_ms`、`time` | 理由をエージェントに返し、修正後に再チェック。最大 3 回 |
| `after_task_done` | タスクの完了後、バックグラウンドで実行 | 同上 | 無視 |
| `after_task_cancel` | ユーザーのキャンセル後 | `session`、`task_hash`、`input`、`error`、`input_totals`、`output_totals`、`hit_totals`、`time` | 無視 |

- **環境**：`run_command` と同じサンドボックスで、タスクの作業ディレクトリから実行する。制限時間は 30 秒（`before_task_done`、`after_task_done` は 5 分）。デフォルトでネットワークを許可する
- **出力**：stdout の最後の行は `{"success": 1|0, "debug": "...", "error": "..."}` でなければならない。`debug` は TUI と Web のチャットに表示し、それ以外の出力はデーモンの log に書き込む
- **失敗**：クラッシュ、タイムアウト、形式の不一致ではその hook をスキップして `<state>: skipped: <エラー>` を表示し、タスクは続行する

### Skill、script tool、フックの生成

エージェントはまず `read_guides` で対応する guide を読んでから書き込みます。書き込みのたびに形式を自動でチェックし、`valid: <path>`、または `invalid: <path>` とすべての問題を返します。valid になるまで `mode=patch` で修正し、最後に実際に 1 回実行します。

| 種類 | guide | 形式の要件 | 実行テスト |
| --- | --- | --- | --- |
| Skill | `skill_generate` | `SKILL.md` に `name`（hyphen-case、ディレクトリ名と一致）と `description`（1024 文字以内、山括弧なし）がある | 各スクリプトを `run_command` で正常な入力と誤った入力でテスト |
| Script tool | `tool_generate` | `tool.json` の `name` が snake_case でディレクトリ名と一致、`parameters` が妥当、スクリプトが存在 | `test_script`。失敗したら修正し、最大 3 回 |
| Hook | `hook_generate` | stdin を読み、`success` / `debug` / `error` を返し、構文チェックを通る | `test_script`。想定どおりの `success` が返るまで |

- 既存の skill とツールを優先して使う。script tool はキー不要の公開 API がない場合にのみ作る
- `write_skill` の `mode=copy` は別の場所から skill ディレクトリ全体をコピーする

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

### セッション分類

| プレフィックス | 発信元 |
| --- | --- |
| `cli-` | ローカル CLI |
| `tg-` / `dc-` | Telegram / Discord |
| `chat-` | Web / API |
| `temp-` | 短期の作業。`/session` には表示しない |

`self_id` は一意の別名です。小文字で、最大 32 文字の ASCII 英字、数字、`_`、`-` を使えます。旧版の `bot.json`、`status.json` は v1.1.2 以降、自動移行しません。

## 使い方

### 対話型 TUI

```bash
agen
```

テキストを入力すると現在のセッションで実行します。`/` を入力するとコマンドメニューが開き、インストール済みの skill とスケジュールも表示されます。

| コマンド | 用途 |
| --- | --- |
| `/model` | タブ：**model**（Enter で適用、`d` で削除、`t` でティアを設定、`w` / `s` で fallback 順を変更）、**reasoning**、**dispatch**、**summary**、**decision**、**image**、**stt**、**tts**。`/model add` でプロバイダーを追加、`/model <タブ名>` で直接開く |
| `/mcp` | server の追加、ログイン、再接続、削除（`d`）。`tools` で確認不要のツールを設定する。`connector` タブは `/connector` でも開ける |
| `/session` `/new` | セッションの切り替え、削除（`d`）、作成。`/session name\|id\|role` で現在のセッションを編集 |
| `/compact` `/reset` | `summary` は要約を表示。`compact` は冗長な会話を削除。`reset` はリセット（`summary` は要約を保持、`all` は要約も消去） |
| `/tool` | script ツール：`enter` で `allow` / `ask` を切り替え、`o` でフォルダを開き、`d` でゴミ箱へ移動。`tool.json` で `always_allow` を設定したものはそのファイルを編集する。内蔵ツールは `/config` で無効化する |
| `/skill` | `permission`：`trust` / `ask` を切り替え、`o` でフォルダを開き、`d` で削除。`system`：公式 skill を選択。`source`：外部の読み込み元を選択（`claude`、`codex`、`copilot`、`opencode`、`agents`） |
| `/role` | role（タイトル＋説明）を管理 |
| `/channel` | `telegram` / `discord` の有効化または無効化。`d` で認可済みチャットを取り消す |
| `/config` | ログイン時の起動、言語、出力フォルダ、channel admin、official guide、command network、hook network、LAN access、LAN allowlist、computer use、app decompiler |
| `/schedule` | `schedule`：`enter` で今すぐ実行、`d` で削除。`permission`：`auto` / `trust` を切り替え。追加や編集はエージェントに依頼する |
| `/pending` | 中断したタスクの再開または削除（`d`） |
| `/background` | バックグラウンド作業の出力を追う |
| `/hook` | `enter` で開き、`d` でゴミ箱へ移動。`(primary)` は実際に実行されるファイル。[ライフサイクルフック](#ライフサイクルフック)を参照 |
| `/resume` `/log` `/usage` | 会話の再読み込み。`daemon.log` のライブ表示。token 使用量の確認（24h / 7d / 28d） |
| `/key` | 認証情報の編集または削除（`d`） |
| `/update` | デーモンを停止し、更新して終了 |
| `/clear` `/exit` `/quit` | 表示中の会話をクリア。TUI を終了（デーモンは動き続ける） |
| `/<skill>` `/sched-<name>` | skill またはスケジュールを実行 |

入力欄が空のときのショートカット：

| キー | 動作 |
| --- | --- |
| `Shift+W` / `Shift+S` | セッションのモデルを切り替え |
| `Shift+A` / `Shift+D` | reasoning レベルを切り替え |
| `Shift+F` | fast mode を切り替え |
| `Shift+U` | 現在のプロバイダーの残りクォータを表示。モデルが `auto` ならプロバイダーを選ぶ |
| `Shift+G` | 作業ディレクトリの `CLAUDE.md` / `AGENTS.md` を読み込むか切り替え |
| `Shift+Tab` | [権限モード](#権限モード)を切り替え。タスクが実行中でないときに使える |

**`esc`**

- ポップアップ：前のページに戻る。確認、パスワード、`ask_user` のポップアップでは選択肢を選ぶ必要がある
- タスクの実行中：まだ出力がなければ即座にキャンセルし、あれば **No** / **Yes cancel** / **Pause keep pending** から選ぶ
- タスクがなくバックグラウンドタスクがある場合：キャンセルできるバックグラウンドタスクを一覧表示する

**タスク**

- 実行中に送れるのは通常のテキストのみで、現在のタスクに追加される
- キャンセルするとタスクは終了し、履歴に `[Canceled]` が残る。一時停止、**Abort task**、タイムアウト、ウィンドウを閉じた場合は pending を残す
- ステータスラインに `Connecting` と表示されている間、メッセージ、Skill、`/pending` は送信されない

**表示**：対応ターミナルではリンクをクリックでき、それ以外では「テキスト (URL)」と表示します。外部テキストの制御文字は先に取り除きます。Linux の `sudo` は先に指紋を待つ場合があります。

### デーモンの管理

```bash
agen stop
agen update
```

`agen` を実行するとデーモンが自動で起動します。

### ワンショットプロンプト

```bash
agen -p "Summarize the diff" --stream
git diff | agen -p "" --allow-edit -m auto -r high
```

新しい `temp-` セッションで 1 つの prompt を実行し、応答を出力します。確認は表示しません。`-p` が空なら stdin から読み込みます。

| フラグ | `/v1/send` のフィールド | デフォルト |
| --- | --- | --- |
| `-m`, `--model` | `model` | `auto` |
| `-r`, `--reasoning` | `reasoning` | `medium` |
| `--stream` | `stream` | オフ |
| `--work-dir` | `work_dir` | カレントディレクトリ |
| `--allow-edit` | `enable_edit` | オフ（読み取り専用） |
| `--skip-sandbox` | なし | オフ。**非常に危険**：確認なしで `sudo`、`$HOME` 外のパス、`sandbox: false` を使える |

`--stream` は応答を stdout にストリーミングし、モデル、ツール、thinking を stderr に出力します。エラーは exit 1、キャンセルは exit 130 です。prompt は引用符で囲んでください。

### Web・ファイル応答のレンダリング

- **ファイル送信**：応答内の `[SEND_FILE:...]` マーカーはチャネルのファイル送信用で、Web には表示しない。Telegram と Discord は読み取りが許可されたファイルのみ送信する
- **レンダリング**：`chartjs` のチャート、`mermaid` の図、KaTeX の数式、シンタックスハイライト。解析できなければソースを表示する。Telegram と Discord が受け取るのは markdown のみ
- **モデルと reasoning**：ブラウザの cookie（`agenvoy_model`、`agenvoy_reasoning`）に保存し、セッションには書き込まない
- **ページ**：`/monitor/<tab>`（`usage`、`history`、`lessons`、`details`、`daemon`）、`/config/<tab>`（`model`、`connector`、`keychain`、`system`）、`/features/<tab>`（`roles`、`schedule`、`tools`、`skills`、`hooks`）
- **アセット**：サードパーティのファイルは `vendor.json` の `sha384` と照合してから `~/.config/agenvoy/vendor` に保存する。一致しなければ同期を中止する

v1.3.4 の刷新の比較は [Web UI comparison](diff/README.md) を参照してください。

### ローカル HTTP API

`127.0.0.1:17989` と `[::1]:17989` で固定して待ち受けます：

```bash
curl --fail-with-body -sS \
  -H 'Content-Type: application/json' \
  -d '{"content":"List the available tools","persist":false}' \
  http://127.0.0.1:17989/v1/send
```

### MCP サーバーモード

stdin がターミナルでない場合、newline-delimited JSON-RPC MCP server を起動します：

```bash
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' \
  | agen
```

`initialize`、`notifications/initialized`、`notifications/cancelled`、`tools/list`、`tools/call`、`ping` に対応します。

## CLI リファレンス

| コマンド | 構文 | 説明 |
| --- | --- | --- |
| TUI | `agen` | TUI を開く |
| 停止 | `agen stop` | デーモンを停止 |
| 更新 | `agen update` | 最新版に更新。古い `/usr/local/bin/agen` を削除し、LAN build は LAN build のまま |
| ワンショット | `agen -p <prompt> [flags]` | [ワンショットプロンプト](#ワンショットプロンプト)を参照 |
| Daemon | `agen --daemon` | デーモンを直接起動 |
| MCP | stdin が非 TTY の `agen` | MCP JSON-RPC を提供 |

## HTTP API リファレンス

**アクセスルール**（満たさなければ 403）

- `Host` は `localhost`、`127.0.0.1`、`::1` のみ受け付ける
- **local** と記した endpoint はこのマシンからのみ受け付ける
- 書き込みリクエストの `Origin` は loopback でなければならない。`/v1/send` は `Content-Type: application/json` のみ受け付ける（それ以外は 415）

**LAN access**

- LAN build でのみ提供：`make app ENABLE_LAN=1`、`make dev`、ファイル名が `-lan` で終わる release
- `lan_access_enabled` を有効にすると、各プライベートまたは IPv4 リンクローカルのインターフェースアドレスの `17989` でも待ち受け、それらのサブネットの IP を受け付ける
- 同じネットワークのデバイスは **local** の endpoint を含む API をパスワードなしで使えるため、短時間だけ有効にする。`lan_allowlist` で接続元を制限する
- LAN から `password` が必要な呼び出しを承認する場合は毎回入力が必要で、3 回連続で間違えると 15 分間ロックする。`sudo` にパスワードが不要な場合や daemon が root で動いている場合は拒否する

**エージェント実行**

| メソッド | パス | 説明 |
| --- | --- | --- |
| `POST` | `/v1/send` | エージェントを実行。フィールドは下の表を参照 |
| `GET` | `/v1/info/version` | `{version, dev}` |
| `GET` | `/v1/i18n` | Web UI の辞書 `{lang, dict}`。`reply_lang` が `auto` なら `?lang=` を使う |
| `GET` | `/v1/log` | SSE。デフォルトではデーモンの log を送る（loopback のみ）。`?sessions=a,b` でセッションのイベントを追加、`replay=0` で再生を省略、`daemon=0` でデーモンの log を除外。リモートでは `sessions` が必須 |
| `GET` | `/v1/voice/live` | **local** — Gemini Live 音声の WebSocket。`GEMINI_API_KEY` がなければ 4401 で閉じる |
| `GET` | `/v1/mcp/tools` | 接続中の MCP server のツール |

`/v1/send` のフィールド：

| フィールド | 説明 |
| --- | --- |
| `content` | 必須。空なら 400 |
| `stream` | `true` で SSE を返す |
| `session_id`、`persist` | `session_id` がなければ `temp-` を作成し、`persist:true` なら `chat-`。そのセッションが実行中なら現在のタスクに追加し、`{session_id}` を返す |
| `model`、`reasoning` | 今回のみ有効。`model` が `auto` なら dispatcher に任せ、省略時はセッションの設定を使う |
| `work_dir`、`skill`、`rule` | 作業ディレクトリ、実行する skill、追加のシステム指示 |
| `task_hash` | バックグラウンド job が残っている pending タスクを続行 |
| `exclude_tools` | 除外するツール |
| `enable_edit` | 指定すると確認を表示しない。`true` 以外なら読み取り専用 |
| `enable_markdown` | `false` でプレーンテキストの応答を求める（デフォルトは `true`） |
| `mode` | [権限モード](#権限モード)：`0` safe（デフォルト）、`1` auto、`2` trust。その他の値は 400 |

- `enable_edit` がある場合や Web の確認 listener がない場合は確認を表示しない。常にサンドボックス内に留まり、`ask_user`、`store_secret`、バックグラウンドツールを提供せず、以前のパス付与をクリアする。止められた呼び出しは許可する方法を返す
- `mode:2` はすべての確認をスキップし、サンドボックスの外に出られる。サンドボックス内でネットワークを使えるプログラムを含め、loopback に到達できるすべてのプログラムが送信できる

**モデル**

| メソッド | パス | 説明 |
| --- | --- | --- |
| `GET` | `/v1/models` | 登録済みモデル（`auto` を含む） |
| `POST` `DELETE` | `/v1/models` `/v1/models/*name` | **local** — `{prefix, models}` でその prefix のモデルを丸ごと置き換え、`{ok, added, removed}` を返す。`DELETE` は 1 つのモデルを削除し、使用中のセッションを `auto` に変更 |
| `GET` `POST` | `/v1/model` | **local** — `dispatcher`、`summary`、`image`、`decision`、`stt`、`tts`。`GET` は選択肢も返す。`POST` は部分更新で、空文字列でクリアし、無効な値は拒否 |
| `GET` | `/v1/model/audio` | **local** — `stt_options`、`tts_options` |
| `GET` `POST` | `/v1/model/priority` | **local** — fallback の順序。`GET` は `tiers`、`tier_options` も返し、`POST` `{models}` は列挙したものを先頭に移動 |
| `POST` | `/v1/model/tier` | **local** — `{model, tier}`。`""` でクリア |

**セッション**

| メソッド | パス | 説明 |
| --- | --- | --- |
| `GET` | `/v1/sessions` | 一覧と状態。`?filter=all\|active\|permanent\|temporary` |
| `GET` | `/v1/usage` | **local** — 全セッションの 24h / 7d / 28d の使用量。`elapsed_ms`、`output_tps` を含む |
| `POST` | `/v1/session` | **local** — `{prefix}`。デフォルトは `cli-` |
| `GET` `POST` `DELETE` | `/v1/session/:id` | **local** — `self_id`、`name`、`role`、`model`、`reasoning` など。`POST` は部分更新で、`self_id` が重複すると 409。`GET` には `?chat=1`（action log）と `?usage=1` を付けられる。`DELETE` はすべてのデータを削除 |
| `GET` | `/v1/session/:id/task` | 再開できる pending。実行中のものは含まない |
| `GET` | `/v1/session/:id/task/:task_hash/questions` | pending の質問 |
| `POST` | `/v1/session/:id/task/:task_hash/resume` | 回答して再開 |
| `DELETE` | `/v1/session/:id/task/:task_hash` | pending を破棄 |
| `POST` | `/v1/session/:id/cancel/:task_hash` | タスクをキャンセルして pending を削除。実行中でなければ `cancelled:false, stale:true` を返す |
| `POST` | `/v1/session/:id/confirm/:confirm_hash` | `{approve, remember?, allow_turn?, abort?, cancel?, reason?, password?}`。パスワード誤りまたはロック中は 401、処理済みまたはタイムアウトは 410 |
| `POST` | `/v1/session/:id/memory` | **local** — `action`：`summary` は要約を再構築、`compact` は古いメッセージを破棄、`reset` はクリア（`mode` が必須：`summary` は要約を保持、`all` はすべて消去） |
| `POST` | `/v1/session/:id/followup` | **local** — フォローアップの提案とタイトル `{title, suggests}` を生成 |
| `GET` | `/v1/session/:id/task/history` | **local** — 完了したタスク。`?keyword=` で絞り込む |
| `GET` | `/v1/session/:id/task/:task_hash/history` | **local** — 1 つのタスクの action 記録 |

**チャネル**

| メソッド | パス | 説明 |
| --- | --- | --- |
| `GET` | `/v1/channel` | **local** — `telegram`、`discord` の状態と `admin` の設定 |
| `POST` | `/v1/channel/telegram` `/v1/channel/discord` | **local** — `{action:"enable"\|"disable", token?}`。token は事前に検証せず、デーモンが自動で再接続 |
| `GET` | `/v1/channel/:channel/chats` | **local** — 認可済みのチャット |
| `DELETE` | `/v1/channel/:channel/chat` | **local** — `{id}`。認可を取り消す |
| `POST` | `/v1/channel/admin` | **local** — `{value:"tg@<chatID>"\|"dc@<channelID>"\|""}`。検証コードの転送先。空文字列でクリア |

**ファイルと認証情報**

| メソッド | パス | 説明 |
| --- | --- | --- |
| `GET` | `/v1/file` | **local** — home 内のファイルを読み取る。denied path と機密パスは常に 403 |
| `GET` | `/v1/file/open` | **loopback のみ** — `?path=` をデフォルトのアプリで開く。機密パスまたは `reveal=true` では代わりに格納フォルダーを開く |
| `GET` | `/v1/file/locate` | **local** — ファイル名で検索（`name`、任意で `dir=1`、`child`、`size`、`mtime`） |
| `GET` | `/v1/workdir` | **local** — `?path=` を検証し、絶対パスを返す |
| `GET` | `/v1/workdir/list` | **local** — `?path=` 配下の選択可能なフォルダを一覧表示。`$HOME` 内に限る |
| `DELETE` | `/v1/key` | **local** — `?key=` を削除。読み取り用のエンドポイントはない |
| `GET` `POST` | `/v1/keys` | **local** — 名前の一覧、または `{key, value}` で書き込み |

**プロバイダー**

| メソッド | パス | 説明 |
| --- | --- | --- |
| `GET` | `/v1/providers` | **local** — プロバイダーと利用できる操作 |
| `GET` | `/v1/providers/quota` | **local** — 残りクォータ（`claude-code`、`agy`、`agy-claude`、`codex`、`grok`、`copilot`）または残高（`openrouter`、`deepseek`）。3 分間キャッシュし、`?refresh=1` で再取得 |
| `GET` | `/v1/model/quota?model=<name>` | **local** — 1 つのモデルの最新クォータ。例：`61%/40%`、`$12.34` |
| `POST` | `/v1/provider/:provider/key` | **local** — `{api_key}`。`cloudflare` は `account_id` も必要で、`gateway_id` は任意。`compat` は `{name, url, api_key?}` |
| `GET` | `/v1/provider/:provider/oauth` | **local** — SSE ログイン：`url`、`user_code`、`device_url` を送り、最後に `{done, ok, error?}` |
| `POST` | `/v1/provider/:provider/oauth/code` | **local** — `{code}`。`grok` のみ。認可コードまたは callback URL を貼り付ける |
| `DELETE` | `/v1/provider/:provider/oauth` | **local** — `codex`、`copilot`、`grok` のログインを消去 |
| `GET` | `/v1/provider/:provider/models` | **local** — `{models, windows}`。`windows` は context のサイズ。15 分間キャッシュ |
| `GET` | `/v1/provider/:provider/console` | **local** — コンソールへ転送：`?page=key` または `plan` |

**MCP**

| メソッド | パス | 説明 |
| --- | --- | --- |
| `GET` `POST` | `/v1/mcp` | **local** — server の一覧または追加 |
| `POST` | `/v1/mcp/remove` | **local** — server を削除 |
| `GET` | `/v1/mcp/status` | **local** — 接続状態 |
| `POST` | `/v1/mcp/reconnect` | **local** — すべて再接続し、ツールを再登録 |
| `GET` | `/v1/mcp/oauth?name=X` | **local** — SSE ログイン。10 分でタイムアウトし、切断すると中止 |
| `POST` | `/v1/mcp/oauth/callback` | **local** — `{name, url}`。ブラウザが `localhost:17988` に到達できないときに redirect URL を貼り付ける |
| `POST` | `/v1/mcp/oauth/client` | **local** — `{name, client_id, client_secret?, redirect_uri?}`。動的登録を拒否する server 向け。`redirect_uri` のデフォルトは `http://localhost:17988/callback` |
| `DELETE` | `/v1/mcp/oauth` | **local** — `{name}`。token と client を消去 |
| `GET` | `/v1/mcp/connectors` | **local** — プリセット connector と追加・ログインの状態 |
| `POST` | `/v1/mcp/connector` | **local** — `{name, client_secret?}`。`needs_secret` が true の場合のみ secret が必要 |
| `POST` | `/v1/mcp/connector/remove` | **local** — `{name}`。削除して認証情報を消去 |

**ルール、ツール、skill**

| メソッド | パス | 説明 |
| --- | --- | --- |
| `GET` | `/v1/roles` | **local** — role の一覧 |
| `GET` | `/v1/role/*name` | **local** — role を読み取る |
| `POST` `PATCH` `DELETE` | `/v1/role` | **local** — 作成、更新（`rename` も可）、削除 |
| `GET` | `/v1/tools` | **local** — script ツールと `allowed`、`always_allow` の状態 |
| `GET` | `/v1/tool/*name` | **local** — 1 つのツールとファイルの内容。symlink、制限付きパス、非 UTF-8、1 MiB 超のファイルは飛ばす |
| `POST` | `/v1/tool/allow` | **local** — `{name}`。確認不要を切り替え。`always_allow` を設定済みなら 409 |
| `POST` | `/v1/tool/:tool_name` | **loopback のみ** — JSON の引数で 1 つのツールをエージェントを介さず直接実行し、`{result}` を返す。確認が必要な呼び出し（`sudo`、`sandbox: false`、`$HOME` 外と機密パス）は 403 |
| `GET` | `/v1/skills` | **local** — skill の一覧 |
| `GET` | `/v1/skill/*name` | **local** — skill を読み取る |
| `DELETE` | `/v1/skill` | **local** — skill を削除 |
| `GET` | `/v1/hooks` | **local** — 8 つの state とそのファイル。`primary` は実際に実行されるもの |
| `GET` | `/v1/hook/*name` | **local** — 1 つの state の内容。存在しないファイルにはサンプルを付ける |
| `PUT` | `/v1/hook` | **local** — `{name, ext, content}` |
| `DELETE` | `/v1/hook` | **local** — `{name, ext}`。`hooks/.Trash` に移動 |

**自動化**

| メソッド | パス | 説明 |
| --- | --- | --- |
| `GET` | `/v1/schedule` | **local** — 定期と単発のスケジュール。`?type=` で絞り込む |
| `GET` | `/v1/schedule/*skill` | **local** — `name`、`body`、`files` |
| `POST` `PATCH` | `/v1/schedule` | **local** — 作成（同名なら 409）または更新（存在しなければ 404）。type を切り替えるともう一方のスケジュールを削除 |
| `DELETE` | `/v1/schedule` | **local** — `{skill, type?}`。他の紐づけがなければ skill を .Trash に移動 |
| `POST` | `/v1/schedule/run` | **local** — `{session_id, skill}`。即座に実行し、202 を返す |

作成と更新の body：`{type, name, content, expressions[], session_id?}`。`name` は `[A-Za-z0-9_-]{1,64}` に一致する必要があります。`expressions` は `type=cron` なら cron 文字列、`type=task` なら未来の時刻です。

**許可リスト**

| メソッド | パス | 説明 |
| --- | --- | --- |
| `GET` `POST` | `/v1/allowlist` | **local** — `GET` は `skill` と `tool` のリストを返し、`?prefix=` でツールを絞り込む。`POST` は `{skill: {name}}`、`{schedule: {name}}` で信頼を切り替えるか、`{tool: {prefix, entries}}` でその prefix の項目を置き換える |

**設定**

| メソッド | パス | 説明 |
| --- | --- | --- |
| `GET` `POST` | `/v1/config/startup` | **local** — `{enable}`。ログイン時に起動し、次回ログインから有効。`enabled` は設定値、`installed` は unit ファイルの有無 |
| `GET` `POST` | `/v1/config/system` | **local** — `{reply_lang}` と言語の選択肢 |
| `GET` | `/v1/config/reply_lang` | **local** — `{reply_lang, name, directive}`。prompt 用 |
| `GET` `POST` | `/v1/config/output_dir` | **local** — `{output_dir}`。`resolved` は実際のフォルダ |
| `GET` `POST` | `/v1/config/official_guide` | **local** — `{enable}`。公式モデルガイド |
| `GET` `POST` | `/v1/config/skill_source` | **local** — `{disabled:[...]}`。外部 skill の読み込み元を無効化 |
| `GET` `POST` | `/v1/config/security` | **local** — `command_network`、`hook_network`、`lan_access`、`lan_allowlist`。LAN build 以外で LAN を設定すると 403 |
| `GET` `POST` | `/v1/config/computer_use` | **local** — `{enable}`。バックグラウンドでインストールし、`GET` のポーリングで進行状況を確認。非対応なら 400、別の切り替えが進行中なら 409 |
| `GET` `POST` | `/v1/config/ghidra` | **local** — 同上。Linux で Homebrew のインストールに権限が必要な場合は `password` も渡し、なければ 401 |
| `GET` | `/v1/system/update` | **local** — `{version, latest, update_available}`。release を取得できなければ 502 |
| `POST` | `/v1/cmd/update` | **local** — ターミナルを開いて `agen update` を実行。開けなければ 501 |

**検査**

| メソッド | パス | 説明 |
| --- | --- | --- |
| `GET` | `/v1/torii/error` | **local** — ツールエラーの記憶。`keyword` で検索、`tool`、`limit` で絞り込む |
| `PATCH` | `/v1/torii/error` | **local** — `{id, action}` |
| `GET` | `/v1/daemon` | **local** — 直近 28 日の `daemon.log`。`from` / `to`（`yyyy-MM-dd-HH-mm`）と `keyword` で絞り込む |

## ツールリファレンス

関連する操作は `mode` 引数で区別します。† の付いたツールは `⏸ safe` で確認が必要です。

| 分類 | ツール | 用途 |
| --- | --- | --- |
| ツールシステム | `find_tools` | ツールを検索し、schema を取得（`mode=search\|list`） |
| | `run_tool` | 一覧にあるツールを実行。`claude-code` と `agy` では提供しない |
| | `write_tool` † | script ツールの作成、変更、削除（`mode=write\|patch\|remove`） |
| | `test_script` | サンドボックス内で JSON stdin を渡して `.py` または `.js` を実行。上限は 5 分 |
| Skill | `run_skill` | skill を読み込む |
| | `write_skill` † | skill の作成、変更、削除、コピー（`mode=write\|patch\|remove\|copy`）。trust 済みの skill を変更すると trust を取り消す |
| Hook | `write_hook` † | hook の作成、変更、削除。デフォルトは Python |
| MCP | `write_mcp` † | server の追加、変更、削除、再接続（`mode=add\|patch\|remove\|reconnect`） |
| スケジュール | `find_schedules` | このセッションのスケジュール一覧（`target=task\|cron\|all`） |
| | `write_schedule` † | スケジュールの紐づけ、変更、取り消し（`mode=write\|patch\|remove`） |
| ファイル | `find_files` | ディレクトリ一覧、glob、内容検索（`mode=list\|glob\|search`）。search は 1 ページ 256 件、`output=files\|content`。`context_lines`、`multiline` を使え、機密ファイルは飛ばす |
| | `read_files` | テキスト、PDF、DOCX、PPTX、CSV / TSV、画像、音声・動画（文字起こし）。デフォルトは 2048 行。`lines` は指定行の前後を読み、`full: true` はフィルタリングしない |
| | `write_file` | 書き込み、変更、削除（`mode=write\|patch\|remove`）。削除は常に確認し、復元できる |
| | `restore_file` | バージョンの確認または復元（`mode=list\|read\|restore`）。`version` または `task_id` を指定できる。復元は常に確認 |
| | `write_result` | 長い成果物を `report-<日時>.md` または `.html` として出力フォルダに保存。HTML は先に script とテンプレートをチェック |
| 実行環境 | `run_command` | サンドボックスでコマンドを実行。下記参照 |
| | `open_file` | ファイル、URL、システム設定を開く。URL は常に確認し、`http`、`https`、`mailto`、`x-apple.systempreferences`、`ms-settings` のみ受け付ける |
| | `download_file` | URL を `output_file` にダウンロード。`timeout` のデフォルトは 120 秒、上限は 600。`render=true` はブラウザで描画してから保存 |
| エージェント連携 | `invoke_subagent` | 独立したセッションに委譲（`mode=invoke\|list`）。ファイルの書き込みや永続的な副作用は不可。`background` を使える |
| | `write_todo` | ライブのタスクリスト |
| | `ask_user` | 質問する。TUI では実行が中断せず、その他のチャネルでは pending に保存 |
| ネットワーク | `search_web` | DuckDuckGo と Google News |
| | `fetch_page` | Chrome のログイン状態を持つブラウザでページを取得（markdown / html / json）。30 分間キャッシュし、`force` で再取得。失敗した URL は一定期間飛ばす |
| | `http_request` | multipart を含む生の HTTP。loopback とプライベートアドレスを拒否し、`net_white_list` は対象外 |
| | `read_public_apis` | キー不要の公開 API のディレクトリ |
| | `read_html_templates` | HTML のサンプル集（`mode=list\|read`） |
| 状態 | `read_history` | 実行記録と会話（`target=chat`）、またはツールの失敗と解決策（`target=error`） |
| | `store_error` | 失敗と解決策を保存 |
| | `read_guides` | `topics` に応じてルールを取得 |
| サポート | `calculate` | 数値計算。単位、変数、日付には対応せず、`^` はべき乗 |
| | `store_secret` | 入力をマスクして keychain に保存 |
| 条件付き | `generate_image` | 画像を生成。`reference` は png、jpg、webp に対応。画像モデルの設定が必要 |
| | `generate_audio` | テキスト読み上げ。TTS モデルの設定が必要 |
| | `find_chatbots`、`send_to_chatbot` | チャネルをまたいだ送信。Telegram または Discord の有効化が必要 |

**読み込み方式**：完全な schema を事前に読み込むのは `find_tools`、`run_tool`、`run_command`、`read_guides`、`write_todo`、`ask_user`、`read_files`、`write_file` のみです。その他は `find_tools` で取得してから `run_tool(name, args)` で呼び出します。`claude-code` と `agy` は schema 取得後に名前で直接呼び出します。MCP と script のツールは `system_default` のツールより優先されます。

**`run_command`**

- **読み取り専用の許可リスト**：`configs/jsons/read_only_command.json`（523 件）に一致すれば確認なしで並行実行できる。`sh -c` は内側のすべてのコマンドが一致し、変数代入を含まないことが必要。引数が機密パスに触れる場合は適用しない
- **ネットワーク**：デフォルトで拒否。必要なら `network: true` を付ける
- **書き込み**：書き込めるのは `$HOME` のみ。それ以外は `write_paths` で宣言する
- **権限昇格**：`['sudo', '<binary>', ...]` は root で実行する。`sandbox: false` はユーザーの権限でサンドボックス外で実行する（Homebrew で必要）
- **置き換え**：`rm` はゴミ箱に移動する（`sudo rm` は直接削除）。macOS の `open` は `open_file` を使う
- **失敗**：返す内容に使える再試行の方法を添える

**`write_file` の patch**

- `patch_contents` は複数の `{old_string, new_string}` で、`replace_all` を付けられる。挿入時は `new_string` で `old_string` を繰り返す
- 各項目は書き込み前の内容と照合するため、順序は結果に影響しない。曲線引用符と直線引用符は同一とみなす
- 見つからない、複数箇所に一致する、互いに重なる、またはファイルが空になる場合は、全体を拒否する
- 上書きや変更の前に同じ実行内で読み取り済みで、その後ファイルが変わっていないことが必要

**エラーと重複**

- 失敗した結果には次の手順を示す `next:` が付く。例：`store_secret`、`write_tool(mode=patch)`、`store_error`
- 同一または類似の呼び出しには競合エラーを返し、5 回で打ち切る

### バックグラウンドタスク

`invoke_subagent` と `run_command` の `background: true` は TUI のリクエストにのみ提供し、確認を表示しない API 実行と `agen -p` では使えません。同じターンで開始した leg は 1 つのグループになり、`objective`（何を達成するか）と `next`（レポートを受け取った後に何をするか）を共有します。開始元のタスクは待ちません。

| 開始元のタスク | 報告方法 |
| --- | --- |
| まだ実行中 | 次のターンに追加 |
| 一時停止中または `ask_user` 待ち | 再開時に渡す |
| 終了済み | グループ全体の完了後、`objective`、`next`、すべてのレポートで新しいターンを開始 |

- コマンドの実行中に出力がエラーキーワード（`keywords`）に一致した場合も報告する。`timeout_min` で早めに停止できる
- 開始元のタスクをキャンセルまたは一時停止すると、その leg も停止する。個別の leg は `esc` メニューからキャンセルする
- セッションごとの同時実行は最大 `MAX_BACKGROUND_TASKS` 件（CPU コア数の半分、最低 3）

## アーキテクチャ

[アーキテクチャ](./architecture.ja.md)または英語版の [Architecture](./architecture.md) を参照してください。

## 開発補助スキル

本プロジェクトの開発と保守に使う、LLM で動くスキルです：

### ドキュメント生成

| スキル | 用途 |
| :-- | :-- |
| [skill-commit-generate](https://github.com/agenvoy/skill-commit-generate) | コミットメッセージ |
| [skill-version-generate](https://github.com/agenvoy/skill-version-generate) | タグと変更履歴 |
| [skill-readme-generate](https://github.com/agenvoy/skill-readme-generate) | README |
| [skill-wiki-generate](https://github.com/agenvoy/skill-wiki-generate) | ドキュメントサイト |
| [skill-seo-optimize](https://github.com/agenvoy/skill-seo-optimize) | キーワード分析と SEO |

### プロジェクト最適化

| スキル | 用途 |
| :-- | :-- |
| [skill-log-optimize](https://github.com/agenvoy/skill-log-optimize) | ログとエラーメッセージの形式 |
| [skill-extract-official-guide](https://github.com/agenvoy/skill-extract-official-guide) | 公式モデルガイドの抽出 |
| [skill-prompt-optimize](https://github.com/agenvoy/skill-prompt-optimize) | System prompt、tool と skill の description |

### テスト・レビュー

| スキル | 用途 |
| :-- | :-- |
| [skill-go-vuln-scan](https://github.com/agenvoy/skill-go-vuln-scan) | 脆弱性分析 |
| [skill-go-test-generate](https://github.com/agenvoy/skill-go-test-generate) | Go テストの生成 |

## ライセンス

デュアルライセンスです。オープンソースでの利用には [AGPL-3.0](../LICENSE) を適用し、ソースコードを公開できない場合は商用ライセンスを相談できます。[COMMERCIAL.md](../COMMERCIAL.md) を参照してください。

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
