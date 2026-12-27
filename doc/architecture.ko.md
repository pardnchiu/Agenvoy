# Agenvoy 아키텍처: Go 기반 AI 에이전트 실행 엔진과 MCP 서버

최종 업데이트: 2026-12-28

> [README](./README.ko.md)로 돌아가기

## 개요

Agenvoy는 Go로 작성된 로컬 에이전트 런타임입니다. 하나의 실행 엔진이 대화형 TUI, 브라우저 대시보드, Telegram과 Discord를 구동하며, stdin MCP server는 생성 도구와 확장(extension) 도구만 노출하는 별도의 더 좁은 인터페이스입니다. 엔진은 각 요청을 설정된 모델로 라우팅하고, Skill과 샌드박스 도구를 실행하며, 세션 기록, 스케줄, 사용량을 로컬에 저장하고, 기능이 없을 때는 도구를 생성할 수 있습니다.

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

`agen` 바이너리는 기본적으로 TUI를 엽니다. 로컬 daemon은 `http://127.0.0.1:17989`에서 브라우저 대시보드를 제공하며(`[::1]:17989`에서도 수신합니다), Telegram과 Discord는 이 daemon에서 외부로 연결하므로 인바운드 포트나 공개 호스트가 필요하지 않습니다. stdin이 터미널이 아니면 `agen`은 TUI를 여는 대신 newline-delimited JSON-RPC MCP로 생성 도구와 확장 도구를 제공합니다. `agen -p <prompt>`는 HTTP를 거치지 않고 자체 프로세스에서 요청 하나를 실행합니다. 로컬 store를 열고, 필요하면 daemon을 시작한 뒤, `-m/--model`, `-r/--reasoning`, `--stream`, `--work-dir`, `--allow-edit`, `--skip-sandbox`와 함께 새 `temp-` 세션에서 `app.Send`(`/v1/send` handler 뒤에 있는 함수)를 호출하고 응답을 출력하며, 스트리밍 시에는 모델, 도구, thinking 줄을 stderr에 출력합니다. 그 밖의 모든 에이전트는 daemon이 실행합니다. TUI는 daemon의 클라이언트입니다. 실행, steer, 취소, 확인과 `ask_user` 응답, `/pending` 재개, `/mcp`의 상태, 재연결, 도구 목록은 Unix socket `~/.config/agenvoy/daemon.sock`(mode 0600, newline-delimited JSON)을 통해 전달되며, TUI는 스트리밍으로 돌아오는 이벤트를 렌더링합니다. TUI 실행은 해당 연결에 묶여 있어서, TUI를 닫으면 실행이 중지되고 `/pending`에서 재개할 수 있는 상태로 남습니다. daemon에 연결할 수 없을 때도 TUI는 열리며, 5초마다 재시도하는 동안 상태 표시줄에 `Connecting`이 표시되고, daemon이 필요한 입력은 연결될 때까지 보류됩니다. TUI가 시작될 때 daemon이 실행 중이 아니면 `--daemon`으로 daemon을 자동 실행합니다. TUI 시작 시 `config.json`을 불러올 수 없으면 초기화할지 묻습니다. `y`를 입력하면 파일 이름을 `config.json.corrupt`로 바꾸고 초기 config를 다시 만들며, 그 밖의 응답은 종료합니다.

세션 기반의 모든 인터페이스, 즉 TUI, 대시보드 `/send`, pending 재개, Telegram, Discord는 동일한 두 단계를 거쳐 실행에 들어갑니다. `exec.Prepare`는 Skill을 다시 스캔하고, TUI 밖에서는 TUI 전용 도구와 Skill을 제외하며, 맨 앞의 `/<skill_name>`을 해석합니다. 이어서 `exec.Run`은 이름으로 전달된 Skill을 조회하고, 입력을 기록하고, `exec/model.Route`로 모델을 결정하고, 세션을 구성한 뒤 에이전트를 실행합니다. subagent와 스케줄은 `Prepare`를 건너뛰고 `isSub=true`로 `exec.Run`을 직접 호출합니다. 진입점은 각자의 전송, 인가, 렌더링만 담당합니다. Telegram과 Discord는 상태 업데이트, 분할 전송, footer, 오류 알림, 첨부 파일을 처리하는 하나의 응답 파이프라인을 공유합니다. TUI와 daemon은 모두 `config.json`을 감시하다가 변경되면 모델 레지스트리를 다시 불러오며(daemon은 채팅 봇도 다시 연결합니다), TUI는 daemon 로그를 구독하여 Telegram과 Discord 인증 코드를 TUI 알림 상자에 표시합니다. 이 상자는 모든 로그, 경고, 오류 줄을 모읍니다(최근 4줄 표시, 32줄 보관, `Tab`으로 위로 스크롤, `Esc`로 지우기).

입력 상자가 비어 있을 때 `Shift+F`는 현재 프로세스에 한해 fast mode를 전환합니다. executor, dispatcher, summary 호출은 이 모드를 `go-llm-router`에 전달합니다.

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

