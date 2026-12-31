<p align="center">
  <picture style="margin-down: 1rem">
    <img src="./logo.svg" alt="Agenvoy" width="320">
  </picture>
</p>

<p align="center">
  <strong>Agenvoy｜ローカルで動く AI エージェントで定型作業を自動化</strong>
</p>

<p align="center">
  単一の Go バイナリ。データと認証情報はすべてローカル保持。<br>
  ツールを自動作成・サンドボックス検証し、MCP で Claude Code・Codex と共有。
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
> WebUI（v1.5.0+）と TUI（v1.6.4+）は AI 協働で開発。v1.7.0 から AgenvoyGuard フレームワークを導入して全モジュールへ拡大し、変更後のテストファイルと検証を自動で補完。[開発自動化の導入状況](#開発自動化の導入状況)参照。

## ベンチマーク

[Terminal-Bench](https://www.tbench.ai/) 4 タスク、各 3 回（`qwen4-35b-a3b` は 6 回）。1 回平均の時間とコスト。全問解決でない場合のみ解決数を表示。[テスト条件](https://agenvoy.com/ja/benchmark-terminal-bench-2026-12-14)

| ハーネス | `claude-opus-5-5` | `gpt-6.2-sol` | `gemini-4-neon` | `grok-4.7` | `deepseek-flash` | `qwen4-35b-a3b` |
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

1. **インストール**（macOS / Linux。Windows・Android は下記参照）:

   ```bash
   curl -fsSL https://agenvoy.com/scripts/install.sh | bash
   ```

   TUI が開きます。再度開くには `agen`。
2. **モデル追加** — `/model add`：サインイン（Copilot・ChatGPT・Claude）または API キー入力。

ガイド: [5 分クイックスタート](https://agenvoy.com/quickstart-install)。

<details>
<summary><strong>macOS</strong></summary>

スリープを無効化し、スケジュールの中断を防止:

```bash
sudo pmset -c sleep 0
```

</details>

<details>
<summary><strong>Windows（WSL 経由）</strong></summary>

一般権限の PowerShell で実行:

```powershell
irm https://agenvoy.com/scripts/install.ps1 | iex
```

WSL・Ubuntu・Agenvoy を導入し、再起動後も自動継続。サインイン時に起動し、**Agenvoy CLI** ショートカットを作成。新規 WSL は 1 CPU / 1 GB に制限（`%USERPROFILE%\.wslconfig`）。

</details>

<details>
<summary><strong>Android</strong></summary>

Android 15 QPR2 / 16+ 内蔵 Terminal: **開発者向けオプション → Linux 開発環境** を有効化し、`curl` 導入後に上記 Linux コマンドを実行:

```bash
sudo apt update && sudo apt install -y curl
```

その他の端末: Termux に Ubuntu を導入:

```bash
pkg install proot-distro
proot-distro install ubuntu
proot-distro login ubuntu
```

続けて `curl` を導入し、上記 Linux コマンドを実行:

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

1 つ目は既存ツールを再利用、2 つ目はスケジュール化して Telegram へ送信。

## 台湾発の AI Agent Harness

[Pardn Chiu](https://pardn.io/) 開発。Web UI はハンズフリー音声（ウェイクワード・割り込み）に対応。

### Agenvoy を選ぶ理由

- **会話ではなく実行** — 最新データ調査・ファイル整理・複数ステップ作業。
- **ツールの自己補完** — キー不要の公開 API を優先し、なければ作成・検証・保存。
- **共通ツールライブラリ** — Agenvoy・Claude Code・Codex・全 MCP クライアントで共有。
- **一文で定期実行** — ローカルで実行し結果を通知。
- **可視化と制御** — 出力を即時表示。機密パスと制限操作は要確認。
- **豊富な統合** — タスク別モデル選択、画像生成、STT/TTS、MCP（OAuth）、12 種のワンステップコネクタ（GitHub・Notion・Linear・Stripe...）、CuaDriver デスクトップ操作、Ghidra 逆コンパイル。
- **インバウンド不要** — Telegram / Discord へは外向き接続のみ。

### キーとデータを自分のマシンに

クラウド VM 型（Meta Muse・OpenAI dots・Grok Bot）と異なり、自分のマシンで動作。

| 保証 | 詳細 |
| :-- | :-- |
| **ローカル保存** | `~/.config/agenvoy` の SQLite。アカウント・クラウド複製なし。 |
| **キーチェーン管理** | API キー・OAuth トークンは OS キーチェーン保管。ツール出力の機密はモデル・ログの前にマスク。 |
| **標準サンドボックス** | macOS `sandbox-exec` / Linux `bwrap`。通信は要承認、`/config` → Command network で全遮断可。管理 API は localhost 限定。LAN は `make app ENABLE_LAN=1` と `/config` で有効化、IP 許可リスト対応。 |
| **モデル自由選択** | 任意のプロバイダー、または Ollama / LM Studio で完全オフライン。 |

## できること

<details>
<summary><strong>リアルタイムの質問にリアルタイムで答える（Web Search / Tool Generate）</strong></summary>

> 台北の天気は？
>
> 最新データを取得。ツールがなければ公開 API を呼び出すか作成。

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
> 送信先・形式・時刻を確認し、スケジュールを作成。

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
> ローカルファイルを検索して回答。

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
> タスクを分解し、ツールを呼び出し、結果を統合。

<p align="center">
  <a href="https://youtu.be/nIV1xz_HIJg">
    <img src="https://img.youtube.com/vi/nIV1xz_HIJg/maxresdefault.jpg" alt="Skills / Sub-agents demo" width="640">
  </a>
</p>

</details>

## プラグインを待つ必要なし — ツールは自分で作る

まず**キー不要の公開 API** を呼び出し、該当なし・要認証ならスクリプトツールを作成・サンドボックス検証・登録。

```mermaid
flowchart LR
  A[不足を検出] --> B[API を探す]
  B -->|合うものがある| D[呼び出して共有]
  B -->|合うものがない、またはキーが必要| C[作成してテスト]
  C --> D
```

### 他のエージェントにも同じ能力を（MCP Server）

Claude Code・Codex・OpenCode などで可能:

- 全サンドボックスツールの実行
- 不足ツールの作成
- ツールの共有

デモツール: [`fetch_weather`](demo/fetch_weather/) · [`fetch_crypto_price`](demo/fetch_crypto_price/)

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

単一 Go コア。TS / Python 製（OpenClaw・Hermes Agent・DeepSeek Harness・pi）とは異なる。

| 機能 | 内容 |
| :-- | :-- |
| ツールの自動生成 | 公開 API 呼び出し、または作成・検証・登録 |
| MCP サーバー & クライアント | ツールを公開。stdio / HTTP サーバーに接続（ライブ更新・OAuth） |
| マルチモデルディスパッチ | 11 プロバイダー＋OpenAI 互換エンドポイントをタスク別に選択 |
| スケジューラー | skill 紐付きの単発・cron タスク |
| 3 層の記憶 | コンテキスト・ベクトル検索・SQLite 全文アーカイブ。ツール修正はセッション間で保持 |
| サンドボックス実行 | Linux `bwrap`・macOS `sandbox-exec`。起動不可時は実行拒否 |
| Skills & サブエージェント | Markdown 指示パックと委譲 |
| ライフサイクルフック | エージェント作成の Python / JS、7 箇所（送信前・ツール前後・`ask_user` 後・完了 / キャンセル）で遮断・中止可 |
| 自己改善 | 失敗ツールを書き直し再試行。変更ファイルを版管理し個別・全体復元 |
| リアルタイム音声 | Web UI の Gemini Live、割り込み可 |
| ライブ出力 & リッチ表示 | TUI / Web へストリーム。Web はグラフ・Mermaid・数式・コードを描画 |
| シークレットのマスク | キー・トークンをモデル・ログの前にマスク |
| 文字起こし & 画像 | 音声・動画の文字起こし、画像生成 |

**41 個の内蔵ツール**: 常時ロードは 8 スキーマ、残りはオンデマンドでプロンプトキャッシュを維持。[Built-in Tools](https://agenvoy.com/built-in-tools-overview)。

### コアパッケージ

同一作者の独立 MIT パッケージ 7 つ:

| パッケージ | 役割 |
| :-- | :-- |
| [go-llm-router](https://github.com/pardnchiu/go-llm-router) | 統一 LLM クライアント（OAuth・ストリーミング） |
| [ToriiDB](https://github.com/pardnchiu/ToriiDB) | 組み込み KV＋ベクトルストア（記憶・キャッシュ） |
| [go-scheduler](https://github.com/pardnchiu/go-scheduler) | cron スケジューラー |
| [go-browser](https://github.com/pardnchiu/go-browser) | JS レンダリング取得・HTML→Markdown 変換 |
| [go-bot](https://github.com/pardnchiu/go-bot) | Telegram / Discord アダプター |
| [QuickUI](https://github.com/pardnchiu/QuickUI) | プレーン HTML テンプレート Web UI 描画 |
| [NanoMD](https://github.com/pardnchiu/NanoMD) | Markdown・グラフ・Mermaid・数式描画 |

## どこからでもエージェントと話す

全チャネルで同一のエージェント・ツール・記憶を共有。

| チャネル | 使い方 |
| :-- | :-- |
| TUI | スラッシュコマンド・セッション切替 |
| Web ダッシュボード | `http://127.0.0.1:17989`。セッション・ツール・スケジュール・記憶を管理、16 言語 |
| Telegram / Discord | ポート開放・プロキシ不要。メッセージで実行中タスクを誘導、`/new <message>` で新規開始 |
| REST API | `POST /v1/send`（SSE）。単発 CLI: `agen -p` |
| MCP サーバー | Claude Code・Codex・OpenCode・Cursor |

## 推奨セットアップ

> [!NOTE]
> **無料プラン非推奨。** Ollama Cloud Free は 2026-11-09（PT 17:40）に従量課金化（`gemma4:31b`、`gpt-oss:120b`、`gpt-oss:20b`、`nemotron-3-super`、`nemotron-3-ultra` はクレジット必要）。ローカル Ollama は無料だが、小型モデルはツール呼び出しが不安定。最安推奨は GitHub Copilot（$10/月）。
>
> NVIDIA NIM も非推奨: `gpt-oss-120b` は 2026-09-04 に終了、残りは速度・安定性が不足。

1. メインのサブスクリプションを選択:
   - GitHub Copilot（$10/月）— `luna` 推奨、低消費で日常に十分
   - X Premium（$8/月）— 試用向き、使用量は要確認
   - Google AI Pro（$19.99/月）— `agy` CLI のログイン必須
   - OpenAI ChatGPT Plus（$20/月）
   - Claude Pro（$20/月）— Claude Code のログイン必須
   - SuperGrok（$30/月）

2. **強く推奨:** TypeSafe Jev を decision model に設定。[TypeSafe Console](https://console.typesafe.ai/keys) でキーを発行し、`/model add` → **API Key** → **TypeSafe** で追加、`/model` → **decision** で `typesafe@jev-latest` を選択。無関係な skill（作者環境で 95.8%）・記憶・検索結果・ページ定型部・ファイル/履歴を除外。入力 10 億トークン $42、出力無料（[TypeSafe](https://docs.typesafe.ai/models)、2026-11-11）。詳細: [Quickstart](https://agenvoy.com/quickstart-decision)、[fetch_page](decision/fetchPage.md)、[read_files](decision/readFiles.md)。

## 実証された設計

Agenvoy が先行実装し、他チームも同方向を採用した設計。公開コミット・リリース付き。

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

生成 → 検証 → 修正 → 再検証。最終判断はシニア開発者。

| バージョン | 範囲 | 状態 |
| :-- | :-- | :-- |
| v1.5.0 | AI 協働 WebUI（[AI 導入前後の比較](./diff/README.md)） | 導入済み |
| v1.6.4 | AI 協働 TUI | 導入済み |
| v1.7.0 | AgenvoyGuard を全モジュールへ（初回: Ghidra 拡張・読み取り専用コマンド許可リスト） | 導入済み |
| 今後のリリース | AgenvoyGuard 標準搭載の Coding Mode | 計画中 |

## ライセンス

デュアルライセンス:

- **オープンソース** — [AGPL-3.0](../LICENSE)。派生物・ネットワークサービスは同ライセンスでソース公開必須。
- **商用** — AGPL-3.0 のソース開示要件を満たせない用途向け。ソフトウェア権利のみ対象、受託作業は別料金。[COMMERCIAL.md](../COMMERCIAL.md)。

AGPL-3.0 第 7 条 (b)・第 13 条に基づき、Web UI `Config > System` → `Other` の **License**・**Source**（著作権・免責・ライセンス・ソースリンク）は視認性を保てば配置・スタイル変更可、削除・非表示不可。商用ライセンスで免除。

## 作者

アイデアは [issue](https://github.com/pardnchiu/agenvoy/issues/new) へ。

<a href="https://github.com/pardnchiu/agenvoy/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=pardnchiu/agenvoy&cache_bust=2026-05-12" alt="Agenvoy contributors" />
</a>

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
