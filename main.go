package main

import (
	"log"
	"net/http"

	"github.com/JinXVIII/gorilla-mux-app/internal/handlers"
	"github.com/JinXVIII/gorilla-mux-app/internal/storage"
	"github.com/gorilla/mux"
)

func main() {
	// Inisialisasi database
	db, err := storage.InitDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Membuat router dengan Gorilla Mux
	r := mux.NewRouter()

	// Setup handlers dengan dependency injection
	userHandler := handlers.NewUserHandler(db)

	// Define routes
	r.HandleFunc("/users", userHandler.GetUsers).Methods("GET")
	r.HandleFunc("/users/{id}", userHandler.GetUser).Methods("GET")
	r.HandleFunc("/users", userHandler.CreateUser).Methods("POST")
	r.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods("PUT")
	r.HandleFunc("/users/{id}", userHandler.DeleteUser).Methods("DELETE")

	// Start server
	log.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
}
