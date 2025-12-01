package main

import (
	"fmt"
	"log"
	"os"

	"github.com/urfave/cli/v3"

	"gitea.com/gitea/importer/internal/app"
)

func main() {
	if err := app.Run(os.Args); err != nil {
		if exitErr, ok := err.(cli.ExitCoder); ok {
			if message := exitErr.Error(); message != "" {
				fmt.Fprintln(os.Stderr, message)
			}
			os.Exit(exitErr.ExitCode())
		}
		log.Fatalf("error: %v", err)
	}
}
