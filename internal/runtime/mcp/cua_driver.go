package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	goruntime "runtime"
	"strings"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/runtime/install"
)

const (
	CUA_DRIVER_APP     = "/Applications/CuaDriver.app"
	CUA_DRIVER_APP_BIN = CUA_DRIVER_APP + "/Contents/MacOS/cua-driver"
	LSREGISTER         = "/System/Library/Frameworks/CoreServices.framework/Versions/A/Frameworks/LaunchServices.framework/Versions/A/Support/lsregister"
)

type cuaDriverAsset struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	SHA256  string `json:"sha256"`
	Target  string `json:"target"`
}

var cuaDriver = loadCuaDriver()

func loadCuaDriver() map[string]cuaDriverAsset {
	var assets map[string]cuaDriverAsset
	if err := json.Unmarshal(configs.CuaDriver, &assets); err != nil {
		panic(msg.Wrap(msg.Internal, "json: Unmarshal", "cua_driver.json", err))
	}
	return assets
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
	for _, path := range []string{filepath.Join(home, ".local", "bin", "cua-driver"), CUA_DRIVER_APP_BIN} {
		if go_pkg_filesystem_reader.IsFile(path) {
			return path
		}
	}
	return ""
}

func installCuaDriver(ctx context.Context) (string, error) {
	platform := goruntime.GOOS + "/" + goruntime.GOARCH
	asset, ok := cuaDriver[platform]
	if !ok {
		return "", msg.New(msg.Invalid, "cua-driver", "no pinned release for %s", platform)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", msg.Wrap(msg.Internal, "os: UserHomeDir", "", err)
	}

	archive, err := downloadVerified(ctx, asset.URL, asset.SHA256)
	if err != nil {
		return "", err
	}
	computerUse.SetStep(install.STEP_INSTALL, "")
	tmp, err := os.MkdirTemp("", "cua-driver-*")
	if err != nil {
		return "", msg.Wrap(msg.Internal, "os: MkdirTemp", "", err)
	}
	defer os.RemoveAll(tmp)
	file := filepath.Join(tmp, path.Base(asset.URL))
	if err := os.WriteFile(file, []byte(archive), 0600); err != nil {
		return "", msg.Wrap(msg.Internal, "os: WriteFile", file, err)
	}

	link := filepath.Join(home, ".local", "bin", "cua-driver")
	if goruntime.GOOS == "darwin" {
		return link, installCuaDriverApp(ctx, file, tmp, strings.TrimSuffix(filepath.Base(file), ".tar.gz"), link)
	}
	return link, installCuaDriverPackage(ctx, file, filepath.Join(home, ".cua-driver", "packages"), asset.Version+"-"+asset.Target, link)
}

func downloadVerified(ctx context.Context, url, want string) (string, error) {
	var buf strings.Builder
	if err := computerUse.Download(ctx, url, want, &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func installCuaDriverApp(ctx context.Context, archive, tmp, stage, link string) error {
	if _, err := os.Lstat(CUA_DRIVER_APP); err == nil {
		return msg.New(msg.Conflict, CUA_DRIVER_APP, "exists without a cua-driver binary; move it to the Trash and enable Computer use again")
	}
	if err := runInstall(ctx, "tar", "-xzf", archive, "-C", tmp); err != nil {
		return err
	}
	app := filepath.Join(tmp, stage, "CuaDriver.app")
	if err := runInstall(ctx, "codesign", "--verify", "--deep", "--strict", app); err != nil {
		return err
	}
	if err := runInstall(ctx, "ditto", app, CUA_DRIVER_APP); err != nil {
		if err := os.RemoveAll(CUA_DRIVER_APP); err != nil {
			slog.Warn("[Internal] os: RemoveAll",
				slog.String("path", CUA_DRIVER_APP),
				slog.String("error", err.Error()))
		}
		return err
	}
	if err := runInstall(ctx, LSREGISTER, "-f", CUA_DRIVER_APP); err != nil {
		return err
	}
	return replaceLink(CUA_DRIVER_APP_BIN, link)
}

func installCuaDriverPackage(ctx context.Context, archive, packages, name, link string) error {
	releases := filepath.Join(packages, "releases")
	if err := go_pkg_filesystem.CheckDir(releases, true); err != nil {
		return msg.Wrap(msg.Internal, "go_pkg_filesystem: CheckDir", releases, err)
	}
	stage, err := os.MkdirTemp(releases, ".install-*")
	if err != nil {
		return msg.Wrap(msg.Internal, "os: MkdirTemp", releases, err)
	}
	defer os.RemoveAll(stage)
	if err := os.Chmod(stage, 0755); err != nil {
		return msg.Wrap(msg.Internal, "os: Chmod", stage, err)
	}
	if err := runInstall(ctx, "tar", "-xzf", archive, "-C", stage, "--no-same-owner"); err != nil {
		return err
	}
	dir := filepath.Join(releases, name)
	if err := os.RemoveAll(dir); err != nil {
		return msg.Wrap(msg.Internal, "os: RemoveAll", dir, err)
	}
	if err := os.Rename(stage, dir); err != nil {
		return msg.Wrap(msg.Internal, "os: Rename", dir, err)
	}
	current := filepath.Join(packages, "current")
	if err := replaceLink(filepath.Join("releases", name), current); err != nil {
		return err
	}
	return replaceLink(filepath.Join(current, "cua-driver"), link)
}

func replaceLink(target, link string) error {
	if err := go_pkg_filesystem.CheckDir(filepath.Dir(link), true); err != nil {
		return msg.Wrap(msg.Internal, "go_pkg_filesystem: CheckDir", filepath.Dir(link), err)
	}
	tmp := fmt.Sprintf("%s.%d.tmp", link, os.Getpid())
	if err := os.Symlink(target, tmp); err != nil {
		return msg.Wrap(msg.Internal, "os: Symlink", tmp, err)
	}
	if err := os.Rename(tmp, link); err != nil {
		if err := os.Remove(tmp); err != nil {
			slog.Warn("[Internal] os: Remove",
				slog.String("path", tmp),
				slog.String("error", err.Error()))
		}
		return msg.Wrap(msg.Internal, "os: Rename", link, err)
	}
	return nil
}

func runInstall(ctx context.Context, name string, args ...string) error {
	return runInstallEnv(ctx, nil, name, args...)
}

func runInstallEnv(ctx context.Context, env []string, name string, args ...string) error {
	computerUse.Add("$ " + filepath.Base(name) + " " + strings.Join(args, " "))
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	computerUse.Add(string(out))
	if err != nil {
		return msg.New(msg.Internal, "cua-driver install", "%s: %v: %s", filepath.Base(name), err, strings.TrimSpace(string(out)))
	}
	return nil
}