런타임은 해당되는 경우 요청을 Skill에 매칭한 뒤, 설정된 기본 모델과 fallback을 선택합니다. 맨 앞의 `/<skill_name>`이 유일한 인라인 문법이며, 매칭된 Skill의 설명은 라우팅 힌트로 모델 선택에 전달됩니다. 이름이 지정된 세션으로의 위임은 `self_id`를 지정한 `invoke_subagent` 도구를 거칩니다. 호출자가 명시적으로 지정한 모델(예: `/send`의 `model` 필드)은 해당 요청에 그대로 사용되며, 등록되지 않은 모델이면 실패합니다. `auto`는 dispatcher로 넘어가고, 모델을 생략하면 세션에 바인딩된 모델을 사용하며, 세션이 `auto`이거나 그 모델이 더 이상 존재하지 않으면 dispatcher를 사용합니다. 요청은 자신의 모델이나 reasoning을 세션에 다시 기록하지 않습니다. 완료 이벤트에는 실제로 사용된 reasoning 수준이 담기며, `model/reasoning`으로 표시되고 `action.log`의 `done` 줄에 `reasoning=`으로 기록됩니다. 완료 이벤트에는 provider 할당량이 담기지 않습니다. TUI와 웹 채팅은 이벤트가 도착한 뒤 이벤트를 막지 않고 응답한 모델의 남은 할당량을 가져옵니다. `claude-code`(`claude -p /usage`에서 읽으며 API는 사용하지 않음), `agy`(`agy -p /usage`에서 읽으며 Gemini와 기타 모델 그룹으로 나뉨), `codex`, `grok`, `copilot`은 백분율로, `openrouter`와 `deepseek`은 잔액으로 표시됩니다. TUI는 상태 표시줄 오른쪽에, 웹 채팅은 응답 위의 배지로 표시하며, Telegram과 Discord의 footer에는 표시하지 않습니다. Dispatcher, summary, 이미지 생성, speech-to-text(STT), text-to-speech(TTS)는 각각 별도의 선택적 역할입니다. 등록된 모델은 사용자가 정한 우선순위를 유지하며 이 순서가 fallback을 결정합니다. 선택된 모델이 실패하거나 스트림이 멈추면 이 순서를 따라 아래로 내려가되, `pass` tier 모델과 실패한 모델과 같은 provider의 모델은 건너뜁니다. 각 후보는 먼저 10초 health check를 통과해야 하고 최대 4라운드까지 진행하며, 모델이 고정된 세션은 fallback하지 않습니다. 각 모델은 `model_tag`에 tier(`S` `A` `B` `C` `pass`)를 가질 수 있습니다. 없으면 모델 이름에서 tier를 추론하며(예: opus→S, haiku→B, `-mini`→C), 인식되지 않는 이름만 기본값 A가 됩니다. dispatcher는 작업 종류에 따라 tier를 정렬하고, 같은 tier 안에서는 구독형 provider인 `claude-code`, 그다음 `codex`를 앞에 둡니다. 하나의 모델이 여러 provider에 등록되어 있으면 마지막으로 `config.OrderByRank`가 `claude-code`, 그다음 `codex` / `grok` / `agy`, 그다음 `copilot`, 그다음 직접 API, 그다음 `openrouter` 순으로 다시 정렬합니다(지정되었거나 이어지는 모델은 맨 앞을 유지합니다). long-context로 표시된 작업 종류(현재 `research`)는 이 단계 하나를 뒤집어 같은 tier 안에서 `copilot`을 다른 provider 뒤로 보냅니다. 이 provider는 같은 모델을 더 작은 context window로 재판매하기 때문입니다. decision model(`decision_model`, TypeSafe 또는 OpenRouter의 decision model)이 설정되어 있으면 decision model이 dispatcher 모델과 함께 실행되고, 먼저 유효한 답을 낸 쪽이 채택됩니다. decision model은 요청을 `code`, `chat`, `fetch`, `research`, `work` 중 하나로 분류하고, 명시적으로 지정된 모델을 표시하며, 캐시 재사용을 위해 세션의 이전 모델과 reasoning을 유지할 수 있도록 요청이 직전 요청의 연속인지 판단합니다(이전 모델은 ToriiDB db_0에 `lastModel:<session>`으로 저장되며 provider에 따라 5분, 30분 또는 60분간 유지됩니다). 그런 다음 코드가 해당 작업 유형의 tier 순서로 모델 순위를 매기며(`research`는 S 우선, `work`는 A 우선), 호출이 실패하거나 3초 안에 답이 없으면 dispatcher 모델의 답이 남습니다. 어느 selector가 실행되든 작업 종류로 답하며, 이 작업 종류가 reasoning 수준(`xhigh`, `none`, `low`, `high`, `medium`)도 정합니다. 이 수준은 모델이 고정된 세션을 포함해 세션 reasoning이 `auto`일 때만 사용되며, 요청과 함께 전달된 수준이 여전히 우선합니다. 모든 subagent leg는 `model`을 지정해야 하며 `reasoning`(기본값 `auto`)을 추가할 수 있습니다. 지정된 모델은 `self_id` 세션에 고정된 모델을 덮어쓰고 그대로 사용됩니다. `auto`는 대신 세션에 고정된 모델을 사용하며, 세션도 `auto`일 때만 일반 dispatcher가 실행됩니다. reasoning이 `auto`이면 세션 설정을 따르고, 그것도 `auto`이면 모델 selector가 결정합니다. `read_guides`의 `subagent_dispatch` 주제는 각 작업 종류의 tier 순서를 전체적으로 한 단계 낮춘 형태(예: `code`는 A > B > C > S, `work`는 B > A > C > S)로 부모 모델에 참고용으로 제공하며, 코드가 이를 강제하지는 않습니다. 로컬 OpenAI 호환 엔드포인트는 `<name>@<model>`로 등록됩니다. 사용자 지정 엔드포인트 URL은 `config.json`의 `compats`에 보관되며, `/model add`가 일반 포트에서 감지하는 Ollama와 llama.cpp 기본값은 내장되어 있습니다. 기록이 모델 입력 window의 80%에 도달하면 compact됩니다. window 크기는 `llm-io.agenvoy.com`에서 가져오며, 실행 전에 최대 1시간에 한 번 갱신되고 vendor와 모델을 키로 사용합니다(`nvidia`와 `openrouter` 모델은 모델 이름 안의 vendor로 해석됩니다). `copilot@` 모델은 추가로 GitHub Copilot models API에서 Copilot 전용 모델 한도 캐시를 비동기로 미리 채우고 최대 24시간마다 갱신하며, 가능하면 각 chat 모델이 보고한 `max_context_window_tokens`를 사용합니다. 알 수 없는 Copilot 모델은 일반 128K window로 fallback하며, 목록에 없는 다른 모델도 128K를 사용합니다. TUI는 해석된 입력 window 대비 현재 context token을 표시하며, compaction은 그 window의 80%에서 시작합니다. prompt를 조립할 때 `official_guides/`의 세 계층을 주입합니다. 모든 모델에 `_base.md`, 모델 이름에 해당 vendor가 포함되면 `_vendor_<vendor>.md`(예: Anthropic의 모델 공통 가이드에서 추출한 `_vendor_claude.md`), 그다음 모델 이름이 파일 이름을 포함하는 모델 가이드(가장 긴 일치가 우선)입니다. 모델 가이드와 vendor 가이드가 모두 일치하지 않으면 `_base_unlisted.md`가 뒤의 두 계층을 대체합니다. Claude 키는 `.`과 `-`를 서로 같은 것으로 정규화해 비교하므로 `claude-opus-5.5.md`는 `claude-opus-5.5`와 Anthropic 자체 표기인 `claude-opus-5-5`에 모두 일치합니다. 세 계층은 단순 연결이 아니라 병합됩니다. 모든 `## Section`은 한 번만 나타나고, 뒤 계층의 항목은 그 아래에 덧붙으며, 글자 그대로 중복되는 항목은 제거됩니다. 가장 저렴한 권장 구성은 GitHub Copilot(월 $10)입니다. Ollama Cloud의 Free 플랜이 2026-11-09부터 pay-as-you-go로 바뀌었으므로 `ollama-cloud`의 `gemma4:31b`는 더 이상 무료 시작점으로 권장하지 않습니다.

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

`internal/agents/exec`는 책임별로 하위 패키지로 나뉘어 있으며, 메인 루프는 prompt를 조립하고 모델에 보내고 도구를 분배하는 일만 합니다.

