package utils

import (
	"encoding/json"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
)

var networkErrors = func() []string {
	var list []string
	if err := json.Unmarshal(configs.NetworkError, &list); err != nil {
		panic(msg.Wrap(msg.Internal, "json: Unmarshal", "network_error.json", err))
	}
	return list
}()

func IsNetworkError(output string) bool {
	output = strings.ToLower(output)
	for _, one := range networkErrors {
		if strings.Contains(output, one) {
			return true
		}
	}
	return false
}
