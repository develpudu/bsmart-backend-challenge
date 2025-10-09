package handler

import (
	"net/http"

	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/dto"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/domain/mapper"
	"github.com/develpudu/bsmart-backend-challenge/develop/internal/service"

	"github.com/gin-gonic/gin"
)

// SearchHandler handles unified search requests
type SearchHandler struct {
	productService  service.ProductService
	categoryService service.CategoryService
}

// NewSearchHandler creates a new search handler
func NewSearchHandler(productService service.ProductService, categoryService service.CategoryService) *SearchHandler {
	return &SearchHandler{
		productService:  productService,
		categoryService: categoryService,
	}
}

// SearchRequest represents a unified search request
type SearchRequest struct {
	Type string `form:"type" binding:"required,oneof=product category"`
	dto.SearchParams
}

// SearchResponse represents a unified search response
type SearchResponse struct {
	Type       string                `json:"type"`
	Data       interface{}           `json:"data"`
	Pagination *dto.PaginationMeta   `json:"pagination,omitempty"`
}

// Search performs unified search across products and categories
// @Summary Unified search
// @Description Search across products or categories with filters and pagination
// @Tags search
// @Produce json
// @Param type query string true "Search type" Enums(product, category)
// @Param q query string false "Search query"
// @Param min_price query number false "Minimum price (products only)"
// @Param max_price query number false "Maximum price (products only)"
// @Param category_id query int false "Category ID (products only)"
// @Param sort_by query string false "Sort field"
// @Param sort_order query string false "Sort order" Enums(asc, desc)
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} SearchResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/search [get]
func (h *SearchHandler) Search(c *gin.Context) {
	var req SearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Invalid query parameters",
			Details: map[string]string{"query": err.Error()},
		})
		return
	}

	switch req.Type {
	case "product":
		h.searchProducts(c, &req.SearchParams)
	case "category":
		h.searchCategories(c, &req.SearchParams)
	default:
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_type",
			Message: "Search type must be 'product' or 'category'",
		})
	}
}

// searchProducts searches products
func (h *SearchHandler) searchProducts(c *gin.Context, params *dto.SearchParams) {
	products, meta, err := h.productService.SearchProducts(params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "search_failed",
			Message: err.Error(),
		})
		return
	}

	response := SearchResponse{
		Type:       "product",
		Data:       mapper.ProductsToResponse(products),
		Pagination: meta,
	}
	c.JSON(http.StatusOK, response)
}

// searchCategories searches categories
func (h *SearchHandler) searchCategories(c *gin.Context, params *dto.SearchParams) {
	categories, meta, err := h.categoryService.SearchCategories(params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "search_failed",
			Message: err.Error(),
		})
		return
	}

	response := SearchResponse{
		Type:       "category",
		Data:       mapper.CategoriesToResponse(categories),
		Pagination: meta,
	}
	c.JSON(http.StatusOK, response)
}

// SearchProducts searches only products (convenience endpoint)
// @Summary Search products
// @Description Search products with various filters and sorting options
// @Tags search
// @Produce json
// @Param q query string false "Search query"
// @Param min_price query number false "Minimum price"
// @Param max_price query number false "Maximum price"
// @Param category_id query int false "Category ID"
// @Param sort_by query string false "Sort field" Enums(name, price, stock, created_at)
// @Param sort_order query string false "Sort order" Enums(asc, desc)
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} dto.PaginatedResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/search/products [get]
func (h *SearchHandler) SearchProducts(c *gin.Context) {
	var params dto.SearchParams
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Invalid query parameters",
			Details: map[string]string{"query": err.Error()},
		})
		return
	}

	products, meta, err := h.productService.SearchProducts(&params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "search_failed",
			Message: err.Error(),
		})
		return
	}

	response := dto.PaginatedResponse{
		Data:       mapper.ProductsToResponse(products),
		Pagination: meta,
	}
	c.JSON(http.StatusOK, response)
}

// SearchCategories searches only categories (convenience endpoint)
// @Summary Search categories
// @Description Search categories with various filters and sorting options
// @Tags search
// @Produce json
// @Param q query string false "Search query"
// @Param sort_by query string false "Sort field" Enums(name, created_at)
// @Param sort_order query string false "Sort order" Enums(asc, desc)
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} dto.PaginatedResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/search/categories [get]
func (h *SearchHandler) SearchCategories(c *gin.Context) {
	var params dto.SearchParams
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Invalid query parameters",
			Details: map[string]string{"query": err.Error()},
		})
		return
	}

	categories, meta, err := h.categoryService.SearchCategories(&params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "search_failed",
			Message: err.Error(),
		})
		return
	}

	response := dto.PaginatedResponse{
		Data:       mapper.CategoriesToResponse(categories),
		Pagination: meta,
	}
	c.JSON(http.StatusOK, response)
}

// RegisterSearchRoutes registers all search routes
func (h *SearchHandler) RegisterRoutes(router *gin.RouterGroup) {
	search := router.Group("/search")
	{
		search.GET("", h.Search)
		search.GET("/products", h.SearchProducts)
		search.GET("/categories", h.SearchCategories)
	}
}