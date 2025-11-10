#!/bin/bash

# ETL-AI Quick Start Script
# Starts the complete stack with Docker

set -e

GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}  ETL-AI Quick Start${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# Check if .env exists
if [ ! -f ".env" ]; then
    echo -e "${YELLOW}[WARNING]${NC} .env file not found!"
    echo -e "${YELLOW}[INFO]${NC} Creating .env from .env.example..."
    cp .env.example .env
    echo ""
    echo -e "${RED}[ACTION REQUIRED]${NC} Please edit .env and add your GEMINI_API key:"
    echo -e "  ${YELLOW}nano .env${NC}"
    echo ""
    exit 1
fi

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo -e "${RED}[ERROR]${NC} Docker is not running!"
    echo -e "Please start Docker and try again."
    exit 1
fi

# Check if Ollama is running
echo -e "${YELLOW}[INFO]${NC} Checking if Ollama is running locally..."
if ! curl -s http://localhost:11434/api/tags > /dev/null 2>&1; then
    echo -e "${YELLOW}[WARNING]${NC} Ollama is not running!"
    echo -e "${YELLOW}[INFO]${NC} The API will try to use Ollama for embeddings."
    echo -e "${YELLOW}[INFO]${NC} To start Ollama, run: ${BLUE}ollama serve${NC}"
    echo ""
    read -p "Continue without Ollama? (y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo -e "${RED}[ABORTED]${NC} Please start Ollama and try again."
        exit 1
    fi
else
    echo -e "${GREEN}✓${NC} Ollama is running"
fi

echo ""
echo -e "${GREEN}[STEP 1/3]${NC} Building Docker images..."
docker-compose build

echo ""
echo -e "${GREEN}[STEP 2/3]${NC} Starting services..."
docker-compose up -d

echo ""
echo -e "${GREEN}[STEP 3/3]${NC} Waiting for services to be ready..."
sleep 5

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}  Stack started successfully!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "Access the services:"
echo -e "  ${BLUE}Frontend${NC}:       http://localhost:3000"
echo -e "  ${BLUE}API${NC}:            http://localhost:4444"
echo -e "  ${BLUE}Temporal UI${NC}:    http://localhost:8080"
echo -e "  ${BLUE}Qdrant${NC}:         http://localhost:6333/dashboard"
echo -e "  ${BLUE}MinIO Console${NC}:  http://localhost:9001"
echo ""
echo -e "View logs:"
echo -e "  ${YELLOW}docker-compose logs -f${NC}"
echo ""
echo -e "Stop stack:"
echo -e "  ${YELLOW}docker-compose down${NC}"
echo ""