- **`exec/model`**: `Route`는 명시적 모델, 세션 모델, selector(`selectWithLLM` / `selectWithDecision`, decision dispatcher가 켜져 있으면 둘이 경쟁하며, `config.SelectionPrompt`의 선택 prompt는 X 관련 요청에 X를 다룰 수 있는 `grok` / `xai` 모델을, 웹 검색이 필요한 요청에 `agy` 모델을 우선 배치합니다) 중 무엇을 쓸지 결정하고 fallback 목록을 만듭니다. `Next`는 실패 시 다음 후보를 고르고 `CheckAlive`로 health check를 수행합니다(compat 엔드포인트는 `/models`를 호출하고, 다른 provider는 probe 또는 health endpoint를 거칩니다).
- **`exec/subagent`**: `Exec`는 자식 세션을 생성하거나 다시 연결하고(`temp-` 세션은 기록을 읽지 않음), 부모의 작업 디렉터리, allow-all(작업 디렉터리로 제한되지 않음), `DeliverTo`를 상속하며, 파일 쓰기 도구와 지속적인 부작용이 있는 도구를 제외한 뒤 `exec.Run(..., isSub=true)`로 실행합니다. 동시에 최대 `min(MAX_CONCURRENT_TOOLS, MAX_CONCURRENT_SUBAGENTS)`개(CPU 코어 수의 절반, 최소 3)까지 병렬로 실행하며, 질문이 발생하면 `waitResume`이 답을 기다립니다.
- **`exec/hook`**: `Load`는 `exec.Run`마다 한 번 `~/.config/agenvoy/hooks`에서만 `<state>.py` / `<state>.js`를 수집합니다(`.py`가 `.js`보다 우선하며, 작업 디렉터리는 읽지 않습니다). `Run`은 `HOOK_TIMEOUT`을 적용해 `go_pkg_sandbox.Wrap`을 통해 해당 state의 JSON을 stdin으로 전달하고, stdout 마지막 줄 `{success, debug, error}`를 파싱합니다. `success: 0` 또는 비어 있지 않은 `error`만 차단으로 간주합니다. 실패하거나, 시간 초과되거나, 샌드박스를 적용할 수 없거나, 파싱할 수 없는 stdout을 출력한 스크립트는 건너뛰고 hook 로그로 보고하며 작업은 계속됩니다. `before_user_send`(재개 시에는 `after_ask_user`)는 작업을 취소하고, `before_tool_call`은 해당 호출만 실패시키며, `after_tool_call`은 모델이 그 도구를 쓰지 않도록 유도하고, `after_tool_error`와 `after_ask_user`는 `StopError`로 작업을 중지하며, `after_task_done` / `after_task_cancel`은 알림만 합니다. 통과한 hook의 `debug`는 TUI, 웹 채팅, 세션 로그를 위해 `EventHookLog`로 내보냅니다
- **`exec/chatbot`**: 새 채팅의 인증 코드는 daemon 로그에 기록되며, `config.json`에 설정된 관리자 채팅(`tg@<id>` / `dc@<id>`, 이미 인가된 채팅이어야 함)으로도 전달됩니다.
- **`exec/summary`와 `exec.Reset`**: daemon은 15분마다 rolling summary를 만들며, summary 모델을 우선 사용하고 그 모델이 cooldown 중이거나 내용이 너무 크면 메인 모델로 fallback합니다. decision model이 설정되어 있으면 병합 전에 노이즈 대화와 오래된 `key_decisions` / `past_discussions`를 제거합니다. `Reset(withSummary)`는 먼저 summary를 다시 만들고, 만들 수 없으면 중단하므로 context가 유실되지 않습니다.
- **`exec/compact`**: 첫 턴 이후 직전 턴의 input token이 window의 80%에 도달하면 먼저 오래된 기록을 추출한 다음 도구 기록을 compact합니다. context-too-long 오류는 `TrimRatio`를 거치는데, 먼저 decision model이 요청에 더 이상 필요 없는 도구 단계를 제거하게 하고(최신 단계와 `write_todo`는 유지) 이어서 `TrimFallback`으로 오래된 것부터 잘라냅니다. 모델이 바뀌면 도구 기록을 지우기 전에 `RawToolFallback`을 시도합니다.
- **Turn context와 steer**: 작업 디렉터리, `run_tool` 도구 목록(MCP 도구는 server prefix별로 묶임), Skill 목록, rolling summary, 같은 작업이 아직 실행 중인 백그라운드 작업, `CLAUDE.md` / `AGENTS.md`(가이드가 켜져 있을 때)는 매 턴 사용자 입력 앞에 놓이는 하나의 user 메시지로 주입되므로(템플릿은 `configs/prompts/system_prompt/inject/`) system prompt가 안정적으로 유지됩니다. decision model이 설정되어 있으면 Skill 목록은 요청과 관련된 Skill만, rolling summary는 요청과 관련된 `key_decisions` / `past_discussions` / `current_discussion` 항목만 남기며(decision model이 없거나 판단에 실패하면 모든 항목을 유지하고, 관련 항목이 하나도 없으면 summary를 넣지 않음), 사용 가능한 도구가 요청을 다루지 못하면 tool-gap 줄이 도구 제작 가이드를 안내합니다. 실행 중에 보낸 steer는 IPC로 큐에 들어가 다음 턴에 `inject/steer.md`로 주입되며, 세션 reset 시 지워집니다.
- **백그라운드 job**: 같은 턴에 시작된 `invoke_subagent` / `run_command` `background: true` leg는 `sessions/<id>/background/`에 하나의 job을 이루며, `objective`와 `next`를 가집니다. 시작한 작업은 이 때문에 pending 상태로 남지 않습니다. 시작한 작업의 pending 항목이 있는 동안에는 exec 루프가 매 턴 완료된 보고를 가져오거나(`TakeBackgroundReport`) 재개 시 `LoadResumeMessage`가 보고를 전달합니다. 시작한 작업이 끝난 뒤에는 `SettleBackground`가 job 전체를 기다리며 정리 중 상태로 표시하고 follow-up 출력을 각 leg 로그에 덧붙인 뒤 `objective`, `next`, 보고, 시작한 작업의 id로 새 작업을 실행하고, follow-up이 끝나면 로그 파일을 정리합니다. TUI는 `background_cancel` IPC frame으로 개별 leg를 취소합니다.
- **`agents/decision`**: `Ready`와 `Request`는 설정된 decision model을 해석하고 요청 텍스트를 준비하며, `Decide`는 3초 timeout으로 한 번 호출하고, `Batch`는 큰 입력을 크기와 질문 수로 나누며, `Confident`는 0.7 이상의 답을 채택합니다. decision model이 없거나 호출이 실패하면 모든 호출자는 기존 동작을 유지합니다. `Unrelated`는 어떤 내용이 요청과 관련 있는지 묻고, `Withhold`는 여기에 16,384자 하한을 더하며 세션당 특정 작업을 최대 한 번만 보류합니다. `fetch_page`, `read_files`(16,384자 미만 파일, 더 긴 파일은 블록 단위로 판단), `read_history(target=chat, mode=read)`가 이를 사용하므로 요청과 무관한 내용은 메인 모델에 도달하지 않습니다. 권장 모델은 `typesafe@jev-latest`(TypeSafe의 Jev)입니다.
- **반복 가드, 적응형 온도 상승, 소형 모델 프롬프트 및 연결 끊김 재시도**: 동일한 도구 호출은 캐시 출력 대신 충돌 오류를 반환하고 반복 횟수를 누적합니다(`repeatLimit = 5`에서 루프 중단). 유사한 `run_command` 호출은 정규화된 토큰 Jaccard 유사도(`>= 0.75`)와 참조 파일 내용 다이제스트로 차단합니다. 반복 횟수에 따라 샘플링 온도를 단계적으로 높이며(`isSmallModel`이 감지한 100B 미만 모델은 별도 임계값 사용), 100B 미만 모델에는 간결한 `system_prompt_small.md`를 적용합니다. 연결 끊김(`ECONNRESET`, `EPIPE`, `io.ErrUnexpectedEOF`)은 timeout 재시도 경로로 같은 모델을 재시도하고, 턴 내 `ReasoningContent`는 필요한 provider를 위해 유지한 뒤 `DBSessionHist` 인덱싱 전에 제거합니다.
- **오류 메시지**: 모든 오류는 `internal/utils/msg`의 `New` / `Wrap` / `Trace`를 통해 `[Label] target: reason` 형식으로 만들어집니다. label은 `Invalid`, `Not found`, `Denied`, `Conflict`, `Limit`, `Unavailable`, `Timeout`, `Upstream`, `Canceled`, `Internal`로 제한되며, 감싸는 계층은 가장 안쪽 label을 유지하므로 에이전트와 로그가 범주를 바로 판별할 수 있습니다.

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

