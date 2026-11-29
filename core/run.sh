#!/bin/bash

# Perla Core API - Startup Script

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Default port
PORT=${1:-3001}

# Check if port is provided
if [ "$1" == "300" ]; then
    PORT=300
    echo -e "${YELLOW}⚠️  Running on port 300 (privileged port)${NC}"
fi

echo -e "${GREEN}🚀 Starting Perla Core API${NC}"
echo "Port: $PORT"
echo "Environment: ${ENV:-development}"
echo ""

# Load environment variables if .env exists
if [ -f .env ]; then
    echo -e "${GREEN}✓${NC} Loading .env file"
    export $(cat .env | grep -v '^#' | xargs)
fi

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo -e "${RED}✗ Go is not installed${NC}"
    exit 1
fi

# Run the server
export PORT=$PORT
go run main.go
