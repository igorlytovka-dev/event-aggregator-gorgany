package seeders

import (
	"encoding/json"
	"event-aggregator-gorgany/pkg/model"
	"time"

	"github.com/google/uuid"
)

type EventSeeder struct{}

func (s *EventSeeder) Name() string {
	return "event_seeder"
}

func strPtr(s string) *string {
	return &s
}

func (s *EventSeeder) CollectInsertModels() []interface{} {
	session1 := uuid.New()
	session2 := uuid.New()
	session3 := uuid.New()
	visitor1 := uuid.New()
	visitor2 := uuid.New()

	return []interface{}{
		// Pageview events for example.com
		&model.Event{
			ID:        uuid.New(),
			Site:      "example.com",
			SessionID: session1,
			VisitorID: visitor1,
			EventType: "pageview",
			EventName: strPtr("home_page_view"),
			IP:        strPtr("192.168.1.100"),
			UserAgent: strPtr("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36"),
			URL:       "https://example.com/",
			Referrer:  strPtr("https://google.com/search?q=example"),
			Metadata:  json.RawMessage(`{"page_title": "Home", "viewport": "1920x1080"}`),
			CreatedAt: time.Now().Add(-24 * time.Hour),
		},
		&model.Event{
			ID:        uuid.New(),
			Site:      "example.com",
			SessionID: session1,
			VisitorID: visitor1,
			EventType: "pageview",
			EventName: strPtr("products_page_view"),
			IP:        strPtr("192.168.1.100"),
			UserAgent: strPtr("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36"),
			URL:       "https://example.com/products",
			Referrer:  strPtr("https://example.com/"),
			Metadata:  json.RawMessage(`{"page_title": "Products", "category": "electronics"}`),
			CreatedAt: time.Now().Add(-23 * time.Hour),
		},
		// Click events
		&model.Event{
			ID:        uuid.New(),
			Site:      "example.com",
			SessionID: session1,
			VisitorID: visitor1,
			EventType: "click",
			EventName: strPtr("add_to_cart"),
			IP:        strPtr("192.168.1.100"),
			UserAgent: strPtr("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36"),
			URL:       "https://example.com/products/laptop",
			Referrer:  strPtr("https://example.com/products"),
			Metadata:  json.RawMessage(`{"product_id": "laptop-001", "price": 999.99, "currency": "USD"}`),
			CreatedAt: time.Now().Add(-22 * time.Hour),
		},
		// Events from another visitor
		&model.Event{
			ID:        uuid.New(),
			Site:      "example.com",
			SessionID: session2,
			VisitorID: visitor2,
			EventType: "pageview",
			EventName: strPtr("home_page_view"),
			IP:        strPtr("10.0.0.50"),
			UserAgent: strPtr("Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X) AppleWebKit/605.1.15"),
			URL:       "https://example.com/",
			Referrer:  nil,
			Metadata:  json.RawMessage(`{"page_title": "Home", "viewport": "390x844", "device": "mobile"}`),
			CreatedAt: time.Now().Add(-12 * time.Hour),
		},
		&model.Event{
			ID:        uuid.New(),
			Site:      "example.com",
			SessionID: session2,
			VisitorID: visitor2,
			EventType: "custom",
			EventName: strPtr("newsletter_signup"),
			IP:        strPtr("10.0.0.50"),
			UserAgent: strPtr("Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X) AppleWebKit/605.1.15"),
			URL:       "https://example.com/",
			Referrer:  nil,
			Metadata:  json.RawMessage(`{"email_domain": "gmail.com", "source": "popup"}`),
			CreatedAt: time.Now().Add(-11 * time.Hour),
		},
		// Events for a different site
		&model.Event{
			ID:        uuid.New(),
			Site:      "myapp.io",
			SessionID: session3,
			VisitorID: visitor1,
			EventType: "pageview",
			EventName: strPtr("dashboard_view"),
			IP:        strPtr("192.168.1.100"),
			UserAgent: strPtr("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"),
			URL:       "https://myapp.io/dashboard",
			Referrer:  strPtr("https://myapp.io/login"),
			Metadata:  json.RawMessage(`{"user_id": "user-123", "plan": "premium"}`),
			CreatedAt: time.Now().Add(-6 * time.Hour),
		},
		&model.Event{
			ID:        uuid.New(),
			Site:      "myapp.io",
			SessionID: session3,
			VisitorID: visitor1,
			EventType: "click",
			EventName: strPtr("export_report"),
			IP:        strPtr("192.168.1.100"),
			UserAgent: strPtr("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"),
			URL:       "https://myapp.io/dashboard",
			Referrer:  nil,
			Metadata:  json.RawMessage(`{"report_type": "monthly", "format": "pdf"}`),
			CreatedAt: time.Now().Add(-5 * time.Hour),
		},
		// Recent events
		&model.Event{
			ID:        uuid.New(),
			Site:      "example.com",
			SessionID: session1,
			VisitorID: visitor1,
			EventType: "pageview",
			EventName: strPtr("checkout_view"),
			IP:        strPtr("192.168.1.100"),
			UserAgent: strPtr("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36"),
			URL:       "https://example.com/checkout",
			Referrer:  strPtr("https://example.com/cart"),
			Metadata:  json.RawMessage(`{"cart_total": 999.99, "items_count": 1}`),
			CreatedAt: time.Now().Add(-1 * time.Hour),
		},
		&model.Event{
			ID:        uuid.New(),
			Site:      "example.com",
			SessionID: session1,
			VisitorID: visitor1,
			EventType: "custom",
			EventName: strPtr("purchase_complete"),
			IP:        strPtr("192.168.1.100"),
			UserAgent: strPtr("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36"),
			URL:       "https://example.com/thank-you",
			Referrer:  strPtr("https://example.com/checkout"),
			Metadata:  json.RawMessage(`{"order_id": "ORD-2024-001", "total": 999.99, "payment_method": "card"}`),
			CreatedAt: time.Now().Add(-30 * time.Minute),
		},
	}
}