내장 도구, 생성된 script 도구, 설치된 확장, MCP 도구는 하나의 레지스트리를 공유합니다. 모든 도구는 이름순으로 정렬됩니다. 도구 payload에는 `find_tools`, `run_tool`, `run_command`, `read_guides`, `write_todo`, `ask_user`, `read_files`, `write_file`의 전체 schema만 담기고, 나머지 도구는 매 턴 주입되는 TurnContext에 이름만 나열됩니다. 이들의 schema는 도구 payload에 다시 기록되지 않고 `find_tools(mode=search)`가 도구 출력으로 전달하며, 호출은 `run_tool(name, args)`를 거치므로 직렬화된 도구 블록이 세션 내내 바이트 단위로 동일하게 유지되어 prompt 캐시가 보존됩니다. `claude-code`와 `agy` provider는 `run_tool`을 받지 않습니다. 모든 도구 이름과 함께 같은 사전 로드 도구(`configs.PRELOAD_TOOLS`)의 전체 schema를 받아 그 도구들은 직접 호출하며, 그 밖의 도구는 `find_tools`가 schema를 반환한 뒤 이름으로 호출합니다. `find_tools`는 사전 로드 도구를 반환하지 않습니다. 실행 전에 executor는 금지 경로와 민감 경로, 명령 정책, 확인 요구 사항, 인자 검증, `run_command`의 shell AST 검증, OS 샌드박스를 확인합니다. 명령은 네트워크가 차단된 상태로 실행됩니다. 호스트에 접속해야 하는 호출은 `network: true`를 지정하며, 이 경우 확인을 요청하고 읽기 전용 허용 목록을 건너뜁니다. Command network를 끄면(`command_network_disabled`, `/config` → Command network, 기본값 켜짐) `network: true`는 확인 전에 거부되고, 출력이 `configs/jsons/network_error.json`과 일치하는 `network: false` 실패는 이 스위치 때문이라고 보고됩니다. argv `['sudo', ...]`와 `sandbox: false`는 시스템 비밀번호 확인 후 샌드박스 밖에서 실행되며, `rm`은 대신 파일을 휴지통으로 옮깁니다. 도구 확인은 다음 순서로 결정됩니다. 민감 경로 읽기는 항상 확인하고, 현재 실행의 allow-all은 확인을 건너뛰며, `restore_file(mode=restore)`과 파괴적 모드(`mode=remove`)는 항상 확인하고, URL에 대한 `open_file`은 항상 확인하며, 읽기 전용 도구와 읽기 전용 명령은 확인을 건너뛰고(`write_skill`, `write_tool`, `write_hook`은 예외가 아님), 마지막으로 사용자의 allow-list를 확인합니다(`~/.config/agenvoy/allow_tool`만 사용하며 작업 디렉터리는 읽지 않고, 항목은 `name` 또는 `name(argGlob)` 형식입니다. TUI `/tool` 명령과 대시보드의 Feature → Tools 탭에서 그 안의 script 도구를 켜고 끌 수 있으며, `tool.json`에 `always_allow`를 설정한 도구는 제외됩니다). 일반 도구 확인은 해당 도구 호출 하나를 허용할지 묻습니다. 제한 경로, `sudo` 명령, `sandbox: false` 명령은 모든 권한 모드에서 채널이 지원하는 경우 시스템 인증을 추가로 요구합니다. `run_command` 확인(foreground 또는 background)에는 dispatcher 모델이 세션 기록 없이 한 번의 호출로 만든 한 문장 설명이 붙습니다. 읽기 전용 `run_command` 호출은 확인 없이 동시에 실행됩니다. 거부하면 세 가지 선택지가 있습니다. 해당 호출 건너뛰기(에이전트에게 줄 이유를 선택적으로 첨부), 작업을 중단하고 pending 항목 유지, 작업을 취소하고 항목 삭제입니다. 금지 경로와 설정된 금지 명령은 즉시 거부됩니다. 금지 목록에 없는 명령이 허용 목록 검사에 실패하는 것은 아니지만, 일반 확인 절차에는 여전히 들어갈 수 있습니다.

