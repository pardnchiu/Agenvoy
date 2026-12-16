package file

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
	"github.com/pardnchiu/agenvoy/internal/utils"
)

var urlSchemeRegex = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]+:`)

var allowedURLSchemes = []string{"http", "https", "mailto", "x-apple.systempreferences", "ms-settings"}

func registOpenFile() {
	toolregister.Regist(toolregister.Def{
		Name:        "open_file",
		AlwaysAllow: true,
		Description: `Hands a file or URL to the OS default handler and returns the opened path: plays a video, shows an image, opens a PDF viewer, a system settings pane or a link.
Use for "open this file", "play the video", "show me the image", "open settings", and for open / xdg-open / start.
run_command cannot do this: its sandbox has no route to the app-launch service. Reading the contents instead → read_files.`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "Absolute, ~ or work-directory-relative file path, or a URL with scheme http, https, mailto, x-apple.systempreferences or ms-settings passed through as is (other schemes are rejected), e.g. '~/Downloads/report.pdf', 'relative/file.png', 'x-apple.systempreferences:com.apple.Desktop-Settings.extension', 'https://example.com'.",
				},
			},
			"required": []string{"path"},
		},
		Timeout: 10 * time.Second,
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Path string `json:"path"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
			}
			return OpenFile(ctx, e.WorkDir, e.SessionID, params.Path)
		},
	})
}

func IsOpenURL(path string) bool {
	return urlSchemeRegex.MatchString(strings.TrimSpace(path))
}

func OpenFile(ctx context.Context, workDir, sessionID, path string) (string, error) {
	absPath := strings.TrimSpace(path)
	if IsOpenURL(path) {
		scheme, _, _ := strings.Cut(absPath, ":")
		if !slices.Contains(allowedURLSchemes, strings.ToLower(scheme)) {
			return "", msg.New(msg.Denied, "open_file", "URL scheme %q is not allowed; only %s URLs can be opened", scheme, strings.Join(allowedURLSchemes, ", "))
		}
	} else {
		resolved, err := boundary.ResolveIn(sessionID, workDir, path)
		if err != nil {
			return "", msg.Trace("tools/file/boundary: ResolveIn", "", err)
		}
		absPath = resolved
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.CommandContext(ctx, "open", absPath)
	case "linux":
		bin, args, err := linuxOpenCmd(ctx, absPath)
		if err != nil {
			return "", msg.Trace("tools/file: linuxOpenCmd", "", err)
		}
		cmd = exec.CommandContext(ctx, bin, args...)
	case "windows":
		cmd = exec.CommandContext(ctx, "explorer", absPath)
	default:
		return "", msg.New(msg.Unavailable, "open_file", "unsupported platform %s", runtime.GOOS)
	}

	if _, err := cmd.CombinedOutput(); err != nil {
		return "", msg.Wrap(msg.Upstream, "exec: Cmd.CombinedOutput", absPath, err)
	}

	return fmt.Sprintf("opened %s", absPath), nil
}

func linuxOpenCmd(ctx context.Context, target string) (string, []string, error) {
	if utils.IsWSL() {
		if winPath, err := wslToWindowsPath(ctx, target); err == nil {
			if bin, err := exec.LookPath("cmd.exe"); err == nil {
				return bin, []string{"/c", "start", "", winPath}, nil
			}
		}
	}
	if bin, err := exec.LookPath("wslview"); err == nil {
		return bin, []string{target}, nil
	}
	if bin, err := exec.LookPath("xdg-open"); err == nil {
		return bin, []string{target}, nil
	}
	return "", nil, msg.New(msg.Unavailable, "opener", "no opener available (cmd.exe/wslview/xdg-open not found)")
}

func wslToWindowsPath(ctx context.Context, path string) (string, error) {
	bin, err := exec.LookPath("wslpath")
	if err != nil {
		return "", msg.Wrap(msg.Unavailable, "exec: LookPath", "wslpath", err)
	}
	raw, err := exec.CommandContext(ctx, bin, "-w", path).Output()
	if err != nil {
		return "", msg.Wrap(msg.Upstream, "exec: Cmd.Output", path, err)
	}
	return strings.TrimSpace(string(raw)), nil
}
