package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Application struct {
	DB *sql.DB
}

// User defines the structure of our JSON data
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func main() {

	// Connection string postgress-service inside ur kind-cluster. uname/pwd is present in k8s/postgres-service.yaml
	connStr := "postgres://micro_user:micro_password@postgres-service:5432/micro_service_db?sslmode=disable"

	// 1. Connect to Database
	db, err := InitDB(connStr)
	if err != nil {
		log.Fatalf("Could not connect to DB: %v", err)
	}
	defer db.Close() // Ensure pool closes when app shuts down

	// 2. Initialize application dependencies
	app := &Application{DB: db}

	// 1. Define your route handler
	http.HandleFunc("/api/user", app.getUserHandler)

	// 2. Start the server on port 8080
	fmt.Println("Server is running on:8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Error starting server:", err)
	}
}

func (app *Application) getUserHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow GET requests
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := 1

	var user User

	query := `SELECT id, name, email from users WHERE id = $1`
	err := app.DB.QueryRow(query, userID).Scan(&user.ID, &user.Name, &user.Email)

	if err == sql.ErrNoRows {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		log.Println("DB Error:", err)
		return
	}

	// Set the response header to JSON
	w.Header().Set("Content-Type", "application/json")

	// Encode the user struct directly into the response writer
	json.NewEncoder(w).Encode(user)
}
