package main

import (
	"os"

	"github.com/OrangeJuiceD108/UnBind/pipeline"
)

func main() {
	args := os.Args[1:]

	lines := pipeline.Linify(args[0])
	pipeline.Clip(lines)
	pipeline.HeadHunt(lines)
	pipeline.Table(lines)
}
