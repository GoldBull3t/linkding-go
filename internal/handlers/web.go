package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"time"

	"linkding-go/internal/database"
	"linkding-go/internal/ui"
)

type WebHandler struct {
	db        *database.DB
	spaTmpl   *template.Template
	loginTmpl *template.Template
}

func NewWebHandler(db *database.DB) (*WebHandler, error) {
	spaTmpl, err := template.New("spa").Parse(ui.ModernSPAHTML)
	if err != nil {
		return nil, fmt.Errorf("failed to parse spa template: %w", err)
	}

	loginTmpl, err := template.New("login").Parse(ui.ModernLoginHTML)
	if err != nil {
		return nil, fmt.Errorf("failed to parse login template: %w", err)
	}

	return &WebHandler{
		db:        db,
		spaTmpl:   spaTmpl,
		loginTmpl: loginTmpl,
	}, nil
}

func (h *WebHandler) HandleSPA(w http.ResponseWriter, r *http.Request) {
	user := GetUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	data := map[string]any{
		"User": user,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = h.spaTmpl.Execute(w, data)
}

func (h *WebHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		if user := GetUser(r); user != nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = h.loginTmpl.Execute(w, map[string]any{
			"Error": "",
		})
		return
	}

	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		password := r.FormValue("password")

		user, err := h.db.AuthenticatePassword(username, password)
		if err != nil || user == nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_ = h.loginTmpl.Execute(w, map[string]any{
				"Error": "Invalid credentials. Please verify your username and password.",
			})
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "ld_session",
			Value:    user.APIToken,
			Path:     "/",
			Expires:  time.Now().Add(30 * 24 * time.Hour),
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})

		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
}

func (h *WebHandler) HandleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     "ld_session",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *WebHandler) HandleImport(w http.ResponseWriter, r *http.Request) {
	user := GetUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	file, _, err := r.FormFile("import_file")
	if err != nil {
		http.Error(w, "File upload error: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	_, err = h.db.ImportNetscapeHTML(user.ID, file)
	if err != nil {
		http.Error(w, "Import error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *WebHandler) HandleExport(w http.ResponseWriter, r *http.Request) {
	user := GetUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	data, err := h.db.ExportNetscapeHTML(user.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\"bookmarks.html\"")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (h *WebHandler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"healthy","engine":"linkding-go"}`))
}
