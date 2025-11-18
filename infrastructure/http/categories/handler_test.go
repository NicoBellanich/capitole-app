package categories_test

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/categories"
	"github.com/mytheresa/go-hiring-challenge/internal/mocks"
)

func contains(haystack, needle string) bool {
	return bytes.Contains([]byte(haystack), []byte(needle))
}

func TestHandleList_DomainErrorMapped(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUCList := mocks.NewMockUCListCategories(ctrl)

	handler := categories.NewCategoriesHandler(mockUCList, nil)

	mockUCList.
		EXPECT().
		Execute().
		Return(nil, domain.ErrInvalidPagination)

	req := httptest.NewRequest("GET", "/categories", nil)
	rec := httptest.NewRecorder()

	handler.HandleList(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandleCreate_CategoryAlreadyExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUCCreate := mocks.NewMockUCCreateCategories(ctrl)
	handler := categories.NewCategoriesHandler(nil, mockUCCreate)

	mockUCCreate.
		EXPECT().
		Execute(gomock.Any()).
		Return(domain.ErrCategoryAlreadyExists)

	req := httptest.NewRequest("POST", "/categories", bytes.NewBufferString(`{"code":"ELE","name":"Electronics"}`))
	rec := httptest.NewRecorder()

	handler.HandleCreate(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rec.Code)
	}
}

func TestHandleCreate_MissingCode(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUCCreate := mocks.NewMockUCCreateCategories(ctrl)
	handler := categories.NewCategoriesHandler(nil, mockUCCreate)

	req := httptest.NewRequest("POST", "/categories", bytes.NewBufferString(`{"code":" ","name":"Electronics"}`))
	rec := httptest.NewRecorder()

	handler.HandleCreate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandleCreate_MissingName(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUCCreate := mocks.NewMockUCCreateCategories(ctrl)
	handler := categories.NewCategoriesHandler(nil, mockUCCreate)

	req := httptest.NewRequest("POST", "/categories", bytes.NewBufferString(`{"code":"ELE","name":""}`))
	rec := httptest.NewRecorder()

	handler.HandleCreate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandleList_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUCList := mocks.NewMockUCListCategories(ctrl)

	handler := categories.NewCategoriesHandler(mockUCList, nil)

	expected := []domain.Category{
		{ID: 1, Code: "CLO", Name: "Clothing"},
		{ID: 2, Code: "SHP", Name: "Shoes"},
	}

	mockUCList.
		EXPECT().
		Execute().
		Return(expected, nil)

	req := httptest.NewRequest("GET", "/categories", nil)
	rec := httptest.NewRecorder()

	handler.HandleList(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !contains(body, `"CLO"`) || !contains(body, `"SHP"`) {
		t.Fatalf("expected categories in response, got: %s", body)
	}
}

func TestHandleList_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUCList := mocks.NewMockUCListCategories(ctrl)

	handler := categories.NewCategoriesHandler(mockUCList, nil)

	mockUCList.
		EXPECT().
		Execute().
		Return(nil, errors.New("db error"))

	req := httptest.NewRequest("GET", "/categories", nil)
	rec := httptest.NewRecorder()

	handler.HandleList(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestHandleCreate_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUCCreate := mocks.NewMockUCCreateCategories(ctrl)

	handler := categories.NewCategoriesHandler(nil, mockUCCreate)

	input := `{"code":"ELE","name":"Electronics"}`

	var captured domain.Category

	mockUCCreate.
		EXPECT().
		Execute(gomock.Any()).
		DoAndReturn(func(c *domain.Category) error {
			captured = *c
			return nil
		})

	req := httptest.NewRequest("POST", "/categories", bytes.NewBufferString(input))
	rec := httptest.NewRecorder()

	handler.HandleCreate(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	if captured.Code != "ELE" || captured.Name != "Electronics" {
		t.Fatalf("handler sent wrong input to UC: %+v", captured)
	}

	body := rec.Body.String()

	if !contains(body, `"ELE"`) || !contains(body, `"Electronics"`) {
		t.Fatalf("expected category in response, got: %s", body)
	}
}

func TestHandleCreate_InvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUCCreate := mocks.NewMockUCCreateCategories(ctrl)

	handler := categories.NewCategoriesHandler(nil, mockUCCreate)

	req := httptest.NewRequest("POST", "/categories", bytes.NewBufferString(`{invalid json`))
	rec := httptest.NewRecorder()

	handler.HandleCreate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestHandleCreate_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUCCreate := mocks.NewMockUCCreateCategories(ctrl)

	handler := categories.NewCategoriesHandler(nil, mockUCCreate)

	mockUCCreate.
		EXPECT().
		Execute(gomock.Any()).
		Return(errors.New("insert failed"))

	req := httptest.NewRequest("POST", "/categories", bytes.NewBufferString(`{"code":"X","name":"Y"}`))
	rec := httptest.NewRecorder()

	handler.HandleCreate(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
