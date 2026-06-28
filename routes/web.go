package routes

import (
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/contracts/route"
	"github.com/goravel/framework/support"

	"load-balancer-backend/app/facades"
	"load-balancer-backend/app/http/controllers"
	"load-balancer-backend/app/http/middleware"
)

func Web() {
	facades.Route().Get("/", func(ctx http.Context) http.Response {
		return ctx.Response().View().Make("welcome.tmpl", map[string]any{
			"version": support.Version,
		})
	})

	facades.Route().Static("public", "./public")

	facades.Route().Get("/health", func(ctx http.Context) http.Response {
		return ctx.Response().Json(http.StatusOK, map[string]any{
			"status": "ok",
		})
	})

	authController := controllers.NewAuthController(facades.Orm())
	facades.Route().Post("/auth/login", authController.Login)
	facades.Route().Post("/auth/register", authController.Register)

	userController := controllers.NewUserController(facades.Orm())
	facades.Route().Middleware(middleware.Auth()).Group(func(router route.Router) {
		
		router.Get("/users/:id", userController.Show)
		router.Put("/users/:id", userController.Update)
	})

	facades.Route().Get("/users", userController.Index)

	facades.Route().Post("/users", userController.Store)
}
