package main

import (
	"fmt"
	"os"

	"github.com/open-cmi/gobase"

	_ "github.com/open-cmi/cmmns"

	_ "github.com/open-cmi/cmmns/internal/commands/keygen"
)

func main() {
	err := gobase.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
