package pipeline

import (
	"strings"
)

func Clip(lines []string) []string {
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		strings.Trim(line, " ")
		if strings.HasPrefix(line, "\\pagebreak") || strings.HasPrefix(line, "\\columnbreak") {
			continue
		}
		if strings.HasPrefix(line, "<img src=") {
			line = "% " + line
		}
		out = append(out, line)
	}
	return out
}
