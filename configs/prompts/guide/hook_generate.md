A hook is a Python or JavaScript script Agenvoy runs at a fixed point of every task. It receives that point's data as JSON on stdin and answers whether the task may continue.

### Pick the state

The state name is also the file name; write_hook only accepts these names.

- Block a phrase, cap a token budget → `before_user_send` / `before_tool_call`.
- Log or alert on tool results, failures or answers → `after_tool_call` / `after_tool_error` / `after_ask_user`.
- Check the finished work and send the agent back to fix it, such as "run the tests before you finish" → `before_task_done`.
- Notify or record when a task ends → `after_task_done` / `after_task_cancel`.

### Fields on stdin

Every state receives `session`, `task_hash` and `time` (RFC 3339), plus the fields below; use only these. `tool_args` is the tool's arguments as a JSON string; `*_tokens` and `hit` cover the one call, `*_totals` the whole task so far; `hit` / `hit_totals` are the cache-hit percentage; `during_ms` is elapsed milliseconds.

- `before_user_send` → `input`
- `before_tool_call` → `tool_name`, `tool_args`, `input_totals`, `output_totals`, `hit_totals`
- `after_tool_call` → `tool_name`, `tool_args`, `tool_result`, `input_tokens`, `output_tokens`, `hit`, `input_totals`, `output_totals`, `hit_totals`, `during_ms`
- `after_tool_error` → `tool_name`, `tool_args`, `error`
- `after_ask_user` → `answers`, a list of `{"question", "answer"}`
- `before_task_done` / `after_task_done` → `input`, `result`, `input_totals`, `output_totals`, `hit_totals`, `during_ms`
- `after_task_cancel` → `input`, `error`, `input_totals`, `output_totals`, `hit_totals`

### Template

Python:

```python
import json
import sys


def main(data):
    return {"success": 1, "debug": "", "error": ""}


raw = sys.stdin.read()
result = main(json.loads(raw) if raw.strip() else {})
print(json.dumps(result, ensure_ascii=False))
```

JavaScript:

```javascript
function main(data) {
  return { success: 1, debug: "", error: "" };
}

const raw = require("fs").readFileSync(0, "utf8");
const result = main(raw.trim() ? JSON.parse(raw) : {});
console.log(JSON.stringify(result));
```

### Write it

1. Analyze the request: what to block, log or notify, and which state above fires at that point.
2. Check the fields that state receives in "Fields on stdin", and `read_files` `~/.config/agenvoy/hooks/<state>.py` (or `.js`; `.py` wins when both exist) to see whether a hook is already installed.
3. Write the hook. When one is installed, each state has one file, so add the new rule with `write_hook(mode=patch, name=<state>)`, copying `old_string` from that script, instead of replacing what it already does. When none is installed, create it with `write_hook(mode=write, name=<state>)` from the template, putting the rule in `main(data)` and keeping its stdin parsing and final print. `write_hook` writes without asking; do not use write_file for hooks.
4. Test the script. Every write or patch reports valid or every issue; fix the listed issues with `write_hook(mode=patch)` until it reports valid. Then run `test_script(path=~/.config/agenvoy/hooks/<state>.py or .js, input=...)` with input that exercises the new rule, not run_command. Loop until it is right: an error or an unexpected `success` in the last stdout line → fix it with `write_hook(mode=patch)` → `test_script` again. Stop once it returns the expected `success` and message.

### Output

The last stdout line must be `{"success": 1|0, "debug": "...", "error": "..."}` with all three fields:

- Pass: `success: 1`; a non-empty `debug` is shown to the user as the hook's result (`after_task_done`: written to the daemon log).
- Block: `success: 0` with the reason in `error`. `before_tool_call` skips that call and returns the tool name and reason to the agent as its result; `after_tool_call` keeps the result and sends the agent a steer message with the tool name and reason; in both the task carries on. `before_user_send`, `after_tool_error` and `after_ask_user` stop the task and show `Cancel: <State>: <error>`. `before_task_done` gives the agent the reason and lets it continue, then runs again on its next answer; after 3 retries in one task the task ends anyway and the reason is shown to the user. `after_task_done` / `after_task_cancel` run after the task has ended, so blocking there has no effect. `after_task_done` runs in the background: the task does not wait for it, and its start, end and errors go to the daemon log only.
- Earlier stdout lines and stderr go to the debug log only; use them for tracing.
- A crash, a non-JSON last line, or running past the time limit (5 minutes for `before_task_done` and `after_task_done`, 30 seconds for every other state) skips the hook: the task goes on as if it passed and a `skipped` line is shown to the user (`after_task_done`: written to the daemon log).

The script runs sandboxed in the task's work directory and may only write under the home directory; keep it to the standard library of Python or Node.js.
