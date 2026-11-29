#!/bin/bash

# Perla V2 - Run All Services Locally
# This script starts all services on different ports in separate processes

set -e

# Color codes
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Configuration
CORE_PORT=3001
AGENT_PORT=3002
EMPLOYER_PORT=3003
MEDICAL_PORT=3004
DOCS_PORT=3005

echo -e "${BLUE}╔════════════════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║   Perla V2 - Running All Services Locally              ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════════════════════╝${NC}"
echo ""

# Check if running all in background or with tmux
USE_TMUX=${1:-""}

if [ "$USE_TMUX" == "tmux" ]; then
    echo -e "${YELLOW}📋 Starting services with tmux...${NC}"
    run_with_tmux
elif [ "$USE_TMUX" == "parallel" ]; then
    echo -e "${YELLOW}📋 Starting services in parallel...${NC}"
    run_parallel
else
    echo -e "${YELLOW}📋 Starting services in background...${NC}"
    run_background
fi

print_summary
}

run_tmux() {
    # Create a new tmux session
    SESSION_NAME="perla-v2"

    if tmux has-session -t $SESSION_NAME 2>/dev/null; then
        echo -e "${RED}✗ tmux session '$SESSION_NAME' already exists${NC}"
        echo "Kill it with: tmux kill-session -t $SESSION_NAME"
        exit 1
    fi

    tmux new-session -d -s $SESSION_NAME -x 200 -y 50

    # Core API
    echo -e "${GREEN}✓ Starting Core API on port ${CORE_PORT}...${NC}"
    tmux new-window -t $SESSION_NAME -n "core" -c "$(pwd)/core"
    tmux send-keys -t $SESSION_NAME:core "PORT=$CORE_PORT go run main.go" Enter
    sleep 2

    # Agent Web App
    if [ -f "agent-web/main.go" ]; then
        echo -e "${GREEN}✓ Starting Agent Web App on port ${AGENT_PORT}...${NC}"
        tmux new-window -t $SESSION_NAME -n "agent" -c "$(pwd)/agent-web"
        tmux send-keys -t $SESSION_NAME:agent "PORT=$AGENT_PORT go run main.go" Enter
        sleep 1
    else
        echo -e "${YELLOW}⊘ Agent Web App not yet implemented${NC}"
    fi

    # Employer Web App
    if [ -f "employer-web/main.go" ]; then
        echo -e "${GREEN}✓ Starting Employer Web App on port ${EMPLOYER_PORT}...${NC}"
        tmux new-window -t $SESSION_NAME -n "employer" -c "$(pwd)/employer-web"
        tmux send-keys -t $SESSION_NAME:employer "PORT=$EMPLOYER_PORT go run main.go" Enter
        sleep 1
    else
        echo -e "${YELLOW}⊘ Employer Web App not yet implemented${NC}"
    fi

    # Medical Forms Service
    if [ -f "medical-forms/main.go" ]; then
        echo -e "${GREEN}✓ Starting Medical Forms Service on port ${MEDICAL_PORT}...${NC}"
        tmux new-window -t $SESSION_NAME -n "medical" -c "$(pwd)/medical-forms"
        tmux send-keys -t $SESSION_NAME:medical "PORT=$MEDICAL_PORT go run main.go" Enter
        sleep 1
    else
        echo -e "${YELLOW}⊘ Medical Forms Service not yet implemented${NC}"
    fi

    # Documents Service
    if [ -f "documents/main.go" ]; then
        echo -e "${GREEN}✓ Starting Documents Service on port ${DOCS_PORT}...${NC}"
        tmux new-window -t $SESSION_NAME -n "docs" -c "$(pwd)/documents"
        tmux send-keys -t $SESSION_NAME:docs "PORT=$DOCS_PORT go run main.go" Enter
        sleep 1
    else
        echo -e "${YELLOW}⊘ Documents Service not yet implemented${NC}"
    fi

    echo ""
    echo -e "${GREEN}✅ All services started in tmux session: $SESSION_NAME${NC}"
    echo ""
    echo "📌 Tmux Commands:"
    echo "   tmux attach-session -t $SESSION_NAME        # Attach to session"
    echo "   tmux list-windows -t $SESSION_NAME          # List windows"
    echo "   tmux select-window -t $SESSION_NAME:0       # Switch to window"
    echo "   tmux kill-session -t $SESSION_NAME          # Stop all services"
    echo ""
    echo "Starting tmux session..."
    tmux attach-session -t $SESSION_NAME
}

