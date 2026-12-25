package main

import (
	"context"
	"net/http"
	"time"

	"JoinUp/internal/controller/dto"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
)

func readOnly(primary, replica *pgxpool.Pool) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			switch c.Request().Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
			default:
				return c.JSON(http.StatusForbidden, dto.Msg{Msg: "read-only instance"})
			}
			if primary != nil && c.Path() != "/ready" && c.Path() != "/metrics" && !caughtUp(c.Request().Context(), primary, replica) {
				return c.JSON(http.StatusServiceUnavailable, dto.Msg{Msg: "replica unavailable or behind primary"})
			}
			return next(c)
		}
	}
}

func caughtUp(ctx context.Context, primary, replica *pgxpool.Pool) bool {
	ctx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()

	var target string
	if err := primary.QueryRow(ctx, "select pg_current_wal_flush_lsn()::text").Scan(&target); err != nil {
		return false
	}

	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		var ready bool
		err := replica.QueryRow(ctx, "select pg_last_wal_replay_lsn() >= $1::text::pg_lsn", target).Scan(&ready)
		if err != nil || ready {
			return err == nil && ready
		}
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}
	}
}
