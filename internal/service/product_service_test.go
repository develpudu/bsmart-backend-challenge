package service

import (
	"errors"
	"testing"
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

// Mock repositories
type MockProductRepository struct {
	mock.Mock
}

func (m *MockProductRepository) Create(product *models.Product) error {
	args := m.Called(product)
	return args.Error(0)
}

func (m *MockProductRepository) GetByID(id uint) (*models.Product, error) {
	args := m.Called(id)
	return args.Get(0).(*models.Product), args.Error(1)
}

func (m *MockProductRepository) GetAll(params *dto.PaginationParams) ([]models.Product, *dto.PaginationMeta, error) {
	args := m.Called(params)
	return args.Get(0).([]models.Product), args.Get(1).(*dto.PaginationMeta), args.Error(2)
}

func (m *MockProductRepository) Update(product *models.Product) error {
	args := m.Called(product)
	return args.Error(0)
}

func (m *MockProductRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockProductRepository) Search(params *dto.SearchParams) ([]models.Product, *dto.PaginationMeta, error) {
	args := m.Called(params)
	return args.Get(0).([]models.Product), args.Get(1).(*dto.PaginationMeta), args.Error(2)
}

func (m *MockProductRepository) GetHistory(productID uint, start, end time.Time) ([]models.ProductHistory, error) {
	args := m.Called(productID, start, end)
	return args.Get(0).([]models.ProductHistory), args.Error(1)
}

func (m *MockProductRepository) GetByIDs(ids []uint) ([]models.Product, error) {
	args := m.Called(ids)
	return args.Get(0).([]models.Product), args.Error(1)
}

type MockCategoryRepository struct {
	mock.Mock
}

func (m *MockCategoryRepository) Create(category *models.Category) error {
	args := m.Called(category)
	return args.Error(0)
}

func (m *MockCategoryRepository) GetByID(id uint) (*models.Category, error) {
	args := m.Called(id)
	return args.Get(0).(*models.Category), args.Error(1)
}

func (m *MockCategoryRepository) GetAll() ([]models.Category, error) {
	args := m.Called()
	return args.Get(0).([]models.Category), args.Error(1)
}

func (m *MockCategoryRepository) Update(category *models.Category) error {
	args := m.Called(category)
	return args.Error(0)
}

func (m *MockCategoryRepository) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockCategoryRepository) Search(params *dto.SearchParams) ([]models.Category, *dto.PaginationMeta, error) {
	args := m.Called(params)
	return args.Get(0).([]models.Category), args.Get(1).(*dto.PaginationMeta), args.Error(2)
}

func (m *MockCategoryRepository) GetByIDs(ids []uint) ([]models.Category, error) {
	args := m.Called(ids)
	return args.Get(0).([]models.Category), args.Error(1)
}

func (m *MockCategoryRepository) HasProducts(categoryID uint) (bool, error) {
	args := m.Called(categoryID)
	return args.Bool(0), args.Error(1)
}

type MockProductHistoryRepository struct {
	mock.Mock
}

func (m *MockProductHistoryRepository) Create(history *models.ProductHistory) error {
	args := m.Called(history)
	return args.Error(0)
}

func (m *MockProductHistoryRepository) GetByProductID(productID uint) ([]models.ProductHistory, error) {
	args := m.Called(productID)
	return args.Get(0).([]models.ProductHistory), args.Error(1)
}

func (m *MockProductHistoryRepository) GetByProductIDAndDateRange(productID uint, start, end time.Time) ([]models.ProductHistory, error) {
	args := m.Called(productID, start, end)
	return args.Get(0).([]models.ProductHistory), args.Error(1)
}

func (m *MockProductHistoryRepository) GetLatestByProductID(productID uint) (*models.ProductHistory, error) {
	args := m.Called(productID)
	return args.Get(0).(*models.ProductHistory), args.Error(1)
}

type MockEventEmitter struct {
	mock.Mock
}

func (m *MockEventEmitter) EmitProductCreated(product *models.Product, user *models.User) {
	m.Called(product, user)
}

func (m *MockEventEmitter) EmitProductUpdated(product *models.Product, user *models.User) {
	m.Called(product, user)
}

func (m *MockEventEmitter) EmitProductDeleted(productID uint, productName string, user *models.User) {
	m.Called(productID, productName, user)
}

// Test Suite
type ProductServiceTestSuite struct {
	suite.Suite
	productRepo        *MockProductRepository
	categoryRepo       *MockCategoryRepository
	productHistoryRepo *MockProductHistoryRepository
	eventEmitter       *MockEventEmitter
	service            ProductService
}

func (suite *ProductServiceTestSuite) SetupTest() {
	suite.productRepo = new(MockProductRepository)
	suite.categoryRepo = new(MockCategoryRepository)
	suite.productHistoryRepo = new(MockProductHistoryRepository)
	suite.eventEmitter = new(MockEventEmitter)

	suite.service = NewProductService(
		suite.productRepo,
		suite.categoryRepo,
		suite.productHistoryRepo,
		suite.eventEmitter,
	)
}

