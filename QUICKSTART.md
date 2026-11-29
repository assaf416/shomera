# Perla V2 Quick Start Guide

Get the Perla V2 system up and running in minutes!

## 🎯 5-Minute Setup

### Step 1: Navigate to project
```bash
cd ~/projects/perla-v2
```

### Step 2: Setup Core API
```bash
cd core
cp .env.example .env
# Edit .env if needed (defaults work for local dev)
```

### Step 3: Run the server on port 3001
```bash
# Option A: Using the run script
./run.sh

# Option B: Direct Go command  
go run main.go

# Option C: Run on specific port (e.g., 300)
./run.sh 300
```

The server will:
- ✅ Initialize SQLite database (`perla.db`)
- ✅ Run all migrations
- ✅ Seed data from JSON (if `SEED_DATA_PATH` is set)
- ✅ Start the API server
- ✅ Load admin dashboard

## 🌐 Access the System

After starting, open your browser:

| Service | URL | Purpose |
|---------|-----|---------|
| Admin Dashboard | http://localhost:3001/admin | System management |
| Health Check | http://localhost:3001/health | API health |
| API Docs (Swagger) | http://localhost:3001/swagger | API documentation |
| Employee API | http://localhost:3001/api/v1/employees | Employees endpoint |
| Employer API | http://localhost:3001/api/v1/employers | Employers endpoint |

## 📊 Load Sample Data

The system comes with sample data ready to import!

### Option 1: Auto-load on startup
```bash
cd core
export SEED_DATA_PATH=../import\ data/perla-export-tables.json
go run main.go
```

### Option 2: Manual seed via API
```bash
curl -X POST http://localhost:3001/api/v1/admin/seed \
  -H "Content-Type: application/json" \
  -d '{"data_path": "../import data/perla-export-tables.json"}'
```

## 🔧 Configuration

Edit `core/.env` to customize:

```env
# Server
PORT=3001                                              # Server port
ENV=development                                        # development or production
LOG_LEVEL=info                                         # info or debug

# SQLite (local development)
SQLITE_PATH=./perla.db                                # Database file path

# PostgreSQL (production)
POSTGRES_USER=postgres
POSTGRES_PASSWORD=password
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_DB=perla_v2

# Optional
SEED_DATA_PATH=../import\ data/perla-export-tables.json
```

## 🐘 Using PostgreSQL Locally

### Start PostgreSQL with Docker Compose
```bash
docker-compose up -d
```

This starts:
- PostgreSQL on `localhost:5432`
- pgAdmin on `http://localhost:5050`

### Configure Core API for PostgreSQL
```bash
cd core

# Edit .env
ENV=production
POSTGRES_HOST=localhost
POSTGRES_USER=postgres
POSTGRES_PASSWORD=perla-dev-password
POSTGRES_DB=perla_v2

# Run
go run main.go
```

## 📝 Common Tasks

### View API Documentation
```
Open: http://localhost:3001/swagger/index.html
```

### Check System Statistics
```bash
curl http://localhost:3001/api/v1/admin/stats
```

### List Employees
```bash
curl http://localhost:3001/api/v1/employees?limit=10
```

### Create New Employee
```bash
curl -X POST http://localhost:3001/api/v1/employees \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "John",
    "last_name": "Doe",
    "passport": "T12345678",
    "country": "Thailand",
    "phone_no": "050-1234567"
  }'
```

### Create API Token
```bash
curl -X POST http://localhost:3001/api/v1/admin/tokens \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My Integration",
    "email": "admin@example.com",
    "company": "My Company"
  }'
```

## 🚀 Run All Services

After Core API is working, you can start other services:

### Terminal 1: Core API
```bash
cd core
go run main.go
```

### Terminal 2: Agent Web App (Coming soon)
```bash
cd agent-web
go run main.go
```

### Terminal 3: Employer Web App (Coming soon)
```bash
cd employer-web
go run main.go
```

## 🛠️ Using Make Commands

```bash
make install      # Install dependencies
make build        # Build all services
make run-core     # Run Core API on port 3001
make run-agent    # Run Agent app on port 3002
make run-employer # Run Employer app on port 3003
make seed         # Seed database with import data
make clean        # Clean build artifacts and DB
```

## ⚡ Quick Fixes

### "Database is locked" error
```bash
# Reset the database
rm core/perla.db

# Restart the server
./run.sh
```

### "Port already in use"
```bash
# Run on different port
./run.sh 3002

# Or kill the process using the port
lsof -i :3001
kill -9 <PID>
```

### "Template not found" error
```bash
# Make sure you're in the core directory
cd core

# Or use full path
go run /full/path/to/main.go
```

## 📚 Next Steps

1. **Explore the API** - Check all endpoints at `/swagger`
2. **Create API tokens** - For external integrations
3. **Set up PostgreSQL** - For production use
4. **Configure i18n** - Add Hebrew translations
5. **Build Agent Web App** - Start developing employee interface
6. **Build Employer Web App** - Develop employer features

## 💡 Tips

- **Keep It Running**: Use `tmux` or `screen` to keep terminal sessions open
- **Monitor Logs**: Set `LOG_LEVEL=debug` to see detailed logs
- **Test API**: Use Postman, Insomnia, or `curl` to test endpoints
- **Hot Reload**: Use `air` for auto-reload on code changes
  ```bash
  go install github.com/cosmtrek/air@latest
  air
  ```

## 🆘 Troubleshooting

### "Cannot connect to database"
- For SQLite: Check if `perla.db` file exists and is writable
- For PostgreSQL: Verify connection string and docker-compose is running

### "Port 3001 already in use"
```bash
# Find and kill the process
lsof -i :3001 | grep LISTEN | awk '{print $2}' | xargs kill -9
```

### "Go module errors"
```bash
cd core
go mod tidy
go mod download
```

## 📞 Need Help?

1. Check the [README.md](./README.md) for detailed documentation
2. Review the database schema in [Schema Overview](./README.md#-database-schema)
3. Check API endpoints in [API Documentation](./README.md#-api-documentation)

---

**Happy coding! 🎉**
