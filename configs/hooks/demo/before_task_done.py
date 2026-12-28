import json
import os
import subprocess
import sys

CHECK = ["git", "diff", "--check"]


def main(data):
    print(
        f"session={data.get('session')} task_hash={data.get('task_hash')} time={data.get('time')}"
    )
    if not os.path.exists(".git"):
        return {"success": 1, "debug": "not a git repository, check skipped", "error": ""}
    done = subprocess.run(CHECK, capture_output=True, text=True)
    if done.returncode != 0:
        output = (done.stdout + done.stderr).strip()
        return {"success": 0, "debug": "", "error": f"{' '.join(CHECK)} failed:\n{output}"}
    return {"success": 1, "debug": f"{' '.join(CHECK)} passed", "error": ""}


raw = sys.stdin.read()
result = main(json.loads(raw) if raw.strip() else {})
print(json.dumps(result, ensure_ascii=False))
