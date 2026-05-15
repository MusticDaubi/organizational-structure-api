package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/swaggo/http-swagger"
	_ "organizational-structure-api/docs"
)

func NewRouter(h *Handler, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	mux.HandleFunc("/departments/", func(w http.ResponseWriter, r *http.Request) {
		trimmed := strings.TrimPrefix(r.URL.Path, "/departments/")

		if trimmed == "" || trimmed == "/" {
			if r.Method == http.MethodPost {
				h.CreateDepartment(w, r)
				return
			}
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		parts := strings.SplitN(trimmed, "/", 2)
		idStr := strings.TrimSuffix(parts[0], "/")

		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil || id == 0 {
			writeError(w, http.StatusBadRequest, "invalid department id")
			return
		}
		deptID := uint(id)

		if len(parts) == 2 {
			subPath := strings.Trim(parts[1], "/")
			if r.Method == http.MethodPost && subPath == "employees" {
				ctx := context.WithValue(r.Context(), resourceIDKey, deptID)
				h.CreateEmployee(w, r.WithContext(ctx))
				return
			}
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		if len(parts) == 1 {
			ctx := context.WithValue(r.Context(), resourceIDKey, deptID)
			switch r.Method {
			case http.MethodGet:
				h.GetDepartment(w, r.WithContext(ctx))
			case http.MethodPatch:
				h.UpdateDepartment(w, r.WithContext(ctx))
			case http.MethodDelete:
				h.DeleteDepartment(w, r.WithContext(ctx))
			default:
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

		writeError(w, http.StatusNotFound, "not found")
	})

	handler := RecoveryMiddleware(mux, log)
	handler = RequestLoggingMiddleware(handler, log)

	return handler
}
