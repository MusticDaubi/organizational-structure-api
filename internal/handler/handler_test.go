package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"organizational-structure-api/internal/models"
	"organizational-structure-api/internal/service"
	"organizational-structure-api/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockDepartmentService struct {
	mock.Mock
}

func (m *MockDepartmentService) Create(ctx context.Context, req *models.CreateDepartmentRequest) (*models.Department, error) {
	args := m.Called(ctx, req)
	if v := args.Get(0); v != nil {
		return v.(*models.Department), args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *MockDepartmentService) GetByID(ctx context.Context, id uint, depth int, includeEmployees bool) (*service.DepartmentTreeResponse, error) {
	args := m.Called(ctx, id, depth, includeEmployees)
	if v := args.Get(0); v != nil {
		return v.(*service.DepartmentTreeResponse), args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *MockDepartmentService) Update(ctx context.Context, id uint, req *models.UpdateDepartmentRequest) (*models.Department, error) {
	args := m.Called(ctx, id, req)
	if v := args.Get(0); v != nil {
		return v.(*models.Department), args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *MockDepartmentService) Delete(ctx context.Context, id uint, mode string, reassignToID *uint) error {
	args := m.Called(ctx, id, mode, reassignToID)
	return args.Error(0)
}

type MockEmployeeService struct {
	mock.Mock
}

func (m *MockEmployeeService) Create(ctx context.Context, deptID uint, req *models.CreateEmployeeRequest) (*models.Employee, error) {
	args := m.Called(ctx, deptID, req)
	if v := args.Get(0); v != nil {
		return v.(*models.Employee), args.Error(1)
	}
	return nil, args.Error(1)
}

func TestHandler_CreateDepartment(t *testing.T) {
	tests := []struct {
		name           string
		body           any
		setupService   func(*MockDepartmentService)
		expectedStatus int
		expectedSubstr string
	}{
		{
			name: "success_201",
			body: models.CreateDepartmentRequest{Name: "Test"},
			setupService: func(m *MockDepartmentService) {
				m.On("Create", mock.Anything, mock.Anything).Return(&models.Department{ID: 1, Name: "Test"}, nil)
			},
			expectedStatus: http.StatusCreated,
			expectedSubstr: `"name":"Test"`,
		},
		{
			name:           "error_invalid_json",
			body:           "not-json",
			setupService:   func(m *MockDepartmentService) {},
			expectedStatus: http.StatusBadRequest,
			expectedSubstr: `"error"`,
		},
		{
			name:           "error_empty_name",
			body:           models.CreateDepartmentRequest{Name: "  "},
			setupService:   func(m *MockDepartmentService) {},
			expectedStatus: http.StatusBadRequest,
			expectedSubstr: `"error"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := new(MockDepartmentService)
			mockEmp := new(MockEmployeeService)
			tt.setupService(mockSvc)

			h := &Handler{
				DeptService: mockSvc,
				EmpService:  mockEmp,
				Log:         testutil.NewTestLogger(),
			}

			var bodyBytes []byte
			if str, ok := tt.body.(string); ok {
				bodyBytes = []byte(str)
			} else {
				bodyBytes, _ = json.Marshal(tt.body)
			}

			req := httptest.NewRequest(http.MethodPost, "/departments/", bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			h.CreateDepartment(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedSubstr)
			mockSvc.AssertExpectations(t)
		})
	}
}

func TestHandler_GetDepartment(t *testing.T) {
	ctx := context.WithValue(context.Background(), resourceIDKey, uint(1))

	mockSvc := new(MockDepartmentService)
	mockSvc.On("GetByID", mock.Anything, uint(1), 2, true).
		Return(&service.DepartmentTreeResponse{
			Department: &models.DepartmentResponse{ID: 1, Name: "Root"},
		}, nil)

	h := &Handler{
		DeptService: mockSvc,
		EmpService:  new(MockEmployeeService),
		Log:         testutil.NewTestLogger(),
	}

	req := httptest.NewRequest(http.MethodGet, "/departments/1?depth=2&include_employees=true", nil).WithContext(ctx)
	w := httptest.NewRecorder()

	h.GetDepartment(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"department"`)
	mockSvc.AssertExpectations(t)
}
