package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

// Ошибки говорят голосом издания: что произошло и что делать.
// Без извинений и без «упс».
type errorBody struct {
	Error string `json:"error"`
}

// Тело запроса ограничено: комментарий длиннее лимита не должен
// доезжать до парсера целиком.
const maxRequestBody = 64 << 10

func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxRequestBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return errors.New("Запрос не разобран.")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("не удалось записать ответ", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorBody{Error: message})
}

func serverError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("внутренняя ошибка",
		"err", err,
		"method", r.Method,
		"path", r.URL.Path,
	)
	writeError(w, http.StatusInternalServerError, "Сбой на стороне издания. Попробуйте ещё раз.")
}
