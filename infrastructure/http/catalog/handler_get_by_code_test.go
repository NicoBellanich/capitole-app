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
	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/infrastructure/http/catalog"
	"github.com/mytheresa/go-hiring-challenge/internal/mocks"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
)

func TestHandleGetByCode_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUC := mocks.NewMockGetProductDetails(ctrl)

	req := httptest.NewRequest("GET", "/catalog/PROD001", nil)
	req.SetPathValue("code", "PROD001")
	rec := httptest.NewRecorder()

	// expected
	expectedCode := "PROD001"

	price := decimal.NewFromInt(100)
	varPrice := decimal.Decimal{}

	product := domain.Product{
		ID:    1,
		Code:  "PROD001",
		Price: price,
		Category: domain.Category{
			ID:   10,
			Code: "CLO",
			Name: "Clothing",
		},
		Variants: []domain.Variant{
			{
				ID:    5,
				Name:  "Blue Small",
				SKU:   "SKU123",
				Price: varPrice, // Should adopt parent price
			},
		},
	}

	mockUC.
		EXPECT().
		Execute(expectedCode).
		Return(product, nil)

	handler := catalog.NewCatalogHandler(nil, mockUC, nil)

	handler.HandleGetByCode(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	body := rec.Body.String()

	if !contains(body, `"code":"PROD001"`) {
		t.Fatalf("expected product code in response, got: %s", body)
	}

	if !contains(body, `"category":"CLO"`) {
		t.Fatalf("expected category code in response, got: %s", body)
	}

	if !contains(body, `"sku":"SKU123"`) {
		t.Fatalf("expected variant SKU in response, got: %s", body)
	}
}

func TestHandleGetByCode_CacheHit_ReturnsCachedResponse(t *testing.T) {
	// Arrange: start in-memory Redis and seed cached response
	s, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer s.Close()

	rdb := redis.NewClient(&redis.Options{Addr: s.Addr()})

	code := "PROD001"
	resp := catalog.ResponseGetByCode{
		Product: catalog.Product{
			Code:     code,
			Price:    100,
			Category: "CLO",
			Variants: []catalog.Variant{{
				ProductID: 1,
				Name:      "Blue Small",
				SKU:       "SKU123",
			}},
		},
	}
	b, _ := json.Marshal(resp)
	s.Set("product:"+code, string(b))

	req := httptest.NewRequest("GET", "/catalog/"+code, nil)
	req.SetPathValue("code", code)
	rec := httptest.NewRecorder()

	// Usecase should not be called; pass nil
	h := catalog.NewCatalogHandler(nil, nil, rdb)

	// Act
	h.HandleGetByCode(rec, req)

	// Assert
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	body := rec.Body.String()
	if !contains(body, `"code":"`+code+`"`) {
		t.Fatalf("expected body to contain product code, got: %s", body)
	}
}

func TestHandleGetByCode_CacheMiss_SetsCache(t *testing.T) {
	// Arrange: set TTL env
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

	mockUC := mocks.NewMockGetProductDetails(ctrl)

	code := "PROD123"
	price := decimal.NewFromInt(100)
	product := domain.Product{
		ID:       1,
		Code:     code,
		Price:    price,
		Category: domain.Category{ID: 10, Code: "CLO", Name: "Clothing"},
		Variants: []domain.Variant{{ID: 5, Name: "Blue Small", SKU: "SKU123"}},
	}

	mockUC.EXPECT().Execute(code).Return(product, nil)

	req := httptest.NewRequest("GET", "/catalog/"+code, nil)
	req.SetPathValue("code", code)
	rec := httptest.NewRecorder()

	h := catalog.NewCatalogHandler(nil, mockUC, rdb)

	// Act
	h.HandleGetByCode(rec, req)

	// Assert: response ok
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	// Assert: cache populated with TTL
	key := "product:" + code
	if !s.Exists(key) {
		t.Fatalf("expected key %s to exist in redis", key)
	}
	ttl := s.TTL(key)
	if ttl <= 0 || ttl > 61*time.Second {
		t.Fatalf("expected TTL to be >0 and close to 60s, got %s", ttl)
	}
}

func TestHandleGetByCode_DomainError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUC := mocks.NewMockGetProductDetails(ctrl)

	req := httptest.NewRequest("GET", "/catalog/INVALID", nil)
	req.SetPathValue("code", "INVALID")
	rec := httptest.NewRecorder()

	mockUC.
		EXPECT().
		Execute("INVALID").
		Return(domain.Product{}, domain.ErrProductNotFound)

	handler := catalog.NewCatalogHandler(nil, mockUC, nil)

	handler.HandleGetByCode(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec.Code)
	}
}

func TestHandleGetByCode_InternalError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUC := mocks.NewMockGetProductDetails(ctrl)

	req := httptest.NewRequest("GET", "/catalog/PROD001", nil)
	req.SetPathValue("code", "PROD001")
	rec := httptest.NewRecorder()

	mockUC.
		EXPECT().
		Execute("PROD001").
		Return(domain.Product{}, errors.New("DB failure"))

	handler := catalog.NewCatalogHandler(nil, mockUC, nil)

	handler.HandleGetByCode(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestHandleGetByCode_MapsDTO(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUC := mocks.NewMockGetProductDetails(ctrl)

	price := decimal.NewFromInt(150)

	product := domain.Product{
		ID:    9,
		Code:  "PROD999",
		Price: price,
		Category: domain.Category{
			ID:   3,
			Code: "ACC",
			Name: "Accessories",
		},
		Variants: []domain.Variant{
			{
				ID:    1,
				Name:  "Default",
				SKU:   "SKU999",
				Price: price,
			},
		},
	}

	mockUC.EXPECT().Execute("PROD999").Return(product, nil)

	req := httptest.NewRequest("GET", "/catalog/PROD999", nil)
	req.SetPathValue("code", "PROD999")

	rec := httptest.NewRecorder()

	handler := catalog.NewCatalogHandler(nil, mockUC, nil)

	handler.HandleGetByCode(rec, req)

	json := rec.Body.String()

	if !contains(json, `"code":"PROD999"`) {
		t.Fatalf("expected product code in JSON, got: %s", json)
	}

	if !contains(json, `"sku":"SKU999"`) {
		t.Fatalf("expected variant SKU in JSON, got: %s", json)
	}

	if !contains(json, `"category":"ACC"`) {
		t.Fatalf("expected category name in JSON, got: %s", json)
	}
}
