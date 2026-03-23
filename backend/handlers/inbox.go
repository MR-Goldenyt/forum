package handlers

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"forum/backend/helpers"
	"forum/backend/models"
)

func InboxHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodGet {
		RenderError(w, r, db, http.StatusMethodNotAllowed, "Method not allowed", "")
		return
	}

	const pageSize = 2

	offsetParam := r.URL.Query().Get("offset")
	offset := pageSize
	if offsetParam != "" {
		if o, err := strconv.Atoi(offsetParam); err == nil {
			offset = o + pageSize
		}
	}

	userID, err := helpers.GetUserFromSession(r, db)
	if err != nil || userID == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	var user *models.UserData
	var u models.UserData

	// Fetch user details
	err = db.QueryRow(`
		SELECT id, username, name, email, 
			   COALESCE(birthday, ''), 
			   COALESCE(bio, ''), 
			   COALESCE(avatar_url, '')
		FROM users 
		WHERE id = ?
	`, userID).Scan(&u.ID, &u.Username, &u.Name, &u.Email, &u.Birthday, &u.Bio, &u.AvatarURL)

	if err == nil {
		u.AvatarURL = helpers.CachedImageURL(u.AvatarURL)
		user = &u
	} else if err != sql.ErrNoRows {
		log.Printf("Error fetching user data for ID %d: %v", userID, err)
	}

	// Fetch Notifications
	var notifications []models.NotificationData
	rows, err := db.Query(`
		SELECT id, sender_name, title, message, post_link, created_at 
		FROM notifications 
		WHERE receiver_id = ? 
		ORDER BY created_at DESC 
		LIMIT 20`, userID)

	if err != nil {
		log.Printf("Error querying notifications for user %d: %v", userID, err)
	} else {
		defer rows.Close()
		for rows.Next() {
			var n models.NotificationData
			err := rows.Scan(&n.ID, &n.Sender, &n.Title, &n.Message, &n.PostLink, &n.CreatedAt)
			if err != nil {
				log.Printf("Scan error: %v", err)
				continue
			}
			notifications = append(notifications, n)
		}
	}

	data := models.InboxData{
		User:             user,
		NotificationData: notifications,
		Year:             time.Now().Year(),
		PreviousURL:      helpers.GetLastPage(userID, db),
		CurrentURL:       helpers.GetCurrentPage(userID, db),
		HasMore:          false,
		Offset:           offset,
		Flash:            "",
	}

	if len(notifications) > offset {
		data.HasMore = true
		data.NextNotificationID = data.NotificationData[offset].ID
		data.NotificationData = data.NotificationData[:offset]
	}

	if err := models.Tmp1.ExecuteTemplate(w, "inbox.html", data); err != nil {
		log.Printf("Template execution error (inbox): %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func CreateNotification(senderID int, postID int, eventType string, db *sql.DB) {
	events := map[string]models.NotificationData{
		"like":    {Title: "New Like", Message: "liked your post", Suffix: ""},
		"dislike": {Title: "New Dislike", Message: "disliked your post", Suffix: ""},
		"comment": {Title: "New Comment", Message: "commented on your post", Suffix: "#comments-section"},
	}

	template, ok := events[eventType]
	if !ok {
		return
	}

	var receiverID int
	var postTitle string
	var senderName string

	err := db.QueryRow(`SELECT user_id, title FROM posts WHERE id = ?`, postID).Scan(&receiverID, &postTitle)
	if err != nil {
		return
	}

	if receiverID == senderID {
		return
	}

	db.QueryRow(`SELECT username FROM users WHERE id = ?`, senderID).Scan(&senderName)

	fullMessage := fmt.Sprintf("%s %s: %s", senderName, template.Message, postTitle)
	link := fmt.Sprintf("/post?id=%d%s", postID, template.Suffix)

	_, err = db.Exec(`
        INSERT INTO notifications (receiver_id, sender_name, title, message, post_link)
        VALUES (?, ?, ?, ?, ?)`,
		receiverID, senderName, template.Title, fullMessage, link)
	if err != nil {
		log.Printf("ERROR: Could not create notification: %v", err)
	}
}
