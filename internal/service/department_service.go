package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"organizational-structure-api/internal/models"
	"organizational-structure-api/internal/repository"
)

type departmentService struct {
	deptRepo repository.DepartmentRepository
	empRepo  repository.EmployeeRepository
	log      *slog.Logger
}

func NewDepartmentService(
	deptRepo repository.DepartmentRepository,
	empRepo repository.EmployeeRepository,
	log *slog.Logger,
) DepartmentService {
	return &departmentService{
		deptRepo: deptRepo,
		empRepo:  empRepo,
		log:      log,
	}
}

func validateName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", fmt.Errorf("name cannot be empty: %w", ErrInvalidInput)
	}
	if len(trimmed) > 200 {
		return "", fmt.Errorf("name cannot be longer than 200 characters: %w", ErrInvalidInput)
	}
	return trimmed, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

func (s *departmentService) checkCycle(ctx context.Context, deptID, newParentID uint) error {
	if deptID == newParentID {
		return ErrSelfReference
	}

	chain, err := s.deptRepo.GetParentChain(ctx, newParentID)
	if err != nil {
		return fmt.Errorf("checkCycle.GetParentChain: %w", err)
	}

	for _, id := range chain {
		if id == deptID {
			return ErrCycleDetected
		}
	}
	return nil
}

func (s *departmentService) mapToTreeResponse(dept *models.Department) *DepartmentTreeResponse {
	if dept == nil {
		return nil
	}

	resp := &DepartmentTreeResponse{
		Department: &models.DepartmentResponse{
			ID:        dept.ID,
			Name:      dept.Name,
			ParentID:  dept.ParentID,
			CreatedAt: dept.CreatedAt,
		},
	}

	for _, emp := range dept.Employees {
		resp.Employees = append(resp.Employees, &models.EmployeeResponse{
			ID:        emp.ID,
			FullName:  emp.FullName,
			Position:  emp.Position,
			HiredAt:   emp.HiredAt,
			CreatedAt: emp.CreatedAt,
		})
	}

	for i := range dept.Children {
		childResp := s.mapToTreeResponse(&dept.Children[i])
		if childResp != nil {
			resp.Children = append(resp.Children, childResp)
		}
	}

	return resp
}

func (s *departmentService) Create(ctx context.Context, req *models.CreateDepartmentRequest) (*models.Department, error) {
	name, err := validateName(req.Name)
	if err != nil {
		return nil, err
	}

	if req.ParentID != nil {
		exists, err := s.deptRepo.ExistsByID(ctx, *req.ParentID)
		if err != nil {
			return nil, fmt.Errorf("Create.ExistsByID: %w", err)
		}
		if !exists {
			return nil, fmt.Errorf("parent department not found: %w", ErrNotFound)
		}
	}

	dept := &models.Department{
		Name:     name,
		ParentID: req.ParentID,
	}

	if err = s.deptRepo.Create(ctx, dept); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrNameNotUnique
		}
		return nil, fmt.Errorf("Create.repo: %w", err)
	}

	s.log.Info("Department created", slog.Uint64("id", uint64(dept.ID)), slog.String("name", dept.Name))
	return dept, nil
}

func (s *departmentService) GetByID(ctx context.Context, id uint, depth int, includeEmployees bool) (*DepartmentTreeResponse, error) {
	if depth < 1 || depth > 5 {
		return nil, fmt.Errorf("invalid depth: %w", ErrInvalidDepth)
	}

	dept, err := s.deptRepo.GetWithTree(ctx, id, depth, includeEmployees)
	if err != nil {
		return nil, fmt.Errorf("GetByID.repo: %w", err)
	}
	if dept == nil {
		return nil, ErrNotFound
	}

	return s.mapToTreeResponse(dept), nil
}

func (s *departmentService) Update(ctx context.Context, id uint, req *models.UpdateDepartmentRequest) (*models.Department, error) {
	dept, err := s.deptRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("Update.GetByID: %w", err)
	}
	if dept == nil {
		return nil, ErrNotFound
	}

	if req.Name != nil {
		name, err := validateName(*req.Name)
		if err != nil {
			return nil, err
		}
		dept.Name = name
	}

	if req.ParentID != nil {
		if *req.ParentID == id {
			return nil, ErrSelfReference
		}

		exists, err := s.deptRepo.ExistsByID(ctx, *req.ParentID)
		if err != nil {
			return nil, fmt.Errorf("Update.ExistsByID: %w", err)
		}
		if !exists {
			return nil, fmt.Errorf("new parent not found: %w", ErrNotFound)
		}

		if err = s.checkCycle(ctx, id, *req.ParentID); err != nil {
			return nil, err
		}

		dept.ParentID = req.ParentID
	}

	if err = s.deptRepo.Update(ctx, dept); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrNameNotUnique
		}
		return nil, fmt.Errorf("Update.repo: %w", err)
	}

	s.log.Info("Department updated", slog.Uint64("id", uint64(dept.ID)))
	return dept, nil
}

func (s *departmentService) Delete(ctx context.Context, id uint, mode string, reassignToID *uint) error {
	dept, err := s.deptRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("Delete.GetByID: %w", err)
	}
	if dept == nil {
		return ErrNotFound
	}

	switch mode {
	case "cascade":
		if err := s.deptRepo.Delete(ctx, id); err != nil {
			return fmt.Errorf("Delete.cascade: %w", err)
		}

	case "reassign":
		if reassignToID == nil {
			return ErrReassignTargetRequired
		}
		if *reassignToID == id {
			return ErrReassignTargetInvalid
		}

		exists, err := s.deptRepo.ExistsByID(ctx, *reassignToID)
		if err != nil {
			return fmt.Errorf("Delete.reassign.Exists: %w", err)
		}
		if !exists {
			return fmt.Errorf("reassign target not found: %w", ErrNotFound)
		}

		chain, err := s.deptRepo.GetParentChain(ctx, *reassignToID)
		if err != nil {
			return fmt.Errorf("Delete.reassign.GetParentChain: %w", err)
		}
		for _, cid := range chain {
			if cid == id {
				return ErrCycleDetected
			}
		}

		if err := s.deptRepo.DeleteWithReassign(ctx, id, *reassignToID); err != nil {
			return fmt.Errorf("Delete.reassign: %w", err)
		}

	default:
		return fmt.Errorf("unknown delete mode '%s': %w", mode, ErrInvalidInput)
	}

	s.log.Info("Department deleted", slog.Uint64("id", uint64(id)), slog.String("mode", mode))
	return nil
}
