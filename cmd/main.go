package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/voxpopuli-inc/sentiment-backend/internal/api"

	db "github.com/voxpopuli-inc/sentiment-backend/internal/db"
	"github.com/voxpopuli-inc/sentiment-backend/pkg/config"
)

func main() {

	_ = godotenv.Load()



	config.New(
		config.InitViper,
	)

	cfg := config.GetViper()

	
	conn, err := db.Connect(config.GetViper().GetString(config.DBURL))
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer conn.Close()

	server := api.NewServer(conn, cfg)

	go func() {
		log.Printf("API server starting on %s", cfg.GetString(config.SERVER_PORT))
		if err := server.Start(cfg.GetString(config.SERVER_PORT)); err != nil {
			log.Fatal("Server error:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down API server...")
	server.Shutdown(5 * time.Second)
}