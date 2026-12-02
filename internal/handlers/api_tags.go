package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"linkding-go/internal/database"
)

type TagAPIHandler struct {
	db *database.DB
}

func NewTagAPIHandler(db *database.DB) *TagAPIHandler {
	return &TagAPIHandler{db: db}
}

func (h *TagAPIHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	user := GetUser(r)
	if user == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"detail": "Unauthorized"})
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/tags")
	path = strings.Trim(path, "/")

	if path == "" {
		switch r.Method {
		case http.MethodGet:
			limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
			offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
			tags, err := h.db.ListTags(user.ID, limit, offset)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, tags)
		case http.MethodPost:
			var payload struct {
				Name string `json:"name"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload.Name == "" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"name": "This field is required."})
				return
			}
			tag, err := h.db.GetOrCreateTag(user.ID, payload.Name)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": err.Error()})
				return
			}
			writeJSON(w, http.StatusCreated, tag)
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"detail": "Method not allowed"})
		}
		return
	}

	// /api/tags/<id>/
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Not found"})
		return
	}

	if r.Method == http.MethodDelete {
		err := h.db.DeleteTag(user.ID, id)
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"detail": "Not found"})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": err.Error()})
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"detail": "Method not allowed"})
}

