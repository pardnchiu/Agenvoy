package command

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	go_pkg_sandbox "github.com/pardnchiu/go-pkg/sandbox"
	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/session/config"
	toolsfile "github.com/pardnchiu/agenvoy/internal/tools/file"
	"github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
	"github.com/pardnchiu/agenvoy/internal/utils"
	"github.com/pardnchiu/agenvoy/internal/utils/secret"
)

var BARE_ONLY_COMMANDS = map[string]bool{"sh": true, "bash": true, "sudo": true, "su": true, "rm": true, "cd": true, "open": true}

func deniedCommandErr(binary string) error {
	return msg.New(msg.Denied, "run_command", "%s is on denied_command and can never run; it cannot be approved and retrying changes nothing", binary)
}

var errSudoInShell = msg.New(msg.Denied, "sudo", "cannot elevate inside sh -c; call run_command with argv ['sudo', '<binary>', ...<args>] instead, which asks the user for the system password and runs outside the sandbox. For %s", systemPackageRoute)

func sudoArgv(argv []string) ([]string, error) {
	if len(argv) < 2 {
		return nil, msg.New(msg.Invalid, "sudo", "needs the command to elevate, e.g. ['sudo', 'rm', '/usr/local/bin/tool']")
	}
	target := argv[1]
	if strings.HasPrefix(target, "-") {
		return nil, msg.New(msg.Invalid, "sudo", "flags are not accepted (%q); pass ['sudo', '<binary>', ...<args>]", target)
	}
	binary := filepath.Base(target)
	if binary != target {
		return nil, msg.New(msg.Invalid, "sudo", "%q must be a bare command name (%q), not a path", target, binary)
	}
	if binary == "sudo" || binary == "su" {
		return nil, msg.New(msg.Invalid, "sudo", "%s cannot be nested under sudo", binary)
	}
	if slices.Contains(filesystem.DeniedCommand, binary) {
		return nil, deniedCommandErr(binary)
	}
	return append([]string{"sudo", "-n"}, argv[1:]...), nil
}

var errOpenCommand = msg.New(msg.Denied, "open", "the sandbox has no route to the app-launch service (error -54); call open_file with the file path or URL instead")

const systemPackageRoute = "a system package → Host OS's package manager: argv ['sudo', '<manager>', ...] (e.g. ['sudo', 'apt-get', 'install', '-y', '<pkg>']), or ['brew', 'install', '<pkg>'] with sandbox: false, never sudo; only when Host OS names none, check with command -v"

func runCommand(ctx context.Context, e *tooltypes.Executor, argv, writePaths []string, network, unsandboxed bool, background *backgroundSpec) (string, error) {
	if len(argv) == 0 {
		return "", msg.New(msg.Invalid, "argv", "requires a non-empty array, e.g. [\"git\", \"status\"]")
	}

	if masked := secret.FindMasked(strings.Join(argv, "\n")); masked != "" {
		return "", msg.New(msg.Invalid, "argv", "contains %q, a redacted value from a tool result, not the real text; read the original inside this command (e.g. . ./.env, security find-generic-password) instead", masked)
	}

	binary := filepath.Base(argv[0])
	denied := filesystem.DeniedCommand

	if binary != argv[0] && BARE_ONLY_COMMANDS[binary] {
		return "", msg.New(msg.Invalid, "run_command", "%q must be a bare command name (%q), not a path", argv[0], binary)
	}

	if (binary == "sh" || binary == "bash") && len(argv) >= 3 && argv[1] == "-c" {
		if slices.Contains(denied, binary) {
			return "", deniedCommandErr(binary)
		}
		if strings.TrimSpace(argv[2]) == "" {
			return "", msg.New(msg.Invalid, binary+" -c", "requires a non-empty command string")
		}
		if err := validateShellScript(argv[2], denied); err != nil {
			return "", err
		}
	} else {
		if binary == "cd" {
			return "", msg.New(msg.Invalid, "cd", "the work directory is set by the user and cannot be changed here; pass absolute paths, or ['sh','-c','cd <dir> && <command>'] for a single command")
		}
		if slices.Contains(denied, binary) {
			return "", deniedCommandErr(binary)
		}
		if binary == "sudo" {
			elevated, err := sudoArgv(argv)
			if err != nil {
				return "", err
			}
			argv = elevated
			unsandboxed = true
		}
		if binary == "open" && runtime.GOOS == "darwin" {
			return "", errOpenCommand
		}
		if binary == "rm" {
			return toolsfile.MoveToTrash(ctx, e, argv[1:], "rm")
		}
	}

	if background == nil {
		if err := checkWatchArgs(argv, e.WorkDir, 0, map[string]bool{}); err != nil {
			return "", err
		}
	}

	binds, err := boundary.WriteBinds(e.SessionID, e.WorkDir, writePaths)
	if err != nil {
		return "", err
	}
	sandboxOpt := &go_pkg_sandbox.Option{Network: go_pkg_sandbox.NetworkDeny}
	if network {
		sandboxOpt.Network = go_pkg_sandbox.NetworkAllow
	}
	if len(binds) > 0 {
		sandboxOpt.MinimalBinds = &go_pkg_sandbox.BindSpec{
			WriteScope: go_pkg_sandbox.WriteHome,
			ReadWrite:  binds,
		}
	}
	if unsandboxed {
		sandboxOpt = &go_pkg_sandbox.Option{AllowAll: true}
	}

	if background != nil {
		return startBackgroundCommand(ctx, e, argv, binds, sandboxOpt, background)
	}

	ctx, cancel := context.WithTimeout(ctx, configs.RUN_COMMAND_TIMEOUT)
	defer cancel()

	cmd, err := go_pkg_sandbox.Wrap(ctx, argv[0], argv[1:], e.WorkDir, sandboxOpt)
	if err != nil {
		return "", msg.Wrap(msg.Internal, "go_pkg_sandbox: Wrap", "", err)
	}
	relaySudoCancel(cmd, argv)

	sink := &progressWriter{send: tooltypes.Progress(ctx), redact: secret.Stream()}
	cmd.Stdout = sink
	cmd.Stderr = sink

	err = go_pkg_sandbox.Run(cmd)
	output := sink.text()
	if err != nil {
		reason := strings.TrimSpace(output)
		if reason == "" {
			reason = err.Error()
		} else {
			reason = err.Error() + ": " + reason
		}
		label := msg.Upstream
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			label = msg.Timeout
		}
		return "", msg.New(label, "run_command", "%s%s", go_pkg_utils.TruncateString(reason, 1024), failureHint(output, binds, unsandboxed, network))
	}

	if strings.TrimSpace(output) == "" {
		return "[exit 0] the command succeeded and printed nothing", nil
	}
	return output + outputHint(output, binds, unsandboxed, network), nil
}

