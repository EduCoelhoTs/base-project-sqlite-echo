package server

import "sync"

type Route[Handler, Middleware any] struct {
	Method      string
	Path        string
	Handler     Handler
	Middlewares []Middleware
}

type Routes[Handler, Middleware any] map[string][]Route[Handler, Middleware]

var routes sync.Map
