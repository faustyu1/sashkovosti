package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/faustyu/news/backend/internal/config"
)

// Интеграционные тесты идут по настоящей базе: смысл проверок — в SQL
// (что лента прячет, как считает и чем листает), а не в коде вокруг него.
// Без базы они пропускаются, а не падают.

var testPool *pgxpool.Pool

const defaultTestDSN = "postgres://news:news@localhost:5433/sashkovosti_test?sslmode=disable"

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = defaultTestDSN
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := pgxpool.New(ctx, dsn)
	if err == nil {
		if pingErr := pool.Ping(ctx); pingErr == nil {
			testPool = pool
		} else {
			pool.Close()
		}
	}
	cancel()

	code := m.Run()
	if testPool != nil {
		testPool.Close()
	}
	os.Exit(code)
}

func newTestServer(t *testing.T) http.Handler {
	return newTestServerWith(t, func(*config.Config) {})
}

// newTestServerWith поднимает сервер на чистой схеме с фикстурами.
// tune правит настройки под конкретную проверку — например, опускает
// лимит частоты, чтобы тест не отправлял сотню комментариев.
func newTestServerWith(t *testing.T, tune func(*config.Config)) http.Handler {
	t.Helper()
	if testPool == nil {
		t.Skip("тестовая база недоступна; подними её: make test-db")
	}
	resetSchema(t)
	seedFixtures(t)

	cfg := config.Config{
		SiteName:          "Сашковости",
		SiteURL:           "http://localhost:4321",
		CORSOrigins:       []string{"http://localhost:4321"},
		SessionTTL:        24 * time.Hour,
		CommentsPerMinute: 5,
	}
	cfg.MediaDir = t.TempDir()
	tune(&cfg)

	handler, err := New(cfg, testPool)
	if err != nil {
		t.Fatalf("сервер не собрался: %v", err)
	}
	return handler
}

func resetSchema(t *testing.T) {
	t.Helper()
	ctx := context.Background()

	if _, err := testPool.Exec(ctx, "drop schema public cascade; create schema public;"); err != nil {
		t.Fatalf("сброс схемы: %v", err)
	}

	// Накатываются все миграции по порядку имён, а не только первая:
	// иначе тесты живут на схеме, которой нет ни у кого.
	files, err := filepath.Glob("../../db/migrations/*.up.sql")
	if err != nil {
		t.Fatalf("поиск миграций: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("миграции не найдены")
	}
	sort.Strings(files)

	for _, file := range files {
		migration, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("чтение %s: %v", file, err)
		}
		if _, err := testPool.Exec(ctx, string(migration)); err != nil {
			t.Fatalf("накат %s: %v", filepath.Base(file), err)
		}
	}
}

