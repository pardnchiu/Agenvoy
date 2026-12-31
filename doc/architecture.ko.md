# Agenvoy 아키텍처: Go 기반 AI 에이전트 실행 엔진과 MCP 서버

최종 업데이트: 2027-01-01

> [README](./README.ko.md)로 돌아가기

## 개요

Agenvoy는 개인 컴퓨터에서 실행되는 Go 에이전트 런타임입니다.

- **공유 실행 엔진**: TUI, 웹 대시보드, HTTP API, Telegram / Discord, MCP client
- **독립 인터페이스**: stdin MCP server는 생성 도구와 extension 도구만 제공하며 실행 엔진을 거치지 않습니다
- **데이터는 로컬에 보관**: 세션, 스케줄, 기록

```mermaid
graph TB
    User[사용자] --> TUI[CLI / TUI]
    User --> Dashboard[로컬 웹 대시보드]
    User --> Channels[Telegram / Discord]
    Client[Claude Code / Codex / MCP Client] --> MCPServer[stdin MCP Server]
    TUI -->|daemon.sock| Daemon[로컬 Daemon]
    Dashboard --> Daemon
    Channels --> Daemon
    Daemon --> Exec[에이전트 실행]
    MCPServer --> ToolBox[script_ / ext_ 도구]
    Exec --> Router[모델 라우터]
    Exec --> Tools[도구 레지스트리]
    Exec --> Sessions[세션 및 메모리]
    Tools --> Guard[권한 및 샌드박스]
    Tools --> External[MCP / 웹 / 로컬 서비스]
```

## 모듈: 진입점

| 진입점 | 동작 |
| --- | --- |
| `agen` | TUI를 엶. daemon이 실행 중이 아니면 `--daemon`으로 자동 시작 |
| `agen -p <prompt>` | HTTP를 거치지 않고 자체 프로세스에서 한 번 실행. `temp-` 세션으로 `app.Send`를 호출(`/v1/send`와 공유) |
| `agen stop` / `agen update` | daemon 중지 / 업데이터 실행 |
| TTY가 아닌 stdin | stdio JSON-RPC MCP server 시작 |
| 웹 대시보드 | daemon이 `http://127.0.0.1:17989`와 `[::1]:17989`에서 제공 |

**TUI와 daemon**

- `agen -p`를 제외한 모든 에이전트는 daemon에서 실행됩니다. TUI는 `~/.config/agenvoy/daemon.sock`(권한 0600, newline-delimited JSON)으로 명령을 보내고 이벤트를 렌더링합니다
- TUI에서 시작한 작업은 연결에 묶입니다. TUI를 닫으면 멈추고 `/pending`에서 이어서 실행할 수 있습니다
- daemon에 연결할 수 없으면 `Connecting`을 표시하고 5초마다 재연결합니다. daemon이 필요한 입력은 전송을 보류합니다
- `config.json`을 불러올 수 없으면 초기화할지 묻습니다. `y`는 원본을 `config.json.corrupt`로 바꾸고 다시 만들며, 다른 답은 종료합니다
- 모든 로그, 경고, 오류, 채팅 채널 인증 코드는 notice 상자에 표시됩니다. 4줄을 표시하고 32줄을 보관하며, `Tab`은 위로 스크롤, `Esc`는 지우기입니다

**공통 실행 흐름**

1. `exec.Prepare`: Skill을 다시 스캔하고, TUI 밖에서는 TUI 전용 항목을 제외하고, `/<skill_name>`을 해석
2. `exec.Run`: Skill을 조회하고, 입력을 기록하고, `exec/model.Route`로 모델을 고르고, 세션을 구성해 실행

subagent는 `isSub=true`로 `exec.Run`을 직접 호출하고, 스케줄은 최상위 작업으로 실행됩니다. 각 진입점은 전송, 인가, 표시만 담당하며 Telegram과 Discord는 응답 흐름을 공유합니다. TUI와 daemon은 모두 `config.json`을 감시해 모델을 다시 불러오고, daemon은 채팅 bot도 재연결합니다.

**모델 선택**