run_background() {
    # Create logs directory
    mkdir -p logs

    # Core API
    echo -e "${GREEN}✓ Starting Core API on port ${CORE_PORT}...${NC}"
    cd core && PORT=$CORE_PORT go run main.go > ../logs/core.log 2>&1 &
    CORE_PID=$!
    echo $CORE_PID > ../logs/core.pid
    cd ..
    sleep 2

    # Agent Web App
    if [ -f "agent-web/main.go" ]; then
        echo -e "${GREEN}✓ Starting Agent Web App on port ${AGENT_PORT}...${NC}"
        cd agent-web && PORT=$AGENT_PORT go run main.go > ../logs/agent.log 2>&1 &
        AGENT_PID=$!
        echo $AGENT_PID > ../logs/agent.pid
        cd ..
        sleep 1
    else
        echo -e "${YELLOW}⊘ Agent Web App not yet implemented${NC}"
    fi

    # Employer Web App
    if [ -f "employer-web/main.go" ]; then
        echo -e "${GREEN}✓ Starting Employer Web App on port ${EMPLOYER_PORT}...${NC}"
        cd employer-web && PORT=$EMPLOYER_PORT go run main.go > ../logs/employer.log 2>&1 &
        EMPLOYER_PID=$!
        echo $EMPLOYER_PID > ../logs/employer.pid
        cd ..
        sleep 1
    else
        echo -e "${YELLOW}⊘ Employer Web App not yet implemented${NC}"
    fi

    # Medical Forms Service
    if [ -f "medical-forms/main.go" ]; then
        echo -e "${GREEN}✓ Starting Medical Forms Service on port ${MEDICAL_PORT}...${NC}"
        cd medical-forms && PORT=$MEDICAL_PORT go run main.go > ../logs/medical.log 2>&1 &
        MEDICAL_PID=$!
        echo $MEDICAL_PID > ../logs/medical.pid
        cd ..
        sleep 1
    else
        echo -e "${YELLOW}⊘ Medical Forms Service not yet implemented${NC}"
    fi

    # Documents Service
    if [ -f "documents/main.go" ]; then
        echo -e "${GREEN}✓ Starting Documents Service on port ${DOCS_PORT}...${NC}"
        cd documents && PORT=$DOCS_PORT go run main.go > ../logs/docs.log 2>&1 &
        DOCS_PID=$!
        echo $DOCS_PID > ../logs/docs.pid
        cd ..
        sleep 1
    else
        echo -e "${YELLOW}⊘ Documents Service not yet implemented${NC}"
    fi
}

run_parallel() {
    mkdir -p logs

    # Function to run a service
    run_service() {
        local service=$1
        local port=$2
        cd "$service" && PORT=$port go run main.go > ../logs/${service}.log 2>&1
    }

    # Export function for parallel
    export -f run_service

    # Services to run
    services=()
    [ -f "core/main.go" ] && services+=("core:$CORE_PORT")
    [ -f "agent-web/main.go" ] && services+=("agent-web:$AGENT_PORT")
    [ -f "employer-web/main.go" ] && services+=("employer-web:$EMPLOYER_PORT")
    [ -f "medical-forms/main.go" ] && services+=("medical-forms:$MEDICAL_PORT")
    [ -f "documents/main.go" ] && services+=("documents:$DOCS_PORT")

    # Run all services in parallel
    for service_port in "${services[@]}"; do
        IFS=':' read -r service port <<< "$service_port"
        echo -e "${GREEN}✓ Starting $service on port $port...${NC}"
        run_service "$service" "$port" &
    done

    wait
}

print_summary() {
    echo ""
    echo -e "${BLUE}╔════════════════════════════════════════════════════════╗${NC}"
    echo -e "${BLUE}║              Services Running Summary                  ║${NC}"
    echo -e "${BLUE}╚════════════════════════════════════════════════════════╝${NC}"
    echo ""

    echo -e "${GREEN}✅ Core API${NC}"
    echo "   URL: http://localhost:$CORE_PORT"
    echo "   Admin: http://localhost:$CORE_PORT/admin"
    echo "   Health: http://localhost:$CORE_PORT/health"
    echo "   API: http://localhost:$CORE_PORT/api/v1"
    echo ""

    if [ -f "agent-web/main.go" ]; then
        echo -e "${GREEN}✅ Agent Web App${NC}"
        echo "   URL: http://localhost:$AGENT_PORT"
        echo ""
    fi

    if [ -f "employer-web/main.go" ]; then
        echo -e "${GREEN}✅ Employer Web App${NC}"
        echo "   URL: http://localhost:$EMPLOYER_PORT"
        echo ""
    fi

    if [ -f "medical-forms/main.go" ]; then
        echo -e "${GREEN}✅ Medical Forms Service${NC}"
        echo "   URL: http://localhost:$MEDICAL_PORT"
        echo ""
    fi

    if [ -f "documents/main.go" ]; then
        echo -e "${GREEN}✅ Documents Service${NC}"
        echo "   URL: http://localhost:$DOCS_PORT"
        echo ""
    fi

    echo -e "${YELLOW}📋 Available Commands:${NC}"
    echo "   ./stop-all.sh              - Stop all services"
    echo "   ./run-all.sh tmux          - Run with tmux"
    echo "   ./run-all.sh parallel      - Run with GNU parallel"
    echo "   tail -f logs/core.log      - View service logs"
    echo ""
    echo -e "${YELLOW}🧪 Test Authentication:${NC}"
    echo "   curl -X POST http://localhost:$CORE_PORT/api/v1/auth/login \\"
    echo "     -H 'Content-Type: application/json' \\"
    echo "     -d '{\"email\":\"agent@test.com\",\"password\":\"password123\"}'"
    echo ""
}

# Main execution
main() {
    if [ "$USE_TMUX" == "tmux" ]; then
        run_tmux
    elif [ "$USE_TMUX" == "parallel" ]; then
        run_parallel
        print_summary
    else
        run_background
        print_summary

        echo -e "${YELLOW}📌 Services running in background...${NC}"
        echo "   To view logs: tail -f logs/core.log"
        echo "   To stop all: ./stop-all.sh"
        echo ""
    fi
}

main "$@"
