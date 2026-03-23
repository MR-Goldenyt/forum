package helpers

import (
	"database/sql"
	"net/http"
)

// Get logged-in user from session
func GetUserFromSession(r *http.Request, db *sql.DB) (int, error) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return 0, err
	}

	var userID int
	err = db.QueryRow(`SELECT user_id FROM sessions WHERE id = ?`,
		cookie.Value).Scan(&userID)
	return userID, err
}
