//go:build !dev

package main

import (
	"embed"

	"github.com/labstack/echo/v5"
)

//go:embed assets
var PublicFS embed.FS

func setupStaticFiles(e *echo.Echo) {
	e.StaticFS("/assets", echo.MustSubFS(PublicFS, "assets"))
}
