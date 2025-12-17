package service

import (
	"context"
	"encoding/json"
	"event-aggregator-gorgany/pkg/model"
	"time"

	"github.com/google/uuid"
	"github.com/gorganyio/gorgany/app/core"
	"gorm.io/gorm"
)

type EventService struct {
	DbContext core.IDBContext `container:"inject"`
}

func (s *EventService) getDB() *gorm.DB {
	ds := s.DbContext.GetDataSource(core.DefaultKeyInRegistrar)
	driver, _ := ds.GetDriver()
	return driver.(*gorm.DB)
}

func (s *EventService) Create(req *model.EventCreateRequest, clientIP, clientUserAgent string) (*model.Event, error) {
	sessionID, err := uuid.Parse(req.SessionID)
	if err != nil {
		return nil, err
	}

	var visitorID uuid.UUID
	if req.VisitorID != nil && *req.VisitorID != "" {
		visitorID, err = uuid.Parse(*req.VisitorID)
		if err != nil {
			return nil, err
		}
	} else {
		visitorID = sessionID
	}

	eventType := req.EventType
	if eventType == "" {
		eventType = "custom"
	}

	ip := req.IP
	if ip == nil || *ip == "" {
		if clientIP != "" {
			ip = &clientIP
		}
	}

	userAgent := req.UserAgent
	if userAgent == nil || *userAgent == "" {
		if clientUserAgent != "" {
			userAgent = &clientUserAgent
		}
	}

	var metadata json.RawMessage
	if req.Metadata != nil {
		metadata, err = json.Marshal(req.Metadata)
		if err != nil {
			return nil, err
		}
	} else {
		metadata = json.RawMessage("{}")
	}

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

	db := s.getDB()
	result := db.Create(event)
	if result.Error != nil {
		return nil, result.Error
	}

	return event, nil
}

func (s *EventService) List(query *model.EventListQuery) ([]*model.Event, int64, error) {
	db := s.getDB()

	// Build base query
	baseQuery := db.Model(&model.Event{})

	if query.Site != "" {
		baseQuery = baseQuery.Where("site = ?", query.Site)
	}

	if query.EventName != "" {
		baseQuery = baseQuery.Where("event_name = ?", query.EventName)
	}

	if query.StartDate != "" {
		startTime, err := time.Parse(time.RFC3339, query.StartDate)
		if err == nil {
			baseQuery = baseQuery.Where("created_at >= ?", startTime)
		}
	}

	if query.EndDate != "" {
		endTime, err := time.Parse(time.RFC3339, query.EndDate)
		if err == nil {
			baseQuery = baseQuery.Where("created_at <= ?", endTime)
		}
	}

	// Get total count
	var total int64
	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	limit := query.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	offset := query.Offset
	if offset < 0 {
		offset = 0
	}

	// Fetch events
	var events []*model.Event
	result := baseQuery.
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&events)

	if result.Error != nil {
		return nil, 0, result.Error
	}

	return events, total, nil
}

func (s *EventService) ListWithSession(ctx context.Context, query *model.EventListQuery) ([]*model.Event, int64, error) {
	ds := s.DbContext.GetDataSource(core.DefaultKeyInRegistrar)
	session, err := ds.NewSession()
	if err != nil {
		return nil, 0, err
	}
	defer session.Close()

	qb := session.Query()
	executor := session.Executor()

	// Build SELECT query
	qb = qb.Select("*").From("events")

	if query.Site != "" {
		qb = qb.Eq("site", query.Site)
	}

	if query.EventName != "" {
		qb = qb.Eq("event_name", query.EventName)
	}

	if query.StartDate != "" {
		startTime, err := time.Parse(time.RFC3339, query.StartDate)
		if err == nil {
			qb = qb.Gte("created_at", startTime)
		}
	}

	if query.EndDate != "" {
		endTime, err := time.Parse(time.RFC3339, query.EndDate)
		if err == nil {
			qb = qb.Lte("created_at", endTime)
		}
	}

	// Get count first
	countQb := session.Query().Select("COUNT(*)").From("events")
	if query.Site != "" {
		countQb = countQb.Eq("site", query.Site)
	}
	if query.EventName != "" {
		countQb = countQb.Eq("event_name", query.EventName)
	}

	total, err := executor.Count(ctx, countQb)
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination
	limit := query.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	offset := query.Offset
	if offset < 0 {
		offset = 0
	}

	qb = qb.OrderBy("created_at", "DESC").Limit(limit).Offset(offset)

	var events []*model.Event
	result := executor.Find(ctx, qb, &events)
	if result.Error != nil {
		return nil, 0, result.Error
	}

	return events, total, nil
}
