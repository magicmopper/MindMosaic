package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type Response struct {
	Message string `json:"message"`
	Version string `json:"version"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Healthy"))
	})

	// Ready check endpoint
	http.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Ready"))
	})

	// API endpoint
	http.HandleFunc("/api", func(w http.ResponseWriter, r *http.Request) {
		response := Response{
			Message: "Welcome to MindMosaic API",
			Version: "1.0.0",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})

	// Root endpoint
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`
		<!DOCTYPE html>
		<html>
		<head>
			<title>MindMosaic Backend</title>
			<style>
				body { font-family: Arial, sans-serif; margin: 40px; line-height: 1.6; }
				h1 { color: #333; }
				code { background-color: #f4f4f4; padding: 2px 6px; border-radius: 4px; }
			</style>
		</head>
		<body>
			<h1>MindMosaic Backend API</h1>
			<p>Welcome to the MindMosaic backend service!</p>
			<p>Available endpoints:</p>
			<ul>
				<li><code>/api</code> - Main API endpoint</li>
				<li><code>/health</code> - Health check endpoint</li>
				<li><code>/ready</code> - Readiness check endpoint</li>
			</ul>
		</body>
		</html>
		`))
	})

	log.Printf("Server starting on port %s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Error starting server: %v\n", err)
	}
}
