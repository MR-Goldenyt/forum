package handlers

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func CachedImageHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	file := r.URL.Query().Get("file")
	if file == "" {
		RenderError(w, r, db, http.StatusNotFound, "", "")
		return
	}

	cacheDir := "./image_cache"
	os.MkdirAll(cacheDir, 0755)
	localPath := filepath.Join(cacheDir, filepath.Base(file)) // safe filename

	defer w.Header().Set("Cache-Control", "public, max-age=604800")
	defer http.ServeFile(w, r, localPath)

	// Serve from cache if exists
	if _, err := os.Stat(localPath); err == nil {
		return
	}

	// Detect full URL if file is a complete URL
	var imageURL string
	if strings.HasPrefix(file, "http") {
		imageURL = file
	} else {
		imageURL = "https://0x0.st/" + file
	}

	// Download and cache
	resp, err := http.Get(imageURL)
	if err != nil || resp.StatusCode != 200 {
		// Fallback: serve a static placeholder if image is missing
		localPath = "./frontend/static/images/No-Image-Placeholder.png"
		return
	}
	defer resp.Body.Close()

	out, err := os.Create(localPath)
	if err != nil {
		http.Error(w, "Failed to save image", http.StatusInternalServerError)
		return
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		http.Error(w, "Failed to save image", http.StatusInternalServerError)
		return
	}
}

func StaticFileHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// Get the "file" parameter
	file := r.URL.Query().Get("file")
	if file == "" {
		RenderError(w, r, db, http.StatusNotFound, "", "")
		return
	}

	// Sanitize the filename (prevent directory traversal)
	safeFile := filepath.Base(file)
	var chicken string
	switch safeFile {
	case "forum.css":
		chicken = "css/forum.css"
	case "favicon.ico":
		chicken = "images/favicon.ico"
	}
	// Define the static directory
	staticDir := "./frontend/static/"

	// Full path to the file
	filePath := filepath.Join(staticDir, chicken)

	// Check if the file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		http.Error(w, fmt.Sprintf("500 - Critical file missing: %v", safeFile), http.StatusInternalServerError)
		return
	}

	// Set proper content type
	ext := filepath.Ext(filePath)
	switch ext {
	case ".css":
		w.Header().Set("Content-Type", "text/css")
	case ".ico":
		w.Header().Set("Content-Type", "image/x-icon")
	}

	// Set caching headers (1 week)
	w.Header().Set("Cache-Control", "public, max-age=604800")

	// Serve the file
	http.ServeFile(w, r, filePath)
}
