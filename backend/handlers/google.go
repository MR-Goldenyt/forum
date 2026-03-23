package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"forum/backend/helpers"
	"forum/backend/models"

	"github.com/google/uuid"
)

func HandleGoogleLogin(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	u := fmt.Sprintf("%s?client_id=%s&redirect_uri=%s&response_type=code&scope=%s&prompt=select_account",
		models.GoogleAuthURL, models.GoogleClientID, models.GoogleRedirectURL,
		url.QueryEscape("https://www.googleapis.com/auth/userinfo.profile https://www.googleapis.com/auth/userinfo.email"))

	http.Redirect(w, r, u, http.StatusTemporaryRedirect)
}

func HandleGoogleCallback(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	code := r.URL.Query().Get("code")
	if code == "" {
		RenderError(w, r, db, http.StatusBadRequest, "Authorization code missing", "/login")
		return
	}

	// Request the Access Token
	values := url.Values{
		"client_id":     {models.GoogleClientID},
		"client_secret": {models.GoogleClientSecret},
		"code":          {code},
		"grant_type":    {"authorization_code"},
		"redirect_uri":  {models.GoogleRedirectURL},
	}

	resp, err := http.PostForm(models.GoogleTokenURL, values)
	if err != nil {
		RenderError(w, r, db, http.StatusInternalServerError, "Token exchange failed", "/login")
		return
	}
	defer resp.Body.Close()

	var tokenData struct {
		AccessToken string `json:"access_token"`
	}
	json.NewDecoder(resp.Body).Decode(&tokenData)

	// Fetch User Info from Google
	reqURL := models.GoogleUserInfoURL + "?access_token=" + tokenData.AccessToken
	infoResp, err := http.Get(reqURL)
	if err != nil {
		RenderError(w, r, db, http.StatusInternalServerError, "Failed to fetch user info", "/login")
		return
	}
	defer infoResp.Body.Close()

	var gUser models.GoogleUser
	json.NewDecoder(infoResp.Body).Decode(&gUser)

	pfp := gUser.Picture
	if strings.Contains(pfp, "=s96") {
		pfp = strings.Replace(pfp, "=s96", "=s500", 1)
	} else if !strings.Contains(pfp, "=s") {
		pfp += "=s500"
	}

	imgResp, err := http.Get(pfp)
	if err == nil && imgResp.StatusCode == http.StatusOK {
		defer imgResp.Body.Close()

		filename := strings.Split(gUser.Email, "@")[0] + "_avatar.png"

		newPfp, uploadErr := helpers.UploadTo0x0(imgResp.Body, filename)
		if uploadErr == nil {
			pfp = newPfp
		} else {
			log.Printf("Failed to upload to 0x0: %v", uploadErr)
		}
	} else if err != nil {
		log.Printf("Failed to fetch image from Google: %v", err)
	}

	// --- FOOLPROOF BIRTHDAY LOGIC ---
	userBirthday := gUser.Birthdate
	if userBirthday == "" {
		userBirthday = "2000-01-01"
	}

	// Database Logic: Sign In or Sign Up
	var userID int
	err = db.QueryRow(`SELECT id FROM users WHERE LOWER(email) = LOWER(?)`, gUser.Email).Scan(&userID)

	if err == sql.ErrNoRows {
		// --- AUTOMATIC SIGN UP ---
		baseUsername := gUser.GivenName
		if baseUsername == "" {
			baseUsername = strings.Split(gUser.Email, "@")[0]
		}

		finalUsername := baseUsername
		var count int
		db.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", finalUsername).Scan(&count)
		if count > 0 {
			finalUsername = baseUsername + "_" + uuid.New().String()[:4]
		}

		gender := gUser.Gender
		if gender == "" {
			gender = "prefer_not_say"
		}

		now := time.Now().Format("2006-01-02 15:04:05")

		res, err := db.Exec(`INSERT INTO users (name, username, email, password, gender, created_at, birthday, avatar_url) 
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			gUser.Name, finalUsername, gUser.Email, "OAUTH_"+uuid.New().String(), gender, now, userBirthday, pfp)
		if err != nil {
			log.Println("Google Sign-up error:", err)
			RenderError(w, r, db, http.StatusInternalServerError, "Error creating your account", "/login")
			return
		}
		newID, _ := res.LastInsertId()
		userID = int(newID)
	} else if err != nil {
		log.Println("Database error:", err)
		RenderError(w, r, db, http.StatusInternalServerError, "Database error", "/login")
		return
	}

	// Create Session
	db.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)

	sessionID := uuid.New().String()
	timeNow := time.Now().UTC()
	expires := timeNow.Add(1 * time.Hour)

	_, err = db.Exec(`INSERT INTO sessions (id, user_id, started_at, expires_at) VALUES (?, ?, ?, ?)`,
		sessionID, userID, timeNow.Format("2006-01-02 15:04:05"), expires.Format("2006-01-02 15:04:05"))
	if err != nil {
		log.Println("Session creation error:", err)
		RenderError(w, r, db, http.StatusInternalServerError, "Session creation failed", "/login")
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
}
