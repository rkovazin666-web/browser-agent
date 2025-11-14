package dom

import (
	"regexp"
	"strings"
)

var ws = regexp.MustCompile(`\s+`)

func CleanText(s string) string {
	s = strings.TrimSpace(s)
	s = ws.ReplaceAllString(s, " ")
	return s
}
