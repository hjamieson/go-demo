package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
)

var (
	Version   = "dev"
	BuildTime = "unknown"
	db        *sql.DB
)

func initDB() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost port=5432 user=demo password=demo dbname=demo sslmode=disable"
	}

	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		return err
	}

	log.Println("Connection to PG initiated...")

	// Retry connection — DB may not be ready immediately
	for i := 0; i < 10; i++ {
		if err = db.Ping(); err == nil {
			break
		}
		log.Printf("Waiting for database... (%d/10)", i+1)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return fmt.Errorf("could not connect to database: %w", err)
	}

	log.Println("PG is ready!")

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS visits (
		id SERIAL PRIMARY KEY,
		visited_at TIMESTAMP DEFAULT NOW(),
		remote_addr TEXT
	)`)
	log.Println("VISITS table created!")

	return err
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	appName := os.Getenv("APP_NAME")
	if appName == "" {
		appName = "Go App"
	}

	if db != nil {
		db.Exec("INSERT INTO visits (remote_addr) VALUES ($1)", r.RemoteAddr)
	}

	fmt.Fprintf(w, "<h1>Hello from %s!</h1><p>Version: %s</p>", appName, Version)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	dbStatus := "connected"
	if db == nil || db.Ping() != nil {
		dbStatus = "disconnected"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":     "ok",
		"env":        os.Getenv("APP_ENV"),
		"version":    Version,
		"build_time": BuildTime,
		"database":   dbStatus,
	})
}

func visitsHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, visited_at, remote_addr FROM visits ORDER BY visited_at DESC LIMIT 10")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type Visit struct {
		ID         int    `json:"id"`
		VisitedAt  string `json:"visited_at"`
		RemoteAddr string `json:"remote_addr"`
	}

	var visits []Visit
	for rows.Next() {
		var v Visit
		rows.Scan(&v.ID, &v.VisitedAt, &v.RemoteAddr)
		visits = append(visits, v)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(visits)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := initDB(); err != nil {
		log.Printf("Warning: database init failed: %v", err)
	}

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/visits", visitsHandler)

	log.Printf("Starting %s (built %s) on port %s", Version, BuildTime, port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
