package router

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	// "strconv"
	"github.com/HidraForce/gocrud-em-memoria/model"
)

var db = make(map[int]model.Creature)

func HandleRoutes() http.Handler {
	h := chi.NewMux()
	h.Use(middleware.Recoverer)
	h.Use(middleware.RequestID)
	h.Use(middleware.Logger)
	h.Get("/healthcheck", health())
	h.Route("/V1", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Route("/creatures", func(r chi.Router) {
				r.Get("/", getAllCreatures(db))
				r.Post("/", createCreature(db))
				r.Get("/{id}", getCreatureByID(db))
				r.Put("/{id}", updateCreatureByID(db))
				r.Delete("/{id}", deleteCreatureByID(db))
			})
		})
	})

	return h
}

func health() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}
}

// Implementation for getting all creatures
func getAllCreatures(db map[int]model.Creature) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sendJSONResponse(w, db, http.StatusOK)
	}
}

// Implementation for creating a new creature
func createCreature(db map[int]model.Creature) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Your code to create a new creature from the request body and add it to the db
		var body model.Creature
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			sendJSONResponse(w, map[string]string{"error": "Invalid request body"}, http.StatusBadRequest)
			return
		}
		id := len(db) + 1 // Simple ID generation, you might want to use a better approach
		body.ID = id
		db[id] = body
		sendJSONResponse(w, body, http.StatusCreated)
	}
}

// Implementation for getting a creature by ID
func getCreatureByID(db map[int]model.Creature) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Your code to get the creature ID from the URL, find it in the db, and write the response
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			sendJSONResponse(w, map[string]string{"error": "Invalid creature ID"}, http.StatusBadRequest)
			return
		}
		creature, exists := db[id]
		if !exists {
			sendJSONResponse(w, map[string]string{"error": "Creature not found"}, http.StatusNotFound)
			return
		}
		sendJSONResponse(w, creature, http.StatusOK)
	}
}

// Implementation for updating a creature by ID
func updateCreatureByID(db map[int]model.Creature) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Your code to get the creature ID from the URL, update its data from the request body, and write the response
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			sendJSONResponse(w, map[string]string{"error": "Invalid creature ID"}, http.StatusBadRequest)
			return
		}
		var body model.Creature
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			sendJSONResponse(w, map[string]string{"error": "Invalid request body"}, http.StatusBadRequest)
			return
		}
		body.ID = id
		db[id] = body
		sendJSONResponse(w, body, http.StatusOK)
	}
}

// Implementation for deleting a creature by ID
func deleteCreatureByID(db map[int]model.Creature) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Your code to get the creature ID from the URL, delete it from the db, and write the response
		idStr := chi.URLParam(r, "id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			sendJSONResponse(w, map[string]string{"error": "Invalid creature ID"}, http.StatusBadRequest)
			return
		}
		_, exists := db[id]
		if !exists {
			sendJSONResponse(w, map[string]string{"error": "Creature not found"}, http.StatusNotFound)
			return
		}
		delete(db, id)
		sendJSONResponse(w, map[string]string{"message": "Creature deleted successfully"}, http.StatusOK)
	}
}

func sendJSONResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	response, err := json.Marshal(data)
	if err != nil {
		slog.Error("Failed to marshal response", "error", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if _, err := w.Write(response); err != nil {
		slog.Error("Failed to write response", "error", err)
		return
	}
}
