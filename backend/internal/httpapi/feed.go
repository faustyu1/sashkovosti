package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/faustyu/news/backend/internal/store"
)

// cursorParams разбирает ?after=. Пустой курсор — начало ленты.
func cursorParams(r *http.Request) (pgtype.Timestamptz, *int64, bool) {
	raw := r.URL.Query().Get("after")
	if raw == "" {
		return pgtype.Timestamptz{}, nil, true
	}
	c, err := decodeCursor(raw)
	if err != nil {
		return pgtype.Timestamptz{}, nil, false
	}
	id := c.id
	return pgtype.Timestamptz{Time: c.publishedAt, Valid: true}, &id, true
}

// Из базы всегда берётся на одну запись больше запрошенного. Лишняя строка
// не отдаётся — она только отвечает на вопрос, есть ли что-то дальше.
// Иначе на последней полной странице клиент получал бы курсор в пустоту
// и ходил за ней ещё раз.
func page(rows int, limit int32) (keep int, hasMore bool) {
	if int32(rows) > limit {
		return int(limit), true
	}
	return rows, false
}

func nextCursor(items []feedItemDTO, ids []int64, hasMore bool) string {
	if !hasMore || len(items) == 0 {
		return ""
	}
	last := len(items) - 1
	return cursor{publishedAt: items[last].PublishedAt, id: ids[last]}.encode()
}

func (s *Server) feed(w http.ResponseWriter, r *http.Request) {
	limit := limitFrom(r)

	before, beforeID, ok := cursorParams(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "Курсор не разобран. Откройте ленту с начала.")
		return
	}

	rows, err := s.q.ListFeed(r.Context(), store.ListFeedParams{
		BeforePublishedAt: before,
		BeforeID:          beforeID,
		Lim:               limit + 1,
	})
	if err != nil {
		serverError(w, r, err)
		return
	}

	keep, hasMore := page(len(rows), limit)
	items := make([]feedItemDTO, 0, keep)
	ids := make([]int64, 0, keep)
	for _, row := range rows[:keep] {
		items = append(items, feedItemFromRow(row))
		ids = append(ids, row.ID)
	}

	writeJSON(w, http.StatusOK, feedDTO{Items: items, Next: nextCursor(items, ids, hasMore)})
}

func (s *Server) rubricFeed(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	limit := limitFrom(r)

	before, beforeID, ok := cursorParams(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "Курсор не разобран. Откройте ленту с начала.")
		return
	}

	// Рубрика проверяется отдельно, чтобы отличить пустую рубрику
	// от несуществующей: это разные ответы для читателя.
	if _, err := s.q.GetRubricBySlug(r.Context(), slug); err != nil {
		if isNoRows(err) {
			writeError(w, http.StatusNotFound, "Такой рубрики нет.")
			return
		}
		serverError(w, r, err)
		return
	}

	rows, err := s.q.ListFeedByRubric(r.Context(), store.ListFeedByRubricParams{
		RubricSlug:        slug,
		BeforePublishedAt: before,
		BeforeID:          beforeID,
		Lim:               limit + 1,
	})
	if err != nil {
		serverError(w, r, err)
		return
	}

	keep, hasMore := page(len(rows), limit)
	items := make([]feedItemDTO, 0, keep)
	ids := make([]int64, 0, keep)
	for _, row := range rows[:keep] {
		items = append(items, feedItemFromRubricRow(row))
		ids = append(ids, row.ID)
	}

	writeJSON(w, http.StatusOK, feedDTO{Items: items, Next: nextCursor(items, ids, hasMore)})
}

func (s *Server) listRubrics(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.ListRubrics(r.Context())
	if err != nil {
		serverError(w, r, err)
		return
	}

	items := make([]rubricDTO, 0, len(rows))
	for _, row := range rows {
		items = append(items, rubricDTO{Slug: row.Slug, Title: row.Title, Scope: row.Scope})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
