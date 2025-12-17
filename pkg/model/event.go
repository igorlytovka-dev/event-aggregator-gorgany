package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID        uuid.UUID       `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Site      string          `json:"site" gorm:"type:varchar(255);not null;index" validate:"required"`
	SessionID uuid.UUID       `json:"session_id" gorm:"type:uuid;not null;index" validate:"required"`
	VisitorID uuid.UUID       `json:"visitor_id" gorm:"type:uuid;not null;index" validate:"required"`
	EventType string          `json:"event_type" gorm:"type:varchar(50);not null;index" validate:"required"`
	EventName *string         `json:"event_name" gorm:"type:varchar(255);index"`
	IP        *string         `json:"ip" gorm:"type:inet"`
	UserAgent *string         `json:"user_agent" gorm:"type:text"`
	URL       string          `json:"url" gorm:"type:text;not null" validate:"required,url"`
	Referrer  *string         `json:"referrer" gorm:"type:text"`
	Metadata  json.RawMessage `json:"metadata" gorm:"type:jsonb;default:'{}'::jsonb"`
	CreatedAt time.Time       `json:"created_at" gorm:"type:timestamptz;not null;default:now();index:idx_events_created_at,sort:desc"`
}

func (Event) TableName() string {
	return "events"
}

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

type EventCreateResponse struct {
	Success bool                    `json:"success"`
	Event   *EventCreateResponseData `json:"event,omitempty"`
	Error   string                  `json:"error,omitempty"`
}

type EventCreateResponseData struct {
	ID        string `json:"id"`
	EventName string `json:"event_name"`
	Site      string `json:"site"`
	SessionID string `json:"session_id"`
	CreatedAt string `json:"created_at"`
}

type EventListQuery struct {
	Site      string `json:"site"`
	EventName string `json:"event_name"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Limit     int    `json:"limit"`
	Offset    int    `json:"offset"`
}

type EventListResponse struct {
	Success bool     `json:"success"`
	Events  []*Event `json:"events,omitempty"`
	Total   int64    `json:"total"`
	Limit   int      `json:"limit"`
	Offset  int      `json:"offset"`
	Error   string   `json:"error,omitempty"`
}

type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
}

type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}
