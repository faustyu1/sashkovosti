package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/faustyu/news/backend/internal/auth"
	"github.com/faustyu/news/backend/internal/store"
	"github.com/faustyu/news/backend/internal/telegram"
)

type contextKey int

const userKey contextKey = iota

// withUser опознаёт читателя, если он представился, и пропускает дальше
// в любом случае: лента и материалы открыты всем.
func (s *Server) withUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := auth.TokenFromRequest(r)
		if token == "" {
			next.ServeHTTP(w, r)
			return
		}

		user, err := s.q.GetUserBySession(r.Context(), auth.HashToken(token))
		if err != nil {
			// Сессия протухла или её снесли — просто идём как аноним.
			// Cookie не чистим: это GET, а он не должен менять состояние.
			next.ServeHTTP(w, r)
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey, &user)))
	})
}

func userFrom(ctx context.Context) *store.GetUserBySessionRow {
	user, _ := ctx.Value(userKey).(*store.GetUserBySessionRow)
	return user
}

// requireReader пускает дальше только вошедшего и не забаненного.
func requireReader(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user := userFrom(r.Context())
		if user == nil {
			writeError(w, http.StatusUnauthorized, "Войдите через Telegram, чтобы участвовать в обсуждении.")
			return
		}
		if user.IsBanned {
			writeError(w, http.StatusForbidden, "Доступ к обсуждениям закрыт.")
			return
		}
		next(w, r)
	}
}

func requireEditor(next http.HandlerFunc) http.HandlerFunc {
	return requireReader(func(w http.ResponseWriter, r *http.Request) {
		if !userFrom(r.Context()).IsEditor {
			writeError(w, http.StatusForbidden, "Это может только редакция.")
			return
		}
		next(w, r)
	})
}

// wantsHTML отличает обычную отправку формы от запроса из скрипта.
// Форма без JavaScript должна получить редирект обратно на страницу,
// а не JSON на весь экран.
func wantsHTML(r *http.Request) bool {
	accept := r.Header.Get("Accept")
	return strings.Contains(accept, "text/html") && !strings.Contains(accept, "application/json")
}

// backTo превращает безопасный путь в полный адрес сайта.
//
// В разработке сайт и API живут на разных портах, на сервере — на одном
// домене за nginx. Относительный редирект в первом случае увёл бы читателя
// на порт API, где никакого сайта нет.
func (s *Server) backTo(path string) string {
	return strings.TrimRight(s.cfg.SiteURL, "/") + safeNext(path)
}

// safeNext не даёт увести читателя на чужой сайт после входа.
// Принимается только путь внутри издания.
func safeNext(raw string) string {
	if raw == "" || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") {
		return "/"
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host != "" || parsed.Scheme != "" {
		return "/"
	}
	return parsed.RequestURI()
}

// startSession выдаёт cookie и записывает сессию.
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	token, hash, err := auth.NewToken()
	if err != nil {
		return err
	}

	err = s.q.CreateSession(r.Context(), store.CreateSessionParams{
		TokenHash: hash,
		UserID:    userID,
		UserAgent: truncate(r.UserAgent(), 400),
		ExpiresAt: timestamptz(time.Now().Add(s.cfg.SessionTTL)),
	})
	if err != nil {
		return err
	}

	// Уборка попутно: таблица сессий не растёт бесконечно, а отдельный
	// крон ради неё не нужен.
	if err := s.q.DeleteExpiredSessions(r.Context()); err != nil {
		slog.Warn("не удалось убрать просроченные сессии", "err", err)
	}

	auth.SetCookie(w, token, s.cfg.SessionTTL, s.cfg.CookieSecure)
	return nil
}