파일 도구는 공유 경계 검사를 통해 경로를 해석합니다. `find_files`는 디렉터리 목록, 파일 이름 glob, regex 내용 검색을 지원합니다. glob 결과는 최근 수정된 순서로 정렬됩니다. 검색은 페이지 단위로 진행됩니다. `output=files`는 일치하는 각 경로와 일치 횟수, 처음 다섯 개 일치의 행 번호를 반환하므로 정확한 쿼리라면 바로 `read_files`로 넘어갈 수 있습니다. `output=content`는 일치하는 줄을 반환하며 선택적으로 `context_lines`를 붙일 수 있습니다. `multiline`은 regex를 파일 전체에 대해 매칭하므로 `.`이 줄바꿈을 넘지만 `^`와 `$`는 여전히 줄에 고정됩니다. 직렬화된 결과는 128 KiB로 제한됩니다. `read_files`는 텍스트와 지원되는 문서, 이미지, 오디오/비디오 형식을 일괄 처리하며, 텍스트 읽기는 기본적으로 2048줄 단위로 페이지가 나뉩니다. `write_file`은 파일을 쓰고 패치하며, `mode=remove`이면 파일 하나를 따로 옮겨 둡니다. `restore_file`은 기록된 버전을 나열하거나 가장 최근 버전을 디스크와 비교하며(`mode=list|read`), 기록된 버전 또는 한 작업이 건드린 모든 파일을 되돌립니다(`mode=restore`). 삭제와 복원은 항상 확인을 요청합니다. 일반 텍스트 파일의 경우 `lines`는 지정된 행의 양쪽으로 `context_lines`줄(기본값 64)을 읽고, 겹치는 구간은 병합하며, 건너뛴 텍스트는 `...` 줄로 표시합니다. 한 호출에서 같은 경로가 여러 번 나올 수 있으며 결과는 순서대로 이어 붙습니다. decision model이 설정되어 있으면 16,384자 미만 파일은 통째로 판단해 무관하면 보류하고, 더 긴 파일은 블록 단위로 걸러 무관한 연속 구간을 행 범위 표시로 대체하며, `full: true`는 이 필터를 건너뜁니다. `write_file`은 여전히 표시가 남아 있는 내용을 거부하므로, 다시 쓸 때 에이전트가 보지 못한 행이 사라지지 않습니다. `write_file`은 필수 인자 `mode`로 선택하는 write, patch, remove 모드를 제공합니다. 기존 파일을 쓰거나 패치하려면 같은 실행에서 앞서 `read_files`가 그 수정 시각을 기록했어야 하고, 디스크의 수정 시각이 그 뒤로 바뀌지 않았어야 합니다. 쓰기가 성공하면 이 표시가 갱신되므로 연속 패치에는 다시 읽을 필요가 없습니다. 패치 anchor가 정확히 일치하지 않으면 둥근 따옴표를 곧은 따옴표로 취급해 다시 시도하며, 대체 내용은 파일의 둥근 따옴표 스타일을 유지합니다. 파일 변경은 가능한 경우 SQLite 기록에 저장됩니다. 기록 저장에 실패해도 이미 완료된 파일 시스템 쓰기는 취소되지 않으며 호출자에게 보고됩니다. 긴 결과물은 `write_result`를 거치며(내용이 `<!DOCTYPE html>` 또는 `<html>`로 시작하면 HTML, 그 외에는 Markdown), 작업 디렉터리가 아니라 설정된 출력 디렉터리(`output_dir`, 기본값 `~/Downloads`, 해당 폴더가 없으면 `~/.config/agenvoy/download`)에 씁니다. HTML은 먼저 QuickUI mount, 인라인 script 문법, 템플릿 바인딩(QuickUI가 평가하지 않는 `{{ }}`와 `:if` 표현식 포함)을 검증하며, 하나라도 실패하면 쓰지 않고 문제 목록을 반환합니다. 사용자를 위해 만든 다른 파일도 요청에 위치가 지정되지 않으면 이곳에 저장됩니다. `run_command`는 프로세스가 종료될 때까지 기다리므로, 파일 watcher를 시작하는 명령(`--watch`, `chokidar`, 또는 watcher를 실행하는 package script, `sh -c`와 `package.json`까지 추적)은 실행 전에 거부됩니다. 이런 명령과 오래 걸리는 작업은 `background: true`로 실행되며, 즉시 task id를 반환하고 출력과 함께 작업을 재개합니다. 이 도구는 항상 출력을 감시합니다. 어떤 줄이 오류 키워드(`keywords`, 내장 기본 목록 있음)에 걸리면 명령이 계속 실행되는 동안 마지막 출력과 함께 작업을 재개하며, decision model이 설정되어 있으면 무해한 일치와 직전 보고의 반복은 먼저 걸러집니다. 실시간 출력은 명령이 끝날 때까지 `sessions/<id>/background/<task>.log`에 기록됩니다. 오래 걸리는 subagent leg도 같은 방식으로 `invoke_subagent`의 `background: true`를 거치며, 둘 다 TUI 요청에만 제공되고 auto mode에서는 제공되지 않습니다. decision model이 설정되어 있으면 `search_web`은 요청과 무관한 결과를 제거하고, `fetch_page`는 캐시 전에 markdown에서 페이지 chrome을 걷어내며, 전달 시점(새로 가져왔든 캐시에서든)에 짧은 페이지는 통째로 판단하고 긴 페이지는 블록 단위로 걸러 요청과 관련된 내용이 없으면 페이지를 보류합니다. 실시간 데이터에 필요한 도구가 없으면 에이전트는 먼저 `read_public_apis`로 키가 필요 없는 공개 API를 찾아 `http_request`로 호출합니다. 맞는 API가 없거나 사용자가 제공한 API에 키가 필요할 때만 script 도구를 만들고, 테스트하고, 보관합니다. Web Search와 파일 검색은 실시간 데이터나 로컬 데이터를 직접 제공합니다. RAG에는 내장 도구가 없으며 외부 MCP server를 통해 제공됩니다.

Skill은 고정된 순서로 스캔되며 같은 이름의 Skill은 처음 발견된 것이 적용됩니다(작업 디렉터리에서는 아무것도 읽지 않습니다). 순서는 `~/.config/agenvoy/skills/.system`, `~/.config/agenvoy/skills/.system_design`, `~/.config/agenvoy/skills`, 그다음 `~/.claude`, `~/.codex`, `~/.opencode`, `~/.copilot`, `~/.agents`의 skills입니다. `config.json`의 `skill_source_disabled`로 개별 소스를 비활성화할 수 있습니다. 스캔 대상 디렉터리 안의 다른 dot 폴더는 건너뜁니다. `.system`은 `make app` 또는 `make dev`를 실행할 때마다 `extensions/skills`에서 다시 만들어집니다. `.system_design`에는 TUI `/skill` 명령이 `github.com/agenvoy/skill-<name>`에서 clone하거나(체크 시) 삭제하는(체크 해제 시) 공식 Skill이 들어 있어서, 다시 빌드해도 제거되지 않습니다. 두 폴더의 Skill은 출처가 `system`으로 표시되며 대시보드에서 삭제할 수 없습니다. 에이전트 내부에서 `~/.config/agenvoy/skills`는 `write_skill`(write, patch, remove, 또는 바이너리 파일을 포함한 skill 디렉터리 전체의 copy)로만 쓸 수 있습니다. 신뢰된 skill을 건드리는 쓰기는 그 skill을 `trust_skill`에서 제거하고 사용자에게 `/skill`에서 다시 신뢰하도록 알립니다. `/<name>`으로 Skill을 활성화하면 합성된 `run_skill` 호출이 추가되며, 그 도구 결과에 실행 규칙과 해석된 SKILL.md가 담깁니다. system prompt는 Skill 유무와 관계없이 동일하므로 Skill 실행과 일반 채팅 사이를 오가도 prompt 캐시가 유지됩니다. compaction과 모델 전환은 도구 기록을 지우므로 Skill 내용도 함께 사라지며, 남은 단계는 todo 목록이 이어받습니다.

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

Skill, script tool, 훅은 같은 흐름으로 만들어집니다. agent는 해당 가이드(`skill_generate`, `tool_generate`, `hook_generate`)를 읽고 `write_skill`, `write_tool`, `write_hook`으로 씁니다. write, patch, `write_skill(mode=copy)`는 쓰고 나서 바로 프로세스 안에서 형식을 검사하고(`SKILL.md`는 `skill.Validate`, 도구 디렉터리는 `toolAdapter.Validate`, 훅 스크립트는 `hook.Validate`로 검사하며, 훅은 샌드박스에서 구문 검사도 실행), 결과에 `valid: <path>` 또는 `invalid: <path>`와 모든 문제를 붙입니다. 별도의 validate 모드는 없으며, agent는 사용자에게 묻지 않고 valid가 될 때까지 patch로 고칩니다. `SKILL.md` 이외의 skill 파일은 검사하지 않습니다. 그다음 코드를 한 번 실행합니다. skill 스크립트는 `run_command`, 도구와 훅은 `test_script`로 실행합니다.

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

