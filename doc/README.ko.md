<p align="center">
  <picture style="margin-down: 1rem">
    <img src="./logo.svg" alt="Agenvoy" width="320">
  </picture>
</p>

<p align="center">
  <strong>Agenvoy | 반복 작업을 자동화하는 로컬 AI 에이전트</strong>
</p>

<p align="center">
  단일 Go 바이너리. 데이터와 인증 정보는 모두 로컬 보관.<br>
  도구를 자동 생성·샌드박스 테스트하고 MCP로 Claude Code·Codex와 공유.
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
> WebUI(v1.5.0+)와 TUI(v1.6.4+)는 AI 협업 개발. v1.7.0부터 AgenvoyGuard 프레임워크를 도입해 전 모듈로 확대하고, 변경 후 필요한 테스트 파일과 검증을 자동으로 보완. [개발 자동화 도입 현황](#개발-자동화-도입-현황) 참고.

## 벤치마크

[Terminal-Bench](https://www.tbench.ai/) 4개 과제, 각 3회(`qwen4-35b-a3b`는 6회). 1회 평균 시간·비용이며, 전부 해결하지 못한 경우만 해결 횟수 표시. [테스트 조건](https://agenvoy.com/ko/benchmark-terminal-bench-2026-12-14)

| 하네스 | `claude-opus-5-5` | `gpt-6.2-sol` | `gemini-4-neon` | `grok-4.7` | `deepseek-flash` | `qwen4-35b-a3b` |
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

1. **설치** (macOS / Linux; Windows·Android는 아래 참고):

   ```bash
   curl -fsSL https://agenvoy.com/scripts/install.sh | bash
   ```

   TUI가 열립니다. 다시 열려면 `agen`.
2. **모델 추가** — `/model add`: 로그인(Copilot, ChatGPT, Claude) 또는 API key 입력.

가이드: [5분 빠른 시작](https://agenvoy.com/quickstart-install).

<details>
<summary><strong>macOS</strong></summary>

절전을 꺼 스케줄 중단 방지:

```bash
sudo pmset -c sleep 0
```

</details>

<details>
<summary><strong>Windows (WSL 사용)</strong></summary>

일반 권한 PowerShell에서 실행:

```powershell
irm https://agenvoy.com/scripts/install.ps1 | iex
```

WSL·Ubuntu·Agenvoy를 설치하고 재부팅 후 자동 재개. 로그인 시 실행되며 **Agenvoy CLI** 바로 가기 생성. 신규 WSL은 1 CPU / 1 GB 제한(`%USERPROFILE%\.wslconfig`).

</details>

<details>
<summary><strong>Android</strong></summary>

Android 15 QPR2 / 16+ 내장 Terminal: **개발자 옵션 → Linux 개발 환경** 활성화, `curl` 설치 후 위 Linux 명령 실행:

```bash
sudo apt update && sudo apt install -y curl
```

그 외 기기: Termux에 Ubuntu 설치:

```bash
pkg install proot-distro
proot-distro install ubuntu
proot-distro login ubuntu
```

이어서 `curl` 설치 후 위 Linux 명령 실행:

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

첫 요청은 기존 도구 재사용, 둘째는 스케줄을 만들어 Telegram 전송.

## 대만에서 개발한 AI Agent Harness

[Pardn Chiu](https://pardn.io/) 개발. Web UI는 핸즈프리 음성(웨이크 워드·끼어들기) 지원.

### 왜 Agenvoy인가

- **채팅이 아닌 실행** — 실시간 조사, 파일 정리, 다단계 작업.
- **도구 자동 보완** — 키 없는 공개 API 우선, 없으면 생성·검증·저장.
- **공유 도구 라이브러리** — Agenvoy, Claude Code, Codex 등 모든 MCP 클라이언트가 공유.
- **한 문장 스케줄** — 로컬 실행 후 결과 푸시.
- **가시성과 통제** — 실시간 출력 표시; 민감 경로와 제한 작업은 확인 필요.
- **폭넓은 통합** — 작업별 모델 선택, 이미지 생성, STT/TTS, MCP(OAuth), 12종 원스텝 커넥터(GitHub, Notion, Linear, Stripe...), CuaDriver 데스크톱 제어, Ghidra 디컴파일.
- **인바운드 포트 불필요** — Telegram·Discord는 아웃바운드 연결만 사용.

### 키와 데이터를 내 컴퓨터에 보관

클라우드 VM 에이전트(Meta Muse, OpenAI dots, Grok Bot)와 달리 내 컴퓨터에서 실행.

| 보장 | 세부 내용 |
| :-- | :-- |
| **로컬 저장** | `~/.config/agenvoy`의 SQLite. 계정·클라우드 사본 없음. |
| **키체인 보관** | API key·OAuth token은 OS keychain 보관; 도구 출력의 비밀 값은 모델·로그 전에 마스킹. |
| **기본 샌드박스** | macOS `sandbox-exec` / Linux `bwrap`; 네트워크는 승인 필요, `/config` → Command network로 전역 차단 가능. 관리 API는 localhost 한정; LAN은 `make app ENABLE_LAN=1`과 `/config`로 활성화, IP 허용 목록 지원. |
| **모델 자유 선택** | 원하는 제공자, 또는 Ollama / LM Studio로 완전 오프라인. |

## 무엇을 할 수 있나

<details>
<summary><strong>실시간 질문에 실시간 답변 받기 (Web Search / Tool Generate)</strong></summary>

> 타이베이 날씨 어때?
>
> 실시간 데이터 조회. 도구가 없으면 공개 API를 호출하거나 직접 생성.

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
> 전송 위치·형식·시간을 확인한 뒤 스케줄 생성.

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
> 로컬 파일을 검색해 답변.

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
> 작업을 나누고 도구를 호출해 결과를 통합.

<p align="center">
  <a href="https://youtu.be/nIV1xz_HIJg">
    <img src="https://img.youtube.com/vi/nIV1xz_HIJg/maxresdefault.jpg" alt="Skills / Sub-agents 데모" width="640">
  </a>
</p>

</details>

## 플러그인을 기다릴 필요 없이 — 도구를 직접 만듭니다

먼저 **키 없는 공개 API**를 호출하고, 없거나 인증이 필요하면 스크립트 도구를 작성·샌드박스 테스트·등록.

```mermaid
flowchart LR
  A[공백 감지] --> B[API 찾기]
  B -->|적합| D[호출 및 공유]
  B -->|적합한 것이 없거나 키 필요| C[작성 및 테스트]
  C --> D
```

### 다른 에이전트에도 같은 능력을 (MCP Server)

Claude Code, Codex, OpenCode 등에서 가능:

- 모든 샌드박스 도구 실행
- 없는 도구 생성
- 도구 라이브러리 공유

데모 도구: [`fetch_weather`](demo/fetch_weather/) · [`fetch_crypto_price`](demo/fetch_crypto_price/)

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

단일 Go 코어. TS/Python 프로젝트(OpenClaw, Hermes Agent, DeepSeek Harness, pi)와 다름.

| 기능 | 하는 일 |
| :-- | :-- |
| 자동 도구 생성 | 공개 API 호출, 또는 작성·검증·등록 |
| MCP server & client | 도구 공유; stdio/HTTP 서버 연결(실시간 갱신·OAuth) |
| 멀티 모델 디스패치 | 11개 제공자 + OpenAI 호환 엔드포인트, 작업별 선택 |
| 스케줄러 | skill 연동 일회성·cron 작업 |
| 3계층 메모리 | 컨텍스트·벡터 검색·SQLite 전문 아카이브; 도구 수정은 세션 간 유지 |
| 샌드박스 실행 | Linux `bwrap`, macOS `sandbox-exec`; 시작 불가 시 실행 거부 |
| Skills & sub-agents | Markdown 지침 팩과 위임 |
| 라이프사이클 hook | 에이전트가 작성한 Python/JS, 7개 지점(전송 전, 도구 전후, `ask_user` 후, 완료/취소)에서 차단·중단 |
| 자기 개선 | 실패 도구 재작성·재시도; 변경 파일 버전 관리로 파일별·작업별 복원 |
| 실시간 음성 | Web UI의 Gemini Live, 끼어들기 가능 |
| 실시간 출력 & 풍부한 채팅 | TUI·Web 스트리밍; Web은 차트·Mermaid·수식·코드 렌더링 |
| 비밀 값 마스킹 | 키·토큰을 모델·로그 전에 마스킹 |
| 전사 & 이미지 | 오디오·비디오 전사, 이미지 생성 |

**41개 내장 도구**: 8개 schema만 기본 로드, 나머지는 온디맨드로 prompt cache 유지. [Built-in Tools](https://agenvoy.com/built-in-tools-overview).

### 핵심 패키지

동일 제작자의 독립 MIT 패키지 7종:

| 패키지 | 역할 |
| :-- | :-- |
| [go-llm-router](https://github.com/pardnchiu/go-llm-router) | 통합 LLM 클라이언트(OAuth·스트리밍) |
| [ToriiDB](https://github.com/pardnchiu/ToriiDB) | 내장 KV + 벡터 저장소(메모리·캐시) |
| [go-scheduler](https://github.com/pardnchiu/go-scheduler) | cron 스케줄러 |
| [go-browser](https://github.com/pardnchiu/go-browser) | JS 렌더링 웹 수집·HTML→Markdown 변환 |
| [go-bot](https://github.com/pardnchiu/go-bot) | Telegram·Discord 어댑터 |
| [QuickUI](https://github.com/pardnchiu/QuickUI) | 순수 HTML 템플릿 Web UI 렌더러 |
| [NanoMD](https://github.com/pardnchiu/NanoMD) | Markdown·차트·Mermaid·수식 렌더러 |

## 어디서나 에이전트와 대화

모든 채널이 같은 에이전트·도구·메모리를 공유.

| 채널 | 사용 방법 |
| :-- | :-- |
| TUI | 슬래시 명령·세션 전환 |
| Web 대시보드 | `http://127.0.0.1:17989`; 세션·도구·스케줄·메모리 관리, 16개 언어 |
| Telegram / Discord | 포트·프록시 불필요; 메시지로 진행 작업 조정, `/new <message>`로 새 작업 시작 |
| REST API | `POST /v1/send`(SSE); 일회성 CLI: `agen -p` |
| MCP server | Claude Code, Codex, OpenCode, Cursor |

## 권장 설정

> [!NOTE]
> **무료 요금제 비권장.** Ollama Cloud Free는 2026-11-09(PT 17:40) 종량제 전환(`gemma4:31b`, `gpt-oss:120b`, `gpt-oss:20b`, `nemotron-3-super`, `nemotron-3-ultra`는 크레딧 필요). 로컬 Ollama는 무료이나 소형 모델은 도구 호출이 불안정. 최저가 권장: GitHub Copilot($10/월).
>
> NVIDIA NIM도 비권장: `gpt-oss-120b`는 2026-09-04 종료, 나머지는 속도·안정성 부족.

1. 주 구독 선택:
   - GitHub Copilot ($10/월) — `luna` 권장, 소모 적고 일상 작업 충분
   - X Premium ($8/월) — 체험용, 사용량 확인 필요
   - Google AI Pro ($19.99/월) — `agy` CLI 로그인 필요
   - OpenAI ChatGPT Plus ($20/월)
   - Claude Pro ($20/월) — Claude Code 로그인 필요
   - SuperGrok ($30/월)

2. **강력 권장:** TypeSafe Jev를 decision model로 설정. [TypeSafe Console](https://console.typesafe.ai/keys)에서 키 발급, `/model add` → **API Key** → **TypeSafe**로 추가 후 `/model` → **decision**에서 `typesafe@jev-latest` 선택. 무관한 skill(작성자 환경 95.8%)·메모리·검색 결과·페이지 상용구·파일/기록 제외. 입력 10억 토큰당 $42, 출력 무료([TypeSafe](https://docs.typesafe.ai/models), 2026-11-11). 상세: [Quickstart](https://agenvoy.com/quickstart-decision), [fetch_page](decision/fetchPage.md), [read_files](decision/readFiles.md).

## 검증된 설계

Agenvoy가 먼저 구현하고 다른 팀도 같은 방향을 채택한 설계. 공개 commit·release 첨부.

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

생성 → 검증 → 수정 → 재검증. 최종 결정은 시니어 개발자.

| 버전 | 범위 | 상태 |
| :-- | :-- | :-- |
| v1.5.0 | AI 협업 WebUI([AI 도입 전후 비교](./diff/README.md)) | 도입 완료 |
| v1.6.4 | AI 협업 TUI | 도입 완료 |
| v1.7.0 | AgenvoyGuard를 전 모듈에 적용(초기: Ghidra 확장, 읽기 전용 명령 허용 목록) | 도입 완료 |
| 향후 릴리스 | AgenvoyGuard 기본 적용 Coding Mode | 계획 중 |

## 라이선스

이중 라이선스:

- **오픈 소스** — [AGPL-3.0](../LICENSE). 파생물 및 네트워크 서비스는 동일 라이선스로 소스 공개 필수.
- **상업용** — AGPL-3.0 소스 공개 요건을 충족할 수 없는 용도. 소프트웨어 권리만 포함, 별도 작업은 별도 청구. [COMMERCIAL.md](../COMMERCIAL.md).

AGPL-3.0 제7조 (b)·제13조에 따라 Web UI `Config > System` → `Other`의 **License**·**Source**(저작권·보증 부인·라이선스·소스 링크)는 눈에 띄게 유지하면 위치·스타일 변경 가능하나 제거·숨김 불가. 상업용 라이선스로 면제.

## 작성자

아이디어는 [issue](https://github.com/pardnchiu/agenvoy/issues/new)로.

<a href="https://github.com/pardnchiu/agenvoy/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=pardnchiu/agenvoy&cache_bust=2026-05-12" alt="Agenvoy contributors" />
</a>

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
