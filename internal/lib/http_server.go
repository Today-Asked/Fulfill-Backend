package lib

import (
	"context"
	"net"

	"github.com/gin-gonic/gin"
)

type HTTPServer interface {
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
	Addr() *net.TCPAddr
	GetRouter() *gin.Engine
}