- 모델이 고정된 세션은 dispatcher를 거치지 않으며 fallback도 하지 않습니다
- `auto`: dispatcher가 작업 종류(`code`, `chat`, `fetch`, `research`, `work`)와 tier(`S` `A` `B` `C` `pass`)로 순위를 매깁니다. tier가 없으면 이름으로 추론하고, 알 수 없으면 A입니다
- `decision_model`을 설정하면 dispatcher 모델과 동시에 실행되며 먼저 유효한 답을 낸 쪽을 채택합니다. 3초 안에 응답이 없으면 dispatcher의 답을 씁니다
- 직전 요청을 이어 갈 때는 이전 모델과 reasoning을 그대로 써서 캐시를 재사용합니다
- 같은 tier에서는 `claude-code`, `codex` 순입니다. 같은 모델에 provider가 여럿이면 `claude-code`, `codex` / `grok` / `agy`, `copilot`, 직접 API, `openrouter` 순입니다. `research`는 context가 작은 `copilot`을 맨 뒤로 보냅니다
- reasoning이 `auto`이면 작업 종류로 정합니다. 요청에 지정된 수준이 우선합니다
- 실패하거나 스트림이 응답하지 않으면 등록 순서대로 다음을 찾으며, `pass`와 같은 provider의 모델은 건너뜁니다. 후보는 먼저 10초 health check를 거치고 최대 4회 돕니다
- subagent는 leg마다 `model`이 필수이며, `auto`는 세션 고정 모델, dispatcher 순으로 적용합니다
- dispatcher, summary, 이미지, STT, TTS 모델은 각각 설정합니다. `Shift+F`의 fast mode는 현재 프로세스에만 적용됩니다

