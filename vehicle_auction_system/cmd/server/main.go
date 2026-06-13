package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"vehicle_auction_system/configs"
	_ "vehicle_auction_system/docs"
	"vehicle_auction_system/internal/admin"
	"vehicle_auction_system/internal/auction"
	"vehicle_auction_system/internal/auth"
	"vehicle_auction_system/internal/bid"
	"vehicle_auction_system/internal/notification"
	"vehicle_auction_system/internal/payment"
	"vehicle_auction_system/internal/plate"
	"vehicle_auction_system/internal/shared/middleware"
	"vehicle_auction_system/internal/user"
	cachePkg "vehicle_auction_system/pkg/cache"
	"vehicle_auction_system/pkg/database"
	jwtPkg "vehicle_auction_system/pkg/jwt"
	"vehicle_auction_system/pkg/logger"
	"vehicle_auction_system/pkg/ratelimit"
	redisPkg "vehicle_auction_system/pkg/redis"
	"vehicle_auction_system/pkg/scheduler"
	ws "vehicle_auction_system/pkg/websocket"
)

// @title Vehicle Auction System API
// @version 1.0
// @description REST API for vehicle license plate auction system in Uzbekistan
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer {token}" (without quotes)
func main() {
	// Load config
	cfg, err := configs.LoadConfig("./configs/config.yaml")
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logger.Init(cfg.App.Env)
	defer logger.Sync()

	// Initialize database
	db, err := database.NewPostgresPool(&cfg.Database)
	if err != nil {
		logger.Log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Redis
	redisClient, err := redisPkg.NewRedisClient(&cfg.Redis)
	if err != nil {
		logger.Log.Warnf("Failed to connect to Redis: %v (continuing without Redis)", err)
	}

	// Initialize Cache Service
	cacheService := cachePkg.New(redisClient)

	// Initialize Rate Limiter
	rateLimiter := ratelimit.New(redisClient)

	// Initialize JWT Manager
	jwtManager := jwtPkg.NewJWTManager(&cfg.JWT)

	// Initialize WebSocket Hub
	hub := ws.NewHub()
	go hub.Run()

	// Initialize repositories
	authRepo := auth.NewRepository(db)
	userRepo := user.NewRepository(db)
	plateRepo := plate.NewRepository(db)
	auctionRepo := auction.NewRepository(db)
	bidRepo := bid.NewRepository(db)
	paymentRepo := payment.NewRepository(db)
	notificationRepo := notification.NewRepository(db)
	adminRepo := admin.NewRepository(db)

	// Initialize services
	authService := auth.NewService(authRepo, jwtManager, cfg)
	userService := user.NewService(userRepo)
	plateService := plate.NewService(plateRepo)
	auctionService := auction.NewService(auctionRepo, cfg)
	notificationService := notification.NewService(notificationRepo)
	bidService := bid.NewService(bidRepo, auctionRepo, userRepo, notificationService, hub, cfg)
	paymentService := payment.NewService(paymentRepo, auctionRepo, plateRepo, notificationService)

	// Initialize handlers
	authHandler := auth.NewHandler(authService)
	userHandler := user.NewHandler(userService)
	plateHandler := plate.NewHandler(plateService)
	auctionHandler := auction.NewHandler(auctionService, cacheService)
	bidHandler := bid.NewHandler(bidService)
	paymentHandler := payment.NewHandler(paymentService)
	notificationHandler := notification.NewHandler(notificationService)
	adminHandler := admin.NewHandler(adminRepo)

	// Setup Gin
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware())
	router.Use(gin.Logger())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": cfg.App.Name,
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Auth routes with rate limiting
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register",
				ratelimit.Middleware(rateLimiter, ratelimit.Config{Limit: 3, Window: 60 * time.Second}, ratelimit.IPKeyFn("register")),
				authHandler.Register,
			)
			authGroup.POST("/login",
				ratelimit.Middleware(rateLimiter, ratelimit.Config{Limit: 5, Window: 60 * time.Second}, ratelimit.IPKeyFn("login")),
				authHandler.Login,
			)
			authGroup.POST("/refresh", authHandler.RefreshToken)
			authGroup.POST("/logout", authHandler.Logout)

			// Protected auth routes
			protectedAuth := authGroup.Group("")
			protectedAuth.Use(middleware.AuthMiddleware(jwtManager))
			{
				protectedAuth.GET("/profile", authHandler.GetProfile)
				protectedAuth.PUT("/change-password", authHandler.ChangePassword)
			}
		}

		user.RegisterRoutes(v1, userHandler, jwtManager)
		plate.RegisterRoutes(v1, plateHandler, jwtManager)
		auction.RegisterRoutes(v1, auctionHandler, jwtManager)

		// Bid routes with rate limiting on PlaceBid
		bidGroup := v1.Group("/bids")
		{
			bidGroup.GET("/auction/:auction_id", bidHandler.GetBidsByAuction)
		}
		v1.GET("/auctions/:id/bids", bidHandler.GetBidsByAuction)
		protectedBids := v1.Group("/bids")
		protectedBids.Use(middleware.AuthMiddleware(jwtManager))
		{
			protectedBids.POST("",
				ratelimit.Middleware(rateLimiter, ratelimit.Config{Limit: 20, Window: 60 * time.Second}, ratelimit.UserKeyFn("bid")),
				bidHandler.PlaceBid,
			)
			protectedBids.POST("/deposit", bidHandler.PayDeposit)
			protectedBids.GET("/my", bidHandler.GetMyBids)
		}

		payment.RegisterRoutes(v1, paymentHandler, jwtManager)
		notification.RegisterRoutes(v1, notificationHandler, jwtManager)
		admin.RegisterRoutes(v1, adminHandler, jwtManager)
	}

	// WebSocket endpoint
	router.GET("/ws/auction/:auction_id", middleware.AuthMiddleware(jwtManager), func(c *gin.Context) {
		handleWebSocket(c, hub)
	})

	// Static files (uploads)
	router.Static("/uploads", "./uploads")

	// Initialize Background Scheduler
	sched := scheduler.New()

	// Auction scheduler service
	auctionSchedulerSvc := auction.NewSchedulerService(auctionRepo, notificationService, hub)
	sched.AddJob(scheduler.Job{
		Name:     "auction-starter",
		Interval: 60 * time.Second,
		Fn:       auctionSchedulerSvc.StartScheduledAuctions,
	})
	sched.AddJob(scheduler.Job{
		Name:     "auction-finisher",
		Interval: 30 * time.Second,
		Fn:       auctionSchedulerSvc.FinishExpiredAuctions,
	})

	// Payment scheduler service
	paymentSchedulerSvc := payment.NewSchedulerService(auctionRepo, notificationService)
	sched.AddJob(scheduler.Job{
		Name:     "payment-deadline-checker",
		Interval: 5 * time.Minute,
		Fn:       paymentSchedulerSvc.CheckPaymentDeadlines,
	})

	// Start scheduler
	schedCtx, schedCancel := context.WithCancel(context.Background())
	sched.Start(schedCtx)

	// Start server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.App.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		logger.Log.Infof("Server starting on port %d", cfg.App.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Info("Shutting down server...")

	// Stop scheduler
	schedCancel()
	sched.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Fatalf("Server forced to shutdown: %v", err)
	}

	logger.Log.Info("Server exited")
}

func handleWebSocket(c *gin.Context, hub *ws.Hub) {
	auctionID := c.Param("auction_id")
	userID := middleware.GetUserID(c)

	upgrader := ws.GetUpgrader()
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Log.Errorf("WebSocket upgrade failed: %v", err)
		return
	}

	client := ws.NewClient(hub, conn, userID, auctionID)
	hub.Register(&ws.Subscription{Client: client, Room: auctionID})

	go client.WritePump()
	go client.ReadPump()
}
