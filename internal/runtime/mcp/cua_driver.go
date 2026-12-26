package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	go_pkg_http "github.com/pardnchiu/go-pkg/http"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
)

const (
	CUA_DRIVER_APP     = "/Applications/CuaDriver.app"
	CUA_DRIVER_APP_BIN = CUA_DRIVER_APP + "/Contents/MacOS/cua-driver"
	LSREGISTER         = "/System/Library/Frameworks/CoreServices.framework/Versions/A/Frameworks/LaunchServices.framework/Versions/A/Support/lsregister"
)

type cuaDriverAsset struct {
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	Target string `json:"target"`
}

type cuaDriverRelease struct {
	Version string                    `json:"version"`
	URL     string                    `json:"url"`
	Assets  map[string]cuaDriverAsset `json:"assets"`
}

var cuaDriver = loadCuaDriver()

func loadCuaDriver() cuaDriverRelease {
	var release cuaDriverRelease
	if err := json.Unmarshal(configs.CuaDriver, &release); err != nil {
		panic(msg.Wrap(msg.Internal, "json: Unmarshal", "cua_driver.json", err))
	}
	return release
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

func installCuaDriver(ctx context.Context) error {
	platform := goruntime.GOOS + "/" + goruntime.GOARCH
	asset, ok := cuaDriver.Assets[platform]
	if !ok {
		return msg.New(msg.Invalid, "cua-driver", "no pinned release for %s", platform)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return msg.Wrap(msg.Internal, "os: UserHomeDir", "", err)
	}

	archive, err := downloadVerified(ctx, cuaDriver.URL+asset.File, asset.SHA256)
	if err != nil {
		return err
	}
	computerUse.setStep(STEP_INSTALL)
	tmp, err := os.MkdirTemp("", "cua-driver-*")
	if err != nil {
		return msg.Wrap(msg.Internal, "os: MkdirTemp", "", err)
	}
	defer os.RemoveAll(tmp)
	file := filepath.Join(tmp, asset.File)
	if err := os.WriteFile(file, []byte(archive), 0600); err != nil {
		return msg.Wrap(msg.Internal, "os: WriteFile", file, err)
	}

	link := filepath.Join(home, ".local", "bin", "cua-driver")
	if goruntime.GOOS == "darwin" {
		return installCuaDriverApp(ctx, file, tmp, strings.TrimSuffix(asset.File, ".tar.gz"), link)
	}
	return installCuaDriverPackage(ctx, file, filepath.Join(home, ".cua-driver", "packages"), cuaDriver.Version+"-"+asset.Target, link)
}

func downloadVerified(ctx context.Context, url, want string) (string, error) {
	computerUse.setStep(STEP_DOWNLOAD)
	computerUse.add("GET " + url)
	resp, err := go_pkg_http.GETStream(ctx, nil, url, map[string]string{"User-Agent": configs.APP_NAME})
	if err != nil {
		return "", msg.Wrap(msg.Unavailable, "go_pkg_http: GETStream", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<10))
		return "", msg.New(msg.Unavailable, "go_pkg_http: GETStream "+url, "HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var buf strings.Builder
	if _, err := io.Copy(io.MultiWriter(&buf, &downloadCounter{total: resp.ContentLength}), resp.Body); err != nil {
		return "", msg.Wrap(msg.Unavailable, "io: Copy", url, err)
	}
	body := buf.String()
	sum := sha256.Sum256([]byte(body))
	if got := hex.EncodeToString(sum[:]); got != want {
		return "", msg.New(msg.Upstream, "download "+url, "sha256 mismatch: want %q, got %q", want, got)
	}
	computerUse.add("sha256 " + want)
	return body, nil
}

type downloadCounter struct {
	done  int64
	total int64
}

func (d *downloadCounter) Write(raw []byte) (int, error) {
	d.done += int64(len(raw))
	detail := fmt.Sprintf("%.1f MB", float64(d.done)/1e6)
	if d.total > 0 {
		detail = fmt.Sprintf("%.1f / %.1f MB", float64(d.done)/1e6, float64(d.total)/1e6)
	}
	computerUse.setDetail(detail)
	return len(raw), nil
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
	computerUse.add("$ " + filepath.Base(name) + " " + strings.Join(args, " "))
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	computerUse.add(string(out))
	if err != nil {
		return msg.New(msg.Internal, "cua-driver install", "%s: %v: %s", filepath.Base(name), err, strings.TrimSpace(string(out)))
	}
	return nil
}
