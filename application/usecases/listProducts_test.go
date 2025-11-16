package usecases_test

import (
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/mytheresa/go-hiring-challenge/application/usecases"
	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/internal/mocks"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestListProducts_Execute_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockProductRepository(ctrl)

	uc := usecases.NewListProducts(mockRepo)

	params := usecases.ListProductsParams{
		OffsetRaw:        "0",
		LimitRaw:         "10",
		Category:         "boots",
		PriceLessThanRaw: "100",
	}

	price := decimal.RequireFromString("100")
	category := "boots"

	expectedQuery := domain.ProductQueryParams{
		Offset:        0,
		Limit:         10,
		Category:      &category,
		PriceLessThan: &price,
	}

	expectedProducts := []domain.Product{
		{Code: "0001"},
	}

	mockRepo.
		EXPECT().
		FindPaginatedAndFiltered(expectedQuery).
		Return(expectedProducts, 1, nil)

	result, err := uc.Execute(params)

	assert.NoError(t, err)
	assert.Equal(t, 1, result.Total)
	assert.Len(t, result.Products, 1)
	assert.Equal(t, "0001", result.Products[0].Code)
}

func TestListProducts_Execute_InvalidOffset(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockProductRepository(ctrl)
	uc := usecases.NewListProducts(mockRepo)

	params := usecases.ListProductsParams{
		OffsetRaw: "-1",
	}

	_, err := uc.Execute(params)

	assert.Error(t, err)
	assert.Equal(t, domain.ErrInvalidPagination, err)
}

func TestListProducts_Execute_InvalidLimit(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockProductRepository(ctrl)
	uc := usecases.NewListProducts(mockRepo)

	params := usecases.ListProductsParams{
		LimitRaw: "-50",
	}

	// limit < 1 debería corregir a 1 y no fallar
	mockRepo.
		EXPECT().
		FindPaginatedAndFiltered(gomock.Any()).
		Return([]domain.Product{}, 0, nil)

	_, err := uc.Execute(params)

	assert.NoError(t, err)
}

func TestListProducts_Execute_InvalidPriceLessThan(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockProductRepository(ctrl)
	uc := usecases.NewListProducts(mockRepo)

	params := usecases.ListProductsParams{
		PriceLessThanRaw: "not-a-number",
	}

	_, err := uc.Execute(params)

	assert.Error(t, err)
	assert.Equal(t, domain.ErrInvalidPriceLessThan, err)
}

func TestListProducts_Execute_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockProductRepository(ctrl)
	uc := usecases.NewListProducts(mockRepo)

	params := usecases.ListProductsParams{
		OffsetRaw: "0",
		LimitRaw:  "10",
	}

	mockRepo.
		EXPECT().
		FindPaginatedAndFiltered(gomock.Any()).
		Return(nil, 0, errors.New("db error"))

	_, err := uc.Execute(params)

	assert.Error(t, err)
	assert.Equal(t, "db error", err.Error())
}

func TestListProducts_Execute_InvalidLimitNonNumeric(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockProductRepository(ctrl)
	uc := usecases.NewListProducts(mockRepo)

	params := usecases.ListProductsParams{
		LimitRaw: "not-a-number",
	}

	_, err := uc.Execute(params)

	assert.Error(t, err)
	assert.Equal(t, domain.ErrInvalidPagination, err)
}

func TestListProducts_Execute_LimitGreaterThan100(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockProductRepository(ctrl)
	uc := usecases.NewListProducts(mockRepo)

	params := usecases.ListProductsParams{
		LimitRaw: "500",
	}

	// esperamos que limite termine siendo 100
	mockRepo.
		EXPECT().
		FindPaginatedAndFiltered(gomock.Any()).
		DoAndReturn(func(q domain.ProductQueryParams) ([]domain.Product, int, error) {
			// verificamos explicitamente el valor efectivo del limite
			if q.Limit != 100 {
				t.Fatalf("expected limit = 100, got %d", q.Limit)
			}
			return []domain.Product{}, 0, nil
		})

	_, err := uc.Execute(params)

	assert.NoError(t, err)
}
