package main

import (
	"TaskManager/internal/handler"
	"TaskManager/internal/repository"
	"TaskManager/internal/service"
	"log"
	"net/http"
)

func main() {

	mux := http.NewServeMux()
	repo := repository.NewTaskRepository()
	svc := service.NewTaskService(repo)
	h := handler.NewHandler(svc)

	mux.HandleFunc("POST /createTask", h.CreateTask)
	mux.HandleFunc("GET /getTasks", h.GetTasks)
	mux.HandleFunc("DELETE /deleteTask", h.DeleteTasks)

	log.Println("Server started on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		panic(err)
	}

}