모든 요청은 하나의 세션에 속합니다. 세션 ID prefix는 출처를 나타내며 `cli-`, `chat-`, `tg-`, `dc-`, `temp-` 중 하나입니다. 세션 설정, token 사용량(`claude`와 `claude-code`의 input에는 캐시 쓰기가 포함되며, 다른 provider가 캐시되지 않은 input을 보고하는 방식과 맞춘 것입니다), action 기록, 파일 기록은 SQLite(`history.db`)에 저장되고, 세션 디렉터리에는 메시지, summary, `action.log`, pending 질문이 보관됩니다. 활성 작업은 ToriiDB에 수명이 짧은 `action:<session>:<task>` 마커를 게시하고 실행 중에 갱신하므로, pending 목록에는 실제로 재개할 수 있는 작업만 표시됩니다. pending 요청에는 두 가지 라우팅 키가 있습니다. `Origin`은 listener(CLI/TUI, 웹, Telegram, Discord)를 선택하고, `DeliverTo`는 prompt와 결과를 받을 세션 창을 선택합니다. TUI 연결은 자신이 시작한 실행이 발생시킨 prompt만 받으며, 실행이 가진 창 hash로 매칭하므로 여러 TUI를 열어도 서로의 prompt를 보지 않습니다. 다른 출처의 실행(예: `cli-` 세션의 스케줄)에는 listener가 없으므로 timeout 후 pending으로 전환되는 경로를 따릅니다. subagent는 자체 세션에서 실행되지만 부모의 origin을 상속하고, 확인과 `ask_user` prompt를 부모 세션으로 돌려보냅니다. TUI에서 발생한 `ask_user`는 인라인으로 묻고 실행이 계속 살아 있습니다. 그 밖의 모든 출처에서는 실행이 멈추고 상태가 pending 항목에 기록되며(도구 인자는 4 KiB, 결과는 32 KiB로 제한하고 앞 3/4와 뒤 1/4를 유지), 나중의 답변이 이를 재개합니다. 작업은 세션별 동시 실행 슬롯을 두고 경쟁하기 전에 등록되므로, 대기 중인 작업도 보이고 취소할 수 있습니다. 사용자 취소(TUI 취소 또는 `ctrl+c`, **Abort task**, cancel API)는 작업의 pending 항목을 버립니다. 일시 정지나 그 밖의 중단은 실행을 멈추지만 항목은 재개 가능한 상태로 유지됩니다. 스케줄러는 반복 또는 일회성 scheduler Skill을 `app.RunSkill` / `exec.Stream`을 통해 최상위 작업으로 직접 실행합니다(`AllowAll`을 적용하고 관리용 및 TUI 전용 도구를 제외하므로, subagent 제한이나 30분 timeout 없이 `invoke_subagent`를 디스패치할 수 있습니다).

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

daemon은 runtime 설정을 불러오고, ToriiDB를 초기화하고, 오래된 실행 중 마커를 지우고, SQLite 기록 데이터베이스와 사용량 테이블을 이 순서대로 엽니다. 그런 다음 STT 전사기를 설정하고 채팅 도구를 등록하며(이미지와 오디오 생성을 포함한 다른 내장 도구는 모든 프로세스에서 package init 시 등록됩니다), 웹 asset을 동기화하고(각 다운로드는 `page/vendor.json`의 `sha384`와 일치해야 하며, 일치하지 않으면 쓰지 않고 동기화를 중단합니다), 샌드박스를 확인하고, subagent와 Skill scanner를 등록합니다. 그동안 MCP server는 백그라운드에서 비동기로 연결됩니다. 다음으로 스케줄러와 두 개의 시스템 cron(15분마다 summary, 30분마다 세션 정리), config와 세션 watcher, Telegram / Discord를 시작합니다. 마지막으로 웹 확인 listener를 등록하고, IPC socket을 열고, HTTP API(read-header timeout 10초)를 시작합니다. 대시보드는 바이너리에 내장되어 `/`에서 제공되며, 개발 중에는 `AGENVOY_PAGE_DIR`로 디스크에서 읽게 할 수 있습니다. 대시보드 텍스트는 `GET /v1/i18n`에서 오며, 이 endpoint는 `reply_lang`에 따라 `configs/jsons/locale/i18n`의 16개 사전 중 하나를 고릅니다(`auto`는 브라우저 언어를 따르고, 없는 키는 영어로 fallback합니다). HTTP API는 `127.0.0.1`과 `[::1]`에서 수신합니다. LAN access가 켜져 있으면(`lan_access_enabled`, `/config` → LAN access, 기본값 꺼짐) `app.SyncLANListeners`가 모든 사설 또는 IPv4 link-local 인터페이스 주소의 17989 포트에서도 수신하며, config watcher가 이를 실시간으로 켜고 끕니다. `lan_allowlist`를 설정하면 모든 route 앞에서 `lanAllowed`가 실행되어 목록에 없는 비 loopback 피어를 거부합니다. 이어서 모든 route는 `hostOnly`를 통과하며, 이는 `localhost`, `127.0.0.1`, `::1`, 또는 LAN access가 켜져 있을 때 해당 인터페이스 subnet 안의 IP 리터럴인 `Host`만 허용합니다. 여기에 더해 `localhostOnly()`(loopback 피어, LAN access가 켜져 있으면 해당 subnet 포함)가 세션 관리, 모델 라우팅 / tier / 우선순위, provider와 자격 증명, MCP 설정, 역할(`/v1/roles`, `/v1/role/*name`, `/v1/role`), script 도구(`/v1/tools`, `/v1/tool/*name`, `/v1/tool/allow`), Skill, hook, 스케줄, 허용 목록, runtime 설정, 파일, 사용량, 채널, 음성, 오류 메모리, daemon 로그, 시스템 업데이트를 보호합니다. 에이전트 실행(`/v1/send`), 확인, 취소, pending 작업, 세션 목록, 모델 목록(`/v1/models`), 버전, `/v1/i18n`, SSE 로그, `/v1/mcp/tools`, 대시보드의 정적 asset은 보호하지 않습니다. 대시보드의 System 탭에는 Command network, Hook network, LAN access, LAN 허용 목록을 위한 Security 섹션(`/v1/config/security`)과 Computer use, App decompiler를 위한 서드파티 확장 섹션(`/v1/config/computer_use`, `/v1/config/ghidra`)이 있으며, 실행 중인 버전을 최신 GitHub release와 비교하고 `agen update`를 실행하는 터미널(macOS는 Terminal.app, WSL distro는 `cmd.exe`를 거쳐, Linux는 터미널 에뮬레이터)을 열 수 있습니다. Telegram과 Discord는 daemon이 연결을 시작하므로 bot token만 있으면 됩니다. **v0.34.4**부터 이 채널들의 기본 음성 입력 → 음성 출력 루프는 일시 중지되었습니다. STT/TTS 도구는 여전히 오디오 파일을 생성해 두 채널 중 어느 쪽으로든 보낼 수 있습니다.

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

