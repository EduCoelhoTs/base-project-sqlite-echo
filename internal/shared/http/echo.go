package httpecho

import (
	"strings"

	"github.com/EduCoelhoTs/personal-house-fin-manager/internal/shared/server"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type Echo struct {
	Handler *echo.Echo
}

func New() *Echo {
	return &Echo{
		Handler: echo.New(),
	}
}

func (e *Echo) RegisterRoutes(routes server.Routes[echo.HandlerFunc, echo.MiddlewareFunc]) error {

	e.Handler.Use(middleware.Recover())
	e.Handler.Use(middleware.RequestLogger())
	e.Handler.Use(middleware.RequestID())

	for groupName, groupRoutes := range routes {

		groupName = normalizeGroup(groupName)

		group := e.Handler.Group(groupName)
		for _, route := range groupRoutes {
			group.Add(
				route.Method,
				route.Path,
				route.Handler,
				route.Middlewares...,
			)
		}
	}
	return nil
}

func normalizeGroup(path string) string {
	if path == "" {
		return "/"
	}

	if !strings.HasPrefix(path, "/") {
		return "/" + path
	}

	return path
}
