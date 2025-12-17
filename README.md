# Event Aggregator API (Gorgany)

A high-performance event aggregation system built with the Gorgany Go framework. This API receives, stores, and retrieves event data from multiple sites, with all data persisted in PostgreSQL.

This is a Go port of the original Cloudflare Workers + Hono implementation.

## Features

- **Fast & Scalable**: Built on Go with Gorgany framework
- **Type-Safe**: Full Go type safety with validation
- **Secure**: Bearer token authentication for all API endpoints
- **CORS Support**: Configured for cross-origin requests
- **Filtering & Pagination**: Advanced query capabilities for event retrieval

## Tech Stack

- **Runtime**: Go 1.24+
- **Framework**: Gorgany
- **Validation**: go-playground/validator
- **Database**: PostgreSQL (via GORM)
- **Router**: Chi

## Prerequisites

- Go 1.24+
- PostgreSQL database (or Supabase)

## Setup Instructions

### 1. Install Dependencies

```bash
cd event-aggregator-gorgany
go mod tidy
```

### 2. Configure Environment Variables

1. Copy `.env.example` to `.env`:
   ```bash
   cp .env.example .env
   ```

2. Edit `.env` and add your actual values:
   ```
   DB_HOST=your_database_host
   DB_PORT=5432
   DB_NAME=your_database_name
   DB_USER=your_database_user
   DB_PASSWORD=your_database_password
   API_TOKEN=your_secure_api_token_here
   ```

### 3. Run Database Migration

```bash
go run cmd/cli.go migrate
```

### 4. Run Development Server

```bash
go run cmd/server.go
```

The API will be available at `http://localhost:8080`

## API Endpoints

### POST /api/events

Create a new event.

**Headers:**
- `Authorization: Bearer <token>` (required)
- `Content-Type: application/json`

**Request Body:**
```json
{
  "event_name": "page_view",
  "site": "example.com",
  "session_id": "550e8400-e29b-41d4-a716-446655440000",
  "visitor_id": "550e8400-e29b-41d4-a716-446655440001",
  "event_type": "custom",
  "url": "https://example.com/page",
  "user_agent": "Mozilla/5.0...",
  "ip": "192.168.1.1",
  "referrer": "https://google.com",
  "metadata": {
    "custom_field": "value"
  }
}
```

**Response (201):**
```json
{
  "success": true,
  "event": {
    "id": "event-id",
    "event_name": "page_view",
    "site": "example.com",
    "session_id": "550e8400-e29b-41d4-a716-446655440000",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

### GET /api/events

Retrieve events with optional filters.

**Headers:**
- `Authorization: Bearer <token>` (required)

**Query Parameters:**
- `site` (optional): Filter by site/domain
- `event_name` (optional): Filter by event name
- `start_date` (optional): Start date for date range filter (ISO 8601)
- `end_date` (optional): End date for date range filter (ISO 8601)
- `limit` (optional): Number of events to return (default: 100, max: 1000)
- `offset` (optional): Offset for pagination (default: 0)

**Example Request:**
```
GET /api/events?site=example.com&event_name=page_view&limit=50
```

**Response (200):**
```json
{
  "success": true,
  "events": [
    {
      "id": "event-id",
      "event_name": "page_view",
      "site": "example.com",
      "session_id": "session-id",
      "visitor_id": "visitor-id",
      "event_type": "custom",
      "user_agent": "Mozilla/5.0...",
      "ip": "192.168.1.1",
      "referrer": "https://google.com",
      "url": "https://example.com/page",
      "metadata": {},
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "total": 150,
  "limit": 50,
  "offset": 0
}
```

### GET /health

Health check endpoint (no authentication required).

**Response (200):**
```json
{
  "status": "healthy",
  "timestamp": "2024-01-01T00:00:00.000Z"
}
```

## Database Schema

The events table structure:

```sql
CREATE TABLE events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    site VARCHAR(255) NOT NULL,
    session_id UUID NOT NULL,
    visitor_id UUID NOT NULL,
    event_type VARCHAR(50) NOT NULL,
    event_name VARCHAR(255),
    ip INET,
    user_agent TEXT,
    url TEXT NOT NULL,
    referrer TEXT,
    metadata JSONB DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

Indexes are created for optimal query performance on commonly filtered fields.

## Project Structure

```
event-aggregator-gorgany/
├── cmd/
│   ├── server.go          # HTTP server entry point
│   └── cli.go             # CLI commands entry point
├── pkg/
│   ├── model/             # Data models
│   │   └── event.go       # Event model and DTOs
│   ├── controller/        # HTTP controllers
│   │   ├── event_controller.go
│   │   └── health_controller.go
│   ├── service/           # Business logic
│   │   └── event_service.go
│   ├── middleware/        # Custom middleware
│   │   └── bearer_auth_middleware.go
│   └── provider/          # Dependency injection
│       ├── bootstrapper.go
│       └── migration_provider.go
├── config/
│   └── config.yaml        # Application configuration
├── migrations/            # Database migrations
│   └── 001_create_events_table.go
├── .env                   # Environment variables
├── .env.example           # Environment template
├── go.mod                 # Go module file
└── README.md              # This file
```

## Security Considerations

1. **API Token**: Use a strong, randomly generated token for production
2. **HTTPS**: Use HTTPS in production (configure via reverse proxy)
3. **Input Validation**: All inputs are validated using go-playground/validator
4. **SQL Injection**: Protected by GORM's parameterized queries

## Comparison with Original (Hono/Cloudflare Workers)

| Feature | Original (Hono) | Gorgany |
|---------|-----------------|---------|
| Runtime | Cloudflare Workers | Go binary |
| Framework | Hono | Gorgany |
| Database | Supabase (via REST) | PostgreSQL (via GORM) |
| Validation | Zod | go-playground/validator |
| Auth | Custom middleware | Custom middleware |
| Deployment | Edge (Cloudflare) | Traditional server |

## License

MIT License
