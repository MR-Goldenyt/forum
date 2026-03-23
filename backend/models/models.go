package models

import (
	"html/template"
	"os"
)

var (
	GoogleClientID     = os.Getenv("GOOGLE_CLIENT_ID")
	GoogleClientSecret = os.Getenv("GOOGLE_CLIENT_SECRET")
	GoogleRedirectURL  = "http://localhost:8080/auth/google/callback"
	GoogleAuthURL      = "https://accounts.google.com/o/oauth2/v2/auth"
	GoogleTokenURL     = "https://oauth2.googleapis.com/token"
	GoogleUserInfoURL  = "https://www.googleapis.com/oauth2/v2/userinfo"

	GithubClientID     = os.Getenv("GITHUB_CLIENT_ID")
	GithubClientSecret = os.Getenv("GITHUB_CLIENT_SECRET")
	GithubRedirectURL  = "http://localhost:8080/auth/github/callback"
)

var Tmp1 = template.Must(template.ParseGlob("frontend/templates/*.html"))

// HomePageData holds all the data passed to home.html
type HomePageData struct {
	User                *UserData
	Categories          []Category
	SelectedCategories  []string
	SelectedCategoryMap map[string]bool
	Scope               string
	Posts               []PostData
	Comments            []ExtraPostData
	HasMore             bool
	HasComment          bool
	Offset              int
	NextPostID          int
	Flash               string
	Year                int
	CurrentURL          string
}

// AuthViewData ensures header/footer and templates have the fields they expect.
type AuthViewData struct {
	User     *UserData
	Year     int
	Error    string
	Name     string
	Username string
	Email    string
	Password string
	Gender   string
	Birthday string
}

// UserData minimal info for validation
type UserData struct {
	ID        int
	Username  string
	Name      string
	Email     string
	Birthday  string
	Bio       string
	AvatarURL string
}

// GoogleUser represents the data returned by Google OAuth
type GoogleUser struct {
	Name      string `json:"name"`
	Email     string `json:"email"`
	GivenName string `json:"given_name"`
	Gender    string `json:"gender"`
	Birthdate string `json:"birthday"`
	Picture   string `json:"picture"`
}

// Category represents a forum category
type Category struct {
	ID   int
	Name string
}

// Create post data
type CreatePostData struct {
	User       *UserData
	Categories []Category
	Year       int
	Error      string
	Title      string
	Content    string
}

// PostData represents a post for both the home and post page
type PostData struct {
	ID            int
	Title         string
	Content       string
	ImageURL      string
	Author        string
	CreatedAt     string
	Excerpt       string
	Categories    []string
	Likes         int
	Dislikes      int
	CommentsCount int
	UserVote      int
}

// CommentData represents a comment for the post page
type CommentData struct {
	ID        int
	Author    string
	Content   string
	CreatedAt string
	Likes     int
	Dislikes  int
	UserVote  int
}

type ExtraPostData struct {
	ID       int
	Comments []CommentData
}

// ErrorData used in error.html
type ErrorData struct {
	Status      int
	StatusText  string
	Message     template.HTML
	PreviousURL string
	RetryURL    string
	User        *UserData
	Year        int
}
type Profile struct {
	User         *UserData
	PostDatas    []PostData
	CommentDatas []CommentData
	Year         int
}
type EditProfileData struct {
	Error string
	Flash string
	User  *UserData
	Year  int
}
type InboxData struct {
	User               *UserData
	NotificationData   []NotificationData
	HasMore            bool
	Offset             int
	Flash              string
	Year               int
	PreviousURL        string
	CurrentURL         string
	NextNotificationID int
}

type NotificationData struct {
	ID        int
	Sender    string
	Title     string
	Message   string
	PostLink  string
	Suffix    string
	CreatedAt string
}
