// Package media хранит загруженные обложки на диске.
//
// Каталог общий на издание и задаётся окружением: у каждого сайта свой,
// как и база. Файлы отдаёт nginx, а в разработке — сам Go.
package media

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"
)

// MaxBytes — потолок для обложки. Больше на странице всё равно не нужно,
// а принимать десятки мегабайт значит открыть дверь для забивания диска.
const MaxBytes = 8 << 20

// Тип определяется по содержимому, а не по расширению: имя файла
// присылает браузер, и верить ему нельзя.
var allowed = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

var (
	ErrTooBig  = errors.New("файл больше допустимого")
	ErrBadType = errors.New("это не картинка")
	ErrNoFile  = errors.New("файл не приложен")
)

type Store struct {
	dir string
}

func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("каталог для картинок: %w", err)
	}
	return &Store{dir: dir}, nil
}

// Dir — корень для раздачи файлов.
func (s *Store) Dir() string { return s.dir }

// Save кладёт картинку на диск и возвращает путь для базы, например
// «2026/09/1f3a…​.jpg». Раскладка по годам и месяцам не даёт каталогу
// превратиться в один список из тысяч файлов.
func (s *Store) Save(file multipart.File, header *multipart.FileHeader) (string, error) {
	if header == nil {
		return "", ErrNoFile
	}
	if header.Size > MaxBytes {
		return "", ErrTooBig
	}

	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", err
	}
	head = head[:n]

	ext, ok := allowed[trimParams(http.DetectContentType(head))]
	if !ok {
		return "", ErrBadType
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	name := make([]byte, 16)
	if _, err := rand.Read(name); err != nil {
		return "", err
	}

	now := time.Now()
	rel := path.Join(now.Format("2006"), now.Format("01"), hex.EncodeToString(name)+ext)
	full := filepath.Join(s.dir, filepath.FromSlash(rel))

	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return "", err
	}

	dst, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	// Лимит дублируется здесь: Size из заголовка присылает клиент,
	// и на него нельзя полагаться как на единственную защиту.
	written, err := io.Copy(dst, io.LimitReader(file, MaxBytes+1))
	if err != nil {
		os.Remove(full)
		return "", err
	}
	if written > MaxBytes {
		os.Remove(full)
		return "", ErrTooBig
	}

	return rel, nil
}

func trimParams(contentType string) string {
	for i := 0; i < len(contentType); i++ {
		if contentType[i] == ';' {
			return contentType[:i]
		}
	}
	return contentType
}
