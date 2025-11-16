package catalog_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/mytheresa/go-hiring-challenge/application/usecases"
	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/catalog"
	"github.com/mytheresa/go-hiring-challenge/internal/mocks"
	"github.com/shopspring/decimal"
)

func TestHandleGet_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUC := mocks.NewMockListProducts(ctrl)

	// GIVEN → Query params
	req := httptest.NewRequest("GET", "/catalog?offset=5&limit=10&category=Shoes&priceLessThan=100", nil)
	rec := httptest.NewRecorder()

	// Expected params passed to the usecase
	expectedParams := usecases.ListProductsParams{
		OffsetRaw:        "5",
		LimitRaw:         "10",
		Category:         "Shoes",
		PriceLessThanRaw: "100",
	}

	// Fake usecase result
	price, _ := decimal.NewFromString("50.00")
	fakeProduct := domain.Product{
		ID:    1,
		Code:  "PROD001",
		Price: price,
	}

	expectedResult := usecases.ListProductsResult{
		Products: []domain.Product{fakeProduct},
		Total:    1,
	}

	mockUC.
		EXPECT().
		Execute(expectedParams).
		Return(expectedResult, nil)

	handler := catalog.NewCatalogHandler(mockUC)

	// WHEN
	handler.HandleGet(rec, req)

	// THEN
	res := rec.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.StatusCode)
	}
}

func TestHandleGet_DomainError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUC := mocks.NewMockListProducts(ctrl)

	req := httptest.NewRequest("GET", "/catalog?limit=abc", nil)
	rec := httptest.NewRecorder()

	expectedParams := usecases.ListProductsParams{
		OffsetRaw:        "",
		LimitRaw:         "abc",
		Category:         "",
		PriceLessThanRaw: "",
	}

	mockUC.
		EXPECT().
		Execute(expectedParams).
		Return(usecases.ListProductsResult{}, domain.ErrInvalidPagination)

	handler := catalog.NewCatalogHandler(mockUC)

	handler.HandleGet(rec, req)

	res := rec.Result()
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", res.StatusCode)
	}
}

func TestHandleGet_InternalError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUC := mocks.NewMockListProducts(ctrl)

	req := httptest.NewRequest("GET", "/catalog", nil)
	rec := httptest.NewRecorder()

	expectedParams := usecases.ListProductsParams{
		OffsetRaw:        "",
		LimitRaw:         "",
		Category:         "",
		PriceLessThanRaw: "",
	}

	mockUC.
		EXPECT().
		Execute(expectedParams).
		Return(usecases.ListProductsResult{}, errors.New("db failure"))

	handler := catalog.NewCatalogHandler(mockUC)

	handler.HandleGet(rec, req)

	res := rec.Result()
	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", res.StatusCode)
	}
}

func TestHandleGet_MapsProductsDTO(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUC := mocks.NewMockListProducts(ctrl)

	req := httptest.NewRequest("GET", "/catalog", nil)
	rec := httptest.NewRecorder()

	price := decimal.NewFromInt(90)
	fakeProduct := domain.Product{
		ID:    2,
		Code:  "PROD002",
		Price: price,
	}

	expectedParams := usecases.ListProductsParams{}
	expectedResult := usecases.ListProductsResult{
		Products: []domain.Product{fakeProduct},
		Total:    1,
	}

	mockUC.EXPECT().Execute(expectedParams).Return(expectedResult, nil)

	handler := catalog.NewCatalogHandler(mockUC)

	handler.HandleGet(rec, req)

	if rec.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected OK, got %d", rec.Result().StatusCode)
	}

	// Validate response JSON (lo mínimo necesario)
	body := rec.Body.String()
	if !contains(body, "PROD002") {
		t.Fatalf("expected response to include product code PROD002, got %s", body)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (len(substr) == 0 || (len(s) >= len(substr) && (func() bool {
		for i := 0; i <= len(s)-len(substr); i++ {
			if s[i:i+len(substr)] == substr {
				return true
			}
		}
		return false
	}())))
}
