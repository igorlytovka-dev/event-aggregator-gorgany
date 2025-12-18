# Event Aggregator API - Developer Guide

## Overview

Event Aggregator API collects and stores analytics events from websites. Built with Go and the Gorgany framework.

---

## Quick Start

```bash
# 1. Start PostgreSQL
docker-compose up -d postgres

# 2. Configure environment
cp .env.example .env
# Edit .env with your credentials

# 3. Install dependencies
go mod download

# 4. Run migrations
go run cmd/cli.go db:migrate up

# 5. Seed sample data (optional)
go run cmd/cli.go db:seed

# 6. Start server
go run cmd/server.go
```

Server runs at `http://localhost:8080`

---

## Project Structure

```
event-aggregator-gorgany/
├── cmd/
│   ├── server.go              # HTTP server entry point
│   └── cli.go                 # CLI commands entry point
│
├── pkg/
│   ├── model/                 # Data structures
│   │   └── event.go           # Event model and DTOs
│   │
│   ├── controller/            # HTTP handlers
│   │   ├── event_controller.go
│   │   └── health_controller.go
│   │
│   ├── service/               # Business logic
│   │   └── event_service.go
│   │
│   ├── middleware/            # Request interceptors
│   │   └── bearer_auth_middleware.go
│   │
│   └── provider/              # Dependency injection
│       ├── bootstrapper.go
│       └── migration_provider.go
│
├── migrations/                # Database migrations
├── seeders/                   # Database seeders
├── config/config.yaml         # App configuration
└── .env                       # Environment variables
```

---

## Configuration

### Environment Variables (`.env`)

```bash
# Database (Local PostgreSQL)
DB_HOST=localhost
DB_PORT=5432
DB_NAME=events_db
DB_USER=postgres
DB_PASSWORD=password
DB_SSL=disable

# Database (Supabase)
# DB_HOST=db.xxxx.supabase.co
# DB_PORT=5432
# DB_NAME=postgres
# DB_USER=postgres
# DB_PASSWORD=your_password
# DB_SSL=require

# API
API_TOKEN=your_secure_token
MODE=dev
```

### App Config (`config/config.yaml`)

Key settings:
- `app.server.port` - HTTP port (default: 8080)
- `databases.default` - Database connection
- `api.token` - API authentication token

---

## API Endpoints

### Health Check

```bash
GET /api/health
```

Response:
```json
{"status": "healthy", "timestamp": "2025-12-18T07:00:00Z"}
```

### Create Event

```bash
POST /api/events
Authorization: Bearer <API_TOKEN>
Content-Type: application/json

{
  "event_name": "page_view",
  "site": "example.com",
  "session_id": "550e8400-e29b-41d4-a716-446655440000",
  "url": "https://example.com/page",
  "event_type": "pageview",
  "metadata": {"page_title": "Home"}
}
```

Response (201):
```json
{
  "success": true,
  "event": {
    "id": "uuid",
    "event_name": "page_view",
    "site": "example.com",
    "session_id": "uuid",
    "created_at": "2025-12-18T07:00:00Z"
  }
}
```

### List Events

```bash
GET /api/events?site=example.com&limit=50
Authorization: Bearer <API_TOKEN>
```

Query Parameters:
| Parameter | Description |
|-----------|-------------|
| `site` | Filter by site domain |
| `event_name` | Filter by event name |
| `start_date` | Filter from date (RFC3339) |
| `end_date` | Filter to date (RFC3339) |
| `limit` | Max results (default: 100, max: 1000) |
| `offset` | Pagination offset |

Response (200):
```json
{
  "success": true,
  "events": [...],
  "total": 150,
  "limit": 50,
  "offset": 0
}
```

---

## Database

### Event Model

