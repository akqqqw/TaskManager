package handler

import (
	"TaskManager/internal/service"
	"encoding/json"
	"net/http"
	"strconv"
)

type CreateTaskRequest struct {
	Title string `json:"title"`
}

type Handler struct {
	service *service.TaskService
}

func NewHandler(service *service.TaskService) *Handler {
	return &Handler{
		service: service,
	}
}

type Response struct {
	Task  any `json:"task,omitempty"`
	Error any `json:"error,omitempty"`
}

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req CreateTaskRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	task, err := h.service.CreateTask(req.Title)

	json.NewEncoder(w).Encode(Response{
		Task:  task,
		Error: err.Error(),
	})
}

func (h *Handler) GetTasks(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	tasks := h.service.GetTasks()

	json.NewEncoder(w).Encode(tasks)
}

func (h *Handler) DeleteTasks(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	id := r.URL.Query().Get("id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteTask(idInt)
	if err != nil {
		http.Error(w, "Error in server", http.StatusConflict)
		return
	}

	json.NewEncoder(w).Encode(Response{
		Task:  "success",
		Error: nil,
	})
}
