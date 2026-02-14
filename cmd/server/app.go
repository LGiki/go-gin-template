package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lgiki/go-gin-template/config"
	"github.com/lgiki/go-gin-template/internal/handler"
	"github.com/lgiki/go-gin-template/internal/middleware"
	"github.com/lgiki/go-gin-template/internal/repository"
	"github.com/lgiki/go-gin-template/internal/routers"
	"github.com/lgiki/go-gin-template/internal/service"
	"github.com/lgiki/go-gin-template/pkg/database"
	"github.com/lgiki/go-gin-template/pkg/logger"
)

// @title           Go Gin Template API
// @version         1.0
// @host      localhost:8000
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	cfg, err := config.LoadAppConfig(".")
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}

	// Init Logger
	logLevel := "info"
	if cfg.Server.ApiRunMode == gin.DebugMode {
		logLevel = "debug"
	}
	logger.Init(logLevel)

	if cfg.DatabaseDSN == "" {
		panic("database dsn is empty")
	}

	db, err := database.InitDB(
		cfg.DatabaseDSN,
		cfg.TablePrefix,
		cfg.EnableSQLLog,
	)
	if err != nil {
		panic(fmt.Sprintf("failed to init database: %v", err))
	}

	userRepo := repository.NewUserRepository(db)
	systemConfigRepo := repository.NewSystemConfigRepository(db)
	loginLogRepo := repository.NewLoginLogRepository(db)

	userService := service.NewUserService(userRepo)
	systemConfigService := service.NewSystemConfigService(systemConfigRepo)
	loginLogService := service.NewLoginLogService(loginLogRepo)

	jwtAuthMiddleware, err := middleware.InitJWTAuthMiddleware(
		cfg.Server.JwtPrivateKeyFilePath,
		cfg.Server.JwtPublicKeyFilePath,
		userService,
		loginLogService,
	)
	if err != nil {
		panic(fmt.Sprintf("failed to init jwt middleware: %v", err))
	}

	userHandler := handler.NewUserHandler(userService, &cfg.App)
	systemConfigHandler := handler.NewSystemConfigHandler(systemConfigService)

	router := routers.InitRouter(
		userHandler,
		systemConfigHandler,
		jwtAuthMiddleware,
		cfg.Server.CorsAllowOrigins,
		cfg.Server.CorsAllowMethods,
		logger.Log,
	)

	gin.SetMode(cfg.Server.ApiRunMode)
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.ApiPort),
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ApiReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.ApiWriteTimeout) * time.Second,
	}
	err = server.ListenAndServe()
	if err != nil {
		panic(fmt.Sprintf("failed to start server: %v", err))
	}
}
