// Package readiness exposes the application use case backing the health probes.
package readiness

import (
	"context"

	"github.com/lalvins/ai-base-go-project/internal/domain/system"
)

// StatusReady is the report status of a system able to serve traffic.
const StatusReady = "ready"

// Report describes the readiness of the system.
type Report struct {
	Status  string
	System  string
	Version string
}

// Service implements the readiness use case for the system aggregate.
type Service struct {
	sys system.System
}

// NewService builds a readiness Service around the system aggregate.
func NewService(sys system.System) *Service {
	return &Service{sys: sys}
}

// Liveness reports whether the process is alive. It is always nil while the
// process runs and becomes a dependency ping loop once real dependencies land.
func (s *Service) Liveness(context.Context) error {
	return nil
}

// Readiness returns the readiness report derived from the system aggregate.
func (s *Service) Readiness(context.Context) (Report, error) {
	return Report{
		Status:  StatusReady,
		System:  s.sys.Name(),
		Version: s.sys.Version(),
	}, nil
}
