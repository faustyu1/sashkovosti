package httpapi

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func rubricsOf(t *testing.T, h http.Handler, cookie *http.Cookie) []map[string]any {
	t.Helper()

	_, body := get2(t, h, "/api/v1/admin/rubrics", cookie)
	raw := body["items"].([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		out = append(out, item.(map[string]any))
	}
	return out
}

func TestRubricsClosedToOutsiders(t *testing.T) {
	h := newTestServer(t)

	if rec, _ := get(t, h, "/api/v1/admin/rubrics"); rec.Code != http.StatusUnauthorized {
		t.Errorf("аноним: got %d, want 401", rec.Code)
	}

	rec := postForm(t, h, "/api/v1/admin/rubrics",
		url.Values{"title": {"Чужая рубрика"}}, loginAs(t, "terentieva"))
	if rec.Code != http.StatusForbidden {
		t.Errorf("читатель завёл рубрику: got %d, want 403", rec.Code)
	}
}

func TestCreateRubricAppearsEverywhere(t *testing.T) {
	h := newTestServer(t)
	editor := loginAs(t, "izdanie")

	rec, body := save(t, h, "/api/v1/admin/rubrics", url.Values{
		"title": {"Погода за окном"},
		"scope": {"Что там на улице и стоит ли выходить"},
	}, editor)
	if rec.Code != http.StatusOK {
		t.Fatalf("создание: got %d (%v)", rec.Code, body)
	}
	if body["slug"] != "pogoda-za-oknom" {
		t.Errorf("адрес: got %v, want pogoda-za-oknom", body["slug"])
	}

	// Публичный список рубрик — то, из чего строится навигация сайта.
	_, public := get(t, h, "/api/v1/rubrics")
	found := false
	for _, item := range public["items"].([]any) {
		if item.(map[string]any)["title"] == "Погода за окном" {
			found = true
		}
	}
	if !found {
		t.Error("новой рубрики нет в публичном списке")
	}

	// И её лента открывается, пусть и пустая.
	if rec, _ := get(t, h, "/api/v1/rubrics/pogoda-za-oknom/feed"); rec.Code != http.StatusOK {
		t.Errorf("лента новой рубрики: got %d, want 200", rec.Code)
	}
}

func TestRubricNeedsTitle(t *testing.T) {
	h := newTestServer(t)

	rec, body := save(t, h, "/api/v1/admin/rubrics", url.Values{"scope": {"без названия"}},
		loginAs(t, "izdanie"))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("код: got %d, want 400", rec.Code)
	}
	if !strings.Contains(body["error"].(string), "название") {
		t.Errorf("текст: %q", body["error"])
	}
}

func TestRubricSlugConflict(t *testing.T) {
	h := newTestServer(t)

	rec, body := save(t, h, "/api/v1/admin/rubrics", url.Values{
		"title": {"Другое имя"},
		"slug":  {"proisshestviya"},
	}, loginAs(t, "izdanie"))

	if rec.Code != http.StatusConflict {
		t.Fatalf("код: got %d, want 409", rec.Code)
	}
	if !strings.Contains(body["error"].(string), "занят") {
		t.Errorf("текст: %q", body["error"])
	}
}

func TestRenameRubric(t *testing.T) {
	h := newTestServer(t)
	editor := loginAs(t, "izdanie")

	var id float64
	for _, r := range rubricsOf(t, h, editor) {
		if r["slug"] == "pustaya" {
			id = r["id"].(float64)
		}
	}

	rec, body := save(t, h, "/api/v1/admin/rubrics/"+strconv.Itoa(int(id)), url.Values{
		"title":    {"Разное"},
		"slug":     {"raznoe"},
		"scope":    {"Всё, что никуда не влезло"},
		"position": {"7"},
	}, editor)
	if rec.Code != http.StatusOK {
		t.Fatalf("правка: got %d (%v)", rec.Code, body)
	}

	_, public := get(t, h, "/api/v1/rubrics")
	for _, item := range public["items"].([]any) {
		row := item.(map[string]any)
		if row["slug"] == "raznoe" && row["title"] == "Разное" {
			return
		}
	}
	t.Error("переименованной рубрики нет в списке")
}

// Материалы не должны осиротеть: рубрику с ними удалить нельзя.
func TestCannotDeleteRubricWithArticles(t *testing.T) {
	h := newTestServer(t)
	editor := loginAs(t, "izdanie")

	var id float64
	var count float64
	for _, r := range rubricsOf(t, h, editor) {
		if r["slug"] == "proisshestviya" {
			id, count = r["id"].(float64), r["articleCount"].(float64)
		}
	}
	if count == 0 {
		t.Fatal("фикстура сломана: в рубрике нет материалов")
	}

	rec, body := save(t, h, "/api/v1/admin/rubrics/"+strconv.Itoa(int(id))+"/delete",
		url.Values{}, editor)
	if rec.Code != http.StatusConflict {
		t.Fatalf("код: got %d, want 409", rec.Code)
	}
	if !strings.Contains(body["error"].(string), "Перенесите") {
		t.Errorf("текст не подсказывает, что делать: %q", body["error"])
	}
}

func TestDeleteEmptyRubric(t *testing.T) {
	h := newTestServer(t)
	editor := loginAs(t, "izdanie")

	var id float64
	for _, r := range rubricsOf(t, h, editor) {
		if r["slug"] == "pustaya" {
			id = r["id"].(float64)
		}
	}

	rec, body := save(t, h, "/api/v1/admin/rubrics/"+strconv.Itoa(int(id))+"/delete",
		url.Values{}, editor)
	if rec.Code != http.StatusOK {
		t.Fatalf("удаление: got %d (%v)", rec.Code, body)
	}

	if rec, _ := get(t, h, "/api/v1/rubrics/pustaya/feed"); rec.Code != http.StatusNotFound {
		t.Errorf("удалённая рубрика ещё открывается: %d", rec.Code)
	}
}

func TestRubricFormRedirectsBack(t *testing.T) {
	h := newTestServer(t)

	rec := postForm(t, h, "/api/v1/admin/rubrics",
		url.Values{"title": {"Погода"}}, loginAs(t, "izdanie"))

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("код: got %d, want 303", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "http://localhost:4321/redakciya/rubriki?sohraneno=1" {
		t.Errorf("Location: got %q", got)
	}
}
