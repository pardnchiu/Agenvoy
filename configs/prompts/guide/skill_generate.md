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
```

- `name`: lowercase letters, digits and hyphens, at most 128 characters, equal to the directory name; normalize the user's wording (`Plan Mode` → `plan-mode`), verb-led.
- `description`: at most 1024 characters; it is the only trigger, so every "when to use" goes here, not in the body. No other frontmatter fields.
- Body: imperative steps. Low-freedom (exact script and arguments) for fragile or order-dependent operations, plain guidance where several approaches work.
- Keep the body under 500 lines. Variant-specific detail goes to `references/<topic>.md`, linked one level deep from `SKILL.md` with when to read it; a reference over 100 lines starts with a table of contents. Each fact lives in one place.
- `scripts/`: deterministic code rewritten each time. `run_command` runs in the user's work directory, so `SKILL.md` calls scripts by absolute path (`~/.config/agenvoy/skills/<name>/scripts/x.py`), never `scripts/x.py`.
- `assets/`: files copied into the output (templates, fonts). `write_skill(mode=write)` writes text only.
- No README, CHANGELOG or install notes; create only the resource directories actually used.

### Secrets

A key the skill needs is named `<BRAND>_API_KEY` and lives in the OS keychain under service `agenvoy`, account = key name. Store a new one with `store_secret`, which takes the value from masked user input. Scripts read it from the keychain (macOS `security find-generic-password -s agenvoy -a <KEY> -w`, Linux `secret-tool lookup service agenvoy account <KEY>`). Never write a value into any skill file, ask for it with `ask_user`, or tell the user to `export` it.

### Editing an existing skill

`read_files` the current `SKILL.md` first, then `write_skill(mode=patch)` for targeted changes and `mode=write` only for a full rewrite. Keep the directory name and location unchanged unless the user asks to rename or move it.

### Finish

New and edited skills alike are done only after both checks pass:

1. Run every new or changed script once through `run_command`, using the exact absolute-path command `SKILL.md` gives (with `network: true` when it fetches), on input that covers the normal case and one error case; fix and rerun until the output matches what `SKILL.md` promises.
2. `write_skill(mode=validate, path="<name>")` (absolute or `~` path outside the Agenvoy skills directory). Fix every listed issue with `write_skill(mode=patch)` (`write_file` outside it) and validate again until it returns `valid`. `write_skill` already sets a mismatched or missing `name` to the directory name and reports it as `frontmatter fixed: ...`; a missing or overlong `description` stays yours to fix.

Reply with the skill path, the files it contains, and the outcome of both checks.
