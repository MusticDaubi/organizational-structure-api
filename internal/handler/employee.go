package handler

import (
	"log/slog"
	"net/http"
	"time"

	"organizational-structure-api/internal/models"
)

// CreateEmployee godoc
// @Summary Create employee in department
// @Description Создаёт нового сотрудника в указанном подразделении
// @Tags employees
// @Accept json
// @Produce json
// @Param id path uint true "Department ID"
// @Param request body models.CreateEmployeeRequest true "Employee data"
// @Success 201 {object} models.Employee
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Router /departments/{id}/employees/ [post]
func (h *Handler) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	deptID, ok := ResourceIDFromContext(r.Context())
	if !ok {
		h.Log.Error("department_id missing in context",
			slog.String("request_id", RequestIDFromContext(r.Context())),
		)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	var req models.CreateEmployeeRequest
	if err := decodeJSONBody(r, &req); err != nil {
		status, msg := mapServiceError(err)
		writeError(w, status, msg)
		return
	}

	if req.FullName == "" || req.Position == "" {
		writeError(w, http.StatusBadRequest, "Full name and position are required")
		return
	}

	if req.HiredAt != nil && *req.HiredAt != "" {
		if _, err := time.Parse("2006-01-02", *req.HiredAt); err != nil {
			writeError(w, http.StatusBadRequest, "hired_at must be in YYYY-MM-DD format")
			return
		}
	}

	emp, err := h.EmpService.Create(r.Context(), deptID, &req)
	if err != nil {
		status, msg := mapServiceError(err)
		writeError(w, status, msg)
		return
	}

	h.Log.Info("Employee created", slog.String("request_id", RequestIDFromContext(r.Context())), slog.Uint64("id", uint64(emp.ID)))
	writeJSON(w, http.StatusCreated, emp)
}
