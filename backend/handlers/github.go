package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"forum/backend/helpers"
	"forum/backend/models"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

func HandleGithubLogin(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	u := fmt.Sprintf("https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s&scope=%s",
		models.GithubClientID,
		url.QueryEscape(models.GithubRedirectURL),
		url.QueryEscape("read:user user:email"))

	http.Redirect(w, r, u, http.StatusTemporaryRedirect)
}

func HandleGithubCallback(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	code := r.URL.Query().Get("code")
	if code == "" {
		RenderError(w, r, db, http.StatusBadRequest, "Code missing", "/login")
		return
	}

	// 1. Exchange Code for Token
	values := url.Values{
		"client_id":     {models.GithubClientID},
		"client_secret": {models.GithubClientSecret},
		"code":          {code},
		"redirect_uri":  {models.GithubRedirectURL},
	}

	req, _ := http.NewRequest("POST", "https://github.com/login/oauth/access_token", strings.NewReader(values.Encode()))
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		RenderError(w, r, db, http.StatusInternalServerError, "Token exchange failed", "/login")
		return
	}
	defer resp.Body.Close()

	var tokenData struct {
		AccessToken string `json:"access_token"`
	}
	json.NewDecoder(resp.Body).Decode(&tokenData)

	// 2. Fetch User Info
	req, _ = http.NewRequest("GET", "https://api.github.com/user", nil)
	req.Header.Set("Authorization", "Bearer "+tokenData.AccessToken)

	userResp, err := client.Do(req)
	if err != nil {
		RenderError(w, r, db, http.StatusInternalServerError, "Failed to fetch user", "/login")
		return
	}
	defer userResp.Body.Close()

	var gUser struct {
		Login     string `json:"login"`
		AvatarURL string `json:"avatar_url"`
		Name      string `json:"name"`
		Email     string `json:"email"`
	}
	// Read body once for both DUMP and Decoding
	bodyBytes, _ := io.ReadAll(userResp.Body)
	json.Unmarshal(bodyBytes, &gUser)

	// 3. Email fallback
	if gUser.Email == "" {
		gUser.Email = fetchGithubEmail(tokenData.AccessToken)
	}

	// Sanitize the Full Name
	displayName := gUser.Name
	if displayName == "" || len(displayName) < 2 {
		displayName = helpers.SanitizeFullName(gUser.Login)
	}

	// AVATAR UPLOAD
	pfp := gUser.AvatarURL
	imgResp, err := http.Get(gUser.AvatarURL)
	if err == nil && imgResp.StatusCode == http.StatusOK {
		defer imgResp.Body.Close()
		filename := gUser.Login + "_github.png"
		if hostedURL, uploadErr := helpers.UploadTo0x0(imgResp.Body, filename); uploadErr == nil {
			pfp = hostedURL
		} else {
			log.Println("Failed to upload picture", uploadErr)
		}
	}

	// DATABASE LOGIC (sign in or signup)
	var userID int
	err = db.QueryRow(`SELECT id FROM users WHERE LOWER(email) = LOWER(?)`, gUser.Email).Scan(&userID)

	if err == sql.ErrNoRows {
		// NEW USER: REGISTER
		baseUsername := gUser.Login
		// Ensure username is valid according to ValidateUserName
		if !helpers.ValidateUserName(baseUsername) {
			baseUsername = "user"
		}

		finalUsername := baseUsername
		var count int
		db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", finalUsername).Scan(&count)
		if count > 0 {
			finalUsername = baseUsername + "_" + uuid.New().String()[:4]
		}

		now := time.Now().Format("2006-01-02 15:04:05")
		res, err := db.Exec(`INSERT INTO users (name, username, email, password, gender, created_at, birthday, avatar_url) 
            VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			displayName, finalUsername, gUser.Email, "GITHUB_"+uuid.New().String(), "prefer_not_say", now, "2000-01-01", pfp)
		if err != nil {
			log.Println("Database Insert Error:", err)
			RenderError(w, r, db, http.StatusInternalServerError, "Failed to create account", "/login")
			return
		}
		newID, _ := res.LastInsertId()
		userID = int(newID)
	} else if err != nil {
		RenderError(w, r, db, http.StatusInternalServerError, "Database error", "/login")
		return
	}

	// 6. SESSION LOGIC
	db.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)

	sessionID := uuid.New().String()
	expires := time.Now().UTC().Add(24 * time.Hour)

	_, err = db.Exec(`INSERT INTO sessions (id, user_id, started_at, expires_at) VALUES (?, ?, ?, ?)`,
		sessionID, userID, time.Now().UTC().Format("2006-01-02 15:04:05"), expires.Format("2006-01-02 15:04:05"))
	if err != nil {
		RenderError(w, r, db, http.StatusInternalServerError, "Session creation failed", "/login")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		MaxAge:   86400,
	})

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func fetchGithubEmail(token string) string {
	req, _ := http.NewRequest("GET", "https://api.github.com/user/emails", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "hidden-email@github.com"
	}
	defer resp.Body.Close()

	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	json.NewDecoder(resp.Body).Decode(&emails)

	for _, e := range emails {
		if e.Primary && e.Verified {
			return e.Email
		}
	}
	return "hidden-email@github.com"
}
