package httpapi

import (
	"bytes"
	"encoding/base64"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

// Настоящий PNG 1×1: тип файла определяется по содержимому, поэтому
// подделка из строки «picture» не подошла бы.
const onePixelPNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="

func article(overrides map[string]string) url.Values {
	form := url.Values{
		"title":    {"Кот снова пропал"},
		"lead":     {"Обстоятельства выясняются."},
		"body":     {"Первый абзац.\n\nВторой абзац."},
		"priority": {"2"},
		"rubric":   {"proisshestviya"},
		"status":   {"published"},
		"dateline": {"Москва"},
	}
	for k, v := range overrides {
		if v == "" {
			form.Del(k)
			continue
		}
		form.Set(k, v)
	}
	return form
}

func save(t *testing.T, h http.Handler, path string, form url.Values, cookie *http.Cookie) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	return send(t, h, req, cookie)
}

func saveWithImage(t *testing.T, h http.Handler, path string, form url.Values, png []byte, cookie *http.Cookie) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	for key, values := range form {
		for _, v := range values {
			if err := writer.WriteField(key, v); err != nil {
				t.Fatal(err)
			}
		}
	}
	if png != nil {
		part, err := writer.CreateFormFile("image", "cover.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(png); err != nil {
			t.Fatal(err)
		}
	}
	writer.Close()

	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	return send(t, h, req, cookie)
}

