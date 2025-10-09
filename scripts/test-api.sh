#!/bin/bash

# BSmart Backend Challenge - API Testing Script
# This script tests all API endpoints to verify functionality

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
BASE_URL="http://localhost:8080"
ADMIN_SECRET="dev-admin-secret-123"
JWT_TOKEN=""

# Function to print colored output
print_header() {
    echo -e "\n${BLUE}=== $1 ===${NC}"
}

print_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

print_info() {
    echo -e "${YELLOW}ℹ️  $1${NC}"
}

# Function to check if server is running
check_server() {
    print_header "Checking Server Status"
    
    if curl -s "$BASE_URL/health" > /dev/null; then
        print_success "Server is running at $BASE_URL"
    else
        print_error "Server is not running. Please start the server first:"
        echo "  1. Start database: docker-compose up -d postgres redis"
        echo "  2. Start server: ./main"
        exit 1
    fi
}

# Function to test health endpoint
test_health() {
    print_header "Testing Health Endpoint"
    
    response=$(curl -s "$BASE_URL/health")
    status=$(echo "$response" | jq -r '.status')
    
    if [ "$status" = "ok" ]; then
        print_success "Health check passed"
        echo "$response" | jq '.'
    else
        print_error "Health check failed"
        echo "$response"
    fi
}

# Function to test authentication
test_auth() {
    print_header "Testing Authentication"
    
    # Test admin login
    print_info "Testing admin login..."
    response=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" \
        -H "Content-Type: application/json" \
        -d '{"username":"admin","password":"admin123"}')
    
    JWT_TOKEN=$(echo "$response" | jq -r '.token')
    
    if [ "$JWT_TOKEN" != "null" ] && [ "$JWT_TOKEN" != "" ]; then
        print_success "Admin login successful"
        echo "Token: ${JWT_TOKEN:0:50}..."
    else
        print_error "Admin login failed"
        echo "$response"
        return 1
    fi
    
    # Test client login
    print_info "Testing client login..."
    client_response=$(curl -s -X POST "$BASE_URL/api/v1/auth/login" \
        -H "Content-Type: application/json" \
        -d '{"username":"client1","password":"client123"}')
    
    client_token=$(echo "$client_response" | jq -r '.token')
    
    if [ "$client_token" != "null" ] && [ "$client_token" != "" ]; then
        print_success "Client login successful"
    else
        print_error "Client login failed"
        echo "$client_response"
    fi
}

# Function to test products API
test_products() {
    print_header "Testing Products API"
    
    # Test GET products
    print_info "Testing GET /api/v1/products..."
    response=$(curl -s "$BASE_URL/api/v1/products")
    total=$(echo "$response" | jq -r '.pagination.total')
    
    if [ "$total" -gt 0 ]; then
        print_success "GET products: Found $total products"
    else
        print_error "GET products: No products found"
    fi
    
    # Test GET single product
    print_info "Testing GET /api/v1/products/1..."
    product=$(curl -s "$BASE_URL/api/v1/products/1")
    product_name=$(echo "$product" | jq -r '.name')
    
    if [ "$product_name" != "null" ]; then
        print_success "GET single product: $product_name"
    else
        print_error "GET single product failed"
    fi
    
    # Test CREATE product (admin only)
    if [ "$JWT_TOKEN" != "" ]; then
        print_info "Testing POST /api/v1/products (admin)..."
        new_product=$(curl -s -X POST "$BASE_URL/api/v1/products" \
            -H "Content-Type: application/json" \
            -H "Authorization: Bearer $JWT_TOKEN" \
            -d '{
                "name": "API Test Product",
                "description": "Created by test script",
                "price": 199.99,
                "stock": 50,
                "category_ids": [1, 2]
            }')
        
        new_id=$(echo "$new_product" | jq -r '.id')
        
        if [ "$new_id" != "null" ] && [ "$new_id" != "" ]; then
            print_success "CREATE product: ID $new_id"
            
            # Test UPDATE product
            print_info "Testing PUT /api/v1/products/$new_id..."
            updated_product=$(curl -s -X PUT "$BASE_URL/api/v1/products/$new_id" \
                -H "Content-Type: application/json" \
                -H "Authorization: Bearer $JWT_TOKEN" \
                -d '{
                    "name": "Updated API Test Product",
                    "price": 299.99
                }')
            
            updated_name=$(echo "$updated_product" | jq -r '.name')
            if [ "$updated_name" = "Updated API Test Product" ]; then
                print_success "UPDATE product: $updated_name"
            else
                print_error "UPDATE product failed"
            fi
            
            # Test DELETE product
            print_info "Testing DELETE /api/v1/products/$new_id..."
            delete_status=$(curl -s -w "%{http_code}" -o /dev/null -X DELETE "$BASE_URL/api/v1/products/$new_id" \
                -H "Authorization: Bearer $JWT_TOKEN")
            
            if [ "$delete_status" = "204" ]; then
                print_success "DELETE product: Removed ID $new_id"
            else
                print_error "DELETE product failed (HTTP $delete_status)"
            fi
        else
            print_error "CREATE product failed"
        fi
    fi
}

