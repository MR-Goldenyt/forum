package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"forum/backend/helpers"
	"forum/backend/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func RegisterHandlers(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method == http.MethodPost {
		formData := models.AuthViewData{
			Name:     r.FormValue("name"),
			Username: r.FormValue("username"),
			Email:    r.FormValue("email"),
			Password: r.FormValue("password"),
			Gender:   r.FormValue("gender"),
			Birthday: r.FormValue("birthday"),
			Year:     time.Now().Year(),
		}

		allowed := map[string]bool{
			"male":           true,
			"female":         true,
			"prefer_not_say": true,
		}

		if !helpers.ValidateFullName(formData.Name) {
			RenderRegisterError(w, formData, "Full name must be 2-30 characters long and can only contain letters", "name")
			return
		}
		if !helpers.ValidateUserName(formData.Username) {
			RenderRegisterError(w, formData, "Username must be 3-20 characters long and can only contain letters, numbers, underscores, and periods.", "username")
			return
		}
		if !helpers.ValidateEmail(formData.Email) {
			RenderRegisterError(w, formData, "Invalid email format", "email")
			return
		}
		if !helpers.ValidatePassword(formData.Password) {
			RenderRegisterError(w, formData, "Password must be at least 8 characters long and contain at least one uppercase letter, one lowercase letter, one digit, and one special character.", "password")
			return
		}
		if !helpers.ValidateBirthday(formData.Birthday) {
			RenderRegisterError(w, formData, "Invalid birthday format. Please use YYYY-MM-DD.", "birthday")
			return
		}
		if !allowed[formData.Gender] {
			RenderRegisterError(w, formData, "Invalid gender selected. Please choose a valid option.", "gender")
			return
		}

		var exists int
		err := db.QueryRow(`
    	SELECT COUNT(*) 
    	FROM users 
    	WHERE LOWER(username) = LOWER(?) OR LOWER(email) = LOWER(?)`, formData.Username, formData.Email).Scan(&exists)
		if err != nil {
			RenderError(w, r, db, http.StatusInternalServerError, "Server error checking user", "/register")
			return
		}

		if exists > 0 {
			RenderRegisterError(w, formData, "Email or username already exists", "username")
			return
		}

		hashed, err := bcrypt.GenerateFromPassword([]byte(r.FormValue("password")), bcrypt.DefaultCost)
		if err != nil {
			RenderRegisterError(w, formData, "Server error creating your account", "")
			return
		}

		_, err = db.Exec(`INSERT INTO users (name, username, email, password, gender, created_at, birthday) 
                  VALUES (?, ?, ?, ?, ?, ?, ?)`,
			formData.Name, formData.Username, formData.Email, hashed, formData.Gender, time.Now().Format("2006-01-02 15:04:05"), formData.Birthday)
		if err != nil {
			RenderRegisterError(w, formData, "Error saving user to database", "")
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	} else if r.Method == http.MethodGet {
		// Already logged in? Redirect home.
		if userID, err := helpers.GetUserFromSession(r, db); err == nil && userID != 0 {
			http.Redirect(w, r, "/home", http.StatusSeeOther)
			return
		}

		// GET: render register page with fields header/footer expect
		view := models.AuthViewData{
			User:  nil,
			Year:  time.Now().Year(),
			Error: "",
		}
		if err := models.Tmp1.ExecuteTemplate(w, "register.html", view); err != nil {
			log.Println("tmpl err (register):", err)
			http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		RenderError(w, r, db, http.StatusMethodNotAllowed, "Method not allowed", "")
	}
}

func LoginHandlers(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method == http.MethodPost {
		identifier := r.FormValue("identifier")
		password := r.FormValue("password")
		if identifier == "" || password == "" {
			RenderError(w, r, db, http.StatusUnauthorized, "Invalid username or password", "/login")
			return
		}
		var id int
		var hashed string
		err := db.QueryRow(`
			SELECT id, password
			FROM users
			WHERE LOWER(username) = LOWER(?) OR LOWER(email) = LOWER(?)`,
			identifier, identifier,
		).Scan(&id, &hashed)
		if err != nil {
			RenderError(w, r, db, http.StatusUnauthorized, "Invalid username or password", "/login")
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password)); err != nil {
			RenderError(w, r, db, http.StatusUnauthorized, "Invalid username or password", "/login")
			return
		}

		_, err = db.Exec(`DELETE FROM sessions WHERE user_id = ?`, id)
		if err != nil {
			log.Printf("Error deleting old sessions for user %d: %v", id, err)
			RenderError(w, r, db, http.StatusInternalServerError, "Server error, unable to create your session.", "/login")
			return
		}

		sessionID := uuid.New().String()
		timeNow := time.Now().UTC()
		// expires := timeNow.Add(1 * time.Hour)
		expires := timeNow.Add(1 * time.Hour)

		_, err = db.Exec(`
			INSERT INTO sessions (id, user_id, started_at, expires_at)
			VALUES (?, ?, ?, ?)`,
			sessionID, id,
			timeNow.Format("2006-01-02 15:04:05"),
			expires.Format("2006-01-02 15:04:05"),
		)
		if err != nil {
			RenderError(w, r, db, http.StatusInternalServerError, "Server error, unable to create your session.", "/login")
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    sessionID,
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
			MaxAge:   3600,
		})

		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	} else if r.Method == http.MethodGet {
		// Already logged in? Redirect home.
		if userID, err := helpers.GetUserFromSession(r, db); err == nil && userID != 0 {
			http.Redirect(w, r, "/home", http.StatusSeeOther)
			return
		}

		// GET: render login page with fields header/footer and template expect
		view := models.AuthViewData{
			User:  nil,
			Year:  time.Now().Year(),
			Error: "",
		}
		if err := models.Tmp1.ExecuteTemplate(w, "login.html", view); err != nil {
			log.Println("tmpl err (login):", err)
			http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		RenderError(w, r, db, http.StatusMethodNotAllowed, "Method not allowed", "")
	}
}

func RenderRegisterError(w http.ResponseWriter, form models.AuthViewData, errMsg string, clearField string) {
	form.Error = errMsg
	switch clearField {
	case "name":
		form.Name = ""
	case "username":
		form.Username = ""
	case "email":
		form.Email = ""
	case "password":
		form.Password = ""
	case "gender":
		form.Gender = ""
	case "birthday":
		form.Birthday = ""
	}
	if err := models.Tmp1.ExecuteTemplate(w, "register.html", form); err != nil {
		log.Println("tmpl err (register):", err)
		http.Error(w, "template error: "+err.Error(), http.StatusInternalServerError)
	}
}
