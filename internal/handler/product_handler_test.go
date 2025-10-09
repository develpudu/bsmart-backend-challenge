package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

// Mock ProductService
type MockProductService struct {
	mock.Mock
}

func (m *MockProductService) CreateProduct(req *dto.CreateProductRequest) (*models.Product, error) {
	args := m.Called(req)
	return args.Get(0).(*models.Product), args.Error(1)
}

func (m *MockProductService) GetProduct(id uint) (*models.Product, error) {
	args := m.Called(id)
	return args.Get(0).(*models.Product), args.Error(1)
}

func (m *MockProductService) GetProducts(params *dto.PaginationParams) ([]models.Product, *dto.PaginationMeta, error) {
	args := m.Called(params)
	return args.Get(0).([]models.Product), args.Get(1).(*dto.PaginationMeta), args.Error(2)
}

func (m *MockProductService) UpdateProduct(id uint, req *dto.UpdateProductRequest) (*models.Product, error) {
	args := m.Called(id, req)
	return args.Get(0).(*models.Product), args.Error(1)
}

func (m *MockProductService) DeleteProduct(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockProductService) GetProductHistory(id uint, start, end time.Time) ([]models.ProductHistory, error) {
	args := m.Called(id, start, end)
	return args.Get(0).([]models.ProductHistory), args.Error(1)
}

func (m *MockProductService) SearchProducts(params *dto.SearchParams) ([]models.Product, *dto.PaginationMeta, error) {
	args := m.Called(params)
	return args.Get(0).([]models.Product), args.Get(1).(*dto.PaginationMeta), args.Error(2)
}

// Test Suite
type ProductHandlerTestSuite struct {
	suite.Suite
	router         *gin.Engine
	productService *MockProductService
	handler        *ProductHandler
}

func (suite *ProductHandlerTestSuite) SetupTest() {
	gin.SetMode(gin.TestMode)
	
	suite.productService = new(MockProductService)
	suite.handler = NewProductHandler(suite.productService)
	
	suite.router = gin.New()
	suite.router.POST("/products", suite.handler.CreateProduct)
	suite.router.GET("/products/:id", suite.handler.GetProduct)
	suite.router.GET("/products", suite.handler.GetProducts)
	suite.router.PUT("/products/:id", suite.handler.UpdateProduct)
	suite.router.DELETE("/products/:id", suite.handler.DeleteProduct)
}

func (suite *ProductHandlerTestSuite) TestCreateProduct_Success() {
	// Arrange
	req := dto.CreateProductRequest{
		Name:        "Test Product",
		Description: "Test Description",
		Price:       99.99,
		Stock:       10,
	}

	expectedProduct := &models.Product{
		ID:          1,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	}

	suite.productService.On("CreateProduct", &req).Return(expectedProduct, nil)

	reqBody, _ := json.Marshal(req)

	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(reqBody))
	request.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var response dto.ProductResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), expectedProduct.Name, response.Name)
	assert.Equal(suite.T(), expectedProduct.Price, response.Price)

	suite.productService.AssertExpectations(suite.T())
}

func (suite *ProductHandlerTestSuite) TestCreateProduct_ValidationError() {
	// Arrange - invalid request (missing required fields)
	req := dto.CreateProductRequest{
		Description: "Test Description",
		// Missing Name, Price, Stock
	}

	reqBody, _ := json.Marshal(req)

	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("POST", "/products", bytes.NewBuffer(reqBody))
	request.Header.Set("Content-Type", "application/json")
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)

	var response dto.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "validation_error", response.Error)
}

func (suite *ProductHandlerTestSuite) TestGetProduct_Success() {
	// Arrange
	productID := uint(1)
	expectedProduct := &models.Product{
		ID:    productID,
		Name:  "Test Product",
		Price: 99.99,
		Stock: 10,
	}

	suite.productService.On("GetProduct", productID).Return(expectedProduct, nil)

	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("GET", "/products/1", nil)
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response dto.ProductResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), expectedProduct.Name, response.Name)

	suite.productService.AssertExpectations(suite.T())
}

func (suite *ProductHandlerTestSuite) TestGetProduct_InvalidID() {
	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("GET", "/products/invalid", nil)
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)

	var response dto.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.Equal(suite.T(), "invalid_id", response.Error)
}

func (suite *ProductHandlerTestSuite) TestGetProducts_Success() {
	// Arrange
	products := []models.Product{
		{ID: 1, Name: "Product 1", Price: 10.0, Stock: 5},
		{ID: 2, Name: "Product 2", Price: 20.0, Stock: 10},
	}

	meta := &dto.PaginationMeta{
		Page:       1,
		PageSize:   20,
		Total:      2,
		TotalPages: 1,
	}

	suite.productService.On("GetProducts", mock.AnythingOfType("*dto.PaginationParams")).Return(products, meta, nil)

	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("GET", "/products", nil)
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response dto.PaginatedResponse
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response.Data)
	assert.Equal(suite.T(), meta, response.Pagination)

	suite.productService.AssertExpectations(suite.T())
}

func (suite *ProductHandlerTestSuite) TestDeleteProduct_Success() {
	// Arrange
	productID := uint(1)
	suite.productService.On("DeleteProduct", productID).Return(nil)

	// Act
	w := httptest.NewRecorder()
	request, _ := http.NewRequest("DELETE", "/products/1", nil)
	suite.router.ServeHTTP(w, request)

	// Assert
	assert.Equal(suite.T(), http.StatusNoContent, w.Code)
	assert.Empty(suite.T(), w.Body.String())

	suite.productService.AssertExpectations(suite.T())
}

func TestProductHandlerTestSuite(t *testing.T) {
	suite.Run(t, new(ProductHandlerTestSuite))
}