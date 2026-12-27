# Agenvoy 설정 가이드: Ollama 연결, 작업 예약 및 MCP 서버 설정

최종 업데이트: 2026-12-28

> [README](./README.ko.md)로 돌아가기

## 사전 요구 사항

- Go 1.26.12 이상
- macOS 또는 Linux. Windows에서는 [PowerShell 설치 스크립트](#windows-wsl-사용)가 WSL을 설정하고 그 안에서 Agenvoy를 실행합니다. Android에서는 내장 Terminal(Android 15 QPR2 / 16 이상) 또는 Termux에서 `proot-distro`로 설치한 Ubuntu 안에서 Agenvoy를 실행합니다
- 최소 한 개 이상의 모델 공급자 자격 증명이 설정되어 있어야 합니다. Telegram과 Discord는 각각의 bot token이 필요합니다. 음성-텍스트 변환, 텍스트-음성 변환, 이미지 생성은 각각 선택한 모델 / provider와 그 자격 증명이 필요합니다.

## 설치

### 공식 설치 프로그램

```bash
curl -fsSL https://agenvoy.com/scripts/install.sh | bash
agen
```

### Windows (WSL 사용)

PowerShell을 열고(관리자 권한이 아닌 일반 창) 다음을 실행합니다.

```powershell
irm https://agenvoy.com/scripts/install.ps1 | iex
```

스크립트는 WSL이 꺼져 있으면 켜고, Ubuntu를 설치한 뒤 그 안에서 [공식 설치 프로그램](#공식-설치-프로그램)을 실행합니다. Windows를 재시작해야 하면 다시 로그인한 후 설치가 이어집니다. 이후 Windows에 로그인할 때마다 Agenvoy가 백그라운드에서 시작되며, 바탕 화면의 **Agenvoy CLI** 바로 가기로 터미널 화면을 열 수 있습니다.

### Android

내장 Terminal 앱이 있는 Android 15 QPR2 / Android 16 이상(Pixel, Galaxy Z Flip 7, ...)에서는 **개발자 옵션 → Linux 개발 환경**을 활성화하고 Terminal을 열어 `curl`을 설치한 다음 [공식 설치 프로그램](#공식-설치-프로그램)을 실행합니다.

```bash
sudo apt update && sudo apt install -y curl
```

그 밖의 기기에서는 Termux를 사용합니다. Termux는 Linux 바이너리를 직접 실행할 수 없습니다. Termux에서 `proot-distro`로 Ubuntu를 설치하고 로그인합니다.

```bash
pkg install proot-distro
proot-distro install ubuntu
proot-distro login ubuntu
```

Ubuntu 안에서 `curl`을 설치한 다음 [공식 설치 프로그램](#공식-설치-프로그램)을 실행합니다.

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

소스에서 빌드하려면 C 툴체인이 필요합니다. `mattn/go-sqlite3`(FTS5)에는 pure-Go 경로가 없으므로 `CGO_ENABLED=1`이 필요합니다.

### Makefile 사용

```bash
make app
```

`make app`은 실행 중인 daemon을 중지하고 바이너리를 `~/.local/bin/agen`에 설치한 뒤(`sudo`가 필요 없습니다) daemon을 시작하고 TUI를 엽니다. 또한 번들 skill을 갱신하여 `~/.config/agenvoy/skills/.system`을 `extensions/skills`의 내용으로 교체합니다. Script tool은 `~/.config/agenvoy/tools`에서만 로드되고 작업 디렉터리에서는 절대 로드되지 않습니다. 사용자 도구는 `script/`, 내장 도구는 `.system/`에 있으며 이름이 같으면 내장 도구가 우선합니다. 내장 script tool은 `ghidra_analyze` 하나뿐이며, 바이너리에 포함되어 있다가 [App decompiler](#mcp-클라이언트-설정)가 켜져 있을 때만 그곳에 기록됩니다.

| 타깃 | 동작 |
| --- | --- |
| `make app` | daemon 중지 → 빌드(`HEAD`가 정확히 하나의 tag 위에 있으면 그 tag, 아니면 `(dev)`가 버전) → `~/.local/bin/agen`에 설치하고 번들 skill 갱신 → daemon과 TUI 실행 |
| `make app ENABLE_LAN=1` | `make app`과 동일하되 LAN 접근을 포함해 컴파일(build tag `lan`). 기본 빌드는 API를 LAN에 열 수 없음 |
| `make dev` | `make app`과 동일하되 `page/`를 디스크에서 제공(`AGENVOY_PAGE_DIR`)하므로 프런트엔드 수정 시 재빌드 불필요. LAN 접근도 포함해 컴파일 |
| `make stop` | daemon 중지 |
| `make update` | 바이너리에 내장된 업데이트 스크립트 실행 |
| `make test` | `go test -v -count=1 ./...` |

### 설치 없이 실행

```bash
go run ./cmd/app/
```

## 설정

Agenvoy는 런타임 데이터를 `~/.config/agenvoy/`에 저장하고 자격 증명은 운영체제 keychain에 보관합니다. API key나 token을 프로젝트 파일이나 Git에 넣지 마십시오.

### 공통 자격 증명

| Keychain 항목 | 사용처 |
| --- | --- |
| `OPENAI_API_KEY` | OpenAI 및 OpenAI 오디오 모델 |
| `CLAUDE_API_KEY`, `XAI_API_KEY`, `DEEPSEEK_API_KEY`, `MISTRAL_API_KEY`, `NVIDIA_API_KEY` | 대응하는 모델 공급자(`xai`는 `GROK_API_KEY`로 저장된 key도 계속 읽음) |
| `OPENROUTER_API_KEY` | OpenRouter 모델 및 OpenRouter 오디오 모델 |
| `TYPESAFE_API_KEY` | TypeSafe decision 모델. [TypeSafe Console](https://console.typesafe.ai/keys)에서 생성 |
| `CLOUDFLARE_API_KEY`, `CLOUDFLARE_ACCOUNT_ID` | Cloudflare(둘 다 필수, `CLOUDFLARE_GATEWAY_ID`는 선택) |
| `TELEGRAM_TOKEN`, `DISCORD_TOKEN` | 챗봇 연동 |
| `GEMINI_API_KEY` | Gemini 모델 공급자, Gemini 오디오 모델 및 음성 기능 |
| `OLLAMA-CLOUD_API_KEY` | Ollama Cloud(하이픈도 이름의 일부) |
| `COMPAT_<NAME>_API_KEY` | `<NAME>`이라는 이름의 로컬 / 사용자 지정 OpenAI 호환 endpoint용 선택 key |

`copilot`, `codex`, `grok`은 API key를 받지 않으며 `/model add`에서 시작하는 OAuth 로그인으로 인증합니다. 로그인 팝업은 10분 제한을 카운트다운하며, `Esc`를 누르면 로그인을 취소하고 팝업을 닫습니다. 브라우저는 GUI가 있을 때만 자동으로 열리므로(SSH에서는 열리지 않고, Linux에서는 `DISPLAY`/`WAYLAND_DISPLAY`가 있거나 WSL에서 opener가 있을 때만 열림) headless 머신에서는 링크를 다른 기기로 복사합니다. `codex`는 브라우저 로그인과 device-code 로그인을 동시에 실행해 device URL과 user code를 표시하고, `grok`은 xAI가 보여 주는 code 또는 callback URL을 같은 팝업에 다시 입력받습니다. `claude-code`와 `agy`(Antigravity)는 대신 로컬 `claude` 및 `agy` CLI를 사용하므로 마찬가지로 API key가 필요 없습니다. 각각은 해당 CLI가 `PATH`에 있을 때만 `/model add`, 모델 목록, Web UI에 표시됩니다.

v1.6.0부터 xAI provider 접두사는 go-llm-router v1.0.0을 따릅니다. API key provider는 `xai`(이전 `grok`)이고 Grok Build OAuth provider는 `grok`(이전 `grok-oauth`)입니다. `config.json`의 기존 모델 이름은 변환되지 않습니다. router는 접두사만으로 provider를 고르므로 먼저 `grok@`을 `xai@`로 바꾼 다음 `grok-oauth@`을 `grok@`으로 바꾸십시오.

자격 증명은 운영체제 keychain(service `agenvoy`), Linux의 `~/.config/agenvoy/.secrets`(`secret-tool`을 사용할 수 없을 때의 fallback, mode 0600), 같은 이름의 환경 변수 순서로 읽으며, 처음 발견된 값이 사용됩니다.

**Config › Model**에서 각 API key provider 카드는 key 페이지(`Create one in the <provider> Console.`)로, 각 OAuth 카드는 구독 페이지(`Subscribe on the <provider> Plans page.`)로 연결됩니다. Provider 모델 목록과 이미지, STT, TTS 모델 목록은 ToriiDB에 15분 동안 캐시됩니다. Provider의 캐시된 목록은 해당 key를 저장하거나 OAuth 로그인이 완료 또는 해제되면 지워집니다.

### 오디오 및 이미지 모델 라우팅

음성-텍스트 변환(STT), 텍스트-음성 변환(TTS), 이미지 생성 모델은 세션, dispatcher, summary 모델과 별도로 설정합니다. TUI에서는 `/model stt`, `/model tts`, `/model image`를 사용하며, 맨 위에 있는 `disable`을 선택하면 해당 기능이 꺼집니다. TUI는 설정된 OpenAI, Gemini, OpenRouter provider에서 사용 가능한 STT / TTS 모델을 병렬로 가져오는 동안 `loading...`을 출력합니다. 이미지 생성은 OpenAI, Codex, Grok, Grok OAuth, Gemini, OpenRouter를 지원하며, 그중 자격 증명이 있는 것이 없으면 `no provider with credentials`를 표시합니다.

**v0.34.4**부터 Telegram과 Discord는 음성 입력 후 음성 출력을 자동으로 돌려주는 기본 흐름만 일시 중지합니다. 로컬 `generate_audio` 도구와 오디오 모델 설정은 계속 사용할 수 있으므로, 오디오를 생성하고 그 결과 파일을 어느 채널로든 보낼 수 있습니다.

### 챗봇 연동

Agenvoy는 현재 Telegram과 Discord를 지원합니다. 두 연동 모두 로컬 daemon에서 나가는 outbound 연결을 사용하므로 호스트가 inbound 포트나 공개 endpoint를 노출할 필요가 없습니다. 설정에는 해당 bot token만 필요합니다. 새 채팅은 이후 인증 코드(5분간 유효)를 통과해야 하며, 이 코드는 daemon이 로그에 기록하고 TUI가 표시하며, `admin` 채팅이 설정되어 있으면 그 채팅도 받습니다. 그 밖의 챗봇 플랫폼은 의미 있는 보안 개선을 제공하지 않는 한 범위에 포함하지 않습니다.

채팅에서 작업이 실행 중일 때 새 메시지(그룹에서는 bot을 멘션한 메시지)는 다른 작업을 시작하지 않고 그 작업에 steering으로 추가됩니다. `/new`로 시작하는 메시지(Telegram은 `/new@<bot>`도 허용)는 첨부 파일을 포함한 나머지 메시지로 별도의 작업을 시작합니다. 실행 중인 작업이 없으면 기존처럼 모든 메시지가 작업을 시작합니다. Telegram은 시작 시 등록되는 bot 명령 메뉴에 `/new`를 표시합니다.

### 런타임 설정

`~/.config/agenvoy/config.json`에는 사용자 설정과 런타임 한도가 들어 있습니다. `limits`는 상한을 올리기만 할 수 있습니다. 각 값은 설정한 값과 내장 기본값 중 큰 값이므로 기본값보다 낮은 설정은 무시됩니다. 누락된 필드는 기본값을 사용하며 `config.json`에 다시 기록되지 않습니다.

| 설정 | 기본값 | 설명 |
| --- | --: | --- |
| `limits.max_tool_iterations` | `256` | 실행당 최대 도구 반복 횟수 |
| `limits.agent_send_timeout_seconds` | `600` | 모델 요청 timeout |
| `limits.max_history_messages` | `16` | 유지하는 최근 기록 메시지 수 |
| `limits.max_history_bytes` | `4194304` | 기록 크기 상한 |
| `reply_lang` | `"auto"` | 응답 언어. `auto`는 사용자 메시지에 맞춤. 그 밖의 값은 기본 언어이며 사용자가 쓰는 언어로 바뀌지 않음. 다른 언어를 요청하는 요청이나 skill은 해당 출력에 한해 그 언어로 받음 |
| `output_dir` | `""` | 요청에 위치가 지정되지 않았을 때 사용자용 파일이 저장되는 곳: `write_result` 출력과, agent가 기본적으로 그곳에 두도록 지시받은 문서, export, 이미지. 비어 있으면 `~/Downloads`, 그 폴더가 없으면 `~/.config/agenvoy/download` |
| `model_tag` | `{}` | 모델별 tier, `{"<model>": "S"\|"A"\|"B"\|"C"\|"pass"}`. [모델 티어](#모델-티어) 참조 |
| `net_white_list` | `[]` | loopback 또는 사설 주소로 해석되더라도 `http_request`가 접근할 수 있는 호스트 |
| `readable_path` | `[]` | `read_files`와 `find_files`가 프롬프트 없이 읽는 `$HOME` 밖의 절대 경로. 내장 시스템 및 패키지 위치(`/usr`, `/bin`, `/etc`, `/opt`, `/Library`, `/Applications` 등)에 추가됨. 항목은 절대 경로이거나 `~/`로 시작해야 함. 거부 경로와 민감 경로는 계속 차단 |
| `decision_model` | `""` | dispatch, watch 검사, 콘텐츠 필터링용 decision 모델. `typesafe@<model>` 또는 `openrouter@<model>` 형식. 비우거나 `off`면 꺼짐. [Decision 모델](#decision-모델) 참조 |
| `read_only_command` | `[]` | 내장 읽기 전용 allowlist에 추가하는 명령. `bin`, `bin subcommand`, `bin subcommand subcommand`로 매칭(긴 것 우선). `run_command`가 확인 없이 실행 |
| `command_network_disabled` | `false` | `true`면 `run_command`(foreground 또는 `background: true`)의 `network: true`를 확인 전에 거부하고, 모델에게 `network: false`로만 재시도하라고 알림. sandbox 안의 `network: false` 호출이 실패하거나 출력이 네트워크 오류로 보이면(`configs/jsons/network_error.json`), 네트워크가 원인이라면 `network: true`는 거부되며 사용자가 Command network를 켜야 한다고 모델에게 전달. `/config` → **Command network** |
| `hook_network_disabled` | `false` | `true`면 네트워크를 거부한 상태로 hook 실행. 네트워크 오류로 실패한 hook은 `/config` → **Hook network**를 안내 |
| `lan_access_enabled` | `false` | `true`면 모든 사설 또는 IPv4 link-local 인터페이스 주소의 `17989` 포트에서도 API를 제공. LAN 빌드 바이너리만 읽음. [HTTP API 레퍼런스](#http-api-레퍼런스) 참조. `/config` → **LAN access** |
| `lan_allowlist` | `[]` | 이 컴퓨터 외에 LAN으로 연결할 수 있는 IP 또는 CIDR 대역(예: `192.168.1.20`, `192.168.2.0/24`). 비워 두면 네트워크의 모든 기기를 허용. 잘못된 항목은 경고와 함께 건너뛰며 제한은 그대로 유지. `/config` → **LAN allowlist**(LAN access가 켜져 있을 때만 표시) |
| `ghidra_enabled` | `false` | `true`면 내장 `script_ghidra_analyze` 도구를 유지. `/config` → **App decompiler**로 설정하며, 켤 때 Ghidra도 설치 |

`reply_lang`은 `auto`, `configs/jsons/reply_lang.json`에 나열된 코드(`en`, `zh-TW`, `zh-HK`, `zh-CN`, `ja`, `ko`, `es`, `fr`, `de`, `pt`, `it`, `ru`, `vi`, `th`, `id`, `ar`), 또는 그 밖의 임의 언어 이름을 받으며, 언어 이름은 적힌 그대로 모델에 전달됩니다. `zh-TW`와 `zh-HK`는 별개입니다. 대만과 홍콩의 번체 중국어는 어휘와 표현이 다릅니다. 이 설정은 agent system prompt, 생성되는 follow-up 제안, 세션 요약에 적용됩니다. Web UI 언어도 이 설정으로 정해집니다(`GET /v1/i18n` 참조). **Config › System**에서 설정하면 실행 중인 daemon에 즉시 적용됩니다. daemon은 `config.json`도 감시하므로 직접 수정한 내용도 저장하는 즉시 적용됩니다.

`output_dir`은 저장할 때 `~`를 확장하고 디렉터리를 생성합니다. 생성할 수 없는 경로는 거부되며, 나중에 사용할 수 없게 된 경로는 기본값으로 fallback합니다. **Config › System**은 이 값을 실행 중인 daemon에 즉시 적용합니다. 같은 탭에는 실행 중인 버전과 최신 release가 나란히 표시되며, 둘이 다를 때만 `agen update`를 실행하는 터미널을 여는 **update** 버튼이 표시됩니다. License 카드는 GitHub의 해당 소스로 연결됩니다. TUI의 `/config`(응답 언어, 출력 디렉터리, 네트워크 및 LAN 스위치)는 직접 수정할 때와 같은 방식으로 `config.json`에 기록합니다. 같은 탭의 **Security** 섹션에서는 Command network, Hook network, LAN access를 전환하고 LAN 허용 목록을 편집합니다(`/v1/config/security`). **서드파티 확장** 섹션에는 Computer use(`/v1/config/computer_use`)와 App decompiler(`/v1/config/ghidra`)가 있으며 설치 진행 상황을 실시간으로 표시합니다. LAN 설정은 LAN 빌드에서만, Computer use는 WSL이 아닌 macOS와 Linux에서만, App decompiler는 macOS와 Linux에서 표시됩니다.

`config.json`을 파싱할 수 없어도 내장 경로 규칙(거부 경로, 읽기 전용 `~/.config/agenvoy`)은 계속 적용됩니다. 이때 TUI는 초기화할지 묻습니다. `y`를 입력하면 파일 이름을 `config.json.corrupt`로 바꾸고 새 초기 config를 작성하며, 그 밖의 응답은 종료합니다. `agen -p`는 대신 오류와 함께 종료합니다. 문자열 배열이 아닌 `denied_path` 값은 경고와 함께 무시되고 내장 목록이 유지됩니다.

패키지 기본값(현재 `config.json`에서 읽지 않음):

| 상수 | 기본값 | 설명 |
| --- | --: | --- |
| `MAX_SESSION_TASKS` | CPU 코어 수의 절반, 최소 `3` | 세션당 동시 작업 수. 초과 작업은 실패하지 않고 대기열에 들어감 |
| `MAX_CONCURRENT_SUBAGENTS` | CPU 코어 수의 절반, 최소 `3` | 동시에 실행되는 subagent leg 수(`MAX_CONCURRENT_TOOLS`로도 제한됨). 나머지는 대기열 |
| `MAX_SUBAGENT_TIMEOUT_MIN` | `30` | 분 단위 subagent timeout |
| `MAX_RESUME_WAIT_MIN` | `60` | pending resume이 응답을 기다리는 시간 |
| `MAX_CONCURRENT_TOOLS` | CPU 코어 수의 절반, 최소 `3` | 한 모델 턴 안의 동시 도구 호출 수. 나머지는 대기열 |

```json
{
  "limits": {
    "max_tool_iterations": 512,
    "agent_send_timeout_seconds": 900
  }
}
```

예시 값은 내장 기본값보다 높을 때만 적용됩니다.

### TUI 실행 모드

런타임에는 Ollama Cloud를 포함한 13개의 모델 공급자가 포함되어 있으며, `claude` / `agy` CLI가 `PATH`에 있으면 `claude-code`와 `agy`(Antigravity)가 추가되고, 로컬 또는 사용자 지정 OpenAI 호환 endpoint(Ollama, LM Studio, 자체 호스팅 gateway)를 위한 `compat` 항목도 있습니다.

`/model add`는 로컬 Ollama(`http://localhost:11434/v1`)와 llama.cpp(`http://localhost:8080/v1`)를 `GET /models`로 탐색합니다. 응답한 각 endpoint는 `/model add`의 **Custom** 탭 끝에 **Ollama Local** 또는 **Llama.cpp Local**로 추가되며(탐색 timeout 500ms), URL이나 key를 묻지 않고 바로 모델 선택으로 넘어갑니다. 이 두 endpoint는 내장되어 있으므로(`configs/jsons/local_compat.json`) 따로 기록되는 내용이 없습니다. 다른 포트나 호스트는 **Local/Custom**으로 추가하며, URL이 `config.json`의 `compats` 아래에 기록됩니다. 어느 경우든 모델 목록은 endpoint 자체의 `GET /models`에서 가져옵니다. Endpoint 모델은 endpoint 이름을 소문자로 바꾼 `<name>@<model>`(`ollama@gemma3:4b`)로 등록됩니다. 이전 `compat[NAME]@<model>` 형식도 계속 허용되며 `config.json`을 로드하거나 저장할 때마다 새 형식으로 재작성됩니다.

compat 채널은 요청 body와 `Authorization: Bearer <key>`만 전달하며 벤더별 header는 보내지 않으므로, header가 필요한 endpoint는 범위에 포함되지 않습니다. 포함 범위는 자체 모델을 제공하는 벤더, OpenAI 호환 NIM, Cloudflare입니다. opencode Go(`opencode.ai/zen/go/v1`)는 이 규칙에 따라 제외됩니다. [2026-09-03 공지](https://x.com/opencode/status/2095410501400289576) 이후 대화별 `x-opencode-session` header가 없는 요청을 거부하는데(`400 MissingSessionID`), Chat Completions는 stateless이므로 대화마다 private header를 추적하고 교체하는 것은 OpenAI 호환 동작이 아닙니다.

입력 영역이 비어 있을 때 `Shift+F`를 누르면 fast mode가 전환됩니다. 활성화되어 있는 동안 header에 `[fast]`가 표시됩니다. Fast mode는 프로세스 로컬이며 `config.json`에 저장되지 않습니다. `go-llm-router`를 통해 `core.ModeFast`를 전달하므로, 지원하는 provider backend는 더 빠른 service tier를 요청할 수 있습니다. Fast mode를 끄면 기본 모드를 그대로 사용할 수 있습니다.

### 에이전트 선택 및 확인 라우팅

요청이 `/<skill_name>`으로 시작하거나 Skill과 일치하면 dispatcher는 그 Skill의 설명을 선택 힌트로 받습니다. 예약된 Skill 실행은 subagent가 아닌 최상위 작업으로 직접 실행되며, `invoke_subagent` 레그를 디스패치할 수 있도록 이 힌트 없이 Skill 본문을 요청으로 전달합니다. 턴 도중 모델이 `run_skill`로 로드한 Skill은 모델을 다시 선택하지 않습니다. 따라서 모델 선택은 사용자 텍스트에만 의존하지 않고 현재 활성화된 작업 계약을 반영합니다. 프롬프트를 조립하는 동안 Agenvoy는 100B 미만 소형 모델에 간결한 `system_prompt_small.md` 템플릿을 선택하며, 활성화되어 있을 때(기본값 꺼짐, `official_guide_enabled`로 제어) 공식 운영 가이드와 선택된 모델에 맞는 가이드를 추가합니다.

### 모델 티어

등록된 각 모델은 `model_tag`에 tier를 가질 수 있습니다.

| Tier | 의미 |
| --- | --- |
| `S` | 가장 강함. 코드 및 깊이나 정밀도를 요구하는 작업 |
| `A` | 대부분 작업의 기본값. flagship보다 한 단계 아래 |
| `B` | 주류 중간 tier |
| `C` | 빠르고 저렴함. 지시대로 도구를 안정적으로 호출 |
| `pass` | 요청에서 이름을 지정해도 auto 라우팅, subagent, fallback에서 절대 선택되지 않음. 세션이 그 모델로 설정된 경우에만 사용 |

TUI `/model`의 모델 행에서 `t`를 누르거나 **Config › Model › Fallback Priority** 아래 각 카드의 tier 버튼으로 tier를 설정합니다. Tier는 요청마다 읽으므로 변경 사항은 재시작 없이 적용됩니다.

세션에 고정된 모델은 순위 매기기와 fallback을 건너뛰지만, 세션 reasoning이 `auto`이면 reasoning 수준을 정하기 위해 selector가 여전히 호출됩니다. 그렇지 않으면 dispatcher는 모든 등록 모델을 이미 tier로 해석된 상태로 받습니다. tier가 없는 모델은 이름으로 배치됩니다(`claude-opus` S, `claude-sonnet` A, `claude-haiku` B, `*-mini` 및 `gemma*` / `qwen*` 같은 open-weight 모델 C 등). 작업 종류가 순서를 결정합니다. 코드 또는 깊이나 정밀도를 명시적으로 요구하는 요청은 S부터 시도하고, 여러 출처에서 수집해 종합하는 리서치는 S를 시도하며, 리뷰, 계획, 초안 작성 및 그 밖의 모든 작업은 A를 시도하고, 인사, 짧은 답변, 잡담, 번역은 B를 시도하며, 도구로 데이터를 가져와 반환하는 작업은 C를 시도합니다. LLM dispatcher, decision 모델, subagent planner는 이 하나의 표와 하나의 이름 규칙을 읽으므로 순위가 일치합니다. 같은 tier 안에서는 구독 provider인 `claude-code`, 그다음 `codex`의 모델이 다른 모든 provider보다 앞에 놓입니다. 같은 모델이 여러 provider에 등록되어 있으면 그 안의 순서는 `claude-code`, 그다음 `codex` / `grok` / `agy`, 그다음 `copilot`, 그다음 직접 API, 그다음 `openrouter`입니다(`openrouter` 모델 이름은 벤더 접두사를 제거하고 비교). 이름이 지정되었거나 이어서 쓰는 모델은 맨 앞에 유지되고 그 뒤의 후보만 재정렬됩니다. `copilot`은 더 작은 context window를 재판매하므로 긴 입력과 `research` 작업은 다른 provider를 우선합니다. `pass`는 프롬프트와 fallback 체인 양쪽에서 강제됩니다. dispatcher는 `pass` 모델을 절대 반환하지 말라는 지시를 받고, selector가 반환한 `pass` 이름은 버려지며, fallback은 `pass`를 제외한 다른 모든 등록 모델을 우선순위 순서로 시도하되 실패한 모델의 provider는 건너뛰고 각 후보를 health check(10초)로 확인합니다. 한 라운드 전체가 실패하면 실패 처리 전에 최대 4라운드까지 재시도합니다. stream이 응답을 멈추면 go-llm-router의 stream idle timeout이 요청을 종료하며, 다음 모델로 전환하기 전에 같은 모델에서 최대 3회 재시도합니다. Context 한도는 `llm-io.agenvoy.com`에서 가져와 1시간 동안 캐시합니다. `copilot@` 모델은 GitHub Copilot models API로부터 Copilot 전용 모델 한도 캐시를 비동기로 예열하며, 최대 24시간마다 한 번 갱신합니다. chat 모델은 보고된 `max_context_window_tokens`가 있으면 그것을 사용합니다. 알 수 없는 Copilot 모델과 목록에 없는 그 밖의 모델은 일반 128K 입력 window를 사용합니다. TUI는 현재 context token을 해석된 입력 window와 함께 표시하며, 기록 압축은 80%에서 시작합니다.

fan out이 시작되면 main agent는 작업을 분할하고 leg를 dispatch하며 결과를 종합하는 일만 합니다. 각 leg는 수집, 분석, 비교, 리뷰, 변환, 코드 중 하나의 일만 맡습니다. `read_guides`의 `subagent_dispatch` topic은 main agent에게 같은 tier를 한 단계 낮춰(S→A, A→B, B→C) 참고로 제공합니다. collect → fetch (C>B>A>S), transform → chat (C>B>A>S), analyze, compare, review → work (B>A>C>S), 코드 또는 고정밀 작업 → code (A>B>C>S). 이는 main agent를 위한 모델 선택 조언이며 코드가 강제하지는 않습니다. 각 leg의 `model`은 필수이며 실시간 registry와 대조하므로 시작 후 추가된 모델도 동작하고, 등록되지 않았거나 `pass`인 모델은 거부됩니다. 명시적으로 지정한 모델은 `self_id` 세션에 고정된 모델보다 우선합니다. `auto`는 먼저 그 세션의 고정 모델을 재사용하고, 고정 모델이 없을 때만 dispatcher가 leg의 작업에 따라 고르게 합니다. `reasoning`의 기본값은 `auto`(세션 설정이며, 그것도 `auto`이면 selector가 결정)입니다. 유효하지 않은 값은 유효한 수준을 나열한 오류를 반환합니다. 동시에 최대 `MAX_CONCURRENT_SUBAGENTS`개의 leg가 실행되며, 보고서는 `~/.config/agenvoy/download/temp-<report_name>.md`에 기록됩니다.

### Decision 모델

Decision 모델은 유형이 정해진 질문(선택지 하나를 confidence와 함께 고르는 질문)에 1초도 훨씬 안 걸려 답하므로, Agenvoy는 이를 요청 라우팅과 main 모델에 도달하는 내용의 필터링에 사용합니다. 두 provider가 이를 제공합니다. `typesafe`(`TYPESAFE_API_KEY`)와 `openrouter`(`OPENROUTER_API_KEY`, decision을 출력하는 모델. `cloudflare/clairic`, `respan/span-01*`, `scaledown/classify-1`은 Agenvoy의 요청 형식을 거부하므로 제외)입니다. 선택지 목록은 15분 동안 캐시되며 provider key가 바뀌면 삭제됩니다. TUI의 `/model decision` 또는 **Config › Model** 아래 **Decision** 카드에서 모델을 고릅니다. 이 값은 `decision_model`로 저장되며, `off`(또는 빈 값)이면 아래의 모든 용도가 꺼집니다. TypeSafe key는 다른 API key와 같은 방식으로 추가합니다. TUI에서는 `/model add` → **API Key** → **TypeSafe**, 웹에서는 **API Key** 탭의 TypeSafe 카드를 사용하며, 저장하면 key만 저장됩니다. 모델은 그다음 Decision에서 고릅니다. TypeSafe 모델은 OpenRouter의 chat 모델 목록에서도 제외됩니다.

권장 decision 모델은 `typesafe@jev-latest`, 즉 최신 Jev release를 따르는 TypeSafe의 Jev(early access)입니다. TypeSafe는 입력 token에 대해서만 과금합니다(2026-11-11 기준 [모델 페이지](https://docs.typesafe.ai/models)에 따르면 10억 token당 $42, 출력은 무료). [Quickstart](https://agenvoy.com/quickstart)에서 key 설정 과정을 안내하고 실제 설치 환경에서 측정한 효과를 보여 줍니다.

모든 호출은 3초 후 timeout됩니다. dispatch와 skill 목록을 제외하면 답은 confidence가 0.7 이상일 때만 작동하며, 호출이 실패하면 decision 모델이 없을 때와 같은 상태로 남습니다.

| 용도 | 결정하는 내용 | 답이 없을 때 |
| --- | --- | --- |
| Dispatch | 작업 종류, 명시적으로 지정된 모델, 요청이 직전 요청을 이어 가는지 여부. dispatcher 모델과 나란히 실행되며 처음 도착한 유효한 답이 채택됨 | dispatcher 모델의 답 |
| Watch (`background: true`인 `run_command`) | 오류 키워드로 표시된 출력이 실제 실패를 보여 주는지, 직전 보고를 반복할 뿐인지. 무해한 일치와 반복은 보고하지 않음 | 표시된 출력을 검사 없이 보고하며 실패 사실을 기재. decision 모델이 없으면 출력이 안정된 후(2초간 조용함, 최대 10초) 모든 키워드 일치를 보고하되, 30초당 최대 1회, 최신 출력 최대 8 KiB 포함 |
| `search_web` | 어떤 결과 제목이 요청과 관련 있는지. 나머지는 버림 | 모든 결과 |
| `fetch_page` (markdown, json) | Markdown: 어떤 블록이 페이지 chrome인지 판단해 캐시 전에 제거(`keep_links`이거나 1 MiB 초과면 건너뜀). 전달 시에는 새 결과와 캐시된 결과 모두에 대해: 20,000자(요청 길이 제외) 이하의 페이지는 전체를 판단해 무관하면 보류, 더 긴 페이지는 블록 단위로 필터링(표, 그리고 1 MiB 이하 페이지의 제목은 유지)하고 요청과 관련된 블록이 없으면 보류. 1 MiB 초과면 처음 1 MiB만 검사하고 답을 담은 블록만 유지 | 전체 페이지. 1 MiB 초과면 처음 1 MiB(markdown은 `download_file` 힌트 추가) |
| `read_files` | 16,384자 미만 파일은 전체를 판단해 요청과 관련 없으면 보류. 더 긴 파일은 빈 줄에서 나눠 블록 단위로 판단하고, 무관한 연속 블록은 각각 행 범위 표시로 대체하며, 관련 블록이 없으면 파일을 보류. `full: true`는 검사를 건너뛰며, `write_file`은 아직 표시가 남아 있는 내용을 거부 | 전체 파일 |
| `read_history` (`target=chat`, `mode=read`) | 16,384자 이상인 각 run이 요청과 관련 있는지. 아니면 objective를 담은 한 줄 메모로 대체. 같은 작업을 두 번째로 읽으면 반환 | 모든 run |
| Turn context | 사용 가능한 도구 중 요청을 처리할 수 있는 것이 있는지(없으면 도구 제작 가이드를 가리키는 힌트), 어떤 skill이 관련 있는지(나머지는 목록에서 제외), 어떤 세션 요약 항목(`key_decisions` / `past_discussions` / `current_discussion`)이 요청과 관련 있는지(나머지는 제외하며, 관련 항목이 없으면 요약 생략) | 힌트 없음, 전체 skill 목록, 전체 요약 |
| Session summary | 어떤 대화가 노이즈인지, 어떤 `key_decisions` / `past_discussions`가 오래되었는지. 둘 다 병합 전에 버림 | 모든 대화와 항목 |
| Context overflow | 요청에 더 이상 필요 없는 도구 단계. 오래된 순 잘라내기 전에 버림. 최신 단계와 `write_todo`는 항상 유지 | 오래된 순 잘라내기만 |

decision 모델 도입 전후 `fetch_page` 필터링의 측정 효과: [fetch_page: Before and After the Decision Model](./decision/fetchPage.md). decision 모델 유무에 따른 `read_files` 필터링의 측정 효과: [read_files: With and Without the Decision Model](./decision/readFiles.md).

`decision_model`이 설정되어 있으면 decision 모델을 통한 dispatch가 항상 켜집니다. dispatcher 모델과 나란히 실행되며 처음 도착한 유효한 답이 채택됩니다. dispatch를 위해 decision 모델은 요청과 최근 user/assistant 메시지 최대 4개를 받으며, 각 메시지는 2,048자에서 잘립니다. 요청을 하나의 작업 종류로 분류하며, 이것이 모델 순서와 reasoning 수준을 모두 정합니다. 두 번째 질문은 `pass`가 아닌 모델 중 명시적인 "use / with <model>" 요청을 잡아 그 모델을 맨 앞에 둡니다. 세션의 이전 모델이 아직 후보이면 세 번째 질문으로 요청이 직전 사용자 메시지를 이어 가는지 묻습니다. 이어 간다면 그 모델은 지정된 모델 바로 뒤에 놓이며, 다른 모델이 지정되지 않았다면 reasoning 수준은 이전 수준을 재사용합니다(이번 요청의 분류를 대체). 이전 모델은 성공한 응답마다 ToriiDB db_0의 `lastModel:<session>` 아래에 기록되며, `openai` / `codex`는 30분, `gemini`는 60분, 그 밖의 provider는 5분 후 만료됩니다.

| 작업 | 범위 | Tier 순서 | Reasoning |
| --- | --- | --- | --- |
| `code` | 코드 작성, 수정, 디버깅, 테스트. 깊이나 정밀도를 명시적으로 요구하는 요청 | S>A>B>C | `xhigh` |
| `chat` | 인사, 짧은 답변, 번역 | B>C>A>S | `none` |
| `fetch` | 도구로 데이터를 가져와 판단 없이 반환 | C>B>A>S | `low` |
| `research` | 여러 출처에서 수집해 결론 도출: 리서치, 분석, 비교, 보고서 | S>A>B>C | `high` |
| `work` | 계획, 리뷰, 초안 작성, 사용자가 이미 가진 내용의 정리, 그 밖의 모든 것 | A>S>B>C | `medium` |

Grok 텍스트 모델(`imagine` 이미지 모델을 제외한 모든 `grok-*` 모델)은 도구가 있는 모든 요청에 xAI의 서버 측 `x_search` 도구를 포함하므로 X 게시물, 계정, 스레드를 직접 검색할 수 있습니다(xAI가 가져온 게시물과 프로필 단위로 과금). 그런 `grok` 또는 `xai` 모델이 등록되어 있고 `pass`가 아니면, dispatcher 프롬프트는 작업 종류와 관계없이 X에 관한 모든 요청에서 그 모델을 맨 앞에 두도록 지시합니다. 마찬가지로 Antigravity는 웹을 기본적으로 검색하므로, 등록된 `pass`가 아닌 `agy` 모델은 웹 검색이 필요하고 X와 관련 없는 모든 요청에서 맨 앞에 놓입니다.

Tier는 `model_tag`에서, tier가 없는 모델은 모델 이름에서 정해집니다. `pass` 모델은 이 순위와 fallback 체인에서 제외되며, 요청에서 이름을 지정해도 선택되지 않습니다. 세션이 그 모델로 설정된 경우에만 실행됩니다. 기본 dispatcher 프롬프트도 같은 다섯 가지 종류와 tier 순서를 사용합니다. 첫 줄에 작업 종류를, 둘째 줄에 모델 이름을 답하므로 위 표의 reasoning 수준은 decision 모델 없이도 사용할 수 있습니다. 세 가지는 따로 결정됩니다. **어떤 selector가 실행되는지**(decision 모델이 설정됨 → decision 모델과 dispatcher 모델을 나란히, 아니면 dispatcher 모델만), **어떤 모델을 사용하는지**(세션 모델이 `auto`일 때만 selector의 순서, 고정된 모델은 유지), **어떤 reasoning 수준을 사용하는지**(세션 reasoning이 `auto`일 때만 selector의 수준, selector가 아무것도 반환하지 않으면 `medium`으로 fallback, 그 밖의 세션 수준은 유지)입니다. 요청과 함께 전달된 수준(예: `reasoning_effort`)은 여전히 둘 다보다 우선합니다. 새 세션(`temp-` 포함)의 reasoning 기본값은 `medium`이며, selector의 수준을 쓰려면 `auto`로 설정합니다.

TUI, 웹, Telegram, Discord의 응답 footer는 실제로 사용된 수준을 `model/reasoning`으로 표시합니다. `action.log`의 `done` 줄은 이를 `reasoning=<level>`로 기록하므로, 웹 채팅은 새로고침한 후에도 이를 표시합니다. 웹 reasoning trace는 `Model(<model> <level>)`로 시작하며, 이후 턴에서 모델이 바뀌면 `Switch(...)`를 추가합니다. 턴이 완료된 후 새로고침하면 이 줄들은 사라집니다.

대화형 요청에는 출처 접두사도 붙습니다. CLI 확인은 TUI만, 웹 요청은 웹 확인 stream만, Telegram 또는 Discord 요청은 해당 채널 listener만 소비합니다. TUI 외의 확인은 5분 후 만료되며, 그러면 작업이 취소되고 나중에 재개할 수 있도록 pending으로 보관됩니다. 이렇게 해서 한 채널이 다른 채널의 프롬프트를 가로채거나 무기한 붙잡는 것을 방지합니다.

모든 화면은 같은 선택지를 제공합니다. **Yes**, **Yes, don't ask again**, **Yes, allow this turn**, **No, skip this**(선택적 사유가 agent에게 전달되며, agent는 호출이 거절되었으니 다음으로 진행하라는 지시를 받음), **Abort task**(작업을 중지하고 재개용 pending 항목을 유지), **Cancel task**(작업을 중지하고 항목을 삭제)입니다. `run_command` 확인(foreground 또는 background)에는 dispatcher 모델이 작성한 한 문장 설명도 표시됩니다. 실제로 표시되는 프롬프트마다 한 번 호출하며(읽기 전용 명령은 묻지 않음), 요청과 호출만 담아 보내고 세션 기록에는 절대 추가하지 않습니다. dispatcher 모델이 설정되어 있지 않거나 호출이 10초 안에 실패하면 생략됩니다.

### 권한 모드

세 가지 신뢰 수준이 어떤 호출을 묻지 않고 실행할지 결정합니다. 모든 수준에서 `denied_path`에 있는 경로와 `denied_command`에 있는 명령은 즉시 거부되며 어떤 승인으로도 해제되지 않습니다.

| 수준 | 조건 | 동작 |
| --- | --- | --- |
| `⏸ safe` | 작업 디렉터리가 `$HOME` 자체, `$HOME` 밖, `~/.config/agenvoy` 안, 또는 민감 경로 | 쓰기, 명령, 읽기 전용이 아닌 도구, 민감 경로 읽기 모두 먼저 확인 |
| `⏵⏵ auto` / Yes, allow this turn | 작업 디렉터리가 `$HOME`의 민감하지 않은 하위 디렉터리이거나, 프롬프트에 **Yes, allow this turn**으로 응답한 경우 | 프로젝트 안의 작업은 실행. 그 밖으로 닿는 호출은 안전 규칙에 걸려 확인하며, 설정된 decision 모델이 규칙의 오탐을 줄임 |
| `⚠ trust` / 신뢰된 skill(이전 allow skill) | `⚠ trust`로 전환한 경우(TUI `Shift+Tab`, 웹 채팅 입력창의 모드 태그, 또는 `/v1/send`의 `mode: 2`), 또는 `trust`로 표시된 skill 실행 중 | `sandbox: false`를 포함한 모든 읽기와 쓰기 통과. `sudo`만 여전히 확인 |

**모드 전환**: TUI는 작업 디렉터리에 따라 시작 모드를 정하며(`filesystem.WorkDirAllowsAll`), `Shift+Tab`으로 언제든 `⏸ safe` → `⏵⏵ auto` → `⚠ trust` → `⏸ safe` 순서로 전환할 수 있습니다. auto는 작업 디렉터리가 조건을 충족하는 동안에만 적용되고, trust는 작업 디렉터리와 관계없이 적용됩니다. Web UI에서는 채팅 입력창 오른쪽 위의 모드 태그(`safe` 초록, `auto` 파랑, `trust` 빨강)를 누르면 같은 순서로 바뀝니다. 각 채팅은 `safe`로 시작하며, 선택은 세션별로 cookie `agenvoy_mode`(`{session_id: mode}`, safe는 기록하지 않음)에 저장되고 매 `/v1/send`에 `mode`로 전송됩니다. trust는 pending 항목이나 백그라운드 job에 기록되지 않습니다. 재개는 전송 시점에 선택된 모드로 실행되며, 백그라운드 job이 끝난 뒤 시작되는 라운드는 최대 auto로 실행됩니다. **Yes, allow this turn**은 작업 디렉터리와 관계없이 그 작업의 나머지에 auto 규칙을 적용하며, 재개를 위해 pending 항목에 보관됩니다.

**신뢰된 skill 및 예약 작업**: skill은 `/skill` → `permission`(TUI) 또는 **Skills** → **Trust**(웹)에서, 예약 작업은 `/schedule` → `permission`(TUI) 또는 **Schedule** → **Setting schedule**(웹)에서 설정합니다. 목록은 `~/.config/agenvoy/trust_skill`에만 있으며(예약 작업은 `scheduler/<name>`으로 저장, 작업 디렉터리의 `.agenvoy/trust_skill`은 읽지 않음), 레거시 `allow_skill` 파일은 처음 읽을 때 `trust_skill`로 이름이 바뀝니다. `write_skill`이 신뢰된 skill이나 예약 작업의 파일을 변경하거나(디렉터리 이름과 frontmatter `name`으로 매칭, `.doc/`는 예외) Web UI에서 예약 작업의 내용을 수정하거나 예약 작업이 삭제되면 신뢰 항목이 목록에서 제거되며, 결과에서 다시 신뢰하라고 안내합니다. 신뢰는 요청이 그 skill이나 예약 작업을 실행할 때 적용됩니다. `/<skill>`, `/v1/send`의 `skill` 필드, 예약된 skill이 해당하며, 턴 도중 `run_skill`로 로드한 skill은 해당하지 않습니다. 신뢰된 실행 안에서 시작된 subagent는 신뢰를 상속합니다. **내용을 검토한 skill에만 켜십시오**. 그 지시는 확인 없이 임의의 경로에 쓰고 되돌릴 수 없는 명령을 실행할 수 있습니다.

| 호출 | `⏸ safe` | `⏵⏵ auto` / allow this turn | `⚠ trust` / 신뢰된 skill |
| --- | --- | --- | --- |
| 읽기 전용 도구, allowlist에 있는 읽기 전용 명령 | 실행 | 실행 | 실행 |
| 대상이 작업 디렉터리 안에 머무는 쓰기와 명령(`rm` 포함, 휴지통으로 이동) | 확인 | 실행 | 실행 |
| 그 밖의 도구(`http_request` 쓰기, MCP 도구, script tool, 다운로드, 생성), `network: true` | 확인 | 실행 | 실행 |
| `$HOME` 안 민감 경로에 대한 `read_files` / `find_files` | 확인 | 실행, 경로 허가 | 실행, 경로 허가 |
| `$HOME` 안이지만 작업 디렉터리 밖인 쓰기, 명령, `rm` 대상 | 확인 | 확인(decision 모델이 허용 가능) | 실행, 경로 허가 |
| `$HOME` 안 민감 경로에 닿는 쓰기 또는 명령 | 확인 | 확인(decision 모델이 허용 가능) | 실행, 경로 허가 |
| 되돌릴 수 없는 명령 | 확인 | 확인(decision 모델이 허용 가능). allow 규칙으로 절대 건너뛰지 않음 | 실행 |
| `$HOME` 밖의 경로(읽기 가능 시스템 목록 제외) | 비밀번호 | 비밀번호 | 실행, 경로 허가 |
| `sandbox: false` | 비밀번호 | 비밀번호 | 실행 |
| `sudo` | 비밀번호 | 비밀번호 | 비밀번호 |

auto 열의 확인은 호출을 멈추는 쪽으로 기우는 하드코딩된 안전 규칙(작업 디렉터리 밖의 대상, 민감 경로, 되돌릴 수 없는 명령)에서 나옵니다. [decision 모델](#decision-모델)이 설정되어 있으면 호출은 먼저 요청, 대상, 각 대상의 존재 여부와 함께 decision 모델에 전달됩니다. 확신 있는 저영향 답이면 호출을 실행하고 세션 동안 그 경로를 허가하여 규칙의 오탐을 줄이며, 불확실하거나 위험하다는 답, 또는 호출 실패 시에는 평소처럼 확인합니다. decision 모델이 없으면 이런 호출은 항상 확인합니다. 승인된 경로는 daemon이 실행되는 동안 그 세션에서 계속 허가됩니다.

되돌릴 수 없는 명령은 Claude Code의 auto mode가 기본으로 차단하는 범주를 따릅니다. `git reset --hard`, `git clean`, force push와 원격 브랜치 삭제, 다운로드를 인터프리터로 pipe하는 것, 네트워크에 접근하면서 secret도 읽는 스크립트, 민감 파일 업로드, `terraform` / `tofu` / `pulumi` / `cdk` / `kubectl` / `helm`의 apply와 삭제, 클라우드 CLI의 삭제, 배포, IAM 변경, 배포 CLI(`firebase`, `vercel`, `netlify`, `wrangler`, `fly`, `serverless`), 데이터베이스 migration, 파괴적 SQL, `gh pr merge`와 변경을 일으키는 `gh api` 호출입니다. 대상은 `write_file` 경로와 `run_command` argv(절대 경로, `~`, `..` token, `write_paths`, `rm` 피연산자)에서 가져오므로, 스크립트가 내부에서 하는 일은 보이지 않습니다. Subagent는 모든 도구가 허용된 상태로 실행되며 작업 디렉터리로 제한되지 않습니다.

### 제한된 경로와 명령

`$HOME` 밖의 경로와 민감 목록(go-pkg `filesystem/jsons/sensitive_path.json`, `config.json`의 `sensitive_path`로 확장 가능. key 및 자격 증명 파일, `.git`, `.claude`, shell 시작 파일, `.mcp.json`을 포함)에 있는 경로는 즉시 거부되지 않습니다. `boundary.Restricted`가 이를 모아 확인을 띄웁니다. `$HOME` 밖의 경로는 운영체제 비밀번호도 요구하며(TUI 또는 웹 확인의 비밀번호 필드, daemon이 검증), `$HOME` 안의 민감 경로는 확인만 필요합니다. argv가 `['sudo', ...]`이거나 `sandbox: false`인 `run_command` 호출(foreground 또는 background)은 모든 권한 모드에서 같은 방식으로 제한됩니다. 검증되면 `sudo`는 그 검증이 남긴 ticket으로 `sudo -n`으로 실행됩니다. TUI에서 `sudo`를 포함한 `!` shell 명령은 유효한 sudo ticket이 없으면 먼저 팝업으로 비밀번호를 묻습니다. 승인은 그 세션과 특정 경로에 묶이며 daemon이 살아 있는 동안 유지됩니다. 비밀번호 필드 표시 여부는 sudo timestamp(`sudo -n -v`)를 따르며, ticket이 아직 유효하면 비밀번호 필드 없이 프롬프트가 표시됩니다. 비밀번호가 틀리면 다시 시도할 수 있도록 오류와 함께 프롬프트가 열린 상태로 유지되며, 검증에 성공해야만 닫힙니다. 비밀번호 프롬프트에는 **Yes, don't ask again**과 **Yes, allow this turn**이 없습니다. `config.json`의 `denied_path`와 `denied_command`는 어떤 승인으로도 해제할 수 없는 강제 거부이며, 내장 목록(`configs/jsons/denied_path.json`)이 항상 `denied_path`에 추가됩니다. Agenvoy의 기록 저장소와 채널 인증(`~/.config/agenvoy/.store`, `.telegram`, `.discord`), 브라우저 프로필과 쿠키, Mail과 Messages, 비밀번호 저장소, 다른 CLI의 자격 증명 파일이 해당합니다. `denied_command`에 없는 명령은 일반 `run_command` 확인을 거쳐 실행됩니다. Linux에서는 존재하지 않거나 symlink인 거부 경로는 sandbox에서 제외됩니다. 샌드박스를 시작할 수 없으면(`bwrap`이 없거나 Ubuntu 24.04처럼 AppArmor가 차단하는 경우) 명령과 script 도구는 샌드박스 없이 실행되지 않고 `[Unavailable] sandbox:`와 이유와 함께 거부됩니다. AppArmor가 원인이면 터미널에서 한 번 실행할 설정 명령이 오류에 포함됩니다. 이 이유로 hook을 실행할 수 없으면 기록만 남기고 작업을 계속합니다.

`~/.config/agenvoy`의 나머지는 agent에게 읽기 전용입니다. 파일 도구는 이를 읽을 수 있지만, `write_file`(`mode=remove` 포함), `download_file`, `generate_image`, `generate_audio`, `rm`, `write_paths`, `run_command` sandbox(macOS `deny file-write*`, Linux 읽기 전용 bind)는 그곳에서 어떤 것도 쓰거나 이동하거나 제거하지 않으며, 어떤 승인으로도 해제되지 않습니다. `~/.config/agenvoy/download`만 쓰기 가능하게 유지됩니다. skill은 `write_skill`을 통해서만 변경되며, `write_hook`, `write_tool`, `write_skill`은 이 검사 밖에서 프로세스 내부로 기록합니다. 이는 내장되어 있어 설정할 수 없으므로, sandbox 안의 명령이 `mcp.json`, `config.json`, hook, 권한 목록을 편집해 자신의 관문을 넓힐 수 없습니다. 실행 중인 `agen` 실행 파일도 같은 방식으로 읽기 전용이므로, sandbox 안의 명령이 다음 실행 시 sandbox 밖에서 실행될 바이너리를 바꿔치기할 수 없습니다.

자동화하기 전에 알아 두어야 할 네 가지 결과:

- 일반 도구 확인은 요청이 시작된 CLI, 웹, Telegram, Discord 채널로 돌아갑니다. TUI는 CLI에서 시작된 요청만 수신합니다.
- Telegram과 Discord는 시스템 비밀번호를 받을 수 없으므로, 제한된 프롬프트에 **Yes**가 없고 이 머신의 TUI 또는 Web UI를 안내합니다. Web UI는 이 머신에서 온 승인만 받으며, 그렇지 않으면 카드를 유지하고 오류를 표시합니다.
- `run_command` sandbox는 읽기가 아니라 쓰기를 제한하므로, 명령은 운영체제 자체가 거부할 때만 경로에서 실패합니다. 파일 도구(`read_files`, `find_files`, `open_file`, `restore_file`)는 `$HOME` 밖이나 민감 경로를 읽을 때 여전히 확인을 요청하며, `denied_path`는 읽기와 쓰기를 모두 거부합니다. `read_files`와 `find_files`는 읽기 가능 목록에 있는 시스템 및 패키지 위치와 `readable_path` 항목에 대해서는 그 확인을 건너뜁니다. `run_command`에서는 그 목록에 없는, `$HOME` 밖의 존재하는 절대 경로가 있으면 읽기 전용 allowlist 일치가 취소됩니다.
- 도구 출력의 secret은 모델, 로그, 기록에 절대 도달하지 않습니다. 도구 결과와 오류, stream으로 전달되는 명령 출력, 백그라운드 보고서는 `configs/jsons/secret_patterns.json`의 형식 규칙으로 검사되며, 일치한 값은 각각 처음과 마지막 세 글자만 남기고 그 사이를 `********`로 가립니다(9자보다 짧으면 처음 세 글자만 유지, 3자 이하는 전체를 가림, private key 블록은 하나의 값으로 가림). key가 필요한 명령은 같은 `run_command` 안에서 읽어 사용합니다(`set -a; . ./.env; set +a; curl ...`). `write_file`과 `run_command`는 이 daemon이 만든 마스킹 값을 포함한 인수를 거부하므로, 마스킹 값이 key인 것처럼 다시 기록되는 일은 없습니다.

`$HOME`은(위의 `~/.config/agenvoy` 제외) 쓰기 가능하며 별도 설정이 필요 없습니다. 추가 쓰기 경로를 위한 사용자 설정은 없습니다. 명령이 그 밖에 써야 할 때 agent는 그 호출 하나에 `write_paths`를 붙입니다. 그러면 시스템 비밀번호를 묻는 프롬프트가 표시되고, 승인한 후에야 그 경로들도 bind됩니다.

### MCP 클라이언트 설정

MCP client와 server는 `internal/runtime/mcp`에 있으며 공식 [`modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk)를 사용합니다. stdio 또는 streamable HTTP MCP server는 `~/.config/agenvoy/mcp.json`에서 설정합니다. Client는 도구 목록 변경 알림을 구독하는 동시에 60초마다 polling하며(polling당 30초 timeout), 원격 server가 카탈로그를 갱신하면 도구를 다시 등록합니다. `headers`의 `Authorization` 값에 scheme이 없으면 앞에 `Bearer `가 붙습니다. Server instructions는 agent system prompt에 반영됩니다. 도구 결과의 이미지 콘텐츠는 텍스트와 함께 data URL(`image_0`, `image_1`, ...)로 agent에 전달됩니다. Server 항목은 `env`(stdio), `auth: "oauth"`, `oauth_client_name`(HTTP)도 받으며, `args`, `env`, `headers`에서 `${VAR}`가 확장됩니다.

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

프리셋 connector는 호스팅 server를 한 번에 설정합니다. `/mcp`의 `connector` 탭(또는 `/connector`)에 12개의 호스팅 서비스가 검색 창과 함께 나열됩니다: GitHub, Cloudflare, Postman, Hugging Face, Notion, Linear, Sentry, Vercel, Supabase, Neon, PlanetScale, Stripe(`configs/jsons/mcp_connectors.json`). Web UI의 **Config › Connector**는 사용자 지정 MCP 소스, 추가된 connector, 나머지 connector 순으로 보여 주며, 각 카드에 한 줄 설명이 붙습니다. 하나를 추가하면 `mcp.json`의 `connectors` 아래에 이름으로 저장되고 OAuth 로그인이 시작됩니다. GitHub은 번들된 OAuth client를, 나머지는 dynamic registration 대신 client ID metadata document를 사용하며, 제거하면 해당 OAuth 자격 증명도 지워집니다. agent는 `write_mcp`(`mode=add|patch|remove|reconnect`)로 server를 직접 관리할 수 있습니다. agent가 추가한 stdio server는 sandbox 밖에서 사용자 권한으로 실행되므로, `write_mcp`는 `⏸ safe`에서 확인을 요청합니다.

> **번들된 GitHub OAuth client secret은 실행 파일에서 읽을 수 있으며, 이는 의도된 설계입니다.** 사용자에게 배포하는 데스크톱 프로그램은 client secret을 숨길 수 없고, GitHub 공식 `gh`도 [직접 내장](https://github.com/cli/cli/blob/trunk/internal/authflow/flow.go)합니다. 이 값만으로는 어떤 사용자의 GitHub 데이터도 읽을 수 없고 해당 사용자의 인증 코드나 token이 추가로 필요하므로, Agenvoy는 이를 따로 숨기지 않습니다.

**Computer use**는 [CuaDriver](https://cua.ai/cua-driver)를 통해 agent가 데스크톱 앱을 조작하게 합니다. `/config` → **Computer use** 또는 Web UI의 **Config › System › 서드파티 확장**에서 켭니다. macOS와 Linux에서 제공되며 WSL은 지원하지 않습니다. GNOME 50 이상(Ubuntu 26.04, Fedora 44부터)에서는 현재 일시적으로 정상적으로 사용할 수 없습니다([GitHub issue #3985](https://github.com/trycua/cua/issues/3985)). `cua-driver`가 `PATH`, `~/.local/bin`, `/Applications/CuaDriver.app` 어디에도 없으면 Agenvoy는 먼저 `configs/jsons/cua_driver.json`에 플랫폼별로 고정된 릴리스를 내려받아 SHA-256을 확인한 뒤 설치합니다(최대 10분). Linux에서는 설치된 버전이 고정 버전보다 오래된 경우에도 업그레이드합니다. 그런 다음 stdio server `cua-driver`를 `<절대 경로> mcp`로 `mcp.json`에 등록한 뒤 연결합니다. 끄면 해당 server를 제거하고 연결을 끊으며, CuaDriver 자체는 설치된 채로 남습니다. 작업은 daemon 백그라운드에서 진행되며 두 인터페이스 모두 진행 상황을 표시합니다. macOS에서 CuaDriver는 손쉬운 사용과 화면 기록 권한이 필요하며, `cua-driver permissions grant`를 실행해 둘 다 허용합니다. agent는 첫 `mcp__cua-driver__*` 호출 전에 `computer_use` 가이드를 읽습니다. GUI보다 파일, CLI, API를 우선하고, 입력은 기본적으로 백그라운드로 보내며, 해당 동작에서 백그라운드 입력이 실패했을 때(또는 창이 Stage Manager 썸네일일 때)만 포그라운드로 전환하고, 그 앱을 조작하라고 요청하지 않은 한 먼저 `ask_user`로 동의를 받습니다.

Linux의 Computer use에는 그래픽 세션이 필요합니다. daemon에 `DISPLAY` / `WAYLAND_DISPLAY`가 없으면 systemd 사용자 환경에서 가져오고, 그래도 없으면 `[Unavailable] graphical session`으로 켜기가 실패합니다. server는 `<절대 경로> mcp --legacy-mcp`와 `CUA_DRIVER_RS_ENABLE_WAYLAND=1`로 등록되어 네이티브 Wayland 창도 나열됩니다. 켤 때 Wayland 창 캡처도 설정합니다. KDE에서는 `cua-driver kwin-capture on`을 실행하고, GNOME 45–49에서는 함께 제공되는 `winrects@cua` 확장을 설치하고 활성화하며, GNOME은 로그아웃했다가 다시 로그인한 뒤에야 이를 불러올 수 있습니다. 끄면 KDE 설정을 되돌리거나 확장을 비활성화합니다. GNOME 50 이상에서는 이 확장으로 창을 캡처하면 GNOME Shell이 충돌하므로 설치하지 않습니다.

**App decompiler**는 agent가 [Ghidra](https://github.com/NationalSecurityAgency/ghidra)로 로컬 바이너리(ELF, Mach-O, PE 또는 펌웨어)를 역분석하게 합니다. `/config` → **App decompiler** 또는 Web UI의 같은 섹션에서 켭니다. macOS와 Linux에서 제공되며 `python3`가 필요합니다. 사용할 수 있는 Ghidra가 없으면 Agenvoy가 백그라운드에서 `brew install --formula ghidra`를 실행합니다(최대 60분). Linux에서 Homebrew가 없으면 먼저 자동으로 설치합니다. 설치 스크립트는 특정 commit으로 고정되어 SHA-256으로 확인하며, `/home/linuxbrew/.linuxbrew`를 만들거나 `git`을 설치해야 할 때는 시스템 비밀번호를 요청합니다. Homebrew는 root로 실행할 수 없으므로 Agenvoy를 일반 사용자로 실행하십시오. macOS에서는 먼저 Homebrew를 직접 설치합니다. 직접 설치한 Ghidra를 쓰려면 `GHIDRA_INSTALL_DIR`과 `JAVA_HOME`을 설정합니다. 이어서 내장 도구 `script_ghidra_analyze`가 추가되며, 파일 정보와 해시, 섹션, 가져오기, 내보내기, 문자열, 함수 목록, 주요 함수의 디컴파일된 C 코드를 담은 Markdown 보고서를 작성합니다. `output`을 생략하면 보고서는 작업 디렉터리의 `<바이너리 이름>.ghidra.md`이며, 바이너리 자체를 덮어쓰는 경로는 거부됩니다. 끄면 도구를 제거하고 Ghidra는 설치된 채로 남습니다.

Agenvoy 자체도 stdio로 MCP를 제공합니다. stdin을 pipe로 연결해(TTY 없이) `agen` 바이너리를 실행하면 TUI 대신 MCP server가 시작됩니다. 다른 agent에 직접 등록하십시오. Claude Code(`~/.claude.json`), OpenCode(`~/.config/opencode/opencode.jsonc`), Codex(`~/.codex/config.toml`)는 각각 자체 파일을 사용합니다.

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

Hook은 작업의 정해진 시점에 실행되며 작업을 멈출 수 있는 Python 또는 JavaScript 스크립트입니다. Hook은 `~/.config/agenvoy/hooks/`의 `<state>.py` 또는 `<state>.js`이며, 이 위치만 읽습니다(작업 디렉터리의 `.config/agenvoy/hooks/`는 무시되므로 clone한 저장소가 스스로 실행되는 hook을 가져올 수 없음). 둘 다 있으면 `.py`가 실행됩니다. agent에게 추가나 변경을 요청하거나(agent는 `hook_generate` 가이드에서 state와 stdin 필드를 읽고, `write_hook`으로 쓰고(쓸 때마다 형식을 검사), `test_script`로 한 번 실행함), TUI의 `/hook` 또는 Web UI의 **Hooks**에서 파일을 관리합니다. `hooks/demo` 아래의 state별 데모 스크립트는 제거되었으며(Removed after v1.6.1 (unreleased)), 대신 `hook_generate` 가이드가 각 state의 필드를 나열합니다.

| State | 실행 시점 | stdin 필드 | `success: 0` |
| --- | --- | --- | --- |
| `before_user_send` | 새 요청이 실행되기 전 | `session`, `task_hash`, `input`, `time` | 사유와 함께 작업 취소 |
| `before_tool_call` | 각 도구 호출 전 | `session`, `task_hash`, `tool_name`, `tool_args`, `input_totals`, `output_totals`, `hit_totals`, `time` | 그 호출이 사유와 함께 실패. 작업은 계속 |
| `after_tool_call` | 도구 호출이 성공한 후 | `before_tool_call` 필드에 `tool_result`, `input_tokens`, `output_tokens`, `hit`, `during_ms` 추가 | 모델에게 그 도구 호출을 멈추라고 알림. 작업은 계속 |
| `after_tool_error` | 도구 호출이 실패한 후 | `session`, `task_hash`, `tool_name`, `tool_args`, `error`, `time` | 작업 중지 |
| `after_ask_user` | `ask_user`에 응답한 후, 그리고 pending 작업이 재개될 때 `before_user_send` 대신 | `session`, `task_hash`, `answers` (`[{question, answer}]`), `time` | 작업 중지 |
| `after_task_done` | 작업이 끝난 후 | `session`, `task_hash`, `input`, `result`, `input_totals`, `output_totals`, `hit_totals`, `during_ms`, `time` | 무시 |
| `after_task_cancel` | 사용자가 작업을 취소한 후 | `session`, `task_hash`, `input`, `error`, `input_totals`, `output_totals`, `hit_totals`, `time` | 무시 |

스크립트는 그 JSON을 stdin으로 읽고, 작업의 작업 디렉터리(없으면 `$HOME`)에서 `run_command` sandbox 안에 30초 제한(`HOOK_TIMEOUT`)으로 실행됩니다. `hook_network_disabled`가 설정되어 있지 않으면 네트워크가 허용됩니다. stdout의 마지막 줄은 `{"success": 1|0, "debug": "...", "error": "..."}`여야 하며, `success: 0` 또는 비어 있지 않은 `error`만 작업을 멈춥니다. 충돌, timeout, sandbox 실패, 그 밖의 마지막 줄은 hook을 건너뜁니다. 작업은 통과한 것처럼 계속되며 `<state>: skipped: <error>` hook 줄이 표시됩니다. 그 이전의 stdout 줄과 stderr는 `DEBUG` 수준으로 daemon 로그에 기록됩니다. 통과한 hook의 `debug`는 TUI와 Web 채팅에 hook 줄로 표시되고 세션 로그에 보관됩니다. 스크립트가 없거나 파일이 제거된 state는 통과합니다.

### Skill, script tool, 훅 생성

agent에게 만들어 달라고 하면 먼저 해당 가이드(`read_guides`의 `skill_generate`, `tool_generate`, `hook_generate`)를 읽고 `write_skill`, `write_tool`, `write_hook`으로 씁니다. write나 patch를 할 때마다 바로 형식을 검사해 `valid: <path>`, 또는 `invalid: <path>`와 모든 문제를 돌려주며, agent는 묻지 않고 `mode=patch`로 valid가 될 때까지 고칩니다. 별도의 validate 단계는 없습니다.

- **Skill**: 실행되어야 할 요청을 정리(불분명하면 `ask_user` 한 번으로 모두 질문) → 기존 skill과 도구를 우선 재사용 → `SKILL.md`와 필요한 `scripts/`, `references/` 작성 → `SKILL.md` frontmatter 검사(`name`은 hyphen-case이고 디렉터리 이름과 같음, `description` 있음, 1024자 이하, 꺾쇠괄호 없음. 다른 키는 허용) → 각 스크립트를 `run_command`로 정상 입력과 오류 입력에 한 번씩 실행. `mode=copy`는 다른 위치의 skill 디렉터리를 복사해 온 뒤 같은 방식으로 `SKILL.md`를 검사합니다.
- **Script tool**: 키 없이 쓸 수 있는 공개 API로 해결되지 않을 때만 생성 → `tool.json`, 이어서 `script.py` 작성(첫 번째 쓰기에서는 다른 파일이 없다고 보고됨) → 도구 디렉터리 검사(알려진 키만, `name`은 snake_case이고 디렉터리 이름과 같음, `parameters` 스키마가 올바름, 스크립트 존재) → 맞는 입력으로 `test_script`, 실패하면 patch 후 재테스트(최대 3회) → 새 도구 호출.
- **훅**: state 선택 → 설치되어 있으면 `<state>.py` / `.js`를 patch, 없으면 템플릿으로 write → 검사(stdin을 읽음, `success` / `debug` / `error`를 언급, 샌드박스 구문 검사 통과, `.py`에 가려진 `.js` 없음) → 규칙을 실행시키는 입력으로 `test_script`를 돌려 기대한 `success`가 나올 때까지 반복.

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

TUI `/session` selector는 세션을 ID 접두사로 묶습니다. `cli-`는 로컬 CLI, `tg-`는 Telegram, `dc-`는 Discord, `chat-`는 Web/API입니다. `temp-` 세션(짧게 사용하는 작업)은 목록에 표시되지 않습니다. 두 개 이상의 그룹이 감지되면 selector는 `all` 탭과 접두사별 탭을 표시하며, 현재 세션이 맨 위에 나열됩니다. daemon은 `fsnotify`로 새로 생성된 세션 디렉터리를 감시하고 세션 ID와 설정된 이름을 daemon 로그에 기록합니다.

세션 persona는 기록 SQLite 데이터베이스에 저장됩니다. `self_id`는 소문자로 정규화되며 최대 32자의 ASCII 문자, 숫자, `_`, `-`만 허용합니다. 비어 있지 않은 값은 고유해야 합니다. `bot.json`, `status.json` 같은 레거시 세션별 파일은 v1.1.2부터 더 이상 자동으로 migration되지 않습니다.

## 사용법

### 대화형 TUI

```bash
agen
```

아직 세션이 없으면 TUI는 묻지 않고 시작 시 임의 id로 세션을 만듭니다. 메시지를 입력하면 현재 세션에서 실행됩니다. 색상은 터미널의 밝은 배경 또는 어두운 배경을 따르며, 시작 시 감지하고 Enter를 누를 때마다 다시 확인합니다. 그 밖의 모든 것은 slash 명령입니다. `/`만 입력하면 설치된 skill과 scheduler 항목도 나열하는 picker가 열립니다.

헤더에는 Web UI 주소가 표시되며, Telegram과 Discord는 켜져 있을 때만 표시됩니다. 응답의 `[텍스트](https://...)`, `<https://...>`, 단독 URL은 지원하는 터미널(VS Code, Zed, iTerm2, WezTerm, Ghostty, Warp, kitty, Alacritty, Windows Terminal, VTE 계열)에서 클릭할 수 있는 링크가 되고, 그 밖의 터미널과 tmux, screen 안에서는 `텍스트 (URL)`로 표시됩니다. 명령 출력, 응답, 확인 창, 로그의 제어 문자는 표시 전에 제거되므로 외부 텍스트가 화면이나 클립보드를 바꿀 수 없으며, `!` 명령 출력의 색상도 함께 제거됩니다. 시스템 비밀번호는 공백을 포함해 입력한 그대로 확인합니다. Linux의 `sudo`는 먼저 지문을 기다릴 수 있으며, 비밀번호 화면에 안내가 표시됩니다.

| 명령 | 용도 |
| --- | --- |
| `/model` | 라우팅 역할별로 하나씩 8개 탭: **model**은 세션 모델을 고르고(`auto` 또는 등록된 모델. Enter는 창을 닫지 않고 그 자리에서 적용, `d`는 강조된 모델을 제거하고 그 모델을 쓰는 세션을 `auto`로 재설정, `t`는 tier 설정, `w` / `s`는 위 / 아래로 이동해 fallback 순서 변경 후 `Enter:confirm`으로 저장) provider를 `add`함(`o`는 provider console 열기), **reasoning**은 세션 수준(`auto` 또는 고정값) 선택, **dispatch**는 라우팅 모델 또는 `Decision Model` 선택, **summary**는 요약 모델 선택(`auto`는 해제), **decision**은 decision 모델 선택(`disable`은 끄기), **image** / **stt** / **tts**는 해당 역할의 모델 또는 provider 선택(`disable`은 해제). `/model <tab>` 또는 `/model add`는 해당 화면을 바로 염 |
| `/mcp` | MCP server 나열(`d`는 제거)과 새 server `add`. server별로 로그인, OAuth client 설정, 항상 허용할 `tools` 선택(첫 행 `all`), 재연결. 검색 가능한 `connector` 탭은 12개 프리셋 server 중 하나를 한 번에 추가하며 `/connector`로도 열림 |
| `/session` `/new` | self id로 다른 세션으로 전환(`d`는 삭제)하거나 새로 만듦. 목록이 두 개 이상의 접두사에 걸치면 `all` / `cli-` / `tg-` / `dc-` / `chat-` / `temp-` 탭으로 나뉨. `/session` 목록에서 현재 세션의 `name` / `self id` / `role`도 편집(`/session name\|id\|role`은 해당 항목을 바로 염) |
| `/compact` `/reset` | 세 탭이 있는 팝업 하나: `summary`는 현재 rolling summary를 읽기 전용으로 표시, `compact`는 LLM 분석으로 중복 대화를 버림, `reset`은 세션을 재설정(이중 확인): `summary`는 먼저 요약을 재생성해 유지, `all`은 요약까지 삭제. `/compact`는 compact 탭, `/reset`은 reset 탭으로 열림 |
| `/tool` | `~/.config/agenvoy/tools/script` 아래의 script tool. `enter`는 강조된 도구를 `allow`(묻지 않고 실행)와 `ask` 사이에서 전환하며 `~/.config/agenvoy/allow_tool`에 저장, `o`는 폴더 열기, `d`는 확인 후 도구 휴지통으로 이동. `tool.json`에 `always_allow`가 설정된 도구는 `allow  tool.json`으로 표시되며 그 파일을 편집해야만 변경 가능. 내장 도구(`tools/.system`)도 표시되지만 `d`로 제거할 수 없으며 `/config`에서 꺼야 함 |
| `/skill` | 세 탭. `permission`: Enter는 강조된 skill을 `trust` / `ask` 사이에서 전환([신뢰 수준](#권한-모드) 참조), `o`는 강조된 skill의 폴더를 열고, `d`는 user source skill을 삭제. `system`: 공식 skill 다중 선택(Space로 즉시 적용). 체크하면 `github.com/agenvoy/skill-<name>`을 `~/.config/agenvoy/skills/.system_design/<name>`에 clone, 체크 해제하면 제거. `source`: 읽을 외부 skill source 다중 선택(`claude`, `codex`, `copilot`, `opencode`, `agents`, 즉 `~/.<source>/skills`, Space로 즉시 적용). 체크 해제한 것은 건너뜀 |
| `/role` | 역할(제목 + 설명) 나열, 추가, 편집, 삭제(`d`) |
| `/channel` | `telegram`과 `discord` 두 탭: 활성화(token은 저장 전 검증) 또는 비활성화, `d`는 인증된 채팅 취소 |
| `/config` | 검색 가능한 설정 목록. `enter`로 강조된 항목 변경: 로그인 시 시작(macOS는 launchd agent, Linux는 systemd user unit), 응답 / WebUI 언어(`auto`는 각 메시지를, Web UI에서는 브라우저 언어를 따름), output dir(생성 파일 저장 위치, 비우면 `~/Downloads`), channel admin(새 채팅 인증 코드를 받는 인증된 채팅, 비우면 로그에만 기록), official guide(공식 모델 가이드 주입 여부), command network(`command_network_disabled`), hook network(`hook_network_disabled`), LAN access(`lan_access_enabled`, LAN 빌드에서만 표시, 켤 때 먼저 확인을 요청), LAN allowlist(`lan_allowlist`, LAN access가 켜져 있을 때만 표시), computer use(CuaDriver 설치 및 연결, WSL에서는 표시 안 됨), app decompiler(Ghidra 설치 및 `script_ghidra_analyze` 추가) |
| `/schedule` | 두 개의 탭: `schedule`은 반복(cron) 및 일회성(task) 항목을 나열(`enter`는 즉시 실행, `d`는 삭제), `permission`은 예약 작업 신뢰 전환(`enter`로 `auto` / `trust` 전환). 추가나 편집은 agent에게 요청 |
| `/pending` | 중단된 작업(`ask_user`, 오류 복구) 나열 및 재개. `d`는 확인 후 하나를 삭제 |
| `/background` | 실행 중인 백그라운드 작업의 로그 출력을 실시간으로 추적 |
| `/hook` | 설치된 hook 스크립트 나열(`.py`와 `.js`. `(primary)`는 state에 둘 다 있을 때 실행되는 `.py`를 표시). `enter`는 파일 열기, `d`는 `~/.config/agenvoy/hooks/.Trash`로 이동. 설치된 것이 없으면 `enter`는 hooks 폴더를 염. [라이프사이클 훅](#라이프사이클-훅) 참조 |
| `/resume` `/log` `/usage` | 보이는 대화 기록 다시 로드. `daemon.log`를 팝업으로 열기(마지막 256 KiB, 최대 2000개 항목, 시간 / 수준 / 메시지로 파싱하며 줄바꿈된 줄은 메시지에 맞춰 정렬하고 수준은 Web UI와 같은 색으로 표시. 열려 있는 동안 새 줄이 stream으로 들어오며 위로 스크롤하기 전까지 맨 아래를 따라감). 위쪽에는 이 세션, 아래쪽에는 모든 세션(24h / 7d / 28d)의 모델별 token 사용량 표시 |
| `/key` | 저장된 자격 증명 편집(`d`는 삭제) |
| `/update` | 확인 후 daemon을 중지하고 `agen update`(최신 prebuilt release 다운로드)를 실행한 뒤 종료 |
| `/clear` `/exit` `/quit` | 보이는 대화 기록 지우기 또는 TUI 종료(`/quit`은 `/exit`의 alias. daemon은 계속 실행) |
| `/<skill>` `/sched-<name>` | 설치된 skill 또는 scheduler 항목을 직접 실행 |

단축키는 입력 영역이 비어 있을 때 작동합니다.

| 키 | 동작 |
| --- | --- |
| `Shift+W` / `Shift+S` | 세션 모델을 뒤로 / 앞으로 순환 |
| `Shift+A` / `Shift+D` | `auto`를 포함해 reasoning 수준 순환 |
| `Shift+F` | fast mode 전환 |
| `Shift+U` | 세션 모델 provider의 quota를 status line 오른쪽 아래에 표시(로딩 중에는 spinner). `auto` 또는 quota source가 없는 모델이면 quota가 있는 provider를 나열하는 picker가 표시되며, `agy`는 `agy`(Gemini 모델)와 `agy-claude`(그 밖의 모델)로 나뉨 |
| `Shift+G` | 작업 디렉터리의 `CLAUDE.md` / `AGENTS.md` 프로젝트 가이드 로딩 전환. 켜져 있는 동안 status line에 파일 이름 표시 |
| `Shift+Tab` | `⏸ safe` → `⏵⏵ auto` → `⚠ trust` 순서로 전환([권한 모드](#권한-모드) 참조). 실행 중인 run이 없고 명령 picker가 닫혀 있으면 언제든 작동 |

데이터를 읽는 팝업은 `loading...`과 함께 즉시 열리고, 읽기가 끝나면 내용을 채우거나 아직 아무것도 없다고 표시합니다. 팝업 안에서 `esc`는 그 팝업을 연 페이지로 돌아가며 첫 페이지만 닫습니다. 확인, 비밀번호, `ask_user` 팝업은 `esc`를 무시하므로 선택지를 고르십시오. `/usage` 같은 목록 전용 팝업은 선택하지 않고 스크롤합니다.

run이 진행 중일 때 아직 출력을 내지 않았다면 `esc`가 즉시 취소합니다. 그렇지 않으면 **No**, **Yes cancel**, **Pause keep pending** 중에서 묻습니다. 취소(`ctrl+c`, 확인 팝업의 **Cancel task**, `POST /v1/session/:id/cancel/:task_hash`도 해당)는 작업을 끝내고 `[Canceled]` 응답(실패했던 경우 마지막 오류 포함)과 함께 채팅 기록에 보관합니다. 백그라운드 job을 취소해도 아직 실행 중인 부모 작업에는 영향을 주지 않습니다. 일시 정지, 확인 팝업의 **Abort task**, 그리고 timeout이나 창 닫힘 같은 그 밖의 중단은 run을 멈추지만 항목을 유지하므로 `/pending`으로 재개할 수 있습니다. run이 진행 중일 때는 일반 텍스트만 steer로 보낼 수 있으며, `/` 명령은 나열되지도 전송되지도 않습니다. 팝업 밖에서 `esc`는 먼저 `/` 명령 picker를 닫고, 그다음 알림 상자를 닫고, 그다음 run을 취소하고, 그다음 입력을 지우고, 그다음 백그라운드 작업 메뉴를 엽니다. 이 세션에 실행 중인 백그라운드 작업이 있으면 입력란 위 줄에 `N background task(s) running`이 표시됩니다. 입력이 비어 있고 진행 중인 run이 없으면 `esc`가 이를 **No**, 각 작업, **All**(두 개 이상일 때)로 나열하며, 선택한 항목은 한 번 더 확인한 후 출력을 버리고 취소됩니다. status line에 `Connecting`이 표시되는 동안 일반 메시지, Skill, `/pending`, cron dispatch는 보류되며, 로컬 `/` 명령은 계속 작동합니다.

### daemon 관리

```bash
agen stop
agen update
```

`agen`을 실행하면 로컬 daemon이 아직 실행 중이 아닐 때 daemon을 시작합니다.

### 단발성 프롬프트

```bash
agen -p "Summarize the diff" --stream
git diff | agen -p "" --allow-edit -m auto -r high
```

`agen -p`는 자체 프로세스 안에서 새 `temp-` 세션으로 프롬프트 하나를 실행하고(`/v1/send`와 같은 코드 경로이지만 HTTP를 거치지 않음. 필요하면 여전히 daemon을 시작함) 응답을 출력합니다. `-p`가 비어 있으면 프롬프트를 stdin에서 읽습니다. 항상 auto mode로 실행되므로 아무것도 묻지 않습니다. `config.json`을 파싱할 수 없으면 오류와 함께 종료하므로, `agen`을 실행해 초기화하십시오.

| 플래그 | `/v1/send` 필드 | 기본값 |
| --- | --- | --- |
| `-m`, `--model` | `model` | `auto` |
| `-r`, `--reasoning` | `reasoning` | `medium` |
| `--stream` | `stream` | 꺼짐 |
| `--work-dir` | `work_dir` | 현재 디렉터리(상대 경로는 여기서 해석) |
| `--allow-edit` | `enable_edit` | 꺼짐(읽기 전용) |
| `--skip-sandbox` | 없음. `agen -p` 전용 | 꺼짐(sandbox 적용). 매우 위험: agent가 확인 없이 `sudo`, `$HOME` 밖의 경로, `sandbox: false`를 사용할 수 있음 |

`--stream`을 사용하면 모델, 도구 호출, thinking은 `⏵ Model(...)`, `⏵ Tool(...)`, `✻ ...`로 stderr에 출력되고, 응답은 stdout으로 stream됩니다. 오류는 exit 1, 취소된 run은 exit 130이며, `-p <prompt>` 뒤에 남은 인수는 거부되므로 프롬프트를 따옴표로 감싸십시오.

### 웹 및 파일 응답 렌더링

backend는 이벤트가 result, SSE, pending, multilog handler를 거치는 동안 `[SEND_FILE:...]` marker를 보존하므로, 전달 메타데이터를 채널 소비자가 계속 사용할 수 있습니다. 웹 대시보드는 메시지 텍스트를 렌더링할 때만 이 marker를 제거하므로, 사용자는 내부 전송 marker 없이 응답 본문을 봅니다. Telegram과 Discord는 보내기 전에 표시된 각 파일을 `read_files`와 같은 읽기 규칙으로 확인하며, 허용되지 않는 파일은 보내지 않고 메시지의 안내로 대체합니다.

웹 채팅은 응답을 rich markdown으로 렌더링합니다. ```` ```chartjs ```` 블록은 차트(bar, line, pie, doughnut, radar, polarArea, scatter, bubble)로, ```` ```mermaid ```` 블록은 다이어그램(flowchart, sequenceDiagram, stateDiagram-v2, classDiagram, erDiagram, gantt, timeline)으로 바뀌고, ```` ```math ```` 블록과 inline `$...$`는 KaTeX로 렌더링되며, 그 밖의 코드 블록은 문법 강조됩니다. 파싱에 실패한 블록은 대신 소스를 표시합니다. Telegram과 Discord는 일반 markdown만 받습니다. 웹 채팅은 모델과 reasoning 선택을 브라우저 쿠키(`agenvoy_model`, `agenvoy_reasoning`)에 보관하고 각 `/v1/send`와 함께 보내며, 세션에는 절대 기록하지 않습니다. 로드할 때는 쿠키에 아직 사용 가능한 값이 없으면 세션의 기본값을 표시합니다. 파일 미리 보기 헤더에는 자물쇠 토글(상태는 쿠키에 저장)이 있어 켜면 미리 보기에서만 민감한 파일 읽기를 허용하며 다른 파일 경로는 계속 차단됩니다.

Monitor, Config, Features는 독립된 페이지입니다. `/monitor/<tab>`(`usage`, `history`, `lessons`, `details`, `daemon`), `/config/<tab>`(`model`, `connector`, `keychain`, `system`), `/features/<tab>`(`roles`, `schedule`, `tools`, `skills`, `hooks`)이며, `/monitor`, `/config`, `/features`와 알 수 없는 탭은 그룹의 첫 번째 탭으로 redirect(302)됩니다.

Web UI 텍스트는 `GET /v1/i18n`을 통해 `configs/jsons/locale/i18n/<lang>.json`(16개 언어)에서 가져옵니다. 서드파티 스크립트, 스타일, 폰트는 `page/vendor.json`에 나열되어 있으며 버전마다 한 번 `~/.config/agenvoy/vendor`로 다운로드됩니다. 각 다운로드는 `sha384`와 일치해야 하며, 불일치하면 그 파일을 쓰지 않고 동기화를 중단합니다.

v1.3.4 인터페이스 개편은 [Web UI 비교](diff/README.md)에서 페이지별로 비교합니다.

### 로컬 HTTP API

daemon은 `127.0.0.1:17989`와 `[::1]:17989`에서 수신합니다(`lan_access_enabled`가 켜져 있는 동안에는 LAN 주소도 포함). 포트는 고정되어 있으며 설정할 수 없습니다.

```bash
curl --fail-with-body -sS \
  -H 'Content-Type: application/json' \
  -d '{"content":"List the available tools","persist":false}' \
  http://127.0.0.1:17989/v1/send
```

### MCP 서버 모드

stdin이 터미널이 아니면 `agen`은 stdin/stdout으로 줄 단위 구분 JSON-RPC를 제공합니다.

```bash
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' \
  | agen
```

지원 메서드: `initialize`, `notifications/initialized`, `notifications/cancelled`, `tools/list`, `tools/call`, `ping`.

## CLI 레퍼런스

| 명령 | 구문 | 설명 |
| --- | --- | --- |
| TUI | `agen` | 대화형 TUI를 열고 로컬 daemon에 연결합니다. |
| Stop | `agen stop` | daemon을 중지합니다. |
| Update | `agen update` | 바이너리에 내장된 업데이트 스크립트를 실행합니다. 남아 있는 `/usr/local/bin/agen`도 제거하고(필요하면 `sudo`), 로그인 시 시작 설정을 `~/.local/bin/agen`으로 바꿉니다. LAN 빌드는 `-lan` 릴리스를 내려받으므로 업데이트 후에도 LAN 빌드로 유지됩니다. |
| Prompt | `agen -p <prompt> [flags]` | 이 프로세스에서 프롬프트 하나를 실행하고 응답을 출력합니다([단발성 프롬프트](#단발성-프롬프트) 참조). |
| Daemon | `agen --daemon` | daemon을 직접 시작합니다. |
| MCP server | TTY가 아닌 stdin으로 `agen` 실행 | 표준 I/O로 MCP JSON-RPC를 제공합니다. |

## HTTP API 레퍼런스

daemon은 loopback(`127.0.0.1`과 `[::1]`)에 bind하며 read-header timeout은 10초입니다. 모든 경로는 먼저 `Host`를 검사합니다. `localhost`, `127.0.0.1`, `::1`(포트 무관)만 통과하고 그 밖은 403을 받으므로, DNS rebinding 페이지는 자신의 도메인을 통해 API에 접근할 수 없습니다. **local**로 표시된 endpoint는 추가로 요청이 `127.0.0.1`/`::1`에서 시작되어야 합니다(`localhostOnly()` guard). 이들은 자격 증명, config 파일, 프로세스 생명 주기를 관리하며 원격 client가 아닌 같은 머신의 대시보드용입니다. loopback이 아닌 `Origin` header를 가진 `POST`, `PUT`, `PATCH`, `DELETE`는 403으로 거부되며, `/v1/send`는 `Content-Type: application/json`만 받으므로(그 밖은 415), 웹 페이지가 form이나 `text/plain` 요청으로 run을 일으킬 수 없습니다.

LAN 접근은 LAN 빌드(build tag `lan`), 즉 `make app ENABLE_LAN=1`, `make dev` 또는 이름이 `-lan`으로 끝나는 릴리스 아카이브에만 컴파일됩니다. 기본 빌드는 LAN에서 절대 수신하지 않으며, TUI와 Web UI에서 설정을 숨기고, `POST /v1/config/security`의 `lan_access`에 403으로 응답합니다. LAN 빌드에서 `lan_access_enabled`를 켜면(`/config` → **LAN access**, 기본값 꺼짐. daemon이 재시작 없이 변경을 적용) daemon은 각 사설 또는 IPv4 link-local 인터페이스 주소의 `17989` 포트에서도 수신하며, `Host`, `Origin`, **local** guard는 해당 인터페이스 서브넷 안의 IP literal도 받습니다(도메인 이름은 절대 받지 않음). 그러면 그 네트워크의 모든 기기가 비밀번호 없이 **local** endpoint를 포함한 API를 사용할 수 있으므로, 짧게 사용할 때만 켜십시오. 연결할 수 있는 기기를 제한하려면 `lan_allowlist`를 설정합니다(`/config` → **LAN allowlist** 또는 Web UI의 **Config › System › LAN 허용 목록**). 목록에 없는 다른 주소의 요청은 어떤 route든 403을 받습니다. 제한된 확인(`password`) 승인은 여전히 이 머신에서만 받습니다.

**Agent 실행**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `POST` | `/v1/send` | agent 요청 실행: `{content, stream?, session_id?, persist?, model?, reasoning?, work_dir?, skill?, rule?, task_hash?, exclude_tools?, enable_edit?, enable_markdown?, mode?}`. `model`과 `reasoning`은 이 요청에만 적용되며 세션 기본값을 절대 바꾸지 않음. `model`을 생략하면 세션 모델을 사용하고, `auto`는 세션이 고정되어 있어도 dispatcher를 실행하며, `reasoning`을 생략하면 세션 수준을 사용. `stream:true`는 SSE 이벤트를 반환. `rule`은 추가 system 지시를 더함. `task_hash`는 아직 백그라운드 job이 있는 동안 그 pending 작업을 재개. `session_id`가 없으면 `temp-` 세션(`persist:true`이면 `chat-`)을 만들며, 그 세션이 이미 실행 중이면 content를 steer로 보내고 응답은 `{session_id}`. `content`가 비어 있으면 400. `enable_edit`를 설정했거나 웹 확인 listener가 없는 요청은 auto mode로 실행: 아무것도 묻지 않고, `enable_edit:true`(쓰기와 읽기 전용이 아닌 명령)가 아니면 읽기 전용이며, `mode:2`가 아니면 sandbox 안에 머물고(`$HOME` 밖의 경로, `sudo`, `sandbox:false`는 거부), `ask_user`, `store_secret`, 백그라운드 도구가 없으며, 세션의 경로 허가를 비운 상태로 시작. 차단된 호출은 무엇이 허용하게 하는지 반환. `mode`는 [권한 모드](#권한-모드)를 선택: `0` safe(기본값), `1` auto, `2` trust이며 그 밖의 값은 400. `enable_sandbox`는 더 이상 받지 않음. `mode:2` 외에 sandbox를 벗어날 수 있는 것은 터미널의 `agen -p --skip-sandbox`뿐. `mode:2`는 `sandbox:false`를 포함한 모든 확인을 건너뛰며, loopback에 닿는 프로그램이면 sandbox 안의 hook, script tool, `network: true` 명령을 포함해 누구나 보낼 수 있음. `enable_markdown:false`(기본값 `true`)는 markdown 문법 없는 일반 텍스트 응답을 요청 |
| `GET` | `/v1/info/version` | 컴파일 시 기록된 빌드 버전(`{version, dev}`). tag 없는 빌드면 `dev`가 true. |
| `GET` | `/v1/i18n` | Web UI 사전, `{lang, dict}`. 언어는 `reply_lang`을 따르며, `auto`이면 `?lang=`(브라우저 언어, 비었거나 알 수 없으면 `en`)에서 정함. 해당 언어에 없는 key는 영어로 fallback. |
| `GET` | `/v1/log` | SSE stream. query가 없으면 daemon `slog` 레코드만 전달(`source`를 수준으로 하는 `EventDaemonLog` frame). TUI header가 표시하는 것과 같은 피드이며 새 채팅 인증 코드도 포함하므로, daemon frame은 loopback 호출자에게만 붙음. `?sessions=a,b`는 같은 연결에 해당 세션의 이벤트를 추가하고, `replay=0`은 backlog를 건너뛰며, `daemon=0`은 daemon frame을 뺌. 원격 호출자는 `sessions`를 반드시 전달해야 함. 세션 이벤트는 backend가 포맷한 텍스트를 담음: `trace`(thinking 또는 도구 호출 줄), `tool_display`(도구 호출과 확인용), 확인의 경우 `confirm_title`, `restricted_lines`, `restricted_note`. 따라서 모든 화면이 같은 문구를 표시. |
| `GET` | `/v1/voice/live` | **local** — Gemini Live 실시간 음성으로의 WebSocket relay(`GEMINI_API_KEY` 필요, 없으면 code 4401로 닫힘). 모델은 `send_to_chat`, `read_history`, `read_task`를 통해 main 대화와 상호작용할 수 있음. |
| `GET` | `/v1/mcp/tools` | 연결된 MCP server에서 등록된 도구(`mcp__*`) 나열. |

**모델**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/models` | 등록된 모델 나열(`auto`를 포함한 `{"models": [...]}` 배열). |
| `POST` `DELETE` | `/v1/models` `/v1/models/*name` | **local** — `POST`는 `{prefix, models}`를 받아 그 prefix의 등록 모델을 `models` 전체 집합으로 교체(나열되지 않은 모델은 제거)하고 `{ok, added, removed}`를 반환. `prefix`는 `GET /v1/providers`의 provider id 또는 로컬 / 사용자 지정 endpoint 이름(`ollama`, `llama.cpp`, 또는 `POST /v1/provider/compat/key`로 기록한 것). `DELETE`는 모델 하나를 제거하며, 존재하지 않으면 404를 반환하고, 그 모델을 쓰는 세션을 `auto`로 재설정. |
| `GET` `POST` | `/v1/model` | **local** — 모델 라우팅: `dispatcher`, `summary`, `image`, `decision`, `stt`, `tts`. 읽을 때는 `image_options`, `image_providers`, `decision_options`, `audio_providers`도 반환. `dispatcher`와 `summary`는 등록된 모델(`prefix@model`)을 지정. `image`는 provider endpoint(`openai`, `codex`, `xai`, `grok`, `gemini`, `openrouter`)를 지정하는데, 각 provider의 이미지 모델이 `go-llm-router` 안에 고정되어 있기 때문. `decision`은 `decision_options`의 모델을 지정. `stt`와 `tts`는 `GET /v1/model/audio`가 제공하는 각 선택지의 모델을 지정. `POST`는 부분 갱신: 생략(또는 `null`)한 필드는 그대로, `""`는 해제, `off`는 `image`만 해제. 알 수 없는 모델, provider, 사용할 수 없는 오디오 모델은 거부되며 아무것도 기록되지 않음. `dispatcher_beta`는 boolean이며, decision 모델이 설정되지 않은 상태에서 `true`로 설정하면 400. 두 동사 모두 같은 객체를 반환. |
| `GET` | `/v1/model/audio` | **local** — 설정된 OpenAI, Gemini, OpenRouter provider에서 도출한 사용 가능한 `stt_options`와 `tts_options` 나열. 각 목록은 15분 동안 캐시. |
| `GET` `POST` | `/v1/model/priority` | **local** — 등록된 모델 읽기 / 재정렬. 순서가 fallback 우선순위를 결정. 선택된 모델이 실패하면 `pass`를 제외한 다른 모든 항목을 위에서 아래로 시도하며, 마지막 `pass`가 아닌 항목이 최후의 방어선. `GET`은 `tiers`(`{model: tier}`)와 `tier_options`(`[{tier, detail}]`, 빈 tier가 먼저)도 반환. `POST` `{models}`는 나열한 이름을 그 순서대로 앞으로 옮기고 나머지는 그 뒤에 유지. 알 수 없는 이름은 400. |
| `POST` | `/v1/model/tier` | **local** — `{model, tier}`로 모델 하나의 tier(`S` `A` `B` `C` `pass`)를 설정. `""`는 해제. 등록되지 않은 모델이나 알 수 없는 tier는 400. |

**세션**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/sessions` | 세션과 상태 나열. `?filter=all\|active\|permanent\|temporary`로 범위를 좁힘. |
| `GET` | `/v1/usage` | **local** — 세션 전체의 24h/7d/28d 총 token 사용량. 각 모델별 항목에는 `elapsed_ms`(합산된 모델 전송 시간)와 `output_tps`(초당 출력 token, 전송 시간이 측정된 행만 계산)도 포함. |
| `POST` | `/v1/session` | **local** — 세션 생성. `{prefix}` 기본값은 `cli-`. |
| `GET` `POST` `DELETE` | `/v1/session/:id` | **local** — 세션 하나의 전체 상태: `id`, `self_id`, `name`, `role`(이전 client를 위해 `rule`로도 반환), `state`, `model`, `reasoning`, `levels`, `count`. `POST`는 부분 갱신 — `self_id` / `name` / `role`(레거시 `rule`도 허용) / `model` / `reasoning`은 모두 선택이며 생략(또는 `null`)한 필드는 그대로. `model: ""`는 `auto`로 재설정, `reasoning`은 `auto`로 시작하는 `levels` 중 하나여야 함. `GET`과 `POST`는 같은 객체를 반환. 중복된 `self_id`는 409. `DELETE`는 세션 디렉터리, 기록, 상태, vector를 제거. `GET`은 `?chat=1`로 원시 action log를 `chat` 아래에 붙이고, `?usage=1`로 24h/7d/28d 모델별 token 사용량을 `usage` 아래에 붙임(TUI `/usage` 화면과 같은 집계, `elapsed_ms`와 `output_tps` 포함). 로그가 클 수 있으므로 둘 다 기본값은 꺼짐. |
| `GET` | `/v1/session/:id/task` | 재개 가능한 pending(`ask_user`/confirm) 작업 나열. run이 아직 살아 있는 작업은 제외 — run은 ToriiDB의 `action:<session_id>:<task_hash>`를 60s TTL로 55s마다 갱신하므로, 닫힌 창이나 종료된 프로세스가 남긴 작업은 1분 안에 여기에 다시 나타남. |
| `GET` | `/v1/session/:id/task/:task_hash/questions` | pending 작업의 질문 가져오기. |
| `POST` | `/v1/session/:id/task/:task_hash/resume` | pending 작업에 응답하고 재개. |
| `DELETE` | `/v1/session/:id/task/:task_hash` | 응답하지 않고 pending 작업 폐기. |
| `POST` | `/v1/session/:id/cancel/:task_hash` | 실행 중인 작업 하나를 사용자 취소로 취소하고 pending 항목도 폐기하며 `{ok, cancelled:true}` 반환. 그 hash가 이 프로세스에서 실행 중이 아니어도 200 `{ok, cancelled:false, stale:true}`를 반환하고 그 세션에 cancel 이벤트를 발행. |
| `POST` | `/v1/session/:id/confirm/:confirm_hash` | 대기 중인 도구 확인 처리: `{approve, remember?, allow_turn?, abort?, cancel?, reason?, password?}`. `abort`는 작업을 중지하고 pending 항목을 유지, `cancel`은 중지하고 항목을 삭제, `approve: false`와 함께 보낸 `reason`은 agent에게 전달. 제한된 경로, `sudo` 명령, `sandbox: false` 명령의 승인은 `password`가 필요하며 이 머신에서만 받고(그 밖은 403), 시스템 비밀번호가 틀리면 401. 확인이 이미 처리되었거나 만료되었으면 410. |
| `POST` | `/v1/session/:id/memory` | **local** — `action`으로 고르는 세션 메모리 작업 하나: `summary`는 rolling summary를 다시 만들고 `count`를 반환, `compact`는 오래된 메시지를 버리고 `removed`를 반환, `reset`은 대화를 지우고 `removed`를 반환하며 `mode`가 필요 — `summary`는 rolling summary를 유지(요약을 만들 수 없으면 중단하므로 context가 손실되지 않음), `all`은 요약까지 삭제. 세션이 없으면 404, 유효하지 않은 `action` / `mode`는 400. |
| `POST` | `/v1/session/:id/followup` | **local** — 대화에서 follow-up 제안 `suggests`를 생성하고, 세션에 아직 제목이 없으면 `title`도 생성해 저장. `{title, suggests}` 반환. 기록이 없으면 빈 값, 세션이 없으면 404. |
| `GET` | `/v1/session/:id/task/history` | **local** — 이 세션의 완료된 작업, 최신순: 행마다 `{task_hash, end_at, objective, model, reasoning}`. `?keyword=`는 objective와 기록된 action 텍스트로 필터링. |
| `GET` | `/v1/session/:id/task/:task_hash/history` | **local** — 완료된 작업 하나의 전체 action 기록을 `content` 아래의 JSON 문자열로 반환. 그 hash에 기록이 없으면 404. |

**채널**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/channel` | **local** — 모든 채널 정보를 한 객체로 읽음: `telegram`과 `discord`는 각각 `{enabled, username, has_token}`, `admin`은 `{channel, authorized, chats:[{value,type,id,name}]}`. `chats`는 `.telegram` / `.discord` 인증 파일에서 가져오며(tg 먼저, 그다음 dc) 각 `value`는 그대로 다시 POST할 수 있음. `authorized`는 현재 relay 대상이 아직 그 목록에 있는지 표시(직접 입력한 ID는 `false`). |
| `POST` | `/v1/channel/telegram` `/v1/channel/discord` | **local** — `{action:"enable"\|"disable", token?}`. disable은 keychain에서 token을 삭제하고 username을 지움. enable은 token을 저장하고 config 플래그만 전환. TUI가 하는 `GetMe` 검증은 의도적으로 건너뜀. daemon의 기존 config 파일 watcher가 이미 bot을 재연결하고 username을 채우기 때문. |
| `GET` | `/v1/channel/:channel/chats` | **local** — `telegram` / `discord`의 인증을 마친 채팅을 `{chats:[{value,type,id,name}]}`로 반환하며 `.telegram` / `.discord` 인증 파일에서 읽음. 알 수 없는 채널은 400. bot이 실행 중일 때만 의미가 있으므로 `GET /v1/channel`이 `enabled`를 보고한 후 요청. |
| `DELETE` | `/v1/channel/:channel/chat` | **local** — `{id}`. 그 인증 파일에서 채팅 하나를 삭제. 그 채팅은 다시 인증해야 bot이 응답. id가 목록에 없으면 404. |
| `POST` | `/v1/channel/admin` | **local** — `{value:"tg@<chatID>"\|"dc@<channelID>"\|""}`. 새 채팅 인증 코드를 relay할 곳을 설정. 빈 문자열은 해제. `value`는 필수(생략하면 400이므로 빈 body로 설정이 조용히 해제되지 않음). 형식만 검증 — 인증 목록에 없는 ID면 `NotifyAdminCode`가 경고를 로그에 남기고 코드를 로그에만 기록. |

**파일 및 자격 증명**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/file` | **local** — home 안의 파일 읽기. 금지 경로와 민감 경로는 403을 반환하며 이를 해제하는 파라미터는 없음(`allow_sensitive` Removed in v1.6.11; `PUT` Removed in v1.3.15). |
| `GET` | `/v1/file/open` | **loopback only**(LAN 거부. `Sec-Fetch-Site`가 `same-origin` 또는 `none`이 아니면 거부) — home 안에 있어야 하는 `?path=` 파일을 OS 기본 handler로 염. `reveal=true`이거나 민감 경로이면 대신 상위 폴더를 염(디렉터리는 그대로 염). 금지 경로는 403. URL은 받지 않음. |
| `GET` | `/v1/file/locate` | **local** — 파일 이름만으로 후보 경로 찾기(`name`, 선택 필터 `dir=1`, `child`, `size`, `mtime`). |
| `GET` | `/v1/workdir` | **local** — 작업 디렉터리(`?path=`)를 해석하고 검증해 절대 경로를 반환. |
| `DELETE` | `/v1/key` | **local** — keychain에서 자격 증명 하나(`?key=`)를 삭제하고 기록된 key 목록에서 제거. 읽기용 대응 endpoint는 없음: 자격 증명은 쓰기와 이름 나열만 가능. |
| `GET` `POST` | `/v1/keys` | **local** — 기록된 자격 증명 이름을 나열하거나 하나(`{key, value}`)를 keychain에 저장. |

**Provider**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/providers` | **local** — provider와 사용 가능한 작업 나열. |
| `GET` | `/v1/providers/quota` | **local** — `claude-code`(`claude -p /usage`에서 파싱, API 호출 없음), `agy`와 `agy-claude`(Antigravity의 Gemini 및 그 밖의 모델 그룹, `agy -p /usage`에서 파싱), `codex`, `grok`, `copilot`의 남은 quota와 `openrouter`, `deepseek`의 남은 크레딧을 `{quota:{<id>:{remaining:{five_hour?,week?,total?,balance?}}}}`로 반환하며 10s 상한으로 병렬 조회. 성공한 읽기는 ToriiDB에 3분 동안 캐시되며 `cached:true`로 표시되어 반환. `?refresh=1`은 캐시를 버리고 다시 읽으며, key를 저장하거나 OAuth 로그인을 마치면 그 provider 항목이 자동으로 삭제됨. 읽을 수 없는 provider는 `remaining` 대신 `error`를 반환하며 캐시되지 않음. |
| `GET` | `/v1/model/quota?model=<name>` | **local** — 모델 하나의 provider에 대한 최신 남은 quota를 호출마다 새로 조회(15s timeout): `{"quota":"61%/40%"}`(5h / 주간 / 전체 비율을 `/`로 연결. 잔액형 provider는 `$12.34`처럼 표시), provider가 제공하지 않으면 `""`. 웹 채팅이 각 completion 후 호출. |
| `POST` | `/v1/provider/:provider/key` | **local** — API key 설정. 그 밖의 provider는 `{api_key}`를 받아 `<PROVIDER>_API_KEY`로 저장. `cloudflare`는 `account_id`도 필요(`gateway_id`는 선택). `compat`의 body는 `{name, url, api_key?}`: URL은 `compats` 아래에 기록되고, key가 주어지면 `COMPAT_<NAME>_API_KEY`로 저장. API key를 받지 않는 provider는 400. |
| `GET` | `/v1/provider/:provider/oauth` | **local** — SSE OAuth 로그인(`Sec-Fetch-Site`가 `same-origin`, `none` 이외이면 거부): `copilot`은 device code 사용(`{url, user_code}` 전송). `codex`는 브라우저 `{url}`과, 병렬 device-code 로그인에서 `{device_url, user_code}`를 전송. `grok`은 브라우저 `{url}` 전송. `claude-code`와 `agy`는 실행 파일만 확인. `{done, ok, error?}`로 끝남. OAuth가 없는 provider는 400. |
| `POST` | `/v1/provider/:provider/oauth/code` | **local** — `{code}`, `grok` 전용. 브라우저가 loopback listener에 접근할 수 없을 때 xAI가 보여 주는 code 또는 callback URL로 대기 중인 로그인을 마무리. 그 밖의 provider, 빈 code, 검사에 실패한 code는 400. |
| `DELETE` | `/v1/provider/:provider/oauth` | **local** — 저장된 provider 로그인 해제(`codex`, `copilot`, `grok`). token key는 OAuth 라이브러리 소유(`CODEX_OAUTH_TOKEN`과 각 레거시 이름)이므로 `DELETE /v1/key`가 아니라 라이브러리 자체의 `ClearToken`을 거침. |
| `GET` | `/v1/provider/:provider/models` | **local** — provider의 자격 증명으로 공식 endpoint에서 사용 가능한 모델을 나열(`claude-code`와 `agy`는 로컬 CLI를 통해)하고 `{models, windows}`를 반환. `windows`는 `llm-io.agenvoy.com`에서 해석한 모델 id → `{in, out}` context 크기 map이며 카탈로그에 없는 모델은 생략. 로컬 / 사용자 지정 endpoint 이름(`ollama`, `llama.cpp`, 또는 기록된 것)이면 endpoint의 `GET /models`에 질의. upstream 실패 시 502, 모델을 나열할 수 없는 provider는 400. 목록은 15분 동안 캐시. |
| `GET` | `/v1/provider/:provider/console` | **local** — provider console로 redirect(302): API key는 `?page=key`, 구독은 `plan`. provider에 구독 페이지가 있으면 기본값 `plan`, 없으면 `key`. 그 페이지가 없으면 404. |

**MCP**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` `POST` | `/v1/mcp` | **local** — MCP server 나열/추가. `GET`은 HTTP server에 대해 이미 token을 가진 것이 어느 것인지 알려 주는 `oauth: {name: bool}`도 반환. |
| `POST` | `/v1/mcp/remove` | **local** — MCP server 제거. |
| `GET` | `/v1/mcp/status` | **local** — server별 연결 상태. |
| `POST` | `/v1/mcp/reconnect` | **local** — 모든 MCP client를 재연결하고 도구를 다시 등록. |
| `GET` | `/v1/mcp/oauth?name=X` | **local** — HTTP MCP server 하나에 대한 SSE OAuth 로그인(`Sec-Fetch-Site`가 `same-origin`, `none` 이외이면 거부). `/v1/provider/:provider/oauth`와 같은 방식: 브라우저용 `{"url":...}`를 보낸 다음 `{"done":true,"ok":...}`를 보냄(로그인 후 재연결이 실패하면 `reconnect_error` 추가). 10분 후 또는 client 연결이 끊기면 timeout. |
| `POST` | `/v1/mcp/oauth/callback` | **local** — `{name, url}`. 브라우저가 `localhost:17988`의 daemon loopback listener에 접근할 수 없을 때 redirect URL을 되돌려 줌. code는 URL의 query에서 파싱. 그 server를 기다리는 로그인이 없으면 400. |
| `POST` | `/v1/mcp/oauth/client` | **local** — `{name, client_id, client_secret?, redirect_uri?}`. 동적 등록을 거부하는 server를 위해 사전 등록된 OAuth client를 저장. `redirect_uri` 기본값은 `http://localhost:17988/callback`이며 provider console과 정확히 일치해야 함. 기존 token을 먼저 지움. |
| `DELETE` | `/v1/mcp/oauth` | **local** — `{name}`. 그 server의 저장된 token과 client 등록을 모두 지움. |
| `GET`        | `/v1/mcp/connectors`     | **local** — 프리셋 connector 목록: `{connectors:[{name, label, description, url, added, oauth, needs_secret}]}`. `oauth`는 추가된 항목이 이미 token을 가지고 있는지 여부. |
| `POST`       | `/v1/mcp/connector`      | **local** — `{name, client_secret?}`. 이름으로 프리셋 connector를 추가(알 수 없는 이름은 404, 같은 이름의 server가 있으면 409). `client_secret`은 `needs_secret`이 true일 때만 필요. 이후 OAuth 로그인은 `/v1/mcp/oauth`로 진행. |
| `POST`       | `/v1/mcp/connector/remove` | **local** — `{name}`. connector를 제거하고 연결을 끊으며 OAuth 자격 증명을 지움. |

**규칙, 도구 및 skill**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/roles` | **local** — `prompts/` 아래 `.md` 파일로 저장된 세션 프롬프트 역할 나열. payload는 이를 `roles` 아래에, 이전 client를 위해 `rules` 아래에도 담음. |
| `GET` | `/v1/role/*name` | **local** — 역할 하나 읽기. |
| `POST` `PATCH` `DELETE` | `/v1/role` | **local** — 역할 생성 / 갱신(선택적 `rename` 포함) / 삭제. |
| `GET` | `/v1/tools` | **local** — `~/.config/agenvoy/tools/script` 아래와 내장(`tools/.system`) script tool을 `{tools:[{name, description, allowed, always_allow, files}], allow_path}`로 반환. `files`는 각 도구의 파일 경로를 나열하고, `allowed`는 도구가 `allow_tool`에 있거나 `tool.json`에 `always_allow`가 설정되어 있으면 true이며, `allow_path`는 `allow_tool` 파일. |
| `GET` | `/v1/tool/*name` | **local** — script tool 하나(`script_<name>`)를 `{name, description, path, allowed, always_allow, files:[{path, content}]}`로 반환하며 `tool.json`이 먼저. dotfile, symlink, 거부 또는 민감 경로, UTF-8이 아닌 파일, 1 MiB 초과 파일은 제외. 이름이 없으면 400, 알 수 없는 도구는 404. |
| `POST` | `/v1/tool/allow` | **local** — `{name}`으로 script tool 하나를 `allow_tool`에서 전환하고 `{ok, allowed}`를 반환. 알 수 없는 도구는 404, `tool.json`에 `always_allow`가 설정되어 있으면 409. |
| `GET` | `/v1/skills` | **local** — 설치된 skill 나열. |
| `GET` | `/v1/skill/*name` | **local** — 설치된 skill 하나 읽기. |
| `DELETE` | `/v1/skill` | **local** — 설치된 skill 하나 제거. |
| `GET` | `/v1/hooks` | **local** — 일곱 가지 hook state 전체를 `{name, label, files}`로 반환. `files`는 `path`, `exists`, `primary`(실제로 실행되는 것)를 가진 `py`와 `js` 항목을 담음. |
| `GET` | `/v1/hook/*name` | **local** — 각 파일의 `content`를 포함한 state 하나. 아직 없는 파일은 데모 스크립트를 담음. 알 수 없는 state는 404. |
| `PUT` | `/v1/hook` | **local** — `{name, ext, content}`로 `~/.config/agenvoy/hooks/<name>.<ext>`를 씀. 알 수 없는 state나 확장자, 또는 빈 `content`는 400. |
| `DELETE` | `/v1/hook` | **local** — `{name, ext}`로 그 스크립트를 `hooks/.Trash`로 이동. 존재하지 않으면 404. |

**자동화**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/schedule` | **local** — cron 항목과 일회성 작업을 하나의 `schedules` 배열로 나열하며 각각 `type=cron\|task`와 `trusted`로 표시. `?type=`으로 하나로 좁힘. |
| `GET` | `/v1/schedule/*skill` | **local** — scheduler skill을 `name` / `body`(frontmatter를 포함한 원본 SKILL.md) / `files`(폴더 안의 그 밖의 파일)로 읽음. |
| `POST` `PATCH` | `/v1/schedule` | **local** — `name` / `content`로 scheduler skill을 생성/갱신하고(자체 frontmatter를 가진 `content`는 그대로 기록, 그렇지 않으면 frontmatter를 서버 측에서 구성) 전체 항목 집합을 `type=cron\|task`에 다시 bind. type을 바꾸면 skill이 다른 type 아래에 갖고 있던 항목은 버림. |
| `DELETE` | `/v1/schedule` | **local** — skill의 항목 삭제(`type`은 하나로 좁히며, 생략하면 둘 다 제거). 다른 무엇도 bind하지 않으면 skill을 휴지통으로 이동. |
| `POST` | `/v1/schedule/run` | **local** — 일정을 즉시 실행(`202 Accepted`). |

생성과 갱신은 `{type, name, content, expressions[], session_id?}`를 받습니다. `name`은 `[A-Za-z0-9_-]{1,64}`와 일치해야 하며, `expressions`는 `type=cron`이면 cron 문자열을, `type=task`이면 미래 시점을 담습니다. `POST`는 이름이 중복되면 409, `PATCH`는 찾지 못하면 404를 반환합니다. `DELETE`는 `{skill, type?}`을 받아 제거된 항목이 없으면 404를, 그렇지 않으면 `{removed, trashed}`를 반환합니다. `run`은 `{session_id, skill}`을 받습니다.

**Allowlist**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` `POST` | `/v1/allowlist` | **local** — 두 allowlist를 한 객체(`skill`과 `tool`)로 반환. skill 블록은 전역 `trust_skill`에서 온 `{skills, allowed, source}`. `GET`은 `?prefix=`로 tool 블록을 좁힘. `POST`는 skill 하나를 전환하는 `{skill: {name}}`, 바인딩된 예약 작업의 신뢰를 전환하는 `{schedule: {name}}` 및/또는 그 prefix의 자동 승인 항목만 교체하는 `{tool: {prefix, entries}}`를 받으므로(TUI의 `/mcp` → tools와 같은 호출) 관련 없는 규칙은 유지됨. 모든 항목은 `prefix`로 시작해야 하며, `prefix*`는 나머지를 하나로 합침. 생략한 블록은 그대로. |

**설정**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` `POST` | `/v1/config/startup` | **local** — 로그인 시 실행 읽기/설정. `POST` `{enable}`은 launchd agent(macOS) 또는 systemd user unit(Linux)을 쓰거나 제거하며, 실행 중인 daemon을 시작하거나 중지하지 않고 다음 로그인 때 적용. 두 동사 모두 `enabled`(설정값, 변경될 때마다 `config.json`의 `startup` 아래에 기록)와 `installed`(unit 파일이 지금 실제로 디스크에 있는지)로 응답 — unit이 Agenvoy 밖에서 제거되었으면 둘이 다름. |
| `GET` `POST` | `/v1/config/system` | **local** — System 탭 읽기/설정. `GET`은 `{reply_lang, languages:[{code,label}]}`를 반환하며 `languages`는 `auto`가 맨 앞인 select 선택지. `POST` `{reply_lang}`는 알려진 code를 정규화해 `config.json`에 쓰고 실행 중인 daemon에 즉시 적용. 빈 문자열은 `auto`, 알 수 없는 값은 적힌 그대로 유지되어 언어 이름으로 모델에 전달. |
| `GET` | `/v1/config/reply_lang` | **local** — 설정된 응답 언어의 읽기 전용 view로, 프롬프트용 형태. `{reply_lang, name, directive}`를 반환: `reply_lang`은 저장된 code, `name`은 사람이 읽을 수 있는 언어 이름(`auto`이면 빈 값), `directive`는 지역별 표현 메모를 포함한 완성된 지시 문장(`auto`이면 빈 값으로, 각 메시지의 언어를 따른다는 뜻). 값은 `POST /v1/config/system`으로 설정. |
| `GET` `POST` | `/v1/config/output_dir` | **local** — `output_dir` 읽기/설정. `GET`은 `{output_dir, resolved}`를 반환하며 `resolved`는 실제로 사용 중인 디렉터리. `POST` `{output_dir}`는 `~`를 확장하고 디렉터리를 만들고 `config.json`에 쓴 뒤 실행 중인 daemon에 즉시 적용하며 `{ok, output_dir, resolved}`로 응답. 빈 문자열은 기본값을 복원하고, 만들 수 없는 경로는 400. |
| `GET` `POST` | `/v1/config/official_guide` | **local** — 공식 모델 가이드 주입 여부 읽기/설정(기본값 꺼짐). `GET`은 `{enabled}`를 반환. `POST` `{enable}`은 `config.json`에 `official_guide_enabled`를 씀. |
| `GET` `POST` | `/v1/config/skill_source` | **local** — 외부 skill source 읽기/설정. `GET`은 `{sources, disabled}`를 반환. `POST` `{disabled:[...]}`. 알 수 없는 source는 400이며, 저장 후 skill을 다시 스캔. |
| `GET` `POST` | `/v1/config/security` | **local** — Security 스위치 읽기/설정. `GET`은 `{command_network, hook_network, lan_access, lan_available, lan_allowlist}`를 반환(`true`는 네트워크 허용 / LAN 켜짐. `lan_available`은 이 빌드에 LAN 접근이 컴파일되어 있는지이며, 없으면 `lan_access`는 항상 `false`). `POST`는 세 boolean과 `lan_allowlist`(IP 또는 CIDR 대역 배열) 중 아무것이나 받아 `config.json`에 `command_network_disabled`, `hook_network_disabled`, `lan_access_enabled`, `lan_allowlist`를 쓰고 `{ok}`를 반환. 아무것도 없는 body나 잘못된 목록 항목은 400, LAN 접근이 없는 빌드에서 `lan_access`나 `lan_allowlist`는 403. |
| `GET` `POST` | `/v1/config/computer_use` | **local** — `GET`은 `{supported, enabled, busy, step?, detail?, lines, elapsed, error?, grant_command?}`를 반환. `step`은 `download`, `install`, `connect` 중 하나, `lines`는 마지막 출력 8줄, `elapsed`는 초. `POST` `{enable:true}`는 CuaDriver가 없으면 설치한 뒤 `cua-driver` server를 등록·연결하는 백그라운드 작업(최대 10분)을 시작하고 같은 객체를 즉시 반환하며, 결과는 `GET`으로 폴링. `{enable:false}`는 제거하고 연결을 끊음. 지원하지 않는 플랫폼은 400, 다른 켜기/끄기가 진행 중이면 409. |
| `GET` `POST` | `/v1/config/ghidra` | **local** — App decompiler. 요청과 응답은 `computer_use`와 같음. `POST` `{enable:true}`는 Ghidra가 없으면 Homebrew로 설치하고(백그라운드, 최대 60분) `script_ghidra_analyze`를 추가. Linux에서 Homebrew 설치에 root 권한이 필요하면 body에 `password`도 있어야 하며, 없거나 틀리면 401과 `need_password: true`를 반환. `{enable:false}`는 도구를 제거하고 Ghidra는 유지. |
| `GET` | `/v1/system/update` | **local** — `{version, latest, update_available}`를 반환. `latest`는 GitHub의 latest-release redirect가 가리키는 tag이며, 둘이 다르면 `update_available`이 true. release를 확인할 수 없으면 `{version, error}`와 함께 502. |
| `POST` | `/v1/cmd/update` | **local** — `agen update`를 실행하는 터미널을 열고 202 `{status:"opened"}`를 반환(v1.5.1에서 `POST /v1/system/update`로부터 이동). macOS는 `osascript`로 Terminal.app, WSL은 `cmd.exe start wsl.exe`로 현재 distro, Linux는 사용 가능한 첫 터미널 에뮬레이터(`DISPLAY` 또는 `WAYLAND_DISPLAY` 필요, daemon에 없으면 systemd user 환경에서 가져옴). 업데이트가 실패하면 Enter를 누를 때까지 창이 열린 채로 유지. 터미널을 열 수 없으면 501 `[Unavailable] terminal` — `agen update`를 직접 실행. |

설정 경로는 실제로는 하나의 `GET` / `POST /v1/config/:target`입니다. 알 수 없는 target은 404 `{"error":"unknown config target"}`를 반환하며, `reply_lang`은 읽기 전용입니다.

**점검**

| 메서드 | 경로 | 설명 |
| --- | --- | --- |
| `GET` | `/v1/torii/error` | **local** — 도구 오류 메모리(웹 **Lessons** 탭) 읽기. `keyword`가 없으면 레코드를 나열하며 선택적으로 `tool`로 좁힘(`limit` 기본값 50). `keyword`가 있으면 agent가 사용하는 것과 같은 검색을 실행(`limit` 기본값 16). |
| `PATCH` | `/v1/torii/error` | **local** — `{id, action}`. lesson 하나의 action을 재작성. id가 더 이상 없으면 404. |
| `GET` | `/v1/daemon` | **local** — `daemon.log`의 최근 28일을 `content`로 반환하며 `from` / `to`(`yyyy-MM-dd-HH-mm`)와 `keyword`로 좁힘. |

## 도구 레퍼런스

35개의 도구가 등록되며(내부적으로 사용하는 `run_tool` 포함), `generate_image`, `generate_audio`, `find_chatbots`, `send_to_chatbot`은 전제 조건에 따라 run에 등록되거나 제외되고, auto mode에서는 `ask_user`와 `store_secret`이 빠집니다. 관련된 여러 동작을 다루는 도구는 별도의 이름으로 나누지 않고 `mode` 인수를 받습니다.

| 그룹 | 도구 | 용도 |
| --- | --- | --- |
| Tools | `find_tools` | 존재하는 것을 찾고 도구의 schema를 도구 출력으로 반환(`mode=search\|list`) |
| | `run_tool` | TurnContext 도구 목록의 도구를 이름과 args로 실행(먼저 `find_tools`로 schema를 가져옴). `claude-code`와 `agy` provider에는 제공되지 않음 |
|  | `write_tool` | `~/.config/agenvoy/tools/script` 아래 script tool의 `tool.json` / `script.py`를 생성, patch, 휴지통 이동(`mode=write\|patch\|remove`). 쓰거나 patch할 때마다 형식을 검사하고 모든 문제를 나열. `⏸ safe`에서는 확인 요청 |
|  | `test_script` | `.py` 또는 `.js` 스크립트 하나를 stdin JSON과 함께 sandbox에서 실행(60 s 제한)하고 stdout을 반환 — 적용 전 script tool의 `script.py`, 또는 hook 파일 |
| Skills | `run_skill` | 지정한 skill의 참고 자료를 턴에 로드 |
|  | `write_skill` | `~/.config/agenvoy/skills`를 변경하는 유일한 방법: skill 쓰기, patch, 휴지통 이동(`mode=write\|patch\|remove`), 또는 `SKILL.md`를 포함한 skill 디렉터리 전체를 다른 곳에서 바이너리 파일까지 복사(`mode=copy`. symlink와 민감 파일은 건너뛰고, 이미 있는 이름은 거부). `SKILL.md`를 쓰거나 patch, 복사하면 frontmatter를 검사하고 모든 문제를 나열. 신뢰된 skill을 변경하면 신뢰가 취소됨. `⏸ safe`에서는 확인 요청 |
| Hooks | `write_hook` | `~/.config/agenvoy/hooks/`의 hook 스크립트를 생성, patch, 휴지통 이동(`mode=write\|patch\|remove`). 쓰거나 patch할 때마다 형식을 검사. JavaScript를 요청하지 않으면 새 hook은 Python. `⏸ safe`에서는 확인 요청 |
| MCP | `write_mcp` | `~/.config/agenvoy/mcp.json`의 MCP server를 추가, patch, 제거, 재연결(`mode=add\|patch\|remove\|reconnect`). `command`(stdio, `args` / `env` 포함)와 `url`(HTTP, `headers` / `auth` 포함)은 함께 쓸 수 없고, 마스킹된 secret이 담긴 값은 거부되며, `remove`는 server의 OAuth token도 지움. `⏸ safe`에서는 확인 요청 |
| Scheduling | `find_schedules` | 이 세션의 일회성(`task`) 및 반복(`cron`) 실행을 나열(`target=task\|cron\|all`) |
|  | `write_schedule` | 실행을 새 시간으로 이동(`mode=patch`), 취소(`mode=remove`), 또는 scheduler skill을 시간에 바인딩(`mode=write`, `cron_generate` 흐름에서만); `target=task\|cron`. `⏸ safe`에서는 확인 요청 |
| Files | `find_files` | 디렉터리, 이름 패턴, 내용으로 찾기(`mode=list\|glob\|search`). glob은 최근 수정된 것부터 나열. search는 `offset`/`limit`(페이지당 256)로 페이지를 나누며, 일치하는 경로와 개수 및 처음 다섯 개의 일치 행(`output=files`) 또는 선택적 `context_lines`가 붙은 번호 매긴 일치 줄(`output=content`)을 반환. `multiline`은 regex가 여러 줄에 걸치게 함 |
| | `read_files` | 텍스트, PDF, DOCX, PPTX, CSV / TSV, 이미지, 오디오 / 비디오(대본으로 반환)를 일괄 읽기. 기본 2048줄이며, 잘린 텍스트 파일은 다음 `offset`으로 끝남. `lines`는 텍스트 파일의 주어진 행 양쪽으로 `context_lines`줄(기본 64)을 읽음. `full: true`는 decision 모델 필터링 없이 파일 전체를 반환. 한 호출에서 같은 경로를 반복할 수 있음 |
| | `write_file` | 파일 생성, 편집, 제거(`filename`과 `mode=write\|patch\|remove`는 필수. 파일 전체는 `write_content`에, 편집은 `patch_contents`에 넣음). 기존 파일을 덮어쓰거나 patch하려면 같은 run에서 앞서 `read_files`로 읽었어야 하며, 그 후 디스크의 파일이 변경되지 않았어야 함. `read_files` 행 범위 표시가 남아 있는 내용은 거부. `mode=remove`는 파일을 삭제하지 않고 옆으로 옮기며(`restore_file`로 복원) 항상 확인을 띄움. 여러 파일을 한 번에 처리하려면 `run_command` `rm`을 사용 |
|  | `restore_file` | 도구가 변경한 모든 파일의 기록된 버전(`mode=list\|read`), 또는 되돌리기(`mode=restore`): `list`의 `version`, 또는 작업이 건드린 모든 파일을 실행 전 상태로 되돌림(`task_id`, 선택적으로 `filename`으로 좁힘. `version`과 함께면 `filename`은 무시). `mode=restore`는 항상 확인을 띄움 |
| | `write_result` | 긴 결과물을 출력 디렉터리(`output_dir`. 기본값 `~/Downloads`, `~/Downloads`가 없으면 `~/.config/agenvoy/download`)에 `report-<timestamp>.md` 또는 `.html`로 저장. 모델은 내용만 제공하며, `<!DOCTYPE html>` 또는 `<html>`로 시작하는 내용은 `.html`, 그 밖은 `.md`로 저장. 같은 초에 이미 사용된 이름에는 `-1`, `-2`... 접미사가 붙음. `html`은 쓰기 전에 검사: inline script는 파싱되어야 하고 모든 `T.init` 대상 id가 존재해야 함. QuickUI(`@pardnchiu/quickui@`)를 로드하는 페이지에서는 `{{ }}`와 `:if`에 표현식(`&&`, `\|\|`, `=>`, 삼항 연산자, `.toFixed(`)이 없어야 함. 하나라도 실패하면 아무것도 쓰지 않고 문제 목록을 반환 |
| Execution | `run_command` | sandbox 제약 아래 작업 디렉터리에서 바이너리를 실행하고 종료를 기다림. watcher(`--watch`, `chokidar`, 또는 watcher를 시작하는 패키지 스크립트. `sh -c`와 `package.json`까지 추적)는 foreground에서는 거부되며 `background: true`로만 실행됨. argv가 읽기 전용 allowlist(`configs/jsons/read_only_command.json`, 523개 항목, `read_only_command`로 확장 가능)와 일치하는 호출은 확인 없이 다른 읽기 전용 호출과 동시에 실행. `sh -c` / `bash -c` 스크립트는 내부 명령이 모두 일치하고 변수 할당, `export`, `printf -v`, 산술 또는 parameter 확장이 없을 때만 일치. 버전 항목(`--version`, `-v`)은 argv 전체가 일치해야 하며, git 전역 플래그는 명시적 목록으로 제한. 그 밖의 모든 것은 사용자 allow 규칙과 일치하거나, 턴 동안 모든 도구가 허용되었거나, [auto mode](#권한-모드)가 적용되지 않는 한 확인을 띄움. 민감 경로(`sensitive_path.json`)로 해석되는 argv token은 일치를 취소하므로, `cat`이 목록에 있어도 `cat ~/.aws/credentials`는 여전히 확인을 띄움. 항목은 `bin`, `bin sub`, `bin sub sub`로 매칭 — 네 번째 token은 절대 비교하지 않으므로 더 긴 형식은 이 셋 중 하나로 표현해야 함. sandbox는 네트워크를 거부하므로 `git clone`/`fetch`/`push`, `npm install`, `pip install`, `go mod download`, `curl`, `wget`은 호출이 `network: true`를 선언하지 않으면 호스트 해석에 실패하며, `network: true`는 `⏸ safe`에서 확인을 띄우고 읽기 전용 allowlist와 절대 일치하지 않음. sandbox는 `$HOME` 아래에서만 쓰기를 허용하므로 그 밖의 절대 경로는 `write_paths`에 선언해야 함. root 소유 대상은 argv `['sudo', '<binary>', ...]`(sudo 플래그 없음, `sh -c` 안에서는 절대 사용 불가)를 사용하며 sandbox 밖에서 `sudo -n`으로 실행되고, 취소하면 `sudo`를 통해 SIGTERM을 전달하므로 root 프로세스도 멈춤. `sandbox: false`는 sandbox 밖에서 사용자로 명령을 실행(Homebrew에 필요, sudo와 함께는 절대 불가). 세 가지 모두 시스템 비밀번호를 통한 사용자 승인이 필요. 실패한 호출, 또는 네트워크나 권한 오류로 보이는 출력은 재시도 힌트와 함께 반환: `network: true`(Command network가 꺼져 있으면 사용자가 켜야 한다는 메모), 쓰지 못한 경로를 위한 `write_paths`, 마지막으로 `sandbox: false`. `rm`은 대신 휴지통으로 이동(`sudo rm`은 삭제, `sh -c` 안의 `rm`은 거부). macOS의 `open`은 `open_file`을 거침. URL만 있으면 `fetch_page`/`http_request`를 거침. 시스템 패키지는 system prompt의 Host OS 줄(OS 버전도 제공)에 명시된 패키지 관리자와 `sudo`로, 또는 `sandbox: false`와 함께 `brew`로 설치. `background: true`(TUI 요청에서만, auto mode에서는 불가)는 명령을 백그라운드에서 시작하고 즉시 task id를 반환: 종료 시 출력을 보고하며, 오류 키워드(`keywords`, 기본 목록 내장)에 걸린 출력 줄은 실행 중에도 보고. `timeout_min`으로 일찍 중지. 전달은 [백그라운드 작업](#백그라운드-작업)을 따르며, 실시간 출력은 끝날 때까지 `sessions/<id>/background/<task>.log`에 보관 |
| | `open_file` | 파일, URL, 시스템 설정(예: `x-apple.systempreferences:`)을 OS 기본 handler로 염. URL은 `http`, `https`, `mailto`, `x-apple.systempreferences`, `ms-settings` scheme만 허용(그 외는 거부). 로컬 파일은 확인이 필요 없고, URL은 항상 확인을 띄움 |
| | `download_file` | URL을 디스크의 `output_file`에 저장(상대 경로는 출력 디렉터리 아래). 기본적으로 원시 응답을 임시 파일로 stream한 후 제자리로 이름을 바꾸며(`timeout` 120 s, 최대 600), `url`, `output_file`, `size_bytes`, 그리고 서버가 `X-Sha256`을 보내면 `sha256`을 반환. `render=true`는 사용자의 Chrome 로그인으로 브라우저에서 페이지를 렌더링하고 크기 제한 없이 `output_type` markdown, html, json으로 통째로 저장. 덮어쓰는 파일은 먼저 기록되므로 `restore_file`로 되돌릴 수 있으며, 기록 성공 여부는 결과에 표시 |
| Coordination | `invoke_subagent` | 하위 작업을 자체 세션에 위임(`mode=invoke\|list`). invoke는 `model`이 필수(`auto` 가능. 등록되지 않았거나 `pass` tier인 모델은 거부), `reasoning` 기본값은 `auto`이며 유효하지 않은 값은 오류. 하위 세션은 항상 파일을 쓰거나 지속적인 부작용이 있는 도구를 제외: `invoke_subagent`, `write_file`, `restore_file`, `write_result`, `read_html_templates`, `generate_*`, `open_file`, `write_schedule`, `store_secret` 등 |
| | `write_todo` | 사용자가 지켜보는 실시간 체크리스트 |
| | `ask_user` | 일시 정지하고 질문. TUI에서는 질문이 inline: run은 도구 timeout 없이 살아 있고 답을 받으면 계속됨. 그 밖의 모든 채널에서는 run이 멈추고 상태가 pending 작업으로 snapshot되며 답이 이를 재개(그 snapshot에서 args는 4 KiB, 도구 결과는 32 KiB까지 유지) |
| Network | `search_web` | DuckDuckGo 결과와 Google News 헤드라인을 함께 반환. decision 모델이 있으면 요청과 관련 없는 결과는 버림 |
| | `fetch_page` | 사용자의 Chrome 로그인을 가진 브라우저에서 렌더링한 페이지 내용을 markdown, html, json(`output_type`)으로 반환(`same_session`, `headless`, `scroll`). `http://`는 `https://`가 됨. agent는 먼저 사이트의 `/llms.txt`를 확인하고 거기 나열된 `.md` 페이지를 우선. 결과는 세션 간에 30분 동안 캐시(`force`는 다시 가져옴). HTTP 상태 400 이상, not-found 제목, 빈 내용은 URL을 실패로 표시하며 이후 호출은 `force`가 아니면 이를 건너뜀(5xx는 12시간, 빈 내용은 72시간, 그 밖은 90일). 1 MiB 초과 markdown과 json은 처음 1 MiB만 유지하고, 1 MiB 초과 html은 거부. json은 node 배열로 반환. decision 모델이 있으면 markdown에서 페이지 chrome을 제거하고 관련 없는 내용을 필터링하거나 보류([Decision 모델](#decision-모델) 참조) |
| | `http_request` | multipart 업로드를 포함한 원시 HTTP 호출. 연결 시(해석된 모든 IP)와 매 리디렉션(최대 10회)마다 loopback과 사설 주소(`100.64.0.0/10` 포함)를 거부하므로 리디렉션이나 DNS rebinding으로도 도달할 수 없음. `net_white_list` 호스트는 예외 |
|  | `read_public_apis` | key가 필요 없는 공개 API 디렉터리: 카테고리 이름, 또는 카테고리 안의 각 API와 설명, HTTPS 플래그, 문서 URL. 적합한 API는 `fetch_page`로 읽고 `http_request`로 호출하며 도구는 만들지 않음. 카테고리에 명확히 맞는 요청은 그 카테고리를 바로 호출하고, 알 수 없는 카테고리는 카테고리 목록을 반환 |
|  | `read_html_templates` | 완성된 HTML 페이지 예시 갤러리(`mode=list\|read`) |
| State | `read_history` | 이 세션의 action log와 메시지(`target=chat`, `mode=list\|tool_list\|tool\|read\|search`), 또는 세션 간에 보관되는 도구 실패와 각각을 해결한 수정 방법(`target=error`, `mode=search\|read`) |
| | `store_error` | 도구 실패를 해결한 수정 방법과 함께 저장. `outcome=resolved`만 보관 |
|  | `read_guides` | 모든 `topics` 항목의 전체 reasoning 규칙을 한 번의 호출로 가져옴 |
| Support | `calculate` | 숫자 literal에 대한 산술 및 수학 함수. 단위, 변수, 날짜 없음(비율은 숫자로 전달). 10진 literal만 허용, `^`는 거듭제곱(가장 강하게 결합, 오른쪽 결합), 정수는 정확하게 유지, float 피연산자가 하나라도 있으면 결과는 float64, NaN / Inf는 오류 |
| | `store_secret` | 마스킹된 프롬프트로 입력받아 keychain에 저장 |
| Conditional | `generate_image` | 텍스트를 이미지로 변환해 디스크에 저장. `reference` 이미지는 읽기 경계를 거치며 내용 기준으로 png, jpg, webp여야 함 — 이미지 생성기가 꺼져 있으면 제외 |
| | `generate_audio` | 텍스트를 음성으로 변환해 디스크에 저장 — TTS 모델이 선택되지 않았으면 제외 |
|  | `find_chatbots`, `send_to_chatbot` | 채널 간 push — daemon 시작 시 Telegram 또는 Discord가 활성화되어 있을 때만 등록 |
|  | `invoke_subagent` (`background`) | subagent leg를 백그라운드에서 시작하고 끝나면 저장된 보고서 경로를 보고. 5분을 넘길 가능성이 매우 높은 leg나 사용자가 나중에 알려 달라고 할 때 사용. 전달은 [백그라운드 작업](#백그라운드-작업)을 따름. 세션별 백그라운드 한도를 `run_command` `background: true`와 공유 — TUI 요청이 아니거나 auto mode이면 거부 |

도구는 이름순으로 정렬되며, 도구 payload에는 여덟 개의 전체 schema만 담깁니다. `find_tools`, `run_tool`, `run_command`, `read_guides`, `write_todo`, `ask_user`, `read_files`, `write_file`이며, 그 밖의 모든 도구는 매 턴 주입되는 TurnContext에 이름만 나열됩니다. 모델은 `find_tools`로 schema를 가져온 다음(도구 payload에 다시 쓰지 않고 도구 출력으로 반환) `run_tool(name, args)`로 도구를 호출합니다. `find_tools`는 범용 fallback(`search_web`, `fetch_page`, `download_file`, `http_request`, `generate_image`, `generate_audio`)을 다른 일치 항목보다 아래에 두고 `system_default`로 표시하므로, 적합한 MCP 또는 script tool이 먼저 나옵니다. schema를 가져오기 전에 한 호출은 다시 호출하라는 요청과 함께 schema를 자동으로 돌려받으며, 이 여덟 개 외의 도구를 이름으로 직접 호출하면 거부됩니다. 동일한 도구 호출은 캐시 출력 대신 충돌 오류를 반환하고, 유사한 `run_command` 호출은 정규화된 토큰 유사도와 파일 내용 다이제스트로 차단하며, `run_command` 실패 시 구조화된 `msg.Upstream` / `msg.Timeout` 오류를 반환합니다. 반복이 누적되면 샘플링 온도를 단계적으로 올리고 5회 시 루프를 중단합니다. `write_file(mode=write)`로 기존 파일을 덮어쓰면 `overwrite`를 반환하고, `mode=patch`는 디스크 크기·총 줄 수·병합된 변경 줄 범위와 증감을 보고하며, `read_files` 캐시 무효화는 `AbsPath`와 `RealPath`로 경로를 정규화합니다. 실패한 도구 결과는 `next:` 힌트로 끝납니다. 오류가 누락되었거나 거부된 자격 증명을 가리키면 `store_secret`, 샌드박스를 시작할 수 없으면 사용자에게 전달할 설정 명령, 수정할 수 있는 script 도구가 실패하면 `write_tool(mode=patch)` 후 `test_script`, 그렇지 않으면 다른 수정이 성공했을 때 `store_error`입니다. 따라서 직렬화된 도구 블록은 세션 내내 바이트 단위로 동일하게 유지되며 프롬프트 캐시가 유지됩니다. `claude-code`와 `agy` provider는 `run_tool`을 사용하지 않습니다. 모든 도구 이름과 함께 같은 사전 로드 도구(`configs.PRELOAD_TOOLS`, `run_tool` 제외)의 전체 schema를 받아 그 도구들은 직접 호출하며, 그 밖의 도구는 `find_tools`가 schema를 반환한 뒤 이름으로 호출합니다. `find_tools`는 사전 로드 도구를 반환하지 않습니다. `write_file` patch mode는 `{old_string, new_string}`(선택적 `replace_all` 포함) 형태의 `patch_contents` 항목을 받습니다. `new_string`이 `old_string`을 대체하며, 삽입은 `new_string` 앞부분에 `old_string`을 반복해 표현합니다. 모든 항목은 적용되기 전에 디스크에 있는 그대로의 파일과 대조되므로 순서는 중요하지 않습니다. 비어 있거나 디스크에서 찾을 수 없는 `old_string`(둥근 따옴표와 곧은 따옴표는 같은 것으로 취급)은 배치 전체를 거부합니다. 잘못된 anchor 하나는 모델이 보는 파일이 오래되었다는 뜻이기 때문입니다. `replace_all` 없이 두 번 이상 일치하는 `old_string`, 같은 텍스트를 다루는 두 항목, 비어 있지 않은 파일을 비우거나 공백만 남기게 될 배치도 마찬가지입니다. 이런 경우에는 아무것도 쓰지 않습니다. `old_string`과 `new_string`이 같은 항목은 조용히 버려지며, 모든 항목이 버려지면 아무것도 쓰지 않습니다. 텍스트 삭제(빈 `new_string`)는 각 일치 항목 바로 뒤의 줄바꿈도 함께 제거합니다.

### 백그라운드 작업

`invoke_subagent`와 `background: true`인 `run_command`는 TUI 요청에서만 실행되며 auto mode에서는 실행되지 않습니다. 각 호출은 leg 하나를 시작합니다. 같은 턴에 시작된 leg들은 하나의 그룹을 이루어 `sessions/<id>/background/job_*.json`에 저장되며, 그룹 전체에서 처음으로 비어 있지 않은 `objective`(그룹의 목적. 단독으로 이해되도록 작성)와 `next`(보고서로 할 일)가 보관됩니다. 시작한 작업은 기다리지 않습니다. 정상적으로 끝나고 작업 기록에 기록됩니다. leg가 보고하면 다음과 같습니다.

| 시작한 작업 | 동작 |
| --- | --- |
| 아직 실행 중 | 보고서가 다음 턴에 추가됨. 끝나기 직전에 도착한 보고서는 턴을 하나 더 추가 |
| 일시 정지 또는 `ask_user` 대기 중 | 보고서가 대기하다가 작업이 재개될 때 포함됨 |
| 종료됨 | 그룹의 모든 leg가 끝날 때까지 아무 일도 없음. 그다음 그룹이 `objective`, `next`, 모든 보고서, 시작한 작업의 id(`read_history`로 읽을 수 있음)를 가지고 자체 작업으로 한 번 실행됨. 보고서가 모두 시작한 작업에서 소비된 그룹은 실행되지 않음 |

시작한 작업을 취소하거나 일시 정지하면 그 leg들도 멈춥니다. leg 하나는 TUI 백그라운드 작업 메뉴(`esc`)에서 취소합니다. 세션당 최대 `MAX_BACKGROUND_TASKS`개의 leg가 두 종류를 합쳐 실행됩니다.

## 아키텍처

모듈 관계, 데이터 흐름, 보안 경계는 [아키텍처](./architecture.ko.md)를 참조하십시오. 영어 원문: [Architecture](./architecture.md).

## 개발 보조 스킬

이 저장소의 개발 및 유지보수를 지원하는 스킬입니다. 모두 LLM으로 동작합니다:

### 문서 생성

| 스킬 | 용도 |
| :-- | :-- |
| [skill-commit-generate](https://github.com/agenvoy/skill-commit-generate) | 커밋 메시지 생성 |
| [skill-version-generate](https://github.com/agenvoy/skill-version-generate) | 태그 및 변경 이력 생성 |
| [skill-readme-generate](https://github.com/agenvoy/skill-readme-generate) | README 생성 |
| [skill-wiki-generate](https://github.com/agenvoy/skill-wiki-generate) | 문서 사이트 생성 |
| [skill-seo-optimize](https://github.com/agenvoy/skill-seo-optimize) | 키워드 분석 및 SEO 최적화 |

### 프로젝트 최적화

| 스킬 | 용도 |
| :-- | :-- |
| [skill-log-optimize](https://github.com/agenvoy/skill-log-optimize) | 로그 및 오류 메시지 형식 최적화 |
| [skill-extract-official-guide](https://github.com/agenvoy/skill-extract-official-guide) | 공식 모델 프롬프트 가이드 추출 |
| [skill-prompt-optimize](https://github.com/agenvoy/skill-prompt-optimize) | System prompt / tool description / skill description 최적화 |

### 테스트 및 검토

| 스킬 | 용도 |
| :-- | :-- |
| [skill-go-vuln-scan](https://github.com/agenvoy/skill-go-vuln-scan) | 취약점 분석 |
| [skill-go-test-generate](https://github.com/agenvoy/skill-go-test-generate) | Go 테스트 파일 생성 |

## 라이선스

이 프로젝트는 이중 라이선스입니다. 오픈 소스 사용에는 [AGPL-3.0](../LICENSE)이 적용되며, 그 소스 공개 의무를 충족할 수 없는 사용에는 상용 라이선스가 적용됩니다 — [COMMERCIAL.md](../COMMERCIAL.md)를 참조하십시오.

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
