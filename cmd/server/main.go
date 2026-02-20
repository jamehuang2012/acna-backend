package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"acna-server/internal/config"
	"acna-server/internal/database"
	"acna-server/internal/handlers"
	"acna-server/internal/middleware"
	"acna-server/internal/repositories"
	"acna-server/internal/services"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "acna-server/docs"
)

// @title ACNA Backend API
// @version 1.0
// @description RESTful API for Quebec Fujian Association mini-program
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg := config.Load()

	db, err := database.NewPostgres(cfg.DatabaseDSN())
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer db.Close()

	jwtService := services.NewJWTService(cfg.JWTSecret, cfg.JWTExpire)

	userRepo := repositories.NewUserRepository(db)
	noticeRepo := repositories.NewNoticeRepository(db)
	postRepo := repositories.NewPostRepository(db)
	chainRepo := repositories.NewChainRepository(db)
	marketRepo := repositories.NewMarketRepository(db)
	serviceProviderRepo := repositories.NewServiceProviderRepository(db)

	authService := services.NewAuthService(userRepo, jwtService)
	userService := services.NewUserService(userRepo)
	noticeService := services.NewNoticeService(noticeRepo)
	postService := services.NewPostService(postRepo)
	chainService := services.NewChainService(chainRepo)
	marketService := services.NewMarketService(marketRepo)
	serviceProviderService := services.NewServiceProviderService(serviceProviderRepo)

	authHandler := handlers.NewAuthHandler(authService, userService)
	userHandler := handlers.NewUserHandler(userService)
	noticeHandler := handlers.NewNoticeHandler(noticeService)
	postHandler := handlers.NewCommunityHandler(postService)
	chainHandler := handlers.NewChainHandler(chainService)
	marketHandler := handlers.NewMarketHandler(marketService)
	serviceHandler := handlers.NewServiceProviderHandler(serviceProviderService)

	if cfg.LogLevel == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.Logger(), middleware.CORS(), gin.Recovery())
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.POST("/register", authHandler.Register)
			authAuth := auth.Group("")
			authAuth.Use(middleware.AuthRequired(jwtService))
			authAuth.GET("/profile", authHandler.Profile)
			authAuth.PUT("/profile", authHandler.UpdateProfile)
		}

		user := api.Group("/users")
		user.Use(middleware.AuthRequired(jwtService))
		{
			user.GET("", userHandler.List)
			user.GET("/:id", userHandler.GetByID)
			user.PUT("/:id/role", userHandler.UpdateRole)
			user.PUT("/:id/status", userHandler.UpdateStatus)
		}

		notices := api.Group("/notices")
		{
			notices.GET("", noticeHandler.List)
			notices.GET("/:id", noticeHandler.GetByID)
			noticeAuth := notices.Group("")
			noticeAuth.Use(middleware.AuthRequired(jwtService))
			noticeAuth.POST("", noticeHandler.Create)
			noticeAuth.PUT("/:id", noticeHandler.Update)
			noticeAuth.DELETE("/:id", noticeHandler.Delete)
		}

		posts := api.Group("/posts")
		{
			posts.GET("", postHandler.List)
			posts.GET("/:id", postHandler.GetByID)
			posts.GET("/:id/comments", postHandler.ListComments)
			postsAuth := posts.Group("")
			postsAuth.Use(middleware.AuthRequired(jwtService))
			postsAuth.POST("", postHandler.Create)
			postsAuth.DELETE("/:id", postHandler.Delete)
			postsAuth.POST("/:id/like", postHandler.Like)
			postsAuth.DELETE("/:id/like", postHandler.Unlike)
			postsAuth.POST("/:id/comments", postHandler.CreateComment)
		}

		chains := api.Group("/chains")
		{
			chains.GET("", chainHandler.List)
			chains.GET("/:id", chainHandler.GetByID)
			chainsAuth := chains.Group("")
			chainsAuth.Use(middleware.AuthRequired(jwtService))
			chainsAuth.POST("", chainHandler.Create)
			chainsAuth.PUT("/:id", chainHandler.Update)
			chainsAuth.DELETE("/:id", chainHandler.Delete)
			chainsAuth.POST("/:id/join", chainHandler.Join)
			chainsAuth.DELETE("/:id/join", chainHandler.Unjoin)
		}

		market := api.Group("/market/items")
		{
			market.GET("", marketHandler.List)
			market.GET("/:id", marketHandler.GetByID)
			marketAuth := market.Group("")
			marketAuth.Use(middleware.AuthRequired(jwtService))
			marketAuth.POST("", marketHandler.Create)
			marketAuth.PUT("/:id", marketHandler.Update)
			marketAuth.DELETE("/:id", marketHandler.Delete)
			marketAuth.POST("/:id/favorite", marketHandler.Favorite)
			marketAuth.DELETE("/:id/favorite", marketHandler.Unfavorite)
		}

		serviceProviders := api.Group("/services")
		{
			serviceProviders.GET("", serviceHandler.List)
			serviceProviders.GET("/:id", serviceHandler.GetByID)
			serviceAuth := serviceProviders.Group("")
			serviceAuth.Use(middleware.AuthRequired(jwtService))
			serviceAuth.POST("", serviceHandler.Create)
			serviceAuth.PUT("/:id", serviceHandler.Update)
			serviceAuth.DELETE("/:id", serviceHandler.Delete)
		}
	}

	srv := &http.Server{
		Addr:         cfg.ServerAddr(),
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	go func() {
		log.Printf("server running on %s", cfg.ServerAddr())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
