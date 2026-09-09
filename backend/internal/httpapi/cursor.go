package httpapi

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"
)

// Курсор ленты — непрозрачная строка. Внутри пара (время выхода, id):
// именно по ней идёт keyset-пагинация, устойчивая к новостям,
// вышедшим прямо во время листания.
type cursor struct {
	publishedAt time.Time
	id          int64
}

var errBadCursor = errors.New("курсор не разобран")

func (c cursor) encode() string {
	raw := c.publishedAt.UTC().Format(time.RFC3339Nano) + "|" + strconv.FormatInt(c.id, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(s string) (cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return cursor{}, errBadCursor
	}
	at, idPart, ok := strings.Cut(string(raw), "|")
	if !ok {
		return cursor{}, errBadCursor
	}
	published, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return cursor{}, errBadCursor
	}
	id, err := strconv.ParseInt(idPart, 10, 64)
	if err != nil {
		return cursor{}, errBadCursor
	}
	return cursor{publishedAt: published, id: id}, nil
}
