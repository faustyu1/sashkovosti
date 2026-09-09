package httpapi

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

func isNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func (s *Server) article(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	row, err := s.q.GetArticleBySlug(r.Context(), slug)
	if err != nil {
		if isNoRows(err) {
			writeError(w, http.StatusNotFound, "Материал не найден.")
			return
		}
		serverError(w, r, err)
		return
	}

	comments, err := s.q.ListCommentsByArticle(r.Context(), row.ID)
	if err != nil {
		serverError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, articleDTO{
		Slug:        row.Slug,
		ImagePath:   row.ImagePath,
		ImageAlt:    row.ImageAlt,
		Title:       row.Title,
		Lead:        row.Lead,
		Dateline:    row.Dateline,
		Body:        row.Body,
		Priority:    row.Priority,
		PublishedAt: row.PublishedAt.Time.UTC(),
		Rubric:      rubricDTO{Slug: row.RubricSlug, Title: row.RubricTitle},
		Author:      authorDTO{Name: row.AuthorName, Username: str(row.AuthorUsername)},
		Comments:    commentTree(comments),
	})
}
