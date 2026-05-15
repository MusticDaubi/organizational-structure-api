package handler

import (
	"log/slog"
	"net/http"
	"strings"

	"organizational-structure-api/internal/models"
)

// CreateDepartment godoc
// @Summary Create a new department
// @Tags departments
// @Accept json
// @Produce json
// @Param request body models.CreateDepartmentRequest true "Department data"
// @Success 201 {object} models.Department
// @Failure 400 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /departments/ [post]
func (h *Handler) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	var req models.CreateDepartmentRequest
	if err := decodeJSONBody(r, &req); err != nil {
		status, msg := mapServiceError(err)
		writeError(w, status, msg)
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	dept, err := h.DeptService.Create(r.Context(), &req)
	if err != nil {
		status, msg := mapServiceError(err)
		writeError(w, status, msg)
		return
	}

	h.Log.Info("Department created", slog.String("request_id", RequestIDFromContext(r.Context())), slog.Uint64("id", uint64(dept.ID)))
	writeJSON(w, http.StatusCreated, dept)
}

// GetDepartment godoc
// @Summary Get department with tree
// @Tags departments
// @Produce json
// @Param id path uint true "Department ID"
// @Param depth query int false "Depth of tree (1-5)" default(1)
// @Param include_employees query bool false "Include employees" default(true)
// @Success 200 {object} service.DepartmentTreeResponse
// @Failure 404 {object} map[string]string
// @Router /departments/{id} [get]
func (h *Handler) GetDepartment(w http.ResponseWriter, r *http.Request) {
	id, ok := ResourceIDFromContext(r.Context())
	if !ok {
		h.Log.Error("resource_id missing in context",
			slog.String("request_id", RequestIDFromContext(r.Context())),
		)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	depth, err := parseQueryInt(r, "depth", 1, 5, 1)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	includeEmployees := parseQueryBool(r, "include_employees", true)

	resp, err := h.DeptService.GetByID(r.Context(), id, depth, includeEmployees)
	if err != nil {
		status, msg := mapServiceError(err)
		writeError(w, status, msg)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// UpdateDepartment godoc
// @Summary Update department
// @Description Обновляет имя и/или родительское подразделение
// @Tags departments
// @Accept json
// @Produce json
// @Param id path uint true "Department ID"
// @Param request body models.UpdateDepartmentRequest true "Department data"
// @Success 200 {object} models.Department
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 409 {object} map[string]string
// @Router /departments/{id} [patch]
func (h *Handler) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	id, ok := ResourceIDFromContext(r.Context())
	if !ok {
		h.Log.Error("resource_id missing in context",
			slog.String("request_id", RequestIDFromContext(r.Context())),
		)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	var req models.UpdateDepartmentRequest
	if err := decodeJSONBody(r, &req); err != nil {
		status, msg := mapServiceError(err)
		writeError(w, status, msg)
		return
	}

	if req.Name != nil && *req.Name == "" {
		writeError(w, http.StatusBadRequest, "name cannot be empty")
		return
	}

	dept, err := h.DeptService.Update(r.Context(), id, &req)
	if err != nil {
		status, msg := mapServiceError(err)
		writeError(w, status, msg)
		return
	}

	writeJSON(w, http.StatusOK, dept)
}

// DeleteDepartment godoc
// @Summary Delete a department
// @Description Удаляет подразделение в режиме cascade (с детьми и сотрудниками) или reassign (с переводом сотрудников в другой отдел)
// @Tags departments
// @Accept json
// @Produce json
// @Param id path uint true "Department ID"
// @Param mode query string true "Delete mode: 'cascade' or 'reassign'" Enums(cascade, reassign)
// @Param reassign_to_department_id query uint false "Target department ID for reassign mode (required if mode=reassign)"
// @Success 204 "No Content"
// @Failure 400 {object} map[string]string "Bad Request: invalid mode, missing reassign_to_department_id, or invalid ID"
// @Failure 404 {object} map[string]string "Not Found: department or reassign target not found"
// @Failure 409 {object} map[string]string "Conflict: cycle detected in department tree"
// @Router /departments/{id} [delete]
func (h *Handler) DeleteDepartment(w http.ResponseWriter, r *http.Request) {
	id, ok := ResourceIDFromContext(r.Context())
	if !ok {
		h.Log.Error("resource_id missing in context",
			slog.String("request_id", RequestIDFromContext(r.Context())),
		)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}

	mode := r.URL.Query().Get("mode")
	if mode != "cascade" && mode != "reassign" {
		writeError(w, http.StatusBadRequest, "invalid mode")
		return
	}

	var reassignToID *uint
	if mode == "reassign" {
		val := r.URL.Query().Get("reassign_to_department_id")
		if val == "" {
			writeError(w, http.StatusBadRequest, "reassign_to_department_id is required")
			return
		}
		rid, err := parseUintParam(val)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid reassign_to_department_id")
			return
		}
		reassignToID = &rid
	}

	if err := h.DeptService.Delete(r.Context(), id, mode, reassignToID); err != nil {
		status, msg := mapServiceError(err)
		writeError(w, status, msg)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
