package provider

import (
	"event-aggregator-gorgany/migrations"
	"event-aggregator-gorgany/seeders"

	"github.com/gorganyio/gorgany/app/core"
)

type MigrationProvider struct{}

func (p *MigrationProvider) Register(container core.IContainer) {
	container.SingletonLazy(func() core.IDataContext {
		return &DataContext{}
	})
}

func (p *MigrationProvider) Boot(container core.IContainer) {
	container.Invoke(func(dataContext core.IDataContext) {
		dataContext.AddMigration(&migrations.CreateEventsTable{})
		dataContext.AddSeeder(&seeders.EventSeeder{})
	})
}

type DataContext struct {
	migrations []core.IMigration
	seeders    []core.ISeeder
}

func (d *DataContext) Migrations() []core.IMigration {
	return d.migrations
}

func (d *DataContext) AddMigration(migration core.IMigration) {
	d.migrations = append(d.migrations, migration)
}

func (d *DataContext) Seeders() []core.ISeeder {
	return d.seeders
}

func (d *DataContext) AddSeeder(seeder core.ISeeder) {
	d.seeders = append(d.seeders, seeder)
}
