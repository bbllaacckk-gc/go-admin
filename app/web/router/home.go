package router

import (
	"go-admin/app/web/apis"

	"github.com/gin-gonic/gin"
	jwt "github.com/go-admin-team/go-admin-core/sdk/pkg/jwtauth"
)

func init() {
	routerCheckRole = append(routerCheckRole, registerHomeRouter)
}

// 需认证的路由代码
func registerHomeRouter(v1 *gin.RouterGroup, authMiddleware *jwt.GinJWTMiddleware) {
	api := apis.Home{}
	r := v1.Group("/home")
	{
		r.GET("/banner", api.GetBanner)
	}
}
