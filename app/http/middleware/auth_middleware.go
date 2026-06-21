package middleware

import (
	apphttp "load-balancer-backend/app/http"
	"load-balancer-backend/app/facades"

	"github.com/goravel/framework/contracts/http"
)

func Auth() http.Middleware {
	return func(ctx http.Context) {
		userID, err := facades.Auth(ctx).ID()
		if err != nil || userID == "" {
			apphttp.Error(ctx, 401, "unauthorized")
			ctx.Request().AbortWithStatus(401)
			return
		}

		ctx.WithValue("userID", userID)
		ctx.Request().Next()
	}
}
