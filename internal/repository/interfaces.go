package repository

import (
	"context"

	"organizational-structure-api/internal/models"
)

type DepartmentRepository interface {
	Create(ctx context.Context, department *models.Department) error
	GetByID(ctx context.Context, id uint) (*models.Department, error)
	Update(ctx context.Context, department *models.Department) error
	Delete(ctx context.Context, id uint) error
	ExistsByID(ctx context.Context, id uint) (bool, error)
	GetParentChain(ctx context.Context, id uint) ([]uint, error)
	GetWithTree(ctx context.Context, id uint, depth int, includeEmployees bool) (*models.Department, error)
	DeleteWithReassign(ctx context.Context, deptID, newDeptID uint) error
}

type EmployeeRepository interface {
	Create(ctx context.Context, emp *models.Employee) error
	GetByDepartmentID(ctx context.Context, deptID uint) ([]*models.Employee, error)
	DeleteByDepartmentID(ctx context.Context, deptID uint) error
}