| Field | Type | Description |
|-------|------|-------------|
| `id` | UUID | Primary key (auto-generated) |
| `site` | string | Website domain |
| `session_id` | UUID | Browser session ID |
| `visitor_id` | UUID | Unique visitor ID |
| `event_type` | string | Event category (pageview, click, custom) |
| `event_name` | string | Specific event name |
| `url` | string | Page URL |
| `referrer` | string | Referrer URL |
| `ip` | string | Client IP address |
| `user_agent` | string | Browser user agent |
| `metadata` | JSONB | Custom event data |
| `created_at` | timestamp | Event timestamp |

### Migrations

```bash
# Run all pending migrations
go run cmd/cli.go db:migrate up

# Rollback last migration
go run cmd/cli.go db:migrate down
```

### Seeders

```bash
# Seed sample data
go run cmd/cli.go db:seed
```

---

## Adding New Features

### 1. Add a New Endpoint

**Step 1: Create/update model** (`pkg/model/`)
```go
type MyRequest struct {
    Name string `json:"name" validate:"required"`
}
```

**Step 2: Add service method** (`pkg/service/`)
```go
func (s *EventService) MyMethod(req *model.MyRequest) error {
    // Business logic here
    return nil
}
```

**Step 3: Add controller handler** (`pkg/controller/`)
```go
func (c *EventController) MyHandler(message core.HttpMessage) {
    // Parse request, call service, return response
    message.Response().JSON(response, 200)
}
```

**Step 4: Register route** (in controller's `GetRoutes()`)
```go
&router.RouteConfig{
    Path:    "/my-endpoint",
    Method:  core.POST,
    Handler: c.MyHandler,
    Namespace: string(core.Api),
}
```

### 2. Add a New Migration

Create `migrations/002_add_column.go`:
```go
package migrations

import "gorm.io/gorm"

type AddColumnMigration struct{}

func (m *AddColumnMigration) Name() string {
    return "002_add_column"
}

func (m *AddColumnMigration) Up(db *gorm.DB) error {
    return db.Exec("ALTER TABLE events ADD COLUMN new_field VARCHAR(255)").Error
}

func (m *AddColumnMigration) Down(db *gorm.DB) error {
    return db.Exec("ALTER TABLE events DROP COLUMN new_field").Error
}
```

Register in `pkg/provider/migration_provider.go`:
```go
dataContext.AddMigration(&migrations.AddColumnMigration{})
```

### 3. Add Middleware

Create `pkg/middleware/my_middleware.go`:
```go
type MyMiddleware struct{}

func (m *MyMiddleware) Handle(next func(core.HttpMessage)) func(core.HttpMessage) {
    return func(message core.HttpMessage) {
        // Before handler
        next(message)
        // After handler
    }
}
```

Apply to route:
```go
Middlewares: []core.IMiddleware{&middleware.MyMiddleware{}}
```

---

## CLI Commands

| Command | Description |
|---------|-------------|
| `go run cmd/server.go` | Start HTTP server |
| `go run cmd/cli.go db:migrate up` | Run migrations |
| `go run cmd/cli.go db:migrate down` | Rollback migration |
| `go run cmd/cli.go db:seed` | Seed database |

---

## Testing

```bash
# Health check
curl http://localhost:8080/api/health

# Create event
curl -X POST http://localhost:8080/api/events \
  -H "Authorization: Bearer your_token" \
  -H "Content-Type: application/json" \
  -d '{"event_name":"test","site":"example.com","session_id":"550e8400-e29b-41d4-a716-446655440000","url":"https://example.com"}'

# List events
curl -H "Authorization: Bearer your_token" \
  "http://localhost:8080/api/events?site=example.com&limit=10"
```

---

## Deployment

### Using Supabase

1. Create project at https://supabase.com
2. Get connection details from **Project Settings → Database**
3. Update `.env`:
   ```bash
   DB_HOST=db.xxxx.supabase.co
   DB_PORT=5432
   DB_NAME=postgres
   DB_USER=postgres
   DB_PASSWORD=your_password
   DB_SSL=require
   ```
4. Run migrations: `go run cmd/cli.go db:migrate up`

### Build for Production

```bash
go build -o event-aggregator cmd/server.go
./event-aggregator
```
