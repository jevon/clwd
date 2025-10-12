package main

import (
	"fmt"
	"os"
)

const version = "0.1.0-dev"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	command := os.Args[1]

	switch command {
	case "version":
		fmt.Printf("clwd version %s\n", version)
	case "register":
		if len(os.Args) < 3 {
			fmt.Println("Usage: clwd register <email>")
			os.Exit(1)
		}
		if err := register(os.Args[2]); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	case "login":
		if len(os.Args) < 3 {
			fmt.Println("Usage: clwd login <email>")
			os.Exit(1)
		}
		if err := login(os.Args[2]); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	case "logout":
		if err := logout(); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	case "init":
		if err := initProject(os.Args[2:]); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	case "list":
		if err := listProjects(os.Args[2:]); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	case "open":
		if err := openProject(os.Args[2:]); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	case "logs":
		if err := logsProject(os.Args[2:]); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	case "destroy":
		if err := destroyProject(os.Args[2:]); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Printf("Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("clwd - Cloud Development Environment CLI")
	fmt.Printf("Version: %s\n", version)
	fmt.Println("\nCommands:")
	fmt.Println("  register <email>  Register a new account")
	fmt.Println("  login <email>     Login to your account")
	fmt.Println("  logout            Logout from your account")
	fmt.Println("  init              Create a new cloud development environment")
	fmt.Println("  list              List all environments")
	fmt.Println("  open              SSH into an environment")
	fmt.Println("  logs              View environment logs")
	fmt.Println("  destroy           Destroy an environment")
	fmt.Println("\nRun 'clwd <command> --help' for more information")
}
