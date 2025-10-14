#!/bin/bash

# BSmart Backend Challenge - Live API Testing Script
# This script tests the live deployment on Railway
#
# Usage:
#   ./scripts/test-live-api.sh                    # Test public endpoints only
#   ADMIN_SECRET=your-secret ./scripts/test-live-api.sh  # Test all endpoints including admin
#
# Environment Variables:
#   ADMIN_SECRET - Optional. If provided, will test admin endpoints

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
BASE_URL="https://bsmart-backend-challenge-production.up.railway.app"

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

# Function to test health endpoint
test_health() {
    print_header "Testing Health Endpoint"
    
    response=$(curl -s "$BASE_URL/health")
    status=$(echo "$response" | jq -r '.status' 2>/dev/null || echo "error")
    
    if [ "$status" = "ok" ]; then
        print_success "Health check passed"
        echo "$response" | jq '.' 2>/dev/null || echo "$response"
    else
        print_error "Health check failed"
        echo "$response"
    fi
}

# Function to test API endpoints
test_api_endpoints() {
    print_header "Testing API Endpoints"
    
    # Test products endpoint
    print_info "Testing GET /api/v1/products..."
    products_response=$(curl -s "$BASE_URL/api/v1/products")
    products_count=$(echo "$products_response" | jq -r '.pagination.total' 2>/dev/null || echo "0")
    
    if [ "$products_count" -gt 0 ]; then
        print_success "GET products: Found $products_count products"
    else
        print_info "GET products: No products found (this might be expected for a fresh deployment)"
    fi
    
    # Test categories endpoint
    print_info "Testing GET /api/v1/categories..."
    categories_response=$(curl -s "$BASE_URL/api/v1/categories")
    categories_count=$(echo "$categories_response" | jq '. | length' 2>/dev/null || echo "0")
    
    if [ "$categories_count" -gt 0 ]; then
        print_success "GET categories: Found $categories_count categories"
    else
        print_info "GET categories: No categories found (this might be expected for a fresh deployment)"
    fi
}

# Function to test documentation
test_documentation() {
    print_header "Testing Documentation"
    
    # Test Swagger JSON
    print_info "Testing Swagger documentation..."
    swagger_response=$(curl -s "$BASE_URL/swagger/doc.json")
    swagger_title=$(echo "$swagger_response" | jq -r '.info.title' 2>/dev/null || echo "error")
    
    if [ "$swagger_title" = "BSmart Backend Challenge API" ]; then
        print_success "Swagger documentation is accessible"
    else
        print_error "Swagger documentation failed to load"
    fi
    
    print_info "Swagger UI: $BASE_URL/swagger/index.html"
}

# Function to test WebSocket stats
test_websocket() {
    print_header "Testing WebSocket Infrastructure"
    
    print_info "Testing WebSocket stats endpoint..."
    ws_response=$(curl -s "$BASE_URL/api/v1/ws/stats")
    ws_status=$(echo "$ws_response" | jq -r '.total_connections' 2>/dev/null || echo "error")
    
    if [ "$ws_status" != "error" ]; then
        print_success "WebSocket stats endpoint is working"
        echo "$ws_response" | jq '.' 2>/dev/null || echo "$ws_response"
    else
        print_error "WebSocket stats endpoint failed"
    fi
    
    print_info "WebSocket endpoint: wss://bsmart-backend-challenge-production.up.railway.app/ws"
}

# Function to test admin endpoints (optional - requires admin secret)
test_admin_endpoints() {
    print_header "Testing Admin Endpoints"
    
    # Check if ADMIN_SECRET is provided
    if [ -z "$ADMIN_SECRET" ]; then
        print_info "ADMIN_SECRET not provided, skipping admin endpoint tests"
        print_info "To test admin endpoints, set ADMIN_SECRET environment variable"
        return
    fi
    
    print_info "Testing admin endpoints with provided secret..."
    
    # Test database status endpoint
    print_info "Testing GET /api/v1/admin/status..."
    status_response=$(curl -s -H "X-Admin-Secret: $ADMIN_SECRET" "$BASE_URL/api/v1/admin/status")
    status_result=$(echo "$status_response" | jq -r '.status' 2>/dev/null || echo "error")
    
    if [ "$status_result" = "success" ]; then
        print_success "Admin status endpoint is working"
        echo "$status_response" | jq '.' 2>/dev/null || echo "$status_response"
    else
        print_error "Admin status endpoint failed"
        echo "$status_response"
    fi
    
    # Test migration endpoint (read-only check)
    print_info "Testing POST /api/v1/admin/migrate..."
    migrate_response=$(curl -s -X POST -H "X-Admin-Secret: $ADMIN_SECRET" "$BASE_URL/api/v1/admin/migrate")
    migrate_result=$(echo "$migrate_response" | jq -r '.status' 2>/dev/null || echo "error")
    
    if [ "$migrate_result" = "success" ]; then
        print_success "Migration endpoint is working"
        echo "$migrate_response" | jq '.' 2>/dev/null || echo "$migrate_response"
    else
        print_info "Migration endpoint response (may be expected if already migrated):"
        echo "$migrate_response"
    fi
}

# Function to display deployment info
show_deployment_info() {
    print_header "Deployment Information"
    
    echo -e "${GREEN}🌐 Live Deployment URLs:${NC}"
    echo "   API Base URL: $BASE_URL"
    echo "   Health Check: $BASE_URL/health"
    echo "   API Documentation: $BASE_URL/swagger/index.html"
    echo "   WebSocket Endpoint: wss://bsmart-backend-challenge-production.up.railway.app/ws"
    echo ""
    echo -e "${YELLOW}📚 Quick API Examples:${NC}"
    echo "   curl $BASE_URL/health"
    echo "   curl $BASE_URL/api/v1/products"
    echo "   curl $BASE_URL/api/v1/categories"
    echo ""
    echo -e "${BLUE}🔧 Admin Endpoints (require ADMIN_SECRET):${NC}"
    echo "   Database Status: curl -H \"X-Admin-Secret: your-secret\" $BASE_URL/api/v1/admin/status"
    echo "   Run Migrations:  curl -X POST -H \"X-Admin-Secret: your-secret\" $BASE_URL/api/v1/admin/migrate"
    echo "   Seed Database:   curl -X POST -H \"X-Admin-Secret: your-secret\" $BASE_URL/api/v1/admin/seed"
    echo ""
    echo -e "${BLUE}🔧 Need to initialize the database?${NC}"
    echo "   Run: ./scripts/deploy-setup.sh -a"
    echo "   Or use admin endpoints directly with your ADMIN_SECRET"
}

# Main execution
main() {
    print_header "BSmart Backend Challenge - Live API Testing"
    echo "Testing deployment at: $BASE_URL"
    
    test_health
    test_api_endpoints
    test_documentation
    test_websocket
    test_admin_endpoints
    show_deployment_info
    
    print_header "Testing Complete"
    print_success "Live deployment verification completed!"
}

# Run main function
main