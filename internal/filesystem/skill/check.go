package skill

import (
	"regexp"
)

var (
	validNameRegex = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	nameLineRegex  = regexp.MustCompile(`(?m)^name:[ \t]*(.*)$`)
)
