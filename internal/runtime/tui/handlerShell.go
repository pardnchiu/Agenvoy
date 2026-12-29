package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
	osexec "os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/agents/sudo"
	"github.com/pardnchiu/agenvoy/internal/runtime/ipc"
)

var sudoWord = regexp.MustCompile(`(^|[\s;&|(])sudo(\s|$)`)

type shellPassword struct {
	command string
	workDir string
}

type shellDone struct {
	command  string
	workDir  string
	output   string
	exitCode int
	err      error
}

func runShell(command, workDir, password string) {
	ctx, cancel := context.WithTimeout(context.Background(), configs.RUN_COMMAND_TIMEOUT)
	defer cancel()
	send(agentExec{cancel: func(error) { cancel() }})

	if sudoWord.MatchString(command) {
		if password == "" && !sudo.Cached(ctx) {
			send(shellPassword{command: command, workDir: workDir})
			return
		}
		if password != "" {
			if err := sudo.Verify(ctx, password); err != nil {
				send(shellDone{command: command, workDir: workDir, err: err})
				return
			}
		}
	}

	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}
	cmd := osexec.CommandContext(ctx, shell, "-c", command)
	cmd.Dir = workDir
	out, err := cmd.CombinedOutput()

	if errors.Is(ctx.Err(), context.Canceled) {
		send(agentExecDone{err: context.Canceled})
		return
	}

	done := shellDone{
		command: command,
		workDir: workDir,
		output:  go_pkg_utils.TruncateString(strings.TrimRight(string(out), "\n"), configs.MAX_PENDING_RESULT_BYTES),
	}
	var exitErr *osexec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exitErr):
		done.exitCode = exitErr.ExitCode()
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		done.err = fmt.Errorf("[Timeout] %s: exceeded %s", command, configs.RUN_COMMAND_TIMEOUT)
	default:
		done.err = fmt.Errorf("[Internal] %s: %w", command, err)
	}
	send(done)
}

func (t TUI) startShell(raw, command string) (tea.Model, tea.Cmd) {
	t.activity = "shell"
	workDir := t.cwd
	return t, tea.Batch(
		tea.Sequence(tea.Println(messageBlock(raw, t.width)+"\n"), func() tea.Msg {
			go runShell(command, workDir, "")
			return nil
		}),
		t.spinner.Tick,
	)
}

func (t TUI) openShellPassword(msg shellPassword) (tea.Model, tea.Cmd) {
	t.running = false
	t.cancelExec = nil
	return t.openInput("System password:", msg.command, "", inputPassword, func(t TUI, value string) (tea.Model, tea.Cmd) {
		return t.startShellSudo(msg.command, msg.workDir, value)
	})
}

func (t TUI) startShellSudo(command, workDir, password string) (tea.Model, tea.Cmd) {
	if password == "" {
		return t, notice(msgWarn("[Canceled] sudo: no password entered") + "\n")
	}
	t.running = true
	t.activity = "shell"
	t.runStartedAt = time.Now()
	go runShell(command, workDir, password)
	return t, t.spinner.Tick
}

func (t TUI) handleShellDone(msg shellDone) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		t.running = false
		t.cancelExec = nil
		return t, notice(msgError(msg.err.Error()) + "\n")
	}

	output := msg.output
	if output == "" {
		output = "(no output)"
	}
	input := strings.NewReplacer(
		"{{.WorkDir}}", msg.workDir,
		"{{.Command}}", msg.command,
		"{{.ExitCode}}", strconv.Itoa(msg.exitCode),
		"{{.Output}}", output,
	).Replace(strings.TrimSpace(configs.InjectShellRun))

	t.activity = ""
	t.runStartedAt = time.Now()
	frame := ipc.Frame{Type: ipc.FrameRun, SessionID: t.currentSessionID, Rayload: &ipc.Payload{Input: input, WorkDir: msg.workDir, AllowAll: t.agentMode >= agentModeAuto, Trust: t.agentMode == agentModeTrust}}

	return t, tea.Sequence(tea.Println(shellBlock(msg.exitCode, output, t.width)+"\n"), func() tea.Msg {
		go runExec(frame)
		return nil
	})
}

func shellBlock(exitCode int, output string, width int) string {
	lineStyle := lipgloss.NewStyle().Background(colShellBg).PaddingLeft(2).Width(max(width, 3))
	var lines []string
	if exitCode != 0 {
		lines = append(lines, errorStyle.Background(colShellBg).Render(fmt.Sprintf("exit %d", exitCode)))
	}
	for line := range strings.SplitSeq(cleanText(output), "\n") {
		lines = append(lines, whiteStyle.Background(colShellBg).Render(line))
	}
	for i, line := range lines {
		lines[i] = lineStyle.Render(line)
	}
	return strings.Join(lines, "\n")
}
