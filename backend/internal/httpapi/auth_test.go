package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/faustyu/news/backend/internal/auth"
	"github.com/faustyu/news/backend/internal/config"
)

// loginAs заводит сессию напрямую в базе. Тесты не должны зависеть от того,
// включён ли вход для разработки: они проверяют право, а не способ входа.
func loginAs(t *testing.T, username string) *http.Cookie {
	t.Helper()

	var userID int64
	err := testPool.QueryRow(context.Background(),
		"select id from users where username = $1", username).Scan(&userID)
	if err != nil {
		t.Fatalf("нет пользователя %q: %v", username, err)
	}

	token, hash, err := auth.NewToken()
	if err != nil {
		t.Fatalf("токен: %v", err)
	}
	_, err = testPool.Exec(context.Background(),
		"insert into sessions (token_hash, user_id, expires_at) values ($1, $2, now() + interval '1 hour')",
		hash, userID)
	if err != nil {
		t.Fatalf("сессия: %v", err)
	}

	return &http.Cookie{Name: auth.CookieName, Value: token}
}

func send(t *testing.T, h http.Handler, req *http.Request, cookie *http.Cookie) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()

	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var body map[string]any
	if rec.Body.Len() > 0 && strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("ответ не разобран: %v (%s)", err, rec.Body.String())
		}
	}
	return rec, body
}

// get2 — тот же get, но от имени вошедшего.
func get2(t *testing.T, h http.Handler, path string, cookie *http.Cookie) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Accept", "application/json")
	return send(t, h, req, cookie)
}

func postJSON(t *testing.T, h http.Handler, path, payload string, cookie *http.Cookie) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	return send(t, h, req, cookie)
}

func postForm(t *testing.T, h http.Handler, path string, form url.Values, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	rec, _ := send(t, h, req, cookie)
	return rec
}

func TestMeIsAnonymousWithoutSession(t *testing.T) {
	h := newTestServer(t)

	rec, body := get(t, h, "/api/v1/me")
	if rec.Code != http.StatusOK {
		t.Fatalf("код: got %d, want 200", rec.Code)
	}
	if body["user"] != nil {
		t.Errorf("без сессии кто-то опознан: %+v", body["user"])
	}
}

func TestMeReturnsSessionOwner(t *testing.T) {
	h := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	_, body := send(t, h, req, loginAs(t, "terentieva"))

	user, ok := body["user"].(map[string]any)
	if !ok {
		t.Fatalf("сессия не опознана: %+v", body)
	}
	if user["name"] != "Оля Терентьева" {
		t.Errorf("имя: got %v", user["name"])
	}
	if user["isEditor"] != false {
		t.Errorf("обычный читатель помечен редактором")
	}
}

// Протухшая или снесённая сессия — это аноним, а не ошибка.
func TestUnknownSessionIsAnonymous(t *testing.T) {
	h := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	_, body := send(t, h, req, &http.Cookie{Name: auth.CookieName, Value: "чужой-токен"})

	if body["user"] != nil {
		t.Errorf("неизвестный токен кого-то опознал: %+v", body["user"])
	}
}

func TestAnonymousCannotComment(t *testing.T) {
	h := newTestServer(t)

	rec, body := postJSON(t, h, "/api/v1/articles/molniya/comments", `{"text":"привет"}`, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("код: got %d, want 401", rec.Code)
	}
	if !strings.Contains(body["error"].(string), "Telegram") {
		t.Errorf("текст не подсказывает, что делать: %q", body["error"])
	}
}

func TestBannedCannotComment(t *testing.T) {
	h := newTestServer(t)

	rec, _ := postJSON(t, h, "/api/v1/articles/molniya/comments", `{"text":"привет"}`, loginAs(t, "krikun"))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("код: got %d, want 403", rec.Code)
	}
}

