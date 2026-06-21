package http

import (
	"github.com/goravel/framework/contracts/http"
)

func Success(ctx http.Context, data any) http.Response {
	return ctx.Response().Success().Json(http.Json{
		"success": true,
		"data":    data,
	})
}

func Created(ctx http.Context, data any) http.Response {
	return ctx.Response().Json(201, http.Json{
		"success": true,
		"data":    data,
	})
}

func Error(ctx http.Context, status int, message string) http.Response {
	return ctx.Response().Json(status, http.Json{
		"success": false,
		"error":   message,
	})
}
