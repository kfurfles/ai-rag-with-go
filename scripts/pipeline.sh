#!/bin/bash

# ETL-AI Complete Pipeline Script
# This script runs the complete ETL workflow:
# 1. Creates Temporal namespaces
# 2. Runs property scraper
# 3. Generates embeddings

set -e  # Exit on error

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}  ETL-AI Complete Pipeline${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# Function to print step
print_step() {
    echo -e "${GREEN}[STEP $1/$2]${NC} $3"
}

# Function to print error
print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to print info
print_info() {
    echo -e "${YELLOW}[INFO]${NC} $1"
}

# Check if services are running
check_services() {
    print_info "Checking if required services are running..."
    
    if ! docker ps | grep -q "temporal"; then
        print_error "Temporal is not running. Please run: make services-up"
        exit 1
    fi
    
    if ! docker ps | grep -q "qdrant"; then
        print_error "Qdrant is not running. Please run: make services-up"
        exit 1
    fi
    
    if ! docker ps | grep -q "minio"; then
        print_error "MinIO is not running. Please run: make services-up"
        exit 1
    fi
    
    print_info "All services are running ✓"
    echo ""
}

# STEP 1: Create namespaces
step1_create_namespaces() {
    print_step 1 3 "Creating Temporal namespaces..."
    go run cmd/main.go namespace create --force
    echo ""
}

# STEP 2: Run scraper
step2_run_scraper() {
    print_step 2 3 "Running property scraper..."
    print_info "Starting scraper worker in background..."
    
    # Start worker in background
    go run cmd/main.go worker scraper > /tmp/scraper-worker.log 2>&1 &
    SCRAPER_PID=$!
    
    # Wait a bit for worker to start
    sleep 3
    
    print_info "Executing scraper workflow..."
    go run cmd/main.go execute scraper --max-urls 0 --batch-size 20
    
    # Stop the worker
    print_info "Stopping scraper worker..."
    kill $SCRAPER_PID 2>/dev/null || true
    
    echo ""
}

# STEP 3: Generate embeddings
step3_generate_embeddings() {
    print_step 3 3 "Generating embeddings (Nivel 1)..."
    print_info "Starting embedding worker in background..."
    
    # Start worker in background
    go run cmd/main.go worker nivel1 > /tmp/nivel1-worker.log 2>&1 &
    NIVEL1_PID=$!
    
    # Wait a bit for worker to start
    sleep 3
    
    print_info "Executing embedding generation..."
    go run cmd/main.go execute nivel1 --chunk-size 0
    
    # Stop the worker
    print_info "Stopping embedding worker..."
    kill $NIVEL1_PID 2>/dev/null || true
    
    echo ""
}

# Function to open URLs in browser
open_browser() {
    print_info "Opening dashboards in browser..."
    
    # Detect OS and use appropriate command
    if [[ "$OSTYPE" == "darwin"* ]]; then
        # macOS
        open "http://localhost:6333/dashboard#/collections" 2>/dev/null &
        sleep 1
        open "http://localhost:8080/namespaces/scraper/workflows" 2>/dev/null &
        sleep 1
        open "http://localhost:8080/namespaces/nivel1-embedding/workflows" 2>/dev/null &
    elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
        # Linux
        xdg-open "http://localhost:6333/dashboard#/collections" 2>/dev/null &
        sleep 1
        xdg-open "http://localhost:8080/namespaces/scraper/workflows" 2>/dev/null &
        sleep 1
        xdg-open "http://localhost:8080/namespaces/nivel1-embedding/workflows" 2>/dev/null &
    else
        print_info "Please open manually:"
        echo -e "  - Qdrant Collections: ${BLUE}http://localhost:6333/dashboard#/collections${NC}"
        echo -e "  - Scraper Workflows: ${BLUE}http://localhost:8080/namespaces/scraper/workflows${NC}"
        echo -e "  - Embedding Workflows: ${BLUE}http://localhost:8080/namespaces/nivel1-embedding/workflows${NC}"
    fi
}

# Main execution
main() {
    check_services
    
    step1_create_namespaces
    step2_run_scraper
    step3_generate_embeddings
    
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}  Pipeline completed successfully!${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    
    # Open dashboards
    open_browser
    
    echo ""
    echo -e "Dashboards opened:"
    echo -e "  ✓ Qdrant Collections: ${BLUE}http://localhost:6333/dashboard#/collections${NC}"
    echo -e "  ✓ Scraper Workflows: ${BLUE}http://localhost:8080/namespaces/scraper/workflows${NC}"
    echo -e "  ✓ Embedding Workflows: ${BLUE}http://localhost:8080/namespaces/nivel1-embedding/workflows${NC}"
    echo ""
    echo -e "Next step:"
    echo -e "  - Start RAG API: ${YELLOW}go run cmd/main.go api${NC}"
}

# Run main function
main

