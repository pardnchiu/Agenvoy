package tool

import (
	"slices"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"
)

const (
	platformTelegram = "telegram"
	platformDiscord  = "discord"
)

var platformEnum []string

func platformParam() map[string]any {
	return map[string]any{
		"type":        "string",
		"enum":        platformEnum,
		"description": "Target platform.",
	}
}

func parsePlatform(s string) (string, error) {
	if slices.Contains(platformEnum, s) {
		return s, nil
	}
	return "", msg.New(msg.Invalid, "platform", "unsupported %q; available: %s", s, strings.Join(platformEnum, ", "))
}
