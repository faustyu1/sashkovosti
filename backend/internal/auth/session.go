// Package auth выдаёт и проверяет сессии читателей.
//
// В базе лежит только SHA-256 от токена: утечка дампа не даёт войти
// ни под кем. Сам токен живёт в HttpOnly-cookie и до JavaScript не доходит.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"time"
)

const (
	CookieName = "sashkovosti_session"
	tokenBytes = 32
)

// NewToken возвращает токен для cookie и его хеш для базы.
func NewToken() (token string, hash []byte, err error) {
	raw := make([]byte, tokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, HashToken(token), nil
}

func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// TokenFromRequest достаёт токен из cookie. Пусто — читатель не представился.
func TokenFromRequest(r *http.Request) string {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

// SetCookie кладёт сессию в браузер.
//
// SameSite=Lax обязателен: вход через Telegram приходит переходом с
// telegram.org, и при Strict cookie не доехала бы. При этом Lax не даёт
// отправлять её с чужих форм, а значит POST-запросы остаются защищёнными.
func SetCookie(w http.ResponseWriter, token string, ttl time.Duration, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(ttl.Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func ClearCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}
