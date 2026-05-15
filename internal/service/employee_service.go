package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"organizational-structure-api/internal/models"
	"organizational-structure-api/internal/repository"
)

type employeeService struct {
	empRepo  repository.EmployeeRepository
	deptRepo repository.DepartmentRepository
	log      *slog.Logger
}

func NewEmployeeService(empRepo repository.EmployeeRepository, deptRepo repository.DepartmentRepository, log *slog.Logger) EmployeeService {
	return &employeeService{
		empRepo:  empRepo,
		deptRepo: deptRepo,
		log:      log,
	}
}

func validateEmployeeFields(fullName, position string) error {
	if strings.TrimSpace(fullName) == "" || len(strings.TrimSpace(fullName)) > 200 {
		return fmt.Errorf("full_name invalid: %w", ErrInvalidInput)
	}
	if strings.TrimSpace(position) == "" || len(strings.TrimSpace(position)) > 200 {
		return fmt.Errorf("position invalid: %w", ErrInvalidInput)
	}
	return nil
}

func (s *employeeService) Create(ctx context.Context, departmentID uint, req *models.CreateEmployeeRequest) (*models.Employee, error) {
	if err := validateEmployeeFields(req.FullName, req.Position); err != nil {
		return nil, err
	}

	exists, err := s.deptRepo.ExistsByID(ctx, departmentID)
	if err != nil {
		return nil, fmt.Errorf("Create.ExistsByID: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("department not found: %w", ErrNotFound)
	}

	var hiredAt *time.Time
	if req.HiredAt != nil && *req.HiredAt != "" {
		t, err := time.Parse("2006-01-02", *req.HiredAt)
		if err != nil {
			return nil, fmt.Errorf("invalid hired_at format (expected YYYY-MM-DD): %w", ErrInvalidInput)
		}
		hiredAt = &t
	}

	emp := &models.Employee{
		DepartmentID: departmentID,
		FullName:     strings.TrimSpace(req.FullName),
		Position:     strings.TrimSpace(req.Position),
		HiredAt:      hiredAt,
	}

	if err := s.empRepo.Create(ctx, emp); err != nil {
		return nil, fmt.Errorf("Create.repo: %w", err)
	}

	s.log.Info("Employee created",
		slog.Uint64("id", uint64(emp.ID)),
		slog.Uint64("department_id", uint64(emp.DepartmentID)),
		slog.String("full_name", emp.FullName),
	)
	return emp, nil
}
