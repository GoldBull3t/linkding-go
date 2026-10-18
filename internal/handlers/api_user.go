package handlers

import (
	"encoding/json"
	"net/http"

	"linkding-go/internal/database"
)

type UserAPIHandler struct {
	db *database.DB
}

func NewUserAPIHandler(db *database.DB) *UserAPIHandler {
	return &UserAPIHandler{db: db}
}

func (h *UserAPIHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	user := GetUser(r)
	if user == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"detail": "Unauthorized"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		profile, err := h.db.GetUserProfile(user.ID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, profile)

	case http.MethodPut, http.MethodPatch:
		profile, err := h.db.GetUserProfile(user.ID)
		if err != nil {
			profile = h.db.DefaultUserProfile()
		}

		if err := json.NewDecoder(r.Body).Decode(profile); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"detail": "Invalid JSON: " + err.Error()})
			return
		}

		if err := h.db.SaveUserProfile(user.ID, profile); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": err.Error()})
			return
		}

		writeJSON(w, http.StatusOK, profile)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *UserAPIHandler) HandleChangePassword(w http.ResponseWriter, r *http.Request) {
	user := GetUser(r)
	if user == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"detail": "Unauthorized"})
		return
	}

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"detail": "Invalid JSON"})
		return
	}

	if len(req.NewPassword) < 6 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"detail": "Password must be at least 6 characters"})
		return
	}

	if err := h.db.ChangePassword(user.ID, req.OldPassword, req.NewPassword); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"detail": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "Password changed successfully"})
}

func (h *UserAPIHandler) HandleRegenerateToken(w http.ResponseWriter, r *http.Request) {
	user := GetUser(r)
	if user == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"detail": "Unauthorized"})
		return
	}

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	newToken, err := h.db.RegenerateAPIToken(user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"api_token": newToken})
}
