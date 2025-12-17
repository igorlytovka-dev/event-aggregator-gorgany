package middleware

import (
	"strings"

	"github.com/gorganyio/gorgany/app/core"
	"github.com/spf13/viper"
)

type BearerAuthMiddleware struct{}

func (m *BearerAuthMiddleware) Handle(next func(core.HttpMessage)) func(core.HttpMessage) {
	return func(message core.HttpMessage) {
		authHeader := message.Request().Header().Get("Authorization")

		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			message.Response().JSON(map[string]interface{}{
				"success": false,
				"error":   "Missing or invalid authorization header",
			}, 401)
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		expectedToken := viper.GetString("api.token")

		if token != expectedToken {
			message.Response().JSON(map[string]interface{}{
				"success": false,
				"error":   "Invalid API token",
			}, 401)
			return
		}

		next(message)
	}
}
