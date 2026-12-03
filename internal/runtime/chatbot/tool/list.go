package tool

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
	"github.com/pardnchiu/agenvoy/internal/utils"
)

func registListChatbot() {
	toolregister.Regist(toolregister.Def{
		Name:        "find_chatbots",
		SystemUse:   true,
		AlwaysAllow: true,
		Concurrent:  true,
		Description: `Authorized chats or channels of one platform (Telegram or Discord), each with its id and name.
Use for "which chats can you send to", "list my telegram groups / discord channels", and to get target_id before send_to_chatbot.
Sending the message itself → send_to_chatbot.`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"platform": platformParam(),
			},
			"required": []string{"platform"},
		},
		Handler: func(_ context.Context, _ *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Platform string `json:"platform"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
			}
			platform, err := parsePlatform(strings.TrimSpace(params.Platform))
			if err != nil {
				return "", err
			}

			var authPath string
			switch platform {
			case platformTelegram:
				authPath = filesystem.TelegramAuthPath
			case platformDiscord:
				authPath = filesystem.DiscordAuthPath
			}

			entries := utils.ListChats(authPath)
			if entries == nil {
				entries = []utils.ChatEntry{}
			}
			raw, err := json.Marshal(entries)
			if err != nil {
				return "", msg.Wrap(msg.Internal, "json: Marshal", "", err)
			}
			return string(raw), nil
		},
	})
}
