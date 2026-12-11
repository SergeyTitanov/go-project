package app

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"shortener/internal/auth"
	"shortener/internal/storage"
)

type server struct {
	base    string
	store   *storage.Memory
	cookies *auth.Cookies
}

func New(base string) (http.Handler, error) {
	cookies, err := auth.New()
	if err != nil {
		return nil, err
	}
	s := server{strings.TrimRight(base, "/"), storage.New(), cookies}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/shorten", s.withUser(s.shorten))
	mux.HandleFunc("GET /api/user/urls", s.withUser(s.list))
	mux.HandleFunc("GET /{id}", s.redirect)
	return mux, nil
}

func (s *server) withUser(next func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := s.cookies.User(w, r, r.Method == http.MethodGet || r.Method == http.MethodHead)
		if errors.Is(err, auth.ErrFormat) {
			http.Error(w, "invalid cookie", http.StatusUnauthorized)
			return
		}
		if err != nil {
			http.Error(w, "cannot identify user", http.StatusInternalServerError)
			return
		}
		next(w, r, user)
	}
}

func (s *server) shorten(w http.ResponseWriter, r *http.Request, user string) {
	var input struct {
		URL string `json:"url"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	if err := d.Decode(&input); err != nil || d.Decode(new(any)) != io.EOF {
		http.Error(w, "expected one JSON object", http.StatusBadRequest)
		return
	}
	u, err := url.ParseRequestURI(input.URL)
	if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
		http.Error(w, "expected an absolute HTTP or HTTPS URL", http.StatusBadRequest)
		return
	}
	id := s.store.Add(user, input.URL)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"result": s.base + "/" + id})
}

func (s *server) redirect(w http.ResponseWriter, r *http.Request) {
	link, ok := s.store.Get(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, link, http.StatusTemporaryRedirect)
}

func (s *server) list(w http.ResponseWriter, r *http.Request, user string) {
	links := s.store.List(user)
	if len(links) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	type userURL struct {
		Short    string `json:"short_url"`
		Original string `json:"original_url"`
	}
	result := make([]userURL, 0, len(links))
	for _, link := range links {
		result = append(result, userURL{s.base + "/" + link.ID, link.Original})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