const progressInterval = 500 * time.Millisecond

func relaySudoCancel(cmd *exec.Cmd, argv []string) {
	if argv[0] != "sudo" {
		return
	}
	cmd.Cancel = func() error {
		return cmd.Process.Signal(syscall.SIGTERM)
	}
}

type progressWriter struct {
	mu      sync.Mutex
	buf     strings.Builder
	pending strings.Builder
	last    time.Time
	send    func(string)
	redact  func(string) string
	carry   string
}

func (w *progressWriter) Write(raw []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.buf.Write(raw)
	data := w.carry + string(raw)
	cut := strings.LastIndexAny(data, "\r\n") + 1
	w.carry = data[cut:]
	w.pending.WriteString(w.redact(data[:cut]))

	if time.Since(w.last) < progressInterval {
		return len(raw), nil
	}
	line := lastLine(w.pending.String())
	w.pending.Reset()
	w.last = time.Now()
	if line != "" {
		w.send(line)
	}
	return len(raw), nil
}

func (w *progressWriter) text() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.String()
}

func lastLine(chunk string) string {
	for line := range strings.SplitSeq(strings.TrimRight(chunk, "\r\n"), "\n") {
		chunk = line
	}
	return strings.TrimSpace(go_pkg_utils.TruncateString(chunk, 200))
}

const sandboxWriteNext = "\n\nnext: the sandbox only allows writes under %s, so these were refused: %s; ownership is not the problem, so do not run chown or chmod and do not ask the user to → call run_command again now with this exact command and write_paths: [%s]. The call itself asks the user for approval, so do not answer or end the task before it returns"

const networkRetryAdvice = `

[agenvoy] if this is a network problem, re-run this exact command with network: true; do not answer or end the task before that retry.`

const networkOffAdvice = `

[agenvoy] if this is a network problem: this step needs the network, and Command network is disabled by the user, so network: true is refused. Tell the user to enable it (/config → Command network).`

const sandboxRetryAdvice = `

[agenvoy] if the sandbox caused this, re-run this exact command with sandbox: false; that call asks the user for the system password. Do not answer or end the task before that retry.`

const setuidNext = "\n\nnext: %s did not run, because it is a setuid program and the sandbox never runs those; its output is missing above → call run_command again now with sandbox: false for that program only. The call itself asks the user for approval, so do not answer, skip it or report it as unavailable before it returns"

const permissionNext = "\n\nnext: a permission was refused. File without the execute bit, or a login rejected by a remote host → fix that. Anything else was refused by the sandbox → call run_command again now with sandbox: false for the refused part only; root-owned target → argv ['sudo', ...] instead. The call itself asks the user for approval, so do not answer, skip it or report it as unavailable before it returns"

