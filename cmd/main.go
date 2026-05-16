package main

import (
	"log"
	"net/http"
	"todo-replication/internal/controller"
	"todo-replication/internal/database"

	"github.com/go-chi/chi/v5"
	"github.com/upper/db/v4/adapter/postgresql"
)

func main() {
	settings := postgresql.ConnectionURL{
		Host:     "localhost:5432",
		Database: "todo-db-26",
		User:     "postgres",
		Password: "postgres",
	}

	sess, err := postgresql.Open(settings)
	if err != nil {
		log.Fatal("DB connection error:", err)
	}
	defer sess.Close()

	todoRepo := database.NewTodoRepository(sess)
	todoCtrl := controller.NewTodoController(todoRepo)

	r := chi.NewRouter()

	r.Post("/todos", todoCtrl.Save)
	r.Get("/todos", todoCtrl.FindList)
	r.Get("/todos/{id}", todoCtrl.Find)
	r.Put("/todos/{id}", todoCtrl.Update)
	r.Patch("/todos/{id}/status", todoCtrl.UpdateStatus)
	r.Delete("/todos/{id}", todoCtrl.Delete)

	log.Println("Server running on :8081")
	http.ListenAndServe(":8081", r)
}
