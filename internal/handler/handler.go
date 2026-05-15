package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"organizational-structure-api/internal/service"
)

type contextKey string

const (
	requestIDKey  contextKey = "requestID"
	resourceIDKey contextKey = "resourceID"
)

type Handler struct {
	DeptService service.DepartmentService
	EmpService  service.EmployeeService
	Log         *slog.Logger
}

func RequestIDFromContext(ctx context.Context) string {
	if v := ctx.Value(requestIDKey); v != nil {
		if id, ok := v.(string); ok {
			return id
		}
	}
	return ""
}

func ResourceIDFromContext(ctx context.Context) (uint, bool) {
	if v := ctx.Value(resourceIDKey); v != nil {
		if id, ok := v.(uint); ok {
			return id, true
		}
	}
	return 0, false
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			slog.Error("failed to encode response", slog.String("error", err.Error()))
		}
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func mapServiceError(err error) (int, string) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		return http.StatusNotFound, "not found"
	case errors.Is(err, service.ErrInvalidInput):
		return http.StatusBadRequest, "invalid input data"
	case errors.Is(err, service.ErrNameNotUnique):
		return http.StatusConflict, "department name already exists"
	case errors.Is(err, service.ErrCycleDetected):
		return http.StatusConflict, "department cycle detected"
	case errors.Is(err, service.ErrSelfReference):
		return http.StatusBadRequest, "department cannot be its own parent"
	case errors.Is(err, service.ErrInvalidDepth):
		return http.StatusBadRequest, "depth must be between 1 and 5"
	case errors.Is(err, service.ErrReassignTargetRequired):
		return http.StatusBadRequest, "reassign_to_department_id is required"
	case errors.Is(err, service.ErrReassignTargetInvalid):
		return http.StatusBadRequest, "invalid reassign target"
	default:
		slog.Error("unexpected service error", slog.String("error", err.Error()))
		return http.StatusInternalServerError, "internal server error"
	}
}

func parseUintParam(s string) (uint, error) {
	id, err := strconv.ParseUint(s, 10, 32)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("invalid id: %w", err)
	}
	return uint(id), nil
}

func parseQueryBool(r *http.Request, key string, defaultVal bool) bool {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultVal
	}
	b, err := strconv.ParseBool(value)
	if err != nil {
		return defaultVal
	}
	return b
}

func parseQueryInt(r *http.Request, key string, min, max, defaultVal int) (int, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return defaultVal, nil
	}
	i, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	if i < min || i > max {
		return 0, fmt.Errorf("%s must be between %d and %d", key, min, max)
	}
	return i, nil
}

func decodeJSONBody(r *http.Request, data any) error {
	defer r.Body.Close()

	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(data); err != nil {
		var syntaxError *json.SyntaxError
		var unmarshal *json.UnmarshalTypeError
		switch {
		case errors.As(err, &syntaxError):
			return fmt.Errorf("request body contains malformed JSON: %w", service.ErrInvalidInput)
		case errors.As(err, &unmarshal):
			return fmt.Errorf("request body contains invalid type for field %q: %w", unmarshal.Field, service.ErrInvalidInput)
		case strings.HasPrefix(err.Error(), "json: unknown field"):
			return fmt.Errorf("request body contains unknown field: %w", service.ErrInvalidInput)
		case err.Error() == "http: request body too large":
			return fmt.Errorf("request body too large: %w", service.ErrInvalidInput)
		default:
			return fmt.Errorf("failed to parse request body: %w", service.ErrInvalidInput)
		}
	}
	return nil
}
