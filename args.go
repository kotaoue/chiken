package main

import (
	"fmt"
	"strings"
)

var argEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`)

func quoteArg(s string) string {
	if !strings.ContainsAny(s, ` "`) {
		return s
	}
	return fmt.Sprintf(`"%s"`, argEscaper.Replace(s))
}

func splitArgs(s string) []string {
	var args []string
	var current strings.Builder
	quoted, escaped := false, false

	for _, r := range s {
		switch {
		case escaped:
			current.WriteRune(r)
			escaped = false
		case quoted && r == '\\':
			escaped = true
		case r == '"':
			quoted = !quoted
		case r == ' ' && !quoted:
			args = append(args, current.String())
			current.Reset()
		default:
			current.WriteRune(r)
		}
	}
	return append(args, current.String())
}
