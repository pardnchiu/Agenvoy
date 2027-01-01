A skill is a directory with a `SKILL.md`; its frontmatter `description` sits in every session's skill list, the body loads only when the skill runs. Write it for another agent: only what that agent would not know on its own.

### Where it goes

- Agenvoy global (default): `~/.config/agenvoy/skills/<name>/` → `write_skill` only, path relative to the skills directory (`<name>/SKILL.md`); run_command and write_file cannot write there.
- Shared with Claude Code, only when the user asks: `~/.claude/skills/<name>/` → `write_file`.
- Always a directory plus `SKILL.md`, never `<name>.md`. Project-level `.skills` / `.claude/skills` are never loaded.

### Before writing

1. Collect the concrete requests that should trigger it and what each should produce; when they are not clear, ask every open question in one `ask_user` call.
2. For each step, reuse before building: an existing skill from the skill list → reference `/<skill>` and add only what is specific here; an existing tool found with `find_tools(mode=search)` → name it with its parameters. Only when neither exists, put a script in this skill's own `scripts/`; never `write_tool`, whose global tool costs tokens on every request and outlives the skill.

### SKILL.md

```
---
name: <name>
description: <what it does; when to use it: the user's phrasings, file types, tasks>
---

# <Title>

<steps, tools, output format>

<self-improvement and CHANGELOG blocks, see below>
```

- `name`: lowercase letters, digits and hyphens, at most 128 characters, equal to the directory name; normalize the user's wording (`Plan Mode` → `plan-mode`), verb-led.
- `description`: at most 1024 characters; it is the only trigger, so every "when to use" goes here, not in the body. Other frontmatter fields only when the user asks for them.
- Body: imperative steps. Low-freedom (exact script and arguments) for fragile or order-dependent operations, plain guidance where several approaches work.
- Keep the body under 500 lines. Variant-specific detail goes to `references/<topic>.md`, linked one level deep from `SKILL.md` with when to read it; a reference over 100 lines starts with a table of contents. Each fact lives in one place.
- `scripts/`: deterministic code rewritten each time. `run_command` runs in the user's work directory, so `SKILL.md` calls scripts by absolute path (`~/.config/agenvoy/skills/<name>/scripts/x.py`), never `scripts/x.py`.
- `assets/`: files copied into the output (templates, fonts). `write_skill(mode=write)` writes text only.
- No README or install notes; `CHANGELOG.md` only once there is a change to record. Create only the resource directories actually used.

### Wording

Applies to `SKILL.md`, `references/` and `CHANGELOG.md`, on creation and on every edit:

- Keep the meaning; drop filler, connectives and detours. One point per line, stated directly.
- State each rule once, where it applies. Do not repeat a heading, another line or what a script already shows. Same action under different conditions is two rules: keep both.
- Tables → lists or `A → B` lines.
- Goal and success criteria over step-by-step procedure, except where order matters or a step cannot be undone.
- `when X → Y` over `ALWAYS` / `NEVER` / `CRITICAL`; say what to do rather than what to avoid.
- Give a reason only where it helps decide a case the rule does not list, or where an external limit forces the rule; keep it to one clause.
- Keep exact: trigger conditions with their qualifiers (`any`, `only`, `unless`, `would`), paths, thresholds, commands, tool and parameter names, error strings. An example beats a description of it.
- No advice on how to think and no "double-check" steps; name the check and its pass condition instead.

Before: `In order to make sure that the report is correct, it is important to always double-check the totals before you write the file.`
After: `Totals differ from the API's sum → stop, report both numbers, write no file.`

### Self-improvement and CHANGELOG blocks

Every skill, scheduled ones included, ends with these two blocks, so a correction made in one run holds in the next. The blocks below are an example for a skill `weekly-sales-report` that writes `report.md`. Each time a skill is generated, rework them into the version that fits that skill, in the language of its body:

