package helpers

import (
	"database/sql"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"
)

func ValidateEmail(email string) bool {
	email = strings.TrimSpace(email)
	if email == "" || len(email) < 3 || len(email) > 254 {
		return false
	}

	at := strings.Index(email, "@")
	if at <= 0 || at >= len(email)-1 || strings.Count(email, "@") != 1 {
		return false
	}

	local := email[:at]
	domain := email[at+1:]

	// --- Validate local part ---
	for i, c := range local {
		if c < 32 || c > 126 { // non-printable
			return false
		}
		if i == 0 || i == len(local)-1 {
			if c == '.' { // cannot start or end with dot
				return false
			}
		}
		if !(c >= 'a' && c <= 'z' ||
			c >= 'A' && c <= 'Z' ||
			c >= '0' && c <= '9' ||
			c == '.' || c == '-' || c == '_' || c == '+') {
			return false
		}
	}

	// --- Validate domain part ---
	if strings.HasPrefix(domain, "-") || strings.HasSuffix(domain, "-") {
		return false
	}
	dot := strings.LastIndex(domain, ".")
	if dot <= 0 || dot >= len(domain)-1 {
		return false // must have at least one dot not at start/end
	}

	for i, c := range domain {
		if c < 32 || c > 126 {
			return false
		}
		if !(c >= 'a' && c <= 'z' ||
			c >= 'A' && c <= 'Z' ||
			c >= '0' && c <= '9' ||
			c == '-' || c == '.') {
			return false
		}
		// two dots in a row are invalid
		if i > 0 && c == '.' && domain[i-1] == '.' {
			return false
		}
	}

	// TLD check (last part after final dot)
	tld := domain[dot+1:]
	if len(tld) < 2 {
		return false
	}

	return true
}

func ValidatePassword(password string) bool {
	if len(password) < 8 || len(password) > 64 {
		return false
	}

	var hasUpper, hasLower, hasNumber, hasSpecial bool
	specialChars := "!@#$%^&*()-_=+[]{}|;:,.<>?/`~"

	for _, c := range password {
		if c < 32 || c > 126 { // non-printable ASCII
			return false
		}

		switch {
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= '0' && c <= '9':
			hasNumber = true
		case strings.ContainsRune(specialChars, c):
			hasSpecial = true
		}

	}
	return hasUpper && hasLower && hasNumber && hasSpecial
}

func SubstringFromFirstNumber(s string) string {
	for i, c := range s {
		if unicode.IsDigit(c) {
			return s[i:] // return substring from first digit to end
		}
	}
	return "" // no number found
}

func ValidateBirthday(birthday string) bool {
	// Parse browser input format
	layout := "2006-01-02" // yyyy-mm-dd
	birthTime, err := time.Parse(layout, birthday)
	if err != nil {
		return false
	}

	now := time.Now()
	age := now.Year() - birthTime.Year()
	if now.YearDay() < birthTime.YearDay() {
		age--
	}
	return age >= 13 && age <= 100
}

func ValidateUserName(username string) bool {
	if len(username) < 2 || len(username) > 20 {
		return false
	}
	for _, c := range username {
		if !(c >= 'a' && c <= 'z' ||
			c >= 'A' && c <= 'Z' ||
			c >= '0' && c <= '9' ||
			c == '.' || c == '-' || c == '_' || c == '$' || c == '#') {
			return false
		}
	}
	return true
}

func ValidateFullName(name string) bool {
	// Must be between 2 and 50 characters
	if len(name) < 2 || len(name) > 30 {
		return false
	}

	for _, c := range name {
		if !(c >= 'a' && c <= 'z' ||
			c >= 'A' && c <= 'Z' ||
			c == ' ') {
			return false
		}
	}

	return true
}

func SanitizeFullName(name string) string {
	// 1. Filter: Keep only letters and spaces
	var result []rune
	for _, c := range name {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == ' ' {
			result = append(result, c)
		}
	}

	// Convert to string and trim outside spaces
	final := strings.TrimSpace(string(result))

	// 2. Handle "Too Long": Truncate to 30
	if len(final) > 30 {
		final = final[:30]
	}

	// 3. Handle "Too Short": If < 2, add random characters
	if len(final) < 2 {
		const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
		for len(final) < 2 {
			randomIndex := rand.Intn(len(charset))
			final += string(charset[randomIndex])
		}
	}

	return final
}

func EnforceSession(w http.ResponseWriter, r *http.Request, db *sql.DB, userID int) bool {
	var expiresAt time.Time
	cookie, err := r.Cookie("session_token")
	if err != nil || cookie.Value == "" {
		return false // no cookie, not valid
	}

	err = db.QueryRow(`SELECT expires_at FROM sessions WHERE id = ?`, cookie.Value).Scan(&expiresAt)
	if err != nil {
		return false // not found in DB
	}

	now := time.Now().UTC()
	if now.After(expiresAt) {
		return false // session exists but expired
	}

	return true // valid session
}

func EnsureCSS(w http.ResponseWriter) bool {
	// ensure css file is present
	if _, err := os.Stat("./frontend/static/css/forum.css"); err != nil {
		http.Error(w, "500 - Critical CSS file missing: forum.css", http.StatusInternalServerError)
		return false
	}

	return true
}