Agenvoy는 공식 `go-sdk` client를 통해 stdio 또는 streamable HTTP로 외부 MCP server에 연결하고, 카탈로그가 바뀌면 도구를 갱신하며, server instructions를 에이전트 system prompt에 추가하고, OAuth 로그인을 완료해 token과 client id를 keychain에 저장할 수 있습니다. 프리셋 connector(GitHub, Notion, Linear, Stripe 등 12개 호스팅 서비스; `configs/jsons/mcp_connectors.json`)는 한 번의 OAuth 로그인으로 호스팅 server를 추가하며, GitHub은 번들된 OAuth client를, 나머지는 client ID metadata document를 사용합니다. 에이전트는 `write_mcp`로 server를 직접 추가, 패치, 삭제, 재연결할 수 있습니다. Computer use는 CuaDriver를 stdio server `cua-driver`(`<절대 경로> mcp`)로 등록하며, 바이너리가 없으면 먼저 고정된 릴리스를 SHA-256으로 확인해 설치합니다. Linux에서는 `--legacy-mcp`와 Wayland 지원으로 시작하고, `mcp/linux_desktop.go`가 KDE와 GNOME 45–49의 창 캡처를 설정합니다. 에이전트는 `computer_use` 가이드에 따라 백그라운드로 조작하고, 백그라운드 입력이 실패한 뒤에만 포그라운드로 전환합니다. App decompiler(`runtime/ghidra`)는 또 다른 선택적 확장입니다. 필요하면 Homebrew로 Ghidra를 설치하고(Linux에서는 Homebrew도 함께 설치), 내장된 script 도구 `ghidra_analyze`를 `~/.config/agenvoy/tools/.system`에 기록하며, `ghidra_enabled`가 켜져 있으면 daemon이 시작할 때 다시 기록합니다. `runtime/extension`은 TUI(IPC 경유)와 대시보드를 위해 둘을 이름으로 전환하며, 설치는 daemon의 백그라운드 작업으로 실행되어 `runtime/install`을 통해 단계, 최신 출력, 경과 시간을 보고합니다. 반대 방향으로는 stdin이 터미널이 아닌 상태에서 `agen`을 실행하면 Claude Code, Codex, OpenCode 및 기타 MCP 호환 client에 MCP server를 제공합니다. 이 server는 에이전트의 도구 레지스트리를 공유하지 않고 에이전트를 실행하지도 않습니다. `script_*`와 `ext_*` 도구, 그리고 `tool_generate_guide`, `read_public_apis`, `list_tools`, `write_tool`, `test_script`, `store_secret`만 노출하므로, client는 공개 API를 찾거나 생성된 도구를 만들고 호출할 수 있습니다.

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

- 대시보드와 HTTP API는 LAN access가 컴파일되어 포함되고(`make app ENABLE_LAN=1`, build tag `lan`) 켜져 있지 않는 한 `127.0.0.1`과 `[::1]`에서만 수신합니다. 모든 route는 `Host` header를 검사하므로(`hostOnly`) DNS rebinding 페이지가 자기 도메인을 통해 접근할 수 없으며, 관리 route는 추가로 `localhostOnly()` 보호를 통과해야 합니다. 일반 브라우저나 채팅 봇 사용을 위해 호스트를 노출하지 않습니다. LAN access가 켜져 있으면 사설 subnet의 장치는 비밀번호 없이 API와 관리 route에 접근할 수 있지만, 제한된 승인(시스템 비밀번호)은 여전히 loopback에서만 받습니다. `lan_allowlist`를 설정하면 모든 route에서 목록의 IP와 CIDR 대역으로 제한됩니다.
- Telegram과 Discord는 로컬 daemon의 아웃바운드 연결을 사용하며 bot token만 필요합니다.
- 금지 경로와 금지 명령은 즉시 거부됩니다. `configs/jsons/denied_path.json`(`~/.config/agenvoy` 아래의 `.store`, `.telegram`, `.discord`, 브라우저 프로필, 메일과 비밀번호 저장소, 다른 CLI의 자격 증명)은 항상 `denied_path`에 병합됩니다. `~/.config/agenvoy`의 나머지 부분은 읽기 전용입니다. 읽을 수는 있지만 쓰기, 이동, 삭제는 할 수 없으며, `boundary.ResolveWrite`와 샌드박스 내부(macOS `deny file-write*`, Linux 읽기 전용 bind) 모두에서 막힙니다. 실행 중인 `agen` 실행 파일도 마찬가지로 읽기 전용이므로, 샌드박스 안의 명령이 다음 실행 시 샌드박스 밖에서 실행될 바이너리를 바꿔치기할 수 없습니다. 가장 깊은 규칙이 우선하므로 내장 `configs/jsons/writable_path.json`(`~/.config/agenvoy/download`)은 쓰기 가능한 상태로 남으며, 두 목록 모두 `config.json`에서 확장할 수 없습니다. 이 경로 규칙은 `config.json`의 나머지보다 먼저 로드되므로 그 파일이 손상되어도 유지됩니다. Linux에서는 존재하지 않거나 symlink인 금지 항목은 `bwrap` bind에서 제외됩니다. 따라서 에이전트는 자신의 관문을 스스로 느슨하게 할 수 없습니다. Agenvoy 자체의 쓰기(`write_skill`, `write_tool`, `write_hook`, 설정)는 샌드박스와 boundary 밖에서 프로세스 내부로 실행됩니다. `$HOME` 안의 민감 경로는 확인이 필요합니다. `$HOME` 밖에서의 파일 도구 읽기와 쓰기(`read_files`, `find_files`, `write_file`, `restore_file`, `open_file`), `sudo`, `sandbox: false`는 시스템 비밀번호도 필요합니다. 승인 범위는 해당 세션과 요청된 경로 또는 바이너리로 한정됩니다. `read_files`와 `find_files`는 go-pkg의 읽기 가능 목록에 있는 시스템 및 패키지 위치와 `readable_path` 항목을 확인 없이 읽습니다.
- Hook 스크립트는 `run_command`와 같은 OS 샌드박스에서 30초 제한으로 실행됩니다. Hook network를 끄지 않는 한(`hook_network_disabled`, `/config` → Hook network, 기본값 켜짐) 네트워크가 허용되며, 끈 상태에서 `network_error.json`과 일치하는 실패는 이 스위치를 안내합니다.
- 확인은 세 가지 신뢰 수준을 따르며, `toolCall`에서 호출마다 결정됩니다.
  - `⏸ safe`는 모든 쓰기, 명령, 읽기 전용이 아닌 도구 전에 묻습니다.
  - `⏵⏵ auto`(작업 디렉터리가 `~/.config/agenvoy` 밖에 있는 `$HOME`의 민감하지 않은 하위 디렉터리일 때만 적용되며, `filesystem.WorkDirAllowsAll`이 판단하고 TUI의 시작 모드도 이것으로 정합니다)와 **Yes, allow this turn**(`allowTurn`, 작업 디렉터리 제한 없음, pending 항목에 저장됨)은 모든 도구를 실행합니다. 세 가지 경우는 먼저 decision model로 갑니다(`unsafeByDecision`). `$HOME` 안이지만 작업 디렉터리 밖을 대상으로 하는 쓰기와 명령(`boundary.OutsideWorkDir`), 민감 경로를 건드리는 쓰기와 명령, 되돌릴 수 없는 명령(`isIrreversibleCommand`, Claude Code auto mode의 기본 차단 항목과 맞췄으며 allow rule로 건너뛸 수 없음)입니다. 확신 있는 저영향 답변이면 호출을 실행하고 해당 경로를 허가합니다(`boundary.Grant`). 그 밖의 경우는 decision model이 없거나 호출이 실패한 경우를 포함해 모두 묻습니다. `$HOME` 밖의 경로, `sudo`, `sandbox: false`는 여전히 비밀번호가 필요합니다.
  - `⚠ trust` 모드(TUI `Shift+Tab`, Web UI 모드 태그, 또는 `/v1/send`의 `mode: 2`. `ExecuteMeta.Trust`로 전달되며 pending 항목이나 백그라운드 job에는 기록되지 않음)와 신뢰된 skill·스케줄(`~/.config/agenvoy/trust_skill`만 사용하며 스케줄은 `scheduler/<name>`으로 저장, 작업 디렉터리는 읽지 않음. 레거시 `allow_skill` 파일은 처음 읽을 때 이름이 바뀜. 요청이 그 skill이나 스케줄을 실행할 때만)은 실행을 `TrustCtxKey`로 표시합니다. `$HOME` 밖의 경로, 민감 경로, 되돌릴 수 없는 명령을 포함해 모든 읽기와 쓰기가 통과하고 해당 경로가 허가되며, decision model 호출은 없습니다. `sandbox: false`도 실행되며, `sudo`(`RestrictedRunCommand`에서 오는 것)만 여전히 비밀번호를 요구합니다. subagent는 이 context 값을 상속합니다.
  - subagent는 작업 디렉터리로 제한되지 않습니다. 금지 경로와 금지 명령은 모든 수준에서 거부됩니다.
