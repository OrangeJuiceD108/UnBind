package pipeline

import (
	"os"
	"strings"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func Linify(file string) []string {
	bytes, err := os.ReadFile(file)
	check(err)

	text := string(bytes)

	lines := strings.Split(text, "\n")
	return lines
}
