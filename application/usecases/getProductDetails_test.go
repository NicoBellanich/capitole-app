package usecases_test

import (
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/mytheresa/go-hiring-challenge/application/usecases"
	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/shopspring/decimal"

	"github.com/mytheresa/go-hiring-challenge/internal/mocks"
)

func TestGetProductDetails_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockProductRepository(ctrl)
	uc := usecases.NewGetProductDetails(mockRepo)

	mockRepo.EXPECT().
		FindByCode("PROD999").
		Return(nil, errors.New("not found"))

	_, err := uc.Execute("PROD999")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestGetProductDetails_InheritsParentPrice(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockProductRepository(ctrl)
	uc := usecases.NewGetProductDetails(mockRepo)

	parentPrice := decimal.NewFromInt(120)

	product := &domain.Product{
		Code:  "PROD001",
		Price: parentPrice,
		Variants: []domain.Variant{
			{Price: decimal.Zero},            // should inherit price
			{Price: decimal.NewFromInt(999)}, // should be preserved
		},
	}

	mockRepo.EXPECT().
		FindByCode("PROD001").
		Return(product, nil)

	result, err := uc.Execute("PROD001")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// check inheritance
	if !result.Variants[0].Price.Equal(parentPrice) {
		t.Errorf("expected variant[0] price = %v, got %v", parentPrice, result.Variants[0].Price)
	}

	// check existing price remains unchanged
	if !result.Variants[1].Price.Equal(decimal.NewFromInt(999)) {
		t.Errorf("expected variant[1] original price to remain")
	}
}

func TestGetProductDetails_ReturnsCorrectProduct(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockProductRepository(ctrl)
	uc := usecases.NewGetProductDetails(mockRepo)

	product := &domain.Product{
		Code:     "PROD123",
		Price:    decimal.NewFromInt(50),
		Variants: []domain.Variant{},
	}

	mockRepo.EXPECT().
		FindByCode("PROD123").
		Return(product, nil)

	result, err := uc.Execute("PROD123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Code != "PROD123" {
		t.Errorf("expected code PROD123, got %s", result.Code)
	}
}
