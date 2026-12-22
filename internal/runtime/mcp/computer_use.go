package mcp

import (
	"context"
	goruntime "runtime"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/utils"
)

const COMPUTER_USE_SERVER = "cua-driver"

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
			return msg.New(msg.NotFound, "cua-driver", "installed %s but the binary is not on PATH or in ~/.local/bin", cuaDriver.Version)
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

func platformName() string {
	if utils.IsWSL() {
		return "WSL"
	}
	return goruntime.GOOS
}
