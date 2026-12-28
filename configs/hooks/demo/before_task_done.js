const { spawnSync } = require("child_process");
const fs = require("fs");

const CHECK = ["git", "diff", "--check"];

function main(data) {
  console.log(`session=${data.session} task_hash=${data.task_hash} time=${data.time}`);
  if (!fs.existsSync(".git")) {
    return { success: 1, debug: "not a git repository, check skipped", error: "" };
  }
  const done = spawnSync(CHECK[0], CHECK.slice(1), { encoding: "utf8" });
  if (done.status !== 0) {
    const output = `${done.stdout ?? ""}${done.stderr ?? ""}${done.error ?? ""}`.trim();
    return { success: 0, debug: "", error: `${CHECK.join(" ")} failed:\n${output}` };
  }
  return { success: 1, debug: `${CHECK.join(" ")} passed`, error: "" };
}

const raw = fs.readFileSync(0, "utf8");
const result = main(raw.trim() ? JSON.parse(raw) : {});
console.log(JSON.stringify(result));
