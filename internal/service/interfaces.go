package service

import (
	"context"
	"organizational-structure-api/internal/models"
)

type DepartmentService interface {
	Create(ctx context.Context, req *models.CreateDepartmentRequest) (*models.Department, error)
	GetByID(ctx context.Context, id uint, depth int, includeEmployees bool) (*DepartmentTreeResponse, error)
	Update(ctx context.Context, id uint, req *models.UpdateDepartmentRequest) (*models.Department, error)
	Delete(ctx context.Context, id uint, mode string, reassignToID *uint) error
}

type EmployeeService interface {
	Create(ctx context.Context, departmentID uint, req *models.CreateEmployeeRequest) (*models.Employee, error)
}

type DepartmentTreeResponse struct {
	Department *models.DepartmentResponse `json:"department"`
	Employees  []*models.EmployeeResponse `json:"employees,omitempty"`
	Children   []*DepartmentTreeResponse  `json:"children,omitempty"`
}
