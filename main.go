package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/RofieSagara/ubersnap/internal/handler"
	"github.com/RofieSagara/ubersnap/internal/repository"
	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

func main() {
	// Database connection
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "coupons")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	// Retry database connection
	var db *sql.DB
	var err error
	maxRetries := 30
	for i := 0; i < maxRetries; i++ {
		db, err = sql.Open("postgres", connStr)
		if err != nil {
			log.Printf("Failed to open database connection (attempt %d/%d): %v", i+1, maxRetries, err)
			time.Sleep(2 * time.Second)
			continue
		}

		err = db.Ping()
		if err == nil {
			break
		}

		log.Printf("Failed to ping database (attempt %d/%d): %v", i+1, maxRetries, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Could not connect to database after %d attempts: %v", maxRetries, err)
	}
	defer db.Close()

	log.Println("Successfully connected to database")

	// Initialize database schema
	if err := initSchema(db); err != nil {
		log.Fatalf("Failed to initialize database schema: %v", err)
	}

	// Initialize repository and handler
	repo := repository.NewPostgresRepository(db)
	h := handler.NewHandler(repo)

	// Setup router
	r := mux.NewRouter()
	r.HandleFunc("/api/coupons", h.CreateCoupon).Methods("POST")
	r.HandleFunc("/api/coupons/claim", h.ClaimCoupon).Methods("POST")
	r.HandleFunc("/api/coupons/{name}", h.GetCoupon).Methods("GET")

	// Start server
	port := getEnv("PORT", "8080")
	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func initSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS coupons (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) UNIQUE NOT NULL,
		amount INTEGER NOT NULL,
		remaining_amount INTEGER NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS claims (
		id SERIAL PRIMARY KEY,
		user_id VARCHAR(255) NOT NULL,
		coupon_name VARCHAR(255) NOT NULL,
		claimed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(user_id, coupon_name)
	);

	CREATE INDEX IF NOT EXISTS idx_claims_coupon_name ON claims(coupon_name);
	CREATE INDEX IF NOT EXISTS idx_claims_user_id ON claims(user_id);
	`

	_, err := db.Exec(schema)
	return err
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
