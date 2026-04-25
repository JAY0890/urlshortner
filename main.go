package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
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

// corsMiddleware adds CORS headers and handles preflight requests.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// getBaseURL reads BASE_URL from the environment, or defaults to localhost.
func getBaseURL() string {
	base := os.Getenv("BASE_URL")
	if base == "" {
		base = "http://localhost:3000"
	}
	return strings.TrimRight(base, "/")
}

// --- main ---

func main() {
	baseURL := getBaseURL()
	umap := storage.NewUrls()

	mux := http.NewServeMux()

	// Serve frontend static files
	frontend := http.FileServer(http.Dir("./frontend"))
	mux.Handle("GET /", frontend)

	// POST /shorten — create a short URL
	mux.HandleFunc("POST /shorten", func(w http.ResponseWriter, r *http.Request) {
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
				ShortURL:    baseURL + "/redir/" + code,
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
			ShortURL:    baseURL + "/redir/" + code,
			OriginalURL: req.URL,
		})
	})

	// GET /redir/{code} — redirect to original URL
	mux.HandleFunc("GET /redir/{code}", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")

		originalURL, ok := umap.Get(code)
		if !ok {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "short code not found"})
			return
		}

		http.Redirect(w, r, originalURL, http.StatusFound) // 302
	})

	// GET /stats/{code} — get click stats for a short URL
	mux.HandleFunc("GET /stats/{code}", func(w http.ResponseWriter, r *http.Request) {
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
	mux.HandleFunc("DELETE /redir/{code}", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")

		if !umap.Delete(code) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "short code not found"})
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
	})

	// Wrap the mux with CORS middleware
	handler := corsMiddleware(mux)

	log.Println("🚀 URL Shortener running on http://localhost:3000")
	log.Println("📂 Frontend served at  http://localhost:3000/")
	log.Fatal(http.ListenAndServe(":3000", handler))
}
