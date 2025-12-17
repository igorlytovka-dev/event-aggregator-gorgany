# Event Aggregator API - Developer Guide for Beginners

Welcome! This guide is written for developers who are new to Go (Golang) and want to understand how this project works. We'll explain every file, concept, and pattern used in this codebase.

---

## Table of Contents

1. [What is Go (Golang)?](#what-is-go-golang)
2. [Project Overview](#project-overview)
3. [Project Structure Explained](#project-structure-explained)
4. [Understanding Go Modules](#understanding-go-modules)
5. [Configuration Files](#configuration-files)
6. [The Model Layer](#the-model-layer)
7. [The Service Layer](#the-service-layer)
8. [The Controller Layer](#the-controller-layer)
9. [Middleware](#middleware)
10. [Providers and Dependency Injection](#providers-and-dependency-injection)
11. [Database Migrations](#database-migrations)
12. [Entry Points](#entry-points)
13. [How HTTP Requests Flow](#how-http-requests-flow)
14. [Common Go Concepts Used](#common-go-concepts-used)
15. [How to Run the Project](#how-to-run-the-project)
16. [Glossary](#glossary)

---

## What is Go (Golang)?

Go is a programming language created by Google. It's known for:

- **Simplicity**: Easy to learn syntax
- **Speed**: Compiles to native machine code (very fast)
- **Concurrency**: Built-in support for running multiple tasks simultaneously
- **Static Typing**: Variables have fixed types (like `string`, `int`, `bool`)

### Basic Go Syntax Quick Reference

```go
// This is a comment

// Package declaration - every Go file starts with this
package main

// Import statements - bring in external code
import (
    "fmt"      // Standard library for printing
    "time"     // Standard library for time operations
)

// Function declaration
func sayHello(name string) string {
    return "Hello, " + name
}

// Struct - like a class in other languages
type Person struct {
    Name string
    Age  int
}

// Method - a function attached to a struct
func (p *Person) Greet() string {
    return "Hi, I'm " + p.Name
}

// Main function - program entry point
func main() {
    fmt.Println(sayHello("World"))
}
```

---

## Project Overview

This project is an **Event Aggregator API** - it collects and stores analytics events from websites. Think of it like Google Analytics but simpler.

**What it does:**
1. Receives event data via HTTP POST requests
2. Stores events in a PostgreSQL database
3. Allows querying events via HTTP GET requests
4. Requires authentication (Bearer token) for security

**API Endpoints:**
- `POST /api/events` - Create a new event
- `GET /api/events` - List events with filters
- `GET /health` - Check if the server is running

---

## Project Structure Explained

```
event-aggregator-gorgany/
│
├── cmd/                        # 📁 ENTRY POINTS (where the app starts)
│   ├── server.go              # Starts the HTTP web server
│   └── cli.go                 # Starts command-line interface
│
├── pkg/                        # 📁 MAIN APPLICATION CODE
│   ├── model/                 # 📁 Data structures (what data looks like)
│   │   └── event.go           # Event struct and related types
│   │
│   ├── controller/            # 📁 HTTP handlers (receives web requests)
│   │   ├── event_controller.go    # Handles /api/events
│   │   └── health_controller.go   # Handles /health
│   │
│   ├── service/               # 📁 Business logic (does the actual work)
│   │   └── event_service.go   # Creates and queries events
│   │
│   ├── middleware/            # 📁 Request interceptors
│   │   └── bearer_auth_middleware.go  # Checks authentication
│   │
│   └── provider/              # 📁 Dependency injection setup
│       ├── bootstrapper.go    # Wires everything together
│       └── migration_provider.go  # Database migration setup
│
├── config/                     # 📁 CONFIGURATION
│   └── config.yaml            # App settings (database, port, etc.)
│
├── migrations/                 # 📁 DATABASE CHANGES
│   └── 001_create_events_table.go  # Creates the events table
│
├── .env                        # 🔐 Secret environment variables
├── .env.example               # 📄 Template for .env
├── .gitignore                 # 📄 Files Git should ignore
├── go.mod                     # 📄 Go module definition
├── go.sum                     # 📄 Dependency checksums (auto-generated)
└── README.md                  # 📄 Project documentation
```

### Why This Structure?

This follows the **layered architecture** pattern:

```
┌─────────────────────────────────────────────────────────┐
│                    HTTP Request                          │
└─────────────────────────────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────┐
│                    MIDDLEWARE                            │
│         (Authentication, CORS, Logging)                  │
└─────────────────────────────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────┐
│                    CONTROLLER                            │
│         (Receives request, validates input)              │
└─────────────────────────────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────┐
│                     SERVICE                              │
│         (Business logic, database operations)            │
└─────────────────────────────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────┐
│                     DATABASE                             │
│              (PostgreSQL via GORM)                       │
└─────────────────────────────────────────────────────────┘
```

---

## Understanding Go Modules

### File: `go.mod`

```go
module event-aggregator-gorgany    // Module name (like a project ID)

go 1.24.0                          // Go version required

require (                          // Dependencies (external libraries)
    github.com/go-playground/validator/v10 v10.27.0  // Input validation
    github.com/google/uuid v1.6.0                     // UUID generation
    github.com/gorganyio/gorgany v0.0.0              // Gorgany framework
    github.com/spf13/viper v1.21.0                   // Configuration
    gorm.io/gorm v1.31.0                             // Database ORM
)

replace github.com/gorganyio/gorgany => ../gorgany   // Use local gorgany
```

**What is a module?**
- A module is Go's way of organizing code and managing dependencies
- The `module` line defines the import path for this project
- `require` lists all external packages we need
- `replace` tells Go to use a local folder instead of downloading

**Commands:**
```bash
go mod tidy    # Download dependencies and clean up go.mod
go mod download # Download all dependencies
```

---

## Configuration Files

### File: `config/config.yaml`

```yaml
app:
  name: "Event Aggregator API"     # Application name
  version: "1.0.0"                 # Version number
  gorgany:
    validate: false                # Don't validate generated files
  server:
    port: 8080                     # HTTP port to listen on
    host: "http://localhost:8080"  # Base URL
    timezone: "UTC"                # Server timezone

databases:
  default:                         # Database connection named "default"
    driver: "postgres_gorm"        # Use PostgreSQL with GORM
    host: "${DB_HOST}"             # ${...} = read from environment variable
    port: 5432                     # PostgreSQL default port
    db: "${DB_NAME}"               # Database name
    username: "${DB_USER}"         # Database username
    password: "${DB_PASSWORD}"     # Database password
    ssl: "disable"                 # SSL mode
    log: true                      # Log SQL queries
    prefer_simple_protocol: true   # PostgreSQL protocol setting

api:
  token: "${API_TOKEN}"            # API authentication token

logging:
  level: "info"                    # Log level: debug, info, warn, error
  format: "text"                   # Log format: text or json
  output: "stdout"                 # Where to write logs

http:
  security:
    file:
      maxSizeMB: 10                # Max file upload size
    body:
      maxSizeMB: 10                # Max request body size
```

**Key Concept: Environment Variables**

The `${VARIABLE_NAME}` syntax means "read this value from an environment variable". This keeps secrets out of the code.

### File: `.env`

```bash
# Database Configuration
DB_HOST=localhost          # Database server address
DB_PORT=5432              # Database port
DB_NAME=events_db         # Database name
DB_USER=postgres          # Database username
DB_PASSWORD=password      # Database password

# API Authentication
API_TOKEN=your_secure_api_token_here  # Token for API access

# Server Configuration
MODE=dev                  # Running mode: dev or prod
```

**Why use .env files?**
- Keeps secrets (passwords, tokens) separate from code
- Different values for development vs production
- Never commit `.env` to Git (it's in `.gitignore`)

---

## The Model Layer

### File: `pkg/model/event.go`

Models define the **shape of your data**. They're like blueprints.

```go
package model

import (
    "encoding/json"
    "time"
    "github.com/google/uuid"
)

// Event represents a single analytics event in the database
// This struct maps directly to the "events" table in PostgreSQL
type Event struct {
    // ID is the unique identifier for this event
    // - json:"id"           → When converted to JSON, use "id" as the key
    // - gorm:"type:uuid..." → Database column settings
    ID        uuid.UUID       `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
    
    // Site is the domain where the event occurred (e.g., "example.com")
    // - validate:"required" → This field must have a value
    Site      string          `json:"site" gorm:"type:varchar(255);not null;index" validate:"required"`
    
    // SessionID identifies a user's browsing session
    SessionID uuid.UUID       `json:"session_id" gorm:"type:uuid;not null;index" validate:"required"`
    
    // VisitorID identifies a unique visitor
    VisitorID uuid.UUID       `json:"visitor_id" gorm:"type:uuid;not null;index" validate:"required"`
    
    // EventType categorizes the event (e.g., "pageview", "click")
    EventType string          `json:"event_type" gorm:"type:varchar(50);not null;index" validate:"required"`
    
    // EventName is a specific name for the event (e.g., "home_page_view")
    // *string means this can be null (pointer to string)
    EventName *string         `json:"event_name" gorm:"type:varchar(255);index"`
    
    // IP is the client's IP address (optional)
    IP        *string         `json:"ip" gorm:"type:inet"`
    
    // UserAgent is the browser/client information
    UserAgent *string         `json:"user_agent" gorm:"type:text"`
    
    // URL is where the event happened
    URL       string          `json:"url" gorm:"type:text;not null" validate:"required,url"`
    
    // Referrer is the previous page URL
    Referrer  *string         `json:"referrer" gorm:"type:text"`
    
    // Metadata stores additional custom data as JSON
    Metadata  json.RawMessage `json:"metadata" gorm:"type:jsonb;default:'{}'::jsonb"`
    
    // CreatedAt is when the event was recorded
    CreatedAt time.Time       `json:"created_at" gorm:"type:timestamptz;not null;default:now()"`
}

// TableName tells GORM which database table this struct maps to
func (Event) TableName() string {
    return "events"
}
```

### Understanding Struct Tags

Struct tags are the text in backticks after each field. They provide metadata:

```go
`json:"id" gorm:"type:uuid;primaryKey" validate:"required"`
 ────────  ──────────────────────────  ──────────────────
    │                  │                       │
    │                  │                       └── Validation rules
    │                  └── Database column settings
    └── JSON field name
```

### Request/Response DTOs

DTOs (Data Transfer Objects) define what data comes in and goes out:

```go
// EventCreateRequest - what the client sends to create an event
type EventCreateRequest struct {
    EventName string                 `json:"event_name" validate:"required,min=1"`
    Site      string                 `json:"site" validate:"required,min=1"`
    SessionID string                 `json:"session_id" validate:"required,uuid"`
    VisitorID *string                `json:"visitor_id" validate:"omitempty,uuid"`
    EventType string                 `json:"event_type" validate:"omitempty"`
    UserAgent *string                `json:"user_agent"`
    IP        *string                `json:"ip"`
    Referrer  *string                `json:"referrer"`
    URL       string                 `json:"url" validate:"required,url"`
    Metadata  map[string]interface{} `json:"metadata"`
}

// EventCreateResponse - what we send back after creating an event
type EventCreateResponse struct {
    Success bool                    `json:"success"`
    Event   *EventCreateResponseData `json:"event,omitempty"`  // omitempty = don't include if nil
    Error   string                  `json:"error,omitempty"`
}
```

### Pointers in Go (`*string` vs `string`)

```go
// string - MUST have a value (empty string "" is still a value)
Name string

// *string - CAN be nil (no value at all)
// This is useful for optional fields
Nickname *string
```

**Example:**
```go
var name string = ""        // Empty string, but has a value
var nickname *string = nil  // No value at all (null in database)
```

---

## The Service Layer

### File: `pkg/service/event_service.go`

Services contain **business logic** - the actual work of your application.

```go
package service

import (
    "context"
    "encoding/json"
    "event-aggregator-gorgany/pkg/model"
    "time"

    "github.com/google/uuid"
    "github.com/gorganyio/gorgany/app/core"
    dbCore "github.com/gorganyio/gorgany/db/sql/core"
    "gorm.io/gorm"
)

// EventService handles all event-related operations
type EventService struct {
    // DbContext is injected by the framework (Dependency Injection)
    // The `container:"inject"` tag tells Gorgany to automatically provide this
    DbContext core.IDBContext `container:"inject"`
}

// getDB returns the GORM database connection
// This is a helper method used by other methods
func (s *EventService) getDB() *gorm.DB {
    // Get the data source named "default" (from config)
    ds := s.DbContext.GetDataSource(core.DefaultKeyInRegistrar)
    // Get the underlying GORM driver
    driver, _ := ds.GetDriver()
    // Type assertion: convert interface{} to *gorm.DB
    return driver.(*gorm.DB)
}
```

### The Create Method

```go
// Create saves a new event to the database
// Parameters:
//   - req: The event data from the client
//   - clientIP: IP address detected from the request
//   - clientUserAgent: Browser info detected from the request
// Returns:
//   - *model.Event: The created event (with ID and timestamp)
//   - error: Any error that occurred
func (s *EventService) Create(req *model.EventCreateRequest, clientIP, clientUserAgent string) (*model.Event, error) {
    
    // Parse the session ID string into a UUID
    // uuid.Parse returns (uuid.UUID, error)
    sessionID, err := uuid.Parse(req.SessionID)
    if err != nil {
        return nil, err  // Return early if parsing fails
    }

    // Handle optional visitor ID
    var visitorID uuid.UUID
    if req.VisitorID != nil && *req.VisitorID != "" {
        // If provided, parse it
        visitorID, err = uuid.Parse(*req.VisitorID)
        if err != nil {
            return nil, err
        }
    } else {
        // If not provided, use session ID as visitor ID
        visitorID = sessionID
    }

    // Set default event type if not provided
    eventType := req.EventType
    if eventType == "" {
        eventType = "custom"
    }

    // Use client-detected IP if not provided in request
    ip := req.IP
    if ip == nil || *ip == "" {
        if clientIP != "" {
            ip = &clientIP  // & creates a pointer to the value
        }
    }

    // Same for user agent
    userAgent := req.UserAgent
    if userAgent == nil || *userAgent == "" {
        if clientUserAgent != "" {
            userAgent = &clientUserAgent
        }
    }

    // Convert metadata map to JSON
    var metadata json.RawMessage
    if req.Metadata != nil {
        metadata, err = json.Marshal(req.Metadata)
        if err != nil {
            return nil, err
        }
    } else {
        metadata = json.RawMessage("{}")  // Empty JSON object
    }

    // Create the event struct
    event := &model.Event{
        Site:      req.Site,
        SessionID: sessionID,
        VisitorID: visitorID,
        EventType: eventType,
        EventName: &req.EventName,
        IP:        ip,
        UserAgent: userAgent,
        URL:       req.URL,
        Referrer:  req.Referrer,
        Metadata:  metadata,
        CreatedAt: time.Now(),
    }

    // Save to database using GORM
    db := s.getDB()
    result := db.Create(event)  // INSERT INTO events ...
    if result.Error != nil {
        return nil, result.Error
    }

    return event, nil
}
```

### The List Method

```go
// List retrieves events from the database with optional filters
func (s *EventService) List(query *model.EventListQuery) ([]*model.Event, int64, error) {
    db := s.getDB()

    // Start building the query
    // db.Model(&model.Event{}) tells GORM which table to query
    baseQuery := db.Model(&model.Event{})

    // Apply filters conditionally
    // Each filter is only applied if the value is not empty
    
    if query.Site != "" {
        // WHERE site = ?
        // The ? is a placeholder - GORM safely inserts the value
        baseQuery = baseQuery.Where("site = ?", query.Site)
    }

    if query.EventName != "" {
        // AND event_name = ?
        baseQuery = baseQuery.Where("event_name = ?", query.EventName)
    }

    if query.StartDate != "" {
        // Parse the date string into a time.Time
        startTime, err := time.Parse(time.RFC3339, query.StartDate)
        if err == nil {
            // AND created_at >= ?
            baseQuery = baseQuery.Where("created_at >= ?", startTime)
        }
    }

    if query.EndDate != "" {
        endTime, err := time.Parse(time.RFC3339, query.EndDate)
        if err == nil {
            // AND created_at <= ?
            baseQuery = baseQuery.Where("created_at <= ?", endTime)
        }
    }

    // Get total count (for pagination info)
    var total int64
    if err := baseQuery.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    // Apply pagination limits
    limit := query.Limit
    if limit <= 0 {
        limit = 100  // Default
    }
    if limit > 1000 {
        limit = 1000  // Maximum
    }

    offset := query.Offset
    if offset < 0 {
        offset = 0
    }

    // Execute the query
    var events []*model.Event  // Slice (array) of event pointers
    result := baseQuery.
        Order("created_at DESC").  // Newest first
        Limit(limit).              // LIMIT 100
        Offset(offset).            // OFFSET 0
        Find(&events)              // Execute and store results

    if result.Error != nil {
        return nil, 0, result.Error
    }

    return events, total, nil
}
```

---

## The Controller Layer

### File: `pkg/controller/event_controller.go`

Controllers **handle HTTP requests**. They:
1. Receive the request
2. Validate input
3. Call the service
4. Return the response

```go
package controller

import (
    "encoding/json"
    "event-aggregator-gorgany/pkg/middleware"
    "event-aggregator-gorgany/pkg/model"
    "event-aggregator-gorgany/pkg/service"
    "strconv"

    "github.com/gorganyio/gorgany/app/core"
    "github.com/gorganyio/gorgany/http/router"
)

// EventController handles HTTP requests for events
type EventController struct {
    // These are automatically injected by the framework
    EventService *service.EventService `container:"inject"`
    Validator    core.IValidator       `container:"inject"`
}

// GetRoutes defines which URLs this controller handles
// This is called by the framework during startup
func (c *EventController) GetRoutes() []core.IRouteConfig {
    // Create the authentication middleware
    bearerAuth := &middleware.BearerAuthMiddleware{}

    return []core.IRouteConfig{
        // POST /api/events - Create an event
        &router.RouteConfig{
            Path:        "/api/events",           // URL path
            Method:      core.POST,               // HTTP method
            Handler:     c.Create,                // Function to call
            Middlewares: []core.IMiddleware{bearerAuth},  // Run auth first
            Namespace:   string(core.Api),        // API namespace
            Name:        "api.events.create",     // Route name (for URL generation)
        },
        // GET /api/events - List events
        &router.RouteConfig{
            Path:        "/api/events",
            Method:      core.GET,
            Handler:     c.List,
            Middlewares: []core.IMiddleware{bearerAuth},
            Namespace:   string(core.Api),
            Name:        "api.events.list",
        },
    }
}
```

### The Create Handler

```go
// Create handles POST /api/events
// The 'message' parameter contains the HTTP request and response
func (c *EventController) Create(message core.HttpMessage) {
    // 1. Read the request body
    body, err := message.Request().Body()
    if err != nil {
        // Return error response
        message.Response().JSON(model.ErrorResponse{
            Success: false,
            Error:   "Failed to read request body",
        }, 400)  // 400 = Bad Request
        return
    }

    // 2. Parse JSON into struct
    var req model.EventCreateRequest
    if err := json.Unmarshal(body, &req); err != nil {
        message.Response().JSON(model.ErrorResponse{
            Success: false,
            Error:   "Invalid JSON: " + err.Error(),
        }, 400)
        return
    }

    // 3. Validate the input
    if err := c.Validator.ValidateStruct(&req); err != nil {
        message.Response().JSON(model.ErrorResponse{
            Success: false,
            Error:   err.Error(),
        }, 400)
        return
    }

    // 4. Get client info from request
    clientIP := message.Request().IP()
    clientUserAgent := message.Request().Header().Get("User-Agent")

    // 5. Call the service to create the event
    event, err := c.EventService.Create(&req, clientIP, clientUserAgent)
    if err != nil {
        message.Response().JSON(model.ErrorResponse{
            Success: false,
            Error:   "Failed to create event: " + err.Error(),
        }, 500)  // 500 = Internal Server Error
        return
    }

    // 6. Handle nullable event name
    eventName := ""
    if event.EventName != nil {
        eventName = *event.EventName  // Dereference pointer
    }

    // 7. Return success response
    message.Response().JSON(model.EventCreateResponse{
        Success: true,
        Event: &model.EventCreateResponseData{
            ID:        event.ID.String(),
            EventName: eventName,
            Site:      event.Site,
            SessionID: event.SessionID.String(),
            CreatedAt: event.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
        },
    }, 201)  // 201 = Created
}
```

### The List Handler

```go
// List handles GET /api/events
func (c *EventController) List(message core.HttpMessage) {
    // 1. Parse query parameters from URL
    // Example: /api/events?site=example.com&limit=50
    query := &model.EventListQuery{
        Site:      message.Request().QueryParam("site"),
        EventName: message.Request().QueryParam("event_name"),
        StartDate: message.Request().QueryParam("start_date"),
        EndDate:   message.Request().QueryParam("end_date"),
    }

    // 2. Parse numeric parameters
    limitStr := message.Request().QueryParam("limit")
    if limitStr != "" {
        // strconv.Atoi converts string to int
        limit, err := strconv.Atoi(limitStr)
        if err != nil {
            message.Response().JSON(model.ErrorResponse{
                Success: false,
                Error:   "Invalid limit parameter",
            }, 400)
            return
        }
        query.Limit = limit
    } else {
        query.Limit = 100  // Default
    }

    offsetStr := message.Request().QueryParam("offset")
    if offsetStr != "" {
        offset, err := strconv.Atoi(offsetStr)
        if err != nil {
            message.Response().JSON(model.ErrorResponse{
                Success: false,
                Error:   "Invalid offset parameter",
            }, 400)
            return
        }
        query.Offset = offset
    }

    // 3. Call service
    events, total, err := c.EventService.List(query)
    if err != nil {
        message.Response().JSON(model.ErrorResponse{
            Success: false,
            Error:   "Failed to fetch events: " + err.Error(),
        }, 500)
        return
    }

    // 4. Return response
    message.Response().JSON(model.EventListResponse{
        Success: true,
        Events:  events,
        Total:   total,
        Limit:   query.Limit,
        Offset:  query.Offset,
    }, 200)  // 200 = OK
}
```

### File: `pkg/controller/health_controller.go`

A simple controller for health checks:

```go
package controller

import (
    "event-aggregator-gorgany/pkg/model"
    "time"

    "github.com/gorganyio/gorgany/app/core"
    "github.com/gorganyio/gorgany/http/router"
)

// HealthController provides a health check endpoint
type HealthController struct{}

// GetRoutes returns the route configuration
func (c *HealthController) GetRoutes() []core.IRouteConfig {
    return []core.IRouteConfig{
        &router.RouteConfig{
            Path:      "/health",
            Method:    core.GET,
            Handler:   c.Health,
            // No middleware - health check is public
            Namespace: string(core.Api),
            Name:      "api.health",
        },
    }
}

// Health returns the server status
func (c *HealthController) Health(message core.HttpMessage) {
    message.Response().JSON(model.HealthResponse{
        Status:    "healthy",
        Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
    }, 200)
}
```

---

## Middleware

### File: `pkg/middleware/bearer_auth_middleware.go`

Middleware runs **before** your controller. It can:
- Check authentication
- Log requests
- Modify requests/responses
- Block requests

```go
package middleware

import (
    "strings"

    "github.com/gorganyio/gorgany/app/core"
    "github.com/spf13/viper"
)

// BearerAuthMiddleware checks for valid Bearer token authentication
type BearerAuthMiddleware struct{}

// Handle is the middleware function
// It receives 'next' - the next handler in the chain
// It returns a new handler that wraps 'next'
func (m *BearerAuthMiddleware) Handle(next func(core.HttpMessage)) func(core.HttpMessage) {
    // Return a new function that will be called for each request
    return func(message core.HttpMessage) {
        // 1. Get the Authorization header
        // Expected format: "Bearer your-token-here"
        authHeader := message.Request().Header().Get("Authorization")

        // 2. Check if header exists and has correct format
        if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
            // Return 401 Unauthorized
            message.Response().JSON(map[string]interface{}{
                "success": false,
                "error":   "Missing or invalid authorization header",
            }, 401)
            return  // Stop here - don't call next()
        }

        // 3. Extract the token (remove "Bearer " prefix)
        token := strings.TrimPrefix(authHeader, "Bearer ")
        
        // 4. Get expected token from config
        expectedToken := viper.GetString("api.token")

        // 5. Compare tokens
        if token != expectedToken {
            message.Response().JSON(map[string]interface{}{
                "success": false,
                "error":   "Invalid API token",
            }, 401)
            return  // Stop here
        }

        // 6. Token is valid - continue to the controller
        next(message)
    }
}
```

### How Middleware Works

```
Request arrives
      │
      ▼
┌─────────────────┐
│   Middleware 1  │ ──── Check auth ──── If fail, return 401
└────────┬────────┘
         │ (if pass)
         ▼
┌─────────────────┐
│   Middleware 2  │ ──── Log request
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│   Controller    │ ──── Handle request
└────────┬────────┘
         │
         ▼
    Response sent
```

---

## Providers and Dependency Injection

### What is Dependency Injection?

Instead of creating dependencies inside a class:

```go
// BAD - tightly coupled
type EventController struct {
    service *EventService
}

func NewEventController() *EventController {
    return &EventController{
        service: &EventService{},  // Creating dependency here
    }
}
```

We let the framework provide them:

```go
// GOOD - loosely coupled
type EventController struct {
    EventService *service.EventService `container:"inject"`  // Framework provides this
}
```

**Benefits:**
- Easier testing (can inject mock services)
- Flexible configuration
- Single source of truth for dependencies

### File: `pkg/provider/bootstrapper.go`

The bootstrapper **wires everything together**:

```go
package provider

import (
    "event-aggregator-gorgany/pkg/controller"
    "event-aggregator-gorgany/pkg/service"

    "github.com/gorganyio/gorgany/app/core"
    "github.com/gorganyio/gorgany/http/middleware"
    "github.com/gorganyio/gorgany/provider"
)

// Bootstrapper sets up the application
type Bootstrapper struct {
    gorganyBootstrapper *provider.Bootstrapper
}

// NewBootstrapper creates and configures the bootstrapper
func NewBootstrapper() *Bootstrapper {
    b := &Bootstrapper{
        gorganyBootstrapper: provider.NewGorganyBootstrapper(),
    }

    // Add framework providers (order matters!)
    b.gorganyBootstrapper.AddProvider(&provider.AppProvider{})      // Core app services
    b.gorganyBootstrapper.AddProvider(&provider.LoggerProvider{})   // Logging
    b.gorganyBootstrapper.AddProvider(&provider.DbProvider{})       // Database
    b.gorganyBootstrapper.AddProvider(&provider.CommandProvider{})  // CLI commands
    b.gorganyBootstrapper.AddProvider(&MigrationProvider{})         // Our migrations
    b.gorganyBootstrapper.AddProvider(NewRouteProvider())           // Our routes

    return b
}

// Bootstrap initializes all services
func (b *Bootstrapper) Bootstrap(container core.IContainer) {
    // Register our EventService as a singleton
    // SingletonLazy = create once, only when first needed
    container.SingletonLazy(func() *service.EventService {
        return &service.EventService{}
    })

    // Bootstrap all framework providers
    b.gorganyBootstrapper.Bootstrap(container)
}

// NewRouteProvider creates the route provider with our controllers
func NewRouteProvider() *provider.RouteProvider {
    rp := provider.NewRouteProvider()

    // Register our controllers
    rp.AddController(&controller.EventController{})
    rp.AddController(&controller.HealthController{})

    // Add CORS middleware for all routes
    rp.AddMiddleware(middleware.NewMiddlewareConfigBuilder().
        WithPattern("/*").  // Apply to all paths
        WithMiddleware(&middleware.CorsMiddleware{
            AllowOrigins:     []string{"*"},           // Allow any origin
            AllowMethods:     []string{"GET", "POST", "OPTIONS"},
            AllowHeaders:     []string{"Content-Type", "Authorization"},
            AllowCredentials: false,
        }).
        Build())

    return rp
}
```

### Singleton vs Transient

```go
// Singleton - ONE instance shared by everyone
container.SingletonLazy(func() *EventService {
    return &EventService{}
})

// Transient - NEW instance for each request
container.TransientLazy(func() *EventService {
    return &EventService{}
})
```

---

## Database Migrations

### File: `migrations/001_create_events_table.go`

Migrations **create and modify database tables**:

```go
package migrations

import (
    "github.com/gorganyio/gorgany/app/core"
    "gorm.io/gorm"
)

// CreateEventsTable is a migration that creates the events table
type CreateEventsTable struct{}

// Name returns the migration identifier
func (m *CreateEventsTable) Name() string {
    return "001_create_events_table"
}

// Up runs when migrating forward (creating)
func (m *CreateEventsTable) Up() core.MigrationClosure {
    return func(db *gorm.DB) error {
        // Execute raw SQL to create the table
        return db.Exec(`
            -- Create the events table
            CREATE TABLE IF NOT EXISTS events (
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

            -- Create indexes for faster queries
            CREATE INDEX IF NOT EXISTS idx_events_site ON events(site);
            CREATE INDEX IF NOT EXISTS idx_events_session_id ON events(session_id);
            CREATE INDEX IF NOT EXISTS idx_events_visitor_id ON events(visitor_id);
            CREATE INDEX IF NOT EXISTS idx_events_event_type ON events(event_type);
            CREATE INDEX IF NOT EXISTS idx_events_event_name ON events(event_name);
            CREATE INDEX IF NOT EXISTS idx_events_created_at ON events(created_at DESC);
            CREATE INDEX IF NOT EXISTS idx_events_site_created_at ON events(site, created_at DESC);
            CREATE INDEX IF NOT EXISTS idx_events_metadata ON events USING GIN (metadata);
        `).Error
    }
}

// Down runs when migrating backward (rolling back)
func (m *CreateEventsTable) Down() core.MigrationClosure {
    return func(db *gorm.DB) error {
        return db.Exec(`
            DROP INDEX IF EXISTS idx_events_metadata;
            DROP INDEX IF EXISTS idx_events_site_created_at;
            DROP INDEX IF EXISTS idx_events_created_at;
            DROP INDEX IF EXISTS idx_events_event_name;
            DROP INDEX IF EXISTS idx_events_event_type;
            DROP INDEX IF EXISTS idx_events_visitor_id;
            DROP INDEX IF EXISTS idx_events_session_id;
            DROP INDEX IF EXISTS idx_events_site;
            DROP TABLE IF EXISTS events;
        `).Error
    }
}
```

### Why Indexes?

```sql
-- Without index: Database scans ALL rows (slow)
SELECT * FROM events WHERE site = 'example.com';

-- With index: Database jumps directly to matching rows (fast)
CREATE INDEX idx_events_site ON events(site);
```

---

## Entry Points

### File: `cmd/server.go`

This starts the **HTTP web server**:

```go
package main

import (
    "event-aggregator-gorgany/pkg/provider"
    "github.com/gorganyio/gorgany/app"
)

func main() {
    // 1. Create the bootstrapper (configures everything)
    bootstrapper := provider.NewBootstrapper()
    
    // 2. Create a new server application
    serverApp := app.NewServerApp(bootstrapper)
    
    // 3. Start the server (blocks until shutdown)
    serverApp.Run()
}
```

### File: `cmd/cli.go`

This starts the **command-line interface**:

```go
package main

import (
    "event-aggregator-gorgany/pkg/provider"
    "github.com/gorganyio/gorgany/app"
)

func main() {
    // 1. Create the bootstrapper
    bootstrapper := provider.NewBootstrapper()
    
    // 2. Create a console application
    consoleApp := app.NewConsoleApp(bootstrapper)
    
    // 3. Run the CLI (processes command-line arguments)
    consoleApp.Run()
}
```

**Usage:**
```bash
# Run the web server
go run cmd/server.go

# Run CLI commands
go run cmd/cli.go migrate      # Run database migrations
go run cmd/cli.go seed         # Seed the database
```

---

## How HTTP Requests Flow

Let's trace a `POST /api/events` request:

```
1. CLIENT sends HTTP request
   POST /api/events
   Authorization: Bearer abc123
   Content-Type: application/json
   {"event_name": "page_view", "site": "example.com", ...}
         │
         ▼
2. ROUTER matches the path to EventController.Create
         │
         ▼
3. CORS MIDDLEWARE adds CORS headers
         │
         ▼
4. BEARER AUTH MIDDLEWARE
   - Extracts token from Authorization header
   - Compares with configured token
   - If invalid: returns 401, stops here
   - If valid: continues
         │
         ▼
5. EVENT CONTROLLER (Create method)
   - Reads request body
   - Parses JSON
   - Validates input
   - Calls EventService.Create()
         │
         ▼
6. EVENT SERVICE (Create method)
   - Parses UUIDs
   - Sets defaults
   - Creates Event struct
   - Calls db.Create()
         │
         ▼
7. GORM / DATABASE
   - Generates SQL: INSERT INTO events ...
   - Executes query
   - Returns created record
         │
         ▼
8. Response flows back up
   - Service returns event
   - Controller formats response
   - JSON sent to client
         │
         ▼
9. CLIENT receives response
   HTTP 201 Created
   {"success": true, "event": {...}}
```

---

## Common Go Concepts Used

### 1. Packages

Every Go file starts with a package declaration:

```go
package model  // This file belongs to the "model" package
```

To use code from another package:

```go
import "event-aggregator-gorgany/pkg/model"

// Use it
event := model.Event{}
```

### 2. Interfaces

An interface defines **what methods** a type must have:

```go
// Any type with these methods can be used as IValidator
type IValidator interface {
    ValidateStruct(s any) error
}
```

### 3. Error Handling

Go doesn't have exceptions. Functions return errors:

```go
// Function returns (result, error)
func DoSomething() (string, error) {
    if somethingWrong {
        return "", errors.New("something went wrong")
    }
    return "success", nil
}

// Caller checks the error
result, err := DoSomething()
if err != nil {
    // Handle error
    return
}
// Use result
```

### 4. Slices

Slices are dynamic arrays:

```go
// Create a slice
events := []Event{}

// Add items
events = append(events, event1)
events = append(events, event2)

// Access items
first := events[0]

// Loop over items
for i, event := range events {
    fmt.Println(i, event.Name)
}
```

### 5. Maps

Maps are key-value pairs:

```go
// Create a map
metadata := map[string]interface{}{
    "page": "home",
    "clicks": 5,
}

// Access values
page := metadata["page"]

// Check if key exists
value, exists := metadata["page"]
if exists {
    // Use value
}
```

### 6. Goroutines (Concurrency)

Go can run functions concurrently:

```go
// Run in background
go func() {
    // This runs concurrently
    doSomethingSlow()
}()

// Main code continues immediately
```

---

## How to Run the Project

### Prerequisites

1. **Install Go**: https://golang.org/dl/
2. **Install PostgreSQL**: https://www.postgresql.org/download/

### Step-by-Step

```bash
# 1. Navigate to project
cd event-aggregator-gorgany

# 2. Copy environment file
cp .env.example .env

# 3. Edit .env with your database credentials
# DB_HOST=localhost
# DB_NAME=events_db
# DB_USER=postgres
# DB_PASSWORD=your_password
# API_TOKEN=your_secret_token

# 4. Create the database
psql -U postgres -c "CREATE DATABASE events_db;"

# 5. Download dependencies
go mod tidy

# 6. Run migrations (create tables)
go run cmd/cli.go migrate

# 7. Start the server
go run cmd/server.go
```

### Testing the API

```bash
# Health check (no auth needed)
curl http://localhost:8080/health

# Create an event (with auth)
curl -X POST http://localhost:8080/api/events \
  -H "Authorization: Bearer your_secret_token" \
  -H "Content-Type: application/json" \
  -d '{
    "event_name": "page_view",
    "site": "example.com",
    "session_id": "550e8400-e29b-41d4-a716-446655440000",
    "url": "https://example.com/home",
    "event_type": "pageview"
  }'

# List events
curl http://localhost:8080/api/events \
  -H "Authorization: Bearer your_secret_token"

# List with filters
curl "http://localhost:8080/api/events?site=example.com&limit=10" \
  -H "Authorization: Bearer your_secret_token"
```

---

## Glossary

| Term | Definition |
|------|------------|
| **API** | Application Programming Interface - a way for programs to communicate |
| **Bearer Token** | An authentication method where a token is sent in the Authorization header |
| **Controller** | Handles HTTP requests and returns responses |
| **CORS** | Cross-Origin Resource Sharing - allows web pages to make requests to different domains |
| **DTO** | Data Transfer Object - a struct used to transfer data between layers |
| **GORM** | Go Object-Relational Mapping - a library for database operations |
| **HTTP** | HyperText Transfer Protocol - how web browsers and servers communicate |
| **JSON** | JavaScript Object Notation - a data format like `{"key": "value"}` |
| **Middleware** | Code that runs before/after request handlers |
| **Migration** | Code that creates or modifies database tables |
| **Model** | A struct that represents data (often maps to a database table) |
| **ORM** | Object-Relational Mapping - converts between objects and database rows |
| **Package** | A collection of Go files in the same directory |
| **Pointer** | A variable that holds a memory address (allows nil values) |
| **REST** | Representational State Transfer - an API design style |
| **Service** | Contains business logic (the "brain" of the application) |
| **Singleton** | A design pattern where only one instance exists |
| **Slice** | Go's dynamic array type |
| **Struct** | A custom data type with named fields (like a class) |
| **UUID** | Universally Unique Identifier - a 128-bit unique ID |

---

## Next Steps

1. **Read the Go Tour**: https://tour.golang.org/
2. **Practice**: Try adding a new endpoint (e.g., `DELETE /api/events/{id}`)
3. **Explore GORM**: https://gorm.io/docs/
4. **Learn Testing**: Add unit tests for the service layer

---

*Happy coding! Don't hesitate to ask questions.* 🚀
