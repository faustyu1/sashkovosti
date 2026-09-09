package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/faustyu/news/backend/internal/store"
)

const (
	maxCommentLen = 4000
	rateWindowSec = 60
)

// Коды ошибок для отправки без JavaScript: форма уходит обычным POST,
// браузер возвращается на статью, а страница по коду показывает текст.
// Так сообщение не зависит от того, включён ли скрипт.
const (
	failEmpty   = "pusto"
	failLong    = "dlinno"
	failOften   = "chasto"
	failMissing = "netu"
	failServer  = "sboy"
)

// commentFail отвечает по-разному скрипту и обычной форме, но одинаково
// по существу: что не так и что делать.
func (s *Server) commentFail(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	if wantsHTML(r) {
		back := s.backTo(r.FormValue("next"))
		sep := "?"
		if strings.Contains(back, "?") {
			sep = "&"
		}
		http.Redirect(w, r, back+sep+"oshibka="+code+"#obsuzhdenie", http.StatusSeeOther)
		return
	}
	writeError(w, status, message)
}

func (s *Server) postComment(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())
	slug := chi.URLParam(r, "slug")

	body, parentID, err := commentInput(r)
	if err != nil {
		s.commentFail(w, r, http.StatusBadRequest, failEmpty, err.Error())
		return
	}

	switch {
	case body == "":
		s.commentFail(w, r, http.StatusBadRequest, failEmpty, "Комментарий пустой. Напишите что-нибудь.")
		return
	case len([]rune(body)) > maxCommentLen:
		s.commentFail(w, r, http.StatusBadRequest, failLong,
			"Слишком длинно: не больше "+strconv.Itoa(maxCommentLen)+" знаков.")
		return
	}

	articleID, err := s.q.GetPublishedArticleIDBySlug(r.Context(), slug)
	if err != nil {
		if isNoRows(err) {
			s.commentFail(w, r, http.StatusNotFound, failMissing, "Материал не найден.")
			return
		}
		serverError(w, r, err)
		return
	}

	// Второй уровень — последний. Ответ на ответ прикрепляется к тому же
	// корню, а не создаёт третий уровень.
	var depth int16
	var parent *int64
	if parentID != nil {
		row, err := s.q.GetCommentForReply(r.Context(), *parentID)
		if err != nil || row.ArticleID != articleID || row.DeletedAt.Valid {
			s.commentFail(w, r, http.StatusBadRequest, failMissing,
				"Комментарий, на который вы отвечаете, недоступен.")
			return
		}
		// Отвечают на ответ — реплика встаёт рядом с ним, под общий корень.
		root := row.ID
		if row.Depth == 1 && row.ParentID != nil {
			root = *row.ParentID
		}
		parent = &root
		depth = 1
	}

	recent, err := s.q.CountRecentCommentsByUser(r.Context(), store.CountRecentCommentsByUserParams{
		UserID:        user.ID,
		WindowSeconds: rateWindowSec,
	})
	if err != nil {
		serverError(w, r, err)
		return
	}
	if int(recent) >= s.cfg.CommentsPerMinute {
		s.commentFail(w, r, http.StatusTooManyRequests, failOften,
			"Слишком часто. Подождите минуту и отправьте снова.")
		return
	}

	created, err := s.q.CreateComment(r.Context(), store.CreateCommentParams{
		ArticleID: articleID,
		ParentID:  parent,
		UserID:    user.ID,
		Depth:     depth,
		Body:      body,
	})
	if err != nil {
		serverError(w, r, err)
		return
	}

	if wantsHTML(r) {
		http.Redirect(w, r, s.backTo(r.FormValue("next"))+"#obsuzhdenie", http.StatusSeeOther)
		return
	}

	writeJSON(w, http.StatusCreated, newCommentDTO{Comment: commentDTO{
		ID:     created.ID,
		Author: authorDTO{Name: user.DisplayName, Username: str(user.Username), PhotoUrl: user.PhotoUrl},
		Text:   body,
		At:     created.CreatedAt.Time.UTC(),
	}})
}

// commentInput принимает и форму, и JSON: первое — отправка без скрипта,
// второе — из браузера уже на странице.
func commentInput(r *http.Request) (body string, parentID *int64, err error) {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		var payload struct {
			Text     string `json:"text"`
			ParentID *int64 `json:"parentId"`
		}
		if err := decodeJSON(r, &payload); err != nil {
			return "", nil, err
		}
		return strings.TrimSpace(payload.Text), payload.ParentID, nil
	}

	if err := r.ParseForm(); err != nil {
		return "", nil, errors.New("Форма не разобрана.")
	}
	body = strings.TrimSpace(r.FormValue("text"))

	if raw := r.FormValue("parentId"); raw != "" {
		id, convErr := strconv.ParseInt(raw, 10, 64)
		if convErr != nil {
			return "", nil, errors.New("Непонятно, на что отвечает комментарий.")
		}
		parentID = &id
	}
	return body, parentID, nil
}

// deleteComment — постмодерация. Комментарий гаснет, ветка ответов остаётся.
func (s *Server) deleteComment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Непонятно, какой комментарий снимать.")
		return
	}

	if _, err := s.q.SoftDeleteComment(r.Context(), id); err != nil {
		if isNoRows(err) {
			// Уже снят или не существует — результат тот же, что и требовался.
			writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
			return
		}
		serverError(w, r, err)
		return
	}

	if wantsHTML(r) {
		http.Redirect(w, r, s.backTo(r.FormValue("next"))+"#obsuzhdenie", http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
