package service_test

import (
	"context"
	"testing"

	"organizational-structure-api/internal/models"
	"organizational-structure-api/internal/service"
	"organizational-structure-api/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockDepartmentRepository struct {
	mock.Mock
}

func (m *MockDepartmentRepository) Create(ctx context.Context, dept *models.Department) error {
	args := m.Called(ctx, dept)
	return args.Error(0)
}

func (m *MockDepartmentRepository) GetByID(ctx context.Context, id uint) (*models.Department, error) {
	args := m.Called(ctx, id)
	if v := args.Get(0); v != nil {
		return v.(*models.Department), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockDepartmentRepository) Update(ctx context.Context, dept *models.Department) error {
	args := m.Called(ctx, dept)
	return args.Error(0)
}

func (m *MockDepartmentRepository) Delete(ctx context.Context, id uint) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockDepartmentRepository) ExistsByID(ctx context.Context, id uint) (bool, error) {
	args := m.Called(ctx, id)
	return args.Bool(0), args.Error(1)
}

func (m *MockDepartmentRepository) GetParentChain(ctx context.Context, id uint) ([]uint, error) {
	args := m.Called(ctx, id)
	if v := args.Get(0); v != nil {
		return v.([]uint), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockDepartmentRepository) GetWithTree(ctx context.Context, id uint, depth int, includeEmployees bool) (*models.Department, error) {
	args := m.Called(ctx, id, depth, includeEmployees)
	if v := args.Get(0); v != nil {
		return v.(*models.Department), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockDepartmentRepository) DeleteWithReassign(ctx context.Context, deptID, newDeptID uint) error {
	args := m.Called(ctx, deptID, newDeptID)
	return args.Error(0)
}

type MockEmployeeRepository struct {
	mock.Mock
}

func (m *MockEmployeeRepository) Create(ctx context.Context, emp *models.Employee) error {
	args := m.Called(ctx, emp)
	return args.Error(0)
}

func (m *MockEmployeeRepository) GetByDepartmentID(ctx context.Context, deptID uint) ([]*models.Employee, error) {
	args := m.Called(ctx, deptID)
	if v := args.Get(0); v != nil {
		return v.([]*models.Employee), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockEmployeeRepository) DeleteByDepartmentID(ctx context.Context, deptID uint) error {
	args := m.Called(ctx, deptID)
	return args.Error(0)
}

func (m *MockEmployeeRepository) ReassignToDepartment(ctx context.Context, oldDeptID, newDeptID uint) (int64, error) {
	args := m.Called(ctx, oldDeptID, newDeptID)
	return args.Get(0).(int64), args.Error(1)
}

func uintPtr(v uint) *uint       { return &v }
func stringPtr(v string) *string { return &v }

func TestDepartmentService_Create(t *testing.T) {
	tests := []struct {
		name        string
		req         *models.CreateDepartmentRequest
		setupMocks  func(*MockDepartmentRepository)
		expectedErr error
	}{
		{
			name: "success_create_root",
			req:  &models.CreateDepartmentRequest{Name: "Engineering"},
			setupMocks: func(m *MockDepartmentRepository) {
				m.On("Create", mock.Anything, mock.MatchedBy(func(d *models.Department) bool {
					return d.Name == "Engineering" && d.ParentID == nil
				})).Return(nil)
			},
			expectedErr: nil,
		},
		{
			name:        "error_empty_name",
			req:         &models.CreateDepartmentRequest{Name: "  "},
			setupMocks:  func(m *MockDepartmentRepository) {},
			expectedErr: service.ErrInvalidInput,
		},
		{
			name: "error_parent_not_found",
			req:  &models.CreateDepartmentRequest{Name: "Backend", ParentID: uintPtr(999)},
			setupMocks: func(m *MockDepartmentRepository) {
				m.On("ExistsByID", mock.Anything, uint(999)).Return(false, nil)
			},
			expectedErr: service.ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDept := new(MockDepartmentRepository)
			mockEmp := new(MockEmployeeRepository)
			tt.setupMocks(mockDept)

			svc := service.NewDepartmentService(mockDept, mockEmp, testutil.NewTestLogger())
			_, err := svc.Create(context.Background(), tt.req)

			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
			} else {
				assert.NoError(t, err)
			}
			mockDept.AssertExpectations(t)
		})
	}
}

func TestDepartmentService_Update(t *testing.T) {
	existing := &models.Department{ID: 1, Name: "Old"}
	tests := []struct {
		name        string
		id          uint
		req         *models.UpdateDepartmentRequest
		setupMocks  func(*MockDepartmentRepository)
		expectedErr error
	}{
		{
			name: "success_rename",
			id:   1,
			req:  &models.UpdateDepartmentRequest{Name: stringPtr("New")},
			setupMocks: func(m *MockDepartmentRepository) {
				m.On("GetByID", mock.Anything, uint(1)).Return(existing, nil)
				m.On("Update", mock.Anything, mock.Anything).Return(nil)
			},
			expectedErr: nil,
		},
		{
			name: "error_self_reference",
			id:   1,
			req:  &models.UpdateDepartmentRequest{ParentID: uintPtr(1)},
			setupMocks: func(m *MockDepartmentRepository) {
				m.On("GetByID", mock.Anything, uint(1)).Return(existing, nil)
			},
			expectedErr: service.ErrSelfReference,
		},
		{
			name: "error_cycle",
			id:   1,
			req:  &models.UpdateDepartmentRequest{ParentID: uintPtr(2)},
			setupMocks: func(m *MockDepartmentRepository) {
				m.On("GetByID", mock.Anything, uint(1)).Return(existing, nil)
				m.On("ExistsByID", mock.Anything, uint(2)).Return(true, nil)
				m.On("GetParentChain", mock.Anything, uint(2)).Return([]uint{1}, nil)
			},
			expectedErr: service.ErrCycleDetected,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDept := new(MockDepartmentRepository)
			mockEmp := new(MockEmployeeRepository)
			tt.setupMocks(mockDept)

			svc := service.NewDepartmentService(mockDept, mockEmp, testutil.NewTestLogger())
			_, err := svc.Update(context.Background(), tt.id, tt.req)

			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
			} else {
				assert.NoError(t, err)
			}
			mockDept.AssertExpectations(t)
		})
	}
}

