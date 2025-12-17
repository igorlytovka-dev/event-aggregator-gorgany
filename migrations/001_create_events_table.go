package migrations

import (
	"github.com/gorganyio/gorgany/app/core"
	"gorm.io/gorm"
)

type CreateEventsTable struct{}

func (m *CreateEventsTable) Name() string {
	return "001_create_events_table"
}

func (m *CreateEventsTable) Up() core.MigrationClosure {
	return func(db *gorm.DB) error {
		return db.Exec(`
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
