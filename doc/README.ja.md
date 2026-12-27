<p align="center">
  <picture style="margin-down: 1rem">
    <img src="./logo.svg" alt="Agenvoy" width="320">
  </picture>
</p>

<p align="center">
  <strong>Agenvoy｜ローカルで動く AI エージェントで定型作業を自動化</strong>
</p>

<p align="center">
  Agenvoy は単一の Go バイナリで動作し、PC に常駐します。記憶、スケジュール、ツール、認証情報は端末内に保存されます。<br>
  作業内容を伝えると、Agenvoy がツールを作成し、サンドボックスでテストします。作成したツールは内蔵の MCPサーバー経由で Claude Code や Codex からも利用できます。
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
  <a href="../README.md">English</a> · <a href="./README.zh.md">繁體中文</a> · <strong>日本語</strong> · <a href="./README.ko.md">한국어</a> · <a href="https://agenvoy.com/">ドキュメント</a>
</p>

> [!NOTE]
> WebUI（v1.5.0 から）と TUI（v1.6.4 から）は AI と協働で開発し、開発時間を harness のコアの最適化に充てています。v1.7.0 からは AgenvoyGuard を開発フローに正式導入し、AI との協働を全モジュールに広げて、不足しているテストの補完とすべての変更の検証に役立てています。[開発自動化の導入状況](#開発自動化の導入状況)をご覧ください。

## ベンチマーク

同じモデル・異なるハーネスで、[Terminal-Bench](https://www.tbench.ai/) の 4 タスク（`fix-git`、`prove-plus-comm`、`cobol-modernization`、`overfull-hbox`）を [harbor](https://github.com/harbor-framework/harbor) 経由で実行しました。`claude-opus-5-5`・`gpt-6.2-sol`・`gemini-4-neon`・`grok-4.7`・`deepseek-flash` は各タスク 3 回（ハーネスごとに計 12 回）、小型 MoE モデル `qwen4-35b-a3b`（OpenRouter）は実行ごとの安定性が低いため各タスク 6 回（ハーネスごとに計 24 回）です。reasoning は `deepseek-flash`（DeepSeek 公式 API、コストはすべてオフピーク料金で計算）が `low`、それ以外は `medium` です。`grok-4.7` での Grok Build（10/12）と pi（11/12）、`deepseek-flash` での pi（11/12）と opencode（10/12）を除き、どのハーネスも 12/12 を解きました。`qwen4-35b-a3b` では Agenvoy が 23/24、Codex と pi が 22/24、Grok Build が 21/24、Claude Code と opencode が 20/24 です。下表は 1 回あたりの平均（時間とコスト）で、最小値をハイライトしています。Claude Code・Codex・Grok Build は自社モデル・`deepseek-flash`・`qwen4-35b-a3b` のみで実行しました。agy は自社の `gemini-4-neon` でのみ計測しています。Google の Gemini API 形式にしか対応していないため、OpenAI／Anthropic 互換 API で提供される `deepseek-flash` や `qwen4-35b-a3b` などのサードパーティモデルには接続できず、この 2 つの比較からは外しています。

| ハーネス | `claude-opus-5-5` | `gpt-6.2-sol` | `gemini-4-neon` | `grok-4.7` | `deepseek-flash` | `qwen4-35b-a3b` |
| --- | --: | --: | --: | --: | --: | --: |
| Claude Code | 1:53<br>$0.2856 | — | — | — | 2:28<br>$0.0209 | 5:08<br>$0.0342 |
| Codex | — | 0:59<br>$0.1229 | — | — | 1:57<br>$0.0120 | 3:37<br>$0.0172 |
| agy | — | — | 1:15<br>$0.2355 | — | — | — |
| Grok Build | — | — | — | 4:40<br>$0.9428 | 1:33<br>$0.0163 | 4:11<br>$0.0653 |
| **Agenvoy** | <mark>1:21</mark><br>$0.2153 | <mark>0:40</mark><br><mark>$0.0561</mark> | <mark>0:59</mark><br><mark>$0.1774</mark> | <mark>2:51</mark><br>$0.4441 | <mark>1:03</mark><br>$0.0068 | <mark>1:17</mark><br><mark>$0.0059</mark> |
| pi | 1:45<br><mark>$0.2065</mark> | 0:56<br>$0.0562 | 1:08<br>$0.1999 | 3:52<br>$0.4759 | 1:20<br>$0.0069 | 2:20<br>$0.0113 |
| opencode | 2:28<br>$0.2892 | 1:36<br>$0.1082 | 1:42<br>$0.2051 | 2:55<br><mark>$0.3109</mark> | 2:26<br><mark>$0.0058</mark> | 4:48<br>$0.0238 |

<table style="width:100%;table-layout:fixed">
  <tr>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/ja/benchmark-terminal-bench-2026-12-10#claude-opus-5-5"><img src="./benchmark-claude-opus-5-5.svg" alt="claude-opus-5-5 での Claude Code・Agenvoy・pi・opencode の比較" width="100%"></a></td>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/ja/benchmark-terminal-bench-2026-12-10#gpt-62-sol"><img src="./benchmark-gpt-6.2-sol.svg" alt="gpt-6.2-sol での Codex・Agenvoy・pi・opencode の比較" width="100%"></a></td>
  </tr>
  <tr>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/ja/benchmark-terminal-bench-2026-12-14#gemini-4-neon"><img src="./benchmark-gemini-4-neon.svg" alt="gemini-4-neon での agy・Agenvoy・pi・opencode の比較" width="100%"></a></td>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/ja/benchmark-terminal-bench-2026-12-14#grok-47"><img src="./benchmark-grok-4.7.svg" alt="grok-4.7 での Grok Build・Agenvoy・pi・opencode の比較" width="100%"></a></td>
  </tr>
  <tr>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/ja/benchmark-terminal-bench-2026-12-14#deepseek-flash"><img src="./benchmark-deepseek-flash-grok.svg" alt="deepseek-flash での Claude Code・Codex・Grok Build・Agenvoy・pi・opencode の比較" width="100%"></a></td>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/ja/benchmark-terminal-bench-2026-12-14#qwen4-35b-a3b"><img src="./benchmark-qwen4-35b-a3b-grok.svg" alt="qwen4-35b-a3b での Claude Code・Codex・Grok Build・Agenvoy・pi・opencode の比較" width="100%"></a></td>
  </tr>
</table>

## クイックスタート

1. **インストール**（macOS / Linux。Windows では下記の PowerShell コマンドを使い、Android では内蔵の Terminal または Termux 上の Ubuntu 内で実行します。詳細は下記を参照）:

   ```bash
   curl -fsSL https://agenvoy.com/scripts/install.sh | bash
   ```

   インストーラーは完了時に TUI を開き、daemon を起動します。あとで再度開くには `agen` を実行します。
2. **モデルを追加** — `/model add` と入力し、すでに契約しているサブスクリプション（Copilot、ChatGPT、Claude）でサインインするか、API キーを貼り付けます。

あとは質問するだけです。初めての方は [Copilot のサインインから最初の回答まで 5 分](https://agenvoy.com/quickstart-install)をご覧ください。

<details>
<summary><strong>macOS</strong></summary>

MacBook でスケジュールを実行する場合は、スリープで中断されないよう次のコマンドも実行してください:

```bash
sudo pmset -c sleep 0
```

</details>

<details>
<summary><strong>Windows（WSL 経由）</strong></summary>

PowerShell を開き（通常のウィンドウで、管理者としては開かない）、次を実行します:

```powershell
irm https://agenvoy.com/scripts/install.ps1 | iex
```

スクリプトは、WSL が無効なら有効にし、Ubuntu をインストールして、その中で上記のインストールコマンドを実行します。Windows の再起動が必要な場合は、再度サインインした後にセットアップが続きます。新規の WSL は `%USERPROFILE%\.wslconfig` で CPU 1 個、メモリ 1 GB に制限されます。以後は Windows にサインインするたびに Agenvoy がバックグラウンドで起動します。デスクトップの **Agenvoy CLI** ショートカットからターミナル画面を開けます。

</details>

<details>
<summary><strong>Android</strong></summary>

内蔵の Terminal アプリがある Android 15 QPR2 / Android 16 以降（Pixel、Galaxy Z Flip 7 など）では、**開発者向けオプション → Linux 開発環境** を有効にし、Terminal を開いて `curl` をインストールしてから、上記のインストールコマンドを実行します:

```bash
sudo apt update && sudo apt install -y curl
```

その他の端末では Termux を使います。Termux では Linux バイナリを直接実行できません。Termux で `proot-distro` を使って Ubuntu をインストールし、ログインします:

```bash
pkg install proot-distro
proot-distro install ubuntu
proot-distro login ubuntu
```

Ubuntu 内で `curl` をインストールしてから、上記のインストールコマンドを実行します:

```bash
apt update && apt install -y curl
```

</details>

## セッションの様子

```text
❯ 台北の天気は？

⏺ 既存の天気ツールを確認してから、現在の天気を取得します。

  Ran 2 tool calls

⏺ 台北は現在 28°C、晴れ時々曇り、湿度 72% です。
  北東の風、風速 12 km/h。
  ⎿ 3.2s(41.5t/s)  ↑ 21.4K(11%) ↓ 133  08:12

❯ 毎朝 8 時に TSMC の株価を Telegram で報告して

⏺ 金融ツールを読み込み、毎日 08:00 のスケジュールを作成します。

  Ran 3 tool calls

⏺ 完了しました。毎日 08:00 にスケジュール済みです。結果は Telegram に送信されます。
  ⎿ 5.8s(36.2t/s)  ↑ 34.0K(17%) ↓ 210  08:13
```

最初のリクエストでは既存の script tool を見つけてリアルタイムのデータで回答し、2 つ目のリクエストではツールを cron スケジュールに結び付け、その結果を Telegram に送信します。

## 台湾発の AI Agent Harness

Agenvoy は [Pardn Chiu](https://pardn.io/) が開発した台湾発の AI Agent Harness で、会話をあなたのコンピューター上で完了した作業へと変えるために作られています。モデル、コンテキスト、ツール、リアルタイムデータ、タスクルーティング、記憶、スケジュール、実行を一つのワークフローで統合しつつ、ファイルと環境の制御はあなたの手に残します。Web インターフェースでは、自然な発話、ウェイクワード検出、割り込み可能な音声応答によるハンズフリーの音声対話にも対応しており、完全な結果はチャットに残ります。

### Agenvoy を選ぶ理由

チャットは答えをくれますが、仕事に必要なのは結果です。Agenvoy はリクエストをステップに分解し、ツールを呼び出し、あなたのコンピューター上で成果を届けます。その間も、ファイル、ツール、スケジュール、作業コンテキストの制御はあなたが握ったままです。

- **会話を成果物のある作業に変える** — リアルタイムデータの調査、ファイルの整理、複数ステップのタスクを、実際に行動して結果を報告するエージェントがこなします。
- **足りない機能を自分で補う** — キー不要の公開 API を見つけて直接呼び出し、合うものがなければ新しいツールを作成・テスト・保存して、次回すぐに再利用できるようにします。
- **エージェント間で一つのツールライブラリを共有** — Agenvoy、Claude Code、Codex などのエージェントが、作り直すことなく同じサンドボックス化されたツールを使います。
- **自動化を動かし続ける** — 一文でスケジュールを作成でき、定期的な作業はあなたの環境で実行されて結果が送信されます。
- **すべてのステップを可視化・制御可能に** — コマンド出力は TUI と Web ダッシュボードにストリーミングされ、機密パスや制限された操作には引き続き確認が必要です。
- **モデルと外部サービスを自由に接続** — タスクごとにモデルをルーティングし、画像生成、STT、TTS、stdio/HTTP MCP サーバー、OAuth、1 ステップで追加できる 12 のコネクタ（GitHub、Notion、Linear、Stripe...）、CuaDriver によるデスクトップ操作、Ghidra によるバイナリの逆コンパイルを設定できます。
- **どこからでもプライベートにアクセス** — ローカルの daemon が Telegram と Discord へ外向きに接続するため、ホストを公開したりインバウンドポートを開いたりする必要はありません。

### キーとデータを自分のマシンに

Meta Muse、OpenAI dots、Grok Bot は、いずれもベンダーが運用するクラウド VM 上であなたのエージェントを動かし、その中にあなたのログイン情報を置きます。Agenvoy はすでに所有しているコンピューター上で動作するため、何を外に出すかはあなたが決めます。

| 保証 | 詳細 |
| :-- | :-- |
| **データは自分のディスクに** | セッション、記憶、スケジュールは `~/.config/agenvoy` 配下の SQLite に保存。Agenvoy アカウントもホスト型のコピーもなし |
| **認証情報はキーチェーンに** | API キーと OAuth トークンは OS のキーチェーンに保管され、ローカルの daemon だけが使用。ツール出力内のシークレットはモデルやログに渡る前にマスク |
| **デフォルトでサンドボックス化** | コマンドは macOS では `sandbox-exec`、Linux では `bwrap` の下で実行され、その呼び出しで承認しない限りネットワークはオフ。`/config` → Command network で完全にブロックすることも可能。管理用エンドポイントは localhost にのみ応答。LAN アクセスは `make app ENABLE_LAN=1` でビルドしたバイナリにのみ存在し、`/config` で有効にするまでオフのまま。接続元を IP 許可リストで制限することも可能 |
| **モデルは自由に選択** | 信頼できるプロバイダーを使うか、Agenvoy を Ollama や LM Studio に向ければプロンプトがマシンの外に出ることはない |

## できること

<details>
<summary><strong>リアルタイムの質問にリアルタイムで答える（Web Search / Tool Generate）</strong></summary>

> 台北の天気は？
>
> エージェントが最新のデータを探し、ツールを呼び出して答えを返します。
>
> ツールが存在しなければ、公開 API を呼び出すか、ツールを作成します。

<p align="center">
  <a href="https://youtu.be/floMBsAfziY">
    <img src="https://img.youtube.com/vi/floMBsAfziY/maxresdefault.jpg" alt="Web Search / Tool Generate demo" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>一文を自動化に変える（Scheduler）</strong></summary>

> 毎朝 8 時に TSMC の株価を報告して
>
> エージェントが次の点を確認します:
>
> - 結果の送信先
> - 希望する形式
> - 実行するタイミング
>
> その後、スケジュールを自動で作成します。

<p align="center">
  <a href="https://youtu.be/5To3joKlFpU">
    <img src="https://img.youtube.com/vi/5To3joKlFpU/maxresdefault.jpg" alt="Scheduler demo" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>ローカルファイルについて質問する（File Search / RAG）</strong></summary>

> 昨年の請求書をすべて探して
>
> Prompt guide に言及しているドキュメントはどれ？
>
> エージェントがローカルファイルを検索し、直接回答します。

<p align="center">
  <a href="https://youtu.be/vqoQ6Qvl8qU">
    <img src="https://img.youtube.com/vi/vqoQ6Qvl8qU/maxresdefault.jpg" alt="File Search / RAG demo" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>複数ステップの作業を完了する（Skills / Sub-agents）</strong></summary>

> 今日の GitHub コミットをまとめて進捗レポートを作成して
>
> エージェントがタスクを分解し、ツールを呼び出し、結果を統合して返信します。

<p align="center">
  <a href="https://youtu.be/nIV1xz_HIJg">
    <img src="https://img.youtube.com/vi/nIV1xz_HIJg/maxresdefault.jpg" alt="Skills / Sub-agents demo" width="640">
  </a>
</p>

</details>

## プラグインを待つ必要なし — ツールは自分で作る

リアルタイムデータのリクエストに合うツールがないとき、エージェントはまず **キー不要の公開 API** を直接呼び出します。合うものがない場合や、自前の API にキーが必要な場合は、script tool を書き、サンドボックスでテストし、すべてのエージェントが再利用できるよう保存します。コードを書く必要はありません。

```mermaid
flowchart LR
  A[不足を検出] --> B[API を探す]
  B -->|合うものがある| D[呼び出して共有]
  B -->|合うものがない、またはキーが必要| C[作成してテスト]
  C --> D
```

### 他のエージェントにも同じ能力を（MCP Server）

Agenvoy は MCP サーバーでもあるため、この能力は Agenvoy だけのものではありません。Claude Code、Codex、OpenCode などの AI エージェントが接続して、次のことができます:

- サンドボックス化されたすべてのツールを使う
- ツールがなければ新しいツールを自動で作成する
- すべてのツールをすべてのエージェントで共有する

設定は一行だけ。すぐにツールライブラリを共有できます。デモで作成したツール: [`fetch_weather`](demo/fetch_weather/) · [`fetch_crypto_price`](demo/fetch_crypto_price/)

<details>
<summary><strong>1. Claude Code が天気ツールを作成</strong></summary>

<p align="center">
  <a href="https://youtu.be/on5IaoxBO1E">
    <img src="https://img.youtube.com/vi/on5IaoxBO1E/maxresdefault.jpg" alt="Claude Code creates a weather tool" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>2. Codex がそれを再利用し、暗号資産ツールを作成</strong></summary>

<p align="center">
  <a href="https://youtu.be/2DDFCIcbnso">
    <img src="https://img.youtube.com/vi/2DDFCIcbnso/maxresdefault.jpg" alt="Codex creates a crypto tool" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>3. Agenvoy が両方のツールをテスト</strong></summary>

<p align="center">
  <a href="https://youtu.be/KPs4o9xDFjM">
    <img src="https://img.youtube.com/vi/KPs4o9xDFjM/maxresdefault.jpg" alt="Agenvoy tests both tools" width="640">
  </a>
</p>

</details>

## すべてを一つの Go バイナリに

OpenClaw、Hermes Agent、DeepSeek Harness、pi は TypeScript または Python のプロジェクトです。Agenvoy のコアは単一の Go バイナリで、自動作成されるツールと内蔵の MCP サーバーを中心に据えています。

| 機能 | 内容 |
| :-- | :-- |
| ツールの自動生成 | 公開 API を呼び出し、合うものがなければツールを作成・サンドボックスでテスト・登録 |
| MCP サーバー & クライアント | サンドボックス化されたすべてのツールを Claude Code、Codex、あらゆる MCP クライアントと共有。外部 MCP サーバーを stdio または HTTP で呼び出し、ツールのライブ更新と OAuth に対応 |
| マルチモデルディスパッチ | 一つのインターフェースの背後に 11 のプロバイダーと任意の OpenAI 互換エンドポイント。各タスクを最適なモデルへルーティング |
| スケジューラー | skill に結び付いた単発タスクと cron タスクを、一文から作成 |
| 3 層の記憶 | コンテキストウィンドウ、セマンティックベクトル検索、全文検索可能な SQLite アーカイブ。ツールの失敗とその修正はセッションをまたいで保持 |
| サンドボックス実行 | すべてのコマンドとスクリプトを OS ネイティブのサンドボックスで実行 — Linux では bubblewrap、macOS では sandbox-exec。起動できない場合は何も実行しない |
| Skills & サブエージェント | 読み込み可能な markdown の指示パックと、複数ステップの作業のためのマルチエージェント協調 |
| ライフサイクルフック | タスクの 7 つの時点（送信前、各ツール呼び出しの前後、`ask_user` の後、完了 / キャンセル時）で動く Python または JavaScript のスクリプトが、呼び出しをブロックしたりタスクを停止したりできる。エージェント自身が作成・テスト |
| 自己改善 | 失敗したツールを書き直して再試行。ツールが触れたすべてのファイルはバージョン管理され、特定のバージョンやタスク全体を復元可能 |
| リアルタイム音声 | Web ダッシュボードが Gemini Live を通じてリアルタイムで会話し、発話の途中で割り込むことも可能 |
| ライブ出力 & リッチなチャット | コマンドの進捗を TUI と Web ダッシュボードにストリーミング。Web チャットはグラフ、Mermaid 図、数式、ハイライトされたコードを描画 |
| シークレットのマスク | ツール出力内のキーとトークンを、モデルやログに渡る前にマスク |
| 文字起こし & 画像 | 音声と動画をテキストに変換。設定したプロバイダーで画像を生成 |

**41 個の内蔵ツール**: 関連する操作は一つの名前と `mode` 引数の背後にまとめられ、毎回の実行に同梱されるスキーマは 8 つだけです。残りは必要に応じて取得されるため、プロンプトキャッシュはセッション全体を通じて維持されます。[Built-in Tools](https://agenvoy.com/built-in-tools-overview) をご覧ください。

### コアパッケージ

Agenvoy の主要な処理は、同じ作者による 7 つの MIT ライセンスのパッケージが担っています。いずれも単独で利用できます。

| パッケージ | Agenvoy での役割 |
| :-- | :-- |
| [go-llm-router](https://github.com/pardnchiu/go-llm-router) | OAuth サインインとストリーミングを含め、すべてのモデルプロバイダーに一つのインターフェースで接続 |
| [ToriiDB](https://github.com/pardnchiu/ToriiDB) | ベクトル検索に対応した組み込みキーバリューストア。セマンティック記憶とキャッシュに使用 |
| [go-scheduler](https://github.com/pardnchiu/go-scheduler) | cron タスクの実行 |
| [go-browser](https://github.com/pardnchiu/go-browser) | Web ページの取得、JavaScript のレンダリング、HTML から Markdown への変換 |
| [go-bot](https://github.com/pardnchiu/go-bot) | Telegram と Discord のアダプター |
| [QuickUI](https://github.com/pardnchiu/QuickUI) | プレーンな HTML テンプレートから Web ダッシュボードを描画 |
| [NanoMD](https://github.com/pardnchiu/NanoMD) | チャット内の Markdown、グラフ、Mermaid 図、数式を描画 |

## どこからでもエージェントと話す

同じエージェント、同じツール、同じ記憶を、ターミナル、チャットアプリ、HTTP、他の AI エージェントから使えます。

| チャネル | 使い方 |
| :-- | :-- |
| TUI | スラッシュコマンドとセッション切り替えを備えたインタラクティブなターミナル |
| Web ダッシュボード | バイナリに同梱され `http://127.0.0.1:17989` で提供。セッション、ツール、スケジュール、記憶を管理でき、インターフェースは返信言語に合わせて 16 言語に対応 |
| Telegram / Discord | ローカルの daemon が bot トークンで外向きに接続 — インバウンドポートもリバースプロキシも不要。新しいメッセージで実行中のタスクの方向を変え、`/new <message>` で別のタスクを開始 |
| REST API | OpenAI 互換の chat completions エンドポイント。`agen -p` でシェルから単発のプロンプトを実行 |
| MCP サーバー | ツールを Claude Code、Codex、OpenCode、Cursor に公開 |

<p align="center">
  <a href="https://youtu.be/oaXxrTNvLaU">
    <img src="https://img.youtube.com/vi/oaXxrTNvLaU/maxresdefault.jpg" alt="Agenvoy Web Dashboard demo" width="640">
  </a>
</p>

## 推奨セットアップ

> [!NOTE]
> **無料プランは推奨しません。** 2026-11-09（PT 午後 5:40）以降、Ollama Cloud の Free プランは従量課金制になりました。`gemma4:31b`、`gpt-oss:120b`、`gpt-oss:20b`、`nemotron-3-super`、`nemotron-3-ultra` などのホスト型モデルにはクレジットの購入が必要となり、Ollama Cloud で Agenvoy を無料で試す方法はなくなりました。Ollama でモデルをローカル実行する場合は引き続き無料ですが、小規模なローカルモデルはツール呼び出しが不安定です。最も低コストな推奨は、下記の GitHub Copilot（$10/月）です。
>
> NVIDIA NIM の無料 API も推奨しません。NIM は 2026-09-04 以降 `gpt-oss-120b` を提供しておらず、それ以降、残りのモデルの多くはタイムアウトするか応答が遅く、エージェントに必要な最低限の応答速度と基本的な推論能力を満たすものはありません。

始めるのに適した、コストパフォーマンスの高いモデル構成:

1. 日常的なメイン用途にサブスクリプションモデルを選びます。例:
   - GitHub Copilot（$10/月）— `luna` モデルを選択。クォータの消費が日常利用に十分なほど遅く、ほとんどの作業に対応できる性能
   - X Premium（$8/月）— お試しに向いているが、使用量が足りるかは各自で判断が必要
   - Google AI Pro（$19.99/月）— `agy` CLI のインストールとログインが必要
   - OpenAI ChatGPT Plus（$20/月）
   - Claude Pro（$20/月）— Claude Code のインストールとログインが必要
   - SuperGrok（$30/月）

2. **強く推奨:** TypeSafe の Jev を decision model として追加します。[TypeSafe Console](https://console.typesafe.ai/keys) でキーを作成し、`/model add` → **API Key** → **TypeSafe** で追加してから、`/model` → **decision** で `typesafe@jev-latest` を選びます。課金は入力トークンのみ（10 億トークンあたり $42、出力は無料。2026-11-11 時点の [TypeSafe のモデルページ](https://docs.typesafe.ai/models)による）で、無関係な skill、記憶エントリ、検索結果、ページの定型部分、無関係なファイルや履歴の読み取りを各ターンから除外します。作者のマシンでは、skill エントリの 95.8% をターンコンテキストから除外できました。設定手順と測定結果: [Quickstart](https://agenvoy.com/quickstart-decision)。ページとファイルのフィルタリングの測定結果: [fetch_page](decision/fetchPage.md)、[read_files](decision/readFiles.md)。

## 実証された設計

Agenvoy は以下の設計方針をすでに実装しており、その後ほかのチームも同様のアプローチを採用しています。これは、これらの方針がエージェントが実際に直面する現実の問題を解決していることを裏付けています。各マイルストーンは公開されたコミットまたはリリースにリンクしているため、ご自身で確認できます。

<details>
<summary><strong>タイムラインを表示</strong></summary>

| Agenvoy での実装 | 設計 | 他所での同様の方針 |
| :-- | :-- | :-- |
| 2025-06-28 [Implement core application](https://github.com/agenvoy/cim-prototype/commit/df4fa95a01)<br>2025-06-29 [add traditional memory structure](https://github.com/agenvoy/cim-prototype/commit/d9a109c270) | 要約ベースの記憶による無制限のコンテキスト | 2025-11-24 [Claude client-side compaction](https://platform.claude.com/docs/en/release-notes/overview#november-24-2025) |
| 2026-01-04 [bubblewrap sandbox](https://github.com/pardnchiu/HakoRun/commit/87af1ba486)<br>2026-02-01 [harden bubblewrap sandbox](https://github.com/pardnchiu/HakoRun/commit/0cae0ed8c5)<br>2026-03-07 [block sensitive paths and credentials](https://github.com/agenvoy/Agenvoy/commit/fdaaa62b3b)<br>2026-03-18 [sandbox execution with bubblewrap](https://github.com/agenvoy/Agenvoy/commit/1f458d3596) | 安全なエージェントのためのサンドボックスモード | 2026-03-16 [NVIDIA NemoClaw](https://blogs.nvidia.com.tw/blog/nvidia-announces-nemoclaw) |
| 2026-02-07 [Copilot device code login](https://github.com/agenvoy/Agenvoy/commit/3d4020dfb2)<br>2026-04-04 [OpenAI Codex (OAuth) provider](https://github.com/agenvoy/Agenvoy/commit/748b551ce1) | 既存の AI サブスクリプションでサインイン | 2026-09-29 [Pi 0.99.0 Sign in with ChatGPT](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/providers.md#authenticate-interactively) |
| 2026-02-27 [LLM-driven agent routing](https://github.com/agenvoy/Agenvoy/commit/0514cc1127)<br>2026-03-10 [configurable dispatcher model selection](https://github.com/agenvoy/Agenvoy/commit/e4274818e7)<br>2026-04-15 [strengthen agent tier routing](https://github.com/agenvoy/Agenvoy/commit/055af67e44)<br>2026-06-10 [tiered routing across providers](https://github.com/agenvoy/Agenvoy/commit/d3c5d9f63a)<br>2026-09-11 [configurable model tiers for agent and subagent routing](https://github.com/agenvoy/Agenvoy/commit/2032737d23)<br>2026-09-11 [model tier controls on fallback priority](https://github.com/agenvoy/Agenvoy/commit/b393d22f12) | 各タスクを最適なモデルへルーティング | 2026-09-14 [Copilot auto model selection tiers: efficiency / balance / intelligence](https://github.blog/changelog/2026-09-14-configure-cost-and-quality-in-copilot-auto-model-selection/)<br>2026-09-29 [Pi 0.99.0 virtual models: per-request model and thinking level](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/virtual-models.md)<br>2026-09-29 [Pi 0.99.0 classifier models](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/llama-cpp.md#classification) |
| 2026-03-23 [script tool support with sandboxed execution](https://github.com/agenvoy/Agenvoy/commit/eb789ef4be)<br>2026-05-14 [script tool scaffolding skill](https://github.com/agenvoy/Agenvoy/commit/33a62c9161)<br>2026-06-05 [script tool runtime metadata](https://github.com/agenvoy/Agenvoy/commit/74ac5bf7eb) | カスタムの JS / Python ツールをサンドボックスで実行 | 2026-09-29 [Pi 0.99.0 codemode: model-written JavaScript in a QuickJS sandbox](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/cli.md#enable-codemode) |
| 2026-04-02 [deferred tool loading with search_tools](https://github.com/agenvoy/Agenvoy/commit/650711b764)<br>2026-05-05 [MCP client adapter with stdio/HTTP transports](https://github.com/agenvoy/Agenvoy/commit/bda9b15a08)<br>2026-06-07 [tool search registry](https://github.com/agenvoy/Agenvoy/commit/679d5544c7)<br>2026-08-08 [MCP OAuth flow](https://github.com/agenvoy/Agenvoy/commit/751e97c541) | すべてを宣言せず、必要に応じてツールを読み込む | 2026-09-29 [Pi 0.99.0 built-in MCP + tool_search](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/mcp.md) |
| 2026-04-17 [invoke_subagent tool](https://github.com/agenvoy/Agenvoy/commit/db690a51d4)<br>2026-04-25 [session action logs](https://github.com/agenvoy/Agenvoy/commit/a78ae4e4c1)<br>2026-04-25 [session log streaming endpoint](https://github.com/agenvoy/Agenvoy/commit/78806be270)<br>2026-04-28 [subagent name dispatch](https://github.com/agenvoy/Agenvoy/commit/fb20bab34a) | サブエージェントを呼び出し、そのログを追跡 | 2026-08-03 [Claude Code cross-session messaging](https://code.claude.com/docs/en/whats-new/2026-w32) |
| 2026-05-28 [extension tool loading](https://github.com/agenvoy/Agenvoy/commit/d92d37512b)<br>2026-05-28 [extension install and upload skills](https://github.com/agenvoy/Agenvoy/commit/4566ef49ae)<br>2026-05-29 [extension marketplace](https://github.com/agenvoy/Agenvoy/commit/ddc9b02903)<br>2026-06-08 [ext_ extension tools and scaffolding](https://github.com/agenvoy/Agenvoy/commit/2f2ba6e3ae) | すべてがプラグイン | 2026-08-13 [DeepSeek Harness: everything is a plugin](https://www.deepseek.com/harness/en/) |
| 2026-06-03 [ask_user interruption async resume](https://github.com/agenvoy/Agenvoy/commit/137b322243)<br>2026-06-04 [preserve in-progress action memory across interruptions](https://github.com/agenvoy/Agenvoy/commit/a6b5e98f39)<br>2026-06-29 [pending task resume](https://github.com/agenvoy/Agenvoy/commit/757493e53b)<br>2026-07-03 [write_todo checklist flow](https://github.com/agenvoy/Agenvoy/commit/3b7c69cd05) | 長時間タスクをチェックポイントから再開 | 2026-08-04 [pi harness v2 in-memory storage](https://github.com/earendil-works/pi/commit/1d0c974713)<br>2026-08-05 [pi indexed harness recovery queries](https://github.com/earendil-works/pi/commit/591f22a618)<br>2026-08-05 [pi validate harness recovery record logs](https://github.com/earendil-works/pi/commit/a5953d2e15)<br>2026-08-05 [pi harness v2 jsonl backend](https://github.com/earendil-works/pi/commit/651d5d6a53)<br>2026-08-06 [pi atomic writes + torn-tail truncation](https://github.com/earendil-works/pi/commit/a838c069e6)<br>2026-08-14 [pi AgentHarness R3 generation recovery](https://github.com/earendil-works/pi/commit/a606448360)<br>2026-08-14 [pi AgentHarness R4 tool execution](https://github.com/earendil-works/pi/commit/d411d7b05e) |

</details>

## 開発自動化の導入状況

すべての変更は「生成 → 検証 → 修正 → 再検証」を経て、最後にシニア開発者が採用するかどうかを判断します。

| バージョン | 範囲 | 状態 |
| :-- | :-- | :-- |
| v1.5.0 | WebUI を AI と協働で開発 | 導入済み |
| v1.6.4 | TUI を AI と協働で開発 | 導入済み |
| v1.7.0 | AgenvoyGuard を開発フローに正式導入。AI との協働を全モジュールに広げ、不足しているテストの補完とすべての変更の検証を支援。最初の適用対象は Ghidra 拡張機能と読み取り専用コマンドの許可リスト | 導入済み |
| 今後のリリース | このフレームワークを標準で取り入れ、ユーザー自身のプロジェクト開発を支援する Coding Mode | 計画中 |

## ライセンス

本プロジェクトはデュアルライセンスです。

- **オープンソース** — [GNU Affero General Public License v3.0](../LICENSE)。派生物およびそれを基に構築したネットワーク経由でアクセス可能なサービスを、ソースコードを含めて同じライセンスで公開することを条件に、使用、改変、配布ができます。
- **商用** — AGPL-3.0 のソースコード開示要件を満たせない用途には、商用ライセンスを提供しています。対象はソフトウェアの権利のみで、開発者に依頼するプロジェクト関連の作業は別途見積もり・請求となります。[COMMERCIAL.md](../COMMERCIAL.md) をご覧ください。

AGPL-3.0 第 7 条 (b) に基づき、Web インターフェースの `Config > System` タブにある `Other` グループの **License** と **Source** の項目は保持しなければなりません。これらには著作権表示、保証の否認、ライセンス表示、および第 13 条が求める対応ソースへのリンクが含まれています。目立つ形で表示され続ける限り、配置やスタイルを変更することはできますが、削除したり隠したりすることはできません。商用ライセンスではこの要件が免除されます。

## 作者

アイデアがあれば、気軽に [issue を作成](https://github.com/pardnchiu/agenvoy/issues/new)してください。

<a href="https://github.com/pardnchiu/agenvoy/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=pardnchiu/agenvoy&cache_bust=2026-05-12" alt="Agenvoy contributors" />
</a>

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
