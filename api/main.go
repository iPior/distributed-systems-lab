package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
)

func healthz(instanceID string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		err := json.NewEncoder(w).Encode(map[string]string{
			"status":   "ok",
			"instance": instanceID,
		})

		if err != nil {
			log.Printf("write health response: %v", err)
		}
	}
}

func newAPIHandler(instanceID string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz(instanceID))
	mux.HandleFunc("GET /compute", compute)

	store := newTaskStore()
	mux.HandleFunc("POST /tasks", store.createTask)
	mux.HandleFunc("GET /tasks/{id}", store.getTask)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Instance-ID", instanceID)
		mux.ServeHTTP(w, r)
	})
}

func main() {
	instanceID := strings.TrimSpace(os.Getenv("INSTANCE_ID"))
	if instanceID == "" {
		log.Fatal("INSTANCE_ID must be set and non-blank")
	}

	err := http.ListenAndServe("0.0.0.0:8080", newAPIHandler(instanceID))

	if err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
