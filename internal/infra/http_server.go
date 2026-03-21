package infra

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/Today-Asked/Fulfill-Backend/internal/lib"
	"github.com/gin-gonic/gin"
)

type httpServer struct {
	logger *slog.Logger
	env    lib.Env
	router *gin.Engine
	server *http.Server
	ln     net.Listener
}

func NewHTTPServer(logger *slog.Logger, env lib.Env) (lib.HTTPServer, error) {
	if env.GetAppEnv() != "production" {
		gin.SetMode(gin.DebugMode)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"env":    env.GetAppEnv(),
		})
	})

	addr := ":" + env.GetAppPort()
	return &httpServer{
		logger: logger,
		env:    env,
		router: router,
		server: &http.Server{
			Addr:              addr,
			Handler:           router,
			ReadHeaderTimeout: 5 * time.Second,
		},
	}, nil
}

func (s *httpServer) Start(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return lib.Wrap(err, "net.Listen")
	}

	s.ln = ln
	s.logger.Info("[HTTP] server started", slog.String("addr", fmt.Sprintf("http://127.0.0.1%s/healthz", s.server.Addr)))

	go func() {
		if err := s.server.Serve(ln); err != nil && err != http.ErrServerClosed {
			s.logger.Error("[HTTP] server stopped unexpectedly", slog.String("error", err.Error()))
		}
	}()

	return nil
}

func (s *httpServer) Stop(ctx context.Context) error {
	if err := s.server.Shutdown(ctx); err != nil {
		return lib.Wrap(err, "server.Shutdown")
	}

	s.logger.Info("[HTTP] server stopped")
	return nil
}

func (s *httpServer) Addr() *net.TCPAddr {
	if s.ln != nil {
		if tcpAddr, ok := s.ln.Addr().(*net.TCPAddr); ok {
			return tcpAddr
		}
	}

	addr, err := net.ResolveTCPAddr("tcp", s.server.Addr)
	if err != nil {
		return nil
	}

	return addr
}

func (s *httpServer) GetRouter() *gin.Engine {
	return s.router
}