func seedFixtures(t *testing.T) {
	t.Helper()

	_, err := testPool.Exec(context.Background(), `
insert into rubrics (slug, title, scope, position) values
    ('proisshestviya', 'Происшествия', 'Всё внезапное', 0),
    ('pustaya',        'Пустая',       'Здесь ничего нет', 1);

insert into users (telegram_id, username, display_name, is_editor, is_banned) values
    (null, 'izdanie',    'Редакция',       true,  false),
    (1001, 'terentieva', 'Оля Терентьева', false, false),
    (1002, 'krikun',     'Крикун',         false, true);

insert into articles (slug, title, lead, dateline, body, priority, rubric_id, author_id, status, published_at)
values
    ('molniya', 'Молния', 'Подзаголовок молнии', 'Москва', array['Первый абзац.', 'Второй абзац.'], 1,
     (select id from rubrics where slug = 'proisshestviya'),
     (select id from users where username = 'izdanie'),
     'published', now() - interval '10 minutes'),

    ('sashkovosti', 'Строка сводки', null, 'Москва', array['Один абзац.'], 4,
     (select id from rubrics where slug = 'proisshestviya'),
     (select id from users where username = 'izdanie'),
     'published', now() - interval '30 minutes'),

    ('chernovik', 'Черновик', null, 'Москва', array['Не готово.'], 2,
     (select id from rubrics where slug = 'proisshestviya'),
     (select id from users where username = 'izdanie'),
     'draft', null),

    ('otlozhennaya', 'Выйдет позже', null, 'Москва', array['Ещё не время.'], 2,
     (select id from rubrics where slug = 'proisshestviya'),
     (select id from users where username = 'izdanie'),
     'scheduled', now() + interval '2 hours'),

    -- Крайний случай: статус published, но время выхода в будущем.
    ('opublikovana-vpered', 'Опубликована вперёд', null, 'Москва', array['Рано.'], 2,
     (select id from rubrics where slug = 'proisshestviya'),
     (select id from users where username = 'izdanie'),
     'published', now() + interval '1 hour');

with root as (
    insert into comments (article_id, parent_id, user_id, depth, body, created_at)
    values ((select id from articles where slug = 'molniya'), null,
            (select id from users where username = 'terentieva'), 0,
            'Корневой комментарий', now() - interval '5 minutes')
    returning id
)
insert into comments (article_id, parent_id, user_id, depth, body, created_at)
select (select id from articles where slug = 'molniya'), root.id,
       (select id from users where username = 'izdanie'), 1,
       'Ответ редакции', now() - interval '4 minutes'
from root;

-- Снятый модерацией: не виден и не считается.
insert into comments (article_id, parent_id, user_id, depth, body, created_at, deleted_at)
values ((select id from articles where slug = 'molniya'), null,
        (select id from users where username = 'terentieva'), 0,
        'Снято модерацией', now() - interval '3 minutes', now());
`)
	if err != nil {
		t.Fatalf("наполнение фикстурами: %v", err)
	}
}

func get(t *testing.T, h http.Handler, path string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))

	// Разбираем только JSON: по этим же адресам отдаются картинки,
	// и попытка прочитать PNG как JSON засоряет вывод двоичным мусором.
	var body map[string]any
	if strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("ответ %s не разобран: %v (%s)", path, err, rec.Body.String())
		}
	}
	return rec, body
}

func titles(t *testing.T, body map[string]any) []string {
	t.Helper()

	raw, ok := body["items"].([]any)
	if !ok {
		t.Fatalf("в ответе нет items: %+v", body)
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		out = append(out, item.(map[string]any)["title"].(string))
	}
	return out
}

