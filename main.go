// gaming community forum اسهل لنا بما انه كلنا نلعب وجي
// errors will be handled later, now just use http.error or any other way
package main

import (
	"database/sql"
	"forum/backend/handlers"
	"forum/backend/helpers"
	"forum/backend/storage"
	"log"
	"net/http"
	"net/url"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db := storage.InitDB()
	defer db.Close()

	log.Println("✅ Database initialized successfully")

	// Start session cleanup goroutine
	log.Println("✅ Session cleanup started")
	helpers.StartSessionCleanup(db)

	// Routes map
	routes := map[string]func(http.ResponseWriter, *http.Request, *sql.DB){
		"/auth/google":          handlers.HandleGoogleLogin,
		"/auth/google/callback": handlers.HandleGoogleCallback,
		"/auth/github":          handlers.HandleGithubLogin,
		"/auth/github/callback": handlers.HandleGithubCallback,
		"/static":               handlers.StaticFileHandler,
		"/register":             handlers.RegisterHandlers,
		"/login":                handlers.LoginHandlers,
		"/logout":               handlers.LogoutHandler,
		"/home":                 handlers.HomeHandler,
		"/profile":              handlers.ProfileHandler,
		"/profile/edit":         handlers.EditProfileHandler,
		"/post":                 handlers.ViewPostHandler,
		"/posts/new":            handlers.CreatePostHandler,
		"/posts/like":           handlers.VotePostHandler,
		"/posts/dislike":        handlers.VotePostHandler,
		"/comments/new":         handlers.AddCommentHandler,
		"/comments/like":        handlers.VoteCommentHandler,
		"/comments/dislike":     handlers.VoteCommentHandler,
		"/session/choice":       handlers.SessionChoiceHandler,
		"/inbox":                handlers.InboxHandler,
		"/images":               handlers.CachedImageHandler,
	}

	// Main catch all handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// ensure css file is present
		if isCss := helpers.EnsureCSS(w); !isCss {
			return
		}

		// Public routes that don't require session
		publicRoutes := map[string]bool{
			"/auth/google":          true,
			"/auth/google/callback": true,
			"/auth/github":          true,
			"/auth/github/callback": true,
			"/login":                true,
			"/register":             true,
			"/home":                 true,
			"/post":                 true,
			"/images":               true,
			"/static":               true,
		}

		userID, err := helpers.GetUserFromSession(r, db)
		if r.URL.Path == "/" {
			if userID != 0 {
				lastSeen := helpers.GetCurrentPage(userID, db)
				// Only redirect if lastSeen isn't empty and isn't the root itself
				if lastSeen != "" && lastSeen != "/" {
					http.Redirect(w, r, lastSeen, http.StatusSeeOther)
					return
				}
			}
			// If no session or no history, send to /home
			http.Redirect(w, r, "/home", http.StatusSeeOther)
			return
		}

		// Route must exist
		if _, ok := routes[r.URL.Path]; !ok {
			handlers.RenderError(w, r, db, http.StatusNotFound, "Page not found", "")
			return
		}

		// Skip enforcing session on /session/choice
		if r.URL.Path == "/session/choice" {
			handler := routes[r.URL.Path]
			handler(w, r, db)
			return
		}

		if err != nil || userID == 0 {
			if r.URL.Path == "/home" {
				scope := r.URL.Query().Get("scope")
				if scope == "mine" || scope == "reacted" || scope == "commented" {
					if !helpers.EnforceSession(w, r, db, userID) {
						http.Redirect(w, r, "/login", http.StatusSeeOther)
						return
					}
				}
			}

			if publicRoutes[r.URL.Path] {
				routes[r.URL.Path](w, r, db)
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		if !helpers.EnforceSession(w, r, db, userID) {
			redirectURL := r.URL.RequestURI() // includes path + query
			http.Redirect(w, r, "/session/choice?redirect="+url.QueryEscape(redirectURL), http.StatusSeeOther)
			return
		}

		// Route normally
		routes[r.URL.Path](w, r, db)

		helpers.UpdateLastPage(r, db)
	})

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
