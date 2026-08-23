// Package httpapi 提供 HTTP 层：路由、JSON 编解码与统一错误响应。
package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"task207-sherdrefit/internal/model"
)

// envelope 统一响应信封。
type envelope struct {
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
	Code  string `json:"code,omitempty"`
}

// writeJSON 输出 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(envelope{Data: data})
}

// writeErr 把错误映射为 HTTP 响应。
func writeErr(w http.ResponseWriter, err error) {
	var appErr *model.AppError
	if errors.As(err, &appErr) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(appErr.Code)
		_ = json.NewEncoder(w).Encode(envelope{Error: appErr.Message, Code: appErr.ErrCode})
		return
	}
	switch {
	case errors.Is(err, model.ErrNotFound):
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(envelope{Error: "resource not found", Code: "not_found"})
	case errors.Is(err, model.ErrConflict):
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(envelope{Error: "resource version conflict", Code: "version_conflict"})
	case errors.Is(err, model.ErrFrozen):
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(envelope{Error: "resource is frozen", Code: "frozen"})
	default:
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(envelope{Error: err.Error(), Code: "internal_error"})
	}
}

// decodeJSON 解析请求体 JSON，失败写入 400 响应。
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeErr(w, model.NewAppError(http.StatusBadRequest, "invalid_json", "invalid request body: "+err.Error(), err))
		return false
	}
	return true
}
