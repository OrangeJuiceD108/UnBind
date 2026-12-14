package pipeline

import (
	"slices"
	"strings"
)

func Table(in []string) {
	lines := slices.Clone(in)
	out := make([]string, 0, len(lines))

	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "|") {
			out = append(out, lines[i])
			continue
		}

		count := boundTable(lines, i)
		table := formatTable(lines, i, count)

		out = append(out, table...)
		i += count
	}

	in = out
}

func boundTable(lines []string, ind int) int {
	cnt := 1
	for cnt+ind < len(lines) {
		if !strings.HasPrefix(lines[ind+cnt], "|") {
			break
		}
		cnt++
	}
	return cnt
}

func formatTable(lines []string, start int, count int) []string {
	out := make([]string, 0, count+1)

	out = append(out, "\\begin{DndTable}")
	out = append(out, formatLine(lines[start]))

	start += 2
	count -= 2

	for i := start; i < start+count; i++ {
		out = append(out, formatLine(lines[i]))
	}

	out = append(out, "\\end{DndTable}")

	return out
}

func formatLine(line string) string {
	line = strings.Trim(line, "|")
	line = "  " + line + "\\\\"
	line = strings.Replace(line, "|", "&", -1)
	return line
}
