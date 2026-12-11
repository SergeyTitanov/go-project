package app_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"shortener/internal/app"
)

const base = "http://localhost:8080"

func newService(t *testing.T) http.Handler {
	t.Helper()
	h, err := app.New(base)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func request(h http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func userCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == "user_id" && c.Value != "" {
			return c
		}
	}
	t.Fatal("expected user_id cookie")
	return nil
}

func shorten(t *testing.T, h http.Handler, original string, c *http.Cookie) (string, *httptest.ResponseRecorder) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"url": original})
	if err != nil {
		t.Fatal(err)
	}
	w := request(h, "POST", "/api/shorten", string(body), c)
	var result struct{ Result string }
	if w.Code != http.StatusCreated || json.Unmarshal(w.Body.Bytes(), &result) != nil || !strings.HasPrefix(result.Result, base+"/") || result.Result == base+"/" {
		t.Fatalf("shorten: %d %s", w.Code, w.Body)
	}
	return result.Result, w
}

func TestLinks(t *testing.T) {
	h := newService(t)
	original := "https://example.com/a?q=1#section"
	first, w := shorten(t, h, original, nil)
	alice := userCookie(t, w)
	second, _ := shorten(t, h, "https://example.com/b", alice)
	other, _ := shorten(t, h, "https://example.com/private", nil)
	if first == second || first == other || second == other {
		t.Fatal("duplicate short URL")
	}
	w = request(h, "GET", strings.TrimPrefix(first, base), "", nil)
	if w.Code != 307 || w.Header().Get("Location") != original {
		t.Fatalf("redirect: %d %v", w.Code, w.Header())
	}
	w = request(h, "GET", "/unknown", "", nil)
	if w.Code != 404 {
		t.Fatalf("unknown link: %d", w.Code)
	}
	w = request(h, "GET", "/api/user/urls", "", alice)
	var links []map[string]string
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &links) != nil || len(links) != 2 {
		t.Fatalf("list: %d %s", w.Code, w.Body)
	}
	if links[0]["short_url"] != first || links[0]["original_url"] != original || links[1]["short_url"] != second || links[1]["original_url"] != "https://example.com/b" {
		t.Fatalf("unexpected list: %v", links)
	}
}

func TestUserCookies(t *testing.T) {
	h := newService(t)
	w := request(h, "GET", "/api/user/urls", "", nil)
	if w.Code != 204 || w.Body.Len() != 0 {
		t.Fatalf("new user: %d %s", w.Code, w.Body)
	}
	alice := userCookie(t, w)
	shorten(t, h, "https://example.com", alice)
	id, sig, ok := strings.Cut(alice.Value, ":")
	if !ok || len(sig) != 64 {
		t.Fatal("expected ID and SHA-256 signature")
	}
	altered := &http.Cookie{Name: "user_id", Value: "another-" + id + ":" + sig}
	for _, value := range []string{"", "no-separator", ":" + sig, "abc:"} {
		c := &http.Cookie{Name: "user_id", Value: value}
		if w := request(h, "GET", "/api/user/urls", "", c); w.Code != 401 {
			t.Errorf("malformed cookie: got %d", w.Code)
		}
		_, w := shorten(t, h, "https://example.com/new", c)
		userCookie(t, w)
	}
	w = request(h, "GET", "/api/user/urls", "", altered)
	if w.Code != 204 || w.Body.Len() != 0 {
		t.Fatalf("altered cookie: %d %s", w.Code, w.Body)
	}
	replacement := userCookie(t, w)
	if replacement.Value == alice.Value || replacement.Value == altered.Value {
		t.Fatal("expected a fresh identity")
	}
	_, w = shorten(t, h, "https://example.com/another", altered)
	userCookie(t, w)
}

func TestInvalidInput(t *testing.T) {
	h := newService(t)
	for _, body := range []string{"", "{", "{}", `{"url":"relative"}`, `{"url":"ftp://example.com"}`, `{"url":"https://example.com"} {}`} {
		if w := request(h, "POST", "/api/shorten", body, nil); w.Code != 400 {
			t.Errorf("%q: got %d", body, w.Code)
		}
	}
}
