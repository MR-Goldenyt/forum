package handlers

import (
	"database/sql"
	"fmt"
	"forum/backend/helpers"
	"forum/backend/models"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func HomeHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		RenderError(w, r, db, http.StatusMethodNotAllowed, "Method not allowed", "")
		return
	}

	const pageSize = 12

	offsetParam := r.URL.Query().Get("offset")
	offset := pageSize
	if offsetParam != "" {
		if o, err := strconv.Atoi(offsetParam); err == nil {
			offset = o + pageSize
		}
	}

	userID, _ := helpers.GetUserFromSession(r, db)

	data := models.HomePageData{
		Offset: offset,
		Year:   time.Now().Year(),
	}

	// Logged-in User
	var u models.UserData
	if userID != 0 {

		err := db.QueryRow(`
		SELECT id, username, name, email,
			COALESCE(birthday, ''),
			COALESCE(bio, ''),
			COALESCE(avatar_url, '')
		FROM users
		WHERE id = ?
		`, userID).Scan(&u.ID, &u.Username, &u.Name, &u.Email, &u.Birthday, &u.Bio, &u.AvatarURL)

		u.AvatarURL = helpers.CachedImageURL(u.AvatarURL)
		if err != nil {
			log.Println(err)
		} else {
			data.User = &u
		}
	}

	// Categories
	catRows, err := db.Query(`SELECT id, name FROM categories ORDER BY name`)
	if err == nil {
		defer catRows.Close()
		for catRows.Next() {
			var c models.Category
			if err := catRows.Scan(&c.ID, &c.Name); err == nil {
				data.Categories = append(data.Categories, c)
			}
		}
	}

	// Filters
	selectedCategories := r.URL.Query()["categories[]"]
	data.Scope = r.URL.Query().Get("scope")

	selectedCategoryMap := make(map[string]bool)
	for _, cat := range selectedCategories {

		if cat != "" {
			validCategory := false
			for _, c := range data.Categories {
				if c.Name == cat {
					validCategory = true
					break
				}
			}

			if !validCategory {
				RenderError(w, r, db, http.StatusBadRequest, "No Such Category!!!", "")
				return
			}
		}

		selectedCategoryMap[cat] = true
	}

	data.SelectedCategories = selectedCategories
	data.SelectedCategoryMap = selectedCategoryMap

	// Base Query
	postQuery := `
		SELECT DISTINCT p.id, p.title, u.username, p.content, p.created_at, p.likes, p.dislikes
		FROM posts p
		JOIN users u ON p.user_id = u.id
	`

	var joins []string
	var conditions []string
	var args []interface{}

	// Category filter
	if len(data.SelectedCategories) > 0 {
		joins = append(joins, "JOIN post_categories pc ON p.id = pc.post_id")
		joins = append(joins, "JOIN categories c ON pc.category_id = c.id")

		// Build placeholders like (?, ?, ?)
		placeholders := strings.Repeat("?,", len(data.SelectedCategories))
		placeholders = placeholders[:len(placeholders)-1]

		conditions = append(conditions, fmt.Sprintf("c.name IN (%s)", placeholders))

		// Add all selected categories as args
		for _, cat := range data.SelectedCategories {
			args = append(args, cat)
		}
	}

	// Scope filter
	if data.User != nil {
		switch data.Scope {
		case "mine":
			conditions = append(conditions, "p.user_id = ?")
			args = append(args, data.User.ID)
		case "reacted":
			conditions = append(conditions, `
				EXISTS (
					SELECT 1 FROM votes v 
					WHERE v.post_id = p.id AND v.user_id = ? AND v.comment_id = 0 AND NOT v.value = 0
				)
			`)

			args = append(args, data.User.ID)
		case "commented":
			conditions = append(conditions, `
				EXISTS (
					SELECT 1
					FROM comments c
					WHERE c.post_id = p.id
					AND c.user_id = ?
				)
			`)
			args = append(args, data.User.ID)
			data.HasComment = true
		case "":
			break
		default:
			RenderError(w, r, db, http.StatusBadRequest, "invalid scope!!!", "")
			return
		}
	}

	// Build final query
	if len(joins) > 0 {
		postQuery += " " + strings.Join(joins, " ")
	}
	if len(conditions) > 0 {
		postQuery += " WHERE " + strings.Join(conditions, " AND ")
	}
	postQuery += " ORDER BY p.created_at DESC"

	// Posts
	limit := offset + 1
	postQuery += " LIMIT ?"
	args = append(args, limit)

	rowsPosts, err := db.Query(postQuery, args...)
	if err == nil {
		defer rowsPosts.Close()

		for rowsPosts.Next() {
			var p models.PostData
			var author, content string

			if err := rowsPosts.Scan(&p.ID, &p.Title, &author, &content, &p.CreatedAt, &p.Likes, &p.Dislikes); err != nil {
				continue
			}

			p.Author = author

			// Trim and shorten title
			p.Title = strings.TrimSpace(p.Title)
			if len(p.Title) > 45 {
				p.Title = p.Title[:45] + "..."
			}

			// Generate excerpt
			content = strings.TrimSpace(content)
			if len(content) > 150 {
				p.Excerpt = content[:150] + "..."
			} else {
				p.Excerpt = content
			}

			// Categories for this post
			cRows, err := db.Query(`
				SELECT c.name 
				FROM post_categories pc
				JOIN categories c ON pc.category_id = c.id
				WHERE pc.post_id = ?`, p.ID)
			if err == nil {
				for cRows.Next() {
					var name string
					if err := cRows.Scan(&name); err == nil {
						p.Categories = append(p.Categories, name)
					}
				}
				cRows.Close()
			}

			// Comment count
			_ = db.QueryRow(`SELECT COUNT(*) FROM comments WHERE post_id = ?`, p.ID).Scan(&p.CommentsCount)

			if data.HasComment {
				extra := models.ExtraPostData{ID: p.ID}

				// Fetch comments for this specific post
				commentRows, err := db.Query(`
                    SELECT c.id, u.username, c.content, c.created_at, c.likes, c.dislikes,
                        COALESCE((SELECT v.value FROM votes v WHERE v.comment_id = c.id AND v.user_id = ?), 0)
                    FROM comments c
                    JOIN users u ON c.user_id = u.id
                    WHERE c.post_id = ?
					AND c.user_id = ?
                    ORDER BY c.created_at ASC
					`, data.User.ID, p.ID, data.User.ID)

				if err == nil {
					for commentRows.Next() {
						var c models.CommentData
						if err := commentRows.Scan(&c.ID, &c.Author, &c.Content, &c.CreatedAt, &c.Likes, &c.Dislikes, &c.UserVote); err == nil {
							extra.Comments = append(extra.Comments, c)
						}
					}
					commentRows.Close()
				}
				if len(extra.Comments) > 0 {
					data.Comments = append(data.Comments, extra)
				}
			}
			// User vote
			if data.User != nil {
				_ = db.QueryRow(`
					SELECT COALESCE(value, 0)
					FROM votes
					WHERE user_id = ? AND post_id = ? AND comment_id = 0
				`, data.User.ID, p.ID).Scan(&p.UserVote)
			}

			data.Posts = append(data.Posts, p)
		}

		if len(data.Posts) > offset {
			data.HasMore = true
			data.NextPostID = data.Posts[offset].ID
			data.Posts = data.Posts[:offset]
		}
	}

	data.CurrentURL = helpers.GetLastPage(userID, db)

	// Render Template
	if err := models.Tmp1.ExecuteTemplate(w, "home.html", data); err != nil {
		log.Println("tmpl err (home):", err)
		RenderError(w, r, db, http.StatusInternalServerError, "", "")
	}
}
