package catalog_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/golang/mock/gomock"
	"github.com/mytheresa/go-hiring-challenge/application/usecases"
	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/catalog"
	"github.com/mytheresa/go-hiring-challenge/internal/mocks"
	"github.com/redis/go-redis/v9"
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

	handler := catalog.NewCatalogHandler(mockUC, nil, nil)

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

	handler := catalog.NewCatalogHandler(mockUC, nil, nil)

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

	handler := catalog.NewCatalogHandler(mockUC, nil, nil)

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

	handler := catalog.NewCatalogHandler(mockUC, nil, nil)

	handler.HandleGet(rec, req)

	if rec.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected OK, got %d", rec.Result().StatusCode)
	}

	// Validate response JSON
	body := rec.Body.String()
	if !contains(body, "PROD002") {
		t.Fatalf("expected response to include product code PROD002, got %s", body)
	}
}

func TestHandleGet_CacheHit_ReturnsCachedResponse(t *testing.T) {
	// Arrange: use empty params to simplify key
	s, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer s.Close()

	rdb := redis.NewClient(&redis.Options{Addr: s.Addr()})

	resp := catalog.ResponseListProducts{
		Products: []catalog.ListedProduct{{Code: "CACHED", Price: 12.3, Category: "CLO"}},
		Total:    1,
	}
	b, _ := json.Marshal(resp)
	key := "products:list:offset=:limit=:category=:priceLessThan="
	s.Set(key, string(b))

	req := httptest.NewRequest("GET", "/catalog", nil)
	rec := httptest.NewRecorder()

	h := catalog.NewCatalogHandler(nil, nil, rdb)

	// Act
	h.HandleGet(rec, req)

	// Assert
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !contains(rec.Body.String(), "CACHED") {
		t.Fatalf("expected cached product in body, got %s", rec.Body.String())
	}
}

func TestHandleGet_CacheMiss_SetsCache(t *testing.T) {
	os.Setenv("REDIS_TTL_SECS", "60")
	defer os.Unsetenv("REDIS_TTL_SECS")

	s, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer s.Close()

	rdb := redis.NewClient(&redis.Options{Addr: s.Addr()})

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUC := mocks.NewMockListProducts(ctrl)

	req := httptest.NewRequest("GET", "/catalog?offset=1&limit=2&category=CLO&priceLessThan=100", nil)
	rec := httptest.NewRecorder()

	expectedParams := usecases.ListProductsParams{OffsetRaw: "1", LimitRaw: "2", Category: "CLO", PriceLessThanRaw: "100"}
	price := decimal.NewFromInt(10)
	fakeProduct := domain.Product{ID: 1, Code: "X", Price: price, Category: domain.Category{Code: "CLO"}}
	expectedResult := usecases.ListProductsResult{Products: []domain.Product{fakeProduct}, Total: 1}

	mockUC.EXPECT().Execute(expectedParams).Return(expectedResult, nil)

	h := catalog.NewCatalogHandler(mockUC, nil, rdb)

	// Act
	h.HandleGet(rec, req)

	// Assert
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	key := "products:list:offset=1:limit=2:category=CLO:priceLessThan=100"
	if !s.Exists(key) {
		t.Fatalf("expected key to exist: %s", key)
	}
	ttl := s.TTL(key)
	if ttl <= 0 || ttl > 61*time.Second {
		t.Fatalf("expected TTL set near 60s, got %v", ttl)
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
