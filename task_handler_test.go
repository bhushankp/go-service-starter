package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestTaskMux() *http.ServeMux {
	mux := http.NewServeMux()
	repo := NewInMemoryTaskRepository()
	handler := NewTaskHandler(repo)

	mux.HandleFunc("POST /tasks", handler.Create)
	mux.HandleFunc("GET /tasks", handler.List)
	mux.HandleFunc("GET /tasks/{id}", handler.GetByID)
	mux.HandleFunc("PUT /tasks/{id}", handler.Update)
	mux.HandleFunc("DELETE /tasks/{id}", handler.Delete)

	return mux
}

func performTaskRequest(mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestTaskCRUD(t *testing.T) {
	mux := newTestTaskMux()

	rec := performTaskRequest(mux, http.MethodPost, "/tasks", `{"title":"Learn Go"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d", rec.Code)
	}

	var created Task
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	if created.ID != 1 || created.Title != "Learn Go" || created.Status != "pending" {
		t.Fatalf("unexpected created task: %+v", created)
	}

	rec = performTaskRequest(mux, http.MethodGet, "/tasks", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list: expected 200, got %d", rec.Code)
	}

	var tasks []Task
	if err := json.NewDecoder(rec.Body).Decode(&tasks); err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0] != created {
		t.Fatalf("unexpected task list: %+v", tasks)
	}

	rec = performTaskRequest(mux, http.MethodGet, "/tasks/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get: expected 200, got %d", rec.Code)
	}

	var retrieved Task
	if err := json.NewDecoder(rec.Body).Decode(&retrieved); err != nil {
		t.Fatal(err)
	}
	if retrieved != created {
		t.Fatalf("unexpected retrieved task: %+v", retrieved)
	}

	rec = performTaskRequest(mux, http.MethodPut, "/tasks/1", `{"title":"Master Go","status":"in-progress"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update: expected 200, got %d", rec.Code)
	}

	var updated Task
	if err := json.NewDecoder(rec.Body).Decode(&updated); err != nil {
		t.Fatal(err)
	}
	if updated.ID != created.ID || updated.Title != "Master Go" || updated.Status != "in-progress" {
		t.Fatalf("unexpected updated task: %+v", updated)
	}

	rec = performTaskRequest(mux, http.MethodDelete, "/tasks/1", "")
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("delete: expected 204 without a body, got %d %q", rec.Code, rec.Body.String())
	}

	rec = performTaskRequest(mux, http.MethodGet, "/tasks/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("deleted task: expected 404, got %d", rec.Code)
	}
}

func TestTaskErrors(t *testing.T) {
	tests := []struct {
		name    string
		method  string
		path    string
		body    string
		status  int
		message string
	}{
		{"create invalid JSON", http.MethodPost, "/tasks", `{"title":`, http.StatusBadRequest, "invalid JSON body"},
		{"create missing title", http.MethodPost, "/tasks", `{"title":" "}`, http.StatusBadRequest, "title is required"},
		{"update invalid JSON", http.MethodPut, "/tasks/1", `{"title":`, http.StatusBadRequest, "invalid JSON body"},
		{"update missing title", http.MethodPut, "/tasks/1", `{}`, http.StatusBadRequest, "title is required"},
		{"update blank title", http.MethodPut, "/tasks/1", `{"title":"   "}`, http.StatusBadRequest, "title is required"},
		{"get invalid ID", http.MethodGet, "/tasks/abc", "", http.StatusBadRequest, "invalid task ID"},
		{"update invalid ID", http.MethodPut, "/tasks/0", `{"title":"Learn Go"}`, http.StatusBadRequest, "invalid task ID"},
		{"delete invalid ID", http.MethodDelete, "/tasks/-1", "", http.StatusBadRequest, "invalid task ID"},
		{"get missing task", http.MethodGet, "/tasks/99", "", http.StatusNotFound, "task not found"},
		{"update missing task", http.MethodPut, "/tasks/99", `{"title":"Learn Go"}`, http.StatusNotFound, "task not found"},
		{"delete missing task", http.MethodDelete, "/tasks/99", "", http.StatusNotFound, "task not found"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux := newTestTaskMux()
			seed := performTaskRequest(mux, http.MethodPost, "/tasks", `{"title":"Learn Go"}`)
			if seed.Code != http.StatusCreated {
				t.Fatalf("seed task: expected 201, got %d", seed.Code)
			}

			rec := performTaskRequest(mux, tc.method, tc.path, tc.body)
			if rec.Code != tc.status {
				t.Fatalf("expected status %d, got %d", tc.status, rec.Code)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("expected application/json, got %q", got)
			}

			var response struct {
				Error string `json:"error"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
				t.Fatal(err)
			}
			if response.Error != tc.message {
				t.Fatalf("expected error %q, got %q", tc.message, response.Error)
			}
		})
	}
}
