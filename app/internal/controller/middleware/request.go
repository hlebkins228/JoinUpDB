package middleware

import (
	"JoinUp/internal/observability"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	echoMiddleware "github.com/labstack/echo/v5/middleware"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

const (
	RequestIDHeader     = "X-Request-ID"
	ContextKeyRequestID = "request_id"
)

func RequestID() echo.MiddlewareFunc {
	return echoMiddleware.RequestIDWithConfig(echoMiddleware.RequestIDConfig{
		TargetHeader: RequestIDHeader,
		Generator:    uuid.NewString,
		RequestIDHandler: func(c *echo.Context, requestID string) {
			c.Request().Header.Set(RequestIDHeader, requestID)
			c.Set(ContextKeyRequestID, requestID)
		},
	})
}

func RequestLogger(logger *zap.Logger) echo.MiddlewareFunc {
	return echoMiddleware.RequestLoggerWithConfig(echoMiddleware.RequestLoggerConfig{
		BeforeNextFunc: func(c *echo.Context) {
			r := c.Request()
			if observability.Debug {
				logger.Debug("request started", zap.String("route", c.Path()), zap.String("method", r.Method))
			}
			if observability.Tracing {
				ctx, _ := otel.Tracer("http").Start(r.Context(), r.Method+" "+c.Path(), trace.WithSpanKind(trace.SpanKindServer),
					trace.WithAttributes(
						attribute.String("http.request.method", r.Method),
						attribute.String("http.route", c.Path()),
						attribute.String("request_id", r.Header.Get(RequestIDHeader)),
					))
				c.SetRequest(r.WithContext(ctx))
			}
		},
		LogLatency:       true,
		LogRemoteIP:      true,
		LogHost:          true,
		LogMethod:        true,
		LogURI:           true,
		LogRequestID:     true,
		LogUserAgent:     true,
		LogStatus:        true,
		LogContentLength: true,
		LogResponseSize:  true,
		HandleError:      true,
		LogValuesFunc: func(c *echo.Context, v echoMiddleware.RequestLoggerValues) error {
			if observability.Tracing {
				span := trace.SpanFromContext(c.Request().Context())
				span.SetAttributes(attribute.Int("http.response.status_code", v.Status))
				if v.Status >= 500 {
					span.SetStatus(codes.Error, "server error")
				}
				span.End()
			}
			fields := []zap.Field{
				zap.String("method", v.Method),
				zap.String("uri", v.URI),
				zap.Int("status", v.Status),
				zap.Duration("latency", v.Latency),
				zap.String("host", v.Host),
				zap.String("bytes_in", v.ContentLength),
				zap.Int64("bytes_out", v.ResponseSize),
				zap.String("user_agent", v.UserAgent),
				zap.String("remote_ip", v.RemoteIP),
				zap.String("request_id", v.RequestID),
			}

			if v.Error != nil {
				logger.Error("request error", append(fields, zap.Error(v.Error))...)
				return nil
			}

			logger.Info("request", fields...)
			return nil
		},
	})
}
