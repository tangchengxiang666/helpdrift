package main

import (
	"os"

	"github.com/tangchengxiang666/helpdrift/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:]))
}
