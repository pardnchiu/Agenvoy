# Agenvoy 설정 가이드: Ollama 연결, 작업 예약 및 MCP 서버 설정

최종 업데이트: 2027-01-01

> [README](./README.ko.md)로 돌아가기

## 사전 요구 사항

- macOS 또는 Linux. Windows는 [WSL](#windows-wsl-사용), Android는 내장 Terminal 또는 Termux의 Ubuntu 사용
- 최소 한 개의 모델 공급자 자격 증명
- 선택: Telegram / Discord bot token. STT, TTS, 이미지 생성은 각각 해당 모델과 자격 증명 필요
- 소스에서 빌드: Go 1.26.12 이상과 C 툴체인

## 설치

### 공식 설치 프로그램

```bash
curl -fsSL https://agenvoy.com/scripts/install.sh | bash
agen
```

### Windows (WSL 사용)

일반 권한의 PowerShell에서 실행합니다.

```powershell
irm https://agenvoy.com/scripts/install.ps1 | iex
```

스크립트는 WSL을 켜고 Ubuntu를 설치한 뒤 [공식 설치 프로그램](#공식-설치-프로그램)을 실행합니다. 재시작이 필요하면 다시 로그인한 후 자동으로 이어집니다. 이후 Windows에 로그인하면 백그라운드에서 시작되며, 바탕 화면의 **Agenvoy CLI** 바로 가기로 터미널 화면을 열 수 있습니다.

### Android

Android 15 QPR2 / 16 이상이고 내장 Terminal이 있는 기기(Pixel, Galaxy Z Flip 7 등): **개발자 옵션 → Linux 개발 환경**을 켜고 `curl`을 설치한 뒤 [공식 설치 프로그램](#공식-설치-프로그램)을 실행합니다.

```bash
sudo apt update && sudo apt install -y curl
```

그 밖의 기기: Termux에서 `proot-distro`로 Ubuntu를 설치하고 로그인합니다.

```bash
pkg install proot-distro
proot-distro install ubuntu
proot-distro login ubuntu
```

이어서 `curl`을 설치하고 [공식 설치 프로그램](#공식-설치-프로그램)을 실행합니다.

```bash
apt update && apt install -y curl
```

### 소스에서 빌드

```bash
git clone https://github.com/pardnchiu/agenvoy.git
cd agenvoy
go build -tags fts5 -ldflags "-X github.com/pardnchiu/agenvoy/internal/runtime.CurrentVersion=dev" -o agen ./cmd/app/
./agen
```

`CGO_ENABLED=1`이 필수입니다. `mattn/go-sqlite3`(FTS5)에는 pure-Go 경로가 없습니다.

### Makefile 사용

```bash
make app
```

| 타깃 | 동작 |
| --- | --- |
| `make app` | daemon 중지 → 빌드, 버전은 `HEAD`가 tag 위에 있으면 그 tag이고 아니면 `(dev)` → `~/.local/bin/agen`에 설치하고 내장 skill 다시 생성 → daemon과 TUI 시작 |
| `make app ENABLE_LAN=1` | 위와 같으며 LAN access도 포함해 컴파일(build tag `lan`) |
| `make dev` | `make app`과 같지만 프런트엔드를 `../agenvoy-webui`(`WEBUI_DIR`)에서 직접 읽어 수정 시 재빌드 불필요. LAN access 포함 |
| `make stop` | daemon 중지 |
| `make update` | 내장 업데이트 스크립트 실행 |
| `make test` | `go test -v -count=1 ./...` |

- 내장 skill은 `extensions/skills`로 `~/.config/agenvoy/skills/.system`에 다시 생성합니다
- script 도구는 `~/.config/agenvoy/tools`에서만 로드합니다. 사용자 도구는 `script/`, 내장 도구는 `.system/`에 있으며 이름이 같으면 내장 도구가 우선합니다
- 내장 script 도구는 `ghidra_analyze`뿐이며 [App decompiler](#mcp-클라이언트-설정)를 켤 때만 기록됩니다

### 설치 없이 실행

```bash
go run ./cmd/app/
```

## 설정

런타임 데이터는 `~/.config/agenvoy/`에, 자격 증명은 운영체제 keychain에 저장합니다. API key나 token을 프로젝트 파일이나 Git에 넣지 마십시오.

### 공통 자격 증명

| Keychain 항목 | 용도 |
| --- | --- |
| `OPENAI_API_KEY` | OpenAI 및 OpenAI 오디오 모델 |
| `CLAUDE_API_KEY`, `XAI_API_KEY`, `DEEPSEEK_API_KEY`, `MISTRAL_API_KEY`, `NVIDIA_API_KEY` | 해당 공급자(`xai`는 기존 `GROK_API_KEY`도 계속 읽음) |
| `OPENROUTER_API_KEY` | OpenRouter 및 해당 오디오 모델 |
| `TYPESAFE_API_KEY` | TypeSafe decision 모델. [TypeSafe Console](https://console.typesafe.ai/keys)에서 생성 |
| `CLOUDFLARE_API_KEY`, `CLOUDFLARE_ACCOUNT_ID` | Cloudflare, 둘 다 필수. `CLOUDFLARE_GATEWAY_ID`는 선택 |
| `TELEGRAM_TOKEN`, `DISCORD_TOKEN` | 챗봇 |
| `GEMINI_API_KEY` | Gemini 모델, 오디오 및 음성 기능 |
| `OLLAMA-CLOUD_API_KEY` | Ollama Cloud(하이픈도 이름의 일부) |
| `COMPAT_<NAME>_API_KEY` | `<NAME>`이라는 이름의 OpenAI 호환 endpoint(선택) |

읽는 순서: keychain(service `agenvoy`) → Linux의 `~/.config/agenvoy/.secrets`, `secret-tool`을 쓸 수 없을 때의 fallback이며 권한은 0600 → 같은 이름의 환경 변수.

**API key를 쓰지 않는 provider**(`/model add`로 로그인, 제한 시간 10분, `Esc`로 취소)

- `copilot`: device code
- `codex`: 브라우저와 device code 로그인을 동시에 제공
- `grok`: 브라우저 로그인. 인증 코드나 callback URL을 붙여 넣을 수 있음
- `claude-code`, `agy`(Antigravity): 로컬 `claude`, `agy` CLI 사용. `PATH`에 있을 때만 표시

브라우저는 GUI가 있을 때만 자동으로 열립니다. SSH나 GUI가 없는 머신에서는 링크를 다른 기기에서 여십시오.

**v1.6.0부터의 xAI 접두사**: API key는 `xai`(이전 `grok`), Grok Build OAuth는 `grok`(이전 `grok-oauth`)입니다. `config.json`의 기존 이름은 자동으로 바뀌지 않으므로 먼저 `grok@`을 `xai@`로 바꾼 다음 `grok-oauth@`을 `grok@`으로 바꾸십시오.

provider별 모델 목록은 15분 동안 캐시되며 자격 증명이 바뀌면 지워집니다.

### 오디오 및 이미지 모델 라우팅

STT, TTS, 이미지 모델은 각각 따로 설정합니다: `/model stt`, `/model tts`, `/model image`. `disable`을 고르면 꺼집니다.

- STT / TTS: OpenAI, Gemini, OpenRouter
- 이미지: OpenAI, Codex, xAI, Grok, Gemini, OpenRouter

**v0.34.4**부터 Telegram과 Discord는 음성에 음성으로 자동 응답하지 않습니다. `generate_audio`로 오디오를 만들어 보낼 수는 있습니다.

### 챗봇 연동

Telegram과 Discord를 지원하며 bot token만 필요합니다. daemon이 외부로 연결하므로 인바운드 포트나 공개 endpoint가 필요 없습니다.

- **인증**: 새 채팅은 인증 코드(5분간 유효)를 입력해야 하며, 코드는 daemon log, TUI, 설정된 `admin` 채팅에 표시됩니다
- **실행 중의 메시지**: 현재 작업에 합쳐집니다(그룹에서는 @bot 필요)
- **`/new <메시지>`**: 새 작업을 따로 시작하며 첨부 파일을 포함할 수 있습니다. Telegram은 `/new@<bot>`도 받습니다

그 밖의 플랫폼은 분명한 보안 개선이 없는 한 계획에 없습니다.

### 런타임 설정

설정 파일은 `~/.config/agenvoy/config.json`이며 직접 고쳐 저장하면 바로 적용됩니다. `limits`는 올릴 수만 있습니다. 설정값과 기본값 중 큰 값을 씁니다.

| 설정 | 기본값 | 설명 |
| --- | ---: | --- |
| `limits.max_tool_iterations` | `256` | 작업당 도구 반복 상한 |
| `limits.agent_send_timeout_seconds` | `600` | 모델 요청 timeout(초) |
| `limits.max_history_messages` | `16` | 유지하는 최근 메시지 수 |
| `limits.max_history_bytes` | `4194304` | 기록 메시지 크기 상한(바이트) |
| `reply_lang` | `"auto"` | 응답 언어. `auto`는 사용자 메시지를 따르며, 요청이나 skill에서 따로 지정 가능 |
| `output_dir` | `""` | 위치를 지정하지 않았을 때의 출력 폴더. 비어 있으면 `~/Downloads`, 그 폴더가 없으면 `~/.config/agenvoy/download` |
| `model_tag` | `{}` | 모델 tier, `{"<model>": "S"\|"A"\|"B"\|"C"\|"pass"}`. [모델 티어](#모델-티어) 참조 |
| `net_white_list` | `[]` | `http_request`가 연결할 수 있는 loopback 또는 사설 주소 호스트 |
| `readable_path` | `[]` | `read_files`, `find_files`가 확인 없이 읽을 수 있는 `$HOME` 밖의 경로. 내장 시스템과 패키지 위치에 추가됨. 절대 경로이거나 `~/`로 시작해야 함 |
| `decision_model` | `""` | `typesafe@<model>` 또는 `openrouter@<model>`. 빈 문자열이나 `off`는 꺼짐. [Decision 모델](#decision-모델) 참조 |
| `read_only_command` | `[]` | 추가할 읽기 전용 명령으로 확인 없이 실행. `bin`, `bin subcommand`, `bin subcommand subcommand`로 매칭 |
| `command_network_disabled` | `false` | `true`면 `run_command`의 `network: true`를 거부. `/config` → **Command network** |
| `hook_network_disabled` | `false` | `true`면 hook의 네트워크 차단. `/config` → **Hook network** |
| `lan_access_enabled` | `false` | `true`면 LAN에 API 제공. LAN 빌드에서만 유효. [HTTP API 레퍼런스](#http-api-레퍼런스) 참조. `/config` → **LAN access** |
| `lan_allowlist` | `[]` | LAN에서 연결할 수 있는 IP 또는 CIDR. 비우면 같은 네트워크 전체 허용. 잘못된 항목은 건너뛰지만 제한은 유지. `/config` → **LAN allowlist** |
| `ghidra_enabled` | `false` | `script_ghidra_analyze` 사용. `/config` → **App decompiler** |

- **`reply_lang`**: `auto`, `en`, `zh-TW`, `zh-HK`, `zh-CN`, `ja`, `ko`, `es`, `fr`, `de`, `pt`, `it`, `ru`, `vi`, `th`, `id`, `ar` 또는 임의의 언어 이름을 받습니다. 후속 제안, 요약, Web UI의 언어도 정합니다
- **`output_dir`**: `~`를 확장하고 폴더를 자동으로 만듭니다. 만들 수 없으면 거부하고, 나중에 쓸 수 없게 되면 기본값으로 돌아갑니다
- **Config › System**(Web): 언어, 출력 폴더, 업데이트, Security(네트워크와 LAN 스위치), 서드파티 확장(Computer use, App decompiler)
- **설정 파일 손상**: 내장 경로 규칙은 그대로 적용됩니다. TUI는 초기화할지 묻고(`y`는 원본을 `config.json.corrupt`로 변경), `agen -p`는 바로 오류를 냅니다

고정된 내장 값:

| 상수 | 기본값 | 설명 |
| --- | ---: | --- |
| `MAX_SESSION_TASKS` | CPU 코어 수의 절반, 최소 `3` | 세션당 병렬 작업 수. 초과하면 대기열 |
| `MAX_CONCURRENT_SUBAGENTS` | 위와 같음 | 동시에 실행하는 subagent leg. 초과하면 대기열 |
| `MAX_CONCURRENT_TOOLS` | 위와 같음 | 한 턴에 동시에 실행하는 도구 호출. 초과하면 대기열 |
| `MAX_SUBAGENT_TIMEOUT_MIN` | `30` | subagent timeout(분) |
| `MAX_RESUME_WAIT_MIN` | `60` | pending이 답을 기다리는 시간(분) |

```json
{
  "limits": {
    "max_tool_iterations": 512,
    "agent_send_timeout_seconds": 900
  }
}
```

### TUI 실행 모드

공급자 13개(Ollama Cloud 포함)가 내장되어 있으며 `claude-code`, `agy`, OpenAI 호환 endpoint도 쓸 수 있습니다.

**로컬 및 사용자 지정 endpoint**

- `/model add`는 Ollama(`http://localhost:11434/v1`)와 llama.cpp(`http://localhost:8080/v1`)를 자동으로 감지해 **Custom** 탭 끝에 표시합니다
- 다른 port나 호스트는 **Local/Custom**에서 추가하며 URL은 `compats`에 저장합니다
- 모델 이름은 `<name>@<model>`입니다(예: `ollama@gemma3:4b`). 기존 `compat[NAME]@<model>`은 자동으로 바뀝니다
- request body와 `Authorization: Bearer <key>`만 보내며, 전용 header가 필요한 endpoint는 지원하지 않습니다. 예를 들어 opencode Go `opencode.ai/zen/go/v1`은 [2026-09-03 공지](https://x.com/opencode/status/2095410501400289576)부터 `x-opencode-session`을 요구합니다

**Fast mode**: 입력 영역이 비어 있을 때 `Shift+F`를 누르면 지원하는 provider에 더 빠른 service tier를 요청합니다. header에 `[fast]`가 표시되며 현재 프로세스에만 적용됩니다.

### 에이전트 선택 및 확인 라우팅

**선택**

- `/<skill_name>`으로 실행하면 Skill 설명이 모델 선택의 힌트가 됩니다. `run_skill`로 로드하면 모델을 다시 고르지 않습니다
- 예약된 Skill은 최상위 작업으로 실행되며 `invoke_subagent`를 보낼 수 있습니다
- 100B 이하 모델은 간결한 system prompt를 씁니다. `official_guide_enabled`를 켜면 공식 모델 가이드를 추가합니다(기본값 꺼짐)

**확인**: 요청이 시작된 채널로 돌아갑니다. TUI 외의 확인은 5분 후 만료되며 작업은 pending으로 남습니다.

| 선택지 | 효과 |
| --- | --- |
| **Yes** | 이번 호출 허용 |
| **Yes, don't ask again** | allow rule에 추가 |
| **Yes, allow this turn** | 이 작업의 나머지에 auto 규칙 적용 |
| **No, skip this** | 이번 호출을 건너뜀. agent에게 이유를 전달할 수 있음 |
| **Abort task** | 중지하고 pending 유지 |
| **Cancel task** | 중지하고 pending 삭제 |

`run_command` 확인에는 dispatcher model이 쓴 한 문장 설명이 붙습니다. 10초 안에 응답이 없으면 표시하지 않습니다.

### 모델 티어

| Tier | 용도 |
| --- | --- |
| `S` | 가장 강함. 코드 작성, 또는 깊이나 정밀도가 필요한 작업 |
| `A` | 대부분 작업의 기본값 |
| `B` | 주류 중간 등급 |
| `C` | 빠르고 저렴하며 도구를 안정적으로 호출 |
| `pass` | 세션에 지정했을 때만 사용. 자동 배정과 fallback에서 제외되고 이름을 지정해도 선택되지 않음 |

`/model`에서 모델을 고르고 `t`를 누르거나 **Config › Model › Fallback Priority**에서 설정하며 바로 적용됩니다. 설정하지 않으면 이름으로 추론합니다. 예를 들어 `claude-opus`는 S, `claude-sonnet`은 A, `claude-haiku`는 B, `*-mini`와 `gemma*` / `qwen*` 같은 오픈 소스 모델은 C입니다.

| 작업 | 범위 | Tier 순서 | Reasoning |
| --- | --- | --- | --- |
| `code` | 코드 작성, 수정, 테스트. 깊이나 정밀도가 필요한 요청 | S>A>B>C | `xhigh` |
| `chat` | 인사, 짧은 답변, 번역 | B>C>A>S | `none` |
| `fetch` | 도구로 데이터를 가져와 그대로 반환 | C>B>A>S | `low` |
| `research` | 여러 출처에서 수집해 결론 도출 | S>A>B>C | `high` |
| `work` | 계획, 리뷰, 작성, 그 밖의 작업 | A>S>B>C | `medium` |

**적용 시점**

- 세션 모델이 `auto`이면 이 순서를 씁니다. 고정 모델은 순위를 매기지 않고 fallback도 하지 않습니다
- 세션 reasoning이 `auto`이면 위 표의 수준을 쓰고, 결과가 없으면 `medium`입니다. 요청에 지정된 수준이 우선합니다. 새 세션의 기본값은 `medium`입니다

**같은 tier 안의 순서**

- 구독형 우선: `claude-code`, 그다음 `codex`
- 같은 모델에 provider가 여럿일 때: `claude-code` → `codex` / `grok` / `agy` → `copilot` → 직접 API → `openrouter`
- 긴 입력이나 `research`는 context window가 작은 `copilot` 이외의 provider를 우선합니다
- X 관련 요청은 `grok` / `xai`를 우선합니다(`x_search` 도구 포함, xAI가 과금). 웹 검색이 필요한 그 밖의 요청은 `agy`를 우선합니다

**실패 처리**: 같은 모델로 최대 3회 재시도한 뒤 순서대로 다음 모델로 바꿉니다. 실패한 모델의 provider는 건너뛰며, 후보는 먼저 10초 health check를 거치고 최대 4회 돕니다.

**Context 상한**: `llm-io.agenvoy.com`(캐시 1시간)에서 가져오고, `copilot@`은 GitHub API(24시간)에서 가져오며, 알 수 없는 모델은 128K입니다. 80%에 도달하면 compact를 시작합니다.

**Subagent**: leg마다 한 가지 작업만 하며 `model`이 필수입니다. 등록되지 않았거나 `pass`인 모델은 거부합니다. `auto`는 세션 고정 모델, dispatcher 순으로 적용합니다. `subagent_dispatch` guide는 위 표보다 한 단계 낮은 tier를 권하지만 프로그램이 강제하지는 않습니다. 보고서는 `~/.config/agenvoy/download/temp-<report_name>.md`에 씁니다.

### Decision 모델

선택형 질문에 1초도 안 되어 confidence와 함께 답하며, 요청을 배정하고 main 모델에 들어가는 내용을 걸러 내는 데 씁니다.

- **공급자**: `typesafe`(`TYPESAFE_API_KEY`) 또는 `openrouter`(`OPENROUTER_API_KEY`). `cloudflare/clairic`, `respan/span-01*`, `scaledown/classify-1`은 지원하지 않습니다
- **권장**: `typesafe@jev-latest`(early access). 입력 token 10억 개당 $42, 출력은 무료입니다(2026-11-11 [모델 페이지](https://docs.typesafe.ai/models)). 설정 단계와 실측은 [Quickstart](https://agenvoy.com/quickstart)를 참조하십시오
- **설정**: `/model add` → **API Key** → **TypeSafe**에서 key를 저장한 뒤 `/model decision` 또는 **Config › Model**의 **Decision**에서 고릅니다
- **규칙**: timeout은 3초입니다. 배정과 skill 목록을 제외하면 confidence가 0.7 이상이어야 합니다. 실패하면 decision 모델이 없는 것과 같습니다

| 용도 | 판단 내용 | 답이 없을 때 |
| --- | --- | --- |
| 배정 | 작업 종류, 모델 지정 여부, 직전 요청을 이어 가는지 여부. dispatcher 모델과 동시에 실행하며 먼저 유효한 답을 낸 쪽을 채택 | dispatcher의 답 채택 |
| 감시(`run_command`의 `background: true`) | 오류 키워드와 일치한 출력이 실제 실패인지, 중복인지 | 그대로 보고. 30초마다 최대 1회, 최신 출력 최대 8 KiB 포함 |
| `search_web` | 무관한 결과 제거 | 모두 유지 |
| `fetch_page` | 페이지 노이즈 제거. 20,000자 이하는 페이지 전체를 판단하고 더 길면 블록별로 필터링. 1 MiB를 넘으면 앞의 1 MiB만 검사 | 전체 페이지 반환, 최대 1 MiB |
| `read_files` | 16,384자 이하는 파일 전체를, 더 길면 단락별로 판단하며 무관한 단락은 행 번호 표시로 대체. `full: true`는 건너뜀 | 전체 파일 반환 |
| `read_history` | 무관한 run 생략(16,384자 이상). 두 번째 읽을 때는 반드시 반환 | 모두 반환 |
| Turn context | 관련된 skill과 summary 항목만 나열. 맞는 도구가 없으면 도구 제작 가이드를 안내 | 모두 나열 |
| 세션 요약 | 병합 전에 노이즈 대화와 오래된 항목 제거 | 모두 유지 |
| Context 초과 | 불필요한 도구 단계를 먼저 제거. 최신 단계와 `write_todo`는 유지 | 오래된 것부터 줄임 |

실측: [fetch_page](./decision/fetchPage.md), [read_files](./decision/readFiles.md).

배정할 때는 요청과 최근 메시지 4개를 받으며 메시지마다 2,048자까지만 씁니다. 이어지는 요청은 이전 모델과 reasoning을 그대로 쓰며, 기록 유지 시간은 `openai` / `codex` 30분, `gemini` 60분, 그 밖은 5분입니다.

### 권한 모드

| 수준 | 적용 조건 | 동작 |
| --- | --- | --- |
| `⏸ safe` | 작업 디렉터리가 `$HOME` 자체, `$HOME` 밖, `~/.config/agenvoy` 안, 또는 민감 경로 | 쓰기, 명령, 읽기 전용이 아닌 도구, 민감 경로 읽기 모두 먼저 확인 |
| `⏵⏵ auto` | 작업 디렉터리가 `$HOME`의 민감하지 않은 하위 디렉터리이거나 **Yes, allow this turn**을 고른 경우 | 프로젝트 안은 바로 실행하고 프로젝트를 벗어나면 안전 규칙이 막음 |
| `⚠ trust` | 직접 전환하거나 `trust`로 표시된 skill / 스케줄로 실행 | `sudo`를 제외하고 모두 통과 |

`denied_path`와 `denied_command`는 모든 수준에서 거부됩니다.

- **전환**: TUI는 `Shift+Tab`, Web UI는 입력창 오른쪽 위의 태그, API는 `/v1/send`의 `mode`를 씁니다
- **기본값**: 작업 디렉터리에 따라 정합니다. Web UI의 선택은 세션별로 cookie `agenvoy_mode`에 저장합니다
- **유지**: 모드는 pending과 백그라운드 job에 기록되어 재개하거나 이어 갈 때 유지됩니다. subagent도 상속합니다

**신뢰된 skill 및 스케줄**

- 설정: `/skill` 또는 `/schedule` → `permission`(TUI). **Skills** → **Trust** 또는 **Schedule** → **Setting schedule**(Web)
- 목록: `~/.config/agenvoy/trust_skill`뿐이며 스케줄은 `scheduler/<name>`으로 기록합니다
- 적용: 요청이 그 skill이나 스케줄로 실행될 때이며 subagent도 포함합니다. `run_skill`로 로드한 것에는 적용하지 않습니다
- 해제: 내용이 수정되거나 스케줄이 삭제되면 자동으로 제거되며 다시 trust해야 합니다
- **내용을 하나하나 확인한 skill에만 켜십시오**: 묻지 않고 임의의 경로에 쓰고 되돌릴 수 없는 명령을 실행합니다

| 호출 | `⏸ safe` | `⏵⏵ auto` | `⚠ trust` |
| --- | --- | --- | --- |
| 읽기 전용 도구, allowlist에 있는 읽기 전용 명령 | 실행 | 실행 | 실행 |
| 작업 디렉터리 안의 쓰기와 명령, `rm` 포함 | 확인 | 실행 | 실행 |
| 그 밖의 도구, `network: true` | 확인 | 실행 | 실행 |
| `$HOME` 안 민감 경로 읽기 | 확인 | 실행 | 실행 |
| 대상이 `$HOME` 안이고 작업 디렉터리 밖 | 확인 | 확인* | 실행 |
| 민감 경로에 닿는 쓰기나 명령 | 확인 | 확인* | 실행 |
| 되돌릴 수 없는 명령 | 확인 | 확인*, allow rule로 건너뛸 수 없음 | 실행 |
| `$HOME` 밖의 경로(읽기 가능 목록 제외) | 비밀번호 | 비밀번호 | 실행 |
| `sandbox: false` | 비밀번호 | 비밀번호 | 실행 |
| `sudo` | 비밀번호 | 비밀번호 | 비밀번호 |

\* [decision 모델](#decision-모델)이 있고 영향이 작다고 확신하면 바로 실행하며, 아니면 확인합니다.

실행하거나 승인한 경로는 daemon이 살아 있는 동안 해당 세션에서 유효합니다. `download_file`, `generate_image`, `generate_audio`의 `output_file`은 쓰기와 같은 규칙을 따르며, 상대 경로로 출력 폴더 안에 저장하면 확인하지 않습니다.

**되돌릴 수 없는 명령**

- Git: `git reset --hard`, `git clean`, force push, 원격 브랜치 삭제, `gh pr merge`, 쓰기용 `gh api`
- 인프라: `terraform` / `tofu` / `pulumi` / `cdk` / `kubectl` / `helm`의 적용과 삭제, 클라우드 CLI의 삭제 / 배포 / IAM 변경
- 배포: `firebase`, `vercel`, `netlify`, `wrangler`, `fly`, `serverless`
- 데이터: 데이터베이스 migration, 파괴적 SQL
- 유출과 원격 실행: 다운로드를 인터프리터로 연결, 네트워크 접근과 비밀 값 읽기를 함께 수행, 민감 파일 업로드

도구 인자만 보고 판단하며 스크립트 내부의 동작은 알 수 없습니다.

### 제한된 경로와 명령

| 분류 | 범위 | 처리 |
| --- | --- | --- |
| 금지 | 내장 목록(Agenvoy 기록과 채널 인가, 브라우저, 메일, 비밀번호 관리자, 다른 CLI의 자격 증명)과 `denied_path`, `denied_command` | 항상 거부. 승인으로도 풀 수 없음 |
| 읽기 전용 | `~/.config/agenvoy`(`download` 제외)와 실행 중인 `agen` | 읽을 수 있지만 쓰기, 이동, 삭제 불가. skill은 `write_skill`로만 수정 |
| 민감 | key와 자격 증명 파일, `.git`, `.claude`, shell 시작 파일, `.mcp.json`. `sensitive_path`로 확장 | 확인 필요 |
| `$HOME` 밖 | 시스템과 패키지 위치 및 `readable_path`는 확인 없이 읽기 가능 | 나머지는 시스템 비밀번호 필요 |
| 권한 상승 | argv `['sudo', ...]`, `sandbox: false` | 시스템 비밀번호 필요 |

- **비밀번호**: daemon이 검증하며 `sudo` 유효 시간 동안 다시 묻지 않습니다. 틀리면 다시 시도할 수 있습니다. 이런 확인에는 **Yes, don't ask again**과 **Yes, allow this turn**이 없습니다
- **채널**: Telegram과 Discord는 비밀번호를 입력할 수 없어 로컬 TUI나 Web UI로 안내합니다. LAN 기기는 Web UI에서 승인할 수 있습니다
- **`$HOME` 밖에 쓰기**: agent가 해당 호출에 `write_paths`를 붙이고 승인 후에만 허용됩니다. 대응하는 사용자 설정은 없습니다
- **샌드박스는 쓰기만 제한**: `run_command`는 시스템이 허용하는 경로를 읽을 수 있지만, argv가 `$HOME` 밖이면서 읽기 가능 목록에 없는 경로를 가리키면 읽기 전용 allowlist를 적용하지 않습니다
- **샌드박스를 시작할 수 없을 때**: `bwrap`이 없거나 Ubuntu 24.04처럼 AppArmor에 막히면 `[Unavailable] sandbox:`로 거부하고 설정 명령을 안내합니다. hook은 건너뜁니다
- **비밀 값 마스킹**: 도구 출력은 `configs/jsons/secret_patterns.json`에 따라 앞뒤 세 글자와 `********`로 가립니다. 짧은 값은 더 많이 가리고 private key 블록은 전체를 가립니다. key가 필요한 명령은 같은 `run_command` 안에서 읽고 사용하십시오(`set -a; . ./.env; set +a; curl ...`). 인자에 마스킹 값이 있으면 거부합니다

### MCP 클라이언트 설정

`~/.config/agenvoy/mcp.json`에 stdio 또는 streamable HTTP server를 등록합니다.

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

- `args`, `env`, `headers` 안의 `${VAR}`는 확장됩니다. `Authorization`에 scheme이 없으면 `Bearer `를 붙입니다
- 그 밖의 필드: `env`(stdio), `auth: "oauth"`와 `oauth_client_name`(HTTP)
- 도구 목록이 바뀌면 자동으로 다시 등록합니다(알림과 60초마다 polling). server instructions는 system prompt에 추가합니다
- agent는 `write_mcp`(`mode=add|patch|remove|reconnect`)로 관리할 수 있습니다. 이렇게 추가한 stdio server는 사용자 권한으로 샌드박스 밖에서 실행되며 `⏸ safe`에서는 확인이 필요합니다

**Connector**: `/connector` 또는 Web UI의 **Config › Connector**에서 호스팅 서비스 12개를 한 번에 추가합니다: GitHub, Cloudflare, Postman, Hugging Face, Notion, Linear, Sentry, Vercel, Supabase, Neon, PlanetScale, Stripe. 추가하면 OAuth 로그인을 시작하고, 제거하면 자격 증명을 지웁니다.

> **번들된 GitHub OAuth client secret은 실행 파일에서 읽을 수 있으며, 이는 의도된 설계입니다.** 데스크톱 프로그램은 client secret을 숨길 수 없고 공식 `gh`도 [직접 내장](https://github.com/cli/cli/blob/trunk/internal/authflow/flow.go)합니다. 이 값만으로는 사용자 데이터를 읽을 수 없으며 해당 사용자의 인증 코드나 token도 필요합니다.

**Computer use**: [CuaDriver](https://cua.ai/cua-driver)로 데스크톱 앱을 조작합니다.

- 켜기: `/config` → **Computer use** 또는 **Config › System › 서드파티 확장**. macOS와 Linux를 지원하며 WSL은 지원하지 않습니다
- 설치: 없거나 버전이 낮으면(Linux) 고정 버전을 내려받아 SHA-256을 대조하며 상한은 10분입니다. 끄면 server만 제거하고 프로그램은 남깁니다
- macOS: "손쉬운 사용"과 "화면 기록" 권한이 필요합니다. `cua-driver permissions grant`를 실행하십시오
- Linux: 그래픽 데스크톱이 필요하며 없으면 `[Unavailable] graphical session`을 반환합니다. KDE와 GNOME 45–49의 Wayland 창 캡처를 자동으로 설정하며 GNOME은 다시 로그인해야 할 수 있습니다
- Ubuntu 26.04, Fedora 44부터 쓰는 GNOME 50 이상에서는 현재 정상적으로 작동하지 않습니다. [GitHub issue #3985](https://github.com/trycua/cua/issues/3985) 참조
- 동작: 파일, CLI, API로 할 수 있으면 GUI를 쓰지 않습니다. 기본적으로 백그라운드에서 조작하고, 실패할 때만 먼저 동의를 받아 포그라운드를 씁니다

**App decompiler**: [Ghidra](https://github.com/NationalSecurityAgency/ghidra)로 로컬 실행 파일(ELF, Mach-O, PE, 펌웨어)을 역분석합니다.

- 켜기: `/config` → **App decompiler** 또는 같은 Web 섹션. macOS와 Linux를 지원하며 `python3`가 필요합니다
- 설치: `brew install --formula ghidra`로 백그라운드에서 설치하며 상한은 60분입니다. macOS에는 Homebrew가 미리 있어야 합니다. Linux는 자동으로 설치하고 시스템 비밀번호를 요구할 수 있으며 root로는 실행할 수 없습니다
- 직접 준비한 버전: `GHIDRA_INSTALL_DIR`와 `JAVA_HOME`을 설정합니다
- 출력: `script_ghidra_analyze`는 Markdown 보고서(파일 정보, 섹션, import / export, 문자열, 함수, 디컴파일된 C)를 만들며 기본적으로 작업 디렉터리의 `<실행 파일 이름>.ghidra.md`에 씁니다
- 끄면 이 도구만 제거하고 Ghidra는 유지합니다

**MCP server로 사용**: `agen`의 stdin이 TTY가 아니면 시작됩니다. 다른 agent의 설정 파일에 쓰면 사용할 수 있습니다. Claude Code는 `~/.claude.json`, OpenCode는 `~/.config/opencode/opencode.jsonc`, Codex는 `~/.codex/config.toml`입니다.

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

### 라이프사이클 훅

작업의 정해진 시점에 실행되는 Python 또는 JavaScript 스크립트로, 작업을 멈출 수 있습니다.

- 위치: `~/.config/agenvoy/hooks/<state>.py` 또는 `<state>.js`. 둘 다 있으면 `.py`를 실행하며 작업 디렉터리는 읽지 않습니다
- 관리: agent에게 만들어 달라고 하거나 TUI의 `/hook`, Web UI의 **Hooks**를 씁니다

| State | 실행 시점 | stdin 필드 | `success: 0`일 때 |
| --- | --- | --- | --- |
| `before_user_send` | 새 요청 실행 전 | `session`, `task_hash`, `input`, `time` | 작업 취소 |
| `before_tool_call` | 도구 호출마다 그 전 | `session`, `task_hash`, `tool_name`, `tool_args`, `input_totals`, `output_totals`, `hit_totals`, `time` | 해당 호출은 실패하고 작업은 계속 |
| `after_tool_call` | 도구 호출 성공 후 | 위와 같으며 `tool_result`, `input_tokens`, `output_tokens`, `hit`, `during_ms` 추가 | 결과를 유지하고 이유를 모델에 전달하며 작업은 계속 |
| `after_tool_error` | 도구 호출 실패 후 | `session`, `task_hash`, `tool_name`, `tool_args`, `error`, `time` | 작업 중지 |
| `after_ask_user` | `ask_user`의 답을 받은 후. pending을 재개할 때는 `before_user_send`를 대신함 | `session`, `task_hash`, `answers`(`[{question, answer}]`), `time` | 작업 중지 |
| `before_task_done` | 작업 종료 전 | `session`, `task_hash`, `input`, `result`, `input_totals`, `output_totals`, `hit_totals`, `during_ms`, `time` | 이유를 agent에 돌려주어 고친 뒤 다시 검사, 최대 3회 |
| `after_task_done` | 작업 완료 후 백그라운드에서 실행 | 위와 같음 | 무시 |
| `after_task_cancel` | 사용자가 취소한 후 | `session`, `task_hash`, `input`, `error`, `input_totals`, `output_totals`, `hit_totals`, `time` | 무시 |

- **환경**: `run_command`와 같은 샌드박스에서 작업의 작업 디렉터리를 기준으로 실행합니다. 제한 시간은 30초(`before_task_done`, `after_task_done`은 5분)이며 네트워크는 기본적으로 허용됩니다
- **출력**: stdout의 마지막 줄은 `{"success": 1|0, "debug": "...", "error": "..."}`여야 합니다. `debug`는 TUI와 Web 대화에 표시되고 나머지 출력은 daemon log에 씁니다
- **실패**: 비정상 종료, 시간 초과, 형식 불일치면 해당 hook을 건너뛰고 `<state>: skipped: <오류>`를 표시하며 작업은 계속됩니다

### Skill, script tool, 훅 생성

agent는 먼저 `read_guides`로 해당 guide를 읽고 씁니다. 쓸 때마다 형식을 자동으로 검사해 `valid: <path>`, 또는 `invalid: <path>`와 모든 문제를 반환합니다. `mode=patch`로 valid가 될 때까지 고친 뒤 실제로 한 번 실행합니다.

| 종류 | guide | 형식 요구 사항 | 실행 테스트 |
| --- | --- | --- | --- |
| Skill | `skill_generate` | `SKILL.md`에 `name`과 `description`이 있음. `name`은 hyphen-case이고 디렉터리 이름과 같음, `description`은 1024자 이하이고 꺾쇠괄호 없음 | 스크립트마다 `run_command`로 정상 입력과 잘못된 입력 테스트 |
| Script tool | `tool_generate` | `tool.json`의 `name`이 snake_case이고 디렉터리 이름과 같음, `parameters`가 올바름, 스크립트가 있음 | `test_script`, 실패하면 수정하며 최대 3회 |
| Hook | `hook_generate` | stdin을 읽고 `success` / `debug` / `error`를 반환하며 구문 검사 통과 | 기대한 `success`가 나올 때까지 `test_script` |

- 기존 skill과 도구를 우선 사용합니다. script tool은 키가 필요 없는 공개 API가 없을 때만 만듭니다
- `write_skill`의 `mode=copy`는 다른 위치의 skill 디렉터리 전체를 복사합니다

```mermaid
graph TB
    Guide[read_guides: skill_generate / tool_generate / hook_generate] --> Write[write_skill / write_tool / write_hook: write 또는 patch]
    Copy[write_skill mode=copy] --> Check
    Write --> Check{형식 검사}
    Check -- invalid, 모든 문제 나열 --> Patch[mode=patch]
    Patch --> Check
    Check -- valid --> Run[한 번 실행: skill 스크립트는 run_command, 도구와 훅은 test_script]
    Run -- 출력이 다름 --> Patch
    Run -- 기대한 출력 --> Done[응답하거나 새 도구 호출]
```

### 세션 분류

| 접두사 | 출처 |
| --- | --- |
| `cli-` | 로컬 CLI |
| `tg-` / `dc-` | Telegram / Discord |
| `chat-` | Web / API |
| `temp-` | 단기 작업. `/session`에 표시되지 않음 |

`self_id`는 고유한 별칭입니다. 소문자이며 최대 32자의 ASCII 문자, 숫자, `_`, `-`를 씁니다. 기존 `bot.json`, `status.json`은 v1.1.2부터 자동으로 이전되지 않습니다.

## 사용법

### 대화형 TUI

```bash
agen
```

텍스트를 입력하면 현재 세션에서 실행됩니다. `/`를 입력하면 명령 메뉴가 열리며 설치된 skill과 스케줄도 표시됩니다.

| 명령 | 용도 |
| --- | --- |
| `/model` | 탭: **model**(Enter 적용, `d` 제거, `t` tier 설정, `w` / `s` fallback 순서 조정), **reasoning**, **dispatch**, **summary**, **decision**, **image**, **stt**, **tts**. `/model add`로 provider를 추가하고 `/model <탭 이름>`으로 바로 열기 |
| `/mcp` | server 추가, 로그인, 재연결, 제거(`d`), `tools`로 확인을 생략할 도구 설정. `connector` 탭은 `/connector`로도 열림 |
| `/session` `/new` | 세션 전환, 삭제(`d`), 생성. `/session name\|id\|role`로 현재 세션 편집 |
| `/compact` `/reset` | `summary`는 요약 보기, `compact`는 중복 대화 제거, `reset`은 초기화(`summary`는 요약 유지, `all`은 요약까지 삭제) |
| `/tool` | script 도구: `enter`로 `allow` / `ask` 전환, `o`로 폴더 열기, `d`로 휴지통 이동. `tool.json`에 `always_allow`가 있으면 그 파일을 고쳐야 함. 내장 도구는 `/config`에서 끔 |
| `/skill` | `permission`: `trust` / `ask` 전환, `o`로 폴더 열기, `d`로 삭제. `system`: 공식 skill 선택. `source`: 외부 출처 선택(`claude`, `codex`, `copilot`, `opencode`, `agents`) |
| `/role` | role 관리(제목 + 설명) |
| `/channel` | `telegram` / `discord` 활성화 또는 비활성화. `d`로 인증된 채팅 취소 |
| `/config` | 로그인 시 시작, 언어, 출력 폴더, channel admin, official guide, command network, hook network, LAN access, LAN allowlist, computer use, app decompiler |
| `/schedule` | `schedule`: `enter`로 즉시 실행, `d`로 삭제. `permission`: `auto` / `trust` 전환. 추가와 편집은 agent에게 요청 |
| `/pending` | 중단된 작업 재개 또는 제거(`d`) |
| `/background` | 백그라운드 작업의 출력 추적 |
| `/hook` | `enter`로 열기, `d`로 휴지통 이동. `(primary)`는 실제로 실행되는 파일. [라이프사이클 훅](#라이프사이클-훅) 참조 |
| `/resume` `/log` `/usage` | 대화 다시 로드. `daemon.log` 실시간 보기. token 사용량 보기(24h / 7d / 28d) |
| `/key` | 자격 증명 편집 또는 삭제(`d`) |
| `/update` | daemon을 중지하고 업데이트한 뒤 종료 |
| `/clear` `/exit` `/quit` | 보이는 대화 지우기. TUI 종료(daemon은 계속 실행) |
| `/<skill>` `/sched-<name>` | skill 또는 스케줄 실행 |

입력 영역이 비어 있을 때의 단축키:

| 키 | 동작 |
| --- | --- |
| `Shift+W` / `Shift+S` | 세션 모델 전환 |
| `Shift+A` / `Shift+D` | reasoning 수준 전환 |
| `Shift+F` | fast mode 전환 |
| `Shift+U` | 현재 provider의 남은 quota 표시. 모델이 `auto`이면 provider 선택 |
| `Shift+G` | 작업 디렉터리의 `CLAUDE.md` / `AGENTS.md` 로드 여부 전환 |
| `Shift+Tab` | [권한 모드](#권한-모드) 전환. 실행 중인 작업이 없을 때 사용 가능 |

**`esc`**

- 팝업: 이전 페이지로 돌아갑니다. 확인, 비밀번호, `ask_user` 팝업에서는 선택지를 골라야 합니다
- 작업 실행 중: 아직 출력이 없으면 바로 취소하고, 있으면 **No** / **Yes cancel** / **Pause keep pending** 중에서 고릅니다
- 작업은 없고 백그라운드 작업이 있을 때: 취소할 수 있는 백그라운드 작업을 나열합니다

**작업**

- 실행 중에는 일반 텍스트만 보낼 수 있으며 현재 작업에 합쳐집니다
- 취소하면 작업이 끝나고 기록에 `[Canceled]`가 남습니다. 일시 정지, **Abort task**, 시간 초과, 창 닫기는 pending을 유지합니다
- 상태 표시줄에 `Connecting`이 표시되면 메시지, Skill, `/pending`을 보내지 않습니다

**표시**: 지원하는 터미널에서는 링크를 클릭할 수 있고 그 밖에는 "텍스트 (URL)"로 표시합니다. 외부 텍스트의 제어 문자는 먼저 제거합니다. Linux의 `sudo`는 지문을 먼저 기다릴 수 있습니다.

### daemon 관리

```bash
agen stop
agen update
```

`agen`을 실행하면 daemon이 자동으로 시작됩니다.

### 단발성 프롬프트

```bash
agen -p "Summarize the diff" --stream
git diff | agen -p "" --allow-edit -m auto -r high
```

새 `temp-` 세션에서 prompt 하나를 실행하고 응답을 출력하며 확인을 묻지 않습니다. `-p`가 비어 있으면 stdin에서 읽습니다.

| 플래그 | `/v1/send` 필드 | 기본값 |
| --- | --- | --- |
| `-m`, `--model` | `model` | `auto` |
| `-r`, `--reasoning` | `reasoning` | `medium` |
| `--stream` | `stream` | 꺼짐 |
| `--work-dir` | `work_dir` | 현재 디렉터리 |
| `--allow-edit` | `enable_edit` | 꺼짐(읽기 전용) |
| `--skip-sandbox` | 없음 | 꺼짐. **매우 위험**: 확인 없이 `sudo`, `$HOME` 밖의 경로, `sandbox: false`를 사용할 수 있음 |

`--stream`은 응답을 stdout으로 스트리밍하고 모델, 도구, thinking은 stderr에 출력합니다. 오류는 exit 1, 취소는 exit 130입니다. prompt는 따옴표로 감싸십시오.

### 웹 및 파일 응답 렌더링

- **파일 전송**: 응답의 `[SEND_FILE:...]` marker는 채널의 파일 전송에 쓰이며 Web에는 표시하지 않습니다. Telegram과 Discord는 읽기가 허용된 파일만 보냅니다
- **렌더링**: `chartjs` 차트, `mermaid` 다이어그램, KaTeX 수식, 구문 강조를 지원하며 해석할 수 없으면 원본 코드를 표시합니다. Telegram과 Discord는 markdown만 받습니다
- **모델과 reasoning**: 브라우저 cookie(`agenvoy_model`, `agenvoy_reasoning`)에 저장하며 세션에는 쓰지 않습니다
- **페이지**: `/monitor/<tab>`(`usage`, `history`, `lessons`, `details`, `daemon`), `/config/<tab>`(`model`, `connector`, `keychain`, `system`), `/features/<tab>`(`roles`, `schedule`, `tools`, `skills`, `hooks`)
- **리소스**: 서드파티 파일은 `vendor.json`의 `sha384`와 대조한 뒤 `~/.config/agenvoy/vendor`에 저장하며, 다르면 동기화를 중단합니다

v1.3.4 개편 비교는 [Web UI 비교](diff/README.md)를 참조하십시오.

### 로컬 HTTP API

`127.0.0.1:17989`와 `[::1]:17989`에서 고정으로 수신합니다.

```bash
curl --fail-with-body -sS \
  -H 'Content-Type: application/json' \
  -d '{"content":"List the available tools","persist":false}' \
  http://127.0.0.1:17989/v1/send
```

### MCP 서버 모드

stdin이 터미널이 아니면 newline-delimited JSON-RPC MCP server를 시작합니다.

```bash
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' \
  | agen
```

`initialize`, `notifications/initialized`, `notifications/cancelled`, `tools/list`, `tools/call`, `ping`을 지원합니다.

## CLI 레퍼런스

| 명령 | 구문 | 설명 |
| --- | --- | --- |
| TUI | `agen` | TUI 열기 |
| Stop | `agen stop` | daemon 중지 |
| Update | `agen update` | 최신 버전으로 업데이트. 기존 `/usr/local/bin/agen`을 제거하며 LAN 빌드는 LAN 빌드로 유지 |
| Prompt | `agen -p <prompt> [flags]` | [단발성 프롬프트](#단발성-프롬프트) 참조 |
| Daemon | `agen --daemon` | daemon 직접 시작 |
| MCP | TTY가 아닌 stdin으로 `agen` 실행 | MCP JSON-RPC 제공 |

## HTTP API 레퍼런스

**접근 규칙**(어긋나면 403)

- `Host`는 `localhost`, `127.0.0.1`, `::1`만 받습니다
- **local**로 표시된 endpoint는 로컬 출처만 받습니다
- 쓰기 요청의 `Origin`은 loopback이어야 합니다. `/v1/send`는 `Content-Type: application/json`만 받으며 아니면 415입니다

**LAN access**

- LAN 빌드에서만 제공합니다: `make app ENABLE_LAN=1`, `make dev`, 파일 이름이 `-lan`으로 끝나는 release
- `lan_access_enabled`를 켜면 모든 사설 또는 IPv4 link-local 인터페이스 주소의 `17989`에서도 수신하고 해당 subnet의 IP를 받습니다
- 같은 네트워크의 기기가 비밀번호 없이 **local** endpoint를 포함한 API를 쓸 수 있으므로 잠시만 켜십시오. `lan_allowlist`로 출처를 제한하십시오
- LAN에서 `password`가 필요한 호출을 승인할 때는 매번 비밀번호를 입력해야 하며, 연속 3회 틀리면 15분간 잠깁니다. `sudo`에 비밀번호가 필요 없거나 daemon이 root로 실행 중이면 거부합니다

**Agent 실행**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `POST` | `/v1/send` | Agent 실행. 필드는 아래 표 참조 |
| `GET` | `/v1/info/version` | `{version, dev}` |
| `GET` | `/v1/i18n` | Web UI 사전 `{lang, dict}`. `reply_lang`이 `auto`이면 `?lang=` 사용 |
| `GET` | `/v1/log` | SSE. 기본은 daemon log(loopback에만 제공). `?sessions=a,b`는 세션 이벤트 추가, `replay=0`은 재생 생략, `daemon=0`은 daemon log 제외. 원격에서는 `sessions` 필수 |
| `GET` | `/v1/voice/live` | **local** — Gemini Live 음성 WebSocket. `GEMINI_API_KEY`가 없으면 4401로 닫힘 |
| `GET` | `/v1/mcp/tools` | 연결된 MCP server의 도구 |

`/v1/send` 필드:

| 필드 | 설명 |
| --- | --- |
| `content` | 필수. 비어 있으면 400 |
| `stream` | `true`면 SSE 반환 |
| `session_id`, `persist` | `session_id`가 없으면 `temp-` 세션 생성, `persist:true`면 `chat-`. 해당 세션이 실행 중이면 현재 작업에 합치고 `{session_id}` 반환 |
| `model`, `reasoning` | 이번 요청에만 적용. `model`이 `auto`이면 dispatcher에 맡기고, 없으면 세션 설정 사용 |
| `work_dir`, `skill`, `rule` | 작업 디렉터리, 실행할 skill, 추가 시스템 지시 |
| `task_hash` | 백그라운드 job이 남아 있는 pending 작업 이어 가기 |
| `exclude_tools` | 제외할 도구 |
| `enable_edit` | 지정하면 확인을 묻지 않음. `true`가 아니면 읽기 전용 |
| `enable_markdown` | `false`면 일반 텍스트 응답 요청(기본값 `true`) |
| `mode` | [권한 모드](#권한-모드): `0` safe(기본값), `1` auto, `2` trust. 다른 값은 400 |

- `enable_edit`이 있거나 웹 확인 listener가 없으면 확인을 묻지 않습니다. 항상 샌드박스 안에 머물고, `ask_user`, `store_secret`, 백그라운드 도구를 제공하지 않으며, 이전 경로 허가를 지웁니다. 막힌 호출은 허용 방법을 반환합니다
- `mode:2`는 모든 확인을 건너뛰고 샌드박스를 벗어날 수 있습니다. 샌드박스 안에서 네트워크를 쓸 수 있는 프로그램을 포함해 loopback에 접근할 수 있는 모든 프로그램이 보낼 수 있습니다

**모델**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/models` | 등록된 모델, `auto` 포함 |
| `POST` `DELETE` | `/v1/models` `/v1/models/*name` | **local** — `{prefix, models}`로 해당 prefix의 모델 전체를 교체하고 `{ok, added, removed}` 반환. `DELETE`는 모델 하나를 제거하며 이를 쓰던 세션은 `auto`로 변경 |
| `GET` `POST` | `/v1/model` | **local** — `dispatcher`, `summary`, `image`, `decision`, `stt`, `tts`. `GET`은 선택 가능한 값도 반환. `POST`는 부분 갱신이며 빈 문자열은 해제, 잘못된 값은 거부 |
| `GET` | `/v1/model/audio` | **local** — `stt_options`, `tts_options` |
| `GET` `POST` | `/v1/model/priority` | **local** — fallback 순서. `GET`은 `tiers`, `tier_options`도 반환하고, `POST` `{models}`는 나열한 모델을 맨 앞으로 이동 |
| `POST` | `/v1/model/tier` | **local** — `{model, tier}`. `""`는 해제 |

**세션**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/sessions` | 목록과 상태. `?filter=all\|active\|permanent\|temporary` |
| `GET` | `/v1/usage` | **local** — 전체 세션의 24h / 7d / 28d 사용량, `elapsed_ms`, `output_tps` 포함 |
| `POST` | `/v1/session` | **local** — `{prefix}`, 기본값 `cli-` |
| `GET` `POST` `DELETE` | `/v1/session/:id` | **local** — `self_id`, `name`, `role`, `model`, `reasoning` 등. `POST`는 부분 갱신이며 `self_id`가 중복되면 409. `GET`에는 `?chat=1`(action log)과 `?usage=1`을 붙일 수 있음. `DELETE`는 모든 데이터 제거 |
| `GET` | `/v1/session/:id/task` | 재개할 수 있는 pending. 실행 중인 것은 제외 |
| `GET` | `/v1/session/:id/task/:task_hash/questions` | pending의 질문 |
| `POST` | `/v1/session/:id/task/:task_hash/resume` | 답하고 재개 |
| `DELETE` | `/v1/session/:id/task/:task_hash` | pending 폐기 |
| `POST` | `/v1/session/:id/cancel/:task_hash` | 작업을 취소하고 pending 제거. 실행 중이 아니면 `cancelled:false, stale:true` 반환 |
| `POST` | `/v1/session/:id/confirm/:confirm_hash` | `{approve, remember?, allow_turn?, abort?, cancel?, reason?, password?}`. 비밀번호 오류 또는 잠금 중은 401, 이미 처리되었거나 만료되면 410 |
| `POST` | `/v1/session/:id/memory` | **local** — `action`: `summary`는 요약 다시 생성, `compact`는 오래된 메시지 버림, `reset`은 비움(`mode` 필수: `summary`는 요약 유지, `all`은 모두 삭제) |
| `POST` | `/v1/session/:id/followup` | **local** — 후속 제안과 제목 생성 `{title, suggests}` |
| `GET` | `/v1/session/:id/task/history` | **local** — 완료된 작업. `?keyword=`로 필터링 |
| `GET` | `/v1/session/:id/task/:task_hash/history` | **local** — 작업 하나의 action 기록 |

**채널**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/channel` | **local** — `telegram`, `discord` 상태와 `admin` 설정 |
| `POST` | `/v1/channel/telegram` `/v1/channel/discord` | **local** — `{action:"enable"\|"disable", token?}`. token을 미리 검증하지 않으며 daemon이 자동으로 재연결 |
| `GET` | `/v1/channel/:channel/chats` | **local** — 인증된 채팅 |
| `DELETE` | `/v1/channel/:channel/chat` | **local** — `{id}`. 인증 취소 |
| `POST` | `/v1/channel/admin` | **local** — `{value:"tg@<chatID>"\|"dc@<channelID>"\|""}`. 인증 코드를 전달할 대상이며 빈 문자열은 해제 |

**파일 및 자격 증명**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/file` | **local** — home 안의 파일 읽기. denied 경로와 민감 경로는 항상 403 |
| `GET` | `/v1/file/open` | **loopback 전용** — 기본 프로그램으로 `?path=` 열기. 민감 경로이거나 `reveal=true`이면 대신 상위 폴더 열기 |
| `GET` | `/v1/file/locate` | **local** — 파일 이름으로 검색(`name`, 선택 `dir=1`, `child`, `size`, `mtime`) |
| `GET` | `/v1/workdir` | **local** — `?path=`를 검증하고 절대 경로 반환 |
| `GET` | `/v1/workdir/list` | **local** — `?path=` 아래에서 선택할 수 있는 폴더 나열, `$HOME` 안으로 제한 |
| `DELETE` | `/v1/key` | **local** — `?key=` 삭제. 읽기 endpoint는 없음 |
| `GET` `POST` | `/v1/keys` | **local** — 이름 나열, 또는 `{key, value}`로 저장 |

**Provider**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/providers` | **local** — provider와 사용 가능한 작업 |
| `GET` | `/v1/providers/quota` | **local** — 남은 quota(`claude-code`, `agy`, `agy-claude`, `codex`, `grok`, `copilot`) 또는 잔액(`openrouter`, `deepseek`). 3분 캐시, `?refresh=1`로 다시 읽기 |
| `GET` | `/v1/model/quota?model=<name>` | **local** — 모델 하나의 최신 quota. 예: `61%/40%` 또는 `$12.34` |
| `POST` | `/v1/provider/:provider/key` | **local** — `{api_key}`. `cloudflare`는 `account_id`도 필요하고 `gateway_id`는 선택. `compat`은 `{name, url, api_key?}` |
| `GET` | `/v1/provider/:provider/oauth` | **local** — SSE 로그인: `url`, `user_code`, `device_url`을 보내고 `{done, ok, error?}`로 종료 |
| `POST` | `/v1/provider/:provider/oauth/code` | **local** — `{code}`. `grok` 전용이며 인증 코드나 callback URL을 붙여 넣음 |
| `DELETE` | `/v1/provider/:provider/oauth` | **local** — `codex`, `copilot`, `grok` 로그인 해제 |
| `GET` | `/v1/provider/:provider/models` | **local** — `{models, windows}`, `windows`는 context 크기. 15분 캐시 |
| `GET` | `/v1/provider/:provider/console` | **local** — console로 이동: `?page=key` 또는 `plan` |

**MCP**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` `POST` | `/v1/mcp` | **local** — server 나열 또는 추가 |
| `POST` | `/v1/mcp/remove` | **local** — server 제거 |
| `GET` | `/v1/mcp/status` | **local** — 연결 상태 |
| `POST` | `/v1/mcp/reconnect` | **local** — 모두 재연결하고 도구를 다시 등록 |
| `GET` | `/v1/mcp/oauth?name=X` | **local** — SSE 로그인, 10분 timeout, 연결이 끊기면 중단 |
| `POST` | `/v1/mcp/oauth/callback` | **local** — `{name, url}`. 브라우저가 `localhost:17988`에 연결할 수 없을 때 redirect URL을 붙여 넣음 |
| `POST` | `/v1/mcp/oauth/client` | **local** — `{name, client_id, client_secret?, redirect_uri?}`. 동적 등록을 거부하는 server용. `redirect_uri` 기본값은 `http://localhost:17988/callback` |
| `DELETE` | `/v1/mcp/oauth` | **local** — `{name}`. token과 client 삭제 |
| `GET` | `/v1/mcp/connectors` | **local** — 프리셋 connector와 추가, 로그인 상태 |
| `POST` | `/v1/mcp/connector` | **local** — `{name, client_secret?}`. `needs_secret`이 true일 때만 secret 필요 |
| `POST` | `/v1/mcp/connector/remove` | **local** — `{name}`. 제거하고 자격 증명 삭제 |

**규칙, 도구 및 skill**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/roles` | **local** — role 나열 |
| `GET` | `/v1/role/*name` | **local** — role 읽기 |
| `POST` `PATCH` `DELETE` | `/v1/role` | **local** — 생성, 갱신(`rename` 가능), 삭제 |
| `GET` | `/v1/tools` | **local** — script 도구와 `allowed`, `always_allow` 상태 |
| `GET` | `/v1/tool/*name` | **local** — 도구 하나와 파일 내용. symlink, 제한된 경로, UTF-8이 아닌 파일, 1 MiB를 넘는 파일은 건너뜀 |
| `POST` | `/v1/tool/allow` | **local** — `{name}`. 확인 생략 전환. `always_allow`가 설정되어 있으면 409 |
| `POST` | `/v1/tool/:tool_name` | **loopback 전용** — agent를 거치지 않고 JSON 인자로 도구 하나를 직접 실행해 `{result}` 반환. 확인이 필요한 호출(`sudo`, `sandbox: false`, `$HOME` 밖과 민감 경로)은 403 |
| `GET` | `/v1/skills` | **local** — skill 나열 |
| `GET` | `/v1/skill/*name` | **local** — skill 읽기 |
| `DELETE` | `/v1/skill` | **local** — skill 제거 |
| `GET` | `/v1/hooks` | **local** — 여덟 가지 state와 파일. `primary`는 실제로 실행되는 파일 |
| `GET` | `/v1/hook/*name` | **local** — state 하나의 내용. 없는 파일에는 예시가 들어 있음 |
| `PUT` | `/v1/hook` | **local** — `{name, ext, content}` |
| `DELETE` | `/v1/hook` | **local** — `{name, ext}`. `hooks/.Trash`로 이동 |

**자동화**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/schedule` | **local** — 반복 및 일회성 스케줄. `?type=`으로 필터링 |
| `GET` | `/v1/schedule/*skill` | **local** — `name`, `body`, `files` |
| `POST` `PATCH` | `/v1/schedule` | **local** — 생성 또는 갱신. 같은 이름이 있으면 409, 갱신 대상이 없으면 404. type을 바꾸면 다른 쪽 스케줄 삭제 |
| `DELETE` | `/v1/schedule` | **local** — `{skill, type?}`. 다른 바인딩이 없으면 skill을 .Trash로 이동 |
| `POST` | `/v1/schedule/run` | **local** — `{session_id, skill}`. 즉시 실행하고 202 반환 |

생성과 갱신의 body: `{type, name, content, expressions[], session_id?}`. `name`은 `[A-Za-z0-9_-]{1,64}`와 일치해야 합니다. `expressions`는 `type=cron`이면 cron 문자열, `type=task`이면 미래 시각입니다.

**Allowlist**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` `POST` | `/v1/allowlist` | **local** — `GET`은 `skill`과 `tool` 목록을 반환하며 `?prefix=`로 도구를 필터링. `POST`는 `{skill: {name}}`, `{schedule: {name}}`으로 신뢰를 전환하거나 `{tool: {prefix, entries}}`로 해당 접두사의 항목을 교체 |

**설정**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` `POST` | `/v1/config/startup` | **local** — `{enable}`. 로그인 시 시작하며 다음 로그인부터 적용. `enabled`는 설정값, `installed`는 unit 파일 존재 여부 |
| `GET` `POST` | `/v1/config/system` | **local** — `{reply_lang}`과 언어 선택지 |
| `GET` | `/v1/config/reply_lang` | **local** — `{reply_lang, name, directive}`, prompt용 |
| `GET` `POST` | `/v1/config/output_dir` | **local** — `{output_dir}`. `resolved`는 실제 폴더 |
| `GET` `POST` | `/v1/config/official_guide` | **local** — `{enable}`. 공식 모델 가이드 |
| `GET` `POST` | `/v1/config/skill_source` | **local** — `{disabled:[...]}`. 외부 skill 출처 비활성화 |
| `GET` `POST` | `/v1/config/security` | **local** — `command_network`, `hook_network`, `lan_access`, `lan_allowlist`. LAN 빌드가 아닌데 LAN을 설정하면 403 |
| `GET` `POST` | `/v1/config/computer_use` | **local** — `{enable}`. 백그라운드에서 설치하며 `GET`으로 진행 상황 조회. 지원하지 않으면 400, 다른 전환이 진행 중이면 409 |
| `GET` `POST` | `/v1/config/ghidra` | **local** — 위와 같음. Linux에서 Homebrew 설치에 권한이 필요하면 `password`도 전달해야 하며 없으면 401 |
| `GET` | `/v1/system/update` | **local** — `{version, latest, update_available}`. release를 가져올 수 없으면 502 |
| `POST` | `/v1/cmd/update` | **local** — 터미널을 열어 `agen update` 실행. 열 수 없으면 501 |

**점검**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/torii/error` | **local** — 도구 오류 메모리. `keyword`로 검색, `tool`, `limit`으로 필터링 |
| `PATCH` | `/v1/torii/error` | **local** — `{id, action}` |
| `GET` | `/v1/daemon` | **local** — 최근 28일의 `daemon.log`. `from` / `to`(`yyyy-MM-dd-HH-mm`)와 `keyword`로 필터링 |

## 도구 레퍼런스

관련 동작은 `mode` 매개변수로 구분합니다. †가 붙은 도구는 `⏸ safe`에서 확인이 필요합니다.

| 그룹 | 도구 | 용도 |
| --- | --- | --- |
| 도구 시스템 | `find_tools` | 도구를 검색하고 schema를 가져옴(`mode=search\|list`) |
| | `run_tool` | 목록에 있는 도구 실행. `claude-code`와 `agy`에는 제공하지 않음 |
| | `write_tool` † | script 도구 생성, 수정, 제거(`mode=write\|patch\|remove`) |
| | `test_script` | 샌드박스에서 JSON stdin으로 `.py` 또는 `.js` 실행, 상한 5분 |
| Skill | `run_skill` | skill 로드 |
| | `write_skill` † | skill 생성, 수정, 제거, 복사(`mode=write\|patch\|remove\|copy`). 신뢰된 skill을 고치면 trust 해제 |
| Hook | `write_hook` † | hook 생성, 수정, 제거. 기본값은 Python |
| MCP | `write_mcp` † | server 추가, 수정, 제거, 재연결(`mode=add\|patch\|remove\|reconnect`) |
| 스케줄 | `find_schedules` | 이 세션의 스케줄 나열(`target=task\|cron\|all`) |
| | `write_schedule` † | 스케줄 바인딩, 시간 변경, 취소(`mode=write\|patch\|remove`) |
| 파일 | `find_files` | 디렉터리 목록, glob, 내용 검색(`mode=list\|glob\|search`). search는 페이지당 256개, `output=files\|content`, `context_lines`와 `multiline` 사용 가능, 민감 파일은 건너뜀 |
| | `read_files` | 텍스트, PDF, DOCX, PPTX, CSV / TSV, 이미지, 오디오 / 비디오(대본). 기본 2048줄, `lines`는 지정한 줄의 앞뒤를 읽고 `full: true`는 필터링하지 않음 |
| | `write_file` | 쓰기, 수정, 제거(`mode=write\|patch\|remove`). 제거는 항상 확인하며 복원 가능 |
| | `restore_file` | 버전 보기 또는 복원(`mode=list\|read\|restore`). `version` 또는 `task_id` 기준. 복원은 항상 확인 |
| | `write_result` | 긴 결과물을 `report-<시각>.md` 또는 `.html`로 출력 폴더에 저장. HTML은 먼저 script와 템플릿 검사 |
| 실행 환경 | `run_command` | 샌드박스에서 명령 실행, 아래 참조 |
| | `open_file` | 파일, URL, 시스템 설정 열기. URL은 항상 확인하며 `http`, `https`, `mailto`, `x-apple.systempreferences`, `ms-settings`만 허용 |
| | `download_file` | URL을 `output_file`로 다운로드. `timeout` 기본값 120초, 상한 600. `render=true`는 브라우저로 렌더링한 뒤 저장 |
| Agent 조율 | `invoke_subagent` | 별도 세션에 위임(`mode=invoke\|list`). 파일을 쓰거나 지속적인 부작용을 낼 수 없음. `background` 사용 가능 |
| | `write_todo` | 실시간 작업 목록 |
| | `ask_user` | 질문. TUI에서는 실행이 끊기지 않고 다른 채널에서는 pending으로 저장 |
| 네트워크 | `search_web` | DuckDuckGo와 Google News |
| | `fetch_page` | Chrome 로그인이 적용된 브라우저로 페이지 가져오기(markdown / html / json). 30분 캐시, `force`로 다시 가져오기. 실패한 URL은 잠시 건너뜀 |
| | `http_request` | multipart를 포함한 원시 HTTP. loopback과 사설 주소를 거부하며 `net_white_list`는 예외 |
| | `read_public_apis` | 키가 필요 없는 공개 API 목록 |
| | `read_html_templates` | HTML 예시 모음(`mode=list\|read`) |
| 상태 | `read_history` | 실행 기록과 대화(`target=chat`), 또는 도구 실패와 해결법(`target=error`) |
| | `store_error` | 실패와 해결법 저장 |
| | `read_guides` | `topics`에 따라 규칙 가져오기 |
| 기본 지원 | `calculate` | 숫자 계산. 단위, 변수, 날짜는 지원하지 않으며 `^`는 거듭제곱 |
| | `store_secret` | 입력을 가리고 keychain에 저장 |
| 조건부 등록 | `generate_image` | 이미지 생성. `reference`는 png, jpg, webp 지원. 이미지 모델 설정 필요 |
| | `generate_audio` | 텍스트를 음성으로 변환. TTS 모델 설정 필요 |
| | `find_chatbots`, `send_to_chatbot` | 채널 간 전송. Telegram 또는 Discord 활성화 필요 |

**로드 방식**: 전체 schema는 `find_tools`, `run_tool`, `run_command`, `read_guides`, `write_todo`, `ask_user`, `read_files`, `write_file`만 미리 로드합니다. 나머지는 `find_tools`로 가져온 뒤 `run_tool(name, args)`로 호출합니다. `claude-code`와 `agy`는 schema를 얻은 뒤 이름으로 직접 호출합니다. MCP와 script 도구는 `system_default` 도구보다 우선합니다.

**`run_command`**

- **읽기 전용 allowlist**: `configs/jsons/read_only_command.json`의 523개 항목과 일치하면 확인 없이 병렬로 실행할 수 있습니다. `sh -c`는 내부 명령이 모두 일치하고 변수 대입이 없어야 합니다. 인자가 민감 경로에 닿으면 적용하지 않습니다
- **네트워크**: 기본적으로 차단되며 필요하면 `network: true`를 지정합니다
- **쓰기**: `$HOME`에만 쓸 수 있고 그 밖은 `write_paths`로 선언합니다
- **권한 상승**: `['sudo', '<binary>', ...]`는 root로 실행합니다. `sandbox: false`는 사용자 권한으로 샌드박스 밖에서 실행합니다(Homebrew에 필요)
- **대체**: `rm`은 휴지통으로 옮깁니다(`sudo rm`은 바로 삭제). macOS의 `open`은 `open_file`로 처리합니다
- **실패**: 반환 내용에 사용할 수 있는 재시도 방법이 붙습니다

**`write_file`의 patch**

- `patch_contents`는 여러 개의 `{old_string, new_string}`이며 `replace_all`을 붙일 수 있습니다. 삽입할 때는 `new_string`에 `old_string`을 반복합니다
- 모두 쓰기 전 내용과 대조하므로 순서는 결과에 영향을 주지 않습니다. 둥근따옴표와 곧은따옴표는 같게 취급합니다
- 찾지 못하거나, 여러 곳과 일치하거나, 서로 겹치거나, 파일이 비게 되면 전체를 거부합니다
- 덮어쓰거나 수정하려면 같은 실행에서 먼저 읽어야 하고 그 후 파일이 바뀌지 않아야 합니다

**오류와 반복**

- 실패 결과에는 다음 단계를 알리는 `next:`가 붙습니다. 예: `store_secret`, `write_tool(mode=patch)`, `store_error`
- 같거나 비슷한 호출은 충돌 오류를 반환하며 5회 후 중단합니다

### 백그라운드 작업

`invoke_subagent`와 `run_command`의 `background: true`는 TUI 요청에만 제공되며, 확인을 묻지 않는 API 실행과 `agen -p`에서는 쓸 수 없습니다. 같은 턴에 시작한 leg는 한 그룹이며 `objective`(달성할 목표)와 `next`(보고서를 받은 뒤 할 일)를 공유합니다. 시작한 작업은 기다리지 않습니다.

| 시작한 작업 | 보고 방식 |
| --- | --- |
| 아직 실행 중 | 다음 턴에 추가 |
| 일시 정지 또는 `ask_user` 대기 중 | 재개할 때 포함 |
| 종료됨 | 그룹 전체가 완료된 뒤 `objective`, `next`, 모든 보고서로 새 실행 시작 |

- 명령 실행 중 출력이 오류 키워드(`keywords`)와 일치해도 보고합니다. `timeout_min`으로 일찍 멈출 수 있습니다
- 시작한 작업을 취소하거나 일시 정지하면 leg도 멈춥니다. leg 하나는 `esc` 메뉴에서 취소합니다
- 세션마다 동시에 최대 `MAX_BACKGROUND_TASKS`개(CPU 코어 수의 절반, 최소 3)를 실행합니다

## 아키텍처

[아키텍처](./architecture.ko.md) 또는 영어판 [Architecture](./architecture.md)를 참조하십시오.

## 개발 보조 스킬

LLM으로 동작하며 이 프로젝트의 개발과 유지보수에 씁니다.

### 문서 생성

| 스킬 | 용도 |
| :-- | :-- |
| [skill-commit-generate](https://github.com/agenvoy/skill-commit-generate) | 커밋 메시지 |
| [skill-version-generate](https://github.com/agenvoy/skill-version-generate) | 태그와 변경 이력 |
| [skill-readme-generate](https://github.com/agenvoy/skill-readme-generate) | README |
| [skill-wiki-generate](https://github.com/agenvoy/skill-wiki-generate) | 문서 사이트 |
| [skill-seo-optimize](https://github.com/agenvoy/skill-seo-optimize) | 키워드 분석과 SEO |

### 프로젝트 최적화

| 스킬 | 용도 |
| :-- | :-- |
| [skill-log-optimize](https://github.com/agenvoy/skill-log-optimize) | 로그와 오류 메시지 형식 |
| [skill-extract-official-guide](https://github.com/agenvoy/skill-extract-official-guide) | 공식 모델 가이드 추출 |
| [skill-prompt-optimize](https://github.com/agenvoy/skill-prompt-optimize) | System prompt, tool 및 skill description |

### 테스트 및 검토

| 스킬 | 용도 |
| :-- | :-- |
| [skill-go-vuln-scan](https://github.com/agenvoy/skill-go-vuln-scan) | 취약점 분석 |
| [skill-go-test-generate](https://github.com/agenvoy/skill-go-test-generate) | Go 테스트 생성 |

## 라이선스

이중 라이선스입니다. 오픈 소스 사용에는 [AGPL-3.0](../LICENSE)이 적용되며, 소스를 공개할 수 없으면 상용 라이선스를 문의할 수 있습니다. [COMMERCIAL.md](../COMMERCIAL.md)를 참조하십시오.

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