```
## Self-improvement

When a run hits one of these, write it back to this skill in the same run:

- User corrects the wording, order or columns of the report → the output format section
- A wrong total is found after the report was written → `scripts/check_totals.py`, so the next run stops on it
- The sales API renames or drops a field → `scripts/fetch.py`
- User rejects a chart or metric → `references/decisions.md`, with the reason

Write only what applies to later runs, not this run's one-off values. Rewrite the existing rule instead of adding a second one, worded as tersely as the CHANGELOG block asks. Nothing to write back → change nothing.

The final output lists what was written back and why.

## CHANGELOG

Each change to this skill updates `CHANGELOG.md` in the same change, creating it when missing:

- Set `Last updated` to today
- Behavior removed, or an earlier `report.md` must change → add to `Breaking changes`: `- <what to find> → <what to change it to>`, one line each, newest first; additions and plain fixes stay out
- Wording: keep the meaning, drop filler and connectives, state the point directly; no account of what happened, a reason only for an external limit; strings, paths and values to match stay verbatim

Before updating an earlier `report.md`, check it against `Breaking changes` and fix every hit.
```

The `CHANGELOG.md` such a skill ends up with, created at its first change, never as an empty file:

```markdown
# Changelog

Last updated: 2026-03-09

## Breaking changes

- `report.md` has a `## Top 10` section → rename to `## Top products`, keep 5 rows
- Amounts written as `$1,200.00` → `USD 1,200`
```

Fit them to the skill from what it actually does:

- Cases: go through its steps and ask what a user would correct, what its checks could miss, which source, API or command could change, and which choices the user settles. Keep only those that can happen here (a schedule has no user to correct it mid-run), add the ones only this skill has.
- Targets: the step, script or reference of this skill that the case changes; `something changes → update the skill` tells the next run nothing. With no script or reference to point at, name the `SKILL.md` section; do not create a file just to have a target.
- CHANGELOG: name the files this skill writes and what in them could go stale. A skill that writes none drops the `earlier report.md` clause and the last sentence.
- Wording line of the CHANGELOG block: keep it in every skill; later runs edit the skill without reading this guide.
- Write-back stays on in every skill: a scheduled run and a skill that writes no output files still fix their own skill files in the same run, without waiting for the user to allow it.
- Length: a small skill needs two or three cases, not the example's count.

### Secrets

A key the skill needs is named `<BRAND>_API_KEY` and lives in the OS keychain under service `agenvoy`, account = key name. Store a new one with `store_secret`, which takes the value from masked user input. Scripts read it from the keychain (macOS `security find-generic-password -s agenvoy -a <KEY> -w`, Linux `secret-tool lookup service agenvoy account <KEY>`). Never write a value into any skill file, ask for it with `ask_user`, or tell the user to `export` it.

### Editing an existing skill

`read_files` the current `SKILL.md` first, then `write_skill(mode=patch)` for targeted changes and `mode=write` only for a full rewrite. Keep the directory name and location unchanged unless the user asks to rename or move it. Add the self-improvement and CHANGELOG blocks when they are missing, and record the edit as the CHANGELOG block says.

### Finish

New and edited skills alike are done only after all four checks pass:

1. Run every new or changed script once through `run_command`, using the exact absolute-path command `SKILL.md` gives (with `network: true` when it fetches), on input that covers the normal case and one error case; fix and rerun until the output matches what `SKILL.md` promises.
2. `SKILL.md` is `valid`: every `write_skill` write or patch of `SKILL.md` reports `valid` or every frontmatter issue; fix the listed issues with `write_skill(mode=patch)` until it reports `valid`.
3. `SKILL.md` and `references/` follow Wording: reread once, cut every line whose removal changes nothing the agent does.
4. `SKILL.md` ends with the self-improvement and CHANGELOG blocks, naming cases and files of this skill, nothing copied from the `weekly-sales-report` example.

Reply with the skill path, the files it contains, and the outcome of the checks.
