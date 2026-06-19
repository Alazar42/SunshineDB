package main

import (
	"flag"
	"fmt"
	"os"
	"sunshinedb/engine"
)

func main() {
	// Define command line flags
	serverMode := flag.Bool("server", false, "Run in server mode on port 1416")
	port := flag.Int("port", 1416, "Server port (default: 1416)")
	loadFile := flag.String("load", "", "Load and execute a .sun file")
	loadDir := flag.String("load-dir", "", "Load all .sun files from a directory")
	flag.Parse()

	// Initialize database
	db := engine.NewDatabase()

	// Handle file loading
	if *loadFile != "" || *loadDir != "" {
		loader := engine.NewFileLoader(db)

		if *loadFile != "" {
			if err := loader.LoadFile(*loadFile); err != nil {
				fmt.Printf("Error loading file: %v\n", err)
				os.Exit(1)
			}
		}

		if *loadDir != "" {
			if err := loader.LoadDirectory(*loadDir); err != nil {
				fmt.Printf("Error loading directory: %v\n", err)
				os.Exit(1)
			}
		}
	}

	// Run server or REPL
	if *serverMode {
		server := engine.NewServer(db, *port)
		if err := server.Start(); err != nil {
			fmt.Printf("Server error: %v\n", err)
			os.Exit(1)
		}
	} else {
		repl := engine.NewREPL(db)
		repl.Start()
	}
}
