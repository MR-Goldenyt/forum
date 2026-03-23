package helpers

import (
	"database/sql"
	"forum/backend/models"
	"log"
	"net/http"
)

func GetPostsByUser(db *sql.DB, userID int) ([]models.PostData, error) {
	rows, err := db.Query(`
		SELECT id, title, content, created_at
		FROM posts
		WHERE user_id = ?
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var posts []models.PostData
	for rows.Next() {
		var post models.PostData
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func GetCommentsByUser(db *sql.DB, userID int) ([]models.CommentData, error) {
	rows, err := db.Query(`
		SELECT id, content, created_at, likes, dislikes
		FROM comments
		WHERE user_id = ?
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var comments []models.CommentData
	for rows.Next() {
		var comment models.CommentData
		err := rows.Scan(&comment.ID, &comment.Content, &comment.CreatedAt, &comment.Likes, &comment.Dislikes)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	return comments, nil
}

func UpdateLastPage(r *http.Request, db *sql.DB) {
	UserID, err := GetUserFromSession(r, db)
	if err != nil || UserID == 0 {
		return
	}

	path := r.URL.Path
	if path == "/static" || path == "/images" || path == "/favicon.ico" || path == "/auth/google/callback" || path == "auth/github/callback" {
		return
	}

	currentPage := r.URL.RequestURI()

	_, err = db.Exec(`
			UPDATE sessions 
			SET last_page = current_page, 
				current_page = ? 
			WHERE user_id = ? AND current_page != ?`,
		currentPage, UserID, currentPage)
	if err != nil {
		log.Println("Error updating last_page:", err)
	}
}

func GetCurrentPage(UserID int, db *sql.DB) string {
	if UserID == 0 {
		return ""
	}
	var currentPage string
	err := db.QueryRow(`
        SELECT COALESCE(current_page, '') 
        FROM sessions 
        WHERE user_id = ? 
        ORDER BY expires_at DESC LIMIT 1`, UserID).Scan(&currentPage)
	if err != nil {
		return ""
	}
	return currentPage
}

func GetLastPage(UserID int, db *sql.DB) string {
	var lastPage string
	err := db.QueryRow(`
        SELECT COALESCE(last_page, '') 
        FROM sessions 
        WHERE user_id = ? 
        ORDER BY expires_at DESC LIMIT 1`, UserID).Scan(&lastPage)
	if err != nil {
		return ""
	}
	return lastPage
}