var blockedBinaryPattern = regexp.MustCompile(`(?m)(?:^|[\s'])(/[^\s':]+)(?:: |' failed: )Operation not permitted`)

func blockedSetuid(output string) []string {
	var list []string
	for _, match := range blockedBinaryPattern.FindAllStringSubmatch(output, -1) {
		info, err := os.Stat(match[1])
		if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSetuid == 0 || slices.Contains(list, match[1]) {
			continue
		}
		list = append(list, match[1])
	}
	return list
}

func outputHint(output string, bound []string, unsandboxed, network bool) string {
	if !utils.IsNetworkError(output) && !isPermissionError(output) {
		return ""
	}
	return failureHint(output, bound, unsandboxed, network)
}

func failureHint(output string, bound []string, unsandboxed, network bool) string {
	if unsandboxed {
		return ""
	}
	if blocked := blockedSetuid(output); len(blocked) > 0 {
		return fmt.Sprintf(setuidNext, strings.Join(blocked, ", "))
	}
	if isPermissionError(output) && (network || !utils.IsNetworkError(output)) {
		return cmp.Or(sandboxWriteHint(output, bound), permissionNext)
	}
	hint := ""
	if !network {
		if cfg, err := config.Load(); err == nil && cfg.CommandNetOff {
			hint = networkOffAdvice
		} else {
			hint = networkRetryAdvice
		}
	}
	return hint + sandboxRetryAdvice
}

var permissionMarkers = []string{
	"not writable", "permission denied", "operation not permitted",
	"read-only file system", "eacces",
}

var absPathPattern = regexp.MustCompile(`(^|[\s"'(])(/[A-Za-z0-9._@+\-/]{2,})`)

func isPermissionError(output string) bool {
	lower := strings.ToLower(output)
	return slices.ContainsFunc(permissionMarkers, func(m string) bool { return strings.Contains(lower, m) })
}

func refusedPaths(output string) [][]string {
	var list [][]string
	for line := range strings.SplitSeq(output, "\n") {
		if isPermissionError(line) {
			list = append(list, absPathPattern.FindAllStringSubmatch(line, -1)...)
		}
	}
	if len(list) == 0 {
		return absPathPattern.FindAllStringSubmatch(output, -1)
	}
	return list
}

func sandboxWriteHint(output string, bound []string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	seen := map[string]bool{}
	var list []string
	for _, match := range refusedPaths(output) {
		one := strings.TrimRight(match[2], ".,:;)")
		if one == "" || seen[one] || strings.HasPrefix(one, home) {
			continue
		}
		if slices.ContainsFunc(bound, func(b string) bool { return one == b || strings.HasPrefix(one, b+"/") }) {
			continue
		}
		if isSystemBinary(one) {
			continue
		}
		seen[one] = true
		list = append(list, one)
	}

	list = shortestRoots(list)
	if len(list) == 0 {
		return ""
	}

	quoted := make([]string, 0, len(list))
	for _, one := range list {
		quoted = append(quoted, strconv.Quote(one))
	}
	return fmt.Sprintf(sandboxWriteNext, home, strings.Join(list, ", "), strings.Join(quoted, ", "))
}

var systemBinDirs = []string{"/usr/bin/", "/bin/", "/usr/sbin/", "/sbin/", "/usr/libexec/"}

func isSystemBinary(path string) bool {
	return slices.ContainsFunc(systemBinDirs, func(d string) bool { return strings.HasPrefix(path, d) })
}

func stableRoot(path string) string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return path
	}
	parts := strings.Split(trimmed, "/")
	if len(parts) < 3 {
		return path
	}
	return "/" + parts[0] + "/" + parts[1]
}

func shortestRoots(list []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, one := range list {
		root := stableRoot(one)
		if seen[root] {
			continue
		}
		seen[root] = true
		out = append(out, root)
	}
	if len(out) > 5 {
		out = out[:5]
	}
	return out
}

func RestrictedRunCommand(toolName, toolArgs string) []string {
	if toolName != "run_command" {
		return nil
	}
	var p struct {
		Argv    []string `json:"argv"`
		Sandbox *bool    `json:"sandbox"`
	}
	if json.Unmarshal([]byte(toolArgs), &p) != nil {
		return nil
	}
	if len(p.Argv) > 0 && p.Argv[0] == "sudo" {
		return []string{"sudo: " + strings.Join(p.Argv[1:], " ")}
	}
	if p.Sandbox == nil || *p.Sandbox {
		return nil
	}
	return []string{"outside sandbox: " + strings.Join(p.Argv, " ")}
}