func TestDepartmentService_Delete(t *testing.T) {
	existing := &models.Department{ID: 1, Name: "Test"}
	tests := []struct {
		name         string
		id           uint
		mode         string
		reassignToID *uint
		setupMocks   func(*MockDepartmentRepository, *MockEmployeeRepository)
		expectedErr  error
	}{
		{
			name: "success_cascade",
			id:   1, mode: "cascade",
			setupMocks: func(m *MockDepartmentRepository, e *MockEmployeeRepository) {
				m.On("GetByID", mock.Anything, uint(1)).Return(existing, nil)
				m.On("Delete", mock.Anything, uint(1)).Return(nil)
			},
			expectedErr: nil,
		},
		{
			name: "success_reassign",
			id:   1, mode: "reassign", reassignToID: uintPtr(2),
			setupMocks: func(m *MockDepartmentRepository, e *MockEmployeeRepository) {
				m.On("GetByID", mock.Anything, uint(1)).Return(existing, nil)
				m.On("ExistsByID", mock.Anything, uint(2)).Return(true, nil)
				m.On("GetParentChain", mock.Anything, uint(2)).Return([]uint{}, nil)
				m.On("DeleteWithReassign", mock.Anything, uint(1), uint(2)).Return(nil)
			},
			expectedErr: nil,
		},
		{
			name: "error_reassign_missing",
			id:   1, mode: "reassign", reassignToID: nil,
			setupMocks: func(m *MockDepartmentRepository, e *MockEmployeeRepository) {
				m.On("GetByID", mock.Anything, uint(1)).Return(existing, nil)
			},
			expectedErr: service.ErrReassignTargetRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDept := new(MockDepartmentRepository)
			mockEmp := new(MockEmployeeRepository)
			tt.setupMocks(mockDept, mockEmp)

			svc := service.NewDepartmentService(mockDept, mockEmp, testutil.NewTestLogger())
			err := svc.Delete(context.Background(), tt.id, tt.mode, tt.reassignToID)

			if tt.expectedErr != nil {
				assert.ErrorIs(t, err, tt.expectedErr)
			} else {
				assert.NoError(t, err)
			}
			mockDept.AssertExpectations(t)
			mockEmp.AssertExpectations(t)
		})
	}
}
