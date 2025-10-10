package main

import (
	"fmt"
	"os"
)

const version = "0.1.0-dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Printf("clwd version %s\n", version)
		return
	}

	fmt.Println("clwd - Cloud Development Environment CLI")
	fmt.Printf("Version: %s\n", version)
	fmt.Println("\nCommands:")
	fmt.Println("  init     Create a new cloud development environment")
	fmt.Println("  list     List all environments")
	fmt.Println("  open     SSH into an environment")
	fmt.Println("  logs     View environment logs")
	fmt.Println("  destroy  Destroy an environment")
	fmt.Println("\nRun 'clwd <command> --help' for more information")
}
