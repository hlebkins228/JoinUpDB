package handlers

import (
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"
)

func apiVersion(c *echo.Context) string {
	version, _, _ := strings.Cut(strings.TrimPrefix(c.Path(), "/api/"), "/")
	return version
}

func resourceLocation(c *echo.Context, resource string, id int) string {
	version := apiVersion(c)
	if version == "v2" {
		resource = strings.TrimSuffix(resource, "s")
	}
	return "/api/" + version + "/" + resource + "/" + strconv.Itoa(id)
}