func feedTitles(t *testing.T, h http.Handler) []string {
	t.Helper()
	_, body := get(t, h, "/api/v1/feed?limit=100")
	return titles(t, body)
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func TestAdminClosedToOutsiders(t *testing.T) {
	h := newTestServer(t)

	rec, _ := get(t, h, "/api/v1/admin/articles")
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("аноним: got %d, want 401", rec.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/articles", nil)
	req.Header.Set("Accept", "application/json")
	if rec, _ := send(t, h, req, loginAs(t, "terentieva")); rec.Code != http.StatusForbidden {
		t.Errorf("обычный читатель: got %d, want 403", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/articles", nil)
	req.Header.Set("Accept", "application/json")
	if rec, _ := send(t, h, req, loginAs(t, "izdanie")); rec.Code != http.StatusOK {
		t.Errorf("редакция: got %d, want 200", rec.Code)
	}
}

// Редакция видит то, чего нет в ленте: иначе черновиком нельзя управлять.
func TestAdminListSeesDrafts(t *testing.T) {
	h := newTestServer(t)

	_, body := get2(t, h, "/api/v1/admin/articles", loginAs(t, "izdanie"))
	seen := map[string]bool{}
	for _, item := range body["items"].([]any) {
		row := item.(map[string]any)
		seen[row["slug"].(string)] = true
	}

	for _, slug := range []string{"molniya", "chernovik", "otlozhennaya"} {
		if !seen[slug] {
			t.Errorf("редакция не видит %q", slug)
		}
	}
}

func TestCreateDraftStaysOutOfFeed(t *testing.T) {
	h := newTestServer(t)
	editor := loginAs(t, "izdanie")

	rec, body := save(t, h, "/api/v1/admin/articles",
		article(map[string]string{"status": "draft", "publishedAt": ""}), editor)
	if rec.Code != http.StatusOK {
		t.Fatalf("создание: got %d (%v)", rec.Code, body)
	}

	if contains(feedTitles(t, h), "Кот снова пропал") {
		t.Error("черновик попал в ленту")
	}
}

func TestCreatePublishedAppearsInFeed(t *testing.T) {
	h := newTestServer(t)
	editor := loginAs(t, "izdanie")

	rec, body := save(t, h, "/api/v1/admin/articles", article(nil), editor)
	if rec.Code != http.StatusOK {
		t.Fatalf("создание: got %d (%v)", rec.Code, body)
	}
	// Адрес выводится из заголовка, если его не задали руками.
	if body["slug"] != "kot-snova-propal" {
		t.Errorf("адрес: got %v, want kot-snova-propal", body["slug"])
	}

	if !contains(feedTitles(t, h), "Кот снова пропал") {
		t.Error("опубликованного нет в ленте")
	}
}

// Отложенная публикация: время назначено, но ещё не наступило.
func TestScheduledWaitsForItsTime(t *testing.T) {
	h := newTestServer(t)
	editor := loginAs(t, "izdanie")

	rec, body := save(t, h, "/api/v1/admin/articles", article(map[string]string{
		"status":      "scheduled",
		"publishedAt": "2099-01-01T09:00",
	}), editor)
	if rec.Code != http.StatusOK {
		t.Fatalf("создание: got %d (%v)", rec.Code, body)
	}

	if contains(feedTitles(t, h), "Кот снова пропал") {
		t.Error("отложенное вышло раньше времени")
	}
	if rec, _ := get(t, h, "/api/v1/articles/kot-snova-propal"); rec.Code != http.StatusNotFound {
		t.Errorf("отложенное доступно по прямой ссылке: %d", rec.Code)
	}
}

func TestScheduledNeedsTime(t *testing.T) {
	h := newTestServer(t)

	rec, body := save(t, h, "/api/v1/admin/articles",
		article(map[string]string{"status": "scheduled"}), loginAs(t, "izdanie"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("код: got %d, want 400", rec.Code)
	}
	if !strings.Contains(body["error"].(string), "время выхода") {
		t.Errorf("текст: %q", body["error"])
	}
}

func TestSlugConflictIsReported(t *testing.T) {
	h := newTestServer(t)
	editor := loginAs(t, "izdanie")

	rec, body := save(t, h, "/api/v1/admin/articles",
		article(map[string]string{"slug": "molniya"}), editor)
	if rec.Code != http.StatusConflict {
		t.Fatalf("код: got %d, want 409 (%v)", rec.Code, body)
	}
	if !strings.Contains(body["error"].(string), "занят") {
		t.Errorf("текст: %q", body["error"])
	}
}

func TestArticleValidation(t *testing.T) {
	h := newTestServer(t)
	editor := loginAs(t, "izdanie")

	cases := map[string]url.Values{
		"без заголовка": article(map[string]string{"title": ""}),
		"пустой текст":  article(map[string]string{"body": "   "}),
		"приоритет 0":   article(map[string]string{"priority": "0"}),
		"приоритет 5":   article(map[string]string{"priority": "5"}),
		"чужой статус":  article(map[string]string{"status": "секретно"}),
		"нет рубрики":   article(map[string]string{"rubric": "net-takoy"}),
		"кривое время":  article(map[string]string{"publishedAt": "вчера"}),
	}

	for name, form := range cases {
		t.Run(name, func(t *testing.T) {
			if rec, _ := save(t, h, "/api/v1/admin/articles", form, editor); rec.Code != http.StatusBadRequest {
				t.Fatalf("код: got %d, want 400", rec.Code)
			}
		})
	}
}

func TestEditChangesPublishedArticle(t *testing.T) {
	h := newTestServer(t)
	editor := loginAs(t, "izdanie")

	rec, created := save(t, h, "/api/v1/admin/articles", article(nil), editor)
	if rec.Code != http.StatusOK {
		t.Fatalf("создание: got %d (%v)", rec.Code, created)
	}
	id := strconv.FormatInt(int64(created["id"].(float64)), 10)

	form := article(map[string]string{"title": "Кот нашёлся", "priority": "1"})
	form.Set("slug", "kot-snova-propal")
	if rec2, body := save(t, h, "/api/v1/admin/articles/"+id, form, editor); rec2.Code != http.StatusOK {
		t.Fatalf("правка: got %d (%v)", rec2.Code, body)
	}

	_, article := get(t, h, "/api/v1/articles/kot-snova-propal")
	if article["title"] != "Кот нашёлся" {
		t.Errorf("заголовок: got %v", article["title"])
	}
	if article["priority"].(float64) != 1 {
		t.Errorf("приоритет: got %v, want 1", article["priority"])
	}
}

func TestDeleteRemovesFromFeed(t *testing.T) {
	h := newTestServer(t)
	editor := loginAs(t, "izdanie")

	_, created := save(t, h, "/api/v1/admin/articles", article(nil), editor)
	id := strconv.FormatInt(int64(created["id"].(float64)), 10)

	if rec, _ := save(t, h, "/api/v1/admin/articles/"+id+"/delete", url.Values{}, editor); rec.Code != http.StatusOK {
		t.Fatalf("удаление: got %d", rec.Code)
	}
	if contains(feedTitles(t, h), "Кот снова пропал") {
		t.Error("удалённое осталось в ленте")
	}
}

func TestCoverIsStoredAndNeedsCaption(t *testing.T) {
	h := newTestServer(t)
	editor := loginAs(t, "izdanie")
	png, err := base64.StdEncoding.DecodeString(onePixelPNG)
	if err != nil {
		t.Fatal(err)
	}

	// Без подписи обложку не принимаем: её читают те, кто картинку не видит.
	rec, body := saveWithImage(t, h, "/api/v1/admin/articles", article(nil), png, editor)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("обложка без подписи принята: %d (%v)", rec.Code, body)
	}

	form := article(map[string]string{"imageAlt": "Кот на подоконнике"})
	if rec, body := saveWithImage(t, h, "/api/v1/admin/articles", form, png, editor); rec.Code != http.StatusOK {
		t.Fatalf("обложка с подписью отвергнута: %d (%v)", rec.Code, body)
	}

	_, listed := get2(t, h, "/api/v1/admin/articles", editor)
	var id float64
	for _, item := range listed["items"].([]any) {
		row := item.(map[string]any)
		if row["slug"] == "kot-snova-propal" {
			id = row["id"].(float64)
		}
	}

	_, saved := get2(t, h, "/api/v1/admin/articles/"+strconv.Itoa(int(id)), editor)
	path, ok := saved["imagePath"].(string)
	if !ok || !strings.HasSuffix(path, ".png") {
		t.Fatalf("путь к обложке: got %v", saved["imagePath"])
	}
	if saved["imageAlt"] != "Кот на подоконнике" {
		t.Errorf("подпись: got %v", saved["imageAlt"])
	}

	// Файл действительно отдаётся.
	if rec, _ := get(t, h, "/media/"+path); rec.Code != http.StatusOK {
		t.Errorf("обложка не отдаётся: %d", rec.Code)
	}
}

func TestNotAnImageRejected(t *testing.T) {
	h := newTestServer(t)

	form := article(map[string]string{"imageAlt": "не картинка"})
	rec, body := saveWithImage(t, h, "/api/v1/admin/articles", form,
		[]byte("#!/bin/sh\necho вредно\n"), loginAs(t, "izdanie"))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("скрипт принят как картинка: %d", rec.Code)
	}
	if !strings.Contains(body["error"].(string), "не картинка") {
		t.Errorf("текст: %q", body["error"])
	}
}

func TestMediaListingIsClosed(t *testing.T) {
	h := newTestServer(t)

	if rec, _ := get(t, h, "/media/"); rec.Code != http.StatusNotFound {
		t.Errorf("каталог обложек листается: %d", rec.Code)
	}
}
