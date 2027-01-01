A schedule is a skill under `~/.config/agenvoy/skills/scheduler/<short>-<hash8>/SKILL.md` bound to a time with `write_schedule(mode=write)`. When the time comes, the daemon runs that SKILL.md body as its own task, not as a subagent, so the body may dispatch `invoke_subagent` legs. Write it as if this conversation were not available. The scanner skips `scheduler/`, so these skills never appear in the skill list or `/` completion.

Not this guide: a message carrying `[執行已存在 scheduler skill:`, a bare SKILL.md body, or "run skill X" without a time is an execution of an existing skill; run its body now.

### 1. Task and time

Both must be explicit before any other tool call:

- Task: an action to perform ("fetch HN headlines", "remind me to drink water").
- Time: a relative delay (`in 5 minutes`), a clock time or date (`15:00`, `tomorrow 9am`, `2026-12-01 09:00`) or a recurrence (`every 5 minutes`, `every day at 9`). Vague words (`later`, `after work`, `when free`) are not times, and "every day" without a time of day is incomplete.

Ask for whatever is missing in one `ask_user` call (both questions together when both are missing). Never fill a time with a default or a guess.

### 2. Normalize the time

- One-shot → `target="task"`: `+Xm` / `+Xh`, `HH:MM` (today, 24h), `YYYY-MM-DD HH:MM`.
- Recurring → `target="cron"`: `*/X * * * *`, `0 * * * *`, `MM HH * * *`, `MM HH * * N` (0 = Sunday), `MM HH D * *`.

### 3. Create the skill directory

1. `run_command(argv=["uuidgen"])`; the first 8 hex characters, lowercased, are `<hash8>`. Never invent it.
2. `<short>`: hyphen-case from the task, no hash; `<short>-<hash8>` stays within 128 characters. Never add a `scheduler-` prefix anywhere: the directory already says it.
3. `write_skill(mode=write, path="scheduler/<short>-<hash8>/SKILL.md")` with `name: <short>-<hash8>`, a one-line `description`, and `## 任務` / `## 輸出格式` sections.

To move an existing schedule to a new time, skip this step and reuse its full name (from the earlier reply, or `find_schedules`).

### 4. Write the body

Follow the `skill_generate` guide for content, with these overrides:

- The task was collected in step 1; do not ask again. Do not create another directory, rename or move this one.
- The body must stand alone: name concrete tools and arguments, assume no conversation context or predefined variables, and stay idempotent (or dedupe) when it repeats.
- Every tool it names must already have its schema in your tools or come back from `find_tools(mode=search)`; every skill it names must be in the skill list (do not `run_skill` to check). A missing name aborts the run silently.
- Scripts go in `scheduler/<short>-<hash8>/scripts/`, never `write_tool`.
- Output only the result text, plus one line naming what was written back to the skill when its self-improvement block changed something. The runtime delivers it to the caller (Discord sessions get it in the original channel, CLI/HTTP/TUI in session history), so never add notify steps (channel posts, webhooks, Discord MCP).
- A needed API key must already be in the keychain (`store_secret` now, before binding); the run cannot ask for one.

### 5. Bind and report

Before binding, finish the body with the `skill_generate` Finish checks, and no `[TODO` placeholder may remain.

`write_schedule(mode=write, target=<task|cron>, time=<value>, skill_name="<short>-<hash8>")`. A skill without a binding never runs. On failure (skill not found, bad cron, time already past) stop and report the reason.

Reply with the SKILL.md path, the full name, one-shot or recurring, and the next run time and ID from the `write_schedule` response.

### Example

"每 5 分鐘提醒我台積電最新股價" → task and time present → `*/5 * * * *`, cron → `uuidgen` → `tsmc-stock-watch-a3f9b2c1` → body: `## 任務` names the price tool found with `find_tools`; `## 輸出格式`: `台積電 2330.TW: NT$<price> (<change>%)` → `write_schedule(mode=write, target="cron", time="*/5 * * * *", skill_name="tsmc-stock-watch-a3f9b2c1")`.
