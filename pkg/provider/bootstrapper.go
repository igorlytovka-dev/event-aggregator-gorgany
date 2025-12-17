package provider

import (
	"event-aggregator-gorgany/pkg/controller"
	"event-aggregator-gorgany/pkg/service"

	"github.com/gorganyio/gorgany/app/core"
	gorganyHttp "github.com/gorganyio/gorgany/http"
	"github.com/gorganyio/gorgany/http/middleware"
	"github.com/gorganyio/gorgany/provider"
)

type Bootstrapper struct {
	gorganyBootstrapper *provider.Bootstrapper
}

func NewBootstrapper() *Bootstrapper {
	b := &Bootstrapper{
		gorganyBootstrapper: provider.NewGorganyBootstrapper(),
	}

	b.gorganyBootstrapper.AddProvider(&provider.AppProvider{})
	b.gorganyBootstrapper.AddProvider(&provider.LoggerProvider{})
	b.gorganyBootstrapper.AddProvider(provider.NewViewProvider())
	b.gorganyBootstrapper.AddProvider(provider.NewDbProvider())
	b.gorganyBootstrapper.AddProvider(provider.NewCommandProvider())
	b.gorganyBootstrapper.AddProvider(&MigrationProvider{})
	b.gorganyBootstrapper.AddProvider(NewRouteProvider())

	return b
}

func (b *Bootstrapper) Bootstrap(container core.IContainer) {
	container.SingletonLazy(func() *service.EventService {
		return &service.EventService{}
	})

	b.gorganyBootstrapper.Bootstrap(container)
}

func NewRouteProvider() *provider.RouteProvider {
	rp := provider.NewRouteProvider()

	rp.AddController(&controller.EventController{})
	rp.AddController(&controller.HealthController{})

	rp.AddMiddleware(gorganyHttp.NewMiddlewareConfigBuilder().
		WithPattern("/**").
		WithMiddleware(middleware.NewCorsMiddleware(middleware.Options{
			AllowedOrigins:   []string{"*"},
			AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
			AllowedHeaders:   []string{"Content-Type", "Authorization"},
			AllowCredentials: false,
		})).
		Build())

	return rp
}
