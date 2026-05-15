package repository

import (
	"context"
	"errors"
	"fmt"

	"organizational-structure-api/internal/models"

	"gorm.io/gorm"
)

type departmentRepo struct {
	db *gorm.DB
}

func NewDepartmentRepository(db *gorm.DB) DepartmentRepository {
	return &departmentRepo{db: db}
}

func (r *departmentRepo) Create(ctx context.Context, department *models.Department) error {
	return r.db.WithContext(ctx).Create(department).Error
}

func (r *departmentRepo) GetByID(ctx context.Context, id uint) (*models.Department, error) {
	var department models.Department
	err := r.db.WithContext(ctx).First(&department, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("departmentRepo.GetById: %w", err)
	}
	return &department, nil
}

func (r *departmentRepo) Update(ctx context.Context, department *models.Department) error {
	return r.db.WithContext(ctx).Model(&models.Department{}).Where("id = ?", department.ID).Updates(department).Error
}

func (r *departmentRepo) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Department{}, id).Error
}

func (r *departmentRepo) ExistsByID(ctx context.Context, id uint) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Department{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *departmentRepo) GetParentChain(ctx context.Context, id uint) ([]uint, error) {
	var chain []uint
	current := &id
	visited := map[uint]struct{}{}

	for current != nil {
		if _, exists := visited[*current]; exists {
			return nil, errors.New("cycly detected in department tree")
		}
		visited[*current] = struct{}{}

		var department models.Department
		if err := r.db.WithContext(ctx).Select("id", "parent_id").First(&department, *current).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				break
			}
			return nil, err
		}

		if department.ParentID == nil {
			break
		}
		chain = append(chain, *department.ParentID)
		current = department.ParentID
	}
	return chain, nil
}

func (r *departmentRepo) GetWithTree(ctx context.Context, id uint, depth int, includeEmployees bool) (*models.Department, error) {
	if depth < 1 || depth > 5 {
		return nil, fmt.Errorf("depth must be between 1 and 5")
	}

	query := r.db.WithContext(ctx)

	if includeEmployees {
		query = query.Preload("Employees", func(db *gorm.DB) *gorm.DB {
			return db.Order("full_name ASC")
		})
	}

	for i := 1; i < depth; i++ {
		var path string
		for j := 0; j < i; j++ {
			if j == 0 {
				path = "Children"
			} else {
				path += ".Children"
			}
		}
		query = query.Preload(path, func(db *gorm.DB) *gorm.DB {
			if includeEmployees {
				db = db.Preload("Employees", func(db *gorm.DB) *gorm.DB {
					return db.Order("full_name ASC")
				})
			}
			return db.Order("name ASC")
		})
	}

	var dept models.Department
	err := query.First(&dept, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("departmentRepo.GetWithTree: %w", err)
	}
	return &dept, nil
}

func (r *departmentRepo) DeleteWithReassign(ctx context.Context, deptID, newDeptID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		result := tx.WithContext(ctx).
			Model(&models.Employee{}).
			Where("department_id = ?", deptID).
			Update("department_id", newDeptID)
		if result.Error != nil {
			return result.Error
		}

		if err := tx.WithContext(ctx).Delete(&models.Department{}, deptID).Error; err != nil {
			return err
		}

		return nil
	})
}
