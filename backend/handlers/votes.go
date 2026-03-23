package handlers

import (
	"database/sql"
	"forum/backend/helpers"
	"net/http"
	"strconv"
	"strings"
)

func VotePostHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodPost {
		RenderError(w, r, db, http.StatusMethodNotAllowed, "Invalid method", "")
		return
	}

	redirect := r.FormValue("redirect")
	if redirect == "" {
		redirect = "/home"
	}

	userID, err := helpers.GetUserFromSession(r, db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	var postID int
	if strings.Contains(r.Referer(), "/post") {
		referer := r.Referer()
		idx := strings.Index(referer, "/post")
		afterPost := referer[idx+len("/post"):] // e.g. "?id=11#comment-3"
		postID, err = strconv.Atoi(helpers.SubstringFromFirstNumber(afterPost))
	} else if strings.Contains(r.Referer(), "/home") {
		postID, err = strconv.Atoi(r.FormValue("post_id"))
		if err != nil {
			RenderError(w, r, db, http.StatusBadRequest, "Invalid post ID", redirect)
			return
		}
	}

	if err != nil || postID <= 0 {
		RenderError(w, r, db, http.StatusBadRequest, "Invalid post ID", redirect)
		return
	}
	postid, err := strconv.Atoi(r.FormValue("post_id"))
	if err != nil {
		RenderError(w, r, db, http.StatusBadRequest, "Invalid post ID", redirect)
		return
	}
	if postid != postID {
		RenderError(w, r, db, http.StatusBadRequest, "Invalid post ID\nYou have tried voting another post.", redirect)
		return
	}

	voteType := r.URL.Path[len("/posts/"):]
	var value int
	switch voteType {
	case "like":
		value = 1
	case "dislike":
		value = -1
	default:
		RenderError(w, r, db, http.StatusBadRequest, "Invalid vote type", redirect)
		return
	}

	// Treat comment_id=0 for posts
	commentID := 0

	// Insert or toggle vote
	_, err = db.Exec(`
		INSERT INTO votes (user_id, post_id, comment_id, value)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(user_id, post_id, comment_id)
		DO UPDATE SET 
			value = CASE 
				WHEN votes.value = excluded.value THEN 0 
				ELSE excluded.value 
			END,
			created_at = CASE 
				-- Check if the logic above results in 0
				WHEN (CASE WHEN votes.value = excluded.value THEN 0 ELSE excluded.value END) = 0 
				THEN NULL 
				ELSE strftime('%d-%m-%Y %H:%M:%S', 'now', '+3 hours') 
			END
	`, userID, postID, commentID, value)
	if err != nil {
		RenderError(w, r, db, http.StatusInternalServerError, "Server error", redirect)
		return
	}

	// Recalculate totals
	var likes, dislikes int
	_ = db.QueryRow(`
		SELECT COALESCE(SUM(CASE WHEN value=1 THEN 1 ELSE 0 END),0),
		       COALESCE(SUM(CASE WHEN value=-1 THEN 1 ELSE 0 END),0)
		FROM votes WHERE post_id=? AND comment_id=0
	`, postID).Scan(&likes, &dislikes)

	_, _ = db.Exec(`UPDATE posts SET likes=?, dislikes=? WHERE id=?`, likes, dislikes, postID)

	var currentVote int
	err = db.QueryRow(`SELECT value FROM votes WHERE user_id=? AND post_id=? AND comment_id=0`, userID, postID).Scan(&currentVote)
	if err == nil && currentVote != 0 {
		// Use your map-based helper
		eventType := "like"
		if currentVote == -1 {
			eventType = "dislike"
		}
		CreateNotification(userID, postID, eventType, db)
	}

	http.Redirect(w, r, redirect, http.StatusSeeOther)
}

func VoteCommentHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	redirect := r.FormValue("redirect")
	if redirect == "" {
		redirect = "/home"
	}

	if r.Method != http.MethodPost {
		RenderError(w, r, db, http.StatusMethodNotAllowed, "Invalid method", redirect)
		return
	}

	userID, err := helpers.GetUserFromSession(r, db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	commentID, err := strconv.Atoi(r.FormValue("comment_id"))
	if err != nil || commentID <= 0 {
		RenderError(w, r, db, http.StatusBadRequest, "Invalid comment ID", redirect)
		return
	}

	voteType := r.URL.Path[len("/comments/"):] // "like" or "dislike"
	var value int
	switch voteType {
	case "like":
		value = 1
	case "dislike":
		value = -1
	default:
		RenderError(w, r, db, http.StatusBadRequest, "Invalid vote type", redirect)
		return
	}

	// Treat post_id = 0 for comments
	postID := 0

	// Insert or toggle vote
	_, err = db.Exec(`
			INSERT INTO votes (user_id, post_id, comment_id, value)
			VALUES (?, ?, ?, ?)
			ON CONFLICT(user_id, post_id, comment_id)
			DO UPDATE SET 
				value = CASE 
					WHEN votes.value = excluded.value THEN 0 
					ELSE excluded.value 
				END,
				created_at = CASE 
					-- Check if the logic above results in 0
					WHEN (CASE WHEN votes.value = excluded.value THEN 0 ELSE excluded.value END) = 0 
					THEN NULL 
					ELSE strftime('%d-%m-%Y %H:%M:%S', 'now', '+3 hours') 
				END
		`, userID, postID, commentID, value)
	if err != nil {
		RenderError(w, r, db, http.StatusInternalServerError, "Server error", redirect)
		return
	}

	// Recalculate totals
	var likes, dislikes int
	_ = db.QueryRow(`
		SELECT COALESCE(SUM(CASE WHEN value=1 THEN 1 ELSE 0 END),0),
		       COALESCE(SUM(CASE WHEN value=-1 THEN 1 ELSE 0 END),0)
		FROM votes WHERE post_id=0 AND comment_id=?
	`, commentID).Scan(&likes, &dislikes)

	_, _ = db.Exec(`UPDATE comments SET likes=?, dislikes=? WHERE id=?`, likes, dislikes, commentID)

	var currentVote int
    err = db.QueryRow(`SELECT value FROM votes WHERE user_id=? AND post_id=0 AND comment_id=?`, userID, commentID).Scan(&currentVote)
    
    // Only notify if they didn't just 'untoggle' their vote
    if err == nil && currentVote != 0 {
        // We need the parent post_id to send to the CreateNotification helper
        var actualPostID int
        err = db.QueryRow(`SELECT post_id FROM comments WHERE id = ?`, commentID).Scan(&actualPostID)
        
        if err == nil {
            eventType := "like" // You can treat comment likes as "like" event
            if currentVote == -1 {
                eventType = "dislike"
            }
            CreateNotification(userID, actualPostID, eventType, db)
        }
    }

	http.Redirect(w, r, redirect, http.StatusSeeOther)
}
