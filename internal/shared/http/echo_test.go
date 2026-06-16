package httpecho

import (
	"testing"

	"github.com/EduCoelhoTs/personal-house-fin-manager/internal/shared/server"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"
)

func TestEchoServer(t *testing.T) {
	echo := New()

	require.NotNil(t, echo.Handler)
}

func TestRegisterRoutes(t *testing.T) {
	routes := server.Routes[echo.HandlerFunc, echo.MiddlewareFunc]{
		"test": {
			{
				Method:  "GET",
				Path:    "/",
				Handler: echo.HandlerFunc(func(c *echo.Context) error { return nil }),
				Middlewares: []echo.MiddlewareFunc{
					func(next echo.HandlerFunc) echo.HandlerFunc {
						return func(c *echo.Context) error {
							return next(c)
						}
					},
				},
			},
		},
	}

	echo := New()

	echo.RegisterRoutes(routes)
	require.NotNil(t, echo.Handler)
	require.Equal(t, 1, len(echo.Handler.Router().Routes()))
}

func TestNormalizeGroup(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "empty path", input: "", expected: "/"},
		{name: "path without leading slash", input: "test", expected: "/test"},
		{name: "path with leading slash", input: "/test", expected: "/test"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := normalizeGroup(tt.input)
			require.Equal(t, tt.expected, result)
		})
	}
}
