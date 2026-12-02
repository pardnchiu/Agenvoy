package toolAdapter

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"

	"github.com/pardnchiu/agenvoy/configs"
)

var (
	toolNameRegex   = regexp.MustCompile(`^[a-z0-9]+(_[a-z0-9]+)*$`)
	allowedToolKeys = []string{"name", "description", "always_allow", "concurrent", "timeout", "parameters"}
	schemaTypes     = []string{"string", "number", "integer", "boolean", "object", "array", "null"}
)

func Validate(dir string) []string {
	var issues []string
	if _, _, err := findScript(dir); err != nil {
		issues = append(issues, "script.py (or script.js) not found")
	}

	jsonPath := filepath.Join(dir, "tool.json")
	if !go_pkg_filesystem_reader.IsFile(jsonPath) {
		return append(issues, "tool.json not found")
	}
	text, err := go_pkg_filesystem.ReadText(jsonPath)
	if err != nil {
		return append(issues, fmt.Sprintf("tool.json cannot be read: %v", err))
	}
	raw := []byte(text)
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		var syntaxErr *json.SyntaxError
		if errors.As(err, &syntaxErr) {
			line := bytes.Count(raw[:syntaxErr.Offset], []byte("\n")) + 1
			return append(issues, fmt.Sprintf("tool.json is not valid JSON at line %d: %v", line, err))
		}
		return append(issues, fmt.Sprintf("tool.json must be a JSON object: %v", err))
	}

	for _, key := range slices.Sorted(maps.Keys(doc)) {
		if !slices.Contains(allowedToolKeys, key) {
			issues = append(issues, fmt.Sprintf("unexpected key %q; allowed: %s", key, strings.Join(allowedToolKeys, ", ")))
		}
	}

	dirName := filepath.Base(dir)
	maxName := configs.MAX_NAME_LENGTH - len(configs.SCRIPT_TOOL_PREFIX)
	var name string
	switch {
	case doc["name"] == nil:
		issues = append(issues, "name is required")
	case json.Unmarshal(doc["name"], &name) != nil:
		issues = append(issues, "name must be a string")
	case !toolNameRegex.MatchString(name):
		issues = append(issues, fmt.Sprintf("name %q must be snake_case (lowercase letters, digits, single underscores between them)", name))
	case len(name) > maxName:
		issues = append(issues, fmt.Sprintf("name %q is %d characters, max %d (the runtime adds %q)", name, len(name), maxName, configs.SCRIPT_TOOL_PREFIX))
	case name != dirName:
		issues = append(issues, fmt.Sprintf("name %q must equal its directory name %q", name, dirName))
	}

	var description string
	if json.Unmarshal(doc["description"], &description) != nil || strings.TrimSpace(description) == "" {
		issues = append(issues, "description is required: what the tool returns and the requests that should trigger it")
	} else if count := utf8.RuneCountInString(description); count > configs.MAX_DESCRIPTION_RUNES {
		issues = append(issues, fmt.Sprintf("description is %d characters, max %d", count, configs.MAX_DESCRIPTION_RUNES))
	}

	for _, key := range []string{"always_allow", "concurrent"} {
		var flag bool
		if doc[key] != nil && json.Unmarshal(doc[key], &flag) != nil {
			issues = append(issues, fmt.Sprintf("%s must be true or false", key))
		}
	}

	var timeout int
	if doc["timeout"] != nil && (json.Unmarshal(doc["timeout"], &timeout) != nil || timeout <= 0) {
		issues = append(issues, "timeout must be a positive integer (seconds)")
	}

	if doc["parameters"] != nil {
		var schema map[string]any
		if json.Unmarshal(doc["parameters"], &schema) != nil {
			issues = append(issues, "parameters must be a JSON Schema object")
		} else {
			if schema["type"] != "object" {
				issues = append(issues, `parameters.type must be "object"`)
			}
			issues = append(issues, checkSchema("parameters", schema, true)...)
		}
	}
	return issues
}

func checkSchema(path string, schema map[string]any, top bool) []string {
	var issues []string
	switch t := schema["type"].(type) {
	case nil:
	case string:
		if !slices.Contains(schemaTypes, t) {
			issues = append(issues, fmt.Sprintf("%s.type %q is not a JSON Schema type; allowed: %s", path, t, strings.Join(schemaTypes, ", ")))
		}
	case []any:
	default:
		issues = append(issues, fmt.Sprintf("%s.type must be a string", path))
	}

	properties := map[string]any{}
	if raw, ok := schema["properties"]; ok {
		if props, ok := raw.(map[string]any); ok {
			properties = props
		} else {
			issues = append(issues, fmt.Sprintf("%s.properties must be an object", path))
		}
	}
	for _, key := range slices.Sorted(maps.Keys(properties)) {
		propPath := path + ".properties." + key
		prop, ok := properties[key].(map[string]any)
		if !ok {
			issues = append(issues, fmt.Sprintf("%s must be an object", propPath))
			continue
		}
		if prop["type"] == nil && prop["enum"] == nil && prop["anyOf"] == nil && prop["oneOf"] == nil {
			issues = append(issues, fmt.Sprintf("%s needs a type", propPath))
		}
		if desc, _ := prop["description"].(string); top && strings.TrimSpace(desc) == "" {
			issues = append(issues, fmt.Sprintf("%s needs a description: how to fill it", propPath))
		}
		issues = append(issues, checkSchema(propPath, prop, false)...)
	}

	if raw, ok := schema["required"]; ok {
		list, ok := raw.([]any)
		if !ok {
			issues = append(issues, fmt.Sprintf("%s.required must be an array of property names", path))
		}
		for _, one := range list {
			key, ok := one.(string)
			if !ok {
				issues = append(issues, fmt.Sprintf("%s.required must hold strings only", path))
				continue
			}
			if _, ok := properties[key]; !ok {
				issues = append(issues, fmt.Sprintf("%s.required lists %q, which is not in %s.properties", path, key, path))
			}
		}
	}

	if schema["type"] == "array" {
		items, ok := schema["items"].(map[string]any)
		if !ok {
			issues = append(issues, fmt.Sprintf("%s.items is required for an array and must be an object", path))
		} else {
			issues = append(issues, checkSchema(path+".items", items, false)...)
		}
	}
	return issues
}
