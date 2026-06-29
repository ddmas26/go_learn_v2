package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	taskmanagerv2 "learnv2/taskmanager/v2"

	"github.com/google/uuid"
)

// responseWriter wraps http.ResponseWriter to capture the status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// loggingMiddleware logs every incoming request with method, path, status, and duration
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rw, r)

		log.Printf("%s %s → %d (%s)",
			r.Method, r.URL.Path, rw.statusCode, time.Since(start))
	})
}

func main() {
	tm := &taskmanagerv2.TaskManager{}

	mux := http.NewServeMux()

	// POST /tasks — add a new task
	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
			return
		}

		task := tm.AddTask(req.Name)

		go func(t taskmanagerv2.Task) {
			fmt.Printf("Task added: ID=%s, Name=%s\n", t.Id, t.Name)
			log.Printf("Starting heavy background processing for task: %s", t.Id)
			time.Sleep(3 * time.Second) // Simulating email/cloud upload delay
			log.Printf("Finished background processing for task: %s", t.Id)
		}(task)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(task)
	})

	// GET /tasks — list all tasks
	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		// c := make(chan []taskmanagerv2.Task, 1)
		// go func() {
		// 	c <- tm.GetTasksList()
		// }()
		// tasks := <-c

		c := make(chan []taskmanagerv2.Task, 1)
		go func() {
			c <- tm.GetTasksList()
		}()

		tasks := <-c

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tasks)
	})

	// GET /tasks/{id} — find a task by ID
	mux.HandleFunc("GET /tasks/{id}", func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			http.Error(w, `{"error":"Invalid UUID"}`, http.StatusBadRequest)
			return
		}

		task := tm.FindTask(id)
		if task == nil {
			http.Error(w, `{"error":"Task not found"}`, http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(task)
	})

	// PUT /tasks/{id}/complete — mark a task as completed
	mux.HandleFunc("PUT /tasks/{id}/complete", func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			http.Error(w, `{"error":"Invalid UUID"}`, http.StatusBadRequest)
			return
		}

		tm.CompleteTask(id)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"message": "Task marked as completed"})
	})

	fmt.Println("🚀 Task Manager API running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", loggingMiddleware(mux)))
}
