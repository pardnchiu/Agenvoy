package webapp

import (
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_http "github.com/pardnchiu/go-pkg/http"
	"github.com/pardnchiu/go-pkg/utils/msg"

	agenvoy_webui "github.com/pardnchiu/agenvoy-webui"
	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/runtime"
)

type asset struct {
	Path   string `json:"path"`
	URL    string `json:"url"`
	SHA384 string `json:"sha384"`
}

func SyncAsset(ctx context.Context) error {
	stamp := filepath.Join(filesystem.VendorDir, ".version")
	if current, err := go_pkg_filesystem.ReadText(stamp); err == nil && current == runtime.CurrentVersion {
		return nil
	}

	raw, err := manifest()
	if err != nil {
		return err
	}

	var list []asset
	if err := json.Unmarshal(raw, &list); err != nil {
		return msg.Wrap(msg.Internal, "json: Unmarshal", "", err)
	}

	if err := go_pkg_filesystem.CheckDir(filesystem.VendorDir, true); err != nil {
		return msg.Wrap(msg.Internal, "go_pkg_filesystem: CheckDir", "", err)
	}

	client := &http.Client{Timeout: 60 * time.Second}
	for _, item := range list {
		body, _, err := go_pkg_http.GET[string](ctx, client, item.URL, map[string]string{"User-Agent": configs.APP_NAME})
		if err != nil {
			return msg.Wrap(msg.Upstream, "download", item.Path, err)
		}
		sum := sha512.Sum384([]byte(body))
		if got := "sha384-" + base64.StdEncoding.EncodeToString(sum[:]); got != item.SHA384 {
			return msg.New(msg.Upstream, "download "+item.Path, "sha384 mismatch: want %q, got %q", item.SHA384, got)
		}
		if err := go_pkg_filesystem.WriteFile(filepath.Join(filesystem.VendorDir, item.Path), body, 0644); err != nil {
			return msg.Wrap(msg.Internal, "write", item.Path, err)
		}
		slog.Debug("webapp asset downloaded",
			slog.String("path", item.Path),
			slog.Int("bytes", len(body)))
	}

	return go_pkg_filesystem.WriteFile(stamp, runtime.CurrentVersion, 0644)
}

func manifest() ([]byte, error) {
	if dir := os.Getenv("AGENVOY_PAGE_DIR"); dir != "" {
		content, err := go_pkg_filesystem.ReadText(filepath.Join(dir, "vendor.json"))
		if err != nil {
			return nil, msg.Wrap(msg.Internal, "go_pkg_filesystem: ReadText", "", err)
		}
		return []byte(content), nil
	}

	raw, err := agenvoy_webui.FS.ReadFile("vendor.json")
	if err != nil {
		return nil, msg.Wrap(msg.Internal, "agenvoy_webui: FS.ReadFile", "", err)
	}
	return raw, nil
}
