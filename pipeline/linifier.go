package pipeline

import (
	"os"
	"strings"
)

func Linify(file string) []string {
	bytes, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}

	text := string(bytes)

	lines := strings.Split(text, "\n")
	return lines
}
