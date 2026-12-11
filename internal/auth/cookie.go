package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
)

type Cookies struct {
	key [32]byte
}

func New() (*Cookies, error) {
	c := &Cookies{}
	_, err := rand.Read(c.key[:])
	return c, err
}

func (c *Cookies) signature(id string) []byte {
	mac := hmac.New(sha256.New, c.key[:])
	mac.Write([]byte(id))
	return mac.Sum(nil)
}

var ErrFormat = errors.New("invalid user cookie format")

func (c *Cookies) User(w http.ResponseWriter, r *http.Request, rejectMalformed bool) (string, error) {
	cookie, err := r.Cookie("user_id")
	if err != nil && !errors.Is(err, http.ErrNoCookie) {
		return "", err
	}
	if err == nil {
		id, sig, found := strings.Cut(cookie.Value, ":")
		signature, decodeErr := hex.DecodeString(sig)
		validFormat := found && id != "" && len(signature) == sha256.Size && decodeErr == nil
		if !validFormat && rejectMalformed {
			return "", ErrFormat
		}
		if validFormat && hmac.Equal(signature, c.signature(id)) {
			return id, nil
		}
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(raw[:])
	http.SetCookie(w, &http.Cookie{Name: "user_id", Value: id + ":" + hex.EncodeToString(c.signature(id)), Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
	return id, nil
}
