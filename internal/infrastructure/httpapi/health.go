// Package httpapi exposes the HTTP driving adapters of the service.
package httpapi

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/lalvins/ai-base-go-project/internal/application/readiness"
)

// HealthService is the health-check port consumed by the HTTP adapters. It is
// declared here, at its consumer, and satisfied by application services.
type HealthService interface {
	Liveness(ctx context.Context) error
	Readiness(ctx context.Context) (readiness.Report, error)
}

var _ HealthService = (*readiness.Service)(nil)

// livenessResponse is the transport shape of a liveness probe.
type livenessResponse struct {
	Status string `json:"status"`
}

// readinessResponse is the transport shape of a readiness probe.
type readinessResponse struct {
	Status  string `json:"status"`
	System  string `json:"system"`
	Version string `json:"version"`
}

func handleLiveness(svc HealthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := svc.Liveness(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, livenessResponse{Status: "unavailable"})
			return
		}
		c.JSON(http.StatusOK, livenessResponse{Status: "alive"})
	}
}

func handleReadiness(svc HealthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		report, err := svc.Readiness(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, readinessResponse{Status: "unavailable"})
			return
		}
		c.JSON(http.StatusOK, readinessResponse{
			Status:  report.Status,
			System:  report.System,
			Version: report.Version,
		})
	}
}
