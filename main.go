package main

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"linkding-go/internal/config"
	"linkding-go/internal/database"
	"linkding-go/internal/handlers"
	"linkding-go/internal/ui"
)

func main() {
	cfg := config.Load()

	log.Println("Starting linkding-go (Modern High-Performance Bookmark Manager)...")
	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("Fatal error opening database: %v", err)
	}
	defer db.Close()

	user, err := db.GetFirstUser()
	if err != nil {
		log.Fatalf("Fatal error checking user: %v", err)
	}

	authMw := handlers.NewAuthMiddleware(db)
	webHandler, err := handlers.NewWebHandler(db)
	if err != nil {
		log.Fatalf("Fatal error initializing web handlers: %v", err)
	}

	bookmarkAPI := handlers.NewBookmarkAPIHandler(db)
	tagAPI := handlers.NewTagAPIHandler(db)
	userAPI := handlers.NewUserAPIHandler(db)

	mux := http.NewServeMux()

	// 1. Static Assets with Cache-Control
	staticFS, err := fs.Sub(ui.StaticFS, "static")
	if err == nil {
		fileServer := http.StripPrefix("/static/", http.FileServer(http.FS(staticFS)))
		mux.Handle("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "public, max-age=86400")
			fileServer.ServeHTTP(w, r)
		}))
	}

	// 2. Public Auth Routes
	mux.HandleFunc("/health", webHandler.HandleHealth)
	mux.HandleFunc("/login", webHandler.HandleLogin)
	mux.HandleFunc("/logout", webHandler.HandleLogout)

	// 3. Settings Import / Export
	mux.Handle("/settings/import", authMw.RequireAuth(http.HandlerFunc(webHandler.HandleImport)))
	mux.Handle("/settings/export", authMw.RequireAuth(http.HandlerFunc(webHandler.HandleExport)))

	// 4. Linkding-compatible API Routes
	mux.Handle("/api/bookmarks/", authMw.RequireAuth(bookmarkAPI))
	mux.Handle("/api/bookmarks", authMw.RequireAuth(bookmarkAPI))
	mux.Handle("/api/tags/", authMw.RequireAuth(tagAPI))
	mux.Handle("/api/tags", authMw.RequireAuth(tagAPI))
	mux.Handle("/api/user/profile/", authMw.RequireAuth(userAPI))
	mux.Handle("/api/user/profile", authMw.RequireAuth(userAPI))
	mux.Handle("/api/user/change-password/", authMw.RequireAuth(http.HandlerFunc(userAPI.HandleChangePassword)))
	mux.Handle("/api/user/change-password", authMw.RequireAuth(http.HandlerFunc(userAPI.HandleChangePassword)))
	mux.Handle("/api/user/token/regenerate/", authMw.RequireAuth(http.HandlerFunc(userAPI.HandleRegenerateToken)))
	mux.Handle("/api/user/token/regenerate", authMw.RequireAuth(http.HandlerFunc(userAPI.HandleRegenerateToken)))
	mux.Handle("/api/user/", authMw.RequireAuth(userAPI))

	// Web helper redirects
	mux.HandleFunc("/change-password/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/#settings-profile", http.StatusSeeOther)
	})
	mux.HandleFunc("/change-password", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/#settings-profile", http.StatusSeeOther)
	})

	// 5. Catch-all / SPA Routes (/, /bookmarks, /settings, etc.)
	mux.Handle("/", authMw.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only serve SPA for GET requests to web routes
		if r.Method == http.MethodGet {
			webHandler.HandleSPA(w, r)
			return
		}
		http.NotFound(w, r)
	})))

	// Global logging, gzip & headers wrapper
	loggingHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		// CORS support for API calls (browser extensions)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}
		}

		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") && !strings.HasPrefix(r.URL.Path, "/health") {
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Add("Vary", "Accept-Encoding")
			gz := gzip.NewWriter(w)
			defer gz.Close()
			gzw := &gzipResponseWriter{ResponseWriter: w, Writer: gz}
			mux.ServeHTTP(gzw, r)
		} else {
			mux.ServeHTTP(w, r)
		}

		duration := time.Since(start)
		if !strings.HasPrefix(r.URL.Path, "/health") && !strings.HasPrefix(r.URL.Path, "/static/") {
			log.Printf("%s %s (%v)", r.Method, r.URL.Path, duration)
		}
	})

	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      loggingHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		fmt.Printf("\n=======================================================\n")
		fmt.Printf("🚀 linkding-go running at http://%s\n", addr)
		fmt.Printf("⚡ Modern SPA + Linkding Extension API (<15 MB RAM)\n")
		fmt.Printf("🔑 Initial Admin: %s\n", user.Username)
		fmt.Printf("🎟️  API Token:    %s\n", user.APIToken)
		fmt.Printf("💾 SQLite Database: %s\n", cfg.DBPath)
		fmt.Printf("=======================================================\n\n")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down linkding-go...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced shutdown: %v", err)
	}
	log.Println("linkding-go stopped gracefully.")
}

type gzipResponseWriter struct {
	http.ResponseWriter
	io.Writer
}

func (w *gzipResponseWriter) Write(b []byte) (int, error) {
	return w.Writer.Write(b)
}
