package routers

import (
	"log/slog"
	"net/http"

	ginjwt "github.com/appleboy/gin-jwt/v3"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/lgiki/go-gin-template/docs"
	"github.com/lgiki/go-gin-template/internal/handler"
	"github.com/lgiki/go-gin-template/internal/middleware"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func InitRouter(
	userHandler *handler.UserHandler,
	systemConfigHandler *handler.SystemConfigHandler,
	jwtAuthMiddleware *ginjwt.GinJWTMiddleware,
	corsAllowOrigins []string,
	corsAllowMethods []string,
	logger *slog.Logger,
) *gin.Engine {
	router := gin.New()
	router.Use(middleware.LoggerMiddleware(logger))
	router.Use(gin.Recovery())

	if gin.IsDebugging() {
		router.Use(cors.New(cors.Config{
			AllowAllOrigins: true,
			AllowMethods: []string{
				"GET",
				"POST",
				"PUT",
				"DELETE",
				"PATCH",
				"OPTIONS",
				"HEAD",
			},
			AllowHeaders: []string{
				"Content-Type",
				"Authorization",
			},
		}))
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	} else {
		router.Use(cors.New(cors.Config{
			AllowOrigins: corsAllowOrigins,
			AllowMethods: corsAllowMethods,
			AllowHeaders: []string{
				"Content-Type",
				"Authorization",
			},
		}))
	}

	router.NoRoute(func(c *gin.Context) {
		c.AbortWithStatus(http.StatusNotFound)
	})

	apiV1 := router.Group("/api/v1")

	{
		authAPI := apiV1.Group("/auth")

		authAPI.POST("/login", jwtAuthMiddleware.LoginHandler)

		authAPI.POST("/register", userHandler.Register)
	}

	{
		apiV1.Use(jwtAuthMiddleware.MiddlewareFunc())

		// Declare API routers here
	}

	{
		adminAPI := apiV1.Group("/admin")

		adminAPI.GET("/users", userHandler.GetUsers)
	}

	return router
}