func TestCommentAppearsInArticleAndCount(t *testing.T) {
	h := newTestServer(t)
	cookie := loginAs(t, "terentieva")

	rec, body := postJSON(t, h, "/api/v1/articles/sashkovosti/comments", `{"text":"Молоко пил я."}`, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("код: got %d, want 201 (%v)", rec.Code, body)
	}

	_, article := get(t, h, "/api/v1/articles/sashkovosti")
	comments := article["comments"].([]any)
	if len(comments) != 1 {
		t.Fatalf("комментариев в статье: got %d, want 1", len(comments))
	}
	if got := comments[0].(map[string]any)["text"]; got != "Молоко пил я." {
		t.Errorf("текст: got %v", got)
	}

	_, feed := get(t, h, "/api/v1/feed")
	for _, item := range feed["items"].([]any) {
		row := item.(map[string]any)
		if row["slug"] == "sashkovosti" && row["commentCount"].(float64) != 1 {
			t.Errorf("счётчик в ленте: got %v, want 1", row["commentCount"])
		}
	}
}

// Третьего уровня нет: ответ на ответ встаёт рядом с ним под общим корнем.
func TestReplyToReplyStaysOnSecondLevel(t *testing.T) {
	h := newTestServer(t)
	cookie := loginAs(t, "terentieva")

	_, root := postJSON(t, h, "/api/v1/articles/sashkovosti/comments", `{"text":"корень"}`, cookie)
	rootID := int64(root["comment"].(map[string]any)["id"].(float64))

	_, reply := postJSON(t, h, "/api/v1/articles/sashkovosti/comments",
		`{"text":"ответ","parentId":`+strconv.FormatInt(rootID, 10)+`}`, cookie)
	replyID := int64(reply["comment"].(map[string]any)["id"].(float64))

	postJSON(t, h, "/api/v1/articles/sashkovosti/comments",
		`{"text":"ответ на ответ","parentId":`+strconv.FormatInt(replyID, 10)+`}`, cookie)

	_, article := get(t, h, "/api/v1/articles/sashkovosti")
	comments := article["comments"].([]any)
	if len(comments) != 1 {
		t.Fatalf("корней: got %d, want 1", len(comments))
	}
	replies := comments[0].(map[string]any)["replies"].([]any)
	if len(replies) != 2 {
		t.Fatalf("ответов под корнем: got %d, want 2", len(replies))
	}
}

func TestReplyToForeignArticleRejected(t *testing.T) {
	h := newTestServer(t)
	cookie := loginAs(t, "terentieva")

	_, root := postJSON(t, h, "/api/v1/articles/molniya/comments", `{"text":"корень"}`, cookie)
	rootID := int64(root["comment"].(map[string]any)["id"].(float64))

	// Тот же id корня, но другая статья — так выглядит попытка пришить
	// ветку к чужому материалу.
	rec, _ := postJSON(t, h, "/api/v1/articles/sashkovosti/comments",
		`{"text":"чужой ответ","parentId":`+strconv.FormatInt(rootID, 10)+`}`, cookie)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("код: got %d, want 400", rec.Code)
	}
}

func TestRateLimit(t *testing.T) {
	h := newTestServerWith(t, func(c *config.Config) { c.CommentsPerMinute = 2 })
	cookie := loginAs(t, "terentieva")

	for i := range 2 {
		rec, body := postJSON(t, h, "/api/v1/articles/sashkovosti/comments", `{"text":"реплика"}`, cookie)
		if rec.Code != http.StatusCreated {
			t.Fatalf("реплика %d: got %d, want 201 (%v)", i+1, rec.Code, body)
		}
	}

	rec, body := postJSON(t, h, "/api/v1/articles/sashkovosti/comments", `{"text":"третья"}`, cookie)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("код: got %d, want 429", rec.Code)
	}
	if !strings.Contains(body["error"].(string), "минуту") {
		t.Errorf("текст не говорит, сколько ждать: %q", body["error"])
	}
}

func TestCommentValidation(t *testing.T) {
	h := newTestServer(t)
	cookie := loginAs(t, "terentieva")

	cases := map[string]string{
		"пустой":          `{"text":"   "}`,
		"слишком_длинный": `{"text":"` + strings.Repeat("а", 4001) + `"}`,
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			rec, _ := postJSON(t, h, "/api/v1/articles/sashkovosti/comments", payload, cookie)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("код: got %d, want 400", rec.Code)
			}
		})
	}
}

func TestCannotCommentOnUnpublished(t *testing.T) {
	h := newTestServer(t)
	cookie := loginAs(t, "terentieva")

	for _, slug := range []string{"chernovik", "otlozhennaya", "net-takogo"} {
		rec, _ := postJSON(t, h, "/api/v1/articles/"+slug+"/comments", `{"text":"привет"}`, cookie)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: код got %d, want 404", slug, rec.Code)
		}
	}
}

