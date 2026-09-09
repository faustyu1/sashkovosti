package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/faustyu/news/backend/internal/store"
)

type adminRubricDTO struct {
	ID           int64  `json:"id"`
	Slug         string `json:"slug"`
	Title        string `json:"title"`
	Scope        string `json:"scope"`
	Position     int32  `json:"position"`
	ArticleCount int32  `json:"articleCount"`
}

func (s *Server) adminRubrics(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListRubricsWithCounts(r.Context())
	if err != nil {
		serverError(w, r, err)
		return
	}

	items := make([]adminRubricDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, adminRubricDTO{
			ID: row.ID, Slug: row.Slug, Title: row.Title, Scope: row.Scope,
			Position: row.Position, ArticleCount: row.ArticleCount,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// rubricInput разбирает форму рубрики.
type rubricInput struct {
	slug     string
	title    string
	scope    string
	position int32
}

func parseRubricForm(r *http.Request) (rubricInput, error) {
	if err := r.ParseForm(); err != nil {
		return rubricInput{}, bad("forma", "Форма не разобрана.")
	}

	in := rubricInput{
		title: strings.TrimSpace(r.FormValue("title")),
		scope: strings.TrimSpace(r.FormValue("scope")),
	}
	if in.title == "" {
		return in, bad("nazvanie", "У рубрики должно быть название.")
	}

	in.slug = slugify(r.FormValue("slug"))
	if in.slug == "" {
		in.slug = slugify(in.title)
	}
	if in.slug == "" {
		return in, bad("adres", "Не получилось составить адрес рубрики. Задайте его вручную.")
	}

	if raw := strings.TrimSpace(r.FormValue("position")); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return in, bad("poryadok", "Порядок — целое число.")
		}
		in.position = int32(n)
	}
	return in, nil
}

func (s *Server) adminSaveRubric(w http.ResponseWriter, r *http.Request) {
	var id int64
	if raw := chi.URLParam(r, "id"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Непонятно, какую рубрику сохранять.")
			return
		}
		id = parsed
	}

	in, err := parseRubricForm(r)
	if err != nil {
		var problem inputError
		if ok := asInputError(err, &problem); ok {
			s.rubricFail(w, r, http.StatusBadRequest, problem.code, problem.message)
			return
		}
		serverError(w, r, err)
		return
	}

	taken, err := s.q.RubricSlugTaken(r.Context(), store.RubricSlugTakenParams{
		Slug: in.slug, ExcludeID: id,
	})
	if err != nil {
		serverError(w, r, err)
		return
	}
	if taken {
		s.rubricFail(w, r, http.StatusConflict, "zanyat",
			"Адрес «"+in.slug+"» уже занят другой рубрикой.")
		return
	}

	if id == 0 {
		created, err := s.q.CreateRubric(r.Context(), store.CreateRubricParams{
			Slug: in.slug, Title: in.title, Scope: in.scope, Position: in.position,
		})
		if err != nil {
			serverError(w, r, err)
			return
		}
		s.rubricDone(w, r, created.ID, created.Slug)
		return
	}

	updated, err := s.q.UpdateRubric(r.Context(), store.UpdateRubricParams{
		ID: id, Slug: in.slug, Title: in.title, Scope: in.scope, Position: in.position,
	})
	if err != nil {
		if isNoRows(err) {
			writeError(w, http.StatusNotFound, "Рубрика не найдена.")
			return
		}
		serverError(w, r, err)
		return
	}
	s.rubricDone(w, r, updated.ID, updated.Slug)
}

func (s *Server) adminDeleteRubric(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Непонятно, какую рубрику удалять.")
		return
	}

	// Материалы не должны осиротеть. Сказать об этом словами полезнее,
	// чем позволить базе вернуть код нарушения внешнего ключа.
	count, err := s.q.CountArticlesInRubric(r.Context(), id)
	if err != nil {
		serverError(w, r, err)
		return
	}
	if count > 0 {
		s.rubricFail(w, r, http.StatusConflict, "nepusta",
			"В рубрике "+strconv.Itoa(int(count))+" материалов. Перенесите их в другую рубрику, потом удаляйте.")
		return
	}

	if _, err := s.q.DeleteRubric(r.Context(), id); err != nil && !isNoRows(err) {
		serverError(w, r, err)
		return
	}
	s.rubricDone(w, r, id, "")
}

func (s *Server) rubricsURL() string {
	return strings.TrimRight(s.cfg.SiteURL, "/") + "/redakciya/rubriki"
}

func (s *Server) rubricDone(w http.ResponseWriter, r *http.Request, id int64, slug string) {
	if wantsHTML(r) {
		http.Redirect(w, r, s.rubricsURL()+"?sohraneno=1", http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "slug": slug})
}

func (s *Server) rubricFail(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	if wantsHTML(r) {
		http.Redirect(w, r, s.rubricsURL()+"?oshibka="+code, http.StatusSeeOther)
		return
	}
	writeError(w, status, message)
}
