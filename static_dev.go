//go:build dev

package main

import (
	"github.com/labstack/echo/v5"
)

func setupStaticFiles(e *echo.Echo) {
	e.Static("/assets", "assets")
}
