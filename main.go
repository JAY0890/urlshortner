package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"urlshortner/random_generator"
	"urlshortner/storage"
)

// maxCollisionRetries is the number of times we retry generating a random code
// before giving up (extremely unlikely to be hit with 36^6 possibilities).
const maxCollisionRetries = 10

// --- JSON request / response types ---

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortCode   string `json:"short_code"`
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

type StatsResponse struct {
	ShortCode   string `json:"short_code"`
	OriginalURL string `json:"original_url"`
	Clicks      int64  `json:"clicks"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// --- helpers ---

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func isValidURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

// --- main ---

func main() {
	umap := storage.NewUrls()

	// POST /shorten — create a short URL
	http.HandleFunc("POST /shorten", func(w http.ResponseWriter, r *http.Request) {
		var req ShortenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid JSON body"})
			return
		}

		if req.URL == "" {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "\"url\" field is required"})
			return
		}

		if !isValidURL(req.URL) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid URL — must start with http:// or https://"})
			return
		}

		// If this URL has already been shortened, return the existing code.
		if code, exists := umap.ValueExist(req.URL); exists {
			writeJSON(w, http.StatusOK, ShortenResponse{
				ShortCode:   code,
				ShortURL:    "http://localhost:3000/redir/" + code,
				OriginalURL: req.URL,
			})
			return
		}

		// Generate a unique short code (retry on collision).
		var code string
		for i := 0; i < maxCollisionRetries; i++ {
			candidate := randomgenerator.GetRandom()
			if !umap.Exists(candidate) {
				code = candidate
				break
			}
		}
		if code == "" {
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "failed to generate unique code — try again"})
			return
		}

		umap.Add(code, req.URL)

		writeJSON(w, http.StatusCreated, ShortenResponse{
			ShortCode:   code,
			ShortURL:    "http://localhost:3000/redir/" + code,
			OriginalURL: req.URL,
		})
	})

	// GET /redir/{code} — redirect to original URL
	http.HandleFunc("GET /redir/{code}", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")

		originalURL, ok := umap.Get(code)
		if !ok {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "short code not found"})
			return
		}

		http.Redirect(w, r, originalURL, http.StatusFound) // 302
	})

	// GET /stats/{code} — get click stats for a short URL
	http.HandleFunc("GET /stats/{code}", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")

		originalURL, clicks, exists := umap.Stats(code)
		if !exists {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "short code not found"})
			return
		}

		writeJSON(w, http.StatusOK, StatsResponse{
			ShortCode:   code,
			OriginalURL: originalURL,
			Clicks:      clicks,
		})
	})

	// DELETE /redir/{code} — delete a short URL
	http.HandleFunc("DELETE /redir/{code}", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")

		if !umap.Delete(code) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "short code not found"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
	})

	log.Println("🚀 URL Shortener running on http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
