package httpapi

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/faustyu/news/backend/internal/store"
)

func encodeRaw(s string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(s))
}

func row(id int64, parent *int64, depth int16, body string) store.ListCommentsByArticleRow {
	return store.ListCommentsByArticleRow{
		ID:         id,
		ParentID:   parent,
		Depth:      depth,
		Body:       body,
		CreatedAt:  pgtype.Timestamptz{Time: time.Unix(id, 0), Valid: true},
		AuthorName: "Кто-то",
	}
}

func ptr(v int64) *int64 { return &v }

func TestCommentTreeBuildsTwoLevels(t *testing.T) {
	tree := commentTree([]store.ListCommentsByArticleRow{
		row(1, nil, 0, "корень"),
		row(2, ptr(1), 1, "ответ на корень"),
		row(3, nil, 0, "второй корень"),
		row(4, ptr(1), 1, "второй ответ"),
	})

	if len(tree) != 2 {
		t.Fatalf("корней: got %d, want 2", len(tree))
	}
	if len(tree[0].Replies) != 2 {
		t.Fatalf("ответов у первого корня: got %d, want 2", len(tree[0].Replies))
	}
	if tree[0].Replies[0].Text != "ответ на корень" || tree[0].Replies[1].Text != "второй ответ" {
		t.Errorf("ответы перепутаны: %+v", tree[0].Replies)
	}
	if len(tree[1].Replies) != 0 {
		t.Errorf("у второго корня появились ответы: %+v", tree[1].Replies)
	}
}

// Модерация сносит корень — разговор под ним не должен исчезнуть с ним вместе.
func TestCommentTreePromotesOrphans(t *testing.T) {
	tree := commentTree([]store.ListCommentsByArticleRow{
		row(2, ptr(1), 1, "ответ на снятый комментарий"),
		row(3, nil, 0, "обычный корень"),
	})

	if len(tree) != 2 {
		t.Fatalf("корней: got %d, want 2 (осиротевший ответ поднимается наверх)", len(tree))
	}
	if tree[0].Text != "ответ на снятый комментарий" {
		t.Errorf("порядок нарушен: %q", tree[0].Text)
	}
}

func TestCommentTreeEmpty(t *testing.T) {
	if got := commentTree(nil); len(got) != 0 {
		t.Fatalf("пустое обсуждение вернуло %d узлов", len(got))
	}
}
