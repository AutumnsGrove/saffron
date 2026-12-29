package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/AutumnsGrove/saffron/internal/store"
)

// addRecipeRoutes hangs the recipe box's endpoints on the API mux.
func addRecipeRoutes(mux *http.ServeMux, db *store.Store) {
	mux.HandleFunc("GET /api/recipes", listRecipes(db))
	mux.HandleFunc("POST /api/recipes", createRecipe(db))
	mux.HandleFunc("GET /api/recipes/{id}", readRecipe(db))
	mux.HandleFunc("PUT /api/recipes/{id}", updateRecipe(db))
	mux.HandleFunc("DELETE /api/recipes/{id}", deleteRecipe(db))
	mux.HandleFunc("GET /api/collections", listCollections(db))
}

// One recipe is a few kilobytes; a megabyte is already far past anything a person writes.
const maxRecipeBody = 1 << 20

type apiError struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, apiError{Error: message})
}

func writeStoreError(w http.ResponseWriter, err error) {
	var invalid *store.InvalidError
	switch {
	case errors.As(err, &invalid):
		writeError(w, http.StatusBadRequest, invalid.Field+": "+invalid.Problem)
	case errors.Is(err, store.ErrRecipeNotFound):
		writeError(w, http.StatusNotFound, "no such recipe")
	default:
		slog.Error("recipe box", "err", err)
		writeError(w, http.StatusInternalServerError, "the recipe box could not answer")
	}
}

func decodeRecipe(w http.ResponseWriter, r *http.Request) (store.Recipe, error) {
	var rec store.Recipe
	r.Body = http.MaxBytesReader(w, r.Body, maxRecipeBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rec); err != nil {
		return store.Recipe{}, err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return store.Recipe{}, errors.New("the body must be one recipe")
	}
	return rec, nil
}

func recipeID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

func listRecipes(db *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		recipes, err := db.Recipes(r.Context(), r.URL.Query().Get("collection"))
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, recipes)
	}
}

func createRecipe(db *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rec, err := decodeRecipe(w, r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "the request is not a recipe in JSON")
			return
		}
		saved, err := db.CreateRecipe(r.Context(), rec)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		w.Header().Set("Location", fmt.Sprintf("/api/recipes/%d", saved.ID))
		writeJSON(w, http.StatusCreated, saved)
	}
}

func readRecipe(db *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := recipeID(r)
		if !ok {
			writeError(w, http.StatusNotFound, "no such recipe")
			return
		}
		rec, err := db.Recipe(r.Context(), id)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, rec)
	}
}

func updateRecipe(db *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := recipeID(r)
		if !ok {
			writeError(w, http.StatusNotFound, "no such recipe")
			return
		}
		rec, err := decodeRecipe(w, r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "the request is not a recipe in JSON")
			return
		}
		rec.ID = id
		saved, err := db.UpdateRecipe(r.Context(), rec)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, saved)
	}
}

func deleteRecipe(db *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := recipeID(r)
		if !ok {
			writeError(w, http.StatusNotFound, "no such recipe")
			return
		}
		if err := db.DeleteRecipe(r.Context(), id); err != nil {
			writeStoreError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func listCollections(db *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		collections, err := db.Collections(r.Context())
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, collections)
	}
}
