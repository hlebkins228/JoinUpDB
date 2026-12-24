package handlers

import (
	"JoinUp/internal/observability"
	"context"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"
)

func serviceContext(c *echo.Context, logger *zap.Logger, operation string) context.Context {
	if observability.Debug {
		logger.Debug("service call", zap.String("operation", operation), zap.String("request_id", c.Request().Header.Get("X-Request-ID")))
	}
	return c.Request().Context()
}