func TestModerationNeedsEditor(t *testing.T) {
	h := newTestServer(t)
	author := loginAs(t, "terentieva")

	_, created := postJSON(t, h, "/api/v1/articles/sashkovosti/comments", `{"text":"снесут"}`, author)
	id := strconv.FormatInt(int64(created["comment"].(map[string]any)["id"].(float64)), 10)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/comments/"+id, nil)
	req.Header.Set("Accept", "application/json")
	if rec, _ := send(t, h, req, author); rec.Code != http.StatusForbidden {
		t.Fatalf("автор снял свой комментарий сам: код %d, want 403", rec.Code)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/v1/comments/"+id, nil)
	req.Header.Set("Accept", "application/json")
	if rec, _ := send(t, h, req, loginAs(t, "izdanie")); rec.Code != http.StatusOK {
		t.Fatalf("редакция не смогла снять: код %d, want 200", rec.Code)
	}

	_, article := get(t, h, "/api/v1/articles/sashkovosti")
	if got := len(article["comments"].([]any)); got != 0 {
		t.Errorf("снятый комментарий остался в выдаче: %d", got)
	}
}

func TestFormFlowRedirectsToSite(t *testing.T) {
	h := newTestServer(t)
	cookie := loginAs(t, "terentieva")

	rec := postForm(t, h, "/api/v1/articles/sashkovosti/comments", url.Values{
		"text": {"через обычную форму"},
		"next": {"/sashkovosti"},
	}, cookie)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("код: got %d, want 303", rec.Code)
	}
	// Редирект должен вести на сайт, а не на порт API: иначе читатель
	// после отправки попадёт туда, где страниц нет.
	if got := rec.Header().Get("Location"); got != "http://localhost:4321/sashkovosti#obsuzhdenie" {
		t.Errorf("Location: got %q", got)
	}
}

func TestFormFlowReportsErrorByCode(t *testing.T) {
	h := newTestServer(t)
	cookie := loginAs(t, "terentieva")

	rec := postForm(t, h, "/api/v1/articles/sashkovosti/comments", url.Values{
		"text": {"   "},
		"next": {"/sashkovosti"},
	}, cookie)

	if got := rec.Header().Get("Location"); !strings.Contains(got, "oshibka=pusto") {
		t.Errorf("Location: got %q, ожидался код ошибки", got)
	}
}

func TestNextCannotLeaveTheSite(t *testing.T) {
	h := newTestServer(t)
	cookie := loginAs(t, "terentieva")

	for _, evil := range []string{"https://evil.example/", "//evil.example/", "http://evil.example"} {
		rec := postForm(t, h, "/api/v1/articles/sashkovosti/comments", url.Values{
			"text": {"привет"},
			"next": {evil},
		}, cookie)
		if got := rec.Header().Get("Location"); !strings.HasPrefix(got, "http://localhost:4321/") {
			t.Errorf("next=%q увёл на %q", evil, got)
		}
	}
}

func TestLogoutEndsSession(t *testing.T) {
	h := newTestServer(t)
	cookie := loginAs(t, "terentieva")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	req.Header.Set("Accept", "application/json")
	if rec, _ := send(t, h, req, cookie); rec.Code != http.StatusOK {
		t.Fatalf("выход: код %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	_, body := send(t, h, req, cookie)
	if body["user"] != nil {
		t.Errorf("сессия пережила выход: %+v", body["user"])
	}
}

func TestDevLoginClosedByDefault(t *testing.T) {
	h := newTestServer(t)

	rec := postForm(t, h, "/api/v1/auth/dev", url.Values{"username": {"kto-ugodno"}}, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("вход для разработки открыт без DEV_LOGIN: код %d", rec.Code)
	}
}

func TestTelegramLoginNeedsBotToken(t *testing.T) {
	h := newTestServer(t)

	rec, body := get(t, h, "/api/v1/auth/telegram?id=1&hash=deadbeef&auth_date=1")
	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("код: got %d, want 501", rec.Code)
	}
	if !strings.Contains(body["error"].(string), "не настроен") {
		t.Errorf("текст: %q", body["error"])
	}
}
