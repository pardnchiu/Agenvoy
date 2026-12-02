package skill

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/pardnchiu/agenvoy/configs"
)

var allowedFrontKeys = []string{"name", "description"}

func Validate(content, dirName string) []string {
	loc := configs.FRONTMATTER_REGEX.FindStringSubmatchIndex(content)
	if loc == nil {
		return []string{"frontmatter not found: the file must start with a --- block holding name and description"}
	}
	header := content[loc[2]:loc[3]]

	var issues []string
	for line := range strings.SplitSeq(header, "\n") {
		if line == "" || line[0] == ' ' || line[0] == '\t' || line[0] == '#' {
			continue
		}
		key, _, ok := strings.Cut(line, ":")
		if !ok {
			issues = append(issues, fmt.Sprintf("frontmatter line %q is not a key: value pair", line))
			continue
		}
		if key = strings.TrimSpace(key); !slices.Contains(allowedFrontKeys, key) {
			issues = append(issues, fmt.Sprintf("unexpected frontmatter key %q; allowed: %s", key, strings.Join(allowedFrontKeys, ", ")))
		}
	}

	name := ""
	if m := nameLineRegex.FindStringSubmatch(header); m != nil {
		name = strings.TrimSpace(m[1])
	}
	switch {
	case name == "":
		issues = append(issues, "name is required")
	case !validNameRegex.MatchString(name):
		issues = append(issues, fmt.Sprintf("name %q must be hyphen-case (lowercase letters, digits, single hyphens between them)", name))
	case len(name) > configs.MAX_NAME_LENGTH:
		issues = append(issues, fmt.Sprintf("name %q is %d characters, max %d", name, len(name), configs.MAX_NAME_LENGTH))
	case name != dirName:
		issues = append(issues, fmt.Sprintf("name %q must equal its directory name %q", name, dirName))
	}

	description := getDescription([]byte(header))
	switch {
	case description == "":
		issues = append(issues, "description is required")
	case strings.ContainsAny(description, "<>"):
		issues = append(issues, "description cannot contain angle brackets (< or >)")
	}
	if count := utf8.RuneCountInString(description); count > configs.MAX_DESCRIPTION_RUNES {
		issues = append(issues, fmt.Sprintf("description is %d characters, max %d", count, configs.MAX_DESCRIPTION_RUNES))
	}
	return issues
}
