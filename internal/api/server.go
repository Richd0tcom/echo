package api


import (
	"context"
	"net/http"
	"time"


	"github.com/gin-gonic/gin"
)

type Server struct {
	router   *gin.Engine
	httpSrv  *http.Server
}

func NewServer() *Server {
	
	
	router := gin.New()
	router.Use(gin.Recovery())
	


	return &Server{
		router: router,
	}
}

func (s *Server) Start(port string) error {
	s.httpSrv = &http.Server{
		Addr:         ":" + port,
		Handler:      s.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	
	return s.httpSrv.ListenAndServe()
}

func (s *Server) Shutdown(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	

	return s.httpSrv.Shutdown(ctx)
}