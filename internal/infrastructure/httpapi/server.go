package httpapi

import (
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// NewEngine builds the Gin engine with every route mounted. The mode is
// explicit so the production path never depends on ambient gin.SetMode state.
func NewEngine(svc HealthService, mode string) *gin.Engine {
	gin.SetMode(mode)
	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.GET("/health/liveness", handleLiveness(svc))
	engine.GET("/health/readiness", handleReadiness(svc))
	return engine
}

// NewServer wraps the handler in an http.Server with safe defaults, including
// a ReadHeaderTimeout to mitigate slow-header attacks (gosec G112).
func NewServer(host string, port int, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              net.JoinHostPort(host, strconv.Itoa(port)),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
