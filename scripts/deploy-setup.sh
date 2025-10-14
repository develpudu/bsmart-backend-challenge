#!/bin/bash

# BSmart Backend Challenge - Deployment Setup Script
# This script helps set up the deployment after it's live on Railway

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
RAILWAY_URL="https://bsmart-backend-challenge-production.up.railway.app"
ADMIN_SECRET="dev-admin-secret-123"

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to check if required variables are set
check_requirements() {
    if [ -z "$RAILWAY_URL" ]; then
        print_error "RAILWAY_URL is not set. Please set it to your Railway deployment URL."
        exit 1
    fi

    if [ -z "$ADMIN_SECRET" ]; then
        print_error "ADMIN_SECRET is not set. Please set it to your admin secret."
        exit 1
    fi
}

# Function to run database migrations
run_migrations() {
    print_status "Running database migrations..."
    
    response=$(curl -s -w "%{http_code}" -X POST \
        -H "Content-Type: application/json" \
        -H "X-Admin-Secret: $ADMIN_SECRET" \
        "$RAILWAY_URL/api/v1/admin/migrate")
    
    http_code="${response: -3}"
    body="${response%???}"
    
    if [ "$http_code" -eq 200 ]; then
        print_status "Database migrations completed successfully!"
        echo "$body" | jq '.' 2>/dev/null || echo "$body"
    else
        print_error "Migration failed with HTTP code: $http_code"
        echo "$body"
        exit 1
    fi
}

# Function to seed database
seed_database() {
    print_status "Seeding database with test data..."
    
    response=$(curl -s -w "%{http_code}" -X POST \
        -H "Content-Type: application/json" \
        -H "X-Admin-Secret: $ADMIN_SECRET" \
        "$RAILWAY_URL/api/v1/admin/seed")
    
    http_code="${response: -3}"
    body="${response%???}"
    
    if [ "$http_code" -eq 200 ]; then
        print_status "Database seeding completed successfully!"
        echo "$body" | jq '.' 2>/dev/null || echo "$body"
    else
        print_error "Seeding failed with HTTP code: $http_code"
        echo "$body"
        exit 1
    fi
}

# Function to test API endpoints
test_api() {
    print_status "Testing API endpoints..."
    
    # Test health check
    print_status "Testing health check..."
    health_response=$(curl -s "$RAILWAY_URL/health")
    echo "$health_response" | jq '.' 2>/dev/null || echo "$health_response"
    
    # Test products endpoint
    print_status "Testing products endpoint..."
    products_response=$(curl -s "$RAILWAY_URL/api/v1/products")
    echo "$products_response" | jq '.' 2>/dev/null || echo "$products_response"
    
    print_status "API testing completed!"
}

# Function to display usage
usage() {
    echo "Usage: $0 [OPTIONS]"
    echo ""
    echo "Options:"
    echo "  -u, --url URL        Railway deployment URL (required)"
    echo "  -s, --secret SECRET  Admin secret for migrations (required)"
    echo "  -m, --migrate        Run database migrations only"
    echo "  -d, --seed           Seed database only"
    echo "  -t, --test           Test API endpoints only"
    echo "  -a, --all            Run migrations, seeding, and testing (default)"
    echo "  -h, --help           Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0 -u https://your-app.up.railway.app -s your-secret -a"
    echo "  $0 --url https://your-app.up.railway.app --secret your-secret --migrate"
}

# Parse command line arguments
MIGRATE=false
SEED=false
TEST=false
ALL=true

while [[ $# -gt 0 ]]; do
    case $1 in
        -u|--url)
            RAILWAY_URL="$2"
            shift 2
            ;;
        -s|--secret)
            ADMIN_SECRET="$2"
            shift 2
            ;;
        -m|--migrate)
            MIGRATE=true
            ALL=false
            shift
            ;;
        -d|--seed)
            SEED=true
            ALL=false
            shift
            ;;
        -t|--test)
            TEST=true
            ALL=false
            shift
            ;;
        -a|--all)
            ALL=true
            shift
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            print_error "Unknown option: $1"
            usage
            exit 1
            ;;
    esac
done

# Main execution
main() {
    print_status "BSmart Backend Challenge - Deployment Setup"
    print_status "============================================"
    
    check_requirements
    
    if [ "$ALL" = true ]; then
        run_migrations
        seed_database
        test_api
    else
        if [ "$MIGRATE" = true ]; then
            run_migrations
        fi
        
        if [ "$SEED" = true ]; then
            seed_database
        fi
        
        if [ "$TEST" = true ]; then
            test_api
        fi
    fi
    
    print_status "Deployment setup completed!"
    print_warning "Remember to remove the admin endpoints after initial setup for security!"
    print_status "💡 Tip: Use './scripts/test-live-api.sh' to test all endpoints"
    print_status "💡 Tip: Use 'ADMIN_SECRET=your-secret ./scripts/test-live-api.sh' to test admin endpoints"
}

# Run main function
main