package main

import (
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/voxpopuli-inc/sentiment-backend/internal/api"
)

func main() {
	PORT:= 4747

	server := api.NewServer()

	go func() {
		log.Printf("API server starting on %d", PORT)
		if err := server.Start(strconv.Itoa(PORT)); err != nil {
			log.Fatal("Server error:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down API server...")
	server.Shutdown(5 * time.Second)
}