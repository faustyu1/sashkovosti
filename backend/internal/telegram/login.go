// Package telegram проверяет подпись Telegram Login Widget.
//
// Виджет присылает данные пользователя и hash. Подпись считается так:
// ключ — SHA-256 от токена бота, сообщение — пары «ключ=значение», кроме
// самого hash, отсортированные по ключу и склеенные переводом строки.
// Описание: https://core.telegram.org/widgets/login#checking-authorization
package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	ErrNoHash     = errors.New("в ответе Telegram нет подписи")
	ErrBadHash    = errors.New("подпись Telegram не сходится")
	ErrNoAuthDate = errors.New("в ответе Telegram нет времени входа")
	ErrStale      = errors.New("вход Telegram просрочен")
	ErrNoID       = errors.New("в ответе Telegram нет идентификатора")
	ErrNotEnabled = errors.New("вход через Telegram не настроен")
)

// MaxAge — сколько ответ Telegram считается свежим. Столько же рекомендует
// сам Telegram: старше суток принимать нельзя, иначе перехваченную ссылку
// можно будет предъявить когда угодно.
const MaxAge = 24 * time.Hour

// User — то, что Telegram сообщает о вошедшем.
type User struct {
	ID        int64
	Username  string
	FirstName string
	LastName  string
	PhotoURL  string
	AuthDate  time.Time
}

// DisplayName — как звать человека в интерфейсе. Фамилия может отсутствовать,
// имя есть всегда; если нет и его — остаётся логин.
func (u User) DisplayName() string {
	name := strings.TrimSpace(u.FirstName + " " + u.LastName)
	if name != "" {
		return name
	}
	if u.Username != "" {
		return u.Username
	}
	return "Читатель " + strconv.FormatInt(u.ID, 10)
}

// Verify проверяет подпись и свежесть ответа Telegram.
// botToken пустой — вход не настроен, и это не молчаливый пропуск.
func Verify(values url.Values, botToken string, now time.Time) (User, error) {
	if botToken == "" {
		return User{}, ErrNotEnabled
	}

	given := values.Get("hash")
	if given == "" {
		return User{}, ErrNoHash
	}

	// Telegram подписывает ровно эти поля. Всё остальное в запросе —
	// например, next для возврата на статью — добавляет сам сайт, и в
	// подпись оно не входит: включать его значит считать подпись неверной.
	signedFields := []string{"auth_date", "first_name", "id", "last_name", "photo_url", "username"}
	pairs := make([]string, 0, len(signedFields))
	for _, key := range signedFields {
		if vals, ok := values[key]; ok && len(vals) > 0 {
			pairs = append(pairs, key+"="+vals[0])
		}
	}
	sort.Strings(pairs)

	secret := sha256.Sum256([]byte(botToken))
	mac := hmac.New(sha256.New, secret[:])
	mac.Write([]byte(strings.Join(pairs, "\n")))
	want := mac.Sum(nil)

	gotBytes, err := hex.DecodeString(given)
	if err != nil {
		return User{}, ErrBadHash
	}
	// Сравнение за постоянное время: иначе подпись можно подобрать по таймингу.
	if !hmac.Equal(gotBytes, want) {
		return User{}, ErrBadHash
	}

	rawDate := values.Get("auth_date")
	if rawDate == "" {
		return User{}, ErrNoAuthDate
	}
	seconds, err := strconv.ParseInt(rawDate, 10, 64)
	if err != nil {
		return User{}, ErrNoAuthDate
	}
	authDate := time.Unix(seconds, 0)
	if now.Sub(authDate) > MaxAge || authDate.After(now.Add(time.Minute)) {
		return User{}, ErrStale
	}

	id, err := strconv.ParseInt(values.Get("id"), 10, 64)
	if err != nil || id == 0 {
		return User{}, fmt.Errorf("%w: %q", ErrNoID, values.Get("id"))
	}

	return User{
		ID:        id,
		Username:  values.Get("username"),
		FirstName: values.Get("first_name"),
		LastName:  values.Get("last_name"),
		PhotoURL:  values.Get("photo_url"),
		AuthDate:  authDate,
	}, nil
}
