package controller

import (
	"event-aggregator-gorgany/pkg/model"
	"time"

	"github.com/gorganyio/gorgany/app/core"
	"github.com/gorganyio/gorgany/http/router"
)

type HealthController struct{}

func (c *HealthController) GetRoutes() []core.IRouteConfig {
	return []core.IRouteConfig{
		&router.RouteConfig{
			Path:      "/health",
			Method:    core.GET,
			Handler:   c.Health,
			Namespace: string(core.Api),
			Name:      "api.health",
		},
	}
}

func (c *HealthController) Health(message core.HttpMessage) {
	message.Response().JSON(model.HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
	}, 200)
}
