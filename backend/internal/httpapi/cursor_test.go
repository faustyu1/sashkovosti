package httpapi

import (
	"testing"
	"time"
)

func TestCursorRoundTrip(t *testing.T) {
	want := cursor{
		publishedAt: time.Date(2026, 9, 8, 18, 44, 0, 123456789, time.UTC),
		id:          42,
	}

	got, err := decodeCursor(want.encode())
	if err != nil {
		t.Fatalf("декодирование: %v", err)
	}
	if !got.publishedAt.Equal(want.publishedAt) {
		t.Errorf("время: got %v, want %v", got.publishedAt, want.publishedAt)
	}
	if got.id != want.id {
		t.Errorf("id: got %d, want %d", got.id, want.id)
	}
}

func TestCursorRejectsGarbage(t *testing.T) {
	cases := map[string]string{
		"не base64":       "мусор",
		"нет разделителя": "MjAyNg",
		"кривое время":    encodeRaw("вчера|7"),
		"кривой id":       encodeRaw("2026-09-08T18:44:00Z|семь"),
	}

	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := decodeCursor(raw); err == nil {
				t.Fatal("ожидалась ошибка, курсор принят")
			}
		})
	}
}
