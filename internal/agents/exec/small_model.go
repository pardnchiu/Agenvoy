package exec

import (
	"regexp"
	"strconv"
)

var modelSizePattern = regexp.MustCompile(`(?i)(?:^|[^a-z0-9.])(\d+(?:\.\d+)?)b(?:$|[^a-z0-9])`)

func isSmallModel(name string) bool {
	match := modelSizePattern.FindStringSubmatch(name)
	if match == nil {
		return false
	}
	size, err := strconv.ParseFloat(match[1], 64)
	return err == nil && size < 100
}
