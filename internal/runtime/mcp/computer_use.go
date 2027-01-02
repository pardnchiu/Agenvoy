package mcp

import (
	"context"
	"os"
	goruntime "runtime"
	"time"

	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/utils"
)

const (
	COMPUTER_USE_SERVER   = "cua-driver"
	DESKTOP_RESET_TIMEOUT = 20 * time.Second
)

var errNoDesktop = msg.New(msg.Unavailable, "graphical session", "not found (DISPLAY and WAYLAND_DISPLAY unset)")

func ComputerUseSupported() bool {
	return goruntime.GOOS == "darwin" || (goruntime.GOOS == "linux" && !utils.IsWSL() && !go_pkg_filesystem_reader.IsFile("/etc/alpine-release"))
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
	env := os.Environ()
	if goruntime.GOOS == "linux" {
		if env = utils.DisplayEnv(ctx); !utils.HasDisplay(env) {
			return errNoDesktop
		}
	}
	pinned := cuaDriver[goruntime.GOOS+"/"+goruntime.GOARCH].Version
	path := cuaDriverPath()
	if path == "" || goruntime.GOOS == "linux" && cuaDriverOutdated(ctx, path, pinned) {
		installed, err := installCuaDriver(ctx)
		if err != nil {
			return err
		}
		path = installed
	}
	if goruntime.GOOS == "linux" {
		setupLinuxDesktop(ctx, path, env)
	}

	cfg, err := Load()
	if err != nil {
		return err
	}
	cfg.Servers[COMPUTER_USE_SERVER] = computerUseServer(goruntime.GOOS, path)
	return Save(cfg)
}

func DisableComputerUse() error {
	cfg, err := Load()
	if err != nil {
		return err
	}
	server, ok := cfg.Servers[COMPUTER_USE_SERVER]
	if !ok {
		return nil
	}
	if goruntime.GOOS == "linux" {
		ctx, cancel := context.WithTimeout(context.Background(), DESKTOP_RESET_TIMEOUT)
		defer cancel()
		resetLinuxDesktop(ctx, server.Command, utils.DisplayEnv(ctx))
	}
	delete(cfg.Servers, COMPUTER_USE_SERVER)
	return Save(cfg)
}

func platformName() string {
	if utils.IsWSL() {
		return "WSL"
	}
	if go_pkg_filesystem_reader.IsFile("/etc/alpine-release") {
		return "Alpine Linux"
	}
	return goruntime.GOOS
}
