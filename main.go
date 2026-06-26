// url-shortener: Yerel olarak çalışan, bellek içi (in-memory) basit bir
// URL kısaltma servisi. Geliştirme/test ortamlarında, ya da küçük
// dahili ekipler için kendi URL kısaltıcınızı çalıştırmak için.
//
// Kullanım:
//
//	url-shortener                          # Port 8080'de başlat
//	url-shortener --port 3000
//
// API kullanımı:
//
//	curl -X POST http://localhost:8080/api/shorten -d '{"url":"https://example.com/cok/uzun/bir/yol"}'
//	curl http://localhost:8080/abc123 -> orijinal URL'e yönlendirir (302)
//	curl http://localhost:8080/api/stats/abc123 -> tıklama istatistikleri
package main

import (
	"crypto/rand"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"sync"
	"time"
)

const shortCodeChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
const shortCodeLength = 6

type urlEntry struct {
	OriginalURL string    `json:"original_url"`
	ShortCode   string    `json:"short_code"`
	CreatedAt   time.Time `json:"created_at"`
	Clicks      int       `json:"clicks"`
}

type store struct {
	mu      sync.RWMutex
	entries map[string]*urlEntry
}

func newStore() *store {
	return &store{entries: make(map[string]*urlEntry)}
}

func (s *store) generateShortCode() (string, error) {
	for attempt := 0; attempt < 10; attempt++ {
		code, err := randomCode(shortCodeLength)
		if err != nil {
			return "", err
		}
		s.mu.RLock()
		_, exists := s.entries[code]
		s.mu.RUnlock()
		if !exists {
			return code, nil
		}
	}
	return "", fmt.Errorf("benzersiz kod üretilemedi (çok fazla deneme)")
}

func randomCode(length int) (string, error) {
	result := make([]byte, length)
	max := big.NewInt(int64(len(shortCodeChars)))

	for i := range result {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		result[i] = shortCodeChars[n.Int64()]
	}
	return string(result), nil
}

func (s *store) create(originalURL string) (*urlEntry, error) {
	code, err := s.generateShortCode()
	if err != nil {
		return nil, err
	}

	entry := &urlEntry{
		OriginalURL: originalURL,
		ShortCode:   code,
		CreatedAt:   time.Now(),
		Clicks:      0,
	}

	s.mu.Lock()
	s.entries[code] = entry
	s.mu.Unlock()

	return entry, nil
}

func (s *store) get(code string) (*urlEntry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.entries[code]
	return entry, ok
}

func (s *store) recordClick(code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry, ok := s.entries[code]; ok {
		entry.Clicks++
	}
}

func (s *store) all() []*urlEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*urlEntry, 0, len(s.entries))
	for _, e := range s.entries {
		result = append(result, e)
	}
	return result
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	ShortCode string `json:"short_code"`
	ShortURL  string `json:"short_url"`
	Original  string `json:"original_url"`
}

func isValidURL(rawURL string) bool {
	return len(rawURL) > 0 && (hasPrefix(rawURL, "http://") || hasPrefix(rawURL, "https://"))
}

func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func main() {
	port := flag.Int("port", 8080, "Dinlenecek port")
	flag.Parse()

	s := newStore()
	baseURL := fmt.Sprintf("http://localhost:%d", *port)

	mux := http.NewServeMux()

	mux.HandleFunc("/api/shorten", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"error":"sadece POST desteklenir"}`, http.StatusMethodNotAllowed)
			return
		}

		var req shortenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"error":"geçersiz JSON govdesi"}`, http.StatusBadRequest)
			return
		}

		if !isValidURL(req.URL) {
			http.Error(w, `{"error":"gecerli bir URL belirtmelisiniz (http:// veya https:// ile baslamali)"}`, http.StatusBadRequest)
			return
		}

		entry, err := s.create(req.URL)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"%s"}`, err.Error()), http.StatusInternalServerError)
			return
		}

		resp := shortenResponse{
			ShortCode: entry.ShortCode,
			ShortURL:  fmt.Sprintf("%s/%s", baseURL, entry.ShortCode),
			Original:  entry.OriginalURL,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
		log.Printf("Kısaltıldı: %s -> %s", req.URL, entry.ShortCode)
	})

	mux.HandleFunc("/api/stats/", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Path[len("/api/stats/"):]
		entry, ok := s.get(code)
		if !ok {
			http.Error(w, `{"error":"kod bulunamadi"}`, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(entry)
	})

	mux.HandleFunc("/api/list", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.all())
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Path[1:]
		if code == "" {
			fmt.Fprintf(w, "URL Shortener çalışıyor. POST /api/shorten ile kısa link oluşturun.")
			return
		}

		entry, ok := s.get(code)
		if !ok {
			http.Error(w, "404: Kısa link bulunamadı", http.StatusNotFound)
			return
		}

		s.recordClick(code)
		http.Redirect(w, r, entry.OriginalURL, http.StatusFound)
	})

	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("🔗 URL Shortener\n")
	fmt.Printf("Adres: %s\n", baseURL)
	fmt.Printf("Kısaltma: curl -X POST %s/api/shorten -d '{\"url\":\"https://example.com\"}'\n\n", baseURL)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Sunucu başlatılamadı: %v", err)
	}
}