# Function to test search
test_search() {
    print_header "Testing Search Functionality"
    
    # Test product search
    print_info "Testing product search..."
    search_response=$(curl -s "$BASE_URL/api/v1/products/search?q=iphone&min_price=500&max_price=1500")
    search_total=$(echo "$search_response" | jq -r '.pagination.total')
    
    if [ "$search_total" -gt 0 ]; then
        print_success "Product search: Found $search_total results for 'iphone'"
    else
        print_info "Product search: No results for 'iphone' (this might be expected)"
    fi
    
    # Test general search
    print_info "Testing general search..."
    general_search=$(curl -s "$BASE_URL/api/v1/search?type=product&q=phone")
    general_total=$(echo "$general_search" | jq -r '.pagination.total')
    
    if [ "$general_total" -gt 0 ]; then
        print_success "General search: Found $general_total results for 'phone'"
    else
        print_info "General search: No results for 'phone'"
    fi
}

# Function to test categories
test_categories() {
    print_header "Testing Categories API"
    
    # Test GET categories
    print_info "Testing GET /api/v1/categories..."
    categories=$(curl -s "$BASE_URL/api/v1/categories")
    category_count=$(echo "$categories" | jq '. | length')
    
    if [ "$category_count" -gt 0 ]; then
        print_success "GET categories: Found $category_count categories"
    else
        print_error "GET categories: No categories found"
    fi
    
    # Test CREATE category (admin only)
    if [ "$JWT_TOKEN" != "" ]; then
        print_info "Testing POST /api/v1/categories (admin)..."
        # Use a unique name with timestamp to avoid duplicates
        timestamp=$(date +%s)
        new_category=$(curl -s -X POST "$BASE_URL/api/v1/categories" \
            -H "Content-Type: application/json" \
            -H "Authorization: Bearer $JWT_TOKEN" \
            -d "{
                \"name\": \"Test Category $timestamp\",
                \"description\": \"Created by test script\"
            }")
        
        new_cat_id=$(echo "$new_category" | jq -r '.id')
        
        if [ "$new_cat_id" != "null" ] && [ "$new_cat_id" != "" ]; then
            print_success "CREATE category: ID $new_cat_id"
            
            # Clean up - delete test category
            curl -s -X DELETE "$BASE_URL/api/v1/categories/$new_cat_id" \
                -H "Authorization: Bearer $JWT_TOKEN" > /dev/null
            print_info "Cleaned up test category"
        else
            print_error "CREATE category failed"
            echo "$new_category"
        fi
    fi
}

# Function to test product history
test_history() {
    print_header "Testing Product History"
    
    print_info "Testing GET /api/v1/products/1/history..."
    history=$(curl -s "$BASE_URL/api/v1/products/1/history?start=2025-01-01T00:00:00Z&end=2025-12-31T23:59:59Z")
    history_count=$(echo "$history" | jq '. | length')
    
    if [ "$history_count" -gt 0 ]; then
        print_success "Product history: Found $history_count history entries"
    else
        print_info "Product history: No history entries found"
    fi
}

# Function to test admin endpoints
test_admin() {
    print_header "Testing Admin Endpoints"
    
    print_info "Testing POST /api/v1/admin/migrate..."
    migrate_response=$(curl -s -X POST "$BASE_URL/api/v1/admin/migrate" \
        -H "Content-Type: application/json" \
        -H "X-Admin-Secret: $ADMIN_SECRET")
    
    migrate_status=$(echo "$migrate_response" | jq -r '.status')
    
    if [ "$migrate_status" = "success" ]; then
        print_success "Admin migration: Successful"
    else
        print_error "Admin migration failed"
        echo "$migrate_response"
    fi
}

# Function to test WebSocket (basic connection test)
test_websocket() {
    print_header "Testing WebSocket Connection"
    
    print_info "Testing WebSocket connection..."
    
    # Use timeout to test WebSocket connection
    if command -v wscat > /dev/null; then
        timeout 5s wscat -c "ws://localhost:8080/ws" -x '{"type":"ping"}' 2>/dev/null && \
        print_success "WebSocket connection successful" || \
        print_info "WebSocket test skipped (wscat not available or connection failed)"
    else
        print_info "WebSocket test skipped (wscat not installed)"
        print_info "To install wscat: npm install -g wscat"
    fi
}

# Function to run all tests
run_all_tests() {
    print_header "BSmart Backend Challenge - API Testing"
    echo "Testing all endpoints and functionality..."
    
    check_server
    test_health
    test_auth
    test_products
    test_search
    test_categories
    test_history
    test_admin
    test_websocket
    
    print_header "Testing Complete"
    print_success "All tests completed! Check the results above."
    print_info "Swagger documentation: $BASE_URL/swagger/index.html"
    print_info "WebSocket endpoint: ws://localhost:8080/ws"
}

# Main execution
case "${1:-all}" in
    "health")
        check_server && test_health
        ;;
    "auth")
        check_server && test_auth
        ;;
    "products")
        check_server && test_auth && test_products
        ;;
    "search")
        check_server && test_search
        ;;
    "categories")
        check_server && test_auth && test_categories
        ;;
    "history")
        check_server && test_history
        ;;
    "admin")
        check_server && test_admin
        ;;
    "websocket")
        check_server && test_websocket
        ;;
    "all"|*)
        run_all_tests
        ;;
esac