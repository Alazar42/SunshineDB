package main

import (
	"flag"
	"log"
	"sunshinedb/engine"
	"sunshinedb/execution"
)

var (
	logFile    = flag.String("log", "sunshine.log", "transaction log file")
	serverMode = flag.Bool("server", false, "start HTTP server")
	port       = flag.Int("port", 1416, "server port")
	loadFile   = flag.String("load", "", "load .sun file on startup")
	loadDir    = flag.String("load-dir", "", "load all .sun files from directory")
)

func main() {
	flag.Parse()

	db := engine.NewDatabase()
	exec := execution.NewExecutor(db)

	txLog := engine.NewTransactionLog(db, exec, *logFile)
	if err := txLog.Init(); err != nil {
		log.Fatalf("Failed to initialize transaction log: %v", err)
	}

	if *loadFile != "" {
		loader := engine.NewFileLoader(db)
		if err := loader.LoadFile(*loadFile); err != nil {
			log.Printf("Failed to load file %s: %v", *loadFile, err)
		}
	}
	if *loadDir != "" {
		loader := engine.NewFileLoader(db)
		if err := loader.LoadDirectory(*loadDir); err != nil {
			log.Printf("Failed to load directory %s: %v", *loadDir, err)
		}
	}

	if *serverMode {
		srv := engine.NewServer(db, *port)
		if err := srv.Start(); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	} else {
		repl := engine.NewREPL(db, txLog)
		repl.Start()
	}
}