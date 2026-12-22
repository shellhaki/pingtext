package instructions

import (
	_ "embed"
	"strings"
)

//go:embed instructions.txt
var template string

func ParseExclude(raw string) []string {
	var items []string
	seen := make(map[string]struct{})
	for _, part := range strings.Split(raw, ",") {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		if _, dup := seen[item]; dup {
			continue
		}
		seen[item] = struct{}{}
		items = append(items, item)
	}
	return items
}

func Template() string {
	return template
}

func Build(exclude string) string {
	base := strings.TrimRight(template, "\n")
	items := ParseExclude(exclude)
	if len(items) == 0 {
		return base + "\n"
	}
	sb := strings.Builder{}
	sb.WriteString(base)
	for _, item := range items {
		sb.WriteString("\n- " + item)
	}
	sb.WriteString("\n")
	return sb.String()
}
