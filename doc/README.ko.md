<p align="center">
  <picture style="margin-down: 1rem">
    <img src="./logo.svg" alt="Agenvoy" width="320">
  </picture>
</p>

<p align="center">
  <strong>Agenvoy | 반복 작업을 자동화하는 로컬 AI 에이전트</strong>
</p>

<p align="center">
  Agenvoy는 단일 Go 실행 파일로 내 컴퓨터에서 상시 실행됩니다. 메모리, 일정, 도구, 인증 정보는 내 컴퓨터에 저장됩니다.<br>
  작업을 설명하면 Agenvoy가 도구를 만들고 샌드박스에서 테스트합니다. 내장 MCP 서버를 통해 Claude Code와 Codex에서도 이 도구를 사용할 수 있습니다.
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
  <a href="../README.md">English</a> · <a href="./README.zh.md">繁體中文</a> · <a href="./README.ja.md">日本語</a> · <strong>한국어</strong> · <a href="https://agenvoy.com/">문서</a>
</p>

> [!NOTE]
> WebUI(v1.5.0부터)와 TUI(v1.6.4부터)는 AI와 협업해 개발하며, 개발 시간은 harness 코어 최적화에 집중합니다. v1.7.0부터는 AgenvoyGuard를 개발 과정에 정식 도입해 AI 협업을 모든 모듈로 넓히고, 부족한 테스트 보완과 모든 변경의 검증에 활용합니다. [개발 자동화 도입 현황](#개발-자동화-도입-현황)을 참고하세요.

## 벤치마크

같은 모델, 다른 하네스로 [Terminal-Bench](https://www.tbench.ai/) 과제 4개(`fix-git`, `prove-plus-comm`, `cobol-modernization`, `overfull-hbox`)를 [harbor](https://github.com/harbor-framework/harbor)로 실행했습니다. `claude-opus-5-5`, `gpt-6.2-sol`, `gemini-4-neon`, `grok-4.7`, `deepseek-flash`는 과제당 3회(하네스당 총 12회), 소형 MoE 모델 `qwen4-35b-a3b`(OpenRouter)는 실행마다 안정성이 낮아 과제당 6회(하네스당 총 24회) 실행했습니다. reasoning은 `deepseek-flash`(DeepSeek 공식 API, 비용은 모두 비피크 요금으로 계산)가 `low`, 나머지는 `medium`입니다. `grok-4.7`의 Grok Build(10/12)와 pi(11/12), `deepseek-flash`의 pi(11/12)와 opencode(10/12)를 제외한 모든 하네스가 12/12를 풀었고, `qwen4-35b-a3b`에서는 Agenvoy가 23/24, Codex와 pi가 22/24, Grok Build가 21/24, Claude Code와 opencode가 20/24를 풀었습니다. 아래 표는 1회당 평균(시간과 비용)이며 최솟값은 강조 표시했습니다. Claude Code, Codex, Grok Build는 자사 모델, `deepseek-flash`, `qwen4-35b-a3b`에서만 실행했습니다. agy는 자사 `gemini-4-neon`에서만 테스트했습니다. Google Gemini API 형식만 지원하므로 OpenAI/Anthropic 호환 API로 제공되는 `deepseek-flash`, `qwen4-35b-a3b` 같은 서드파티 모델에 연결할 수 없어 이 두 비교에서는 제외했습니다.

| 하네스 | `claude-opus-5-5` | `gpt-6.2-sol` | `gemini-4-neon` | `grok-4.7` | `deepseek-flash` | `qwen4-35b-a3b` |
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
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/ko/benchmark-terminal-bench-2026-12-10#claude-opus-5-5"><img src="./benchmark-claude-opus-5-5.svg" alt="claude-opus-5-5에서 Claude Code, Agenvoy, pi, opencode 비교" width="100%"></a></td>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/ko/benchmark-terminal-bench-2026-12-10#gpt-62-sol"><img src="./benchmark-gpt-6.2-sol.svg" alt="gpt-6.2-sol에서 Codex, Agenvoy, pi, opencode 비교" width="100%"></a></td>
  </tr>
  <tr>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/ko/benchmark-terminal-bench-2026-12-14#gemini-4-neon"><img src="./benchmark-gemini-4-neon.svg" alt="gemini-4-neon에서 agy, Agenvoy, pi, opencode 비교" width="100%"></a></td>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/ko/benchmark-terminal-bench-2026-12-14#grok-47"><img src="./benchmark-grok-4.7.svg" alt="grok-4.7에서 Grok Build, Agenvoy, pi, opencode 비교" width="100%"></a></td>
  </tr>
  <tr>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/ko/benchmark-terminal-bench-2026-12-14#deepseek-flash"><img src="./benchmark-deepseek-flash-grok.svg" alt="deepseek-flash에서 Claude Code, Codex, Grok Build, Agenvoy, pi, opencode 비교" width="100%"></a></td>
    <td width="50%" style="width:50%"><a href="https://agenvoy.com/ko/benchmark-terminal-bench-2026-12-14#qwen4-35b-a3b"><img src="./benchmark-qwen4-35b-a3b-grok.svg" alt="qwen4-35b-a3b에서 Claude Code, Codex, Grok Build, Agenvoy, pi, opencode 비교" width="100%"></a></td>
  </tr>
</table>

## 빠른 시작

1. **설치** (macOS / Linux; Windows에서는 아래의 PowerShell 명령을 사용하고, Android에서는 내장 Terminal 또는 Termux의 Ubuntu 안에서 실행합니다 — 아래 참고):

   ```bash
   curl -fsSL https://agenvoy.com/scripts/install.sh | bash
   ```

   설치가 끝나면 설치 프로그램이 TUI를 열고 daemon을 시작합니다. 나중에 다시 열려면 `agen`을 실행합니다.
2. **모델 추가** — `/model add`를 입력하고 이미 가진 구독(Copilot, ChatGPT, Claude)으로 로그인하거나 API key를 붙여 넣습니다.

그다음 바로 질문하면 됩니다. 처음이신가요? [Copilot 로그인부터 첫 답변까지 5분](https://agenvoy.com/quickstart-install).

<details>
<summary><strong>macOS</strong></summary>

MacBook에서 스케줄을 실행한다면, 절전 모드로 스케줄이 중단되지 않도록 다음 명령도 실행합니다:

```bash
sudo pmset -c sleep 0
```

</details>

<details>
<summary><strong>Windows (WSL 사용)</strong></summary>

PowerShell을 열고(관리자 권한이 아닌 일반 창) 다음을 실행합니다:

```powershell
irm https://agenvoy.com/scripts/install.ps1 | iex
```

스크립트는 WSL이 꺼져 있으면 켜고, Ubuntu를 설치한 뒤 그 안에서 위의 설치 명령을 실행합니다. Windows를 재시작해야 하면 다시 로그인한 후 설치가 이어집니다. 새로 설치한 WSL은 `%USERPROFILE%\.wslconfig`에서 CPU 1개와 메모리 1 GB로 제한됩니다. 이후 Windows에 로그인할 때마다 Agenvoy가 백그라운드에서 시작되며, 바탕 화면의 **Agenvoy CLI** 바로 가기로 터미널 화면을 열 수 있습니다.

</details>

<details>
<summary><strong>Android</strong></summary>

내장 Terminal 앱이 있는 Android 15 QPR2 / Android 16 이상(Pixel, Galaxy Z Flip 7, ...)에서는 **개발자 옵션 → Linux 개발 환경**을 켜고, Terminal을 열어 `curl`을 설치한 뒤 위의 설치 명령을 실행합니다:

```bash
sudo apt update && sudo apt install -y curl
```

그 밖의 기기에서는 Termux를 사용합니다. Termux는 Linux 바이너리를 직접 실행할 수 없습니다. Termux에서 `proot-distro`로 Ubuntu를 설치하고 로그인합니다:

```bash
pkg install proot-distro
proot-distro install ubuntu
proot-distro login ubuntu
```

Ubuntu 안에서 `curl`을 설치한 뒤 위의 설치 명령을 실행합니다:

```bash
apt update && apt install -y curl
```

</details>

## 실제 세션 모습

```text
❯ 타이베이 날씨 어때?

⏺ 기존 날씨 도구가 있는지 확인한 뒤 현재 날씨를 가져옵니다.

  Ran 2 tool calls

⏺ 현재 타이베이는 28°C, 구름 조금, 습도 72%입니다.
  북동풍, 풍속 12 km/h.
  ⎿ 3.2s(41.5t/s)  ↑ 21.4K(11%) ↓ 133  08:12

❯ 매일 아침 8시에 TSMC 주가를 Telegram으로 보고해 줘

⏺ 금융 도구를 불러오고 매일 08:00 스케줄을 만듭니다.

  Ran 3 tool calls

⏺ 완료. 매일 08:00에 예약됨 — 결과는 Telegram으로 전송됩니다.
  ⎿ 5.8s(36.2t/s)  ↑ 34.0K(17%) ↓ 210  08:13
```

첫 번째 요청은 기존 script tool을 찾아 실시간 데이터로 답하고, 두 번째 요청은 도구를 cron 스케줄에 연결해 결과를 Telegram으로 전송합니다.

## 대만에서 개발한 AI Agent Harness

Agenvoy는 [Pardn Chiu](https://pardn.io/)가 대만에서 개발한 AI Agent Harness로, 대화를 내 컴퓨터에서 실제로 완료되는 작업으로 바꾸기 위해 만들어졌습니다. 모델, 컨텍스트, 도구, 실시간 데이터, 작업 라우팅, 메모리, 스케줄, 실행을 하나의 워크플로로 조율하면서 파일과 환경에 대한 제어권은 사용자에게 남겨 둡니다. Web 인터페이스를 통해 자연스러운 발화, 웨이크 워드 감지, 중간에 끊을 수 있는 음성 응답을 갖춘 핸즈프리 음성 상호작용도 지원하며, 전체 결과는 채팅에 그대로 남습니다.

### 왜 Agenvoy인가

채팅은 답을 줄 수 있지만, 일에는 결과가 필요합니다. Agenvoy는 요청을 단계로 나누고 도구를 호출해 내 컴퓨터에서 결과를 전달하며, 파일, 도구, 스케줄, 작업 컨텍스트에 대한 제어권은 사용자가 유지합니다.

- **대화를 결과물이 있는 작업으로 전환** — 실시간 데이터 조사, 파일 정리, 여러 단계로 된 작업을 직접 실행하고 결과를 보고하는 에이전트가 처리합니다.
- **부족한 기능을 스스로 보완** — 키가 필요 없는 공개 API를 찾아 직접 호출하고, 맞는 것이 없으면 새 도구를 만들고 테스트해 보관하여 다음에 재사용합니다.
- **하나의 도구 라이브러리를 에이전트 간에 공유** — Agenvoy, Claude Code, Codex 및 다른 에이전트가 도구를 다시 만들지 않고 같은 샌드박스 도구를 사용합니다.
- **자동화를 계속 실행** — 한 문장으로 스케줄을 만들면, 반복 작업이 사용자 환경에서 실행되고 결과를 전송합니다.
- **모든 단계를 보이고 제어 가능하게** — 명령 출력은 TUI와 Web 대시보드로 스트리밍되며, 민감한 경로와 제한된 작업은 여전히 확인이 필요합니다.
- **모델과 외부 서비스를 자유롭게 연결** — 작업별로 모델을 라우팅하고 이미지 생성, STT, TTS, stdio/HTTP MCP 서버, OAuth, 한 번에 추가하는 12개 connector(GitHub, Notion, Linear, Stripe...), CuaDriver를 통한 데스크톱 제어, Ghidra를 통한 바이너리 디컴파일을 구성합니다.
- **어디서나 프라이빗하게 접근** — 로컬 daemon이 Telegram과 Discord에 바깥 방향으로 연결하므로, 호스트를 공개하거나 인바운드 포트를 열 필요가 없습니다.

### 키와 데이터를 내 컴퓨터에 보관

Meta Muse, OpenAI dots, Grok Bot은 모두 벤더가 운영하는 클라우드 VM에서 에이전트를 실행하며, 그 안에 사용자의 로그인 정보가 들어 있습니다. Agenvoy는 이미 가진 컴퓨터에서 실행되므로, 무엇이 밖으로 나갈지는 사용자가 결정합니다.

| 보장 | 세부 내용 |
| :-- | :-- |
| **데이터는 내 디스크에** | 세션, 메모리, 스케줄은 `~/.config/agenvoy` 아래 SQLite에 저장. Agenvoy 계정 없음, 호스팅된 사본 없음 |
| **자격 증명은 내 keychain에** | API key와 OAuth token은 OS keychain에 보관되며 로컬 daemon만 사용; 도구 출력 속 비밀 값은 모델이나 로그가 보기 전에 마스킹 |
| **기본적으로 샌드박스** | 명령은 macOS에서는 `sandbox-exec`, Linux에서는 `bwrap` 아래에서 실행되며, 해당 호출에 대해 승인하지 않는 한 네트워크 차단, `/config` → Command network로 완전히 막을 수도 있음; 관리 엔드포인트는 localhost에만 응답; LAN access는 `make app ENABLE_LAN=1` 바이너리에만 존재하며 `/config`에서 켜기 전까지 꺼져 있고, IP 허용 목록으로 접속을 제한할 수도 있음 |
| **모델은 직접 선택** | 신뢰하는 제공자를 사용하거나, Agenvoy를 Ollama 또는 LM Studio에 연결해 프롬프트가 내 컴퓨터를 떠나지 않도록 함 |

## 무엇을 할 수 있나

<details>
<summary><strong>실시간 질문에 실시간 답변 받기 (Web Search / Tool Generate)</strong></summary>

> 타이베이 날씨 어때?
>
> 에이전트가 최신 데이터를 찾고 도구를 호출해 답을 알려 줍니다.
>
> 도구가 없으면 공개 API를 호출하거나 직접 만듭니다.

<p align="center">
  <a href="https://youtu.be/floMBsAfziY">
    <img src="https://img.youtube.com/vi/floMBsAfziY/maxresdefault.jpg" alt="Web Search / Tool Generate 데모" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>한 문장을 자동화로 바꾸기 (Scheduler)</strong></summary>

> 매일 아침 8시에 TSMC 주가를 보고해 줘
>
> 에이전트가 묻습니다:
>
> - 결과를 어디로 보낼지
> - 어떤 형식을 원하는지
> - 언제 실행할지
>
> 그런 다음 스케줄을 자동으로 만듭니다.

<p align="center">
  <a href="https://youtu.be/5To3joKlFpU">
    <img src="https://img.youtube.com/vi/5To3joKlFpU/maxresdefault.jpg" alt="Scheduler 데모" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>로컬 파일에 대해 질문하기 (File Search / RAG)</strong></summary>

> 작년 인보이스를 모두 찾아 줘
>
> Prompt guide를 언급한 문서는 어느 것이야?
>
> 에이전트가 로컬 파일을 검색해 바로 답합니다.

<p align="center">
  <a href="https://youtu.be/vqoQ6Qvl8qU">
    <img src="https://img.youtube.com/vi/vqoQ6Qvl8qU/maxresdefault.jpg" alt="File Search / RAG 데모" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>여러 단계의 작업 끝내기 (Skills / Sub-agents)</strong></summary>

> 오늘의 GitHub commit을 요약하고 진행 보고서를 만들어 줘
>
> 에이전트가 작업을 나누고, 도구를 호출하고, 결과를 합쳐서 답합니다.

<p align="center">
  <a href="https://youtu.be/nIV1xz_HIJg">
    <img src="https://img.youtube.com/vi/nIV1xz_HIJg/maxresdefault.jpg" alt="Skills / Sub-agents 데모" width="640">
  </a>
</p>

</details>

## 플러그인을 기다릴 필요 없이 — 도구를 직접 만듭니다

실시간 데이터 요청에 맞는 도구가 없으면 에이전트는 먼저 **키가 필요 없는 공개 API**를 직접 호출합니다. 맞는 것이 없거나 사용자의 API에 키가 필요하면 script tool을 작성하고, 샌드박스에서 테스트한 뒤, 모든 에이전트가 재사용할 수 있도록 저장합니다. 코드 작성이 필요 없습니다.

```mermaid
flowchart LR
  A[공백 감지] --> B[API 찾기]
  B -->|적합| D[호출 및 공유]
  B -->|적합한 것이 없거나 키 필요| C[작성 및 테스트]
  C --> D
```

### 다른 에이전트에도 같은 능력을 (MCP Server)

Agenvoy는 MCP server이기도 하므로, 이 능력은 Agenvoy만의 것이 아닙니다. Claude Code, Codex, OpenCode 및 다른 AI 에이전트가 연결하면 다음을 할 수 있습니다:

- 모든 샌드박스 도구 사용
- 도구가 없으면 새 도구 자동 생성
- 모든 도구를 모든 에이전트와 공유

설정 한 줄. 즉시 공유되는 도구 라이브러리. 데모에서 만든 도구: [`fetch_weather`](demo/fetch_weather/) · [`fetch_crypto_price`](demo/fetch_crypto_price/)

<details>
<summary><strong>1. Claude Code가 날씨 도구를 만듭니다</strong></summary>

<p align="center">
  <a href="https://youtu.be/on5IaoxBO1E">
    <img src="https://img.youtube.com/vi/on5IaoxBO1E/maxresdefault.jpg" alt="Claude Code가 날씨 도구를 만듭니다" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>2. Codex가 이를 재사용하고 암호화폐 도구를 만듭니다</strong></summary>

<p align="center">
  <a href="https://youtu.be/2DDFCIcbnso">
    <img src="https://img.youtube.com/vi/2DDFCIcbnso/maxresdefault.jpg" alt="Codex가 암호화폐 도구를 만듭니다" width="640">
  </a>
</p>

</details>

<details>
<summary><strong>3. Agenvoy가 두 도구를 테스트합니다</strong></summary>

<p align="center">
  <a href="https://youtu.be/KPs4o9xDFjM">
    <img src="https://img.youtube.com/vi/KPs4o9xDFjM/maxresdefault.jpg" alt="Agenvoy가 두 도구를 테스트합니다" width="640">
  </a>
</p>

</details>

## 모든 것을 하나의 Go 바이너리에

OpenClaw, Hermes Agent, DeepSeek Harness, pi는 TypeScript 또는 Python 프로젝트입니다. Agenvoy의 핵심은 단일 Go 바이너리이며, 자동 생성 도구와 내장 MCP server가 중심에 있습니다.

| 기능 | 하는 일 |
| :-- | :-- |
| 자동 도구 생성 | 공개 API를 호출하거나, 맞는 것이 없으면 도구를 작성하고 샌드박스 테스트 후 등록 |
| MCP server & client | 모든 샌드박스 도구를 Claude Code, Codex 및 모든 MCP client와 공유; stdio 또는 HTTP로 외부 MCP server를 호출하며 도구 목록 실시간 갱신과 OAuth 지원 |
| 멀티 모델 디스패치 | 하나의 인터페이스 뒤에 11개 제공자와 모든 OpenAI 호환 엔드포인트; 각 작업을 가장 적합한 모델로 라우팅 |
| 스케줄러 | skill에 연결된 일회성 및 cron 작업을 한 문장으로 생성 |
| 3계층 메모리 | 컨텍스트 윈도우, 시맨틱 벡터 검색, 전문(full-text) SQLite 아카이브; 도구 실패와 그 해결책이 세션을 넘어 유지 |
| 샌드박스 실행 | 모든 명령과 스크립트를 OS 네이티브 샌드박스에서 실행 — Linux는 bubblewrap, macOS는 sandbox-exec, 시작할 수 없으면 아무것도 실행하지 않음 |
| Skills & sub-agents | 불러올 수 있는 markdown 지침 팩과 여러 단계 작업을 위한 멀티 에이전트 협업 |
| 라이프사이클 hook | 작업의 일곱 지점(전송 전, 각 도구 호출 전후, `ask_user` 이후, 완료 / 취소 시)에서 Python 또는 JavaScript 스크립트를 실행해 호출을 막거나 작업을 중단; 에이전트가 직접 작성하고 테스트 |
| 자기 개선 | 실패한 도구를 다시 작성하고 재시도; 도구가 건드린 모든 파일은 버전 관리되어 한 버전 또는 작업 전체를 복원 가능 |
| 실시간 음성 | Web 대시보드가 Gemini Live로 실시간 대화하며, 말하는 도중에 끼어들 수 있음 |
| 실시간 출력 & 풍부한 채팅 | 명령 진행 상황을 TUI와 Web 대시보드로 스트리밍; Web 채팅은 차트, Mermaid 다이어그램, 수식, 구문 강조 코드를 렌더링 |
| 비밀 값 마스킹 | 도구 출력 속 키와 token을 모델이나 로그가 보기 전에 마스킹 |
| 전사 & 이미지 | 오디오와 비디오를 텍스트로; 설정된 제공자를 통한 이미지 생성 |

**41개 내장 도구**: 관련 동작은 하나의 이름과 `mode` 인자 뒤에 묶여 있고, 매 실행마다 여덟 개의 schema만 함께 전달되며 나머지는 필요할 때 가져오므로 prompt cache가 세션 전체에서 유지됩니다. [Built-in Tools](https://agenvoy.com/built-in-tools-overview)를 참고하세요.

### 핵심 패키지

Agenvoy 내부의 주요 기능은 같은 제작자가 만든 MIT 라이선스 패키지 7개가 담당하며, 각각 단독으로도 사용할 수 있습니다.

| 패키지 | Agenvoy에서의 역할 |
| :-- | :-- |
| [go-llm-router](https://github.com/pardnchiu/go-llm-router) | OAuth 로그인과 스트리밍을 포함해 모든 모델 제공자를 하나의 인터페이스로 연결 |
| [ToriiDB](https://github.com/pardnchiu/ToriiDB) | 벡터 검색을 지원하는 내장 키-값 저장소. 시맨틱 메모리와 캐시에 사용 |
| [go-scheduler](https://github.com/pardnchiu/go-scheduler) | cron 작업 실행 |
| [go-browser](https://github.com/pardnchiu/go-browser) | 웹 페이지 가져오기, JavaScript 렌더링, HTML을 Markdown으로 변환 |
| [go-bot](https://github.com/pardnchiu/go-bot) | Telegram과 Discord 어댑터 |
| [QuickUI](https://github.com/pardnchiu/QuickUI) | 순수 HTML 템플릿으로 Web 대시보드 렌더링 |
| [NanoMD](https://github.com/pardnchiu/NanoMD) | 채팅의 Markdown, 차트, Mermaid 다이어그램, 수식 렌더링 |

## 어디서나 에이전트와 대화

같은 에이전트, 같은 도구, 같은 메모리 — 터미널, 채팅 앱, HTTP 또는 다른 AI 에이전트에서 사용할 수 있습니다.

| 채널 | 사용 방법 |
| :-- | :-- |
| TUI | 슬래시 명령과 세션 전환을 지원하는 대화형 터미널 |
| Web 대시보드 | 바이너리에 포함되어 `http://127.0.0.1:17989`에서 제공; 세션, 도구, 스케줄, 메모리를 관리하며, 인터페이스는 16개 언어를 지원하고 응답 언어를 따름 |
| Telegram / Discord | 로컬 daemon이 bot token으로 바깥 방향 연결 — 인바운드 포트도, 리버스 프록시도 불필요. 새 메시지는 실행 중인 작업의 방향을 조정하고, `/new <message>`는 별도 작업을 시작 |
| REST API | OpenAI 호환 chat completions 엔드포인트; `agen -p`로 셸에서 일회성 프롬프트 실행 |
| MCP server | Claude Code, Codex, OpenCode, Cursor에 도구를 노출 |

<p align="center">
  <a href="https://youtu.be/oaXxrTNvLaU">
    <img src="https://img.youtube.com/vi/oaXxrTNvLaU/maxresdefault.jpg" alt="Agenvoy Web 대시보드 데모" width="640">
  </a>
</p>

## 권장 설정

> [!NOTE]
> **무료 요금제는 권장하지 않습니다.** 2026-11-09 (PT 오후 5:40)부터 Ollama Cloud의 Free 요금제는 pay-as-you-go로 바뀌었습니다: `gemma4:31b`, `gpt-oss:120b`, `gpt-oss:20b`, `nemotron-3-super`, `nemotron-3-ultra` 같은 호스팅 모델은 구매한 credits가 필요하므로, Ollama Cloud에서는 더 이상 Agenvoy를 무료로 사용해 볼 수 없습니다. Ollama로 로컬에서 모델을 실행하는 것은 여전히 무료지만, 작은 로컬 모델은 도구 호출이 불안정합니다. 가장 저렴한 권장 구성은 아래의 GitHub Copilot ($10/월)입니다.
>
> NVIDIA NIM의 무료 API도 권장하지 않습니다: NIM은 2026-09-04부터 `gpt-oss-120b`를 제공하지 않으며, 그 이후 남은 모델 대부분이 타임아웃되거나 느리게 응답하고, 에이전트에 필요한 최소 응답 속도와 기본 추론 능력을 충족하는 모델이 없습니다.

시작하기 좋은 비용 효율적인 모델 구성:

1. 일상적인 주 모델로 구독형 모델을 선택합니다. 예:
   - GitHub Copilot ($10/월) — `luna` 모델 선택: 할당량이 천천히 소모되어 매일 쓰기에 충분하고, 대부분의 작업을 처리할 만큼 성능이 좋음
   - X Premium ($8/월) — 맛보기용으로 적합하지만, 사용량이 충분한지는 직접 판단 필요
   - Google AI Pro ($19.99/월) — `agy` CLI 설치 및 로그인 필요
   - OpenAI ChatGPT Plus ($20/월)
   - Claude Pro ($20/월) — Claude Code 설치 및 로그인 필요
   - SuperGrok ($30/월)

2. **강력 권장:** TypeSafe의 Jev를 decision model로 추가합니다: [TypeSafe Console](https://console.typesafe.ai/keys)에서 키를 만들고, `/model add` → **API Key** → **TypeSafe**로 추가한 뒤, `/model` → **decision**에서 `typesafe@jev-latest`를 선택합니다. 입력 token에만 과금되며(10억 token당 $42, 출력 무료, 2026-11-11 기준 [TypeSafe 모델 페이지](https://docs.typesafe.ai/models)), 관련 없는 skill, 메모리 항목, 검색 결과, 페이지 상용구, 관련 없는 파일 및 기록 읽기를 각 턴에서 제외합니다. 작성자의 컴퓨터에서는 skill 항목의 95.8%를 turn context에서 제외했습니다. 설정 방법과 측정 결과: [Quickstart](https://agenvoy.com/quickstart-decision); 페이지 및 파일 필터링 측정: [fetch_page](decision/fetchPage.md), [read_files](decision/readFiles.md).

## 검증된 설계

Agenvoy는 아래의 설계 방향을 이미 구현했으며, 이후 다른 팀들도 비슷한 접근 방식을 채택해 이 방향들이 에이전트가 실제로 마주치는 문제를 해결한다는 것이 확인되었습니다. 모든 마일스톤은 공개 commit 또는 release로 연결되어 있어 직접 확인할 수 있습니다.

<details>
<summary><strong>타임라인 보기</strong></summary>

| Agenvoy에 출시 | 설계 | 다른 곳의 같은 방향 |
| :-- | :-- | :-- |
| 2025-06-28 [Implement core application](https://github.com/agenvoy/cim-prototype/commit/df4fa95a01)<br>2025-06-29 [add traditional memory structure](https://github.com/agenvoy/cim-prototype/commit/d9a109c270) | 무제한 컨텍스트를 위한 요약 기반 메모리 | 2025-11-24 [Claude client-side compaction](https://platform.claude.com/docs/en/release-notes/overview#november-24-2025) |
| 2026-01-04 [bubblewrap sandbox](https://github.com/pardnchiu/HakoRun/commit/87af1ba486)<br>2026-02-01 [harden bubblewrap sandbox](https://github.com/pardnchiu/HakoRun/commit/0cae0ed8c5)<br>2026-03-07 [block sensitive paths and credentials](https://github.com/agenvoy/Agenvoy/commit/fdaaa62b3b)<br>2026-03-18 [sandbox execution with bubblewrap](https://github.com/agenvoy/Agenvoy/commit/1f458d3596) | 안전한 에이전트를 위한 샌드박스 모드 | 2026-03-16 [NVIDIA NemoClaw](https://blogs.nvidia.com.tw/blog/nvidia-announces-nemoclaw) |
| 2026-02-07 [Copilot device code login](https://github.com/agenvoy/Agenvoy/commit/3d4020dfb2)<br>2026-04-04 [OpenAI Codex (OAuth) provider](https://github.com/agenvoy/Agenvoy/commit/748b551ce1) | 기존 AI 구독으로 로그인 | 2026-09-29 [Pi 0.99.0 Sign in with ChatGPT](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/providers.md#authenticate-interactively) |
| 2026-02-27 [LLM-driven agent routing](https://github.com/agenvoy/Agenvoy/commit/0514cc1127)<br>2026-03-10 [configurable dispatcher model selection](https://github.com/agenvoy/Agenvoy/commit/e4274818e7)<br>2026-04-15 [strengthen agent tier routing](https://github.com/agenvoy/Agenvoy/commit/055af67e44)<br>2026-06-10 [tiered routing across providers](https://github.com/agenvoy/Agenvoy/commit/d3c5d9f63a)<br>2026-09-11 [configurable model tiers for agent and subagent routing](https://github.com/agenvoy/Agenvoy/commit/2032737d23)<br>2026-09-11 [model tier controls on fallback priority](https://github.com/agenvoy/Agenvoy/commit/b393d22f12) | 각 작업을 가장 적합한 모델로 라우팅 | 2026-09-14 [Copilot auto model selection tiers: efficiency / balance / intelligence](https://github.blog/changelog/2026-09-14-configure-cost-and-quality-in-copilot-auto-model-selection/)<br>2026-09-29 [Pi 0.99.0 virtual models: per-request model and thinking level](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/virtual-models.md)<br>2026-09-29 [Pi 0.99.0 classifier models](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/llama-cpp.md#classification) |
| 2026-03-23 [script tool support with sandboxed execution](https://github.com/agenvoy/Agenvoy/commit/eb789ef4be)<br>2026-05-14 [script tool scaffolding skill](https://github.com/agenvoy/Agenvoy/commit/33a62c9161)<br>2026-06-05 [script tool runtime metadata](https://github.com/agenvoy/Agenvoy/commit/74ac5bf7eb) | 샌드박스에서 실행되는 커스텀 JS / Python 도구 | 2026-09-29 [Pi 0.99.0 codemode: model-written JavaScript in a QuickJS sandbox](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/cli.md#enable-codemode) |
| 2026-04-02 [deferred tool loading with search_tools](https://github.com/agenvoy/Agenvoy/commit/650711b764)<br>2026-05-05 [MCP client adapter with stdio/HTTP transports](https://github.com/agenvoy/Agenvoy/commit/bda9b15a08)<br>2026-06-07 [tool search registry](https://github.com/agenvoy/Agenvoy/commit/679d5544c7)<br>2026-08-08 [MCP OAuth flow](https://github.com/agenvoy/Agenvoy/commit/751e97c541) | 모든 도구를 선언하는 대신 필요할 때 불러오기 | 2026-09-29 [Pi 0.99.0 built-in MCP + tool_search](https://github.com/earendil-works/pi/blob/v0.99.0/packages/coding-agent/docs/mcp.md) |
| 2026-04-17 [invoke_subagent tool](https://github.com/agenvoy/Agenvoy/commit/db690a51d4)<br>2026-04-25 [session action logs](https://github.com/agenvoy/Agenvoy/commit/a78ae4e4c1)<br>2026-04-25 [session log streaming endpoint](https://github.com/agenvoy/Agenvoy/commit/78806be270)<br>2026-04-28 [subagent name dispatch](https://github.com/agenvoy/Agenvoy/commit/fb20bab34a) | 서브 에이전트를 호출하고 로그 추적 | 2026-08-03 [Claude Code cross-session messaging](https://code.claude.com/docs/en/whats-new/2026-w32) |
| 2026-05-28 [extension tool loading](https://github.com/agenvoy/Agenvoy/commit/d92d37512b)<br>2026-05-28 [extension install and upload skills](https://github.com/agenvoy/Agenvoy/commit/4566ef49ae)<br>2026-05-29 [extension marketplace](https://github.com/agenvoy/Agenvoy/commit/ddc9b02903)<br>2026-06-08 [ext_ extension tools and scaffolding](https://github.com/agenvoy/Agenvoy/commit/2f2ba6e3ae) | 모든 것이 플러그인 | 2026-08-13 [DeepSeek Harness: everything is a plugin](https://www.deepseek.com/harness/en/) |
| 2026-06-03 [ask_user interruption async resume](https://github.com/agenvoy/Agenvoy/commit/137b322243)<br>2026-06-04 [preserve in-progress action memory across interruptions](https://github.com/agenvoy/Agenvoy/commit/a6b5e98f39)<br>2026-06-29 [pending task resume](https://github.com/agenvoy/Agenvoy/commit/757493e53b)<br>2026-07-03 [write_todo checklist flow](https://github.com/agenvoy/Agenvoy/commit/3b7c69cd05) | 체크포인트에서 긴 작업 재개 | 2026-08-04 [pi harness v2 in-memory storage](https://github.com/earendil-works/pi/commit/1d0c974713)<br>2026-08-05 [pi indexed harness recovery queries](https://github.com/earendil-works/pi/commit/591f22a618)<br>2026-08-05 [pi validate harness recovery record logs](https://github.com/earendil-works/pi/commit/a5953d2e15)<br>2026-08-05 [pi harness v2 jsonl backend](https://github.com/earendil-works/pi/commit/651d5d6a53)<br>2026-08-06 [pi atomic writes + torn-tail truncation](https://github.com/earendil-works/pi/commit/a838c069e6)<br>2026-08-14 [pi AgentHarness R3 generation recovery](https://github.com/earendil-works/pi/commit/a606448360)<br>2026-08-14 [pi AgentHarness R4 tool execution](https://github.com/earendil-works/pi/commit/d411d7b05e) |

</details>

## 개발 자동화 도입 현황

모든 변경은 "생성 → 검증 → 수정 → 재검증"을 거치며, 마지막에 시니어 개발자가 채택 여부를 결정합니다.

| 버전 | 범위 | 상태 |
| :-- | :-- | :-- |
| v1.5.0 | WebUI를 AI와 협업해 개발 | 도입 완료 |
| v1.6.4 | TUI를 AI와 협업해 개발 | 도입 완료 |
| v1.7.0 | AgenvoyGuard를 개발 과정에 정식 도입: AI 협업을 모든 모듈로 넓혀 부족한 테스트 보완과 모든 변경의 검증을 지원. Ghidra 확장과 읽기 전용 명령 허용 목록에 먼저 적용 | 도입 완료 |
| 향후 릴리스 | 이 프레임워크를 기본으로 적용해 사용자의 프로젝트 개발을 돕는 Coding Mode | 계획 중 |

## 라이선스

이 프로젝트는 이중 라이선스입니다.

- **오픈 소스** — [GNU Affero General Public License v3.0](../LICENSE). 파생 저작물과 이를 기반으로 한 네트워크 접근 가능 서비스를 소스를 포함해 같은 라이선스로 공개하는 조건으로 사용, 수정, 배포할 수 있습니다.
- **상업용** — AGPL-3.0의 소스 공개 요건을 충족할 수 없는 용도에는 상업용 라이선스를 이용할 수 있습니다. 소프트웨어에 대한 권리만 포함하며, 개발자에게 요청하는 프로젝트 관련 작업은 별도로 견적을 내고 청구합니다. [COMMERCIAL.md](../COMMERCIAL.md)를 참고하세요.

AGPL-3.0 제7조 (b)에 따라, 웹 인터페이스 `Config > System` 탭의 `Other` 그룹에 있는 **License** 및 **Source** 항목은 보존되어야 합니다: 이 항목들은 저작권 고지, 보증 부인, 라이선스 고지, 그리고 제13조가 요구하는 대응 소스 링크를 담고 있습니다. 눈에 잘 띄는 상태를 유지하는 한 위치나 스타일은 바꿀 수 있지만, 제거하거나 숨길 수는 없습니다. 상업용 라이선스를 받으면 이 요건이 면제됩니다.

## 작성자

아이디어가 있으면 [issue를 열어](https://github.com/pardnchiu/agenvoy/issues/new) 공유해 주세요.

<a href="https://github.com/pardnchiu/agenvoy/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=pardnchiu/agenvoy&cache_bust=2026-05-12" alt="Agenvoy contributors" />
</a>

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
