package pipeline

import (
	"slices"
	"strings"
)

func Clip(in []string) {
	lines := slices.Clone(in)
	out := make([]string, 0, len(lines))

	for _, line := range lines {
		line = strings.Trim(line, " ")
		if strings.HasPrefix(line, "\\pagebreak") || strings.HasPrefix(line, "\\columnbreak") {
			continue
		}
		if strings.HasPrefix(line, "<img src=") {
			line = "% " + line
		}
		out = append(out, line)
	}

	in = out
}