모델 설정과 tier 규칙은 [사용 문서](./doc.ko.md#모델-티어)를 참조하십시오.

```mermaid
graph LR
    CLI[agen] --> Mode{호출 방식}
    Mode -->|터미널| TUI[대화형 TUI]
    Mode -->|--daemon| Daemon[로컬 daemon]
    Mode -->|비 TTY stdin| MCP[MCP server]
    Mode -->|stop / update| Maintenance[수명 주기 명령]
    Dashboard[브라우저] --> Daemon
    Telegram[Telegram] --> Daemon
    Discord[Discord] --> Daemon
```

## 모듈: 에이전트 실행과 모델 라우팅

**요청**

- 맨 앞의 `/<skill_name>`이 유일한 인라인 문법입니다. 특정 세션에 위임할 때는 `invoke_subagent`의 `self_id`를 씁니다
- 요청에 지정한 모델은 그 요청에만 쓰이고 세션에 기록되지 않습니다. 등록되지 않은 모델은 오류를 반환합니다
- 완료 이벤트에는 `model/reasoning`이 포함됩니다. TUI와 Web은 남은 quota를 비동기로 조회하므로 이벤트를 막지 않으며, Telegram과 Discord는 quota를 표시하지 않습니다

**공식 모델 가이드**(`official_guides/`, 설정으로 켬)는 다음 순서로 병합하며, 같은 이름의 섹션은 한 번만 나오고 중복 항목은 제거됩니다.

1. `_base.md`
2. `_vendor_<vendor>.md`: 모델 이름에 해당 벤더 이름이 있을 때
3. 모델 가이드: 파일 이름이 모델 이름에 포함되며 가장 긴 것이 우선. `claude`의 `.`과 `-`는 같게 취급

뒤의 두 계층이 모두 일치하지 않으면 `_base_unlisted.md`를 씁니다.

**Context 상한**

- `llm-io.agenvoy.com`에서 가져오며 최대 1시간에 한 번 갱신합니다. 목록에 없는 모델은 128K입니다
- `copilot@` 모델은 GitHub Copilot models API의 `max_context_window_tokens`를 쓰며 최대 24시간에 한 번 갱신합니다
- 상한의 80%에 도달하면 compact를 시작합니다

**Skill 출처**(이름이 같으면 먼저 찾은 것이 적용되며 작업 디렉터리는 읽지 않음)

1. `~/.config/agenvoy/skills/.system`: `make app` / `make dev`마다 `extensions/skills`로 다시 생성
2. `~/.config/agenvoy/skills/.system_design`: TUI `/skill`에서 선택한 공식 Skill. `github.com/agenvoy/skill-<name>`에서 clone
3. `~/.config/agenvoy/skills`: 에이전트는 `write_skill`로만 쓸 수 있으며, 신뢰된 Skill을 고치면 trust가 해제됨
4. `~/.claude`, `~/.codex`, `~/.opencode`, `~/.copilot`, `~/.agents`의 skills: `skill_source_disabled`로 개별 비활성화

앞의 두 출처는 `system`으로 표시되며 Web 화면에서 삭제할 수 없습니다.

`/<name>`으로 시작하면 SKILL.md는 기록에 추가된 `run_skill` tool result에 들어갑니다. system prompt가 바뀌지 않으므로 prompt cache가 유지됩니다. compact나 모델 변경으로 도구 기록이 지워지면 todo 목록이 이후 단계를 이어받습니다.

```mermaid
graph TB
    Input[사용자 요청] --> Prepare[Prepare: Skill 재스캔, TUI 전용 제외]
    Prepare --> Skill{/skill_name 또는 지정된 Skill?}
    Skill --> Select[명시적 모델, 세션 모델, dispatcher 또는 decision model 결정]
    Select --> Session[세션 context 구성]
    Session --> Prompt[system prompt + 공식 모델 가이드 + 도구 구성]
    Prompt --> Model[선택된 모델]
    Model --> Result{응답}
    Result -->|도구 호출| ToolExec[도구 executor]
    ToolExec --> Model
    Result -->|context 한도| Compact[기록 compact]
    Compact --> Model
    Result -->|전송 실패| Fallback[Fallback 모델]
    Fallback --> Model
    Result -->|최종 답변| Output[채널 / TUI / 대시보드 응답]
```

## 모듈: Executor 하위 패키지

`internal/agents/exec`의 메인 루프는 prompt 조립, 모델 전송, 도구 분배만 하고 나머지는 하위 패키지로 나뉩니다.

- **`exec/model`**: `Route`는 모델을 고르고 fallback 목록을 만듭니다. `Next`는 실패 시 다음 후보를 고르며 `CheckAlive`로 health check를 합니다
- **`exec/subagent`**: `Exec`는 자식 세션을 만들거나 다시 연결하고, 작업 디렉터리, allow-all, `DeliverTo`를 상속하며, 파일 쓰기 도구와 지속적인 부작용이 있는 도구를 제외합니다. 병렬 상한은 `min(MAX_CONCURRENT_TOOLS, MAX_CONCURRENT_SUBAGENTS)`입니다
- **`exec/hook`**: `Load`는 `~/.config/agenvoy/hooks`의 `<state>.py` / `<state>.js`만 읽습니다(`.py` 우선). `Run`은 샌드박스 안에서 실행합니다. `success: 0` 또는 비어 있지 않은 `error`만 차단하며, 스크립트 자체의 오류는 건너뛰고 기록합니다. state별 효과는 [라이프사이클 훅](./doc.ko.md#라이프사이클-훅)을 참조하십시오
- **`exec/chatbot`**: 새 채팅의 인증 코드를 daemon 로그에 쓰고, 설정된 admin 채팅에도 전달합니다
- **`exec/summary`, `exec.Reset`**: 15분마다 rolling summary를 만들며 summary 모델을 우선 씁니다. `Reset(withSummary)`는 summary를 만들 수 없으면 중단해 context 유실을 막습니다
- **`exec/compact`**: 80%에 도달하면 오래된 기록을 먼저 추출한 뒤 도구 기록을 압축합니다. context가 너무 길면 decision model이 불필요한 단계를 먼저 제거하고 이어서 오래된 것부터 줄입니다. 모델이 바뀌면 `RawToolFallback`을 먼저 시도하고 안 될 때만 비웁니다
- **Turn context**: 작업 디렉터리, 도구 목록, Skill 목록, summary, 실행 중인 백그라운드 작업, `CLAUDE.md` / `AGENTS.md`를 매 턴 사용자 입력 앞에 user 메시지 하나로 넣으므로 system prompt가 바뀌지 않습니다. decision model이 있으면 관련된 Skill과 summary 항목만 남깁니다
- **Steer**: 실행 중에 보낸 메시지는 IPC로 대기열에 들어가 다음 턴에 주입됩니다
- **백그라운드 job**: 같은 턴에 시작한 leg는 하나의 job을 이루며 `sessions/<id>/background/`에 저장됩니다. 시작한 작업이 남아 있으면 그 작업에 전달하고, 끝났으면 그룹 전체가 완료된 뒤 `objective`, `next`, 보고서로 새 실행을 시작합니다
- **`agents/decision`**: `Decide`의 timeout은 3초이며 confidence가 0.7 이상일 때만 채택합니다. 설정하지 않았거나 실패하면 기존 동작을 유지합니다. 용도는 [Decision 모델](./doc.ko.md#decision-모델)을 참조하십시오
- **반복 방지**: 동일한 도구 호출은 충돌 오류를 반환하고, 비슷한 `run_command`(유사도 `>= 0.75`)도 차단합니다. 반복할수록 온도를 높이며 `repeatLimit = 5`에 도달하면 중단합니다
- **소형 모델**: `< 100B` 모델은 `system_prompt_small.md`와 별도의 온도 상승 임계값을 씁니다
- **연결 끊김 재시도**: 연결이 끊기면 timeout 재시도를 그대로 적용해 같은 모델로 재시도합니다
- **오류 메시지**: `utils/msg`로 만들며 형식은 `[Label] target: reason`입니다. label은 `Invalid`, `Not found`, `Denied`, `Conflict`, `Limit`, `Unavailable`, `Timeout`, `Upstream`, `Canceled`, `Internal`로 제한되고, 감쌀 때는 가장 안쪽 label을 유지합니다

```mermaid
graph TB
    Run[exec.Run] --> Route[exec/model.Route]
    Route --> Selector{모델 selector}
    Selector --> LLM[Dispatcher 모델]
    Selector --> Decision[Decision model]
    Run --> Execute[exec.Execute 메인 루프]
    Execute --> Turn[Turn context와 steer 주입]
    Execute --> Compact[exec/compact]
    Execute --> Next[exec/model.Next fallback]
    Execute --> Tools[도구 실행]
    Tools --> Sub[exec/subagent.Exec]
    Sub -->|isSub=true| Run
    Cron[시스템 cron] --> Summary[exec/summary]
    Execute --> Msg[utils/msg 오류 label]
    Execute --> Hook[exec/hook 수명 주기 스크립트]
    Tools --> Hook
```

## 모듈: 도구, Skill, 샌드박스

**등록과 로드**

- 내장, script / extension, 외부 MCP 도구는 하나의 레지스트리를 공유하며 이름순으로 정렬됩니다
- tool payload에는 항상 `configs.PRELOAD_TOOLS`의 전체 schema만 담깁니다: `find_tools`, `run_tool`, `run_command`, `read_guides`, `write_todo`, `ask_user`, `read_files`, `write_file`
- 나머지 도구는 이름만 나열합니다. `find_tools(mode=search)`로 schema를 얻은 뒤 `run_tool(name, args)`로 호출합니다. payload가 바이트 단위로 같으므로 prompt 캐시가 유지됩니다
- `claude-code`와 `agy`에는 `run_tool`이 없으며, schema를 얻은 뒤 이름으로 직접 호출합니다

**실행 전 검사**: denied path, 민감 경로, 명령 정책, 확인, 매개변수 검증, shell AST validation, OS 샌드박스.

**확인 순서**

1. 민감 경로 읽기: 확인
2. 이번 턴 전체 허용: 생략
3. `restore_file(mode=restore)`, `mode=remove`, `open_file`로 URL 열기: 확인
4. 읽기 전용 도구와 읽기 전용 명령: 생략
5. allow-list `~/.config/agenvoy/allow_tool`, 항목은 `name` 또는 `name(argGlob)`: 일치하면 생략

제한된 경로, `sudo`, `sandbox: false`에는 시스템 비밀번호도 필요합니다. 거절할 때는 해당 호출 건너뛰기, 중단하고 pending 유지, 취소하고 pending 삭제 중에서 고를 수 있습니다. denied path와 denied command는 즉시 거부됩니다. 권한 모드별 차이는 [보안 경계](#보안-경계)를 참조하십시오.

**명령**

- 네트워크는 기본적으로 차단됩니다. `network: true`는 확인이 필요하며 읽기 전용 allowlist와 대조하지 않습니다. Command network가 꺼져 있으면 즉시 거부합니다
- `sudo`와 `sandbox: false`는 비밀번호 승인 후 샌드박스 밖에서 실행됩니다. `rm`은 휴지통 이동으로 바뀝니다
- 읽기 전용 명령은 확인 없이 병렬로 실행할 수 있습니다. 확인 창에는 dispatcher model이 만든 한 문장 설명이 붙습니다
- file watcher는 `background: true`로만 실행됩니다. 즉시 task id를 반환하고, 종료되거나 출력이 오류 키워드와 일치하면 보고합니다. 백그라운드 실행은 TUI 요청에만 제공됩니다

**파일**

| 도구 | 요점 |
| --- | --- |
| `find_files` | 디렉터리 목록, glob(최신순), regex 검색(페이지 단위). 결과 상한 128 KiB. 금지 경로는 표시하지 않고 search는 민감 파일을 건너뜀 |
| `read_files` | 텍스트, 문서, 이미지, 오디오 / 비디오. 기본 2048줄. decision model이 있으면 무관한 내용을 생략하며 `full: true`는 필터링을 건너뜀 |
| `write_file` | write, patch, remove. 기존 파일은 먼저 읽어야 하고 그 후 바뀌지 않아야 하며, 생략 표시가 남은 내용은 거부 |
| `restore_file` | 버전 또는 task 전체 단위로 복원. 변경은 SQLite에 기록하며 기록에 실패해도 쓰기는 취소하지 않음 |
| `write_result` | 긴 결과물을 `output_dir`에 저장. HTML은 먼저 QuickUI, inline script, 템플릿 바인딩을 검증 |

**네트워크와 실시간 데이터**

- decision model이 있으면 `search_web`은 무관한 결과를 버리고, `fetch_page`는 페이지 노이즈와 무관한 블록을 제거합니다
- 도구가 없으면 먼저 `read_public_apis`로 키가 필요 없는 API를 찾아 `http_request`로 호출합니다. 찾지 못했거나 키가 필요할 때만 script 도구를 만듭니다
- RAG 내장 도구는 없으며 외부 MCP server가 제공합니다

```mermaid
graph TB
    Builtin[내장 도구] --> Registry[도구 레지스트리]
    Generated[생성된 script 도구] --> Registry
    Bundled[내장 script 도구 tools/.system] --> Registry
    Extension[확장] --> Registry
    Remote[외부 MCP 도구] --> Registry
    Skill[Skill] --> Agent[에이전트 실행]
    Registry --> Agent
    Agent --> Check[권한 / 확인 / 검증]
    Check --> Sandbox[OS 샌드박스]
    Sandbox --> Result[도구 결과]
```

**Skill, script tool, 훅 만들기**: 해당 guide를 먼저 읽고 씁니다. 쓸 때마다 형식을 자동으로 검사해 모든 문제를 나열하며, patch로 `valid`가 될 때까지 고친 뒤 실제로 한 번 실행합니다.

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

## 모듈: 세션, 메모리, 작업 수명 주기

| 데이터 | 위치 |
| --- | --- |
| 세션 설정, token 사용량, action과 파일 기록 | SQLite `history.db` |
| 메시지, summary, `action.log`, pending | 세션 디렉터리 |
| 실행 중 마커 `action:<session>:<task>` | ToriiDB(짧은 수명, 주기적으로 갱신) |

- **출처**: 세션 ID prefix `cli-`, `chat-`, `tg-`, `dc-`, `temp-`
- **질문 라우팅**: `Origin`에 따라 해당 listener로 보내고 `DeliverTo`가 받을 세션을 정합니다. TUI는 자신이 시작한 작업만 받습니다. listener가 없으면 시간 초과 후 pending이 되며, subagent의 질문은 부모에게 전달됩니다
- **`ask_user`**: TUI에서는 inline이며 실행이 끊기지 않습니다. 다른 출처에서는 pending에 기록한 뒤 답을 받아 이어서 실행합니다(args는 4 KiB, result는 16 KiB에서 자름)
- **병렬 실행**: 작업을 먼저 등록한 뒤 세션 슬롯을 두고 경쟁하므로 대기 중에도 보이고 취소할 수 있습니다
- **취소와 일시 정지**: 취소는 pending을 삭제하고, 일시 정지와 그 밖의 중단은 pending을 유지합니다
- **스케줄**: `app.RunSkill`이 최상위 작업으로 실행하며, `AllowAll`을 적용하고 관리용 도구와 TUI 전용 도구를 제외합니다. `invoke_subagent`를 보낼 수 있고 subagent의 도구 제한과 30분 제한을 받지 않습니다

```mermaid
graph TB
    Request[요청] --> Session[세션]
    Session --> History[기록 + summary]
    Session --> Logs[action.log + SQLite 사용량]
    Session --> Pending[Pending 질문 / 확인]
    Pending --> Routing{Origin + DeliverTo}
    Routing --> CLI[CLI / TUI]
    Routing --> Web[대시보드]
    Routing --> TG[Telegram]
    Routing --> DC[Discord]
    Subagent[Subagent 세션] -->|부모에게 전달| Pending
    Request --> Register[작업 등록]
    Register --> Gate{세션 슬롯 비어 있음?}
    Gate -->|예| Execute[에이전트 실행]
    Gate -->|아니요| Queue[대기 중 및 취소 가능]
    Queue --> Execute
    Execute --> Finish[완료 / 실패 / 취소됨]
    Execute -->|일시 정지 / 중단| Pending
```

## 모듈: Daemon, 대시보드, 채팅 채널

**시작 순서**

1. runtime 설정, ToriiDB, 오래된 실행 중 마커 정리, SQLite 기록과 사용량 테이블
2. STT 전사, 채팅 도구, Web asset, 샌드박스 확인, subagent와 Skill scanner. MCP는 백그라운드에서 연결
3. 스케줄러, 시스템 cron(15분마다 summary, 30분마다 세션 정리), config / 세션 감시, Telegram / Discord
4. Web 확인 listener, IPC socket, HTTP API(read-header timeout 10초)

**Web asset**

- 프런트엔드는 별도 module `github.com/pardnchiu/agenvoy-webui`에 있으며 실행 파일에 컴파일되어 `/`에서 제공됩니다. 개발 시에는 `AGENVOY_PAGE_DIR`로 디스크에서 읽습니다
- 서드파티 파일은 해당 module `vendor.json`의 `sha384`와 일치해야 하며, 다르면 파일을 쓰지 않고 중단합니다
- `GET /v1/i18n`은 `reply_lang`에 따라 16개 언어를 제공합니다. `auto`는 브라우저 언어를 따르고 없는 문자열은 영어로 대체합니다

**접근 제한**

| 검사 | 범위 | 규칙 |
| --- | --- | --- |
| `lanAllowed` | 모든 route | `lan_allowlist`를 설정하면 목록 밖의 비 loopback 출처를 거부 |
| `hostOnly` | 모든 route | `Host`는 `localhost`, `127.0.0.1`, `::1`만 허용. LAN access를 켜면 네트워크 인터페이스 subnet의 IP도 허용 |
| `localhostOnly()` | 세션 관리, 모델 라우팅, 자격 증명, MCP, 역할, 도구, Skill, hook, 스케줄, 설정, 파일, 사용량, 채널, 음성, 로그, 업데이트 | loopback 출처만 허용. LAN access를 켜면 위 subnet도 포함 |

에이전트 실행, 확인, 취소, pending, 세션 / 모델 목록, 버전, i18n, SSE log, `/v1/mcp/tools`, 정적 asset에는 `localhostOnly()`를 적용하지 않습니다. LAN access는 기본적으로 꺼져 있으며, 켜면 `app.SyncLANListeners`가 모든 사설 또는 IPv4 link-local 인터페이스 주소의 17989 port에서 수신합니다.

**Telegram / Discord**

- daemon이 외부로 연결하므로 인바운드 포트가 필요 없고 bot token만 있으면 됩니다
- 첨부 파일, 선택적 STT 전사, 출처별 확인, 서식 있는 응답, 오디오 파일을 지원합니다
- **v0.34.4**부터 음성에 음성으로 자동 응답하지 않습니다. TTS로 오디오를 만들어 보낼 수는 있습니다

**Dashboard › System**: Security 스위치, 서드파티 확장, 버전 업데이트(터미널을 열어 `agen update` 실행).

```mermaid
graph TB
    Daemon[로컬 daemon] --> API["127.0.0.1 / [::1]:17989의 HTTP API"]
    Daemon -.->|LAN build + LAN access 켜짐| LAN[사설 NIC listener :17989]
    LAN --> API
    API --> Host[hostOnly Host 검사]
    Host --> Guard[localhostOnly 보호]
    API --> Dashboard[내장 대시보드]
    API --> OpenAPI[모델 / 세션 목록, 버전, SSE 로그, MCP 도구 목록]
    Daemon --> SysCron[시스템 cron: summary 15분 / 정리 30분]
    Daemon --> IPC[daemon.sock IPC]
    Daemon --> Scheduler[스케줄]
    Daemon --> Telegram[Telegram bot]
    Daemon --> Discord[Discord bot]
    Telegram --> Attachment[첨부 파일 + 선택적 STT]
    Discord --> Attachment
    Attachment --> ChannelRun[에이전트 실행]
    ChannelRun --> Delivery[텍스트 / 파일 전달]
    Scheduler -->|app.RunSkill / exec.Stream| ScheduledRun[예약된 최상위 실행]
```

## 모듈: MCP Client와 Server

**MCP client**

- stdio와 streamable HTTP를 지원합니다. 도구 목록이 바뀌면 다시 등록하고 server instructions를 system prompt에 추가합니다
- HTTP server는 OAuth를 쓸 수 있으며 token과 client id는 keychain에 저장합니다
- 프리셋 connector 12개(`configs/jsons/mcp_connectors.json`)는 한 번 로그인하면 쓸 수 있습니다. 에이전트는 `write_mcp`로 server를 관리할 수 있습니다

**선택 확장**: `runtime/extension`이 TUI와 Dashboard에 전환 기능을 제공하고, daemon이 백그라운드에서 설치하며 진행 상황을 알립니다.

- **Computer use**: CuaDriver를 stdio server `cua-driver`로 등록하고, 없으면 고정 버전을 설치해 SHA-256을 대조합니다. Linux에서는 Wayland, KDE, GNOME 45–49의 창 캡처도 설정합니다. 기본적으로 백그라운드에서 조작하고 실패할 때만 포그라운드를 씁니다
- **App decompiler**: Homebrew로 Ghidra를 설치하고 `ghidra_analyze`를 `~/.config/agenvoy/tools/.system`에 씁니다

**MCP server**: stdin JSON-RPC로 Claude Code, Codex, OpenCode 등의 client에 제공합니다. 에이전트는 실행하지 않으며 `script_*`, `ext_*`, `tool_generate_guide`, `read_public_apis`, `list_tools`, `write_tool`, `test_script`, `store_secret`만 제공합니다.

```mermaid
graph LR
    Config[mcp.json] --> MCPClient[MCP client]
    MCPClient --> Stdio[stdio MCP server]
    MCPClient --> HTTP[HTTP MCP server]
    Stdio --> Registry[도구 레지스트리]
    HTTP --> Registry
    External[Claude Code / Codex / OpenCode] --> MCPServer[agen stdin MCP server]
    MCPServer --> ToolBox[script_ / ext_ 도구 + 도구 빌더]
    OAuth[OAuth callback] --> Keychain[Keychain]
    Keychain --> MCPClient
```

## 데이터 흐름

```mermaid
sequenceDiagram
    participant User as 사용자
    participant Entry as TUI / 웹 / 채널
    participant Exec as 에이전트 executor
    participant Router as 모델 라우터
    participant Tools as 도구 executor
    participant Store as 세션 store

    User->>Entry: 요청 제출
    Entry->>Exec: Prepare(Skill 매칭) 후 origin과 세션으로 시작
    Exec->>Store: 기록과 설정 불러오기
    Exec->>Router: prompt와 사용 가능한 도구 전송
    Router-->>Exec: 모델 응답
    alt 도구 호출
        Exec->>Tools: 검증 및 실행
        Tools-->>Exec: 결과
        Exec->>Router: 계속
    else 최종 응답
        Exec->>Store: 기록, 로그, 사용량 추가
        Exec-->>Entry: 결과 게시
        Entry-->>User: 텍스트 렌더링 또는 파일 전달
    end
```

## 보안 경계

**네트워크 접근**

- 기본적으로 `127.0.0.1`과 `[::1]`에서만 수신합니다. LAN access는 build tag `lan`으로 빌드한 binary에만 포함됩니다
- LAN access를 켜면 같은 subnet의 기기가 비밀번호 없이 API와 관리 endpoint를 쓸 수 있습니다. 시스템 비밀번호가 필요한 확인은 `sudo` 유효 시간과 관계없이 매번 입력해야 하며, 연속 3회 틀리면 15분간 잠깁니다. `lan_allowlist`로 출처를 제한하십시오
- `hostOnly`는 DNS rebinding을 막습니다. 쓰기 요청의 `Origin`은 loopback 또는 LAN subnet IP여야 하며 `/v1/send`는 JSON만 받습니다
- `GET /v1/file`은 denied 경로와 민감 경로를 항상 거부합니다. `GET /v1/file/open`은 loopback만 받으며, 민감 경로이거나 `reveal=true`이면 대신 상위 폴더를 엽니다
- `/v1/file/open`과 두 OAuth 로그인 스트림은 `Sec-Fetch-Site`가 `same-origin`, `none`이거나 없을 때만 받아, 웹 페이지가 `<img src>`로 실행하지 못하게 합니다
- `http_request`는 연결할 때와 리디렉션할 때마다 loopback과 사설 주소(`100.64.0.0/10` 포함)를 거부합니다. `net_white_list`는 예외입니다

**경로**

- 읽기와 쓰기 금지: 내장 `configs/jsons/denied_path.json`(Agenvoy 기록과 채널 인가, 브라우저, 메일, 비밀번호 관리자, 다른 CLI의 자격 증명)과 사용자의 `denied_path`
- 읽기 전용: `~/.config/agenvoy`와 실행 중인 `agen`. `~/.config/agenvoy/download`만 쓸 수 있습니다. `write_skill`, `write_tool`, `write_hook`은 프로세스 안에서 쓰므로 이 제한을 받지 않습니다. 에이전트가 자신의 제한을 완화하지 못하게 하기 위한 것입니다
- 민감 경로(`$HOME` 안)는 확인이 필요하고, `$HOME` 밖의 읽기와 쓰기에는 시스템 비밀번호도 필요합니다. 시스템과 패키지 위치 및 `readable_path`는 확인 없이 읽을 수 있습니다
- 승인은 해당 세션과 경로로 한정됩니다. 경로 규칙은 `config.json`의 다른 설정보다 먼저 적용되며 파일이 손상되어도 유효합니다

**신뢰 수준**

| 모드 | 동작 |
| --- | --- |
| `⏸ safe` | 쓰기, 명령, 읽기 전용이 아닌 도구는 모두 먼저 확인 |
| `⏵⏵ auto`, **Yes, allow this turn** | 바로 실행. 작업 디렉터리 밖의 대상, 민감 경로, 되돌릴 수 없는 명령은 decision model이 영향이 작다고 확신할 때만 통과하고 아니면 확인. `$HOME` 밖, `sudo`, `sandbox: false`는 여전히 비밀번호 필요 |
| `⚠ trust`, 신뢰된 skill / 스케줄 | 모두 통과하고 경로를 허가하며 decision model을 호출하지 않음. `sudo`만 비밀번호 필요 |

- auto는 작업 디렉터리가 `$HOME`의 민감하지 않은 하위 디렉터리일 때만 적용되며 `~/.config/agenvoy`는 제외됩니다
- 모드는 pending과 백그라운드 job에 기록되어 재개하거나 이어 갈 때 유지됩니다. subagent는 이를 상속하며 작업 디렉터리 제한을 받지 않습니다
- 신뢰 목록은 `~/.config/agenvoy/trust_skill`뿐이며 스케줄은 `scheduler/<name>`으로 기록합니다
- denied path와 denied command는 모든 수준에서 거부됩니다

**샌드박스**

- `run_command`, script 도구, hook은 모두 OS 샌드박스에서 실행됩니다(macOS `sandbox-exec`, Linux `bwrap`). 시작할 수 없으면 `[Unavailable] sandbox:`로 거부하며 샌드박스 없이 실행하지 않습니다
- `run_command`는 기본적으로 네트워크가 차단됩니다. script 도구와 hook은 기본적으로 허용되며 hook은 Hook network로 끌 수 있습니다
- `$HOME`에만 쓸 수 있습니다. 그 밖은 `write_paths`로 선언하며 시스템 비밀번호가 필요합니다
- `sudo`는 argv `['sudo', ...]`로 실행하며, sudo 옵션은 받지 않고 `sh -c` 안에 넣을 수도 없습니다

**API 실행**: `app.Send`는 요청에 `enable_edit`이 있거나, 웹 확인 listener가 없거나, `agen -p`에서 호출되면 확인을 묻지 않습니다.

- 편집을 켜지 않으면 읽기 전용입니다. `ask_user`, `store_secret`, 백그라운드 도구는 제공하지 않으며 요청마다 이전 경로 허가를 지웁니다
- `agen -p --skip-sandbox`나 `mode: 2`(trust)가 아니면 항상 샌드박스 안에 머뭅니다
- 수용한 위험: 샌드박스 안에서 네트워크를 쓸 수 있는 프로그램을 포함해, loopback에 접근할 수 있는 모든 프로그램이 `mode: 2`를 보낼 수 있습니다

**데이터**

- 기존 파일을 덮어쓰려면 같은 실행에서 먼저 읽어야 하고 수정 시각이 바뀌지 않아야 합니다
- 도구 출력, 스트리밍 진행 상황, 백그라운드 보고의 비밀 값은 모델, 로그, 기록에 들어가기 전에 `configs/jsons/secret_patterns.json`에 따라 마스킹됩니다. 인자에 마스킹 값이 있는 쓰기와 명령은 거부됩니다
- 자격 증명은 keychain에 저장합니다. Linux에서 `secret-tool`이 실패하면 `~/.config/agenvoy/.secrets`에 권한 0600으로 저장하고, 마지막으로 같은 이름의 환경 변수를 읽습니다
- TUI는 표시 전에 제어 문자를 제거하므로 외부 텍스트가 터미널에 명령을 보낼 수 없습니다

## 영속화 구조

```mermaid
flowchart LR
    Config[~/.config/agenvoy/config.json] --> Runtime[Runtime 설정]
    Config --> Sessions[세션 디렉터리]
    Sessions --> History[history.json]
    Sessions --> Summary[summary.json]
    Sessions --> Pending[Pending 작업]
    SQLite[~/.config/agenvoy/.store/history.db] --> Search[기록 검색]
    SQLite --> SessionConfig[세션 설정]
    SQLite --> Usage[Token 사용량 + 도구 호출 id]
    SQLite --> ActionHistory[Action + 파일 기록]
    Torii0[~/.config/agenvoy/.store/db_0] --> ToolCache[도구 캐시, provider 할당량, 15분 모델 목록, lastModel 연속]
    Torii1[~/.config/agenvoy/.store/db_1] --> SessionMemory[세션 대화 벡터]
    Torii2[~/.config/agenvoy/.store/db_2] --> ErrorMemory[오류 메모리]
    Torii3[~/.config/agenvoy/.store/db_3] --> Online[실행 중 작업 마커]
    Tools[~/.config/agenvoy/tools] --> Registry[도구 레지스트리]
    Skills[~/.config/agenvoy/skills] --> Scanner[Skill scanner]
    SystemSkills[skills/.system] -->|make app| Scanner
    DesignSkills[skills/.system_design] -->|/skill| Scanner
    Hooks[~/.config/agenvoy/hooks] --> HookRun[exec/hook]
    MCP[~/.config/agenvoy/mcp.json] --> MCPClient[MCP clients]
    Schedules[crons.json / tasks.json] --> Scheduler[스케줄러]
    Auth[.telegram / .discord] --> Channels[인가된 채팅]
    Allow[trust_skill / allow_tool] --> Confirm[확인 생략 규칙]
```

---

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
