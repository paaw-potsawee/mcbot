package bot

import (
	"regexp"
	"strings"
)

var colorCodes = regexp.MustCompile(`§.`)

func clean(s string) string {
	return strings.TrimSpace(colorCodes.ReplaceAllString(s, ""))
}

func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "\n… (truncated)"
}
