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
	if strings.HasPrefix(lines[ind], "#####") {
		lines[ind] = minorHeader(lines[ind])
		return
	}
	if strings.HasPrefix(lines[ind], "####") {
		str, subtext := subSubHeader(lines[ind : ind+3])
		lines[ind] = str
		if subtext {
			lines = slices.Delete(lines, ind+1, ind+3)
		}
		return
	}
}

func minorHeader(str string) string {
	str = strings.Replace(str, "##### ", "\\minorHeader{", 1)
	str += "}"
	return str
}

func subSubHeader(lines []string) (string, bool) {
	str := strings.Replace(lines[0], "#### ", "\\subclassHeader{", 1)
	str += "}"

	if strings.Trim(lines[1], " ") == "___" {
		str += "[" + strings.Trim(lines[2], "*") + "]"
		return str, true
	}
	return str, false
}
