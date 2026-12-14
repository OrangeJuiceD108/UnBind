package pipeline

import (
	"slices"
	"strings"
)

func HeadHunt(lines []string) {
	for i := 0; i < len(lines); i++ {
		lines[i] = strings.TrimLeft(lines[i], " ")

		if strings.HasPrefix(lines[i], "#") {
			ParseHeader(lines, i)
		}
	}
}

func ParseHeader(lines []string, ind int) {
	prefix := lines[ind][0:5]
	cnt := strings.Count(prefix, "#")

	str := ""
	switch cnt {
	case 1:
		str = strings.Replace(str, "# ", "\\chapter{", 1)
	case 2:
		str = strings.Replace(str, "## ", "\\section{", 1)
	case 3:
		str = strings.Replace(str, "### ", "\\DndFeatHeader{", 1)
	case 4:
		str = strings.Replace(str, "#### ", "\\subclassHeader{", 1)
	case 5:
		str = strings.Replace(str, "##### ", "\\minorHeader{", 1)
	}
	str += "}"

	subtext := getSubtext(lines, ind)
	if subtext {
		lines = slices.Delete(lines, ind+1, ind+4)
	}
}

func getSubtext(lines []string, ind int) bool {
	if strings.Trim(lines[ind+3], " ") == "___" {
		lines[ind] += "[" + strings.Trim(lines[ind+1], "*") + "]"
		return true
	}
	return false
}
