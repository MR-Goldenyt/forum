package handlers

import (
	"database/sql"
	"forum/backend/helpers"
	"forum/backend/models"
	"log"
	"net/http"
	"time"
)

func SessionChoiceHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {

	userID, err := helpers.GetUserFromSession(r, db)
	if err != nil || userID == 0 {
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	cookie, err := r.Cookie("session_token")
	if err != nil || cookie.Value == "" {
		log.Println("No session_token cookie")
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	sessionToken := cookie.Value

	var redirectTo string
	err = db.QueryRow(`SELECT last_page FROM sessions WHERE id = ?`, sessionToken).Scan(&redirectTo)
	if err != nil || redirectTo == "" {
		redirectTo = "/home"
	}

	// Check expiry
	var expiresAt time.Time
	err = db.QueryRow(`SELECT expires_at FROM sessions WHERE id = ?`, sessionToken).Scan(&expiresAt)
	if err != nil {
		log.Printf("Could not find session in DB for token=%s redirect /login\n", sessionToken)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	now := time.Now().UTC()
	switch r.Method {
	case http.MethodGet:
		if now.After(expiresAt) {
			if err := models.Tmp1.ExecuteTemplate(w, "session-expired.html", nil); err != nil {
				log.Println("Template render error:", err)
				RenderError(w, r, db, http.StatusInternalServerError, "template error: "+err.Error(), "")
			}

			// Start auto-logout
			helpers.StartAutoLogout(sessionToken, userID, db)

			return
		}

		http.Redirect(w, r, redirectTo, http.StatusSeeOther)
		return

	case http.MethodPost:
		action := r.FormValue("action")

		if action != "" {
			switch action {
			case "extend":
				// stop auto logout timer
				helpers.TimersLock.Lock()
				if t, ok := helpers.SessionTimers[sessionToken]; ok {
					t.Stop() // cancel pending auto-logout
					delete(helpers.SessionTimers, sessionToken)
				}
				helpers.TimersLock.Unlock()

				newExpiry := now.Add(1 * time.Hour)
				_, err := db.Exec(`UPDATE sessions SET expires_at = ? WHERE id = ?`, newExpiry, sessionToken)
				if err != nil {
					log.Println("Failed to extend session:", err)
					RenderError(w, r, db, http.StatusInternalServerError, "Could not update session", "")
					return
				}
				http.SetCookie(w, &http.Cookie{
					Name:     "session_token",
					Value:    sessionToken,
					Path:     "/",
					HttpOnly: true,
					Secure:   true,
					MaxAge:   3600,
				})
				http.Redirect(w, r, redirectTo, http.StatusSeeOther)
				return

			case "logout":
				// stop auto logout timer
				helpers.TimersLock.Lock()
				if t, ok := helpers.SessionTimers[sessionToken]; ok {
					t.Stop() // cancel pending auto-logout
					delete(helpers.SessionTimers, sessionToken)
				}
				helpers.TimersLock.Unlock()

				LogoutHandler(w, r, db)
				return

			default:
				// stop auto logout timer
				helpers.TimersLock.Lock()
				if t, ok := helpers.SessionTimers[sessionToken]; ok {
					t.Stop() // cancel pending auto-logout
					delete(helpers.SessionTimers, sessionToken)
				}
				helpers.TimersLock.Unlock()

				LogoutHandler(w, r, db)
				return
			}
		}

	default:
		RenderError(w, r, db, http.StatusMethodNotAllowed, "Method not allowed", "")
	}
}
