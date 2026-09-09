package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/faustyu/news/backend/internal/media"
	"github.com/faustyu/news/backend/internal/store"
)

// Редакция работает по московскому времени: издание выходит в одном городе.
var editorial = time.FixedZone("MSK", 3*60*60)

const maxAdminForm = media.MaxBytes + (1 << 20)

type adminArticleDTO struct {
	ID          int64      `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Lead        *string    `json:"lead,omitempty"`
	Dateline    string     `json:"dateline"`
	Body        []string   `json:"body"`
	Priority    int16      `json:"priority"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	RubricSlug  string     `json:"rubric"`
	ImagePath   *string    `json:"imagePath,omitempty"`
	ImageAlt    string     `json:"imageAlt"`
}

type adminListItemDTO struct {
	ID           int64      `json:"id"`
	Slug         string     `json:"slug"`
	Title        string     `json:"title"`
	Priority     int16      `json:"priority"`
	Status       string     `json:"status"`
	PublishedAt  *time.Time `json:"publishedAt,omitempty"`
	Rubric       rubricDTO  `json:"rubric"`
	Author       string     `json:"author"`
	CommentCount int32      `json:"commentCount"`
}

func (s *Server) adminList(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListAllArticles(r.Context())
	if err != nil {
		serverError(w, r, err)
		return
	}

	items := make([]adminListItemDTO, 0, len(rows))
	for _, row := range rows {
		item := adminListItemDTO{
			ID:           row.ID,
			Slug:         row.Slug,
			Title:        row.Title,
			Priority:     row.Priority,
			Status:       row.Status,
			Rubric:       rubricDTO{Slug: row.RubricSlug, Title: row.RubricTitle},
			Author:       row.AuthorName,
			CommentCount: row.CommentCount,
		}
		if row.PublishedAt.Valid {
			at := row.PublishedAt.Time.UTC()
			item.PublishedAt = &at
		}
		items = append(items, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) adminGet(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Непонятно, какой материал открывать.")
		return
	}

	row, err := s.q.GetArticleForEdit(r.Context(), id)
	if err != nil {
		if isNoRows(err) {
			writeError(w, http.StatusNotFound, "Материал не найден.")
			return
		}
		serverError(w, r, err)
		return
	}

	dto := adminArticleDTO{
		ID: row.ID, Slug: row.Slug, Title: row.Title, Lead: row.Lead,
		Dateline: row.Dateline, Body: row.Body, Priority: row.Priority,
		Status: row.Status, RubricSlug: row.RubricSlug,
		ImagePath: row.ImagePath, ImageAlt: row.ImageAlt,
	}
	if row.PublishedAt.Valid {
		at := row.PublishedAt.Time.UTC()
		dto.PublishedAt = &at
	}
	writeJSON(w, http.StatusOK, dto)
}

// articleInput — разобранная и проверенная форма редакции.
type articleInput struct {
	slug        string
	title       string
	lead        *string
	dateline    string
	body        []string
	priority    int16
	status      string
	publishedAt *time.Time
	rubricID    int64
	imagePath   *string
	imageAlt    string
}

type inputError struct {
	code    string
	message string
}

func (e inputError) Error() string { return e.message }

func bad(code, message string) error { return inputError{code: code, message: message} }

// asInputError отделяет ошибку формы (её показывают редактору) от поломки
// (её показывают только в логе).
func asInputError(err error, target *inputError) bool {
	return errors.As(err, target)
}

// parseArticleForm разбирает форму редакции. Картинка приходит тем же
// запросом: одна форма — одна отправка, и всё работает без скрипта.
func (s *Server) parseArticleForm(r *http.Request, existing *store.GetArticleForEditRow) (articleInput, error) {
	if err := r.ParseMultipartForm(maxAdminForm); err != nil {
		// Обычная форма без файла приходит urlencoded — это не ошибка.
		if err := r.ParseForm(); err != nil {
			return articleInput{}, bad("forma", "Форма не разобрана.")
		}
	}

	in := articleInput{
		title:    strings.TrimSpace(r.FormValue("title")),
		dateline: strings.TrimSpace(r.FormValue("dateline")),
		status:   r.FormValue("status"),
		imageAlt: strings.TrimSpace(r.FormValue("imageAlt")),
	}

	if in.title == "" {
		return in, bad("zagolovok", "Без заголовка материал не сохранить.")
	}
	if in.dateline == "" {
		in.dateline = "Москва"
	}

	if lead := strings.TrimSpace(r.FormValue("lead")); lead != "" {
		in.lead = &lead
	}

	// Абзацы разделяются пустой строкой — так же, как их читает человек.
	for _, block := range strings.Split(strings.ReplaceAll(r.FormValue("body"), "\r\n", "\n"), "\n\n") {
		if p := strings.TrimSpace(block); p != "" {
			in.body = append(in.body, p)
		}
	}
	if len(in.body) == 0 {
		return in, bad("tekst", "Материал пустой. Напишите хотя бы абзац.")
	}

	priority, err := strconv.Atoi(r.FormValue("priority"))
	if err != nil || priority < 1 || priority > 4 {
		return in, bad("prioritet", "Приоритет — число от 1 до 4.")
	}
	in.priority = int16(priority)

	switch in.status {
	case "draft", "scheduled", "published":
	default:
		return in, bad("status", "Непонятный статус материала.")
	}

	rubric, err := s.q.GetRubricBySlug(r.Context(), r.FormValue("rubric"))
	if err != nil {
		return in, bad("rubrika", "Выберите рубрику.")
	}
	in.rubricID = rubric.ID

	// Время выхода вводится по московскому времени: редакция думает в нём.
	if raw := strings.TrimSpace(r.FormValue("publishedAt")); raw != "" {
		at, err := time.ParseInLocation("2006-01-02T15:04", raw, editorial)
		if err != nil {
			return in, bad("vremya", "Время выхода не разобрано.")
		}
		in.publishedAt = &at
	}
	// «Опубликовать сейчас» — это пустое время: его проставит база своим
	// now(). Часы процесса и часы Postgres расходятся, и материал,
	// помеченный временем процесса, может на мгновение оказаться
	// «ещё не вышедшим».
	if in.status == "scheduled" && in.publishedAt == nil {
		return in, bad("vremya", "Для отложенной публикации нужно время выхода.")
	}

	// Адрес: заданный руками важнее выведенного из заголовка. Менять адрес
	// у вышедшего материала нельзя — по старой ссылке уже ходят.
	in.slug = slugify(r.FormValue("slug"))
	if in.slug == "" {
		in.slug = slugify(in.title)
	}
	if in.slug == "" {
		return in, bad("adres", "Не получилось составить адрес. Задайте его вручную.")
	}

	if err := s.resolveImage(r, existing, &in); err != nil {
		return in, err
	}

	return in, nil
}

func (s *Server) resolveImage(r *http.Request, existing *store.GetArticleForEditRow, in *articleInput) error {
	if existing != nil {
		in.imagePath = existing.ImagePath
		if in.imageAlt == "" {
			in.imageAlt = existing.ImageAlt
		}
	}

	if r.FormValue("removeImage") != "" {
		in.imagePath = nil
		in.imageAlt = ""
		return nil
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		// Файл не приложили — оставляем как было.
		if in.imagePath != nil && in.imageAlt == "" {
			return bad("podpis", "У обложки должна быть подпись: её читают те, кто картинку не видит.")
		}
		return nil
	}
	defer file.Close()

	path, err := s.media.Save(file, header)
	switch {
	case errors.Is(err, media.ErrTooBig):
		return bad("velika", "Картинка тяжелее 8 МБ. Сожмите её.")
	case errors.Is(err, media.ErrBadType):
		return bad("nekartinka", "Это не картинка. Нужен JPEG, PNG, WebP или GIF.")
	case err != nil:
		return err
	}

	in.imagePath = &path
	if in.imageAlt == "" {
		return bad("podpis", "У обложки должна быть подпись: её читают те, кто картинку не видит.")
	}
	return nil
}

func (s *Server) adminSave(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())

	var existing *store.GetArticleForEditRow
	var id int64
	if raw := chi.URLParam(r, "id"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Непонятно, какой материал сохранять.")
			return
		}
		row, err := s.q.GetArticleForEdit(r.Context(), parsed)
		if err != nil {
			if isNoRows(err) {
				writeError(w, http.StatusNotFound, "Материал не найден.")
				return
			}
			serverError(w, r, err)
			return
		}
		id, existing = parsed, &row
	}

	in, err := s.parseArticleForm(r, existing)
	if err != nil {
		var bad inputError
		if errors.As(err, &bad) {
			s.adminFail(w, r, http.StatusBadRequest, bad.code, bad.message, id)
			return
		}
		serverError(w, r, err)
		return
	}

	taken, err := s.q.SlugTaken(r.Context(), store.SlugTakenParams{Slug: in.slug, ExcludeID: id})
	if err != nil {
		serverError(w, r, err)
		return
	}
	if taken {
		s.adminFail(w, r, http.StatusConflict, "zanyat",
			"Адрес «"+in.slug+"» уже занят. Задайте другой.", id)
		return
	}

	var savedID int64
	var savedSlug string
	if existing == nil {
		created, err := s.q.CreateArticle(r.Context(), store.CreateArticleParams{
			Slug: in.slug, Title: in.title, Lead: in.lead, Dateline: in.dateline,
			Body: in.body, Priority: in.priority, RubricID: in.rubricID,
			AuthorID: user.ID, Status: in.status,
			PublishedAt: nullableTime(in.publishedAt),
			ImagePath:   in.imagePath, ImageAlt: in.imageAlt,
		})
		if err != nil {
			serverError(w, r, err)
			return
		}
		savedID, savedSlug = created.ID, created.Slug
	} else {
		updated, err := s.q.UpdateArticle(r.Context(), store.UpdateArticleParams{
			ID: id, Slug: in.slug, Title: in.title, Lead: in.lead,
			Dateline: in.dateline, Body: in.body, Priority: in.priority,
			RubricID: in.rubricID, Status: in.status,
			PublishedAt: nullableTime(in.publishedAt),
			ImagePath:   in.imagePath, ImageAlt: in.imageAlt,
		})
		if err != nil {
			serverError(w, r, err)
			return
		}
		savedID, savedSlug = updated.ID, updated.Slug
	}

	if wantsHTML(r) {
		http.Redirect(w, r, s.editorialURL(savedID)+"?sohraneno=1", http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": savedID, "slug": savedSlug})
}

func (s *Server) adminDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Непонятно, какой материал снимать.")
		return
	}

	if _, err := s.q.DeleteArticle(r.Context(), id); err != nil && !isNoRows(err) {
		serverError(w, r, err)
		return
	}

	if wantsHTML(r) {
		http.Redirect(w, r, strings.TrimRight(s.cfg.SiteURL, "/")+"/redakciya", http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// adminFail возвращает редактора к форме с кодом ошибки — так же, как
// это устроено у комментариев.
func (s *Server) adminFail(w http.ResponseWriter, r *http.Request, status int, code, message string, id int64) {
	if wantsHTML(r) {
		http.Redirect(w, r, s.editorialURL(id)+"?oshibka="+code, http.StatusSeeOther)
		return
	}
	writeError(w, status, message)
}

func (s *Server) editorialURL(id int64) string {
	base := strings.TrimRight(s.cfg.SiteURL, "/") + "/redakciya"
	if id == 0 {
		return base + "/novaya"
	}
	return base + "/" + strconv.FormatInt(id, 10)
}
