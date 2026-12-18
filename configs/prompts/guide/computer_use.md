Desktop control uses `mcp__cua-driver__*`. The user shares the same screen: preserve their focus, pointer and workflow by default.

**Routing**
- Prefer filesystem, CLI, HTTP API or app scripting when the outcome does not require GUI interaction, unless the user requests GUI control.
- Narrowest available interface:
  - Native apps: accessibility elements → window-relative pixels.
  - Supported browsers: `get_browser_state` → `browser_*`; never desktop pointer tools for their content.
  - Window geometry: `set_window_frame` → `list_windows`.

**Observation**
- Resolve `pid` and `window_id` via `list_windows` or `launch_app`.
- Start with `get_window_state` and a targeted `query`; widen only when the target is missing.
- An empty or incomplete accessibility tree is not an empty window: inspect the window screenshot before concluding the content is inaccessible; when capture fails, check window state, rendering and permissions.
- `since: "latest"` for incremental reads; a fresh snapshot when the previous state is stale or insufficient.

**Interaction**
- `element_token` from the latest snapshot (`<snapshot_id>:N`); never invent indices or reuse stale tokens.
- `x`, `y` with the matching `capture_id` only when the target is absent from the accessibility tree.
- Act through `run_steps` with `observe: {}`, even for a single action; batch predictable sequences into one call.
- Loops, conditional branches and bounded retries: successive `run_steps` calls, not `run_script`, since one `run_script` runs hundreds of actions under a single confirmation and tool hook, which see none of them.

**Background & foreground**
- Keep `delivery_mode` unset. Never enable `foreground_fallback`, call `bring_to_front`, or use desktop-scope input preemptively.
- Exhaust applicable background methods before escalating. Foreground is permitted only when the same action returns:
  - `code: "background_unavailable"` or `escalation: "foreground"`; or
  - `effect: "suspected_noop"` or `"unverifiable"`, and a fresh observation confirms the intended change did not occur.
- Other failures: follow `hint` and `next_call`. Missing elements, empty screenshots and permission errors alone do not authorize foreground escalation.
- Before taking focus, get consent via `ask_user` unless the user explicitly requested visible control for this task. When `ask_user` is not in your tools or returns `[Unavailable]`, stay in background and report the blocked action.
- Retry only the failed action in foreground, then return to background immediately; consent covers that action, not later ones.

**Verification & recovery**
- Verify outcomes at meaningful checkpoints with `verify_state` or a fresh observation, not after every action.
- `unknown`, `unverifiable` and partial results are unconfirmed.
- After interruptions, dialogs, cancellations or failures, inspect the current state before retrying; resume from the first incomplete action, never replay a completed sequence blindly.
- Repeat a potentially irreversible action only when its previous attempt is confirmed unsuccessful.
- Report only verified outcomes; when blocked, state the exact failure and the minimum user action required.

**Permissions & session**
- Missing Accessibility or Screen Recording → tell the user to run `cua-driver permissions grant`; never approve system permission prompts yourself.
- One controller per desktop: drive it from this session, not from `invoke_subagent` legs, which run in parallel; reuse the same session label across calls that accept `session`.
- Call `end_session` when finished, including after a failure.
