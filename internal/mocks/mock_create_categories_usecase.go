package mocks

import (
	reflect "reflect"

	gomock "github.com/golang/mock/gomock"
	domain "github.com/mytheresa/go-hiring-challenge/domain"
)

// MockUCCreateCategories is a mock of UCCreateCategories interface.
type MockUCCreateCategories struct {
	ctrl     *gomock.Controller
	recorder *MockUCCreateCategoriesMockRecorder
}

// MockUCCreateCategoriesMockRecorder is the mock recorder for MockUCCreateCategories.
type MockUCCreateCategoriesMockRecorder struct {
	mock *MockUCCreateCategories
}

// NewMockUCCreateCategories creates a new mock instance.
func NewMockUCCreateCategories(ctrl *gomock.Controller) *MockUCCreateCategories {
	mock := &MockUCCreateCategories{ctrl: ctrl}
	mock.recorder = &MockUCCreateCategoriesMockRecorder{mock}
	return mock
}

// EXPECT returns an object that allows the caller to indicate expected use.
func (m *MockUCCreateCategories) EXPECT() *MockUCCreateCategoriesMockRecorder {
	return m.recorder
}

// Execute mocks base method.
func (m *MockUCCreateCategories) Execute(arg0 *domain.Category) error {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Execute", arg0)
	ret0, _ := ret[0].(error)
	return ret0
}

// Execute indicates an expected call of Execute.
func (mr *MockUCCreateCategoriesMockRecorder) Execute(arg0 interface{}) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Execute", reflect.TypeOf((*MockUCCreateCategories)(nil).Execute), arg0)
}
