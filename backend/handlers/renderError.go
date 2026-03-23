package handlers

import (
	"database/sql"
	"forum/backend/helpers"
	"forum/backend/models"
	"html/template"
	"net/http"
	"strings"
	"time"
)

// RenderError shows error.html with proper data
func RenderError(w http.ResponseWriter, r *http.Request, db *sql.DB, status int, message string, retryURL string) {
	var user *models.UserData
	var previousURL string

	if userID, _ := helpers.GetUserFromSession(r, db); userID != 0 {
		var u models.UserData
		var lastPage sql.NullString

		err := db.QueryRow(`
			SELECT u.id, u.username, u.name, u.email, u.birthday, u.bio, u.avatar_url, s.current_page
			FROM users u
			JOIN sessions s ON u.id = s.user_id
			WHERE u.id = ?
			ORDER BY s.expires_at DESC LIMIT 1 -- Ensures we get the most recent session
		`, userID).Scan(&u.ID, &u.Username, &u.Name, &u.Email, &u.Birthday, &u.Bio, &u.AvatarURL, &lastPage)

		if err == nil {
			// Use cached URL
			u.AvatarURL = helpers.CachedImageURL(u.AvatarURL)
			user = &u
			if lastPage.Valid { previousURL = lastPage.String }
		}
	}

	w.WriteHeader(status)

	htmlMessage := template.HTML(strings.ReplaceAll(message, "\n", "<br>"))

	data := models.ErrorData{
		Status:     status,
		StatusText: http.StatusText(status),
		Message:    htmlMessage,
		PreviousURL: previousURL,
		RetryURL:   retryURL,
		User:       user,
		Year:       time.Now().Year(),
	}

	if err := models.Tmp1.ExecuteTemplate(w, "error.html", data); err != nil {
		http.Error(w, http.StatusText(status), status)
	}
}
