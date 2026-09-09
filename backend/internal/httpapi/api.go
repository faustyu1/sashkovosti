// Package httpapi — публичное API издания: лента, рубрики, материал с обсуждением.
package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/faustyu/news/backend/internal/config"
	"github.com/faustyu/news/backend/internal/media"
	"github.com/faustyu/news/backend/internal/store"
)

const (
	defaultLimit = 30
	maxLimit     = 100
)

type Server struct {
	cfg   config.Config
	pool  *pgxpool.Pool
	q     *store.Queries
	media *media.Store
}

// New собирает роутер. Хранилище обложек создаётся здесь же: без него
// редакция не сможет сохранить материал с картинкой, и лучше узнать
// об этом при старте, чем в момент публикации.
func New(cfg config.Config, pool *pgxpool.Pool) (http.Handler, error) {
	files, err := media.New(cfg.MediaDir)
	if err != nil {
		return nil, err
	}

	s := &Server{cfg: cfg, pool: pool, q: store.New(pool), media: files}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(requestLog)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(15 * time.Second))
	r.Use(cors(cfg.CORSOrigins))

	r.Get("/healthz", s.health)
	r.Get("/readyz", s.ready)

	// Обложки. На сервере их раздаёт nginx, но в разработке и при простой
	// установке достаточно самого процесса.
	r.Handle("/media/*", http.StripPrefix("/media/",
		staticFiles(http.Dir(files.Dir()))))

	r.Route("/api/v1", func(r chi.Router) {
		// Читателя опознаём на всех маршрутах: лента открыта всем, но
		// странице нужно знать, показывать форму ответа или предложение войти.
		r.Use(s.withUser)

		r.Get("/rubrics", s.listRubrics)
		r.Get("/feed", s.feed)
		r.Get("/rubrics/{slug}/feed", s.rubricFeed)
		r.Get("/articles/{slug}", s.article)

		r.Get("/me", s.me)
		// Telegram уводит браузер сюда, дописав свои параметры, — потому GET.
		r.Get("/auth/telegram", s.telegramLogin)
		r.Post("/auth/dev", s.devLogin)
		r.Post("/auth/logout", s.logout)

		r.Post("/articles/{slug}/comments", requireReader(s.postComment))
		r.Delete("/comments/{id}", requireEditor(s.deleteComment))
		// HTML-форма не умеет DELETE, а модерация должна работать и без
		// скрипта — поэтому у снятия есть POST-двойник.
		r.Post("/comments/{id}/delete", requireEditor(s.deleteComment))

		// Редакционная часть. Видит черновики и отложенное, поэтому
		// закрыта целиком, а не по отдельным маршрутам.
		r.Route("/admin", func(r chi.Router) {
			r.Get("/articles", requireEditor(s.adminList))
			r.Get("/articles/{id}", requireEditor(s.adminGet))
			r.Post("/articles", requireEditor(s.adminSave))
			r.Post("/articles/{id}", requireEditor(s.adminSave))
			r.Post("/articles/{id}/delete", requireEditor(s.adminDelete))

			r.Get("/rubrics", requireEditor(s.adminRubrics))
			r.Post("/rubrics", requireEditor(s.adminSaveRubric))
			r.Post("/rubrics/{id}", requireEditor(s.adminSaveRubric))
			r.Post("/rubrics/{id}/delete", requireEditor(s.adminDeleteRubric))
		})
	})

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "Такого адреса в API нет.")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusMethodNotAllowed, "Метод здесь не поддерживается.")
	})

	return r, nil
}

// staticFiles отдаёт обложки без листинга каталогов: содержимое папки —
// не то, что стоит показывать наружу.
func staticFiles(root http.FileSystem) http.Handler {
	files := http.FileServer(root)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// После StripPrefix корень приходит пустой строкой, вложенные
		// каталоги — со слешем на конце. Оба случая означают запрос листинга.
		if r.URL.Path == "" || r.URL.Path == "/" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		// Имя файла случайное и не переиспользуется, поэтому кешировать
		// можно навсегда.
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		files.ServeHTTP(w, r)
	})
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "site": s.cfg.SiteName})
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := s.pool.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "База недоступна.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// limitFrom читает ?limit= и держит его в разумных границах.
func limitFrom(r *http.Request) int32 {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return defaultLimit
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return defaultLimit
	}
	if n > maxLimit {
		return maxLimit
	}
	return int32(n)
}
