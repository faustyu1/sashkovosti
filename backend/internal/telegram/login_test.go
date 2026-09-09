package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

const botToken = "123456:test-token"

// sign повторяет то, что делает Telegram: подписывает данные ключом,
// производным от токена бота.
func sign(values url.Values, token string) url.Values {
	pairs := make([]string, 0, len(values))
	for key, vals := range values {
		if key == "hash" {
			continue
		}
		pairs = append(pairs, key+"="+vals[0])
	}
	sort.Strings(pairs)

	secret := sha256.Sum256([]byte(token))
	mac := hmac.New(sha256.New, secret[:])
	mac.Write([]byte(strings.Join(pairs, "\n")))

	signed := url.Values{}
	for k, v := range values {
		signed.Set(k, v[0])
	}
	signed.Set("hash", hex.EncodeToString(mac.Sum(nil)))
	return signed
}

func fresh(now time.Time) url.Values {
	return url.Values{
		"id":         {"778899"},
		"first_name": {"Оля"},
		"last_name":  {"Терентьева"},
		"username":   {"terentieva"},
		"auth_date":  {strconv.FormatInt(now.Unix(), 10)},
	}
}

func TestVerifyAcceptsGenuineSignature(t *testing.T) {
	now := time.Now()

	user, err := Verify(sign(fresh(now), botToken), botToken, now)
	if err != nil {
		t.Fatalf("подпись отвергнута: %v", err)
	}
	if user.ID != 778899 {
		t.Errorf("id: got %d, want 778899", user.ID)
	}
	if got := user.DisplayName(); got != "Оля Терентьева" {
		t.Errorf("имя: got %q", got)
	}
}

// next и другие параметры добавляет сам сайт, а не Telegram: виджет их не
// подписывает, и в расчёт подписи они не должны попадать.
func TestVerifyIgnoresSiteParams(t *testing.T) {
	now := time.Now()
	values := sign(fresh(now), botToken)
	values.Set("next", "/material/1#obsuzhdenie")

	user, err := Verify(values, botToken, now)
	if err != nil {
		t.Fatalf("подпись с параметром next отвергнута: %v", err)
	}
	if user.ID != 778899 {
		t.Errorf("id: got %d, want 778899", user.ID)
	}
}

func TestVerifyRejectsTamperedField(t *testing.T) {
	now := time.Now()
	values := sign(fresh(now), botToken)

	// Подменяем id, оставляя чужую подпись, — так выглядит попытка
	// войти за другого человека.
	values.Set("id", "1")

	if _, err := Verify(values, botToken, now); !errors.Is(err, ErrBadHash) {
		t.Fatalf("подделка принята: err = %v", err)
	}
}

func TestVerifyRejectsForeignToken(t *testing.T) {
	now := time.Now()
	values := sign(fresh(now), "чужой-токен")

	if _, err := Verify(values, botToken, now); !errors.Is(err, ErrBadHash) {
		t.Fatalf("подпись чужим ботом принята: err = %v", err)
	}
}

func TestVerifyRejectsStaleLogin(t *testing.T) {
	now := time.Now()
	values := sign(fresh(now.Add(-25*time.Hour)), botToken)

	if _, err := Verify(values, botToken, now); !errors.Is(err, ErrStale) {
		t.Fatalf("просроченный вход принят: err = %v", err)
	}
}

// Время из будущего — признак подкрученных часов или подделки.
func TestVerifyRejectsFutureLogin(t *testing.T) {
	now := time.Now()
	values := sign(fresh(now.Add(time.Hour)), botToken)

	if _, err := Verify(values, botToken, now); !errors.Is(err, ErrStale) {
		t.Fatalf("вход из будущего принят: err = %v", err)
	}
}

func TestVerifyRefusesWithoutBotToken(t *testing.T) {
	now := time.Now()

	if _, err := Verify(sign(fresh(now), botToken), "", now); !errors.Is(err, ErrNotEnabled) {
		t.Fatalf("без токена бота вход разрешён: err = %v", err)
	}
}

func TestVerifyRequiresHash(t *testing.T) {
	now := time.Now()

	if _, err := Verify(fresh(now), botToken, now); !errors.Is(err, ErrNoHash) {
		t.Fatalf("данные без подписи приняты: err = %v", err)
	}
}

func TestDisplayNameFallsBackToUsername(t *testing.T) {
	u := User{ID: 5, Username: "guryev"}
	if got := u.DisplayName(); got != "guryev" {
		t.Errorf("got %q, want guryev", got)
	}

	anonymous := User{ID: 5}
	if got := anonymous.DisplayName(); got != "Читатель 5" {
		t.Errorf("got %q, want «Читатель 5»", got)
	}
}
