# Perla V2 - Run All Services Locally

A comprehensive guide to running all Perla V2 services locally on different ports.

## 🚀 Quick Start (60 seconds)

```bash
cd ~/projects/perla-v2

# Option 1: Run all services in background
./run-all.sh

# Option 2: Run all services with tmux (interactive)
./run-all.sh tmux

# Option 3: Run all services with Docker Compose
docker-compose up -d
```

Then visit:
- **Core API:** http://localhost:3001/admin
- **Health Check:** http://localhost:3001/health
- **API Base:** http://localhost:3001/api/v1

---

## 🛠️ Three Ways to Run Services

### Method 1: Background Processes (Simple)

**Start all services:**
```bash
./run-all.sh
```

**What it does:**
- Starts each service in background
- Logs to `logs/` directory
- Saves PIDs for easy cleanup
- Shows summary of running services

**View logs:**
```bash
tail -f logs/core.log
tail -f logs/agent.log
tail -f logs/employer.log
tail -f logs/medical.log
tail -f logs/docs.log
```

**Stop all services:**
```bash
./stop-all.sh
```

---

### Method 2: Tmux (Interactive)

**Start with tmux:**
```bash
./run-all.sh tmux
```

**What it does:**
- Creates tmux session `perla-v2` with separate windows
- Each service runs in its own window
- Easy to switch between services
- Real-time log viewing in each window

**Tmux commands:**
```bash
# View all windows
tmux list-windows -t perla-v2

# Switch to Core API window
tmux select-window -t perla-v2:0

# View service output
tmux capture-pane -t perla-v2:0 -p

# Attach to session
tmux attach-session -t perla-v2

# Stop all services
tmux kill-session -t perla-v2
```

**Window layout:**
```
Window 0: Core API          (port 3001)
Window 1: Agent Web App     (port 3002)
Window 2: Employer Web App  (port 3003)
Window 3: Medical Forms     (port 3004)
Window 4: Documents         (port 3005)
```

---

### Method 3: Docker Compose (Containerized)

**Start with Docker:**
```bash
docker-compose up -d
```

**What it does:**
- Starts PostgreSQL database
- Starts pgAdmin for database management
- Starts Core API service
- Other services commented out (ready for implementation)

**Docker commands:**
```bash
# View running containers
docker-compose ps

# View logs
docker-compose logs -f core-api

# View all logs
docker-compose logs -f

# Stop all services
docker-compose down

# Restart services
docker-compose restart

# Rebuild images
docker-compose build --no-cache
```

**Access points:**
```
Core API:    http://localhost:3001
pgAdmin:     http://localhost:5050
PostgreSQL:  localhost:5432
```

---

## 📊 Service Ports

| Service | Port | URL | Status |
|---------|------|-----|--------|
| Core API | 3001 | http://localhost:3001 | ✅ Ready |
| Agent Web App | 3002 | http://localhost:3002 | 🚧 Not Implemented |
| Employer Web App | 3003 | http://localhost:3003 | 🚧 Not Implemented |
| Medical Forms | 3004 | http://localhost:3004 | 🚧 Not Implemented |
| Documents | 3005 | http://localhost:3005 | 🚧 Not Implemented |
| PostgreSQL | 5432 | localhost:5432 | 📦 Docker Only |
| pgAdmin | 5050 | http://localhost:5050 | 📦 Docker Only |

---

## 🔗 Useful URLs

### Core API
- **Admin Dashboard:** http://localhost:3001/admin
- **Health Check:** http://localhost:3001/health
- **API Base:** http://localhost:3001/api/v1
- **API Docs (Swagger):** http://localhost:3001/swagger (when implemented)

### Database (Docker Compose)
- **pgAdmin:** http://localhost:5050
  - Email: admin@perla.local
  - Password: admin

---

## 📝 Example Requests

### Login
```bash
curl -X POST http://localhost:3001/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{
    "email": "agent@test.com",
    "password": "password123"
  }'
```

### Get Current User
```bash
curl -X GET http://localhost:3001/api/v1/auth/me \
  -H "Authorization: Bearer <access_token>"
```

### List Employees
```bash
curl -X GET http://localhost:3001/api/v1/employees
```

### Get System Stats
```bash
curl -X GET http://localhost:3001/api/v1/admin/stats
```

---

## 🔧 Configuration

### Environment Variables

Each service reads from `.env` file or environment variables:

```env
# Server
ENV=development                    # development or production
PORT=3001                         # Service port
LOG_LEVEL=info                    # info or debug

# SQLite (Local Development)
SQLITE_PATH=./perla.db           # Database file path

# PostgreSQL (Docker Compose)
POSTGRES_USER=postgres
POSTGRES_PASSWORD=perla-dev-password
POSTGRES_HOST=postgres           # Docker service name
POSTGRES_PORT=5432
POSTGRES_DB=perla_v2

# JWT
JWT_SECRET=dev-secret-change-in-production

# Data Import
SEED_DATA_PATH=../import\ data/perla-export-tables.json
```

