package usecases_test

import (
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/mytheresa/go-hiring-challenge/application/usecases"
	"github.com/mytheresa/go-hiring-challenge/domain"
	"github.com/mytheresa/go-hiring-challenge/internal/mocks"
	"github.com/stretchr/testify/assert"
)

func TestListCategoriesUseCase_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockCategoryRepository(ctrl)
	uc := usecases.NewListCategoriesUseCase(mockRepo)

	expected := []domain.Category{
		{Code: "SHOES", Name: "Shoes"},
		{Code: "BAGS", Name: "Bags"},
	}

	mockRepo.
		EXPECT().
		FindAll().
		Return(expected, nil)

	cats, err := uc.Execute()

	assert.NoError(t, err)
	assert.Equal(t, expected, cats)
}

func TestListCategoriesUseCase_Error(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockCategoryRepository(ctrl)
	uc := usecases.NewListCategoriesUseCase(mockRepo)

	mockErr := errors.New("db error")

	mockRepo.
		EXPECT().
		FindAll().
		Return(nil, mockErr)

	_, err := uc.Execute()

	assert.Equal(t, mockErr, err)
}
