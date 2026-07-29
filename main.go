package main

import (
	"fmt"
	"opencode-changer/cmd"
	"os"
)

func main() {
	args := os.Args[1:]
	exitCode := cmd.Run(args)
	if exitCode != 0 {
		fmt.Println()
		fmt.Println("  Use ./algo help para ver os comandos disponíveis.")
	}
	os.Exit(exitCode)
}
