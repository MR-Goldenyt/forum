package handlers

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"forum/backend/helpers"
	"forum/backend/models"
)

// Create post
func CreatePostHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	userID, err := helpers.GetUserFromSession(r, db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	var user *models.UserData
	if userID, _ := helpers.GetUserFromSession(r, db); userID != 0 {
		var u models.UserData
		err := db.QueryRow(`
			SELECT id, username, name, email,
           COALESCE(birthday, ''),
           COALESCE(bio, ''),
           COALESCE(avatar_url, '')
    	FROM users
    	WHERE id = ?
		`, userID).Scan(&u.ID, &u.Username, &u.Name, &u.Email, &u.Birthday, &u.Bio, &u.AvatarURL)

		if err == nil {
			// Use cached URL
			u.AvatarURL = helpers.CachedImageURL(u.AvatarURL)
			user = &u
		}
	}

	if r.Method == http.MethodPost {
		title := strings.TrimSpace(r.FormValue("title"))
		content := r.FormValue("content")
		selectedCategories := r.Form["categories"]

		categories := []models.Category{}
		data := models.CreatePostData{
			User:       user,
			Categories: categories,
			Year:       time.Now().Year(),
			Error:      "",
			Title:      "",
			Content:    "",
		}

		// Load categories from DB
		catRows, err := db.Query(`SELECT id, name FROM categories ORDER BY name`)
		if err != nil {
			data.Error = "Failed to load categories"
		} else {
			defer catRows.Close()
			for catRows.Next() {
				var c models.Category
				if err := catRows.Scan(&c.ID, &c.Name); err != nil {
					data.Error = "Failed to read category"
					break
				}
				data.Categories = append(data.Categories, c)
			}
		}

		var catIDs []int
		for _, v := range selectedCategories {
			id, err := strconv.Atoi(v)
			if err != nil {
				// Invalid integer submitted
				data.Error = "Invalid category selected"
				data.Title = title
				data.Content = content
				models.Tmp1.ExecuteTemplate(w, "create_post.html", data)
				return
			}

			// Check if category exists
			var exists int
			err = db.QueryRow(`SELECT COUNT(*) FROM categories WHERE id = ?`, id).Scan(&exists)
			if err != nil || exists == 0 {
				data.Error = "Invalid category selected"
				data.Title = title
				data.Content = content
				models.Tmp1.ExecuteTemplate(w, "create_post.html", data)
				return
			}

			catIDs = append(catIDs, id)
		}
		if len(catIDs) == 0 {
			// fallback category if none selected
			var defaultID int
			db.QueryRow(`SELECT id FROM categories WHERE name = 'Other'`).Scan(&defaultID)
			catIDs = append(catIDs, defaultID)
		}

		if strings.TrimSpace(title) == "" {
			data.Error = "Post title can't be empty."
		} else if len(title) > 150 {
			data.Error = "Post title can't exceed 150 characters."
		}

		if strings.TrimSpace(content) == "" {
			data.Error = "Post content can't be empty."
		} else if len(strings.ReplaceAll(strings.ReplaceAll(content, "\n", ""), "\r", "")) > 450 {
			data.Error = "Post content can't exceed 450 characters."
		}

		// image upload logic
		file, fileHeader, err := r.FormFile("image")
		var imageURL string
		if err == nil {
			defer file.Close()
			if fileHeader.Size > 20<<20 {
				data.Error = "Image must be less than 20MB."
			} else {
				buf := make([]byte, 512)
				_, err := file.Read(buf)
				if err != nil {
					data.Error = "Failed to read uploaded file."
				} else {
					contentType := http.DetectContentType(buf)
					if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/gif" {
						data.Error = "Unsupported image type. Only JPG, JPEG, PNG, GIF allowed."
					} else {
						_, err = file.Seek(0, io.SeekStart)
						if err != nil {
							data.Error = "Failed to process uploaded file."
						} else {
							imageURL, err = helpers.UploadTo0x0(file, fileHeader.Filename)
							if err != nil {
								data.Error = "Failed to upload image."
							}
						}
					}
				}
			}
		}

		if data.Error != "" {
			w.WriteHeader(http.StatusBadRequest)
			if err := models.Tmp1.ExecuteTemplate(w, "create_post.html", data); err != nil {
				log.Println("tmpl err (create_post GET):", err)
				RenderError(w, r, db, http.StatusInternalServerError, "template error: "+err.Error(), "")
				return
			}
			return
		}

		// === (Re)added: do post insert + category link in one transaction ===
		tx, err := db.Begin()
		if err != nil {
			RenderError(w, r, db, http.StatusInternalServerError, "Server error", r.Referer())
			return
		}

		res, err := tx.Exec(`INSERT INTO posts (user_id, title, content, image_url) VALUES (?, ?, ?, ?)`,
			userID, title, content, imageURL)
		if err != nil {
			tx.Rollback()
			RenderError(w, r, db, http.StatusInternalServerError, "Error creating post", r.Referer())
			return
		}

		postID, err := res.LastInsertId()
		if err != nil {
			tx.Rollback()
			RenderError(w, r, db, http.StatusInternalServerError, "Server error", r.Referer())
			return
		}

		for _, cid := range catIDs {
			_, err := tx.Exec(`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`, postID, cid)
			if err != nil {
				tx.Rollback()
				RenderError(w, r, db, http.StatusInternalServerError, "Error linking categories", r.Referer())
				return
			}
		}

		if err := tx.Commit(); err != nil {
			RenderError(w, r, db, http.StatusInternalServerError, "Server error", r.Referer())
			return
		}

		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return

	} else if r.Method == http.MethodGet {
		categories := []models.Category{}
		data := models.CreatePostData{
			User:       user,
			Categories: categories,
			Year:       time.Now().Year(),
			Error:      "",
			Title:      "",
			Content:    "",
		}

		// Load categories from DB
		catRows, err := db.Query(`SELECT id, name FROM categories WHERE name != 'Other' ORDER BY name`)
		if err != nil {
			data.Error = "Failed to load categories"
		} else {
			defer catRows.Close()
			for catRows.Next() {
				var c models.Category
				if err := catRows.Scan(&c.ID, &c.Name); err != nil {
					data.Error = "Failed to read category"
					break
				}
				data.Categories = append(data.Categories, c)
			}
		}

		if err := models.Tmp1.ExecuteTemplate(w, "create_post.html", data); err != nil {
			log.Println("tmpl err (create_post GET):", err)
			http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		RenderError(w, r, db, http.StatusMethodNotAllowed, "Invalid method", "")
		return
	}
}

func ViewPostHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		RenderError(w, r, db, http.StatusMethodNotAllowed, "Method not allowed", "")
		return
	}
	// Get post ID from query
	idStr := r.URL.Query().Get("id")
	postID, err := strconv.Atoi(idStr)
	if err != nil || postID <= 0 {
		RenderError(w, r, db, http.StatusNotFound, "The page you were looking for doesn't exist", "")
		return
	}

	// Fetch post
	var p models.PostData
	var image sql.NullString
	err = db.QueryRow(`
    SELECT p.id, p.title, p.content, p.image_url, u.username, p.created_at, p.likes, p.dislikes
    FROM posts p
    LEFT JOIN users u ON p.user_id = u.id
    WHERE p.id = ?
	`, postID).Scan(&p.ID, &p.Title, &p.Content, &image, &p.Author, &p.CreatedAt, &p.Likes, &p.Dislikes)
	if err != nil {
		RenderError(w, r, db, http.StatusNotFound, "The page you were looking for doesn't exist", "")
		return
	}

	if image.Valid {
		p.ImageURL = helpers.CachedImageURL(image.String)
	}

	// Fetch categories
	rows, err := db.Query(`
		SELECT c.name
		FROM categories c
		INNER JOIN post_categories pc ON c.id = pc.category_id
		WHERE pc.post_id = ?
	`, postID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var cat string
			rows.Scan(&cat)
			p.Categories = append(p.Categories, cat)
		}
	}

	// Count comments
	err = db.QueryRow(`SELECT COUNT(*) FROM comments WHERE post_id = ?`, postID).Scan(&p.CommentsCount)
	if err != nil {
		p.CommentsCount = 0
	}

	// Optional: create excerpt
	if len(p.Content) > 200 {
		p.Excerpt = p.Content[:200] + "..."
	} else {
		p.Excerpt = p.Content
	}

	// Get logged-in user, if any
	var user *models.UserData
	if userID, _ := helpers.GetUserFromSession(r, db); userID != 0 {
		var u models.UserData
		err := db.QueryRow(`
    	SELECT id, username, name, email,
           COALESCE(birthday, ''),
           COALESCE(bio, ''),
           COALESCE(avatar_url, '')
    	FROM users
    	WHERE id = ?
		`, userID).Scan(&u.ID, &u.Username, &u.Name, &u.Email, &u.Birthday, &u.Bio, &u.AvatarURL)
		if err == nil {
			// Use cached URL
			u.AvatarURL = helpers.CachedImageURL(u.AvatarURL)
			user = &u
		}
	}

	// If logged in, fetch user’s vote on this post
	if user != nil {
		_ = db.QueryRow(`
        SELECT COALESCE(value,0) 
        FROM votes 
        WHERE user_id = ? AND post_id = ? AND comment_id = 0
    `, user.ID, postID).Scan(&p.UserVote)
	}

	// Fetch comments
	commentRows, err := db.Query(`
		SELECT c.id, u.username, c.content, c.created_at, c.likes, c.dislikes
		FROM comments c
		LEFT JOIN users u ON c.user_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC
	`, postID)
	var comments []models.CommentData
	if err == nil {
		defer commentRows.Close()
		for commentRows.Next() {
			var c models.CommentData
			commentRows.Scan(&c.ID, &c.Author, &c.Content, &c.CreatedAt, &c.Likes, &c.Dislikes)

			if user != nil {
				_ = db.QueryRow(`
                SELECT COALESCE(value,0)
                FROM votes
                WHERE user_id = ? AND post_id = 0 AND comment_id = ?
            `, user.ID, c.ID).Scan(&c.UserVote)
			}

			comments = append(comments, c)
		}
	}

	data := map[string]interface{}{
		"Post":     p,
		"User":     user,
		"Comments": comments,
		"Year":     time.Now().Year(),
	}

	if err := models.Tmp1.ExecuteTemplate(w, "post.html", data); err != nil {
		log.Println("tmpl err (post):", err)
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
}

func AddCommentHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	userID, err := helpers.GetUserFromSession(r, db)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	ref := r.Header.Get("Referer")
	postIDStr := r.FormValue("post_id")
	content := strings.TrimSpace(r.FormValue("content"))
	var redirectURL string
	redirectURL = r.FormValue("redirect")
	if redirectURL == "" {
		redirectURL = r.FormValue("comment_field")
	}

	if r.Method != http.MethodPost {
		RenderError(w, r, db, http.StatusMethodNotAllowed, "Invalid method", redirectURL)
		return
	}

	if parts := strings.Split(ref, "="); parts[1] != postIDStr {
		RenderError(w, r, db, http.StatusMethodNotAllowed, "Error user tried to comment on from another post.", redirectURL)
		return
	}

	if content == "" {
		RenderError(w, r, db, http.StatusBadRequest, "Comment cannot be empty.", redirectURL)
		return
	}

	clean := strings.ReplaceAll(content, "\n", "")
	clean = strings.ReplaceAll(clean, "\r", "")
	if len(clean) > 300 {
		RenderError(w, r, db, http.StatusBadRequest, "Comment can't exceed 300 characters.", redirectURL)
		return
	}

	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		RenderError(w, r, db, http.StatusBadRequest, "Invalid post ID", redirectURL)
		return
	}
	var comment sql.Result
	comment, err = db.Exec(`INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)`,
		postID, userID, content)
	if err != nil {
		RenderError(w, r, db, http.StatusInternalServerError, "Error adding comment", "/posts/new")
		return
	}

	commentID, err := comment.LastInsertId()
	if err != nil {
		RenderError(w, r, db, http.StatusInternalServerError, "Error getting comment ID", "/posts/new")
		return
	}

	CreateNotification(userID, postID, "comment", db)

	url := fmt.Sprintf("/post?id=%d#comment-%d", postID, commentID)

	// Redirect back to the post page
	http.Redirect(w, r, url, http.StatusSeeOther)
}