// telegramLogin принимает возврат от Telegram Login Widget.
// Виджет уводит браузер на этот адрес, дописав к нему свои параметры,
// поэтому это GET, а не POST.
func (s *Server) telegramLogin(w http.ResponseWriter, r *http.Request) {
	next := r.URL.Query().Get("next")

	tgUser, err := telegram.Verify(r.URL.Query(), s.cfg.TelegramBotToken, time.Now())
	if err != nil {
		switch {
		case errors.Is(err, telegram.ErrNotEnabled):
			writeError(w, http.StatusNotImplemented, "Вход через Telegram пока не настроен.")
		case errors.Is(err, telegram.ErrStale):
			writeError(w, http.StatusUnauthorized, "Ссылка входа устарела. Нажмите «Войти» ещё раз.")
		default:
			slog.Warn("вход через Telegram отклонён", "err", err)
			writeError(w, http.StatusUnauthorized, "Данные входа не подтвердились.")
		}
		return
	}

	user, err := s.q.UpsertTelegramUser(r.Context(), store.UpsertTelegramUserParams{
		TelegramID:  &tgUser.ID,
		Username:    optional(tgUser.Username),
		DisplayName: tgUser.DisplayName(),
		PhotoUrl:    optional(tgUser.PhotoURL),
	})
	if err != nil {
		serverError(w, r, err)
		return
	}

	if err := s.startSession(w, r, user.ID); err != nil {
		serverError(w, r, err)
		return
	}

	http.Redirect(w, r, s.backTo(next), http.StatusSeeOther)
}

// devLogin — вход без Telegram для локальной разработки.
// Включается только DEV_LOGIN=true и запрещён при https в SITE_URL.
func (s *Server) devLogin(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.DevLogin {
		writeError(w, http.StatusNotFound, "Такого адреса в API нет.")
		return
	}

	if err := r.ParseForm(); err != nil {
		writeError(w, http.StatusBadRequest, "Форма не разобрана.")
		return
	}

	username := strings.TrimSpace(r.FormValue("username"))
	if username == "" {
		username = "sashka"
	}
	// Фиктивный telegram_id из логина: один и тот же логин — один человек.
	var id int64
	for _, ch := range username {
		id = id*31 + int64(ch)
	}
	if id < 0 {
		id = -id
	}

	user, err := s.q.UpsertTelegramUser(r.Context(), store.UpsertTelegramUserParams{
		TelegramID:  &id,
		Username:    optional(username),
		DisplayName: strings.ToUpper(username[:1]) + username[1:],
	})
	if err != nil {
		serverError(w, r, err)
		return
	}

	// Права редактора тоже нужны локально — иначе не проверить ни модерацию,
	// ни будущую админку. Отдельного риска здесь нет: сам этот вход уже
	// работает без всякой проверки и запрещён при https.
	if r.FormValue("editor") != "" && !user.IsEditor {
		if err := s.q.SetEditor(r.Context(), store.SetEditorParams{ID: user.ID, IsEditor: true}); err != nil {
			serverError(w, r, err)
			return
		}
		user.IsEditor = true
	}

	if err := s.startSession(w, r, user.ID); err != nil {
		serverError(w, r, err)
		return
	}

	slog.Warn("вход без проверки: включён DEV_LOGIN", "username", username)

	if wantsHTML(r) {
		http.Redirect(w, r, s.backTo(r.FormValue("next")), http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, meFrom(user.ID, user.DisplayName, str(user.Username), user.IsEditor))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if token := auth.TokenFromRequest(r); token != "" {
		if err := s.q.DeleteSession(r.Context(), auth.HashToken(token)); err != nil {
			serverError(w, r, err)
			return
		}
	}
	auth.ClearCookie(w, s.cfg.CookieSecure)

	if wantsHTML(r) {
		http.Redirect(w, r, s.backTo(r.FormValue("next")), http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// me отвечает всегда: страница спрашивает, кто читает, ещё до того как
// узнает, вошёл ли кто-нибудь.
func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())
	if user == nil {
		writeJSON(w, http.StatusOK, map[string]any{"user": nil})
		return
	}
	writeJSON(w, http.StatusOK, meFrom(user.ID, user.DisplayName, str(user.Username), user.IsEditor))
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

// optional превращает пустую строку в отсутствующее значение:
// у человека может не быть ни логина, ни аватарки.
func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
