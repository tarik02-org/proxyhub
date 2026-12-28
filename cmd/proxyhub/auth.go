package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	bearertoken "github.com/vence722/gin-middleware-bearer-token"
)

// The middleware only returns when a token is refused, so the request has to be
// aborted here. Otherwise gin goes on to the handler.
func apiTokenAuth(isValid func(token string) bool) gin.HandlerFunc {
	return bearertoken.Middleware(func(token string, ctx *gin.Context) bool {
		if !isValid(token) {
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return false
		}
		return true
	})
}
