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

type EventController struct {
	EventService *service.EventService `container:"inject"`
	Validator    core.IValidator       `container:"inject"`
}

func (c *EventController) GetRoutes() []core.IRouteConfig {
	bearerAuth := &middleware.BearerAuthMiddleware{}

	return []core.IRouteConfig{
		&router.RouteConfig{
			Path:        "/events",
			Method:      core.POST,
			Handler:     c.Create,
			Middlewares: []core.IMiddleware{bearerAuth},
			Namespace:   string(core.Api),
			Name:        "api.events.create",
		},
		&router.RouteConfig{
			Path:        "/events",
			Method:      core.GET,
			Handler:     c.List,
			Middlewares: []core.IMiddleware{bearerAuth},
			Namespace:   string(core.Api),
			Name:        "api.events.list",
		},
	}
}

func (c *EventController) Create(message core.HttpMessage) {
	body, err := message.Request().Body()
	if err != nil {
		message.Response().JSON(model.ErrorResponse{
			Success: false,
			Error:   "Failed to read request body",
		}, 400)
		return
	}

	var req model.EventCreateRequest
	if err := json.Unmarshal(body, &req); err != nil {
		message.Response().JSON(model.ErrorResponse{
			Success: false,
			Error:   "Invalid JSON: " + err.Error(),
		}, 400)
		return
	}

	if err := c.Validator.ValidateStruct(&req); err != nil {
		message.Response().JSON(model.ErrorResponse{
			Success: false,
			Error:   err.Error(),
		}, 400)
		return
	}

	clientIP := message.Request().IP()
	clientUserAgent := message.Request().Header().Get("User-Agent")

	event, err := c.EventService.Create(&req, clientIP, clientUserAgent)
	if err != nil {
		message.Response().JSON(model.ErrorResponse{
			Success: false,
			Error:   "Failed to create event: " + err.Error(),
		}, 500)
		return
	}

	eventName := ""
	if event.EventName != nil {
		eventName = *event.EventName
	}

	message.Response().JSON(model.EventCreateResponse{
		Success: true,
		Event: &model.EventCreateResponseData{
			ID:        event.ID.String(),
			EventName: eventName,
			Site:      event.Site,
			SessionID: event.SessionID.String(),
			CreatedAt: event.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
	}, 201)
}

func (c *EventController) List(message core.HttpMessage) {
	query := &model.EventListQuery{
		Site:      message.Request().QueryParam("site"),
		EventName: message.Request().QueryParam("event_name"),
		StartDate: message.Request().QueryParam("start_date"),
		EndDate:   message.Request().QueryParam("end_date"),
	}

	limitStr := message.Request().QueryParam("limit")
	if limitStr != "" {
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
		query.Limit = 100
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

	events, total, err := c.EventService.List(query)
	if err != nil {
		message.Response().JSON(model.ErrorResponse{
			Success: false,
			Error:   "Failed to fetch events: " + err.Error(),
		}, 500)
		return
	}

	message.Response().JSON(model.EventListResponse{
		Success: true,
		Events:  events,
		Total:   total,
		Limit:   query.Limit,
		Offset:  query.Offset,
	}, 200)
}
