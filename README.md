# GoTask — Weekend 2

REST API built with Go, Gin, GORM, and PostgreSQL.

## Setup

### 1. PostgreSQL (run in psql)
```sql
CREATE DATABASE gotask;
CREATE USER gotask_user WITH PASSWORD 'yourpassword';
GRANT ALL PRIVILEGES ON DATABASE gotask TO gotask_user;
```

### 2. Create your .env
Copy `.env.example` to `.env` and fill in your actual password:
```
cp .env.example .env
```

### 3. Install dependencies
```bash
go mod tidy
```

### 4. Run
```bash
go run main.go
```

You should see:
```
Database connected and migrated successfully.
Server running on port 8080
```

---

## API Endpoints

| Method | Path               | Description              |
|--------|--------------------|--------------------------|
| GET    | /api/v1/tasks      | List all tasks           |
| POST   | /api/v1/tasks      | Create a task            |
| GET    | /api/v1/tasks/:id  | Get a task by ID         |
| PUT    | /api/v1/tasks/:id  | Replace a task (all fields) |
| PATCH  | /api/v1/tasks/:id  | Update specific fields   |
| DELETE | /api/v1/tasks/:id  | Delete a task            |

---

## curl Test Commands

### Create a task
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Buy groceries","description":"Milk, eggs, bread"}'
```

### Create a task with due date
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Submit report","description":"Q2 report","due_date":"2025-06-01T00:00:00Z"}'
```

### List all tasks
```bash
curl http://localhost:8080/api/v1/tasks
```

### Filter by status
```bash
curl "http://localhost:8080/api/v1/tasks?status=pending"
```

### Paginate
```bash
curl "http://localhost:8080/api/v1/tasks?page=1&limit=5"
```

### Get a single task
```bash
curl http://localhost:8080/api/v1/tasks/1
```

### Update a task (PUT — send all fields)
```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Buy groceries","description":"Updated list","status":"in_progress"}'
```

### Patch a task (PATCH — send only what changes)
```bash
curl -X PATCH http://localhost:8080/api/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"status":"done"}'
```

### Delete a task
```bash
curl -X DELETE http://localhost:8080/api/v1/tasks/1
# Returns 204 No Content
```

### Test validation — missing title
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"description":"No title"}'
# Returns 400
```

### Test invalid status
```bash
curl -X PATCH http://localhost:8080/api/v1/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"status":"invalid"}'
# Returns 422
```
