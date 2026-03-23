package handlers

import (
	"database/sql"
	"log"
	"net/http"
)

func LogoutHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	cookie, err := r.Cookie("session_token")
	if err != nil || cookie.Value == "" {
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}

	sessionToken := cookie.Value

	_, err = db.Exec(`DELETE FROM sessions WHERE id = ?`, sessionToken)
	if err != nil {
		log.Println("Error deleting session:", err)
	}

	expiredCookie := &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}

	http.SetCookie(w, expiredCookie)

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}
