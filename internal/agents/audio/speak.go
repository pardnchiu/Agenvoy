package audio

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	go_llm_router "github.com/pardnchiu/go-llm-router/core"
	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
)

var mimeExt = map[string]string{
	"audio/ogg":   ".ogg",
	"audio/opus":  ".ogg",
	"audio/wav":   ".wav",
	"audio/x-wav": ".wav",
	"audio/mpeg":  ".mp3",
	"audio/mp3":   ".mp3",
	"audio/aac":   ".aac",
	"audio/flac":  ".flac",
}

type TTSRequest struct {
	Text       string
	Voice      string
	OutputFile string
	WorkDir    string
	SessionID  string
}

func Speak(ctx context.Context, req TTSRequest) (string, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return "", msg.New(msg.Invalid, "text", "empty; provide the content to convert to speech")
	}

	approved, err := boundary.ResolveOutput(req.SessionID, req.WorkDir, "generate_audio", req.OutputFile)
	if err != nil {
		return "", err
	}

	result, modelName, err := speakSend(ctx, text, go_llm_router.TTSOptions{
		Voice: strings.TrimSpace(req.Voice),
		// NOTE: OpenAI TTS 指定 ogg/opus (針對 tg / dc 的 bubble player) 其他的自動判斷 (純傳檔案)
		Format: "opus",
	})
	if err != nil {
		return "", err
	}
	if len(result.Audio) == 0 {
		return "", msg.New(msg.Upstream, modelName, "returned empty audio; retry once, then ask the user to switch the text-to-speech model")
	}

	path, err := boundary.GeneratedPath(approved, "audio", audioExt(result.MimeType))
	if err != nil {
		return "", err
	}
	if err := go_pkg_filesystem.CheckDir(filepath.Dir(path), true); err != nil {
		return "", msg.Wrap(msg.Internal, "go_pkg_filesystem: CheckDir", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, result.Audio, 0600); err != nil {
		return "", msg.Wrap(msg.Internal, "os: WriteFile", path, err)
	}
	return fmt.Sprintf("saved: %s\nmodel: %s\nbytes: %d", path, modelName, len(result.Audio)), nil
}

func speakSend(ctx context.Context, text string, opts go_llm_router.TTSOptions) (*go_llm_router.TTSResult, string, error) {
	name := Model(TTS)
	if name == "" {
		return nil, "", msg.New(msg.Unavailable, "text-to-speech model", "not configured; ask the user to select one")
	}

	agent, err := newAgent(ctx, name)
	if err != nil {
		return nil, name, err
	}

	// NOTE: 限制為 TTSAgent, 防呆
	tts, ok := agent.(go_llm_router.TTSAgent)
	if !ok {
		return nil, name, msg.New(msg.Invalid, name, "configured but not a text-to-speech model; ask the user to reconfigure it")
	}

	result, err := tts.Speak(ctx, text, opts)
	if err != nil {
		return nil, name, msg.Wrap(msg.Upstream, "go_llm_router: Speak", name, err)
	}
	return result, name, nil
}

func audioExt(mime string) string {
	base, _, _ := strings.Cut(mime, ";")
	if ext, ok := mimeExt[strings.ToLower(strings.TrimSpace(base))]; ok {
		return ext
	}
	return ".wav"
}
