package httpapi

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/faustyu/news/backend/internal/store"
)

// Формы ответов повторяют типы фронтенда (web/src/data/types.ts):
// подключение живого API не должно менять компоненты.
//
// Время всегда отдаётся в UTC: часовой пояс сервера — его личное дело,
// а лента показывает московское время и считает его сама.

type rubricDTO struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Scope string `json:"scope,omitempty"`
}

type authorDTO struct {
	Name     string  `json:"name"`
	Username string  `json:"username,omitempty"`
	PhotoUrl *string `json:"photoUrl,omitempty"`
}

type feedItemDTO struct {
	Slug         string    `json:"slug"`
	Title        string    `json:"title"`
	Lead         *string   `json:"lead,omitempty"`
	Priority     int16     `json:"priority"`
	PublishedAt  time.Time `json:"publishedAt"`
	Rubric       rubricDTO `json:"rubric"`
	Author       authorDTO `json:"author"`
	CommentCount int32     `json:"commentCount"`
}

type feedDTO struct {
	Items []feedItemDTO `json:"items"`
	// Курсор следующей страницы. Пусто — лента кончилась.
	Next string `json:"next,omitempty"`
}

type commentDTO struct {
	ID      int64        `json:"id"`
	Author  authorDTO    `json:"author"`
	Text    string       `json:"text"`
	At      time.Time    `json:"at"`
	Replies []commentDTO `json:"replies,omitempty"`
}

type articleDTO struct {
	Slug        string       `json:"slug"`
	ImagePath   *string      `json:"imagePath,omitempty"`
	ImageAlt    string       `json:"imageAlt,omitempty"`
	Title       string       `json:"title"`
	Lead        *string      `json:"lead,omitempty"`
	Dateline    string       `json:"dateline"`
	Body        []string     `json:"body"`
	Priority    int16        `json:"priority"`
	PublishedAt time.Time    `json:"publishedAt"`
	Rubric      rubricDTO    `json:"rubric"`
	Author      authorDTO    `json:"author"`
	Comments    []commentDTO `json:"comments"`
}

// Кто читает. Страница спрашивает это до того, как решит,
// показывать форму ответа или предложение войти.
type meUserDTO struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username,omitempty"`
	IsEditor bool   `json:"isEditor"`
}

type meDTO struct {
	User *meUserDTO `json:"user"`
}

func meFrom(id int64, name, username string, isEditor bool) meDTO {
	return meDTO{User: &meUserDTO{ID: id, Name: name, Username: username, IsEditor: isEditor}}
}

// Только что отправленная реплика: страница дорисовывает её на месте,
// не перезагружаясь.
type newCommentDTO struct {
	Comment commentDTO `json:"comment"`
}

func timestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func nullableTime(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return timestamptz(*t)
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func feedItemFromRow(r store.ListFeedRow) feedItemDTO {
	return feedItemDTO{
		Slug:         r.Slug,
		Title:        r.Title,
		Lead:         r.Lead,
		Priority:     r.Priority,
		PublishedAt:  r.PublishedAt.Time.UTC(),
		Rubric:       rubricDTO{Slug: r.RubricSlug, Title: r.RubricTitle},
		Author:       authorDTO{Name: r.AuthorName, Username: str(r.AuthorUsername)},
		CommentCount: r.CommentCount,
	}
}

// ListFeedByRubricRow повторяет ListFeedRow по составу, но это разные типы:
// sqlc генерирует их отдельно, поэтому нужна вторая конверсия.
func feedItemFromRubricRow(r store.ListFeedByRubricRow) feedItemDTO {
	return feedItemDTO{
		Slug:         r.Slug,
		Title:        r.Title,
		Lead:         r.Lead,
		Priority:     r.Priority,
		PublishedAt:  r.PublishedAt.Time.UTC(),
		Rubric:       rubricDTO{Slug: r.RubricSlug, Title: r.RubricTitle},
		Author:       authorDTO{Name: r.AuthorName, Username: str(r.AuthorUsername)},
		CommentCount: r.CommentCount,
	}
}

// commentTree собирает плоский список в два уровня. Порядок внутри уровня —
// тот, в котором пришло из базы: по времени.
func commentTree(rows []store.ListCommentsByArticleRow) []commentDTO {
	roots := make([]commentDTO, 0, len(rows))
	// Индекс корня в roots по его id — ответы кладутся сразу на место.
	at := make(map[int64]int, len(rows))

	for _, row := range rows {
		node := commentDTO{
			ID:     row.ID,
			Author: authorDTO{Name: row.AuthorName, Username: str(row.AuthorUsername), PhotoUrl: row.AuthorPhoto},
			Text:   row.Body,
			At:     row.CreatedAt.Time.UTC(),
		}
		if row.ParentID == nil {
			at[row.ID] = len(roots)
			roots = append(roots, node)
			continue
		}
		i, ok := at[*row.ParentID]
		if !ok {
			// Родитель снят модерацией: ответ поднимается на верхний уровень,
			// чтобы разговор не пропал целиком.
			at[row.ID] = len(roots)
			roots = append(roots, node)
			continue
		}
		roots[i].Replies = append(roots[i].Replies, node)
	}
	return roots
}
