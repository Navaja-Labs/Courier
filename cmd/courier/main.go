package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Navaja-Labs/Courier/internal/dashboard"
	"github.com/Navaja-Labs/Courier/internal/store"
	"github.com/Navaja-Labs/Courier/internal/usbenv"
)

var version = "0.1.0-dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "courier:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}

	switch args[0] {
	case "version", "--version", "-v":
		fmt.Println("Courier", version)
		return nil
	case "help", "--help", "-h":
		printUsage()
		return nil
	case "dashboard":
		fs := flag.NewFlagSet("dashboard", flag.ContinueOnError)
		addr := fs.String("addr", "127.0.0.1:8765", "dashboard listen address")
		lan := fs.Bool("lan", false, "allow read-only dashboard access from the local network")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		return dashboard.Serve(*addr, *lan)
	case "init":
		fs := flag.NewFlagSet("init", flag.ContinueOnError)
		rootFlag := fs.String("root", "", "USB root directory (defaults to executable directory)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		root, err := usbenv.ResolveRoot(*rootFlag)
		if err != nil {
			return err
		}
		layout, err := usbenv.EnsureLayout(root)
		if err != nil {
			return err
		}
		db, err := store.Open(layout.Database)
		if err != nil {
			return err
		}
		if err := db.Close(); err != nil {
			return err
		}
		fmt.Println("Courier initialized.")
		fmt.Println("USB root:", root)
		fmt.Println("Data:", layout.DataDir)
		fmt.Println("Database:", layout.Database)
		return nil
	case "status":
		root, err := usbenv.ResolveRoot("")
		if err != nil {
			return err
		}
		layout, err := usbenv.EnsureLayout(root)
		if err != nil {
			return err
		}
		db, err := store.Open(layout.Database)
		if err != nil {
			return err
		}
		defer db.Close()
		count, err := db.QueueCount()
		if err != nil {
			return err
		}
		fmt.Printf("Courier %s\nRoot: %s\nQueue items: %d\n", version, root, count)
		return nil
	default:
		printUsage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func printUsage() {
	fmt.Printf("Courier %s - portable offline-first synchronization\n\n", version)
	fmt.Println("Usage:")
	fmt.Println("  courier init [--root PATH]   Initialize portable data directory")
	fmt.Println("  courier status               Show local database status")
	fmt.Println("  courier dashboard            Open local dashboard")
	fmt.Println("  courier dashboard --lan --addr 0.0.0.0:8765  Allow read-only LAN preview")
	fmt.Println("  courier version              Show version")
	fmt.Println("  courier help                 Show this help")
}
