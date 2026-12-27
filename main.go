package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"go-mongo-crud/db"
	"go-mongo-crud/handlers"

	"github.com/gorilla/mux"
)

func main() {
	mongoURI := env("MONGO_URI", "mongodb+srv://dbUser:Demoaccount1@projectdemo.g0lah.mongodb.net")
	databaseName := env("MONGO_DATABASE", "masterdata")
	port := env("PORT", "8080")

	client, err := db.Connect(mongoURI, databaseName)
	if err != nil {
		log.Fatalf("connect to MongoDB: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Printf("disconnect MongoDB: %v", err)
		}
	}()

	userHandler := handlers.NewUserHandler(client.Database(databaseName).Collection("users"))

	router := mux.NewRouter()
	router.HandleFunc("/users", userHandler.GetAll).Methods(http.MethodGet)
	router.HandleFunc("/users/{id}", userHandler.GetByID).Methods(http.MethodGet)
	router.HandleFunc("/users", userHandler.Insert).Methods(http.MethodPost)
	router.HandleFunc("/users/{id}", userHandler.Update).Methods(http.MethodPut)
	router.HandleFunc("/users/{id}", userHandler.Delete).Methods(http.MethodDelete)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("REST API listening on :%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
	_ = ctx
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
