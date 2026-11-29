#!/bin/bash

# Perla V2 - Stop All Services
# This script stops all running services

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}╔════════════════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║   Perla V2 - Stopping All Services                    ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════════════════════╝${NC}"
echo ""

# Check for tmux session
SESSION_NAME="perla-v2"
if tmux has-session -t $SESSION_NAME 2>/dev/null; then
    echo -e "${YELLOW}📋 Found tmux session: $SESSION_NAME${NC}"
    echo -e "${RED}⊘ Killing tmux session...${NC}"
    tmux kill-session -t $SESSION_NAME
    echo -e "${GREEN}✓ Tmux session killed${NC}"
fi

# Stop background processes
if [ -d "logs" ]; then
    echo ""
    echo -e "${YELLOW}📋 Stopping background processes...${NC}"

    # Core API
    if [ -f "logs/core.pid" ]; then
        PID=$(cat logs/core.pid)
        if kill -0 $PID 2>/dev/null; then
            echo -e "${RED}⊘ Stopping Core API (PID: $PID)...${NC}"
            kill $PID 2>/dev/null || true
            echo -e "${GREEN}✓ Core API stopped${NC}"
        fi
        rm -f logs/core.pid
    fi

    # Agent Web App
    if [ -f "logs/agent.pid" ]; then
        PID=$(cat logs/agent.pid)
        if kill -0 $PID 2>/dev/null; then
            echo -e "${RED}⊘ Stopping Agent Web App (PID: $PID)...${NC}"
            kill $PID 2>/dev/null || true
            echo -e "${GREEN}✓ Agent Web App stopped${NC}"
        fi
        rm -f logs/agent.pid
    fi

    # Employer Web App
    if [ -f "logs/employer.pid" ]; then
        PID=$(cat logs/employer.pid)
        if kill -0 $PID 2>/dev/null; then
            echo -e "${RED}⊘ Stopping Employer Web App (PID: $PID)...${NC}"
            kill $PID 2>/dev/null || true
            echo -e "${GREEN}✓ Employer Web App stopped${NC}"
        fi
        rm -f logs/employer.pid
    fi

    # Medical Forms Service
    if [ -f "logs/medical.pid" ]; then
        PID=$(cat logs/medical.pid)
        if kill -0 $PID 2>/dev/null; then
            echo -e "${RED}⊘ Stopping Medical Forms Service (PID: $PID)...${NC}"
            kill $PID 2>/dev/null || true
            echo -e "${GREEN}✓ Medical Forms Service stopped${NC}"
        fi
        rm -f logs/medical.pid
    fi

    # Documents Service
    if [ -f "logs/docs.pid" ]; then
        PID=$(cat logs/docs.pid)
        if kill -0 $PID 2>/dev/null; then
            echo -e "${RED}⊘ Stopping Documents Service (PID: $PID)...${NC}"
            kill $PID 2>/dev/null || true
            echo -e "${GREEN}✓ Documents Service stopped${NC}"
        fi
        rm -f logs/docs.pid
    fi
fi

# Kill processes by port (fallback)
echo ""
echo -e "${YELLOW}📋 Checking for processes on service ports...${NC}"

for port in 3001 3002 3003 3004 3005; do
    PID=$(lsof -t -i :$port 2>/dev/null || true)
    if [ -n "$PID" ]; then
        echo -e "${RED}⊘ Found process on port $port (PID: $PID)${NC}"
        kill $PID 2>/dev/null || true
        echo -e "${GREEN}✓ Process on port $port killed${NC}"
    fi
done

echo ""
echo -e "${GREEN}✅ All services stopped${NC}"
echo ""
echo -e "${YELLOW}📌 Logs available in: ./logs/${NC}"
echo ""
