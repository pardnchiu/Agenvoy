# Agenvoy の設定方法：Ollama でのローカルLLMの利用、タスクの予約、MCPサーバーの設定

最終更新：2026-12-28

> [README](./README.ja.md) に戻る

## 前提条件

- Go 1.26.12 以降
- macOS または Linux。Windows では [PowerShell インストーラー](#windowswsl-経由)が WSL を設定し、その中で Agenvoy を実行します。Android では内蔵の Terminal（Android 15 QPR2 / 16 以降）、または Termux の `proot-distro` でインストールした Ubuntu 内で Agenvoy を実行します
- 設定済みのモデルプロバイダー認証情報が少なくとも 1 つ必要です。Telegram と Discord にはそれぞれの bot token が必要です。音声認識（speech-to-text）、音声合成（text-to-speech）、画像生成には、それぞれ選択したモデル / プロバイダーとその認証情報が必要です。

## インストール

### 公式インストーラー

```bash
curl -fsSL https://agenvoy.com/scripts/install.sh | bash
agen
```

### Windows（WSL 経由）

PowerShell を開き（通常のウィンドウで、管理者としては開かない）、次を実行します。

```powershell
irm https://agenvoy.com/scripts/install.ps1 | iex
```

スクリプトは、WSL が無効なら有効にし、Ubuntu をインストールして、その中で[公式インストーラー](#公式インストーラー)を実行します。Windows の再起動が必要な場合は、再度サインインした後にセットアップが続きます。以後は Windows にサインインするたびに Agenvoy がバックグラウンドで起動し、デスクトップの **Agenvoy CLI** ショートカットからターミナル画面を開けます。

### Android

内蔵の Terminal アプリを備えた Android 15 QPR2 / Android 16 以降（Pixel、Galaxy Z Flip 7 など）では、**開発者向けオプション → Linux 開発環境** を有効にして Terminal を開き、`curl` をインストールしてから[公式インストーラー](#公式インストーラー)を実行します。

```bash
sudo apt update && sudo apt install -y curl
```

その他のデバイスでは Termux を使います。Termux は Linux バイナリを直接実行できません。Termux で `proot-distro` を使って Ubuntu をインストールし、ログインします。

```bash
pkg install proot-distro
proot-distro install ubuntu
proot-distro login ubuntu
```

Ubuntu 内で `curl` をインストールしてから、[公式インストーラー](#公式インストーラー)を実行します。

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

ソースからのビルドには C ツールチェーンが必要です。`mattn/go-sqlite3`（FTS5）には pure-Go の経路がないため、`CGO_ENABLED=1` が必須です。

### Makefile を使う

```bash
make app
```

`make app` は実行中のデーモンを停止し、バイナリを `~/.local/bin/agen` にインストールしたうえで（`sudo` は不要です）、デーモンを起動して TUI を開きます。同時に同梱 skill を更新し、`~/.config/agenvoy/skills/.system` を `extensions/skills` の内容で置き換えます。script tool は `~/.config/agenvoy/tools` からのみ読み込まれ、作業ディレクトリからは読み込まれません。ユーザーのものは `script/`、内蔵のものは `.system/` にあり、同名の場合は内蔵が優先されます。内蔵の script tool は `ghidra_analyze` だけで、バイナリに埋め込まれ、[App decompiler](#mcp-クライアント設定) がオンの間だけそこに書き込まれます。

| ターゲット                              | 内容                                                                                                      |
| --------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| `make app`                              | デーモンを停止 → ビルド（`HEAD` がちょうどタグ上にあればそのタグ、そうでなければ `(dev)` をバージョンとする）→ `~/.local/bin/agen` へのインストールと同梱 skill の更新 → デーモンと TUI を起動 |
| `make app ENABLE_LAN=1`                 | `make app` と同じだが、LAN アクセスを組み込む（build tag `lan`）。デフォルトのビルドでは API を LAN に公開できない |
| `make dev`                              | `make app` と同じだが、`page/` をディスクから配信する（`AGENVOY_PAGE_DIR`）ため、フロントエンドの編集に再ビルド不要。LAN アクセスも組み込まれる |
| `make stop`                             | デーモンを停止                                                                                            |
| `make update`                           | バイナリに埋め込まれたアップデータースクリプトを実行                                                      |
| `make test`                             | `go test -v -count=1 ./...`                                                                               |

### インストールせずに実行

```bash
go run ./cmd/app/
```

## 設定

Agenvoy はランタイムデータを `~/.config/agenvoy/` に保存し、認証情報は OS のキーチェーンに保管します。API キーやトークンをプロジェクトファイルや Git に置かないでください。

### 共通の認証情報

| キーチェーンのエントリ                               | 使用先                                                                      |
| ---------------------------------------------------- | --------------------------------------------------------------------------- |
| `OPENAI_API_KEY`                                     | OpenAI と OpenAI の音声モデル                                               |
| `CLAUDE_API_KEY`, `XAI_API_KEY`, `DEEPSEEK_API_KEY`, `MISTRAL_API_KEY`, `NVIDIA_API_KEY` | 対応する各モデルプロバイダー（`xai` は `GROK_API_KEY` として保存されたキーも引き続き読み込む） |
| `OPENROUTER_API_KEY` | OpenRouter のモデルと OpenRouter の音声モデル |
| `TYPESAFE_API_KEY` | TypeSafe の判定モデル。[TypeSafe Console](https://console.typesafe.ai/keys) で作成 |
| `CLOUDFLARE_API_KEY`, `CLOUDFLARE_ACCOUNT_ID` | Cloudflare（両方必須。`CLOUDFLARE_GATEWAY_ID` は任意） |
| `TELEGRAM_TOKEN`, `DISCORD_TOKEN`                    | チャットボット連携                                                          |
| `GEMINI_API_KEY`                                     | Gemini モデルプロバイダー、Gemini の音声モデルと音声機能                    |
| `OLLAMA-CLOUD_API_KEY`                               | Ollama Cloud（ハイフンも名前の一部）                                        |
| `COMPAT_<NAME>_API_KEY`                              | `<NAME>` という名前のローカル / カスタム OpenAI 互換エンドポイント用の任意のキー |

`copilot`、`codex`、`grok` は API キーを使わず、`/model add` から開始する OAuth ログインで認証します。ログインのポップアップは 10 分の制限時間をカウントダウン表示し、`Esc` でログインをキャンセルして閉じます。ブラウザが自動で開くのは GUI がある場合のみ（SSH 経由では開かず、Linux では `DISPLAY`/`WAYLAND_DISPLAY` がある場合、または WSL でオープナーがある場合のみ）なので、ヘッドレスのマシンではリンクを別のデバイスにコピーします。`codex` はブラウザログインとデバイスコードログインを同時に実行し、デバイス URL とユーザーコードを表示します。`grok` は xAI が表示するコードまたはコールバック URL を同じポップアップで受け取ります。`claude-code` と `agy`（Antigravity）はローカルの `claude` / `agy` CLI を使うため、同様に API キーは不要です。それぞれ CLI が `PATH` にある間だけ `/model add`、モデル一覧、Web UI に表示されます。

v1.6.0 以降、xAI プロバイダーのプレフィックスは go-llm-router v1.0.0 に従います。API キーのプロバイダーは `xai`（旧 `grok`）、Grok Build の OAuth プロバイダーは `grok`（旧 `grok-oauth`）です。`config.json` 内の既存のモデル名は変換されません。router はプレフィックスだけでプロバイダーを決めるため、まず `grok@` を `xai@` に、次に `grok-oauth@` を `grok@` にリネームしてください。

認証情報は、OS のキーチェーン（service `agenvoy`）、Linux での `~/.config/agenvoy/.secrets`（`secret-tool` が使えない場合のフォールバック、mode 0600）、同名の環境変数の順に読み込まれ、最初に見つかったものが使われます。

**Config › Model** では、API キー型の各プロバイダーカードがキーの作成ページ（`Create one in the <provider> Console.`）に、OAuth 型の各カードがサブスクリプションページ（`Subscribe on the <provider> Plans page.`）にリンクしています。プロバイダーのモデル一覧と、画像・STT・TTS のモデル一覧は ToriiDB に 15 分間キャッシュされます。プロバイダーのキャッシュ済み一覧は、そのキーが保存されたとき、または OAuth ログインが完了・解除されたときにクリアされます。

### 音声・画像モデルのルーティング

音声認識（STT）、音声合成（TTS）、画像生成のモデルは、session・dispatcher・summary のモデルとは別に設定します。TUI では `/model stt`、`/model tts`、`/model image` を使い、`disable`（先頭に表示）を選ぶと対応する機能をオフにできます。設定済みの OpenAI、Gemini、OpenRouter プロバイダーから利用可能な STT / TTS モデルを並列で取得している間、TUI は `loading...` を表示します。画像生成は OpenAI、Codex、Grok、Grok OAuth、Gemini、OpenRouter に対応し、いずれにも認証情報がない場合は `no provider with credentials` を表示します。

**v0.34.4** 以降、Telegram と Discord で一時停止しているのは、音声入力の後に音声出力を自動で返すデフォルトのフローだけです。ローカルの `generate_audio` ツールと音声モデルの設定は引き続き使用でき、音声を生成してできたファイルをどちらのチャネルにも送れます。

### チャットボット連携

Agenvoy は現在 Telegram と Discord に対応しています。どちらの連携もローカルのデーモンからのアウトバウンド接続を使うため、ホストはインバウンドのポートや公開エンドポイントを開ける必要がありません。設定に必要なのは対応する bot token だけです。新しいチャットはその後、検証コード（有効期間 5 分）を通過する必要があります。このコードはデーモンのログに出力され、TUI に表示され、`admin` チャットが設定されていればそこにも届きます。その他のチャットボットプラットフォームは、意味のあるセキュリティ向上をもたらさない限り対象外です。

チャットでタスクを実行中に届いた新しいメッセージ（グループでは bot をメンションしたもの）は、別のタスクを開始せず、そのタスクへのステアリングとして追加されます。`/new` で始まるメッセージ（Telegram では `/new@<bot>` も可）は、メッセージの残りを添付ファイルも含めて別のタスクとして開始します。何も実行していないときは、従来どおりすべてのメッセージがタスクを開始します。Telegram では起動時に登録される bot のコマンドメニューに `/new` が表示されます。

### ランタイム設定

`~/.config/agenvoy/config.json` にはユーザー設定とランタイムの上限値が含まれます。`limits` は上限を引き上げることしかできません。各値は設定値と組み込みデフォルトの大きい方になるため、デフォルト未満の設定は無視されます。項目がない場合はデフォルトが使われ、`config.json` には書き戻されません。

| 設定                                | デフォルト | 説明                                                                                                                                                                                                                                                                         |
| ----------------------------------- | --------: | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `limits.max_tool_iterations`        |     `256` | 1 回の実行あたりの最大ツール反復回数                                                                                                                                                                                                                                         |
| `limits.agent_send_timeout_seconds` |     `600` | モデルリクエストのタイムアウト                                                                                                                                                                                                                                               |
| `limits.max_history_messages`       |      `16` | 保持する直近の履歴メッセージ数                                                                                                                                                                                                                                               |
| `limits.max_history_bytes`          | `4194304` | 履歴サイズの上限                                                                                                                                                                                                                                                             |
| `reply_lang`                        |  `"auto"` | 応答言語。`auto` はユーザーのメッセージに合わせる。それ以外の値はデフォルト言語となり、ユーザーが書く言語によって変わらない。別の言語を求めるリクエストや skill は、その対象となる出力についてその言語で得られる |
| `output_dir`                        |      `""` | リクエストで場所の指定がないときに、ユーザー向けに作成したファイルの保存先。`write_result` の出力に加え、エージェントがデフォルトでここに置くよう指示されているドキュメント、エクスポート、画像。空の場合は `~/Downloads`、そのフォルダがなければ `~/.config/agenvoy/download` |
| `model_tag`                         |      `{}` | モデルごとのティア、`{"<model>": "S"\|"A"\|"B"\|"C"\|"pass"}`。[モデルティア](#モデルティア) を参照                                                                                                                                                                          |
| `net_white_list`                    |      `[]` | loopback またはプライベートアドレスに解決される場合でも `http_request` がアクセスできるホスト |
| `readable_path`                     |      `[]` | `read_files` と `find_files` が確認なしで読み取れる `$HOME` 外の絶対パス。組み込みのシステム・パッケージの場所（`/usr`、`/bin`、`/etc`、`/opt`、`/Library`、`/Applications` など）に追加される。エントリは絶対パスか `~/` で始まる必要がある。拒否パスと機密パスはブロックされたまま |
| `decision_model`                    |      `""` | ディスパッチ、watch のチェック、コンテンツフィルタリングに使う判定モデル。`typesafe@<model>` または `openrouter@<model>` と書く。空または `off` で無効。[判定モデル](#判定モデル) を参照 |
| `read_only_command`                 |      `[]` | 組み込みの読み取り専用許可リストに追加するコマンド。`bin`、`bin subcommand`、`bin subcommand subcommand` として照合（長いものから）。`run_command` は確認なしで実行する |
| `command_network_disabled`          |   `false` | `true` にすると、`run_command`（フォアグラウンドまたは `background: true`）の `network: true` を確認前に拒否し、モデルには `network: false` のみで再試行するよう伝える。サンドボックス内の `network: false` 呼び出しが失敗した場合、または出力がネットワークエラーと判定された場合（`configs/jsons/network_error.json`）は、原因がネットワークなら `network: true` は拒否され、ユーザーが Command network を有効にする必要があるとモデルに返す。`/config` → **Command network** |
| `hook_network_disabled`             |   `false` | `true` にするとネットワークを拒否してフックを実行する。ネットワークエラーで失敗したフックは `/config` → **Hook network** を案内する |
| `lan_access_enabled`                |   `false` | `true` にすると、すべてのプライベートまたは IPv4 リンクローカルのインターフェースアドレスのポート `17989` でも API を提供する。LAN ビルドのバイナリのみが読み取る。[HTTP API リファレンス](#http-api-リファレンス) を参照。`/config` → **LAN access** |
| `lan_allowlist` | `[]` | このパソコン以外で LAN から接続できる IP または CIDR 範囲（`192.168.1.20`、`192.168.2.0/24` など）。空ならネットワーク上のすべてのデバイスを許可。無効な項目は警告を出してスキップし、制限は有効なまま。`/config` → **LAN allowlist**（LAN access がオンの間だけ表示） |
| `ghidra_enabled` | `false` | `true` の間、内蔵の `script_ghidra_analyze` ツールを保持する。`/config` → **App decompiler** で設定され、オンにすると Ghidra もインストールする |

`reply_lang` には `auto`、`configs/jsons/reply_lang.json` に列挙されたコード（`en`、`zh-TW`、`zh-HK`、`zh-CN`、`ja`、`ko`、`es`、`fr`、`de`、`pt`、`it`、`ru`、`vi`、`th`、`id`、`ar`）、またはその他の任意の言語名を指定でき、言語名は書かれたとおりにモデルへ渡されます。`zh-TW` と `zh-HK` は別物です。台湾と香港の繁体字中国語は語彙と言い回しが異なります。この設定はエージェントの system prompt、生成されるフォローアップの提案、セッションの要約に適用されます。Web UI の言語もこれで決まります（`GET /v1/i18n` を参照）。**Config › System** から設定すると、実行中のデーモンに即座に適用されます。デーモンは `config.json` も監視しているため、手で編集した場合も保存した時点で適用されます。

`output_dir` は保存時に `~` を展開し、ディレクトリを作成します。作成できないパスは拒否され、後で使えなくなったパスはデフォルトにフォールバックします。**Config › System** から設定すると、実行中のデーモンに即座に適用されます。同じタブには実行中のバージョンと最新リリースが並べて表示され、両者が異なる場合にのみ、`agen update` を実行するターミナルを開く **update** ボタンが表示されます。License カードは GitHub 上の対応するソースにリンクしています。TUI の `/config`（応答言語、出力ディレクトリ、ネットワークと LAN のスイッチ）は、手で編集したときと同じように `config.json` に書き込みます。同じタブの **Security** セクションでは Command network、Hook network、LAN access を切り替え、LAN 許可リストを編集できます（`/v1/config/security`）。**サードパーティ拡張機能**セクションには Computer use（`/v1/config/computer_use`）と App decompiler（`/v1/config/ghidra`）があり、インストールの進行状況をその場で表示します。LAN の設定は LAN ビルドでのみ、Computer use は WSL 以外の macOS と Linux でのみ、App decompiler は macOS と Linux で表示されます。

`config.json` を解析できない場合でも、組み込みのパスルール（拒否パス、読み取り専用の `~/.config/agenvoy`）は引き続き適用されます。その後 TUI はリセットするかどうかを尋ねます。`y` でファイルを `config.json.corrupt` にリネームして新しい初期 config を書き込み、それ以外の回答では終了します。`agen -p` は代わりにエラーで終了します。文字列配列でない `denied_path` の値は警告付きで無視され、組み込みのリストが維持されます。

パッケージのデフォルト値（現在 `config.json` からは読み込まれません）：

| 定数                       | デフォルト | 説明                                                               |
| -------------------------- | ------: | ------------------------------------------------------------------ |
| `MAX_SESSION_TASKS`        | CPU コア数の半分、最低 `3` | セッションあたりの同時タスク数。超過したタスクは失敗せずキューに入る |
| `MAX_CONCURRENT_SUBAGENTS` | CPU コア数の半分、最低 `3` | 同時に実行する subagent の leg 数（`MAX_CONCURRENT_TOOLS` でも制限される）。残りはキューに入る |
| `MAX_SUBAGENT_TIMEOUT_MIN` |    `30` | subagent のタイムアウト（分）                                      |
| `MAX_RESUME_WAIT_MIN`      |    `60` | 保留中の resume が回答を待つ時間                                   |
| `MAX_CONCURRENT_TOOLS`     | CPU コア数の半分、最低 `3` | 1 回のモデルターン内の同時ツール呼び出し数。残りはキューに入る     |

```json
{
  "limits": {
    "max_tool_iterations": 512,
    "agent_send_timeout_seconds": 900
  }
}
```

例の値は、組み込みのデフォルトより大きい場合にのみ有効になります。

### TUI 実行モード

ランタイムには Ollama Cloud を含む 13 のモデルプロバイダーが同梱されています。さらに `claude` / `agy` CLI が `PATH` にあれば `claude-code` と `agy`（Antigravity）、ローカルまたはカスタムの OpenAI 互換エンドポイント（Ollama、LM Studio、セルフホストのゲートウェイ）用の `compat` エントリが加わります。

`/model add` は、ローカルの Ollama（`http://localhost:11434/v1`）と llama.cpp（`http://localhost:8080/v1`）を `GET /models` でプローブします。応答したものはそれぞれ **Ollama Local** または **Llama.cpp Local** として `/model add` の **Custom** タブの末尾に追加され（プローブのタイムアウトは 500ms）、URL やキーを尋ねずにそのままモデル選択に進みます。この 2 つのエンドポイントは組み込み（`configs/jsons/local_compat.json`）なので、何も書き込まれません。その他のポートやホストは **Local/Custom** から追加し、URL は `config.json` の `compats` に記録されます。どちらの場合も、モデル一覧はエンドポイント自身の `GET /models` から取得します。エンドポイントのモデルは、エンドポイント名を小文字にした `<name>@<model>` として登録されます（`ollama@gemma3:4b`）。旧形式の `compat[NAME]@<model>` も引き続き受け付けられ、`config.json` の読み込み・保存時に新形式へ書き換えられます。

compat チャネルが送るのはリクエストボディと `Authorization: Bearer <key>` だけです。ベンダー固有のヘッダーは送らないため、それを必要とするエンドポイントは対象外です。対象は、自社モデルを提供するベンダー、OpenAI 互換の NIM、Cloudflare です。opencode Go（`opencode.ai/zen/go/v1`）はこのルールにより除外されます。[2026-09-03 の告知](https://x.com/opencode/status/2095410501400289576)以降、会話ごとの `x-opencode-session` ヘッダーのないリクエストを拒否し（`400 MissingSessionID`）、Chat Completions はステートレスなので、会話ごとにプライベートヘッダーを追跡・切り替えることは OpenAI 互換の振る舞いではありません。

入力欄が空のときに `Shift+F` を押すと fast モードを切り替えます。有効な間、ヘッダーに `[fast]` が表示されます。fast モードはプロセスローカルで、`config.json` には保存されません。`go-llm-router` を通じて `core.ModeFast` を渡し、対応するプロバイダーのバックエンドがより高速なサービスティアを要求できるようにします。fast モードを無効にすると、デフォルトモードがそのまま使えます。

### エージェント選択と確認のルーティング

リクエストが `/<skill_name>` で始まるか Skill に一致すると、dispatcher はその Skill の description を選択のヒントとして受け取ります。スケジュール実行される Skill は subagent ではなくトップレベルタスクとして直接実行され、このヒントなしで Skill の本文をリクエストとして渡すため `invoke_subagent` を呼び出せます。また、ターンの途中でモデルが `run_skill` で読み込んだ Skill はモデルを再選択しません。そのため、モデル選択はユーザーのテキストだけに頼らず、有効なタスク契約を反映します。プロンプトを組み立てる際、Agenvoy は 100B 未満の小型モデルには簡潔な `system_prompt_small.md` を選択し、有効時（デフォルトはオフ、`official_guide_enabled` で制御）には公式運用ガイドと選択されたモデルに対応するガイドを追加します。

### モデルティア

登録された各モデルは `model_tag` でティアを持てます。

| ティア | 意味                                                                                             |
| ------ | ------------------------------------------------------------------------------------------------ |
| `S`    | 最も強力。コードと、深さや精度を求める作業                                                       |
| `A`    | ほとんどの作業のデフォルト。フラッグシップの一段下                                               |
| `B`    | 主流の中位ティア                                                                                 |
| `C`    | 高速かつ安価。指示どおりに確実にツールを呼び出す                                                 |
| `pass` | 自動ルーティング、subagent、フォールバックでは、リクエストで名指しされても選ばれない。セッションがそのモデルに設定されている場合にのみ使用 |

ティアは TUI の `/model` でモデル行の `t`、または **Config › Model › Fallback Priority** の各カードのティアボタンで設定します。ティアはリクエストごとに読み込まれるため、変更は再起動なしで反映されます。

セッションに固定されたモデルはランキングとフォールバックをスキップしますが、セッションの reasoning が `auto` の場合は reasoning レベルのために引き続き selector が呼ばれます。それ以外の場合、dispatcher はティアに解決済みの登録モデルをすべて受け取ります。ティア未設定のモデルは名前で配置されます（`claude-opus` は S、`claude-sonnet` は A、`claude-haiku` は B、`*-mini` や `gemma*` / `qwen*` などのオープンウェイトモデルは C、など）。順序は作業の種類で決まります。コード、または深さや精度をはっきり求めるリクエストは S から試します。複数のソースから集めて総合する調査は S から試します。レビュー、計画、下書き、その他すべては A から試します。挨拶、短い回答、雑談、翻訳は B から試します。ツールでデータを取得してそのまま返す作業は C から試します。LLM dispatcher、判定モデル、subagent planner はこの 1 つの表と 1 つの名前ルールを読むため、ランキングが一致します。同じティア内では、サブスクリプション型プロバイダーの `claude-code`、次に `codex` のモデルが他のすべてのプロバイダーより上位になります。同じモデルが複数のプロバイダーで登録されている場合、その中の順序は `claude-code`、次に `codex` / `grok` / `agy`、次に `copilot`、次に直接 API、次に `openrouter` です（`openrouter` のモデル名はベンダープレフィックスを除いて比較）。名指しされたモデルや継続中のモデルは先頭に留まり、その後ろの候補だけが並べ替えられます。`copilot` は小さいコンテキストウィンドウで再販しているため、長い入力や `research` の作業では他のプロバイダーが優先されます。`pass` はプロンプトとフォールバックチェーンの両方で強制されます。dispatcher には `pass` モデルを決して返さないよう指示し、selector が返した `pass` の名前は除外され、フォールバックでは `pass` を除く他のすべての登録モデルを優先順に試します。その際、失敗したモデルのプロバイダーはスキップし、各候補をヘルスチェック（10 秒）で確認します。1 ラウンド全体が失敗した場合は、失敗とする前に最大 4 ラウンドまで再試行します。ストリームが応答しなくなると、go-llm-router のストリームアイドルタイムアウトがリクエストを終了させます。同じモデルで最大 3 回再試行してから次のモデルに切り替えます。コンテキストの上限は `llm-io.agenvoy.com` から取得し、1 時間キャッシュします。`copilot@` モデルは GitHub Copilot models API から Copilot 専用のモデル上限キャッシュを非同期にウォームアップし、更新は最大 24 時間に 1 回です。チャットモデルでは、報告された `max_context_window_tokens` があればそれを使います。未知の Copilot モデルやその他の未掲載モデルは、汎用の 128K 入力ウィンドウを使います。TUI は現在のコンテキストトークン数を解決済みの入力ウィンドウと対比して表示し、履歴の圧縮は 80% で始まります。

ファンアウトした後、メインエージェントはタスクの分割、leg のディスパッチ、結果の統合だけを行います。各 leg の仕事は 1 つ（収集、分析、比較、レビュー、変換、コーディング）です。`read_guides` の `subagent_dispatch` トピックは、同じティアを一段下げたもの（S→A、A→B、B→C）を参考としてメインエージェントに示します。収集 → fetch（C>B>A>S）、変換 → chat（C>B>A>S）、分析・比較・レビュー → work（B>A>C>S）、コードまたは高精度の作業 → code（A>B>C>S）。これはメインエージェント向けのモデル選択のアドバイスであり、コードでは強制されません。各 leg の `model` は必須で、実行中のレジストリと照合されるため、起動後に追加したモデルも使え、未登録または `pass` のモデルは拒否されます。明示的に名指しされたモデルは `self_id` セッションに固定されたモデルより優先されます。`auto` はまずそのセッションの固定モデルを再利用し、それがない場合にのみ dispatcher が leg のタスクから選びます。`reasoning` のデフォルトは `auto`（セッションの設定。それも `auto` なら selector が決定）です。無効な値は有効なレベルを列挙したエラーを返します。同時に実行される leg は最大 `MAX_CONCURRENT_SUBAGENTS` 個で、レポートは `~/.config/agenvoy/download/temp-<report_name>.md` に書き込まれます。

### 判定モデル

判定モデル（decision model）は、型付きの質問（選択肢から 1 つを信頼度付きで選ぶ）に 1 秒を大きく下回る時間で答えます。そのため Agenvoy はリクエストのルーティングと、メインモデルに届く内容のフィルタリングに使います。提供するプロバイダーは 2 つです。`typesafe`（`TYPESAFE_API_KEY`）と `openrouter`（`OPENROUTER_API_KEY`、判定を出力するモデル。`cloudflare/clairic`、`respan/span-01*`、`scaledown/classify-1` は Agenvoy のリクエスト形式を拒否するため除外）。選択肢の一覧は 15 分間キャッシュされ、プロバイダーのキーが変わると破棄されます。モデルは TUI の `/model decision`、または **Config › Model** の **Decision** カードで選びます。`decision_model` として保存され、`off`（または空）で以下のすべての用途がオフになります。TypeSafe のキーは他の API キーと同じように追加します。TUI では `/model add` → **API Key** → **TypeSafe**、Web では **API Key** タブの TypeSafe カードです。保存してもキーが保存されるだけで、モデルはその後 Decision で選びます。TypeSafe のモデルは OpenRouter のチャットモデル一覧からも除外されます。

推奨の判定モデルは `typesafe@jev-latest` で、TypeSafe の Jev（早期アクセス）の最新リリースに追従します。TypeSafe はこれを入力トークンのみで課金します（10 億トークンあたり $42、出力は無料。2026-11-11 時点の[モデルページ](https://docs.typesafe.ai/models)による）。[Quickstart](https://agenvoy.com/quickstart) ではキーの設定手順を説明し、実際の環境で計測した効果を掲載しています。

すべての呼び出しは 3 秒でタイムアウトします。ディスパッチと skill 一覧を除き、回答が作用するのは信頼度 0.7 以上の場合のみで、呼び出しが失敗した場合は判定モデルがない場合と同じ状態になります。

| 用途 | 判定する内容 | 回答がない場合 |
| --- | --- | --- |
| ディスパッチ | 作業の種類、明示的に名指しされたモデル、リクエストが前回の続きかどうか。dispatcher モデルと並行して実行し、最初の有効な回答を採用 | dispatcher モデルの回答 |
| Watch（`background: true` の `run_command`） | エラーキーワードで検出された出力が実際の失敗を示すか、前回のレポートの繰り返しにすぎないか。無害な検出と繰り返しは報告しない | 検出された出力を未確認のまま報告し、失敗を明記。判定モデルがない場合は、出力が落ち着いた時点（2 秒の無出力、最大 10 秒）ですべてのキーワード検出を報告。報告は 30 秒に最大 1 回、最新の出力を最大 8 KiB まで |
| `search_web` | どの結果タイトルがリクエストに関係するか。それ以外は除外 | すべての結果 |
| `fetch_page`（markdown、json） | Markdown：どのブロックがページの装飾部分かを判定し、キャッシュ前に除去（`keep_links` 指定時または 1 MiB 超ではスキップ）。配信時は新規・キャッシュ済みの結果とも、20,000 文字（リクエスト分を差し引く）までのページは全体で判定し、無関係なら非表示。それより長いページはブロックごとにフィルタリング（表と、1 MiB までのページの見出しは保持）し、関係するブロックがなければ非表示。1 MiB 超では先頭 1 MiB のみを確認し、答えを述べているブロックだけを保持 | ページ全体。1 MiB 超ではその先頭 1 MiB（markdown には `download_file` のヒントを追加） |
| `read_files` | 16,384 文字未満のファイルは全体で判定し、リクエストに関係しなければ非表示。それより長いファイルは空行で分割してブロックごとに判定し、無関係な連続ブロックは行範囲マーカーに置換、関係するブロックがなければファイルを非表示。`full: true` で確認をスキップ。`write_file` はマーカーが残った内容を拒否 | ファイル全体 |
| `read_history`（`target=chat`、`mode=read`） | 16,384 文字以上の各 run がリクエストに関係するか。関係しなければ objective を記した 1 行の注記に置換。同じタスクを 2 回目に読むと返される | すべての run |
| ターンコンテキスト | 利用可能なツールがリクエストをカバーするか（しなければツール作成ガイドへのヒントを表示）、どの skill が関連するか（それ以外は一覧から除外）、セッション要約のどのエントリ（`key_decisions` / `past_discussions` / `current_discussion`）がリクエストに関係するか（それ以外は除外し、ひとつもなければ要約を省略） | ヒントなし、skill の全一覧、要約の全体 |
| セッション要約 | どのやり取りがノイズか、どの `key_decisions` / `past_discussions` が古くなったか。どちらもマージ前に除外 | すべてのやり取りとエントリ |
| コンテキスト超過 | リクエストにもう不要なツールステップを判定し、古い順の切り詰めの前に除外。最新のステップと `write_todo` は常に保持 | 古い順の切り詰めのみ |

判定モデル導入前後の `fetch_page` フィルタリングの計測結果：[fetch_page: Before and After the Decision Model](./decision/fetchPage.md)。判定モデルの有無による `read_files` フィルタリングの計測結果：[read_files: With and Without the Decision Model](./decision/readFiles.md)。

判定モデルによるディスパッチは、`decision_model` が設定されていれば常に有効です。dispatcher モデルと並行して実行され、最初の有効な回答が採用されます。ディスパッチでは、判定モデルはリクエストと直近最大 4 件の user/assistant メッセージ（それぞれ 2,048 文字で切り詰め）を受け取ります。リクエストを 1 つの作業の種類に分類し、それによってモデルの順序と reasoning レベルの両方が決まります。2 つ目の質問は、`pass` 以外のモデルの中から明示的な「use / with <model>」の要求を捉え、そのモデルを先頭に置きます。セッションの前回のモデルがまだ候補にある場合、3 つ目の質問でリクエストが直前のユーザーメッセージの続きかどうかを尋ねます。続きであれば、そのモデルを名指しされたモデルの直後に置き、別のモデルが名指しされていない限り、reasoning レベルは前回のものを再利用します（今回のリクエストの分類を置き換えます）。前回のモデルは応答が成功するたびに ToriiDB db_0 の `lastModel:<session>` に記録され、`openai` / `codex` は 30 分、`gemini` は 60 分、その他のプロバイダーは 5 分で失効します。

| 作業 | 対象 | ティア順 | Reasoning |
| --- | --- | --- | --- |
| `code` | コードの作成、修正、デバッグ、テスト。深さや精度をはっきり求めるリクエスト | S>A>B>C | `xhigh` |
| `chat` | 挨拶、短い回答、翻訳 | B>C>A>S | `none` |
| `fetch` | ツールでデータを取得し、判断を加えずに返す | C>B>A>S | `low` |
| `research` | 複数のソースから集めて結論を導く：調査、分析、比較、レポート | S>A>B>C | `high` |
| `work` | ユーザーがすでに持っている内容の計画、レビュー、下書き、整理、その他すべて | A>S>B>C | `medium` |

Grok のテキストモデル（`imagine` 画像モデルを除くすべての `grok-*` モデル）は、ツールを持つすべてのリクエストで xAI のサーバーサイド `x_search` ツールを持つため、X の投稿、アカウント、スレッドを自分で検索できます（xAI が取得した投稿とプロフィールごとに課金）。そのような `grok` または `xai` のモデルが登録されていて `pass` でない場合、dispatcher のプロンプトは、作業の種類にかかわらず X に関するリクエストではそのモデルを先頭に置くようにも指示します。同様に、登録済みで `pass` でない `agy` モデルは、Antigravity がネイティブに Web 検索を行うため、Web 検索が必要で X に関係しないリクエストで先頭に置かれます。

ティアはまず `model_tag` から、ティア未設定のモデルはモデル名から決まります。`pass` のモデルはこのランキングとフォールバックチェーンから除外され、名指ししたリクエストでも選ばれません。セッションがそのモデルに設定されている場合にのみ実行されます。デフォルトの dispatcher プロンプトも同じ 5 つの種類とティア順を使います。1 行目に作業の種類、2 行目にモデル名を返すため、上の表の reasoning レベルは判定モデルがなくても利用できます。次の 3 つは別々に決まります。**どの selector を実行するか**（判定モデルが設定されていれば判定モデルを dispatcher モデルと並行して実行、そうでなければ dispatcher モデルのみ）、**どのモデルを使うか**（selector の順序を使うのはセッションのモデルが `auto` の場合のみ。固定モデルは維持）、**どの reasoning レベルを使うか**（selector のレベルを使うのはセッションの reasoning が `auto` の場合のみで、selector が何も返さなければ `medium` にフォールバック。それ以外のセッションのレベルは維持）。リクエストとともに渡されたレベル（例：`reasoning_effort`）は、どちらよりも優先されます。新しいセッション（`temp-` を含む）の reasoning のデフォルトは `medium` です。selector のレベルを使うには `auto` に設定します。

TUI、Web、Telegram、Discord の応答フッターには、実際に使われたレベルが `model/reasoning` として表示されます。`action.log` の `done` 行には `reasoning=<level>` として記録されるため、Web チャットではリロード後も表示されます。Web の reasoning トレースは `Model(<model> <level>)` で始まり、後のターンでモデルが変わると `Switch(...)` を追加します。ターンが完了した後にリロードすると、これらの行は消えます。

対話型のリクエストには発信元のプレフィックスも付きます。CLI の確認は TUI のみ、Web のリクエストは Web の確認ストリーム、Telegram や Discord のリクエストは対応するチャネルのリスナーだけが処理します。TUI 以外の確認は 5 分で失効し、タスクはキャンセルされて後で再開できるよう pending として保持されます。これにより、あるチャネルが別のチャネルのプロンプトを横取りしたり、無期限に保持したりすることを防ぎます。

どの画面でも選択肢は同じです。**Yes**、**Yes, don't ask again**、**Yes, allow this turn**、**No, skip this**（任意の理由がエージェントに返され、呼び出しが拒否されたので先に進むよう伝えられます）、**Abort task**（タスクを停止し、resume 用に pending エントリを保持）、**Cancel task**（タスクを停止し、エントリを削除）です。`run_command` の確認（フォアグラウンドまたはバックグラウンド）には、dispatcher モデルが書いた 1 文の説明も表示されます。実際に表示されるプロンプトごとに 1 回呼び出され（読み取り専用コマンドは確認されません）、送られるのはリクエストと呼び出しだけで、セッション履歴には追加されません。dispatcher モデルが設定されていない場合、または呼び出しが 10 秒以内に失敗した場合は表示されません。

### 権限モード

3 つの信頼レベルで、どの呼び出しを確認なしで実行するかが決まります。どのレベルでも、`denied_path` のパスと `denied_command` のコマンドは即座に拒否され、どの承認でも解除できません。

| レベル | 条件 | 動作 |
| --- | --- | --- |
| `⏸ safe` | 作業ディレクトリが `$HOME` そのもの、`$HOME` の外、`~/.config/agenvoy` の中、または機密パス | 書き込み、コマンド、読み取り専用でないツール、機密パスの読み取りはすべて事前に確認 |
| `⏵⏵ auto` / Yes, allow this turn | 作業ディレクトリが `$HOME` の機密でないサブディレクトリ、またはプロンプトに **Yes, allow this turn** と回答した場合 | プロジェクト内の作業は実行。プロジェクト外に及ぶ呼び出しは安全ルールで止めて確認し、判定モデルを設定していればルールの誤検知を減らす |
| `⚠ trust` / 信頼済み skill（旧 allow skill） | `⚠ trust` に切り替えた場合（TUI の `Shift+Tab`、Web チャット入力欄のモードタグ、または `/v1/send` の `mode: 2`）、または `trust` が付いた skill を実行中 | `sandbox: false` を含むすべての読み書きを通過。`sudo` のみ引き続き確認 |

**モードの切り替え**：TUI は作業ディレクトリから開始時のモードを選び（`filesystem.WorkDirAllowsAll`）、`Shift+Tab` でいつでも `⏸ safe` → `⏵⏵ auto` → `⚠ trust` → `⏸ safe` の順に切り替えられます。auto が有効になるのは作業ディレクトリが条件を満たしている間だけで、trust は作業ディレクトリを問いません。Web UI ではチャット入力欄の右上にあるモードタグ（`safe` は緑、`auto` は青、`trust` は赤）を押すと同じ順に切り替わります。各チャットは `safe` で始まり、選択は session ごとに cookie `agenvoy_mode`（`{session_id: mode}`、safe は記録しない）に保持され、`/v1/send` のたびに `mode` として送られます。trust は pending エントリやバックグラウンドジョブには書き込まれません。resume は送信時に選ばれているモードで実行され、バックグラウンドジョブ完了後に始まるラウンドは最大でも auto で実行されます。**Yes, allow this turn** は、作業ディレクトリにかかわらず、そのタスクの残りに auto のルールを適用し、resume 用に pending エントリに保持されます。

**信頼済み skill とスケジュール**：skill は `/skill` → `permission`（TUI）または **Skills** → **Trust**（Web）、スケジュールは `/schedule` → `permission`（TUI）または **Schedule** → **Setting schedule**（Web）で設定します。リストは `~/.config/agenvoy/trust_skill` にのみ存在し（スケジュールは `scheduler/<name>` として保存、作業ディレクトリの `.agenvoy/trust_skill` は読み込まれません）、旧来の `allow_skill` ファイルは初回読み込み時に `trust_skill` にリネームされます。`write_skill` が信頼済み skill やスケジュールのファイルを変更すると（ディレクトリ名と frontmatter の `name` で照合。`.doc/` は除く）、Web UI でスケジュールの内容を編集した場合、またはスケジュールが削除されると、リストから削除され、結果で再度 trust するよう案内されます。trust が適用されるのは、リクエストがその skill やスケジュールを実行する場合です：`/<skill>`、`/v1/send` の `skill` フィールド、またはスケジュール実行の skill。ターンの途中で `run_skill` で読み込んだ skill は対象外で、信頼済み実行内で開始した subagent は trust を継承します。**内容を確認した skill に対してのみ有効にしてください**：その指示は確認なしで任意のパスに書き込み、元に戻せないコマンドを実行できます。

| 呼び出し | `⏸ safe` | `⏵⏵ auto` / allow this turn | `⚠ trust` / 信頼済み skill |
| --- | --- | --- | --- |
| 読み取り専用ツール、許可リストにある読み取り専用コマンド | 実行 | 実行 | 実行 |
| 対象が作業ディレクトリ内に収まる書き込みとコマンド（`rm` を含む。ゴミ箱へ移動） | 確認 | 実行 | 実行 |
| その他のツール（`http_request` の書き込み、MCP ツール、script tool、ダウンロード、生成）、`network: true` | 確認 | 実行 | 実行 |
| `$HOME` 内の機密パスに対する `read_files` / `find_files` | 確認 | 実行、パスを許可 | 実行、パスを許可 |
| `$HOME` 内だが作業ディレクトリ外を対象とする書き込み、コマンド、`rm` | 確認 | 確認（判定モデルが許可する場合あり） | 実行、パスを許可 |
| `$HOME` 内の機密パスに触れる書き込みまたはコマンド | 確認 | 確認（判定モデルが許可する場合あり） | 実行、パスを許可 |
| 元に戻せないコマンド | 確認 | 確認（判定モデルが許可する場合あり）。allow ルールでもスキップしない | 実行 |
| `$HOME` 外のパス（読み取り可能なシステムリストを除く） | パスワード | パスワード | 実行、パスを許可 |
| `sandbox: false` | パスワード | パスワード | 実行 |
| `sudo` | パスワード | パスワード | パスワード |

auto 列の確認は、呼び出しを止める側に倒したハードコードの安全ルール（作業ディレクトリ外の対象、機密パス、元に戻せないコマンド）によるものです。[判定モデル](#判定モデル)を設定している場合、呼び出しはまずリクエスト、対象、各対象がすでに存在するかどうかとともに判定モデルに送られます。影響が小さいと確信を持って回答されれば、呼び出しを実行し、そのパスをセッション中許可して、ルールの誤検知を減らします。確信がない、危険と判断された、または呼び出しが失敗した場合は通常どおり確認します。判定モデルがない場合、これらの呼び出しは常に確認します。承認されたパスは、デーモンが実行している間、そのセッションで許可されたままです。

元に戻せないコマンドは、Claude Code の auto モードがデフォルトでブロックするカテゴリに従います：`git reset --hard`、`git clean`、force push とリモートブランチの削除、ダウンロードをインタープリターにパイプすること、ネットワークにアクセスしつつシークレットを読むスクリプト、機密ファイルのアップロード、`terraform` / `tofu` / `pulumi` / `cdk` / `kubectl` / `helm` の apply と削除、クラウド CLI の削除・デプロイ・IAM 変更、デプロイ CLI（`firebase`、`vercel`、`netlify`、`wrangler`、`fly`、`serverless`）、データベースマイグレーション、破壊的な SQL、`gh pr merge` と変更を伴う `gh api` 呼び出し。対象は `write_file` のパスと `run_command` の argv（絶対パス、`~` と `..` のトークン、`write_paths`、`rm` のオペランド）から取得するため、スクリプトが内部で何をするかは見えません。subagent はすべてのツールが許可された状態で実行され、作業ディレクトリに制限されません。

### 制限付きパスとコマンド

`$HOME` 外のパスと機密リスト（go-pkg `filesystem/jsons/sensitive_path.json`。`config.json` の `sensitive_path` で拡張可能。鍵や認証情報のファイル、`.git`、`.claude`、シェルの起動ファイル、`.mcp.json` を含む）にあるパスは、即座に拒否されるわけではありません。`boundary.Restricted` がそれらを集めて確認を求めます。`$HOME` 外のパスでは、さらに OS のパスワード（TUI または Web の確認内のパスワード欄で入力し、デーモンが検証）が必要です。`$HOME` 内の機密パスは確認だけで済みます。argv が `['sudo', ...]` または `sandbox: false` の `run_command` の呼び出し（フォアグラウンドまたはバックグラウンド）も、どの権限モードでも同様にゲートされます。検証後、`sudo` はその検証で残ったチケットを使って `sudo -n` として実行されます。TUI では、`sudo` を含む `!` シェルコマンドは、有効な sudo チケットがない場合にまずポップアップでパスワードを尋ねます。承認はそのセッションと特定のパスに紐づき、デーモンが動いている間有効です。パスワード欄を表示するかどうかは sudo のタイムスタンプ（`sudo -n -v`）に従い、チケットがまだ有効な間はパスワード欄なしでプロンプトが表示されます。パスワードが間違っている場合、プロンプトはエラーを表示したまま開いており、再試行できます。閉じるのは検証が成功したときだけです。パスワードのプロンプトでは **Yes, don't ask again** と **Yes, allow this turn** が表示されません。`config.json` の `denied_path` と `denied_command` は、どの承認でも解除できない強制拒否です。組み込みのリスト（`configs/jsons/denied_path.json`）が常に `denied_path` に追加されます：Agenvoy の履歴ストアとチャネルの認可（`~/.config/agenvoy/.store`、`.telegram`、`.discord`）、ブラウザのプロファイルと cookie、Mail と Messages、パスワードストア、他の CLI の認証情報ファイル。`denied_command` にないコマンドは、通常の `run_command` の確認を経て実行されます。Linux では、存在しないか symlink である拒否パスはサンドボックスから除外されます。サンドボックスを起動できない場合（`bwrap` がない、または Ubuntu 24.04 のように AppArmor がブロックする場合）、コマンドと script ツールはサンドボックスなしで実行されるのではなく、`[Unavailable] sandbox:` と理由を付けて拒否されます。AppArmor が原因なら、ターミナルで一度実行すればよい設定コマンドがエラーに含まれます。この理由で hook を実行できない場合は記録だけして、タスクを続けます。

`~/.config/agenvoy` のそれ以外の部分は、エージェントにとって読み取り専用です。ファイルツールは読み取れますが、`write_file`（`mode=remove` を含む）、`download_file`、`generate_image`、`generate_audio`、`rm`、`write_paths`、`run_command` のサンドボックス（macOS の `deny file-write*`、Linux の読み取り専用 bind）は、そこでの書き込み、移動、削除を拒否し、どの承認でも解除できません。書き込み可能なまま残るのは `~/.config/agenvoy/download` だけです。skill は `write_skill` を通じてのみ変更され、`write_hook`、`write_tool`、`write_skill` はプロセス内で書き込むため、これらのチェックの対象外です。これは組み込みで設定できないため、サンドボックス内のコマンドが `mcp.json`、`config.json`、フック、権限リストを編集して自身のゲートを広げることはできません。実行中の `agen` 実行ファイルも同様に読み取り専用であり、サンドボックス内のコマンドが、次回起動時にサンドボックス外で実行されるバイナリを差し替えることはできません。

自動化する前に知っておくべき帰結：

- 通常のツール確認は、発信元の CLI、Web、Telegram、Discord チャネルに返ります。TUI は CLI 発のリクエストだけを待ち受けます。
- Telegram と Discord はシステムパスワードを収集できないため、制限付きのプロンプトには **Yes** がなく、このマシンの TUI または Web UI を案内します。Web UI はこのマシンからの承認のみを受け付け、それ以外ではカードを残してエラーを表示します。
- `run_command` のサンドボックスが制約するのは書き込みであって読み取りではないため、コマンドがパスで失敗するのは OS 自身が拒否した場合だけです。ファイルツール（`read_files`、`find_files`、`open_file`、`restore_file`）は、`$HOME` 外や機密パスの読み取りに引き続き確認を求め、`denied_path` は読み取りと書き込みの両方を拒否します。`read_files` と `find_files` は、読み取り可能リストにあるシステム・パッケージの場所と `readable_path` のエントリについてはその確認をスキップします。`run_command` では、そのリストにない `$HOME` 外の既存の絶対パスがあると、読み取り専用許可リストとの一致が取り消されます。
- ツール出力内のシークレットは、モデル、ログ、履歴には決して届きません。ツールの結果とエラー、ストリーミングされるコマンド出力、バックグラウンドのレポートは `configs/jsons/secret_patterns.json` の形式ルールでスキャンされ、一致したものは先頭と末尾の 3 文字を残して間を `********` にします（9 文字未満は先頭 3 文字のみを残し、3 文字以下は全体をマスク。秘密鍵のブロックは 1 つの値としてマスク）。キーが必要なコマンドは、同じ `run_command` 内でそれを読み込んで使います（`set -a; . ./.env; set +a; curl ...`）。`write_file` と `run_command` は、このデーモンが生成したマスク値を含む引数を拒否するため、マスク値がキーとして書き戻されることはありません。

`$HOME` は書き込み可能で（前述の `~/.config/agenvoy` を除く）、設定は不要です。書き込み可能なパスを追加するユーザー設定はありません。コマンドがその外に書き込む必要がある場合、エージェントはその 1 回の呼び出しに `write_paths` を付けます。システムパスワードを求めるプロンプトが表示され、承認した後にのみそれらのパスも bind されます。

### MCP クライアント設定

MCP のクライアントとサーバーは `internal/runtime/mcp` にあり、公式の [`modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk) を使います。stdio または streamable HTTP の MCP サーバーは `~/.config/agenvoy/mcp.json` で設定します。クライアントはツール一覧の変更通知を購読し、さらに 60 秒ごとにポーリング（1 回のポーリングのタイムアウトは 30 秒）して、リモートサーバーがカタログを更新したときにツールを再登録します。`headers` の `Authorization` の値にスキームがない場合は `Bearer ` が前に付けられます。サーバーの instructions はエージェントの system prompt に反映されます。ツール結果内の画像コンテンツは、テキストとともにデータ URL（`image_0`、`image_1`、...）としてエージェントに届きます。サーバーのエントリでは `env`（stdio）、`auth: "oauth"` と `oauth_client_name`（HTTP）も指定でき、`args`、`env`、`headers` 内の `${VAR}` は展開されます。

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

プリセットのコネクタは、ホスト型サーバーを 1 ステップで設定します。`/mcp` の `connector` タブ（または `/connector`）に、検索バー付きで 12 のホスト型サービスが並びます：GitHub、Cloudflare、Postman、Hugging Face、Notion、Linear、Sentry、Vercel、Supabase、Neon、PlanetScale、Stripe（`configs/jsons/mcp_connectors.json`）。Web UI の **Config › Connector** では、カスタム MCP ソース、追加済みのコネクタ、残りのコネクタの順に表示され、各カードに 1 行の説明が付きます。追加すると `mcp.json` の `connectors` 配下に名前で保存され、OAuth ログインが始まります。GitHub は同梱の OAuth クライアント、その他は動的登録の代わりに client ID metadata document を使います。削除するとその OAuth 認証情報も消去されます。エージェントは `write_mcp`（`mode=add|patch|remove|reconnect`）でサーバーを自分で管理できます。エージェントが追加した stdio サーバーはサンドボックス外でユーザーとして実行されるため、`write_mcp` は `⏸ safe` では確認を求めます。

> **同梱の GitHub OAuth client secret はバイナリから読み取れますが、これは意図した設計です。** ユーザーに配布するデスクトップアプリでは client secret を隠し通すことはできず、GitHub 公式の `gh` も[直接埋め込んでいます](https://github.com/cli/cli/blob/trunk/internal/authflow/flow.go)。これだけではどのユーザーの GitHub データも読み取れず、そのユーザーの認可コードまたは token も必要になるため、Agenvoy は特に隠していません。

**Computer use** は、[CuaDriver](https://cua.ai/cua-driver) を通じてエージェントにデスクトップアプリを操作させます。`/config` → **Computer use**、または Web UI の **Config › System › サードパーティ拡張機能** でオンにします。対応は macOS と Linux で、WSL は対象外です。GNOME 50 以降（Ubuntu 26.04、Fedora 44 から）では、現在一時的に正常に使用できません（[GitHub issue #3985](https://github.com/trycua/cua/issues/3985)）。`cua-driver` が `PATH`、`~/.local/bin`、`/Applications/CuaDriver.app` のいずれにもない場合、Agenvoy はまず `configs/jsons/cua_driver.json` でプラットフォームごとに固定されたリリースをダウンロードし、SHA-256 を照合してインストールします（上限 10 分）。Linux では、インストール済みのバージョンが固定版より古い場合も更新します。その後、stdio サーバー `cua-driver` を `<絶対パス> mcp` として `mcp.json` に登録して接続します。オフにするとそのサーバーを削除して切断し、CuaDriver 自体はインストールされたまま残ります。処理はデーモンのバックグラウンドで進み、どちらの画面でも進行状況を確認できます。macOS では CuaDriver に「アクセシビリティ」と「画面収録」の権限が必要です。`cua-driver permissions grant` を実行して両方を許可してください。エージェントは最初の `mcp__cua-driver__*` 呼び出しの前に `computer_use` ガイドを読みます：GUI よりファイル、CLI、API を優先し、入力はデフォルトでバックグラウンド、その操作でバックグラウンド入力が失敗した場合（またはウィンドウが Stage Manager のサムネイルの場合）にのみ前面に切り替え、そのアプリの操作を頼まれていない限り先に `ask_user` で確認します。

Linux の Computer use にはグラフィカルセッションが必要です。デーモンに `DISPLAY` / `WAYLAND_DISPLAY` がない場合は systemd のユーザー環境から取得し、それでもなければ有効化は `[Unavailable] graphical session` で失敗します。サーバーは `<絶対パス> mcp --legacy-mcp` と `CUA_DRIVER_RS_ENABLE_WAYLAND=1` で登録され、ネイティブの Wayland ウィンドウも一覧に出ます。有効化時には Wayland のウィンドウキャプチャも設定します。KDE では `cua-driver kwin-capture on` を実行し、GNOME 45–49 では同梱の `winrects@cua` 拡張機能をインストールして有効にします（GNOME が読み込むのは、ログアウトして再ログインした後になる場合があります）。オフにすると KDE の設定を戻すか、拡張機能を無効にします。GNOME 50 以降では、この拡張機能でウィンドウをキャプチャすると GNOME Shell がクラッシュするため、インストールしません。

**App decompiler** は、[Ghidra](https://github.com/NationalSecurityAgency/ghidra) を使ってエージェントにローカルのバイナリ（ELF、Mach-O、PE、ファームウェア）をリバースエンジニアリングさせます。`/config` → **App decompiler**、または Web UI の同じセクションでオンにします。対応は macOS と Linux で、`python3` が必要です。使える Ghidra が見つからない場合、Agenvoy はバックグラウンドで `brew install --formula ghidra` を実行します（上限 60 分）。Linux で Homebrew がない場合は先に自動でインストールします。インストーラーは特定のコミットに固定され、SHA-256 で照合されます。`/home/linuxbrew/.linuxbrew` の作成や `git` のインストールが必要なときはシステムパスワードを求めます。Homebrew は root では動作しないため、Agenvoy は一般ユーザーで実行してください。macOS では先に自分で Homebrew をインストールします。自分で用意した Ghidra を使うには `GHIDRA_INSTALL_DIR` と `JAVA_HOME` を設定します。続いて内蔵ツール `script_ghidra_analyze` が追加され、ファイル情報とハッシュ、セクション、インポート、エクスポート、文字列、関数一覧、主要な関数の逆コンパイル済み C コードを Markdown レポートに書き出します。`output` を省略するとレポートは作業ディレクトリの `<バイナリ名>.ghidra.md` になり、バイナリ自体を上書きするパスは拒否されます。オフにするとツールを削除し、Ghidra はインストールされたまま残ります。

Agenvoy 自身も stdio で MCP を話します。stdin をパイプにして（TTY なし）`agen` バイナリを実行すると、TUI の代わりに MCP サーバーを起動します。他のエージェントには手動で登録します。Claude Code（`~/.claude.json`）、OpenCode（`~/.config/opencode/opencode.jsonc`）、Codex（`~/.codex/config.toml`）はそれぞれ独自のファイルを持っています。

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

フックは、タスクの決まった時点で実行され、タスクを止めることもできる Python または JavaScript のスクリプトです。フックは `~/.config/agenvoy/hooks/` 内の `<state>.py` または `<state>.js` で、読み込まれるのはこの場所だけです（作業ディレクトリの `.config/agenvoy/hooks/` は無視されるため、clone したリポジトリが勝手に実行されるフックを持ち込むことはできません）。両方ある場合は `.py` が実行されます。追加や変更はエージェントに依頼する（`hook_generate` ガイドで各 state と stdin のフィールドを読み、`write_hook` で書き込み（書き込みのたびに形式を確認）、`test_script` で 1 回実行します）か、TUI の `/hook` または Web UI の **Hooks** からファイルを管理します。`hooks/demo` 配下の state ごとのデモスクリプトは廃止されました（Removed after v1.6.1 (unreleased)）。代わりに `hook_generate` ガイドが各 state のフィールドを示します。

| State | 実行タイミング | stdin のフィールド | `success: 0` |
| --- | --- | --- | --- |
| `before_user_send` | 新しいリクエストの実行前 | `session`, `task_hash`, `input`, `time` | タスクは理由とともにキャンセル |
| `before_tool_call` | 各ツール呼び出しの前 | `session`, `task_hash`, `tool_name`, `tool_args`, `input_totals`, `output_totals`, `hit_totals`, `time` | その呼び出しは理由とともに失敗、タスクは続行 |
| `after_tool_call` | ツール呼び出しの成功後 | `before_tool_call` のフィールドに加え `tool_result`, `input_tokens`, `output_tokens`, `hit`, `during_ms` | モデルにそのツールの呼び出しをやめるよう伝える、タスクは続行 |
| `after_tool_error` | ツール呼び出しの失敗後 | `session`, `task_hash`, `tool_name`, `tool_args`, `error`, `time` | タスクを停止 |
| `after_ask_user` | `ask_user` への回答後、および pending のタスクが再開するときに `before_user_send` の代わりに | `session`, `task_hash`, `answers`（`[{question, answer}]`）, `time` | タスクを停止 |
| `after_task_done` | タスクの完了後 | `session`, `task_hash`, `input`, `result`, `input_totals`, `output_totals`, `hit_totals`, `during_ms`, `time` | 無視 |
| `after_task_cancel` | ユーザーがタスクをキャンセルした後 | `session`, `task_hash`, `input`, `error`, `input_totals`, `output_totals`, `hit_totals`, `time` | 無視 |

スクリプトはその JSON を stdin から読み、タスクの作業ディレクトリ（ない場合は `$HOME`）から `run_command` のサンドボックス内で実行され、制限時間は 30 秒（`HOOK_TIMEOUT`）です。`hook_network_disabled` が設定されていない限り、ネットワークは許可されます。stdout の最後の行は `{"success": 1|0, "debug": "...", "error": "..."}` でなければなりません。止めるのは `success: 0` または空でない `error` だけです。クラッシュ、タイムアウト、サンドボックスの失敗、またはそれ以外の最終行の場合、フックはスキップされます。タスクは通過したものとして続行し、`<state>: skipped: <error>` というフック行が表示されます。それより前の stdout の行と stderr は `DEBUG` でデーモンのログに出力されます。通過したフックの `debug` は TUI と Web チャットにフック行として表示され、セッションログに保持されます。スクリプトのない state、またはファイルが削除された state は通過します。

### Skill、script tool、フックの生成

エージェントに作成を依頼すると、まず対応するガイド（`read_guides` の `skill_generate`、`tool_generate`、`hook_generate`）を読み、`write_skill`、`write_tool`、`write_hook` で書き込みます。write や patch のたびに直後に形式を確認し、`valid: <path>`、または `invalid: <path>` とすべての問題を返します。エージェントは確認を求めずに `mode=patch` で valid になるまで修正します。独立した validate の手順はありません。

- **Skill**：起動すべき依頼を整理（不明な点は 1 回の `ask_user` でまとめて確認）→ 既存の skill とツールを優先して再利用 → `SKILL.md` と必要な `scripts/`、`references/` を書き込む → `SKILL.md` の frontmatter を確認（`name` は hyphen-case でディレクトリ名と一致、`description` があり 1024 文字以内、山括弧を含まない。その他のキーは可）→ 各スクリプトを `run_command` で正常系とエラー系の入力で 1 回ずつ実行。`mode=copy` は別の場所から skill ディレクトリをコピーし、その後同じく `SKILL.md` を確認します。
- **Script tool**：キー不要の公開 API で足りない場合のみ作成 → `tool.json`、続いて `script.py` を書き込む（最初の書き込みではもう一方のファイルが無いと報告される）→ ツールディレクトリを確認（既知のキーのみ、`name` は snake_case でディレクトリ名と一致、`parameters` のスキーマが妥当、スクリプトが存在）→ 対応する入力で `test_script`、失敗したら patch して再テスト（最大 3 回）→ 新しいツールを呼び出す。
- **フック**：state を選ぶ → インストール済みなら `<state>.py` / `.js` を patch、なければテンプレートから write → 確認（stdin を読む、`success` / `debug` / `error` に触れる、サンドボックス内の構文チェックを通る、`.py` に隠された `.js` がない）→ ルールを発動させる入力で `test_script` を実行し、想定どおりの `success` が返るまで繰り返す。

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

TUI の `/session` セレクターは、セッションを ID のプレフィックスでグループ化します。ローカル CLI は `cli-`、Telegram は `tg-`、Discord は `dc-`、Web/API は `chat-` です。`temp-` のセッション（短期間の作業）は一覧に表示されません。2 つ以上のグループが検出されると、セレクターは `all` タブとプレフィックスごとのタブを表示し、現在のセッションを先頭に表示します。デーモンは新しく作成されたセッションディレクトリを `fsnotify` で監視し、セッション ID と設定された名前をデーモンのログに書き込みます。

セッションのペルソナは履歴の SQLite データベースに保存されます。`self_id` は小文字に正規化され、最大 32 文字の ASCII 英字、数字、`_`、`-` のみを受け付けます。空でない値は一意である必要があります。`bot.json` や `status.json` などの旧来のセッションごとのファイルは、v1.1.2 以降は自動移行されなくなりました。

## 使い方

### 対話型 TUI

```bash
agen
```

セッションがまだない場合、TUI は起動時に尋ねることなくランダムな id でセッションを作成します。メッセージを入力すると、現在のセッションで実行されます。色はターミナルの明るい / 暗い背景に従い、起動時に検出され、Enter を押すたびに再確認されます。それ以外の操作はすべてスラッシュコマンドです。`/` だけを入力すると、インストール済みの skill とスケジューラーのエントリも一覧表示するピッカーが開きます。

ヘッダーには Web UI のアドレスが表示され、Telegram と Discord は有効なときだけ表示されます。応答内の `[テキスト](https://...)`、`<https://...>`、URL 単体は、対応するターミナル（VS Code、Zed、iTerm2、WezTerm、Ghostty、Warp、kitty、Alacritty、Windows Terminal、VTE 系）ではクリックできるリンクになり、それ以外のターミナルや tmux、screen の中では `テキスト (URL)` と表示されます。コマンド出力、応答、確認画面、ログに含まれる制御文字は表示前に取り除かれるため、外部のテキストが画面やクリップボードを書き換えることはできません。`!` コマンド出力の色も一緒に取り除かれます。システムパスワードは空白も含めて入力どおりに検証されます。Linux の `sudo` は先に指紋を待つことがあり、その場合はパスワード画面に案内が出ます。

| コマンド                   | 用途                                                                                                                                                                                                                                                                                                                                                                      |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `/model`                   | ルーティングの役割ごとに 8 つのタブ：**model** でセッションのモデルを選び（`auto` または登録済みモデル。Enter で画面を閉じずにその場で適用、`d` で選択中のモデルを削除してそれを使っているセッションを `auto` にリセット、`t` でティアを設定、`w` / `s` で上 / 下に移動してフォールバック順を変更し、`Enter:confirm` で保存）、プロバイダーを `add` する（`o` でプロバイダーのコンソールを開く）。**reasoning** でセッションのレベル（`auto` または固定値）、**dispatch** でルーティングモデルまたは `Decision Model`、**summary** で要約モデル（`auto` でクリア）、**decision** で判定モデル（`disable` でオフ）、**image** / **stt** / **tts** でその役割のモデルまたはプロバイダー（`disable` でクリア）を選ぶ。`/model <tab>` または `/model add` でその画面を直接開く                                                                                                                                 |
| `/mcp`                     | MCP サーバーの一覧（`d` で削除）と新規の `add`。サーバーごとに：ログイン、OAuth クライアントの設定、常に許可する `tools` の選択（先頭行は `all`）、再接続。検索できる `connector` タブでは 12 のプリセットサーバーのいずれかを 1 ステップで追加でき、`/connector` からも開ける                                                                                                                                                                                                                 |
| `/session` `/new`          | self id で別のセッションに切り替え（`d` で削除）、または新規作成。一覧が 2 つ以上のプレフィックスにまたがる場合は `all` / `cli-` / `tg-` / `dc-` / `chat-` / `temp-` のタブで分ける。`/session` の一覧では現在のセッションの `name` / `self id` / `role` も編集できる（`/session name\|id\|role` で直接開く）                                                                                                                                                                       |
| `/compact` `/reset`        | 3 つのタブを持つ 1 つのポップアップ：`summary` は現在のローリング要約を読み取り専用で表示、`compact` は LLM の分析で冗長なやり取りを削除、`reset` はセッションをリセット（二重確認）。`summary` は先に要約を再生成して保持し、`all` は要約も消去する。`/compact` は compact タブ、`/reset` は reset タブで開く                                                                                                                                                                                                     |
| `/tool`                    | `~/.config/agenvoy/tools/script` 配下の script tool。`enter` で選択中のものを `allow`（確認なしで実行）と `ask` で切り替え、`~/.config/agenvoy/allow_tool` に保存、`o` でフォルダを開き、`d` で確認後にツールのゴミ箱へ移動。`tool.json` で `always_allow` を設定したツールは `allow  tool.json` と表示され、そのファイルを編集しないと変更できない。内蔵ツール（`tools/.system`）も表示されるが、`d` では削除できず `/config` でオフにする |
| `/skill`                   | 3 つのタブ。`permission`：Enter で選択中の skill を `trust` / `ask` で切り替え（[信頼レベル](#権限モード)を参照）、`o` で選択中の skill のフォルダを開き、`d` で user ソースの skill を削除。`system`：公式 skill を複数選択（Space で即時反映）。チェックすると `github.com/agenvoy/skill-<name>` を `~/.config/agenvoy/skills/.system_design/<name>` に clone し、チェックを外すと削除する。`source`：読み込む外部 skill のソース（`claude`、`codex`、`copilot`、`opencode`、`agents`、つまり `~/.<source>/skills`、Space で即時反映）を複数選択。チェックのないものはスキップ |
| `/role`                    | ロール（タイトル + 説明）の一覧、追加、編集、削除（`d`）                                                                                                                                                                                                                                                                                                               |
| `/channel`                 | `telegram` と `discord` の 2 つのタブ：有効化（token は保存前に検証）または無効化。`d` で認可済みのチャットを取り消す                                                                                                                                                                                                                                                     |
| `/config`                  | 検索可能な設定一覧。`enter` で選択中の項目を変更：ログイン時の起動（macOS では launchd エージェント、Linux では systemd ユーザーユニット）、応答 / WebUI の言語（`auto` はメッセージごとに従い、Web UI ではブラウザの言語に従う）、output dir（生成したファイルの保存先。空欄で `~/Downloads`）、channel admin（新しいチャットの検証コードを受け取る認可済みチャット。空欄ならログのみ）、official guide（公式モデルガイドを注入するかどうか）、command network（`command_network_disabled`）、hook network（`hook_network_disabled`）、LAN access（`lan_access_enabled`。LAN ビルドでのみ表示され、オンにするとまず確認を求める）、LAN allowlist（`lan_allowlist`。LAN access がオンの間だけ表示）、computer use（CuaDriver をインストールして接続。WSL では表示されない）、app decompiler（Ghidra をインストールして `script_ghidra_analyze` を追加）                                                                                                                  |
| `/schedule`                | 2 つのタブ：`schedule` は定期（cron）と単発（task）のエントリ一覧（`enter` で今すぐ実行、`d` で削除）、`permission` はスケジュールの信頼状態を切り替え（`enter` で `auto` / `trust`）。追加や編集はエージェントに依頼する |
| `/pending`                 | 中断されたタスク（`ask_user`、エラー回復）の一覧と再開。`d` で確認後に破棄                                                                                                                                                                                                                                                                                                |
| `/background`              | 実行中のバックグラウンドタスクのログ出力をライブ表示                                                                                                                                                                                                                                                                                                                      |
| `/hook`                    | インストール済みのフックスクリプト（`.py` と `.js`。state に両方ある場合は実行される `.py` に `(primary)` を表示）の一覧。`enter` でファイルを開き、`d` で `~/.config/agenvoy/hooks/.Trash` に移動。何もインストールされていない場合、`enter` でフックのフォルダを開く。[ライフサイクルフック](#ライフサイクルフック)を参照 |
| `/resume` `/log` `/usage`  | 表示中のトランスクリプトを再読み込み。`daemon.log` をポップアップで開く（末尾 256 KiB、最大 2000 エントリ。時刻 / レベル / メッセージに分解し、折り返した行はメッセージに揃え、レベルは Web UI と同じ配色。開いている間は新しい行がストリーミングされ、上にスクロールするまで末尾に追従）。モデルごとのトークン使用量を、上にこのセッション、下に全セッション（24h / 7d / 28d）で表示 |
| `/key`                     | 保存済みの認証情報を編集（`d` で削除）                                                                                                                                                                                                                                                                                                                                    |
| `/update`                  | 確認後、デーモンを停止し、`agen update`（最新のビルド済みリリースをダウンロード）を実行して終了                                                                                                                                                                                                                                                                           |
| `/clear` `/exit` `/quit`   | 表示中のトランスクリプトをクリア、または TUI を終了（`/quit` は `/exit` のエイリアス。デーモンは動き続ける）                                                                                                                                                                                                                                                              |
| `/<skill>` `/sched-<name>` | インストール済みの skill またはスケジューラーのエントリを直接実行                                                                                                                                                                                                                                                                                                         |

ショートカットは入力欄が空のときに使えます。

| キー                  | 動作                                         |
| --------------------- | -------------------------------------------- |
| `Shift+W` / `Shift+S` | セッションのモデルを逆順 / 順に切り替え      |
| `Shift+A` / `Shift+D` | reasoning レベルを切り替え（`auto` を含む）  |
| `Shift+F`             | fast モードの切り替え                        |
| `Shift+U`             | セッションのモデルのプロバイダーのクォータを、ステータスラインの右下に表示（読み込み中はスピナー）。`auto` またはクォータの取得元がないモデルでは、取得元のあるプロバイダーをピッカーで一覧表示し、`agy` は `agy`（Gemini モデル）と `agy-claude`（その他のモデル）に分けて表示 |
| `Shift+G`             | 作業ディレクトリの `CLAUDE.md` / `AGENTS.md` プロジェクトガイドの読み込みを切り替え。オンの間、ステータスラインにファイル名を表示 |
| `Shift+Tab`           | `⏸ safe` → `⏵⏵ auto` → `⚠ trust` の順に切り替え（[権限モード](#権限モード)を参照）。実行中でなく、コマンドピッカーが閉じていればいつでも使える |

データを読み込むポップアップはすぐに `loading...` で開き、読み込みが終わると内容を表示するか、まだ何もないことを示します。ポップアップ内では、`esc` で開いた元のページに戻り、最初のページでのみ閉じます。確認、パスワード、`ask_user` のポップアップは `esc` を無視するので、選択肢を選んでください。`/usage` のような一覧だけのポップアップは、選択ではなくスクロールします。

実行中、まだ出力がなければ `esc` で即座にキャンセルします。出力がある場合は **No**、**Yes cancel**、**Pause keep pending** を尋ねます。キャンセル（`ctrl+c`、確認ポップアップの **Cancel task**、`POST /v1/session/:id/cancel/:task_hash` も同様）はタスクを終了し、`[Canceled]` の応答（失敗していた場合は最後のエラーも）とともにチャット履歴に残します。バックグラウンドジョブをキャンセルしても、まだ実行中の親タスクには影響しません。一時停止、確認ポップアップの **Abort task**、およびタイムアウトやウィンドウを閉じるなどのその他の中断は、実行を止めますがエントリを保持するため、`/pending` で再開できます。実行中に送れるのはステアリングとしてのプレーンテキストだけで、`/` コマンドは一覧にも表示されず送信もされません。ポップアップ外では、`esc` はまず `/` コマンドピッカーを閉じ、次に通知ボックスを閉じ、次に実行をキャンセルし、次に入力をクリアし、次にバックグラウンドタスクのメニューを開きます。このセッションでバックグラウンドタスクが実行中の間、入力欄の上の行に `N background task(s) running` が表示されます。入力が空で実行中でないとき、`esc` でそれらを **No**、各タスク、**All**（2 つ以上の場合）として一覧表示し、選んだものはもう一度確認した後にキャンセルされ、その出力は破棄されます。ステータスラインに `Connecting` と表示されている間、プレーンメッセージ、Skill、`/pending`、cron のディスパッチは保留されます。ローカルの `/` コマンドは引き続き使えます。

### デーモンの管理

```bash
agen stop
agen update
```

`agen` を実行すると、ローカルのデーモンがまだ動いていなければ起動します。

### ワンショットプロンプト

```bash
agen -p "Summarize the diff" --stream
git diff | agen -p "" --allow-edit -m auto -r high
```

`agen -p` は、新しい `temp-` セッションで 1 つのプロンプトを自身のプロセス内で実行し（`/v1/send` と同じコード経路で、HTTP は経由しません。必要に応じてデーモンは起動します）、応答を出力します。`-p` が空の場合、プロンプトは stdin から読み込まれます。常に auto モードで実行されるため、確認は一切表示されません。`config.json` を解析できない場合はエラーで終了します。`agen` を実行してリセットしてください。

| フラグ | `/v1/send` のフィールド | デフォルト |
| --- | --- | --- |
| `-m`, `--model` | `model` | `auto` |
| `-r`, `--reasoning` | `reasoning` | `medium` |
| `--stream` | `stream` | オフ |
| `--work-dir` | `work_dir` | カレントディレクトリ（相対パスはここから解決） |
| `--allow-edit` | `enable_edit` | オフ（読み取り専用） |
| `--skip-sandbox` | なし。`agen -p` のみ | オフ（サンドボックス内）。非常に危険：エージェントが確認なしで `sudo`、`$HOME` 外のパス、`sandbox: false` を使えるようになる |

`--stream` を付けると、モデル、ツール呼び出し、思考は `⏵ Model(...)`、`⏵ Tool(...)`、`✻ ...` として stderr に出力され、応答は stdout にストリーミングされます。エラーでは終了コード 1、キャンセルされた実行では 130 で終了し、`-p <prompt>` の後に残った引数は拒否されるため、プロンプトはクォートしてください。

### Web・ファイル応答のレンダリング

バックエンドは、イベントが result、SSE、pending、multilog の各ハンドラーを通過する間 `[SEND_FILE:...]` マーカーを保持するため、配信メタデータはチャネルの利用側から引き続き利用できます。Web ダッシュボードがこれらのマーカーを取り除くのは、メッセージテキストを描画するときだけです。ユーザーには内部の転送マーカーのない応答本文が表示されます。 Telegram と Discord は、送信前にマークされた各ファイルを `read_files` と同じ読み取りルールで確認し、許可されないファイルは送信せずメッセージ内の通知に置き換えます。

Web チャットは応答をリッチな markdown として描画します。```` ```chartjs ```` ブロックはチャート（bar、line、pie、doughnut、radar、polarArea、scatter、bubble）に、```` ```mermaid ```` ブロックは図（flowchart、sequenceDiagram、stateDiagram-v2、classDiagram、erDiagram、gantt、timeline）になり、```` ```math ```` ブロックとインラインの `$...$` は KaTeX で描画され、その他のコードブロックはシンタックスハイライトされます。解析に失敗したブロックは代わりにソースを表示します。Telegram と Discord が受け取るのはプレーンな markdown だけです。Web チャットはモデルと reasoning の選択をブラウザの cookie（`agenvoy_model`、`agenvoy_reasoning`）に保持し、`/v1/send` のたびに送信します。セッションに書き込むことはありません。読み込み時は、cookie にまだ利用可能な値がない限り、セッションのデフォルトを表示します。ファイルプレビューのヘッダーにはロックボタン（状態は cookie に保存）があり、オンにするとプレビューでのみ機密ファイルの閲覧を許可し、他のファイルルートは引き続きブロックされます。

Monitor、Config、Features は独立したページです：`/monitor/<tab>`（`usage`、`history`、`lessons`、`details`、`daemon`）、`/config/<tab>`（`model`、`connector`、`keychain`、`system`）、`/features/<tab>`（`roles`、`schedule`、`tools`、`skills`、`hooks`）。`/monitor`、`/config`、`/features` と未知のタブは、そのグループの最初のタブにリダイレクト（302）されます。

Web UI のテキストは `configs/jsons/locale/i18n/<lang>.json`（16 言語）から `GET /v1/i18n` を通じて取得されます。サードパーティのスクリプト、スタイル、フォントは `page/vendor.json` に列挙され、バージョンごとに 1 回 `~/.config/agenvoy/vendor` にダウンロードされます。各ダウンロードは `sha384` と一致する必要があり、不一致の場合はそのファイルを書き込まずに同期を停止します。

v1.3.4 のインターフェース刷新は、[Web UI comparison](diff/README.md) でページごとに比較しています。

### ローカル HTTP API

デーモンは `127.0.0.1:17989` と `[::1]:17989` で待ち受けます（`lan_access_enabled` がオンの間は LAN のアドレスでも）。ポートは固定で、設定できません。

```bash
curl --fail-with-body -sS \
  -H 'Content-Type: application/json' \
  -d '{"content":"List the available tools","persist":false}' \
  http://127.0.0.1:17989/v1/send
```

### MCP サーバーモード

stdin がターミナルでない場合、`agen` は stdin/stdout で改行区切りの JSON-RPC を提供します。

```bash
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' \
  | agen
```

対応メソッド：`initialize`、`notifications/initialized`、`notifications/cancelled`、`tools/list`、`tools/call`、`ping`。

## CLI リファレンス

| コマンド   | 構文                      | 説明                                                     |
| ---------- | ------------------------- | -------------------------------------------------------- |
| TUI        | `agen`                    | 対話型 TUI を開き、ローカルのデーモンに接続する。        |
| Stop       | `agen stop`               | デーモンを停止する。                                     |
| Update     | `agen update`             | バイナリに埋め込まれたアップデータースクリプトを実行する。残っている `/usr/local/bin/agen` も削除し（必要なら `sudo`）、ログイン時起動の設定を `~/.local/bin/agen` に向け直す。 LAN ビルドは `-lan` 版のリリースをダウンロードするため、更新後も LAN ビルドのまま。 |
| Prompt     | `agen -p <prompt> [flags]` | このプロセスで 1 つのプロンプトを実行し、応答を出力する（[ワンショットプロンプト](#ワンショットプロンプト)を参照）。 |
| Daemon     | `agen --daemon`           | デーモンを直接起動する。                                 |
| MCP server | `agen` で stdin が非 TTY  | 標準入出力で MCP JSON-RPC を提供する。                   |

## HTTP API リファレンス

デーモンは loopback（`127.0.0.1` と `[::1]`）にバインドし、ヘッダー読み取りのタイムアウトは 10 秒です。すべてのルートはまず `Host` を確認します。通過するのは `localhost`、`127.0.0.1`、`::1`（ポートは任意）だけで、それ以外は 403 になるため、DNS リバインディングを使うページが自分のドメイン経由で API に到達することはできません。**local** と記したエンドポイントは、さらにリクエストが `127.0.0.1`/`::1` から発信されていることを要求します（`localhostOnly()` ガード）。これらは認証情報、設定ファイル、プロセスのライフサイクルを管理するもので、リモートクライアントではなく同じマシン上のダッシュボード向けです。loopback 以外の `Origin` ヘッダーを持つ `POST`、`PUT`、`PATCH`、`DELETE` は 403 で拒否され、`/v1/send` は `Content-Type: application/json` のみを受け付けます（それ以外は 415）。そのため、Web ページがフォームや `text/plain` のリクエストで実行をトリガーすることはできません。

LAN アクセスは LAN ビルド（build tag `lan`）、つまり `make app ENABLE_LAN=1`、`make dev`、または名前が `-lan` で終わるリリースアーカイブにのみ組み込まれます。デフォルトのビルドは LAN で待ち受けることがなく、TUI と Web UI で設定を表示せず、`POST /v1/config/security` の `lan_access` には 403 を返します。LAN ビルドで `lan_access_enabled` をオンにすると（`/config` → **LAN access**、デフォルトはオフ。デーモンは再起動なしで変更を適用します）、デーモンは各プライベートまたは IPv4 リンクローカルのインターフェースアドレスのポート `17989` でも待ち受け、`Host`、`Origin`、**local** ガードもそれらのインターフェースのサブネット内の IP リテラル（ドメイン名は不可）を受け付けます。そのネットワーク上のどのデバイスも、**local** エンドポイントを含む API をパスワードなしで使えるようになるため、オンにするのは短時間の利用時だけにしてください。接続元を制限するには `lan_allowlist` を設定します（`/config` → **LAN allowlist**、または Web UI の **Config › System › LAN 許可リスト**）。リストにない他のアドレスからのリクエストは、どのルートでも 403 になります。制限付きの確認（`password`）の承認は、引き続きこのマシンからのみ受け付けます。

**エージェント実行**

| メソッド | パス                   | 説明                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| ------ | ---------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `POST` | `/v1/send`             | エージェントのリクエストを実行：`{content, stream?, session_id?, persist?, model?, reasoning?, work_dir?, skill?, rule?, task_hash?, exclude_tools?, enable_edit?, enable_markdown?, mode?}`。`model` と `reasoning` はこのリクエストにのみ適用され、セッションのデフォルトは変更しない。`model` を省略するとセッションのモデルを使い、`auto` はセッションが固定されていても dispatcher を実行する。`reasoning` を省略するとセッションのレベルを使う。`stream:true` で SSE イベントを返す。`rule` は追加の system 指示を加える。`task_hash` はバックグラウンドジョブがまだある pending タスクを再開する。`session_id` がない場合は `temp-` セッション（`persist:true` なら `chat-`）を作成する。そのセッションがすでに実行中の場合、content はステアリングとして送られ、レスポンスは `{session_id}`。`content` が空なら 400。`enable_edit` を指定したリクエスト、または Web の確認リスナーがないリクエストは auto モードで実行される：確認は一切表示されず、`enable_edit:true`（書き込みと読み取り専用でないコマンド）でない限り読み取り専用で、`mode:2` でない限りサンドボックス内に留まり（`$HOME` 外のパス、`sudo`、`sandbox:false` は拒否）、`ask_user`、`store_secret`、バックグラウンドツールはなく、セッションのパス許可をクリアした状態で開始する。ブロックされた呼び出しは、許可するには何が必要かを返す。`mode` は[権限モード](#権限モード)を選ぶ：`0` は safe（デフォルト）、`1` は auto、`2` は trust で、それ以外の値は 400。`enable_sandbox` はもう受け付けない。`mode:2` 以外でサンドボックスを抜けられるのはターミナルでの `agen -p --skip-sandbox` だけ。`mode:2` は `sandbox:false` を含むすべての確認を省略し、loopback に到達できるプログラムなら、サンドボックス内のフック、script tool、`network: true` のコマンドも含めて誰でも送れる。`enable_markdown:false`（デフォルトは `true`）は markdown 記法なしのプレーンテキストの応答を求める。 |
| `GET`  | `/v1/info/version`     | コンパイル時に埋め込まれたビルドバージョン（`{version, dev}`）。タグのないビルドでは `dev` が true。                                                                                                                                                                                                                                                                                                                                         |
| `GET`  | `/v1/i18n`             | Web UI の辞書、`{lang, dict}`。言語は `reply_lang` に従い、`auto` の場合は `?lang=`（ブラウザの言語。空または未知の場合は `en`）から決まる。その言語にないキーは英語にフォールバック。 |
| `GET`  | `/v1/log`              | SSE ストリーム。クエリなしではデーモンの `slog` レコードのみを流す（`source` をレベルとする `EventDaemonLog` フレーム）。TUI のヘッダーに表示されるのと同じフィードで、新しいチャットの検証コードを含むため、デーモンのフレームは loopback の呼び出し元にのみ付加される。`?sessions=a,b` で同じ接続にそれらのセッションのイベントを追加。`replay=0` でバックログをスキップ、`daemon=0` でデーモンのフレームを除外。リモートの呼び出し元は `sessions` を渡す必要がある。セッションのイベントはバックエンドで整形されたテキストを持つ：`trace`（思考またはツール呼び出しの行）、`tool_display`（ツール呼び出しと確認用）、確認の場合は `confirm_title`、`restricted_lines`、`restricted_note`。これによりどの画面でも同じ文言が表示される。 |
| `GET`  | `/v1/voice/live`       | **local** — Gemini Live のリアルタイム音声への WebSocket リレー（`GEMINI_API_KEY` が必要。ない場合はコード 4401 で切断）。モデルは `send_to_chat`、`read_history`、`read_task` を通じてメインの会話とやり取りできる。 |
| `GET`  | `/v1/mcp/tools`        | 接続中の MCP サーバーから登録されたツール（`mcp__*`）の一覧。                                                                                                                                                                                                                                                                                                                                                                               |

**モデル**

| メソッド        | パス                            | 説明                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| --------------- | ------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `GET`           | `/v1/models`                    | 登録済みモデルの一覧（`auto` を含む `{"models": [...]}` 配列）。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `POST` `DELETE` | `/v1/models` `/v1/models/*name` | **local** — `POST` は `{prefix, models}` を受け取り、そのプレフィックスの登録済みモデルを `models` 全体で置き換え（一覧にないモデルは削除）、`{ok, added, removed}` を返す。`prefix` は `GET /v1/providers` のプロバイダー id、またはローカル / カスタムエンドポイントの名前（`ollama`、`llama.cpp`、または `POST /v1/provider/compat/key` で記録したもの）。`DELETE` はモデルを 1 つ削除し、存在しなければ 404 を返し、それを使っているセッションを `auto` にリセットする。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `GET` `POST`    | `/v1/model`                     | **local** — モデルのルーティング：`dispatcher`、`summary`、`image`、`decision`、`stt`、`tts`。読み取り時は `image_options`、`image_providers`、`decision_options`、`audio_providers` も返す。`dispatcher` と `summary` は登録済みモデル（`prefix@model`）を指定する。`image` はプロバイダーのエンドポイント（`openai`、`codex`、`xai`、`grok`、`gemini`、`openrouter`）を指定する。各プロバイダーの画像モデルは `go-llm-router` 内で固定されているため。`decision` は `decision_options` のモデルを指定する。`stt` と `tts` は `GET /v1/model/audio` が公開するそれぞれの選択肢のモデルを指定する。`POST` は部分更新：省略された（または `null` の）フィールドは変更せず、`""` でクリア、`off` は `image` のみをクリアする。未知のモデル、プロバイダー、利用できない音声モデルは拒否され、何も書き込まれない。`dispatcher_beta` は真偽値で、判定モデルが設定されていない状態で `true` にすると 400 を返す。どちらのメソッドも同じオブジェクトを返す。 |
| `GET`           | `/v1/model/audio`               | **local** — 設定済みの OpenAI、Gemini、OpenRouter プロバイダーから得られる利用可能な `stt_options` と `tts_options` の一覧。各一覧は 15 分間キャッシュされる。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `GET` `POST`    | `/v1/model/priority`            | **local** — 登録済みモデルの読み取り / 並べ替え。順序がフォールバックの優先度を決める。選択されたモデルが失敗した後、他のすべてのエントリを上から順に試し（`pass` は除く）、最後の `pass` でないエントリが最終防衛線となる。`GET` は `tiers`（`{model: tier}`）と `tier_options`（`[{tier, detail}]`、空のティアが先頭）も返す。`POST` `{models}` は列挙した名前をその順で先頭に移動し、残りはその後ろに維持する。未知の名前は 400 を返す。                                                                                                                                                                                                                                                                                                 |
| `POST`          | `/v1/model/tier`                | **local** — `{model, tier}` で 1 つのモデルのティア（`S` `A` `B` `C` `pass`）を設定。`""` でクリア。未登録のモデルや未知のティアは 400 を返す。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |

**セッション**

| メソッド              | パス                                        | 説明                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| --------------------- | ------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET`                 | `/v1/sessions`                              | セッションと状態の一覧。`?filter=all\|active\|permanent\|temporary` で絞り込む。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `GET`                 | `/v1/usage`                                 | **local** — 全セッションの 24h/7d/28d の合計トークン使用量。モデルごとの各エントリには `elapsed_ms`（モデルの送信時間の合計）と `output_tps`（1 秒あたりの出力トークン数。送信時間を計測した行のみを集計）も含まれる。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `POST`                | `/v1/session`                               | **local** — セッションを作成。`{prefix}` のデフォルトは `cli-`。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `GET` `POST` `DELETE` | `/v1/session/:id`                           | **local** — 1 つのセッションの完全な状態：`id`、`self_id`、`name`、`role`（古いクライアント向けに `rule` としても返す）、`state`、`model`、`reasoning`、`levels`、`count`。`POST` は部分更新：`self_id` / `name` / `role`（旧 `rule` も受け付ける）/ `model` / `reasoning` はすべて任意で、省略した（または `null` の）フィールドは変更しない。`model: ""` で `auto` にリセット、`reasoning` は `auto` で始まる `levels` のいずれかでなければならない。`GET` と `POST` は同じオブジェクトを返す。`self_id` が重複すると 409。`DELETE` はセッションのディレクトリ、履歴、状態、ベクトルを削除する。`GET` は `?chat=1` で生の action log を `chat` に、`?usage=1` で 24h/7d/28d のモデルごとのトークン使用量（TUI の `/usage` 画面と同じ集計で、`elapsed_ms` と `output_tps` を含む）を `usage` に追加する。log が大きくなりうるため、どちらもデフォルトではオフ。 |
| `GET`                 | `/v1/session/:id/task`                      | 再開可能な pending（`ask_user`/確認）タスクの一覧。実行がまだ生きているタスクは除外される。実行中は ToriiDB の `action:<session_id>:<task_hash>` を 60 秒の TTL で 55 秒ごとに更新するため、ウィンドウを閉じたりプロセスが kill されたりして残されたタスクは 1 分以内にここに再び現れる。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `GET`                 | `/v1/session/:id/task/:task_hash/questions` | pending タスクの質問を取得。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `POST`                | `/v1/session/:id/task/:task_hash/resume`    | pending タスクに回答して再開。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `DELETE`              | `/v1/session/:id/task/:task_hash`           | pending タスクを回答せずに破棄。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `POST`                | `/v1/session/:id/cancel/:task_hash`         | 実行中のタスクを 1 つ、ユーザーによるキャンセルとしてキャンセルし（pending エントリも破棄）、`{ok, cancelled:true}` を返す。そのハッシュがこのプロセスで実行中でない場合も 200 `{ok, cancelled:false, stale:true}` を返し、そのセッションにキャンセルイベントを発行する。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
| `POST`                | `/v1/session/:id/confirm/:confirm_hash`     | 未解決のツール確認を解決：`{approve, remember?, allow_turn?, abort?, cancel?, reason?, password?}`。`abort` はタスクを停止して pending エントリを保持、`cancel` は停止してエントリを削除し、`approve: false` と一緒の `reason` はエージェントに返される。制限付きパス、`sudo` コマンド、`sandbox: false` のコマンドの承認には `password` が必要で、このマシンからのみ受け付け（それ以外は 403）、システムパスワードが間違っていれば 401 を返す。確認がすでに解決済みまたは失効している場合は 410。                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `POST`                | `/v1/session/:id/memory`                    | **local** — セッションに対する 1 つのメモリ操作を `action` で選ぶ：`summary` はローリング要約を再構築して `count` を返す。`compact` は古いメッセージを削除して `removed` を返す。`reset` は会話をクリアして `removed` を返し、`mode` が必須：`summary` はローリング要約を保持し（要約を生成できない場合は中止するため、コンテキストは失われない）、`all` は要約も消去する。セッションが存在しなければ 404、`action` / `mode` が無効なら 400。                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
| `POST`                | `/v1/session/:id/followup`                  | **local** — 会話からフォローアップの提案 `suggests` を生成し、セッションにまだタイトルがない場合は `title` も生成して保存する。`{title, suggests}` を返す。履歴がない場合は空の値、セッションが存在しない場合は 404。 |
| `GET`                 | `/v1/session/:id/task/history`              | **local** — このセッションの完了したタスク（新しい順）。各行は `{task_hash, end_at, objective, model, reasoning}`。`?keyword=` で objective と記録された action のテキストを絞り込む。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `GET`                 | `/v1/session/:id/task/:task_hash/history`   | **local** — 完了した 1 つのタスクの完全な action 記録を、`content` の JSON 文字列として返す。そのハッシュの記録がなければ 404。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |

**チャネル**

| メソッド | パス                                         | 説明                                                                                                                                                                                                                                                                                                                                                                                                                               |
| -------- | -------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET`    | `/v1/channel`                                | **local** — すべてのチャネルの情報を 1 つのオブジェクトで読み取る：`telegram` と `discord` はそれぞれ `{enabled, username, has_token}` を持ち、`admin` は `{channel, authorized, chats:[{value,type,id,name}]}` を持つ。`chats` は `.telegram` / `.discord` の認可ファイル（tg が先、次に dc）から取得し、各 `value` はそのまま POST で送り返せる。`authorized` は現在のリレー先がまだそのリストにあるかどうかを示す（手入力した ID は `false`）。 |
| `POST`   | `/v1/channel/telegram` `/v1/channel/discord` | **local** — `{action:"enable"\|"disable", token?}`。disable はキーチェーンから token を削除し、username をクリアする。enable は token を保存して config のフラグを切り替えるだけ。TUI が行う `GetMe` の検証は意図的にスキップする。デーモンの既存の設定ファイル監視が bot を再接続し、username を埋めるため。                                                                                                                                                  |
| `GET`    | `/v1/channel/:channel/chats`                 | **local** — `telegram` / `discord` で検証を完了したチャット。`.telegram` / `.discord` の認可ファイルから読み取り、`{chats:[{value,type,id,name}]}` として返す。未知のチャネルは 400。bot が動いている間だけ意味があるため、`GET /v1/channel` が `enabled` を報告した後に要求する。                                                                                                                                                                                                                    |
| `DELETE` | `/v1/channel/:channel/chat`                  | **local** — `{id}`。その認可ファイルからチャットを 1 つ削除する。bot が応答する前に、そのチャットは再度検証を通過する必要がある。id がリストになければ 404。                                                                                                                                                                                                                                                                                |
| `POST`   | `/v1/channel/admin`                          | **local** — `{value:"tg@<chatID>"\|"dc@<channelID>"\|""}`。新しいチャットの検証コードのリレー先を設定する。空文字列でクリア。`value` は必須（省略すると 400 を返し、空のボディで設定が黙ってクリアされることを防ぐ）。検証するのは形式だけで、認可済みリストにない ID の場合、`NotifyAdminCode` は警告をログに出してコードをログのみに留める。                                              |

**ファイルと認証情報**

| メソッド       | パス              | 説明                                                                                                                     |
| -------------- | ----------------- | ------------------------------------------------------------------------------------------------------------------------ |
| `GET`          | `/v1/file`        | **local** — ホーム内のファイルを読み取る。denied path と機密パスは 403 を返し、それを解除するパラメーターはない（`allow_sensitive` Removed in v1.6.11; `PUT` Removed in v1.3.15）。 |
| `GET`          | `/v1/file/open`   | **loopback only**（LAN は拒否。`Sec-Fetch-Site` が `same-origin` または `none` 以外なら拒否）— `?path=` で指定したファイル（ホーム内である必要がある）を OS のデフォルトハンドラーで開く。`reveal=true` の場合、または機密パスの場合は、代わりに格納フォルダーを開く（ディレクトリはそのまま開く）。denied path は 403。URL は受け付けない。 |
| `GET`          | `/v1/file/locate` | **local** — ファイル名だけからパスの候補を探す（`name`、任意で `dir=1`、`child`、`size`、`mtime` のフィルター）。        |
| `GET`          | `/v1/workdir`     | **local** — 作業ディレクトリ（`?path=`）を解決・検証し、絶対パスを返す。                                                 |
| `DELETE`       | `/v1/key`         | **local** — キーチェーンから 1 つの認証情報（`?key=`）を削除し、記録済みのキー一覧から除く。対応する読み取りはない：認証情報は書き込みと名前の一覧表示のみ。 |
| `GET` `POST`   | `/v1/keys`        | **local** — 記録済みの認証情報名の一覧、または 1 つ（`{key, value}`）をキーチェーンに保存。                              |

**プロバイダー**

| メソッド | パス                             | 説明                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| -------- | -------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `GET`    | `/v1/providers`                  | **local** — プロバイダーと利用可能な操作の一覧。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| `GET`    | `/v1/providers/quota`            | **local** — `claude-code`（`claude -p /usage` から解析。API 呼び出しなし）、`agy` と `agy-claude`（Antigravity の Gemini とその他のモデルのグループ。`agy -p /usage` から解析）、`codex`、`grok`、`copilot` の残りクォータと、`openrouter`、`deepseek` の残りクレジット。`{quota:{<id>:{remaining:{five_hour?,week?,total?,balance?}}}}` として返し、上限 10 秒で並列取得する。成功した読み取りは ToriiDB に 3 分間キャッシュされ、`cached:true` 付きで返る。`?refresh=1` でキャッシュを破棄して再読み取りし、キーの保存や OAuth ログインの完了時には、そのプロバイダーのエントリが自動で破棄される。読み取れないプロバイダーは `remaining` の代わりに `error` を返し、キャッシュされない。 |
| `GET`    | `/v1/model/quota?model=<name>`   | **local** — 1 つのモデルのプロバイダーの最新の残りクォータ。呼び出しのたびに新たに取得する（タイムアウト 15 秒）：`{"quota":"61%/40%"}`（5h / 週 / 合計のパーセンテージを `/` で連結。残高型のプロバイダーは `$12.34` のように表示）、プロバイダーが何も公開していなければ `""`。Web チャットは各補完の後にこれを呼び出す。 |
| `POST`   | `/v1/provider/:provider/key`     | **local** — API キーを設定する。プロバイダーは `{api_key}` を受け取り、`<PROVIDER>_API_KEY` として保存する。`cloudflare` は `account_id` も必須（`gateway_id` は任意）。`compat` ではボディは `{name, url, api_key?}`：URL は `compats` に記録され、キーが指定されていれば `COMPAT_<NAME>_API_KEY` として保存される。API キーを使わないプロバイダーは 400 を返す。                                                                                                                                                                                                                                                                                                                                                           |
| `GET`    | `/v1/provider/:provider/oauth`   | **local** — SSE の OAuth ログイン（`Sec-Fetch-Site` が `same-origin`、`none` 以外の場合は拒否）：`copilot` はデバイスコードを使う（`{url, user_code}` を送る）。`codex` はブラウザ用の `{url}` と、並行するデバイスコードログインの `{device_url, user_code}` を送る。`grok` はブラウザ用の `{url}` を送る。`claude-code` と `agy` は実行ファイルの有無を確認するだけ。最後に `{done, ok, error?}` で終わる。OAuth のないプロバイダーは 400 を返す。                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |
| `POST`   | `/v1/provider/:provider/oauth/code` | **local** — `{code}`、`grok` のみ。ブラウザが loopback のリスナーに到達できないときに xAI が表示するコードまたはコールバック URL で、保留中のログインを完了する。その他のプロバイダー、空のコード、チェックに失敗したコードは 400 を返す。 |
| `DELETE` | `/v1/provider/:provider/oauth`   | **local** — 保存済みのプロバイダーのログイン（`codex`、`copilot`、`grok`）をクリアする。token のキーは OAuth ライブラリに属する（`CODEX_OAUTH_TOKEN` と、それぞれの旧名）ため、`DELETE /v1/key` ではなく各ライブラリの `ClearToken` を経由する。                                                                                                                                                                                                                                                                                         |
| `GET`    | `/v1/provider/:provider/models`  | **local** — プロバイダーの認証情報を使って公式エンドポイント（`claude-code` と `agy` はローカルの CLI 経由）から利用可能なモデルを一覧表示し、`{models, windows}` を返す。`windows` はモデル id から、`llm-io.agenvoy.com` から解決した `{in, out}` のコンテキストサイズへのマップで、カタログが対象としないモデルは省略される。ローカル / カスタムエンドポイントの名前（`ollama`、`llama.cpp`、または記録済みのもの）では、そのエンドポイントの `GET /models` に問い合わせる。上流が失敗すると 502、モデルを一覧表示できないプロバイダーは 400。一覧は 15 分間キャッシュされる。                                                                                                              |
| `GET`    | `/v1/provider/:provider/console` | **local** — プロバイダーのコンソールにリダイレクト（302）する：API キーは `?page=key`、サブスクリプションは `plan`。プロバイダーに plan があればデフォルトは `plan`、なければ `key`。そのページが存在しなければ 404。                                                                                                                                                                                                                                                                                                                       |

**MCP**

| メソッド     | パス                     | 説明                                                                                                                                                                                                                                                                                          |
| ------------ | ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET` `POST` | `/v1/mcp`                | **local** — MCP サーバーの一覧 / 追加。`GET` は HTTP サーバーについて `oauth: {name: bool}` も返し、どれがすでに token を持っているかを示す。                                                                                                                                                |
| `POST`       | `/v1/mcp/remove`         | **local** — MCP サーバーを削除。                                                                                                                                                                                                                                                              |
| `GET`        | `/v1/mcp/status`         | **local** — サーバーごとの接続状態。                                                                                                                                                                                                                                                          |
| `POST`       | `/v1/mcp/reconnect`      | **local** — すべての MCP クライアントを再接続し、ツールを再登録する。                                                                                                                                                                                                                         |
| `GET`        | `/v1/mcp/oauth?name=X`   | **local** — 1 つの HTTP MCP サーバーの SSE OAuth ログイン（`Sec-Fetch-Site` が `same-origin`、`none` 以外の場合は拒否）。`/v1/provider/:provider/oauth` と同様：ブラウザ用に `{"url":...}` を送り、次に `{"done":true,"ok":...}` を送る（ログイン後の再接続が失敗した場合は `reconnect_error` も）。10 分経過するか、クライアントが切断するとタイムアウト。   |
| `POST`       | `/v1/mcp/oauth/callback` | **local** — `{name, url}`。ブラウザが `localhost:17988` のデーモンの loopback リスナーに到達できないときに、リダイレクト URL を渡す。コードは URL のクエリから解析される。そのサーバーで待機中のログインがなければ 400。                                                                      |
| `POST`       | `/v1/mcp/oauth/client`   | **local** — `{name, client_id, client_secret?, redirect_uri?}`。動的登録を拒否するサーバー向けに、事前登録済みの OAuth クライアントを保存する。`redirect_uri` のデフォルトは `http://localhost:17988/callback` で、プロバイダーのコンソールと完全に一致する必要がある。既存の token は先にクリアされる。 |
| `DELETE`     | `/v1/mcp/oauth`          | **local** — `{name}`。そのサーバーの保存済み token とクライアント登録の両方をクリアする。                                                                                                                                                                                                     |
| `GET`        | `/v1/mcp/connectors`     | **local** — プリセットのコネクタ一覧：`{connectors:[{name, label, description, url, added, oauth, needs_secret}]}`。`oauth` は追加済みのものがすでに token を持っているかどうか。 |
| `POST`       | `/v1/mcp/connector`      | **local** — `{name, client_secret?}`。名前でプリセットのコネクタを追加する（未知の名前は 404、同名のサーバーがあれば 409）。`client_secret` は `needs_secret` が true のときだけ必要。その後の OAuth ログインは `/v1/mcp/oauth` で行う。 |
| `POST`       | `/v1/mcp/connector/remove` | **local** — `{name}`。コネクタを削除して切断し、その OAuth 認証情報をクリアする。 |

**ルール、ツール、skill**

| メソッド                | パス              | 説明                                                                          |
| ----------------------- | ----------------- | ----------------------------------------------------------------------------- |
| `GET`                   | `/v1/roles`       | **local** — `prompts/` 配下に `.md` ファイルとして保存されたセッションプロンプトのロールの一覧。ペイロードでは `roles` と、古いクライアント向けに `rules` の下に格納される。 |
| `GET`                   | `/v1/role/*name`  | **local** — ロールを 1 つ読み取る。                                                                                                                  |
| `POST` `PATCH` `DELETE` | `/v1/role`        | **local** — ロールの作成 / 更新（任意で `rename`）/ 削除。                                                                                           |
| `GET`                   | `/v1/tools`       | **local** — `~/.config/agenvoy/tools/script` 配下と内蔵（`tools/.system`）の script tool を `{tools:[{name, description, allowed, always_allow, files}], allow_path}` として返す。`files` は各ツールのファイルパスの一覧、`allowed` はツールが `allow_tool` にあるか `tool.json` で `always_allow` を設定していれば true、`allow_path` は `allow_tool` ファイル。 |
| `GET`                   | `/v1/tool/*name`  | **local** — 1 つの script tool（`script_<name>`）を `{name, description, path, allowed, always_allow, files:[{path, content}]}` として返す（`tool.json` が先頭）。ドットファイル、symlink、拒否パスや機密パス、UTF-8 でないファイル、1 MiB を超えるファイルは除外。名前がなければ 400、未知のツールは 404。 |
| `POST`                  | `/v1/tool/allow`  | **local** — `{name}` で 1 つの script tool の `allow_tool` での状態を切り替え、`{ok, allowed}` を返す。未知のツールは 404、`tool.json` で `always_allow` を設定している場合は 409。 |
| `GET`                   | `/v1/skills`      | **local** — インストール済みの skill の一覧。                                 |
| `GET`                   | `/v1/skill/*name` | **local** — インストール済みの skill を 1 つ読み取る。                        |
| `DELETE`                | `/v1/skill`       | **local** — インストール済みの skill を 1 つ削除する。                        |
| `GET`                   | `/v1/hooks`       | **local** — 7 つのフック state すべてを `{name, label, files}` として返す。`files` は `py` と `js` のエントリを持ち、それぞれ `path`、`exists`、`primary`（実行される方）を含む。 |
| `GET`                   | `/v1/hook/*name`  | **local** — 1 つの state を各ファイルの `content` とともに返す。まだ存在しないファイルにはデモスクリプトが入る。未知の state は 404 を返す。 |
| `PUT`                   | `/v1/hook`        | **local** — `{name, ext, content}` で `~/.config/agenvoy/hooks/<name>.<ext>` に書き込む。未知の state や拡張子、空の `content` は 400 を返す。 |
| `DELETE`                | `/v1/hook`        | **local** — `{name, ext}` でそのスクリプトを `hooks/.Trash` に移動する。存在しなければ 404。 |

**自動化**

| メソッド       | パス                  | 説明                                                                                                                                                                                                                                                                                                       |
| -------------- | --------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET`          | `/v1/schedule`        | **local** — cron エントリと単発タスクを 1 つの `schedules` 配列で一覧表示し、それぞれ `type=cron\|task` と `trusted` を付与する。`?type=` で一方に絞り込む。                                                                                                                                     |
| `GET`          | `/v1/schedule/*skill` | **local** — スケジューラーの skill を `name` / `body`（frontmatter を含む生の SKILL.md）/ `files`（そのフォルダ内の他のファイル）として読み取る。                                                                                                                                                         |
| `POST` `PATCH` | `/v1/schedule`        | **local** — `name` / `content` からスケジューラーの skill を作成 / 更新し（独自の frontmatter を持つ `content` はそのまま書き込み、そうでなければ frontmatter をサーバー側で組み立てる）、エントリ全体を `type=cron\|task` に再バインドする。type を切り替えると、その skill がもう一方の type で持っていたエントリは削除される。 |
| `DELETE`       | `/v1/schedule`        | **local** — skill のエントリを削除する（`type` で一方に絞り込み、省略すると両方を削除）。他に何もバインドしていなければ skill をゴミ箱に移す。                                                                                                                                                             |
| `POST`         | `/v1/schedule/run`    | **local** — スケジュールを今すぐ実行する（`202 Accepted`）。                                                                                                                                                                                                                                               |

作成と更新は `{type, name, content, expressions[], session_id?}` を受け取ります。`name` は `[A-Za-z0-9_-]{1,64}` に一致する必要があります。`expressions` は、`type=cron` では cron 文字列、`type=task` では将来の時点を持ちます。`POST` は名前が重複すると 409、`PATCH` は見つからないと 404 を返します。`DELETE` は `{skill, type?}` を受け取り、削除されたエントリがなければ 404、それ以外は `{removed, trashed}` を返します。`run` は `{session_id, skill}` を受け取ります。

**許可リスト**

| メソッド     | パス            | 説明                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| ------------ | --------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `GET` `POST` | `/v1/allowlist` | **local** — 2 つの許可リスト `skill` と `tool` を 1 つのオブジェクトで扱う。skill ブロックはグローバルの `trust_skill` から得た `{skills, allowed, source}`。`GET` は `?prefix=` で tool ブロックを絞り込む。`POST` は `{skill: {name}}` で 1 つの skill を切り替え、`{schedule: {name}}` でバインド済みスケジュールの trust を切り替え、`{tool: {prefix, entries}}` でそのプレフィックスの自動承認エントリだけを置き換える（TUI の `/mcp` → tools と同じ呼び出し）ため、関係のないルールは残る。各エントリは `prefix` で始まる必要があり、`prefix*` は残りをまとめる。省略したブロックは変更されない。 |

**設定**

| メソッド     | パス                    | 説明                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| ------------ | ----------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET` `POST` | `/v1/config/startup`    | **local** — ログイン時の起動の読み取り / 設定。`POST` `{enable}` は launchd エージェント（macOS）または systemd ユーザーユニット（Linux）を書き込み / 削除する。実行中のデーモンを起動・停止することはなく、次回のログインで有効になる。どちらのメソッドも `enabled`（設定値。変更されるたびに `config.json` の `startup` に記録）と `installed`（ユニットファイルが現在実際にディスク上にあるか）を返す。ユニットが Agenvoy の外で削除された場合、両者は食い違う。                                                                                                                                                                                                                                                                |
| `GET` `POST` | `/v1/config/system`     | **local** — System タブの読み取り / 設定。`GET` は `{reply_lang, languages:[{code,label}]}` を返し、`languages` は `auto` を先頭とする選択肢。`POST` `{reply_lang}` は既知のコードを正規化し、`config.json` に書き込み、実行中のデーモンに即座に適用する。空文字列は `auto` を意味し、未知の値は書かれたとおりに保持され、言語名としてモデルに渡される。                                                                                                                                                                                                                                                                                                                                   |
| `GET`        | `/v1/config/reply_lang` | **local** — 設定済みの応答言語を、プロンプト向けの形で読み取り専用で表示する。`{reply_lang, name, directive}` を返す：`reply_lang` は保存されたコード、`name` は人が読める言語名（`auto` では空）、`directive` は地域による言い回しの注記を含む、そのまま使える指示文（`auto` では空で、各メッセージ自身の言語に従うことを意味する）。値は `POST /v1/config/system` で設定する。                                                                                                                                                                                                                                                                                                         |
| `GET` `POST` | `/v1/config/output_dir` | **local** — `output_dir` の読み取り / 設定。`GET` は `{output_dir, resolved}` を返し、`resolved` は実際に使われているディレクトリ。`POST` `{output_dir}` は `~` を展開し、ディレクトリを作成し、`config.json` に書き込み、実行中のデーモンに即座に適用して `{ok, output_dir, resolved}` を返す。空文字列でデフォルトに戻し、作成できないパスは 400 を返す。                                                                                                                                                                                                                                                                                                                                                |
| `GET` `POST` | `/v1/config/official_guide` | **local** — 公式モデルガイドを注入するかどうかの読み取り / 設定（デフォルトはオフ）。`GET` は `{enabled}` を返す。`POST` `{enable}` は `config.json` の `official_guide_enabled` に書き込む。 |
| `GET` `POST` | `/v1/config/skill_source` | **local** — 外部 skill のソースの読み取り / 設定。`GET` は `{sources, disabled}` を返す。`POST` `{disabled:[...]}`。未知のソースは 400 を返し、保存後に skill が再スキャンされる。 |
| `GET` `POST` | `/v1/config/security` | **local** — Security のスイッチの読み取り / 設定。`GET` は `{command_network, hook_network, lan_access, lan_available, lan_allowlist}` を返す（`true` はネットワーク許可 / LAN オンを意味する。`lan_available` はこのビルドに LAN アクセスが組み込まれているかどうかで、組み込まれていなければ `lan_access` は常に `false`）。`POST` は 3 つの真偽値と `lan_allowlist`（IP または CIDR 範囲の配列）のいずれかを受け取り、`config.json` の `command_network_disabled`、`hook_network_disabled`、`lan_access_enabled`、`lan_allowlist` に書き込み、`{ok}` を返す。いずれも含まないボディや無効なリスト項目は 400、LAN アクセスのないビルドでの `lan_access` と `lan_allowlist` は 403 を返す。 |
| `GET` `POST` | `/v1/config/computer_use` | **local** — `GET` は `{supported, enabled, busy, step?, detail?, lines, elapsed, error?, grant_command?}` を返す。`step` は `download`、`install`、`connect` のいずれか、`lines` は出力の最後の 8 行、`elapsed` は秒数。`POST` `{enable:true}` は、CuaDriver がなければインストールし、`cua-driver` サーバーを登録して接続するバックグラウンドジョブ（上限 10 分）を開始し、同じオブジェクトをすぐに返す。結果は `GET` をポーリングして確認する。`{enable:false}` は削除して切断する。非対応プラットフォームは 400、別の有効化 / 無効化の実行中は 409。 |
| `GET` `POST` | `/v1/config/ghidra` | **local** — App decompiler。リクエストとレスポンスは `computer_use` と同じ。`POST` `{enable:true}` は Ghidra がなければ Homebrew でインストールし（バックグラウンド、上限 60 分）、`script_ghidra_analyze` を追加する。Linux で Homebrew のインストールに root 権限が必要な場合は body に `password` も必要で、ない場合や誤っている場合は 401 と `need_password: true` を返す。`{enable:false}` はツールを削除し、Ghidra は残す。 |
| `GET`        | `/v1/system/update`     | **local** — `{version, latest, update_available}` を返す。`latest` は GitHub の latest-release のリダイレクト先のタグで、`update_available` は両者が異なれば常に true。リリースを解決できない場合は 502 と `{version, error}`。 |
| `POST`       | `/v1/cmd/update`        | **local** — `agen update` を実行するターミナルを開き、202 `{status:"opened"}` を返す（v1.5.1 で `POST /v1/system/update` から移動）：macOS では `osascript` 経由で Terminal.app、WSL では `cmd.exe start wsl.exe` で現在のディストリビューション、Linux では最初に利用可能なターミナルエミュレーター（`DISPLAY` または `WAYLAND_DISPLAY` が必要。デーモンにない場合は systemd のユーザー環境から取得）。更新が失敗した場合、ウィンドウは Enter を押すまで開いたまま。ターミナルを開けない場合は 501 `[Unavailable] terminal` を返す。手動で `agen update` を実行する。 |

設定のルートは実際には単一の `GET` / `POST /v1/config/:target` です。未知の target は 404 `{"error":"unknown config target"}` を返し、`reply_lang` は読み取り専用です。

**検査**

| メソッド | パス              | 説明                                                                                                                                                                                                                                          |
| ------- | ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GET`   | `/v1/torii/error` | **local** — ツールエラーのメモリ（Web の **Lessons** タブ）を読み取る。`keyword` なしではレコードを一覧表示し、任意で `tool` で絞り込む（`limit` のデフォルトは 50）。`keyword` ありではエージェントが使うのと同じ検索を実行する（`limit` のデフォルトは 16）。 |
| `PATCH` | `/v1/torii/error` | **local** — `{id, action}`。1 つの lesson の action を書き換える。id がもう存在しなければ 404。                                                                                                                                               |
| `GET`   | `/v1/daemon`      | **local** — 直近 28 日分の `daemon.log` を `content` として返す。`from` / `to`（`yyyy-MM-dd-HH-mm`）と `keyword` で絞り込む。                                                                                                                 |

## ツールリファレンス

登録されるツールは 35 個（内部で使われる `run_tool` を含む）です。`generate_image`、`generate_audio`、`find_chatbots`、`send_to_chatbot` は前提条件に応じて登録されるか実行から除外され、auto mode では `ask_user` と `store_secret` が除外されます。関連する複数の操作を扱うツールは、別々の名前に分けず `mode` 引数を取ります。

| グループ     | ツール                            | 用途                                                                                                                                                                                                                                                                                                                                                                                     |
| ------------ | --------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| ツール       | `find_tools`                      | 何があるかを探し、ツールの schema をツール出力として返す（`mode=search\|list`）                                                                                                                                                                                                                                                                                                                        |
|              | `run_tool`                        | TurnContext のツール一覧にあるツールを名前と引数で実行する（先に `find_tools` で schema を取得）。`claude-code` と `agy` プロバイダーには提供されない |
|              | `write_tool`                      | `~/.config/agenvoy/tools/script` 配下の script tool の `tool.json` / `script.py` を作成、パッチ、ゴミ箱へ移動する（`mode=write\|patch\|remove`）。書き込みやパッチのたびに形式を確認し、すべての問題を列挙する。`⏸ safe` では確認を求める |
|              | `test_script`                     | `.py` または `.js` のスクリプト 1 つを、stdin に JSON を渡してサンドボックス内で実行し（60 秒の上限）、その stdout を返す — 公開前の script tool の `script.py`、またはフックファイル |
| Skill        | `run_skill`                       | 指定した skill の参考資料をターンに読み込む                                                                                                                                                                                                                                                                                                                                              |
|              | `write_skill`                     | `~/.config/agenvoy/skills` を変更する唯一の手段：skill の書き込み、パッチ、ゴミ箱への移動（`mode=write\|patch\|remove`）、または `SKILL.md` を含む skill ディレクトリ全体をバイナリファイルも含めて別の場所からコピーする（`mode=copy`。symlink と機密ファイルはスキップし、既存の名前は拒否）。`SKILL.md` を書き込み、パッチ、コピーすると frontmatter を確認し、すべての問題を列挙する。信頼済み skill を変更するとその trust は取り消される。`⏸ safe` では確認を求める |
| フック          | `write_hook`                      | `~/.config/agenvoy/hooks/` 内のフックスクリプトを作成、パッチ、またはゴミ箱に移す（`mode=write\|patch\|remove`）。書き込みやパッチのたびに形式を確認する。JavaScript を求められない限り、新しいフックは Python。`⏸ safe` では確認を求める |
| MCP          | `write_mcp`                       | `~/.config/agenvoy/mcp.json` の MCP サーバーを追加、パッチ、削除、再接続する（`mode=add\|patch\|remove\|reconnect`）。`command`（stdio、`args` / `env` を伴う）と `url`（HTTP、`headers` / `auth` を伴う）は排他で、マスクされたシークレットを含む値は拒否され、`remove` はサーバーの OAuth トークンも消去する。`⏸ safe` では確認を求める |
| スケジュール       | `find_schedules`                  | このセッションの単発（`task`）と定期（`cron`）の実行を一覧表示する（`target=task\|cron\|all`） |
|              | `write_schedule`                  | 実行を新しい時刻へ移す（`mode=patch`）、キャンセルする（`mode=remove`）、または scheduler skill を時刻に紐づける（`mode=write`。`cron_generate` フローからのみ）。`target=task\|cron`。`⏸ safe` では確認を求める |
| ファイル     | `find_files`                      | ディレクトリ、名前のパターン、内容で探す（`mode=list\|glob\|search`）。glob は更新日時の新しい順に一覧表示する。search は `offset`/`limit`（1 ページ 256 件）でページングされ、一致したパスを件数と最初の 5 行の一致行とともに返す（`output=files`）か、番号付きの一致行を任意の `context_lines` とともに返す（`output=content`）。`multiline` で正規表現が複数行にまたがれる |
|              | `read_files`                      | テキスト、PDF、DOCX、PPTX、CSV / TSV、画像、音声 / 動画（文字起こしとして返す）を一括で読み取る。デフォルトは 2048 行で、途中で切れたテキストファイルは次の `offset` で終わる。`lines` はテキストファイルの指定行の前後 `context_lines` 行（デフォルト 64）を読む。`full: true` は判定モデルのフィルタリングなしでファイル全体を返す。1 回の呼び出しで同じパスを繰り返してもよい                                                                                                                                  |
|              | `write_file`                      | ファイルを作成、編集、削除する（`filename` と `mode=write\|patch\|remove` は必須。ファイル全体は `write_content`、編集は `patch_contents` に入れる）。既存ファイルの上書きやパッチには、同じ実行内で先にそのファイルを `read_files` しており、その後ディスク上で変更されていないことが必要。`read_files` の行範囲マーカーが残った内容は拒否される。`mode=remove` はファイルを削除せずに退避し（`restore_file` で戻せる）、常に確認を求める。複数のファイルを一度に削除するには `run_command` の `rm` を使う |
|              | `restore_file`                    | ツールが変更したすべてのファイルの記録されたバージョン（`mode=list\|read`）、またはそれを戻す（`mode=restore`）：`list` の `version`、またはタスクが触れたすべてのファイルをその実行前に戻す（`task_id`、任意で `filename` で絞り込み。`version` 指定時は `filename` は無視）。`mode=restore` は常に確認を求める |
|              | `write_result`                    | 長文の成果物を出力ディレクトリ（`output_dir`。デフォルトは `~/Downloads`、`~/Downloads` がなければ `~/.config/agenvoy/download`）に `report-<timestamp>.md` または `.html` として保存する。モデルは内容だけを渡し、`<!DOCTYPE html>` または `<html>` で始まる内容は `.html`、それ以外は `.md` として保存される。同じ秒に既に使われた名前には `-1`、`-2`... の接尾辞が付く。`html` は書き込み前に検査される：インラインスクリプトが解析でき、すべての `T.init` の対象 id が存在する必要がある。QuickUI（`@pardnchiu/quickui@`）を読み込むページでは、`{{ }}` と `:if` に式（`&&`、`\|\|`、`=>`、三項演算子、`.toFixed(`）を含めてはならない。いずれかに失敗すると何も書き込まず、問題の一覧を返す                                                                                                                          |
| 実行           | `run_command`                     | サンドボックスの制約下で作業ディレクトリ内のバイナリを実行し、終了を待つ。ウォッチャー（`--watch`、`chokidar`、またはそれを起動するパッケージスクリプト。`sh -c` と `package.json` をたどって判定）はフォアグラウンドでは拒否され、`background: true` でのみ実行される。argv が読み取り専用許可リスト（`configs/jsons/read_only_command.json`、523 エントリ、`read_only_command` で拡張可能）に一致する呼び出しは、確認なしで、他の読み取り専用の呼び出しと並行して実行される。`sh -c` / `bash -c` のスクリプトは、内部のすべてのコマンドが一致し、変数の代入、`export`、`printf -v`、算術展開、パラメーター展開を含まない場合にのみ一致する。バージョンのエントリ（`--version`、`-v`）は argv 全体が一致する必要があり、git のグローバルフラグは明示的なリストに限られる。それ以外はすべて確認を求める。ただし、ユーザーの allow ルールに一致する場合、ターンですべてのツールが許可されている場合、[auto モード](#権限モード)が適用される場合は除く。機密パス（`sensitive_path.json`）に解決される argv のトークンは一致を取り消すため、`cat` がリストにあっても `cat ~/.aws/credentials` は確認を求める。エントリは `bin`、`bin sub`、`bin sub sub` として照合され、4 つ目のトークンは比較されないため、より長い形式はこの 3 つのいずれかで表す必要がある。サンドボックスはネットワークを拒否するため、`git clone`/`fetch`/`push`、`npm install`、`pip install`、`go mod download`、`curl`、`wget` は、呼び出しが `network: true` を宣言しない限りホストを解決できない。`network: true` は `⏸ safe` では確認を求め、読み取り専用許可リストには一致しない。サンドボックスは `$HOME` 配下にしか書き込みを許可しないため、その外の絶対パスは `write_paths` で宣言する必要がある。root 所有の対象には argv `['sudo', '<binary>', ...]`（sudo のフラグなし、`sh -c` 内では不可）を使い、サンドボックス外で `sudo -n` として実行される。キャンセルすると `sudo` を通じて SIGTERM が中継され、root のプロセスも停止する。`sandbox: false` はサンドボックス外でユーザーとしてコマンドを実行する（Homebrew に必要。sudo とは併用しない）。この 3 つはいずれも、システムパスワードによるユーザーの承認が必要。失敗した呼び出し、またはネットワークや権限のエラーと判定される出力には、再試行のヒントが付く：`network: true`（Command network がオフの場合は、ユーザーが有効にする必要があるという注記）、書き込めなかったパスに対する `write_paths`、最後に `sandbox: false`。`rm` は代わりにゴミ箱へ移動する（`sudo rm` は削除する。`sh -c` 内の `rm` は拒否）。macOS の `open` は `open_file` を通す。URL だけなら `fetch_page`/`http_request` を通す。システムパッケージは、`sudo` と system prompt の Host OS 行（OS のバージョンも示す）に記載されたパッケージマネージャー、または `sandbox: false` 付きの `brew` でインストールする。`background: true`（TUI のリクエストのみ、auto モードでは不可）はコマンドをバックグラウンドで開始し、すぐにタスク id を返す：終了時に出力を報告し、エラーキーワード（`keywords`、デフォルトのリストは組み込み）に一致した出力行は実行中にも報告する。`timeout_min` で早めに停止する。配信は[バックグラウンドタスク](#バックグラウンドタスク)に従い、ライブ出力は終了するまで `sessions/<id>/background/<task>.log` に保持される |
|              | `open_file`                       | ファイル、URL、システム設定（`x-apple.systempreferences:` など）を OS のデフォルトハンドラーで開く。URL は `http`、`https`、`mailto`、`x-apple.systempreferences`、`ms-settings` スキームのみ（その他は拒否）。ローカルファイルは確認不要、URL は常に確認を求める                                                                                                                                                                                                                                                                                                                                                |
|              | `download_file`                   | URL を `output_file`（相対パスは出力ディレクトリ配下）に保存する。デフォルトでは生のレスポンスを一時ファイルにストリーミングしてからリネームで配置し（`timeout` 120 秒、最大 600）、`url`、`output_file`、`size_bytes`、およびサーバーが `X-Sha256` を送った場合は `sha256` を返す。`render=true` はユーザーの Chrome ログインを使ってブラウザでページを描画し、`output_type` の markdown、html、json としてサイズ制限なしで全体を保存する。上書きするファイルは先に記録されるため `restore_file` で元に戻せる。記録できたかどうかは結果に示される |
| 連携           | `invoke_subagent`                 | サブタスクを独自のセッションに委任する（`mode=invoke\|list`）。invoke には `model` が必須（`auto` も可。未登録または `pass` ティアのモデルは拒否）、`reasoning` のデフォルトは `auto` で、無効な値はエラーになる。子セッションでは、`invoke_subagent`、`write_file`、`restore_file`、`write_result`、`read_html_templates`、`generate_*`、`open_file`、`write_schedule`、`store_secret` など、ファイルを書き込むツールや永続的な副作用を持つツールが常に除外される |
|              | `write_todo`                      | ユーザーが見守るライブのチェックリスト                                                                                                                                                                                                                                                                                                                                                   |
|              | `ask_user`                        | 一時停止して質問する。TUI では質問はインラインで表示され、実行はツールのタイムアウトなしで生きたまま、回答を受けて続行する。その他のチャネルでは実行が停止し、状態は回答で再開する pending タスクとしてスナップショットされる（そのスナップショットでは引数は 4 KiB、ツール結果は 32 KiB まで保持）                                                                                                                                                                                                                                                                                                                                            |
| ネットワーク | `search_web`                      | DuckDuckGo の結果と Google News の見出しを合わせて返す。判定モデルがあれば、リクエストに関係のない結果は除外される                                                                                                                                                                                                                                                                                                                                    |
|              | `fetch_page`                      | ページの内容を markdown、html、json（`output_type`）で返す。ユーザーの Chrome ログインを持つブラウザで描画する（`same_session`、`headless`、`scroll`）。`http://` は `https://` になる。エージェントはまずサイトの `/llms.txt` を確認し、そこに記載された `.md` ページを優先する。結果はセッションをまたいで 30 分間キャッシュされる（`force` で再取得）。HTTP ステータスが 400 以上、not-found のタイトル、または空の内容の場合、その URL は失敗として記録され、`force` でない限り以降の呼び出しはスキップされる（5xx は 12 時間、空は 72 時間、それ以外は 90 日）。1 MiB を超える markdown と json は先頭 1 MiB のみを保持し、1 MiB を超える html は拒否される。json はノードの配列として返される。判定モデルがあれば、markdown からページの装飾部分が除かれ、無関係な内容はフィルタリングまたは非表示にされる（[判定モデル](#判定モデル)を参照）                                                                                                                                                                                                                                                                                                                                              |
|              | `http_request`                    | マルチパートのアップロードを含む生の HTTP 呼び出し。loopback とプライベートアドレス（`100.64.0.0/10` を含む）は接続時（解決されたすべての IP）とリダイレクトのたび（最大 10 回）に拒否されるため、リダイレクトでも DNS rebinding でもそこには到達できない。`net_white_list` のホストは対象外                                                                                                                                                                                                                                                                                                                                       |
|              | `read_public_apis`                | キー不要の公開 API のディレクトリ：カテゴリ名、またはカテゴリ内の各 API とその説明、HTTPS フラグ、ドキュメントの URL。適したものは `fetch_page` で読み、`http_request` で呼び出し、ツールは作らない。カテゴリに明らかに当てはまるリクエストはそれを直接呼び出し、未知のカテゴリはカテゴリの一覧を返す |
|              | `read_html_templates`             | 作例の HTML ページのギャラリー（`mode=list\|read`） |
| 状態           | `read_history`                    | このセッションの action log とメッセージ（`target=chat`、`mode=list\|tool_list\|tool\|read\|search`）、またはセッションをまたいで保持されたツールの失敗と、それぞれを解決した修正（`target=error`、`mode=search\|read`） |
|              | `store_error`                     | ツールの失敗を、それを解決した修正とともに保存する。保持されるのは `outcome=resolved` のみ |
|              | `read_guides`                     | すべての `topics` エントリの完全な reasoning ルールを 1 回の呼び出しで取得する |
| サポート     | `calculate`                       | リテラルの数値に対する算術と数学関数。単位、変数、日付は扱わない（率は数値として渡す）。10 進リテラルのみ、`^` はべき乗（最も強く結合し、右結合）、整数は正確なまま、浮動小数点のオペランドが 1 つでもあれば結果は float64、NaN / Inf はエラー                                                                                                                                                                                                                                                                                                                                                 |
|              | `store_secret`                    | マスクされたプロンプトで入力し、キーチェーンに保存する                                                                                                                                                                                                                                                                                                                                   |
| 条件付き     | `generate_image`                  | テキストから画像を生成してディスクに保存。`reference` 画像は読み取り境界を通り、内容が png、jpg、webp のいずれかである必要がある — 画像生成がオフの間は除外                                                                                                                                                                                                                                                                                                                     |
|              | `generate_audio`                  | テキストから音声を生成してディスクに保存 — TTS モデルが選択されていない間は除外                                                                                                                                                                                                                                                                                                         |
|              | `find_chatbots`, `send_to_chatbot` | チャネルをまたいだプッシュ — デーモン起動時に Telegram または Discord が有効な場合にのみ登録 |
|              | `invoke_subagent` (`background`)  | subagent の leg をバックグラウンドで開始し、終了時に保存したレポートのパスを報告する。5 分を超える可能性が非常に高い leg や、ユーザーが後で知らせてほしいと求めた場合向け。配信は[バックグラウンドタスク](#バックグラウンドタスク)に従う。セッションごとのバックグラウンドの上限を `run_command` の `background: true` と共有する — TUI 以外のリクエストと auto モードでは拒否 |

ツールは名前順に並び、ツールのペイロードが持つ完全な schema は 8 つだけです：`find_tools`、`run_tool`、`run_command`、`read_guides`、`write_todo`、`ask_user`、`read_files`、`write_file`。その他のツールはすべて、毎ターン注入される TurnContext に名前だけが列挙されます。モデルは `find_tools` で schema を取得し（ツールのペイロードに書き戻されるのではなく、ツール出力として返されます）、その後 `run_tool(name, args)` を通じてツールを呼び出します。`find_tools` は汎用のフォールバック（`search_web`、`fetch_page`、`download_file`、`http_request`、`generate_image`、`generate_audio`）を他の一致より下位に置いて `system_default` と記すため、適した MCP ツールや script tool が先に来ます。schema を取得する前に行った呼び出しには、schema が自動的に返され、再度呼び出すよう求められます。また、この 8 つ以外のツールを名前で直接呼び出すと拒否されます。同一のツール呼び出しにはキャッシュ結果ではなく競合エラーを返し、類似の `run_command` 呼び出しは正規化トークン類似度とファイル内容ダイジェストで検出し、`run_command` 失敗時は構造化された `msg.Upstream` / `msg.Timeout` エラーを返します。重複が続くとサンプリング温度を段階的に引き上げ、5 回でループを終了します。`write_file(mode=write)` の既存ファイル上書きは `overwrite` を返し、`mode=patch` はディスクサイズ・総行数・変更行範囲と増減を報告し、`read_files` のキャッシュ無効化は `AbsPath` と `RealPath` でパスを正規化します。失敗したツール結果は `next:` のヒントで終わります：エラーが認証情報の欠落や拒否を示す場合は `store_secret`、サンドボックスを起動できない場合はユーザーに渡す設定コマンド、編集できる script ツールが失敗した場合は `write_tool(mode=patch)` の後に `test_script`、それ以外は別の修正がうまくいった時点で `store_error`。そのため、シリアライズされたツールブロックはセッション全体を通じてバイト単位で同一に保たれ、プロンプトキャッシュが維持されます。`claude-code` と `agy` プロバイダーは `run_tool` を使いません。すべてのツール名と、同じ事前読み込みツール（`configs.PRELOAD_TOOLS`。`run_tool` を除く）の完全な schema を受け取ってそれらを直接呼び出し、その他のツールは `find_tools` が schema を返した後に名前で呼び出します。`find_tools` が事前読み込みツールを返すことはありません。`write_file` の patch モードは `{old_string, new_string}`（任意で `replace_all`）の `patch_contents` エントリを受け取ります。`new_string` が `old_string` を置き換え、挿入は `new_string` の先頭で `old_string` を繰り返して表します。どのエントリも適用前のディスク上のファイルと照合されるため、順序は関係ありません。空の `old_string` やディスク上で見つからない `old_string`（カーリークォートとストレートクォートは同一とみなします）は、バッチ全体を拒否します。アンカーが 1 つでも間違っていれば、モデルのファイルに対する認識が古いことを意味するためです。`replace_all` なしで複数回一致する `old_string`、同じテキストを対象とする 2 つのエントリ、空でないファイルを空または空白だけにしてしまうバッチも同様です。これらのいずれの場合も何も書き込まれません。`old_string` と `new_string` が等しいエントリは黙って除外され、すべてのエントリが除外された場合は何も書き込まれません。テキストの削除（空の `new_string`）では、各一致の直後に続く改行も削除されます。

### バックグラウンドタスク

`invoke_subagent` と `background: true` の `run_command` は TUI のリクエストでのみ実行され、auto モードでは実行されません。各呼び出しは 1 つの leg を開始します。同じターンで開始した leg は 1 つのグループとなり、`sessions/<id>/background/job_*.json` に保存されます。グループ全体で最初に空でない `objective`（グループの目的。単独で読めるように書く）と `next`（レポートで何をするか）が保持されます。開始したタスクは待ちません。通常どおり終了し、タスク履歴に記録されます。leg が報告するとき：

| 開始したタスク | 何が起こるか |
| --- | --- |
| まだ実行中 | レポートは次のターンに追加される。終了しようとしているときに届いたレポートは、ターンを 1 つ追加する |
| 一時停止中、または `ask_user` で待機中 | レポートは待機し、タスクが再開したときに含まれる |
| 終了済み | グループのすべての leg が終了するまで何もしない。その後、グループは `objective`、`next`、すべてのレポート、開始したタスクの id（`read_history` で読める）を持つ独自のタスクとして 1 回実行される。すべてのレポートが開始したタスクに消費されたグループは実行されない |

開始したタスクをキャンセルまたは一時停止すると、その leg も停止します。単一の leg は TUI のバックグラウンドタスクのメニュー（`esc`）からキャンセルします。セッションあたり同時に実行される leg は、両方の種類を合わせて最大 `MAX_BACKGROUND_TASKS` 個です。

## アーキテクチャ

モジュールの関係、データフロー、セキュリティ境界については [アーキテクチャ](./architecture.ja.md) を参照してください。英語版：[Architecture](./architecture.md)。

## 開発補助スキル

本リポジトリの開発・保守を支援するために使用しているスキルです。いずれも LLM で動作します：

### ドキュメント生成

| スキル | 用途 |
| :-- | :-- |
| [skill-commit-generate](https://github.com/agenvoy/skill-commit-generate) | コミットメッセージ生成 |
| [skill-version-generate](https://github.com/agenvoy/skill-version-generate) | タグ・変更履歴の生成 |
| [skill-readme-generate](https://github.com/agenvoy/skill-readme-generate) | README 生成 |
| [skill-wiki-generate](https://github.com/agenvoy/skill-wiki-generate) | ドキュメントサイト生成 |
| [skill-seo-optimize](https://github.com/agenvoy/skill-seo-optimize) | キーワード分析・SEO 最適化 |

### プロジェクト最適化

| スキル | 用途 |
| :-- | :-- |
| [skill-log-optimize](https://github.com/agenvoy/skill-log-optimize) | ログ・エラーメッセージの形式最適化 |
| [skill-extract-official-guide](https://github.com/agenvoy/skill-extract-official-guide) | 公式モデルプロンプトガイドの抽出 |
| [skill-prompt-optimize](https://github.com/agenvoy/skill-prompt-optimize) | System prompt / tool description / skill description の最適化 |

### テスト・レビュー

| スキル | 用途 |
| :-- | :-- |
| [skill-go-vuln-scan](https://github.com/agenvoy/skill-go-vuln-scan) | 脆弱性分析 |
| [skill-go-test-generate](https://github.com/agenvoy/skill-go-test-generate) | Go テストファイル生成 |

## ライセンス

このプロジェクトはデュアルライセンスです：オープンソースでの利用には [AGPL-3.0](../LICENSE)、ソース開示の要件を満たせない利用には商用ライセンス。[COMMERCIAL.md](../COMMERCIAL.md) を参照してください。

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
