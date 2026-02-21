package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	appName := os.Getenv("APP_NAME")
	if appName == "" {
		appName = "Go App"
	}

	// Write a visit log
	f, err := os.OpenFile("/data/visits.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		f.WriteString(fmt.Sprintf("%s - visit from %s\n", time.Now().Format(time.RFC3339), r.RemoteAddr))
		f.Close()
	}

	fmt.Fprintf(w, "<h1>Hello from %s!</h1>", appName)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"env":    os.Getenv("APP_ENV"),
	})
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/health", healthHandler)

	log.Printf("Starting on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
