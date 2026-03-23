package handlers

import (
	"database/sql"
	"forum/backend/helpers"
	"forum/backend/models"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

func ProfileHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodGet {
		RenderError(w, r, db, http.StatusMethodNotAllowed, "Invalid method", r.Referer())
		return
	}

	userID, err := helpers.GetUserFromSession(r, db)
	if err != nil || userID == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	// fmt.Println("UserID:", userID) // Debugging line

	var user models.UserData
	var birthday string
	var bio sql.NullString
	var avatar sql.NullString

	err = db.QueryRow(`
        SELECT id, username, name, email, birthday, bio, avatar_url
        FROM users
        WHERE id = ?
    `, userID).Scan(&user.ID, &user.Username, &user.Name, &user.Email, &birthday, &bio, &avatar)
	if err != nil {
		log.Println(err)
		RenderError(w, r, db, http.StatusInternalServerError, "Error fetching user profile", "/home")
		return
	}

	t, parseErr := time.Parse("2006-01-02", birthday)
	if parseErr == nil {
		user.Birthday = t.Format("02-01-2006") // dd-mm-yyyy
	} else {
		// fallback if parsing fails
		log.Println(parseErr)
		user.Birthday = birthday
	}

	if bio.Valid {
		user.Bio = bio.String
	}
	if avatar.Valid {
		user.AvatarURL = helpers.CachedImageURL(avatar.String)
	}

	profile := models.Profile{
		User:         &user,
		PostDatas:    nil,
		CommentDatas: nil,
		Year:         time.Now().Year(),
	}

	if err := models.Tmp1.ExecuteTemplate(w, "profile", profile); err != nil {
		log.Printf("template execution error: %v", err)
		RenderError(w, r, db, http.StatusInternalServerError, "Error rendering profile template", "/home")
		return
	}

}

func EditProfileHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {

	if r.Method == http.MethodGet {
		userID, err := helpers.GetUserFromSession(r, db)
		if err != nil || userID == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		// fmt.Println("UserID:", userID) // Debugging line
		referer := r.Referer()
		if referer == "" || !strings.HasSuffix(referer, "/profile") || r.FormValue("trigger_edit") != "1" {
			RenderError(w, r, db, http.StatusForbidden, "Oops! It looks like you tried to access a page you don’t have permission for.", "")
			return
		}

		var user models.UserData
		var bio sql.NullString
		var avatar sql.NullString

		err = db.QueryRow(`
        SELECT id, username, name, email, birthday, bio, avatar_url
        FROM users
        WHERE id = ?
    `, userID).Scan(&user.ID, &user.Username, &user.Name, &user.Email, &user.Birthday, &bio, &avatar)
		if err != nil {
			log.Println(err)
			RenderError(w, r, db, http.StatusInternalServerError, "Error fetching user profile", "/home")
			return
		}

		if bio.Valid {
			user.Bio = bio.String
		}
		if avatar.Valid {
			user.AvatarURL = helpers.CachedImageURL(avatar.String)
		}

		t, err := time.Parse("2006-01-02", user.Birthday) // YYYY-MM-DD
		if err != nil {
			t = time.Now() // fallback
		}
		user.Birthday = t.Format("2006-01-02") // keep YYYY-MM-DD for input[type=date]

		data := models.EditProfileData{
			User:  &user,
			Flash: "",
			Error: "",
			Year:  time.Now().Year(),
		}

		if err := models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data); err != nil {
			log.Printf("template execution error: %v", err)
			RenderError(w, r, db, http.StatusInternalServerError, "Error rendering profile template", "/home")
			return
		}
		return
	} else if r.Method == http.MethodPost {
		// Get current user ID from session
		userID, err := helpers.GetUserFromSession(r, db)
		if err != nil || userID == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		referer := r.Referer()
		if referer == "" || !(strings.HasSuffix(referer, "/profile/edit") || strings.HasSuffix(referer, "/profile/edit?trigger_edit=1")) {
			RenderError(w, r, db, http.StatusForbidden, "Oops! It looks like you tried to access a page you don’t have permission for.", "")
			return
		}

		// Parse multipart form (for file upload)
		err = r.ParseMultipartForm(10 << 20) // 10 MB max memory
		if err != nil {
			data := models.EditProfileData{
				User:  &models.UserData{ID: userID},
				Error: "Failed to parse form data",
				Flash: "",
				Year:  time.Now().Year(),
			}
			models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
			return
		}

		// Read form fields
		username := r.FormValue("username")
		name := helpers.NormalizeSpaces(strings.TrimSpace(r.FormValue("name")))
		email := r.FormValue("email")
		birthday := r.FormValue("birthday") // YYYY-MM-DD
		bio := r.FormValue("bio")
		password := r.FormValue("password") // optional, if changing password

		// Fetch current user data from DB
		var user models.UserData
		var bioVal, avatarVal sql.NullString
		err = db.QueryRow(`
        SELECT id, username, name, email, birthday, bio, avatar_url
        FROM users WHERE id=?
    	`, userID).Scan(&user.ID, &user.Username, &user.Name, &user.Email, &user.Birthday, &bioVal, &avatarVal)
		if err != nil {
			data := models.EditProfileData{
				User:  &user,
				Error: "Failed to fetch user data",
				Flash: "",
				Year:  time.Now().Year(),
			}
			models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
			return
		}
		if bioVal.Valid {
			user.Bio = bioVal.String
		}
		if avatarVal.Valid {
			user.AvatarURL = helpers.CachedImageURL(avatarVal.String)
		}

		// Validation

		// Username validation
		if !helpers.ValidateUserName(username) {
			data := models.EditProfileData{
				User:  &user,
				Error: "Invalid Username!!!",
				Flash: "",
				Year:  time.Now().Year(),
			}
			models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
			return
		}

		// Name validation
		if !helpers.ValidateFullName(name) {
			data := models.EditProfileData{
				User:  &user,
				Error: "Invalid Name!!!",
				Flash: "",
				Year:  time.Now().Year(),
			}
			models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
			return
		}

		// Email validation
		if len(email) > 254 || !strings.Contains(email, "@") {
			data := models.EditProfileData{
				User:  &user,
				Error: "Invalid email address!!!",
				Flash: "",
				Year:  time.Now().Year(),
			}
			models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
			return
		}

		// // Password validation (if used)
		// if !validatePassword(password) {
		// 	data := EditProfileData{
		// 		User:  &user,
		// 		Error: "Invalid password!!!",
		// 		Flash: "",
		// 		Year:  time.Now().Year(),
		// 	}
		// 	Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
		// 	return
		// }

		// Birthday validation
		t, err := time.Parse("2006-01-02", birthday)
		if err != nil {
			data := models.EditProfileData{
				User:  &user,
				Error: "Invalid Birthdate format!!!",
				Flash: "",
				Year:  time.Now().Year(),
			}
			models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
			return
		}
		age := time.Now().Year() - t.Year()
		if age < 13 || age > 100 {
			data := models.EditProfileData{
				User:  &user,
				Error: "You must be at least 13 years old.",
				Flash: "",
				Year:  time.Now().Year(),
			}
			models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
			return
		}

		// Bio validation
		if len(bio) > 500 {
			data := models.EditProfileData{
				User:  &user,
				Error: "Bio is too long.",
				Flash: "",
				Year:  time.Now().Year(),
			}
			models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
			return
		}

		// Avatar validation
		file, fileHeader, err := r.FormFile("avatar")
		var avatarURL string
		if err == nil {
			defer file.Close()

			// Check MIME type
			buf := make([]byte, 512)
			_, err := file.Read(buf)
			if err != nil {
				data := models.EditProfileData{
					User:  &user,
					Error: "Failed to read uploaded file",
					Flash: "",
					Year:  time.Now().Year(),
				}
				models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
				return
			}

			contentType := http.DetectContentType(buf)
			if !(contentType == "image/jpeg" || contentType == "image/png") {
				data := models.EditProfileData{
					User:  &user,
					Error: "Unsupported image type. Only JPEG, JPG, or PNG allowed.",
					Flash: "",
					Year:  time.Now().Year(),
				}
				models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
				return
			}

			// File extension validation
			ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
			if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
				data := models.EditProfileData{
					User:  &user,
					Error: "Unsupported image type. Only JPEG, JPG, or PNG allowed.",
					Flash: "",
					Year:  time.Now().Year(),
				}
				models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
				return
			}

			maxSize := int64(4 << 20) // 2 MB
			if fileHeader.Size > maxSize {
				data := models.EditProfileData{
					User:  &user,
					Error: "File is too large. Max size is 4 MB.",
					Flash: "",
					Year:  time.Now().Year(),
				}
				models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
				return
			}

			// Reset file read pointer
			_, err = file.Seek(0, io.SeekStart)
			if err != nil {
				data := models.EditProfileData{
					User:  &user,
					Error: "Failed to process uploaded file",
					Flash: "",
					Year:  time.Now().Year(),
				}
				models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
				return
			}

			// Upload to 0x0.st
			avatarURL, err = helpers.UploadTo0x0(file, fileHeader.Filename)
			if err != nil {
				data := models.EditProfileData{
					User:  &user,
					Error: "Failed to upload avatar",
					Flash: "",
					Year:  time.Now().Year(),
				}
				models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
				return
			}
		} else if r.FormValue("remove_avatar") == "1" {
			avatarURL = ""
		} else {
			avatarURL = user.AvatarURL
		}

		// Check if the submitted data is identical to the current DB values
		if username == user.Username &&
			name == user.Name &&
			email == user.Email &&
			bio == user.Bio &&
			t.Format("2006-01-02") == user.Birthday &&
			avatarURL == user.AvatarURL &&
			password == "" { // assuming empty password means no change

			data := models.EditProfileData{
				User:  &user,
				Flash: "",
				Error: "No changes were made, nothing to update.",
				Year:  time.Now().Year(),
			}
			models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
			return
		}

		// Update database
		_, err = db.Exec(`
        UPDATE users
        SET name=?, username=?, email=?, birthday=?, bio=?, avatar_url=?
        WHERE id=?
    	`, name, username, email, t.Format("2006-01-02"), bio, avatarURL, userID)
		if err != nil {
			data := models.EditProfileData{
				User:  &user,
				Error: "Failed to update profile",
				Flash: "",
				Year:  time.Now().Year(),
			}
			models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
			return
		}

		// Update struct for template
		user.Name = name
		user.Username = username
		user.Email = email
		user.Birthday = t.Format("2006-01-02")
		user.Bio = bio
		user.AvatarURL = avatarURL

		data := models.EditProfileData{
			User:  &user,
			Flash: "Profile updated successfully!",
			Error: "",
			Year:  time.Now().Year(),
		}

		models.Tmp1.ExecuteTemplate(w, "profile-edit.html", data)
	} else {
		RenderError(w, r, db, http.StatusMethodNotAllowed, "Invalid method", r.Referer())
		return
	}
}

