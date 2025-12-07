package main

import (
	"flag"
	"log"
	"os"
)

func main() {
	// Command line flags
	mode := flag.String("mode", "http", "Server mode: http or stdio")
	port := flag.String("port", "8080", "HTTP server port (only for http mode)")
	dsn := flag.String("dsn", "", "MySQL DSN (Data Source Name), e.g., user:password@tcp(localhost:3306)/dbname")

	flag.Parse()

	// Validate DSN
	if *dsn == "" {
		// Try to get from environment variable
		*dsn = os.Getenv("MYSQL_DSN")
		if *dsn == "" {
			log.Fatal("Error: MySQL DSN is required. Use -dsn flag or MYSQL_DSN environment variable.\n" +
				"Example: -dsn \"user:password@tcp(localhost:3306)/dbname\"")
		}
	}

	// Connect to database
	log.Printf("Connecting to MySQL database...")
	db, err := NewMySQLDatabase(*dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	log.Printf("Successfully connected to MySQL database")

	// Create MCP server
	mcpServer := NewMCPServer(db)

	// Start server based on mode
	switch *mode {
	case "http":
		httpServer := NewHTTPServer(mcpServer, *port)
		if err := httpServer.Start(); err != nil {
			log.Fatalf("HTTP server error: %v", err)
		}

	case "stdio":
		stdioServer := NewSTDIOServer(mcpServer)
		if err := stdioServer.Start(); err != nil {
			log.Fatalf("STDIO server error: %v", err)
		}

	default:
		log.Fatalf("Unknown mode: %s. Use 'http' or 'stdio'", *mode)
	}
}
