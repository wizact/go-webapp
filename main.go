package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"

	"github.com/wizact/go-webapp/views/pages/about"
	"github.com/wizact/go-webapp/views/pages/home"
	"github.com/wizact/go-webapp/views/pages/product"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	e := echo.New()
	e.GET("/", func(c *echo.Context) error {
		component := home.Index("John!!")
		return Render(c, http.StatusOK, component)
	})
	e.GET("/about", func(c *echo.Context) error {
		component := about.About("John!!")
		return Render(c, http.StatusOK, component)
	})
	e.GET("/products", func(c *echo.Context) error {
		component := product.List("John!!")
		return Render(c, http.StatusOK, component)
	})

	// Setup static file serving (dev or prod)
	setupStaticFiles(e)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	logger.Info("Server starting on :1323...")

	sc := echo.StartConfig{
		Address:         ":1323",
		GracefulTimeout: 6 * time.Second,
	}

	if err := sc.Start(ctx, e); err != nil {
		logger.Error("Server error", slog.Any("err", err))
		os.Exit(1)
	}

	logger.Info("Server shutdown completed")
}

func Render(ctx *echo.Context, statusCode int, t templ.Component) error {
	buf := templ.GetBuffer()
	defer templ.ReleaseBuffer(buf)

	if err := t.Render(ctx.Request().Context(), buf); err != nil {
		return err
	}

	return ctx.HTML(statusCode, buf.String())
}