func TestFeedShowsOnlyPublishedAndDue(t *testing.T) {
	h := newTestServer(t)

	rec, body := get(t, h, "/api/v1/feed")
	if rec.Code != http.StatusOK {
		t.Fatalf("код: got %d, want 200", rec.Code)
	}

	got := titles(t, body)
	want := []string{"Молния", "Строка сводки"}
	if len(got) != len(want) {
		t.Fatalf("лента: got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("позиция %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

func TestFeedCountsOnlyLiveComments(t *testing.T) {
	h := newTestServer(t)

	_, body := get(t, h, "/api/v1/feed")
	first := body["items"].([]any)[0].(map[string]any)

	if got := first["commentCount"].(float64); got != 2 {
		t.Errorf("комментариев: got %v, want 2 (снятое модерацией не считается)", got)
	}
}

func TestFeedPaginatesWithoutGapsOrRepeats(t *testing.T) {
	h := newTestServer(t)

	_, page1 := get(t, h, "/api/v1/feed?limit=1")
	next, ok := page1["next"].(string)
	if !ok || next == "" {
		t.Fatal("на полной странице должен быть курсор следующей")
	}

	_, page2 := get(t, h, "/api/v1/feed?limit=1&after="+next)

	if got := titles(t, page1); got[0] != "Молния" {
		t.Errorf("первая страница: got %v", got)
	}
	if got := titles(t, page2); got[0] != "Строка сводки" {
		t.Errorf("вторая страница: got %v", got)
	}
	if _, hasNext := page2["next"]; hasNext {
		t.Error("после последней записи курсор выдаваться не должен")
	}
}

func TestArticleHidesDrafts(t *testing.T) {
	h := newTestServer(t)

	for _, slug := range []string{"chernovik", "otlozhennaya", "opublikovana-vpered"} {
		rec, body := get(t, h, "/api/v1/articles/"+slug)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: код got %d, want 404", slug, rec.Code)
		}
		if body["error"] != "Материал не найден." {
			t.Errorf("%s: текст ошибки %q", slug, body["error"])
		}
	}
}

func TestArticleReturnsBodyAndThread(t *testing.T) {
	h := newTestServer(t)

	rec, body := get(t, h, "/api/v1/articles/molniya")
	if rec.Code != http.StatusOK {
		t.Fatalf("код: got %d, want 200", rec.Code)
	}

	if got := body["body"].([]any); len(got) != 2 {
		t.Errorf("абзацев: got %d, want 2", len(got))
	}
	if got := body["dateline"]; got != "Москва" {
		t.Errorf("дейтлайн: got %v", got)
	}

	comments := body["comments"].([]any)
	if len(comments) != 1 {
		t.Fatalf("корневых комментариев: got %d, want 1 (снятое не отдаётся)", len(comments))
	}
	replies := comments[0].(map[string]any)["replies"].([]any)
	if len(replies) != 1 {
		t.Fatalf("ответов: got %d, want 1", len(replies))
	}
	if got := replies[0].(map[string]any)["author"].(map[string]any)["name"]; got != "Редакция" {
		t.Errorf("автор ответа: got %v", got)
	}
}

func TestRubricEmptyIsNotMissing(t *testing.T) {
	h := newTestServer(t)

	rec, body := get(t, h, "/api/v1/rubrics/pustaya/feed")
	if rec.Code != http.StatusOK {
		t.Fatalf("пустая рубрика: код got %d, want 200", rec.Code)
	}
	if got := titles(t, body); len(got) != 0 {
		t.Errorf("в пустой рубрике что-то есть: %v", got)
	}

	rec, body = get(t, h, "/api/v1/rubrics/net-takoy/feed")
	if rec.Code != http.StatusNotFound {
		t.Errorf("несуществующая рубрика: код got %d, want 404", rec.Code)
	}
	if body["error"] != "Такой рубрики нет." {
		t.Errorf("текст ошибки: %q", body["error"])
	}
}

func TestRubricFeedFiltersByRubric(t *testing.T) {
	h := newTestServer(t)

	_, body := get(t, h, "/api/v1/rubrics/proisshestviya/feed")
	for _, item := range body["items"].([]any) {
		rubric := item.(map[string]any)["rubric"].(map[string]any)
		if rubric["slug"] != "proisshestviya" {
			t.Errorf("чужая рубрика в ленте: %v", rubric)
		}
	}
}

func TestBadCursorIsRejected(t *testing.T) {
	h := newTestServer(t)

	rec, body := get(t, h, "/api/v1/feed?after=%D0%BC%D1%83%D1%81%D0%BE%D1%80")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("код: got %d, want 400", rec.Code)
	}
	if body["error"] != "Курсор не разобран. Откройте ленту с начала." {
		t.Errorf("текст ошибки: %q", body["error"])
	}
}

func TestLimitIsClamped(t *testing.T) {
	h := newTestServer(t)

	// Мусор в limit не должен ломать запрос — берётся значение по умолчанию.
	if rec, _ := get(t, h, "/api/v1/feed?limit=не-число"); rec.Code != http.StatusOK {
		t.Errorf("нечисловой limit: код got %d, want 200", rec.Code)
	}
	if rec, _ := get(t, h, "/api/v1/feed?limit=100000"); rec.Code != http.StatusOK {
		t.Errorf("огромный limit: код got %d, want 200", rec.Code)
	}
}

func TestCORSOnlyForKnownOrigin(t *testing.T) {
	h := newTestServer(t)

	for origin, want := range map[string]string{
		"http://localhost:4321": "http://localhost:4321",
		"https://evil.example":  "",
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/feed", nil)
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != want {
			t.Errorf("origin %s: got %q, want %q", origin, got, want)
		}
	}
}
