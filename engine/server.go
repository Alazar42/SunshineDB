package engine

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sunshinedb/execution"
	"sunshinedb/parser"
)

type Server struct {
	db       *Database
	executor *execution.Executor
	port     int
}

type QueryRequest struct {
	Query string `json:"query"`
}

type QueryResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func NewServer(db *Database, port int) *Server {
	return &Server{
		db:       db,
		executor: execution.NewExecutor(db),
		port:     port,
	}
}

func (s *Server) Start() error {
	http.HandleFunc("/query", s.handleQuery)
	http.HandleFunc("/health", s.handleHealth)
	http.HandleFunc("/tables", s.handleListTables)
	http.HandleFunc("/", s.handleRoot)

	addr := fmt.Sprintf(":%d", s.port)
	fmt.Printf("╔════════════════════════════════════════╗\n")
	fmt.Printf("║    SunshineDB Server Started           ║\n")
	fmt.Printf("║    Listening on http://localhost:%d   ║\n", s.port)
	fmt.Printf("╚════════════════════════════════════════╝\n\n")

	fmt.Println("Available endpoints:")
	fmt.Printf("  GET  /health        - Health check\n")
	fmt.Printf("  GET  /tables        - List all tables\n")
	fmt.Printf("  POST /query         - Execute SQL query (JSON body: {\"query\": \"...\"})\n\n")

	return http.ListenAndServe(addr, nil)
}

func (s *Server) handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	html := `
	<!DOCTYPE html>
	<html>
	<head>
		<title>SunshineDB API</title>
		<style>
			body { font-family: Arial, sans-serif; margin: 40px; background: #f5f5f5; }
			h1 { color: #333; }
			.endpoint { background: white; padding: 15px; margin: 10px 0; border-radius: 5px; box-shadow: 0 2px 5px rgba(0,0,0,0.1); }
			code { background: #f0f0f0; padding: 2px 6px; border-radius: 3px; font-family: monospace; }
			.example { background: #fff9e6; padding: 10px; border-left: 4px solid #ffc107; margin-top: 10px; }
			pre { background: #f5f5f5; padding: 10px; overflow-x: auto; border-radius: 3px; }
		</style>
	</head>
	<body>
		<h1>🌞 SunshineDB API</h1>
		<p>A Go-based relational database with HTTP interface</p>

		<div class="endpoint">
			<h3>GET /health</h3>
			<p>Check database health status</p>
		</div>

		<div class="endpoint">
			<h3>GET /tables</h3>
			<p>List all tables in the database</p>
		</div>

		<div class="endpoint">
			<h3>POST /query</h3>
			<p>Execute an SQL query</p>
			<div class="example">
				<strong>Request:</strong>
				<pre>curl -X POST http://localhost:1416/query \
  -H "Content-Type: application/json" \
  -d '{"query": "CREATE TABLE users (id INT, name TEXT)"}'</pre>
				<strong>Request body format:</strong>
				<pre>{"query": "SELECT * FROM users"}</pre>
			</div>
		</div>
	</body>
	</html>
	`

	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, html)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(QueryResponse{
		Success: true,
		Message: "SunshineDB is healthy",
	})
}

func (s *Server) handleListTables(w http.ResponseWriter, r *http.Request) {
	tables := s.db.ListTables()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(QueryResponse{
		Success: true,
		Message: fmt.Sprintf("Found %d table(s)", len(tables)),
		Data:    tables,
	})
}

func (s *Server) handleQuery(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(QueryResponse{
			Success: false,
			Message: "Only POST method is allowed",
		})
		return
	}

	var req QueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(QueryResponse{
			Success: false,
			Message: fmt.Sprintf("Invalid request: %v", err),
		})
		return
	}

	query := strings.TrimSpace(req.Query)
	if query == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(QueryResponse{
			Success: false,
			Message: "Query cannot be empty",
		})
		return
	}

	// Remove trailing semicolon
	query = strings.TrimSuffix(query, ";")

	// Parse and execute
	lexer := parser.NewLexer(query)
	p := parser.NewParser(lexer)

	stmt, err := p.Parse()
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(QueryResponse{
			Success: false,
			Message: fmt.Sprintf("Parse error: %v", err),
		})
		return
	}

	if err := s.executor.Execute(stmt); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(QueryResponse{
			Success: false,
			Message: fmt.Sprintf("Execution error: %v", err),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(QueryResponse{
		Success: true,
		Message: "Query executed successfully",
	})
}