- `write_file`로 기존 파일을 쓰거나 패치하려면 같은 실행에서 그 파일에 대한 `read_files`가 성공한 뒤여야 하며, 그 이후 파일 수정 시각이 바뀌었으면 실패합니다. 새 파일은 사전 읽기가 필요하지 않습니다. 이 최신성 검사는 경로 경계와 권한 검사를 보완하는 것이며 대체하지 않습니다.
- 명령 실행은 shell AST 검증을 거치고 샌드박스에서 실행되며(macOS는 `sandbox-exec`, Linux는 `bwrap`), 네트워크는 차단됩니다. 호출이 `network: true`를 지정할 때만 열리며, 이는 auto mode 밖에서는 확인이 필요하고 Command network가 꺼져 있으면 즉시 거부됩니다. `$HOME` 밖에 쓰는 명령은 해당 호출에서 `write_paths`로 그 경로를 선언합니다. root가 필요한 명령은 argv `['sudo', ...]`(sudo 플래그 없음, `sh -c` 안에서는 사용 불가)를 사용하고 샌드박스 밖에서 `sudo -n`으로 실행되며, 취소는 `sudo`를 통해 SIGTERM으로 전달됩니다. 두 경우 모두 시스템 비밀번호로 승인합니다. 허가할 경로가 없는 샌드박스 차단은 `sandbox: false`로 다시 실행하라는 힌트를 반환합니다. script 도구 샌드박스는 네트워크를 켜 두고 `$HOME` 아래에만 씁니다. 샌드박스를 시작할 수 없으면(`bwrap`이 없거나 Ubuntu 24.04처럼 AppArmor가 차단하는 경우) 명령과 script 도구는 샌드박스 없이 실행되지 않고 `[Unavailable] sandbox:`와 이유와 함께 거부됩니다.
- TUI는 이벤트, 확인 창, 기록, 로그를 그리기 전에 제어 문자를 제거하므로(`tui/clean_text.go`) 외부 텍스트가 터미널에 명령을 보낼 수 없습니다.
- `app.Send`(`/v1/send`와 `agen -p` 뒤에 있는 함수)는 요청이 `enable_edit`을 지정했거나, 열린 웹 확인 listener가 없거나, `agen -p`에서 실행될 때(항상) API auto mode로 실행됩니다. 이 모드에서는 확인을 요청하지 않고, `enable_edit` / `--allow-edit`이 true가 아니면 읽기 전용이며, 실행이 `agen -p --skip-sandbox`도 아니고 요청이 `mode: 2`(trust)도 아닌 한 샌드박스 안에 머물고(`$HOME` 밖의 경로, `sudo`, `sandbox: false` 불가), `ask_user`, `store_secret`, 백그라운드 도구를 제외하며, 승인이 이어지지 않도록 매 요청 시작 시 세션의 경로 허가를 지웁니다. 차단된 호출은 허용에 필요한 플래그와 함께 거부됩니다. 요청의 `mode`(`0` safe, `1` auto, `2` trust)가 `ExecuteMeta.AllowAll` / `Trust`를 정합니다. 샌드박스 안의 프로그램(hook, script 도구, `network: true` 명령)이 loopback API에 접근할 수 있으므로 `--skip-sandbox`는 터미널에만 있습니다. `mode: 2`는 HTTP에서도 샌드박스를 해제하므로, 샌드박스 안의 프로그램을 포함한 모든 loopback 호출자가 이를 할 수 있습니다(감수하기로 한 위험).
- loopback도 LAN access subnet IP도 아닌 `Origin`을 가진 쓰기 요청(`POST`, `PUT`, `PATCH`, `DELETE`)은 거부되며, `/v1/send`는 JSON body만 받으므로 웹 페이지가 실행을 시작할 수 없습니다.
- `GET /v1/file`은 금지 경로와 민감 경로를 거부하며, 호출자가 이를 해제할 방법은 없습니다. OS opener를 실행하는 `GET /v1/file/open`은 loopback 연결만 받고(LAN 연결도 거부), `Sec-Fetch-Site`가 `same-origin`, `none`이거나 없을 때만 허용합니다. origin 검사는 쓰기 메서드만 다루므로, 그렇지 않으면 어떤 페이지의 `<img src>`로도 이를 트리거할 수 있기 때문입니다. 민감 경로이거나 `reveal=true`이면 대신 상위 폴더를 엽니다. 두 OAuth 로그인 스트림(`GET /v1/provider/:provider/oauth`, `GET /v1/mcp/oauth`)에도 같은 `Sec-Fetch-Site` 검사가 적용됩니다.
- `http_request`는 연결 시점(해석된 모든 IP)과 매 리디렉션마다 loopback과 사설 주소(`100.64.0.0/10` 포함)를 거부하므로, 허용된 호스트를 거친 리디렉션이나 DNS rebinding으로도 여기에 도달할 수 없습니다. `net_white_list` 호스트는 예외입니다.
- 도구 출력의 비밀 값은 모델, 로그, 기록에 도달하기 전에 형식 기반으로 마스킹됩니다(`internal/utils/secret`, 규칙은 `configs/jsons/secret_patterns.json`). 결과와 오류는 `toolregister.Dispatch`에서, 스트리밍 진행 상황은 `secret.Stream`을 통해, 백그라운드 보고도 마찬가지로 마스킹됩니다. `write_file`과 `run_command`는 daemon이 생성한 마스킹 값이 포함된 인자를 거부합니다.
- provider와 MCP OAuth token을 포함한 자격 증명은 repository가 아닌 OS keychain(macOS Keychain, Linux는 `secret-tool`)에 저장됩니다. `secret-tool`이 실패하면 mode 0600인 `~/.config/agenvoy/.secrets`로 fallback합니다(daemon 로그, 생성된 오디오와 이미지도 0600, 백그라운드 로그 디렉터리는 0700). 둘 다 값이 없을 때만 최후의 수단으로 같은 이름의 환경 변수를 읽습니다.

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
