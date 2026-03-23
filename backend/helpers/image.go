package helpers

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

func UploadTo0x0(file io.Reader, filename string) (string, error) {
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return "", err
	}

	_, err = io.Copy(part, file)
	if err != nil {
		return "", err
	}

	writer.Close()

	req, err := http.NewRequest("POST", "https://0x0.st", &buf)
	if err != nil {
		return "", err
	}

	req.Header = http.Header{
		"Content-Type": {writer.FormDataContentType()},
		"User-Agent":   {"curl/7.74.0"},
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	respBytes, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}

	// 0x0.st returns the URL in plain text
	url := strings.TrimSpace(string(respBytes))
	return url, nil
}

func CachedImageURL(fullURL string) string {
	if fullURL == "" {
		return ""
	}
	if strings.Contains(fullURL, "/images?file=") {
		return fullURL
	}
	parts := strings.Split(fullURL, "/")
	filename := parts[len(parts)-1]
	return "/images?file=" + filename
}
