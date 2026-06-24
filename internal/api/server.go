package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spf13/viper"

	"github.com/voxpopuli-inc/sentiment-backend/internal/api/handlers"
	"github.com/voxpopuli-inc/sentiment-backend/internal/api/middleware"
	db "github.com/voxpopuli-inc/sentiment-backend/internal/db/sqlc"
	"github.com/voxpopuli-inc/sentiment-backend/internal/service"
	"github.com/voxpopuli-inc/sentiment-backend/pkg/config"
)

type Server struct {
	router   *gin.Engine
	httpSrv  *http.Server
	pool     *pgxpool.Pool
}

func NewServer(db *db.Queries, cfg *viper.Viper, pool *pgxpool.Pool) *Server {

	authSvc := service.NewAuthService(db, cfg.GetString(config.JwtKey))
	brandSvc := service.NewBrandService(db, pool)

	// Gin setup
	if cfg.GetString(config.Environment) == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	
	
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS())

	authHandler := handlers.NewAuthHandler(authSvc)
	brandHandler := handlers.NewBrandHandler(brandSvc, authSvc)

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := router.Group("/api/v1")
	v1.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
		}
	}

	// Protected routes
	protected := v1.Group("")
	protected.Use(middleware.AuthMiddleware(authSvc))
	{
		// Brands
		brands := protected.Group("/brands")
		{
			brands.POST("", brandHandler.CreateBrand)
			brands.GET("", brandHandler.GetUserBrands)
			brands.GET("/:brandId", brandHandler.GetBrand)
			brands.GET("/:brandId/sentiment", brandHandler.GetSentiment)
			brands.GET("/:brandId/timeline", brandHandler.GetTimeline)
			brands.GET("/:brandId/mentions", brandHandler.GetMentions)
			brands.POST("/:brandId/trigger", brandHandler.TriggerAggregator)
			brands.POST("/:brandId/get-run-results", brandHandler.GetAggregatorResults)
			
		}
	}
	
	return &Server{
		router: router,
		pool:   pool,
	}
}

func (s *Server) Start(port string) error {
	s.httpSrv = &http.Server{
		Addr:         ":" + port,
		Handler:      s.router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	
	return s.httpSrv.ListenAndServe()
}

func (s *Server) Shutdown(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	

	return s.httpSrv.Shutdown(ctx)
}