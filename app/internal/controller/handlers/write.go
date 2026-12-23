package handlers

import (
	"JoinUp/internal/controller/dto"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v5"
)

func writeError(c *echo.Context, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "25006" || pgErr.Code == "42501") {
		return c.JSON(http.StatusForbidden, dto.Msg{Msg: "database write forbidden"})
	}
	return c.JSON(http.StatusInternalServerError, dto.Msg{Msg: MsgInternalServerError})
}
