package audio

import (
	"context"
	"strings"

	go_llm_router "github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
)

type STTRequest struct {
	Audio    []byte
	MimeType string
}

func Transcribe(ctx context.Context, req STTRequest) (string, error) {
	name := Model(STT)
	if name == "" {
		return "", msg.New(msg.Unavailable, "speech-to-text model", "not configured; ask the user to select one")
	}

	agent, err := newAgent(ctx, name)
	if err != nil {
		return "", err
	}

	// NOTE: 限制為 STTAgent, 防呆
	stt, ok := agent.(go_llm_router.STTAgent)
	if !ok {
		return "", msg.New(msg.Invalid, name, "configured but not a speech-to-text model; ask the user to reconfigure it")
	}

	result, err := stt.Transcribe(ctx, req.Audio, go_llm_router.STTOptions{
		Prompt:   strings.TrimSpace(configs.TranscriptPrompt),
		MimeType: req.MimeType,
	})
	if err != nil {
		return "", msg.Wrap(msg.Upstream, "go_llm_router: Transcribe", name, err)
	}
	return result.Text, nil
}