func (suite *ProductServiceTestSuite) TestCreateProduct_Success() {
	// Arrange
	req := &dto.CreateProductRequest{
		Name:        "Test Product",
		Description: "Test Description",
		Price:       99.99,
		Stock:       10,
		CategoryIDs: []uint{1, 2},
	}

	categories := []models.Category{
		{ID: 1, Name: "Category 1"},
		{ID: 2, Name: "Category 2"},
	}

	expectedProduct := &models.Product{
		ID:          1,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Categories:  categories,
	}

	suite.categoryRepo.On("GetByIDs", req.CategoryIDs).Return(categories, nil)
	suite.productRepo.On("Create", mock.AnythingOfType("*models.Product")).Return(nil).Run(func(args mock.Arguments) {
		product := args.Get(0).(*models.Product)
		product.ID = 1
		product.Categories = categories
	})
	suite.eventEmitter.On("EmitProductCreated", mock.AnythingOfType("*models.Product"), (*models.User)(nil))

	// Act
	result, err := suite.service.CreateProduct(req)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), expectedProduct.Name, result.Name)
	assert.Equal(suite.T(), expectedProduct.Price, result.Price)
	assert.Len(suite.T(), result.Categories, 2)

	suite.categoryRepo.AssertExpectations(suite.T())
	suite.productRepo.AssertExpectations(suite.T())
	suite.eventEmitter.AssertExpectations(suite.T())
}

func (suite *ProductServiceTestSuite) TestCreateProduct_InvalidCategories() {
	// Arrange
	req := &dto.CreateProductRequest{
		Name:        "Test Product",
		Price:       99.99,
		Stock:       10,
		CategoryIDs: []uint{1, 2},
	}

	// Return only one category when two are requested
	categories := []models.Category{
		{ID: 1, Name: "Category 1"},
	}

	suite.categoryRepo.On("GetByIDs", req.CategoryIDs).Return(categories, nil)

	// Act
	result, err := suite.service.CreateProduct(req)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Contains(suite.T(), err.Error(), "some categories not found")

	suite.categoryRepo.AssertExpectations(suite.T())
}

func (suite *ProductServiceTestSuite) TestGetProduct_Success() {
	// Arrange
	productID := uint(1)
	expectedProduct := &models.Product{
		ID:    productID,
		Name:  "Test Product",
		Price: 99.99,
		Stock: 10,
	}

	suite.productRepo.On("GetByID", productID).Return(expectedProduct, nil)

	// Act
	result, err := suite.service.GetProduct(productID)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), expectedProduct, result)

	suite.productRepo.AssertExpectations(suite.T())
}

func (suite *ProductServiceTestSuite) TestGetProduct_NotFound() {
	// Arrange
	productID := uint(999)
	suite.productRepo.On("GetByID", productID).Return((*models.Product)(nil), errors.New("product not found"))

	// Act
	result, err := suite.service.GetProduct(productID)

	// Assert
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Contains(suite.T(), err.Error(), "failed to get product")

	suite.productRepo.AssertExpectations(suite.T())
}

func (suite *ProductServiceTestSuite) TestUpdateProduct_Success() {
	// Arrange
	productID := uint(1)
	req := &dto.UpdateProductRequest{
		Name:  stringPtr("Updated Product"),
		Price: float64Ptr(149.99),
	}

	originalProduct := &models.Product{
		ID:    productID,
		Name:  "Original Product",
		Price: 99.99,
		Stock: 10,
	}

	// updatedProduct represents the expected result after update

	suite.productRepo.On("GetByID", productID).Return(originalProduct, nil)
	suite.productRepo.On("Update", mock.AnythingOfType("*models.Product")).Return(nil)
	suite.productHistoryRepo.On("Create", mock.AnythingOfType("*models.ProductHistory")).Return(nil)
	suite.eventEmitter.On("EmitProductUpdated", mock.AnythingOfType("*models.Product"), (*models.User)(nil))

	// Act
	result, err := suite.service.UpdateProduct(productID, req)

	// Assert
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "Updated Product", result.Name)
	assert.Equal(suite.T(), 149.99, result.Price)

	suite.productRepo.AssertExpectations(suite.T())
	suite.productHistoryRepo.AssertExpectations(suite.T())
	suite.eventEmitter.AssertExpectations(suite.T())
}

func (suite *ProductServiceTestSuite) TestDeleteProduct_Success() {
	// Arrange
	productID := uint(1)
	product := &models.Product{
		ID:   productID,
		Name: "Test Product",
	}

	suite.productRepo.On("GetByID", productID).Return(product, nil)
	suite.productRepo.On("Delete", productID).Return(nil)
	suite.eventEmitter.On("EmitProductDeleted", productID, product.Name, (*models.User)(nil))

	// Act
	err := suite.service.DeleteProduct(productID)

	// Assert
	assert.NoError(suite.T(), err)

	suite.productRepo.AssertExpectations(suite.T())
	suite.eventEmitter.AssertExpectations(suite.T())
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}

func float64Ptr(f float64) *float64 {
	return &f
}

func TestProductServiceTestSuite(t *testing.T) {
	suite.Run(t, new(ProductServiceTestSuite))
}