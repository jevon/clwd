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
	case "whoami":
		if err := whoami(); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	case "register":
		if err := register(os.Args[2:]); err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	case "login":
		if err := login(os.Args[2:]); err != nil {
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
	case "status":
		if err := statusProject(os.Args[2:]); err != nil {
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

func whoami() error {
	config, err := loadConfig()
	if err != nil {
		return err
	}
	if config == nil {
		return fmt.Errorf("not logged in")
	}
	fmt.Printf("Logged in as: %s\n", config.Email)
	fmt.Printf("API Key: %s...\n", config.APIKey[:12])
	return nil
}

func printUsage() {
	fmt.Println("clwd - Cloud Development Environment CLI")
	fmt.Printf("Version: %s\n", version)
	fmt.Println("\nCommands:")
	fmt.Println("  register [email]    Register a new account (email auto-detected from Claude Code)")
	fmt.Println("  login [email]       Login to your account (email auto-detected from Claude Code)")
	fmt.Println("  logout              Logout from your account")
	fmt.Println("  init <name>         Create a new cloud development environment")
	fmt.Println("  list                List all environments")
	fmt.Println("  open <name>         SSH into an environment")
	fmt.Println("  status <name>       Check environment status and readiness")
	fmt.Println("  logs <name>         View environment logs")
	fmt.Println("  destroy <name>      Destroy an environment")
	fmt.Println("  whoami              Show current user")
	fmt.Println("  version             Show version")
}