### SQLite (Default - Development)

Runs locally with SQLite database file `perla.db`:
```bash
./run-all.sh
```

No additional setup needed!

### PostgreSQL (Docker Compose)

Requires Docker and Docker Compose:
```bash
docker-compose up -d
```

Automatically manages PostgreSQL database.

---

## 🛑 Stopping Services

### Stop Background Services
```bash
./stop-all.sh
```

### Stop Tmux Session
```bash
tmux kill-session -t perla-v2
```

### Stop Docker Services
```bash
docker-compose down
```

### Kill Processes by Port
```bash
# Kill on port 3001
lsof -ti:3001 | xargs kill -9

# Kill on all service ports
for port in 3001 3002 3003 3004 3005; do
  lsof -ti:$port | xargs kill -9 2>/dev/null || true
done
```

---

## 🐛 Troubleshooting

### "Port already in use"
```bash
# Find process using port
lsof -i :3001

# Kill process
kill -9 <PID>

# Or use stop script
./stop-all.sh
```

### "Database is locked"
```bash
# Remove old SQLite database
rm perla.db

# Restart services
./run-all.sh
```

### "Module not found" errors
```bash
# Update Go modules in core
cd core
go mod tidy
go mod download
cd ..

# Try again
./run-all.sh
```

### "Docker image build failed"
```bash
# Rebuild without cache
docker-compose build --no-cache

# Try again
docker-compose up -d
```

### Services not starting
```bash
# Check logs
tail -f logs/core.log

# Check if ports are available
netstat -tuln | grep -E '3001|3002|3003|3004|3005'

# Check Docker logs
docker-compose logs core-api
```

---

## 📊 Logs

### Background Mode
Logs stored in `logs/` directory:
```
logs/
├── core.log          # Core API logs
├── agent.log         # Agent Web App logs
├── employer.log      # Employer Web App logs
├── medical.log       # Medical Forms logs
├── docs.log          # Documents Service logs
├── core.pid          # Core API process ID
├── agent.pid         # Agent process ID
└── ...
```

**View logs:**
```bash
tail -f logs/core.log
grep "error" logs/core.log
```

### Tmux Mode
View logs directly in tmux windows:
```bash
tmux capture-pane -t perla-v2:0 -p | tail -20
```

### Docker Mode
View logs via docker-compose:
```bash
docker-compose logs core-api
docker-compose logs -f
```

---

## 🔄 Workflow

### Full Development Cycle
```bash
# 1. Start all services
./run-all.sh

# 2. Test API
curl http://localhost:3001/health

# 3. Work on features
# Edit code in your editor...

# 4. Services auto-reload (if using air)
# Or restart:
./stop-all.sh
./run-all.sh

# 5. Run tests
make test

# 6. When done
./stop-all.sh
```

### Docker Development
```bash
# 1. Start services
docker-compose up -d

# 2. View logs
docker-compose logs -f core-api

# 3. Access database
# pgAdmin: http://localhost:5050

# 4. Stop services
docker-compose down
```

---

## 🚀 Auto-Reload Development

For automatic code reloading during development:

```bash
# Install air (Go live reload)
go install github.com/cosmtrek/air@latest

# In each service directory:
cd core
air  # Auto-reloads on file changes

# Or configure with .air.toml
# See: https://github.com/cosmtrek/air
```

---

## 📌 Quick Reference

```bash
# Start all services
./run-all.sh                    # Background mode
./run-all.sh tmux              # Tmux mode
docker-compose up -d           # Docker mode

# Stop all services
./stop-all.sh                   # Background mode
tmux kill-session -t perla-v2  # Tmux mode
docker-compose down            # Docker mode

# View logs
tail -f logs/core.log          # Background mode
tmux capture-pane -t perla-v2:0 -p  # Tmux mode
docker-compose logs -f         # Docker mode

# Access services
http://localhost:3001/admin    # Core API Admin
http://localhost:3001/health   # Health Check
http://localhost:3001/api/v1   # API Base
http://localhost:5050          # pgAdmin (Docker)

# Test endpoint
curl http://localhost:3001/health
```

---

## ✨ Next Steps

1. **Core API is running** ✅
2. **Implement Agent Web App** (port 3002)
3. **Implement Employer Web App** (port 3003)
4. **Implement Medical Forms** (port 3004)
5. **Implement Documents Service** (port 3005)

Each service will automatically run on its designated port once implemented!

---

**Happy development! 🚀**
