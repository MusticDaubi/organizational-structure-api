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

func TestEmployeeService_Create(t *testing.T) {
	tests := []struct {
		name        string
		deptID      uint
		req         *models.CreateEmployeeRequest
		setupMocks  func(*MockDepartmentRepository, *MockEmployeeRepository)
		expectedErr error
	}{
		{
			name:   "success",
			deptID: 1,
			req:    &models.CreateEmployeeRequest{FullName: "Alice", Position: "Dev", HiredAt: stringPtr("2024-01-15")},
			setupMocks: func(d *MockDepartmentRepository, e *MockEmployeeRepository) {
				d.On("ExistsByID", mock.Anything, uint(1)).Return(true, nil)
				e.On("Create", mock.Anything, mock.Anything).Return(nil)
			},
			expectedErr: nil,
		},
		{
			name:        "error_empty_name",
			deptID:      1,
			req:         &models.CreateEmployeeRequest{FullName: "  ", Position: "Dev"},
			setupMocks:  func(d *MockDepartmentRepository, e *MockEmployeeRepository) {},
			expectedErr: service.ErrInvalidInput,
		},
		{
			name:   "error_dept_not_found",
			deptID: 999,
			req:    &models.CreateEmployeeRequest{FullName: "Alice", Position: "Dev"},
			setupMocks: func(d *MockDepartmentRepository, e *MockEmployeeRepository) {
				d.On("ExistsByID", mock.Anything, uint(999)).Return(false, nil)
			},
			expectedErr: service.ErrNotFound,
		},
		{
			name:   "error_invalid_date",
			deptID: 1,
			req:    &models.CreateEmployeeRequest{FullName: "Alice", Position: "Dev", HiredAt: stringPtr("invalid")},
			setupMocks: func(d *MockDepartmentRepository, e *MockEmployeeRepository) {
				d.On("ExistsByID", mock.Anything, uint(1)).Return(true, nil)
			},
			expectedErr: service.ErrInvalidInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDept := new(MockDepartmentRepository)
			mockEmp := new(MockEmployeeRepository)
			tt.setupMocks(mockDept, mockEmp)

			svc := service.NewEmployeeService(mockEmp, mockDept, testutil.NewTestLogger())
			_, err := svc.Create(context.Background(), tt.deptID, tt.req)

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
