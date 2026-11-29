# 🚀 START HERE - Perla V2 Core API

## Get Running in 60 Seconds

```bash
cd ~/projects/perla-v2/core
export SEED_DATA_PATH=../import\ data/perla-export-tables.json
./run.sh
```

Then open: **http://localhost:3001/admin**

---

## Run on Port 300 (Requires Admin)

```bash
cd ~/projects/perla-v2/core
sudo ./run.sh 300
```

Then open: **http://localhost:300/admin**

---

## What You Get

✅ **Core API** - Full REST API with 20+ endpoints  
✅ **Admin Dashboard** - Real-time system statistics  
✅ **Database** - SQLite locally, PostgreSQL ready  
✅ **Sample Data** - Pre-loaded from JSON export  
✅ **Health Checks** - System monitoring endpoints  
✅ **API Tokens** - For third-party integrations  

---

## Access Points

| Service | URL | Purpose |
|---------|-----|---------|
| Admin Dashboard | http://localhost:3001/admin | System management |
| Health Check | http://localhost:3001/health | API status |
| Employee API | http://localhost:3001/api/v1/employees | Manage employees |
| Employer API | http://localhost:3001/api/v1/employers | Manage employers |
| System Stats | http://localhost:3001/api/v1/admin/stats | View statistics |

---

## Example API Calls

### Get All Employees
```bash
curl http://localhost:3001/api/v1/employees
```

### Get System Stats
```bash
curl http://localhost:3001/api/v1/admin/stats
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

---

## Troubleshooting

### "Port already in use"
```bash
# Kill the process using port 3001
lsof -i :3001 | grep LISTEN | awk '{print $2}' | xargs kill -9

# Then try again
./run.sh
```

### "Database is locked"
```bash
# Remove old database
rm perla.db

# Restart
./run.sh
```

### "Module not found errors"
```bash
# Update Go modules
go mod tidy
go mod download

# Try again
go run main.go
```

---

## Common Commands

```bash
# From ~/projects/perla-v2/

# Install dependencies
make install

# Run Core API
make run-core

# Seed database
make seed

# Clean artifacts
make clean

# Start PostgreSQL
docker-compose up
```

---

## Read More

- **5-min Setup:** [QUICKSTART.md](./QUICKSTART.md)
- **Full Docs:** [README.md](./README.md)
- **Architecture:** [ARCHITECTURE.md](./ARCHITECTURE.md)
- **What's Built:** [PROJECT_SETUP.md](./PROJECT_SETUP.md)

---

## Next: Building Web Apps

After Core API is running, build the other services:

```bash
# Terminal 2: Agent Web App
cd ~/projects/perla-v2/agent-web
go run main.go

# Terminal 3: Employer Web App
cd ~/projects/perla-v2/employer-web
go run main.go
```

---

**Ready? Let's go!** 🎉

```bash
cd ~/projects/perla-v2/core
./run.sh
```
