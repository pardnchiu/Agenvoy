package skill

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/pardnchiu/agenvoy/configs"
	utilsmsg "github.com/pardnchiu/agenvoy/internal/utils/msg"
)

const (
	MAX_NAME_LENGTH       = 64
	MAX_DESCRIPTION_RUNES = 256
)

var (
	validNameRegex   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	invalidNameRunes = regexp.MustCompile(`[^a-z0-9]+`)
	nameLineRegex    = regexp.MustCompile(`(?m)^name:[ \t]*(.*)$`)
)

func Fix(content, dirName string) (string, []string, error) {
	if !validNameRegex.MatchString(dirName) || len(dirName) > MAX_NAME_LENGTH {
		return "", nil, utilsmsg.New(utilsmsg.Invalid, "path", "directory %q is not a valid skill name (hyphen-case, max %d characters); use %q as the directory name instead", dirName, MAX_NAME_LENGTH, normalizeName(dirName))
	}

	template := fmt.Sprintf("---\nname: %s\ndescription: <what it does and when to use it, max %d characters>\n---", dirName, MAX_DESCRIPTION_RUNES)
	loc := configs.FRONTMATTER_REGEX.FindStringSubmatchIndex(content)
	if loc == nil {
		return "", nil, utilsmsg.New(utilsmsg.Invalid, "SKILL.md", "frontmatter not found; start the file with %q", template)
	}

	header := content[loc[2]:loc[3]]
	var fixes []string
	if m := nameLineRegex.FindStringSubmatchIndex(header); m == nil {
		header = "name: " + dirName + "\n" + header
		fixes = append(fixes, fmt.Sprintf("added name %q", dirName))
	} else if name := strings.TrimSpace(header[m[2]:m[3]]); name != dirName {
		header = header[:m[2]] + dirName + header[m[3]:]
		fixes = append(fixes, fmt.Sprintf("name %q → %q (must equal its directory name)", name, dirName))
	}

	description := getDescription([]byte(header))
	if description == "" {
		return "", nil, utilsmsg.New(utilsmsg.Invalid, "SKILL.md", "frontmatter description is required: what the skill does and the user phrasings, file types or tasks that should trigger it, max %d characters", MAX_DESCRIPTION_RUNES)
	}
	if count := utf8.RuneCountInString(description); count > MAX_DESCRIPTION_RUNES {
		return "", nil, utilsmsg.New(utilsmsg.Invalid, "SKILL.md", "description is %d characters, max %d; shorten it to what the skill does and the phrasings that trigger it, move details into the body, then write again", count, MAX_DESCRIPTION_RUNES)
	}

	return content[:loc[2]] + header + content[loc[3]:], fixes, nil
}

func normalizeName(name string) string {
	name = strings.Trim(invalidNameRunes.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if len(name) > MAX_NAME_LENGTH {
		name = strings.TrimRight(name[:MAX_NAME_LENGTH], "-")
	}
	if name == "" {
		return "my-skill"
	}
	return name
}
