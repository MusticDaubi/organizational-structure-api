package repository

import (
	"context"
	"organizational-structure-api/internal/models"

	"gorm.io/gorm"
)

type employeeRepo struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) EmployeeRepository {
	return &employeeRepo{db: db}
}

func (r *employeeRepo) Create(ctx context.Context, employee *models.Employee) error {
	return r.db.WithContext(ctx).Create(employee).Error
}

func (r *employeeRepo) GetByDepartmentID(ctx context.Context, departmentID uint) ([]*models.Employee, error) {
	var employees []*models.Employee
	err := r.db.WithContext(ctx).Where("department_id = ?", departmentID).Order("full_name ASC").Find(&employees).Error
	return employees, err
}

func (r *employeeRepo) DeleteByDepartmentID(ctx context.Context, departmentID uint) error {
	return r.db.WithContext(ctx).Where("department_id = ?", departmentID).Delete(&models.Employee{}).Error
}
