// Run with: go run ./10-http-server
// Then in another terminal:
//   curl localhost:8080/
//   curl localhost:8080/health
//   curl localhost:8080/users
//   curl -X POST localhost:8080/users -d '{"name":"Carol","email":"c@x.com"}'
//   curl localhost:8080/users/1
//
// Stop the server with Ctrl+C.
//
// This is your "Spring Boot replacement" starting point — a JSON REST API using
// only the standard library's net/http. No framework needed to get going.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// ----- the data model + a tiny in-memory store -----

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// store is a concurrency-safe in-memory "database".
// Every HTTP request runs in its OWN goroutine, so shared state MUST be guarded.
type store struct {
	mu     sync.Mutex
	users  map[int]User
	nextID int
}

func newStore() *store {
	return &store{users: map[int]User{}, nextID: 1}
}

func (s *store) list() []User {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]User, 0, len(s.users))
	for _, u := range s.users {
		out = append(out, u)
	}
	return out
}

func (s *store) create(u User) User {
	s.mu.Lock()
	defer s.mu.Unlock()
	u.ID = s.nextID
	s.nextID++
	s.users[u.ID] = u
	return u
}

func (s *store) get(id int) (User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[id]
	return u, ok
}

// ----- helpers -----

// writeJSON centralizes JSON responses + status codes.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// loggingMiddleware wraps a handler to log every request.
// JAVA: this is the Go equivalent of a servlet Filter / Spring interceptor.
// A middleware is just "a function that takes a handler and returns a handler".
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r) // call the wrapped handler
	})
}

func main() {
	db := newStore()
	db.create(User{Name: "Alice", Email: "alice@x.com"})
	db.create(User{Name: "Bob", Email: "bob@x.com"})

	// http.ServeMux is the standard router. Go 1.22+ supports method+pattern routes.
	mux := http.NewServeMux()

	// Root.
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Welcome to the Go users API. Try /users")
	})

	// Health check — every real service has one.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// List all users.
	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, db.list())
	})

	// Create a user (reads a JSON body).
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		var u User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
			return
		}
		if strings.TrimSpace(u.Name) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
			return
		}
		created := db.create(u)
		writeJSON(w, http.StatusCreated, created)
	})

	// Get one user by ID — path value via the {id} wildcard (Go 1.22+).
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id must be a number"})
			return
		}
		u, ok := db.get(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
			return
		}
		writeJSON(w, http.StatusOK, u)
	})

	// Wrap the whole mux in middleware.
	handler := loggingMiddleware(mux)

	addr := ":8080"
	log.Printf("listening on http://localhost%s", addr)
	// ListenAndServe blocks forever (until error / Ctrl+C).
	log.Fatal(http.ListenAndServe(addr, handler))

	// EXERCISE 1: Add `DELETE /users/{id}` and a store.delete(id) method.
	// EXERCISE 2: Add `PUT /users/{id}` to update name/email.
	// EXERCISE 3: Add an auth middleware that requires header `Authorization: secret`.
	// EXERCISE 4: Swap the in-memory store for a real one (see projects/ — Postgres).
}
