package image

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	go_llm_router "github.com/pardnchiu/go-llm-router/core"
	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
)

var mimeExt = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
}

type Request struct {
	Prompt      string
	AspectRatio string
	Size        string
	Quality     string
	Reference   string
	OutputFile  string
	WorkDir     string
	SessionID   string
}

func Generate(ctx context.Context, req Request) (string, error) {
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return "", msg.New(msg.Invalid, "prompt", "empty; describe the image to generate")
	}

	opts := go_llm_router.ImageOptions{
		AspectRatio: strings.TrimSpace(req.AspectRatio),
		Size:        strings.TrimSpace(req.Size),
		Quality:     strings.TrimSpace(req.Quality),
	}
	if ref := strings.TrimSpace(req.Reference); ref != "" {
		b64, mime, err := readReference(req.SessionID, req.WorkDir, ref)
		if err != nil {
			return "", err
		}
		opts.RefImageB64, opts.RefMime = b64, mime
	}

	result, name, err := generateSend(ctx, prompt, opts)
	if err != nil {
		return "", err
	}
	if result == nil || result.B64 == "" {
		return "", msg.New(msg.Upstream, name, "returned empty image; retry once, then ask the user to switch the image generation model")
	}

	raw, err := base64.StdEncoding.DecodeString(result.B64)
	if err != nil {
		return "", msg.Wrap(msg.Upstream, "base64: DecodeString", name, err)
	}

	path := outputPath(req, result.MimeType)
	if err := boundary.CheckWrite(path); err != nil {
		return "", err
	}
	if err := go_pkg_filesystem.CheckDir(filepath.Dir(path), true); err != nil {
		return "", msg.Wrap(msg.Internal, "go_pkg_filesystem: CheckDir", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		return "", msg.Wrap(msg.Internal, "os: WriteFile", path, err)
	}

	out := fmt.Sprintf("saved: %s\nmodel: %s\nbytes: %d", path, name, len(raw))
	if revised := strings.TrimSpace(result.Revised); revised != "" {
		out += "\nrevised prompt: " + revised
	}
	return out, nil
}

func readReference(sessionID, workDir, path string) (string, string, error) {
	if !filepath.IsAbs(path) {
		return "", "", msg.New(msg.Invalid, "reference", "not an absolute path; pass the full path to the png/jpg/webp file")
	}
	absPath, err := boundary.ResolveRead(sessionID, boundary.BaseDir(workDir), path)
	if err != nil {
		return "", "", err
	}
	raw, err := os.ReadFile(absPath)
	if os.IsNotExist(err) {
		return "", "", msg.New(msg.NotFound, absPath, "reference image does not exist; check the path, or leave reference blank to generate from the prompt alone")
	}
	if err != nil {
		return "", "", msg.Wrap(msg.Internal, "os: ReadFile", absPath, err)
	}

	mime := http.DetectContentType(raw)
	if _, ok := mimeExt[mime]; !ok {
		return "", "", msg.New(msg.Invalid, "reference", "%s is %s, not a png/jpg/webp image; pass an image file, or leave reference blank to generate from the prompt alone", absPath, mime)
	}
	return base64.StdEncoding.EncodeToString(raw), mime, nil
}

func generateSend(ctx context.Context, prompt string, opts go_llm_router.ImageOptions) (*go_llm_router.ImageResult, string, error) {
	name := Model()
	if name == "" {
		return nil, "", msg.New(msg.Unavailable, "image generation model", "not configured; ask the user to select one")
	}
	if !strings.Contains(name, "@") {
		name += "@"
	}

	agent, err := newAgent(ctx, name)
	if err != nil {
		return nil, name, err
	}

	img, ok := agent.(go_llm_router.ImageAgent)
	if !ok {
		return nil, name, msg.New(msg.Invalid, name, "configured but not an image generation model; ask the user to reconfigure it")
	}

	result, err := img.GenerateImage(ctx, prompt, opts)
	if err != nil {
		return nil, name, msg.Wrap(msg.Upstream, "go_llm_router: GenerateImage", name, err)
	}
	return result, name, nil
}

func outputPath(req Request, mime string) string {
	ext, ok := mimeExt[strings.ToLower(strings.TrimSpace(mime))]
	if !ok {
		ext = ".png"
	}

	target := strings.TrimSpace(req.OutputFile)
	if target == "" {
		return filepath.Join(filesystem.OutputDir(), "image-"+time.Now().Format("20060102-150405")+ext)
	}
	target = strings.TrimSuffix(target, filepath.Ext(target)) + ext
	if filepath.IsAbs(target) {
		return target
	}
	if dir := strings.TrimSpace(req.WorkDir); dir != "" {
		return filepath.Join(dir, target)
	}
	return filepath.Join(filesystem.OutputDir(), target)
}
