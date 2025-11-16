package mocks

import (
	reflect "reflect"

	gomock "github.com/golang/mock/gomock"
	domain "github.com/mytheresa/go-hiring-challenge/domain"
)

// MockGetProductDetails is a mock of GetProductDetails interface.
type MockGetProductDetails struct {
	ctrl     *gomock.Controller
	recorder *MockGetProductDetailsMockRecorder
}

// MockGetProductDetailsMockRecorder is the mock recorder for MockGetProductDetails.
type MockGetProductDetailsMockRecorder struct {
	mock *MockGetProductDetails
}

// NewMockGetProductDetails creates a new mock instance.
func NewMockGetProductDetails(ctrl *gomock.Controller) *MockGetProductDetails {
	mock := &MockGetProductDetails{ctrl: ctrl}
	mock.recorder = &MockGetProductDetailsMockRecorder{mock}
	return mock
}

// EXPECT returns an object that allows the caller to indicate expected use.
func (m *MockGetProductDetails) EXPECT() *MockGetProductDetailsMockRecorder {
	return m.recorder
}

// Execute mocks base method.
func (m *MockGetProductDetails) Execute(code string) (domain.Product, error) {
	m.ctrl.T.Helper()
	ret := m.ctrl.Call(m, "Execute", code)
	ret0, _ := ret[0].(domain.Product)
	ret1, _ := ret[1].(error)
	return ret0, ret1
}

// Execute indicates an expected call of Execute.
func (mr *MockGetProductDetailsMockRecorder) Execute(code interface{}) *gomock.Call {
	mr.mock.ctrl.T.Helper()
	return mr.mock.ctrl.RecordCallWithMethodType(mr.mock, "Execute", reflect.TypeOf((*MockGetProductDetails)(nil).Execute), code)
}
