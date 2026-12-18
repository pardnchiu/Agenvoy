package mcp

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"

	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	go_pkg_http "github.com/pardnchiu/go-pkg/http"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/utils"
)

const (
	COMPUTER_USE_SERVER      = "cua-driver"
	CUA_DRIVER_INSTALL_URL   = "https://cua.ai/driver/install.sh"
	MAX_INSTALL_OUTPUT_BYTES = 2 << 10
)

func ComputerUseSupported() bool {
	return goruntime.GOOS == "darwin" || (goruntime.GOOS == "linux" && !utils.IsWSL())
}

func ComputerUseEnabled() bool {
	cfg, err := Load()
	if err != nil {
		return false
	}
	_, ok := cfg.Servers[COMPUTER_USE_SERVER]
	return ok
}

func EnableComputerUse(ctx context.Context) error {
	if !ComputerUseSupported() {
		return msg.New(msg.Invalid, "computer use", "not supported on %s", platformName())
	}
	path := cuaDriverPath()
	if path == "" {
		if err := installCuaDriver(ctx); err != nil {
			return err
		}
		if path = cuaDriverPath(); path == "" {
			return msg.New(msg.NotFound, "cua-driver", "installer finished but the binary is not on PATH or in ~/.local/bin")
		}
	}

	cfg, err := Load()
	if err != nil {
		return err
	}
	cfg.Servers[COMPUTER_USE_SERVER] = ServerConfig{Command: path, Args: []string{"mcp"}}
	return Save(cfg)
}

func DisableComputerUse() error {
	cfg, err := Load()
	if err != nil {
		return err
	}
	if _, ok := cfg.Servers[COMPUTER_USE_SERVER]; !ok {
		return nil
	}
	delete(cfg.Servers, COMPUTER_USE_SERVER)
	return Save(cfg)
}

func cuaDriverPath() string {
	if path, err := exec.LookPath("cua-driver"); err == nil {
		if abs, err := filepath.Abs(path); err == nil {
			return abs
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	path := filepath.Join(home, ".local", "bin", "cua-driver")
	if go_pkg_filesystem_reader.IsFile(path) {
		return path
	}
	return ""
}

func installCuaDriver(ctx context.Context) error {
	script, _, err := go_pkg_http.GET[string](ctx, nil, CUA_DRIVER_INSTALL_URL, nil)
	if err != nil {
		return msg.Wrap(msg.Unavailable, "go_pkg_http: GET", CUA_DRIVER_INSTALL_URL, err)
	}
	out, err := exec.CommandContext(ctx, "/bin/bash", "-c", script, "cua-driver-install", "--no-connect", "--no-test", "--no-modify-path").CombinedOutput()
	if err != nil {
		tail := strings.TrimSpace(string(out))
		if len(tail) > MAX_INSTALL_OUTPUT_BYTES {
			tail = tail[len(tail)-MAX_INSTALL_OUTPUT_BYTES:]
		}
		return msg.New(msg.Upstream, "cua-driver install", "%v: %s", err, tail)
	}
	return nil
}

func platformName() string {
	if utils.IsWSL() {
		return "WSL"
	}
	return goruntime.GOOS
}
