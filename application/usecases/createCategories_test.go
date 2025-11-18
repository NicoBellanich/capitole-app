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

func TestCreateCategoryUseCase_EmptyCode(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockCategoryRepository(ctrl)
	uc := usecases.NewCreateCategoryUseCase(mockRepo)

	cat := &domain.Category{Code: "", Name: "Sneakers"}

	err := uc.Execute(cat)

	assert.ErrorIs(t, err, domain.ErrNilCategoryCode)
}

func TestCreateCategoryUseCase_EmptyName(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockCategoryRepository(ctrl)
	uc := usecases.NewCreateCategoryUseCase(mockRepo)

	cat := &domain.Category{Code: "shoes", Name: ""}

	err := uc.Execute(cat)

	assert.ErrorIs(t, err, domain.ErrNilCategoryName)
}

func TestCreateCategoryUseCase_FindByCodeReturnsError_NoExisting(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockCategoryRepository(ctrl)
	uc := usecases.NewCreateCategoryUseCase(mockRepo)

	cat := &domain.Category{Code: "shoes", Name: "Shoes"}

	mockErr := errors.New("db error")

	// FindByCode returns (nil, err) → must return err
	mockRepo.
		EXPECT().
		FindByCode("SHOES").
		Return(nil, mockErr)

	err := uc.Execute(cat)

	assert.Equal(t, mockErr, err)
}

func TestCreateCategoryUseCase_NotFound_ThenCreates(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockCategoryRepository(ctrl)
	uc := usecases.NewCreateCategoryUseCase(mockRepo)

	cat := &domain.Category{Code: "bags", Name: "Bags"}

	mockRepo.
		EXPECT().
		FindByCode("BAGS").
		Return(nil, domain.ErrCategoryNotFound)

	mockRepo.
		EXPECT().
		Create(cat).
		Return(nil)

	err := uc.Execute(cat)

	assert.NoError(t, err)
}

func TestCreateCategoryUseCase_CategoryAlreadyExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockCategoryRepository(ctrl)
	uc := usecases.NewCreateCategoryUseCase(mockRepo)

	cat := &domain.Category{
		Code: "shoes",
		Name: "Shoes",
	}

	normalizedCode := "SHOES"

	mockRepo.
		EXPECT().
		FindByCode(normalizedCode).
		Return(&domain.Category{Code: normalizedCode}, nil)

	err := uc.Execute(cat)

	assert.ErrorIs(t, err, domain.ErrCategoryAlreadyExists)
}

func TestCreateCategoryUseCase_NormalizationToUpper(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockCategoryRepository(ctrl)
	uc := usecases.NewCreateCategoryUseCase(mockRepo)

	cat := &domain.Category{Code: "shoes", Name: "Shoes"}

	mockRepo.
		EXPECT().
		FindByCode("SHOES").
		Return(nil, nil)

	mockRepo.
		EXPECT().
		Create(gomock.Any()).
		DoAndReturn(func(c *domain.Category) error {
			assert.Equal(t, "SHOES", c.Code)
			return nil
		})

	err := uc.Execute(cat)

	assert.NoError(t, err)
}

func TestCreateCategoryUseCase_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockCategoryRepository(ctrl)
	uc := usecases.NewCreateCategoryUseCase(mockRepo)

	cat := &domain.Category{Code: "accessories", Name: "Accessories"}

	mockRepo.
		EXPECT().
		FindByCode("ACCESSORIES").
		Return(nil, nil)

	mockRepo.
		EXPECT().
		Create(cat).
		Return(nil)

	err := uc.Execute(cat)

	assert.NoError(t, err)
}
