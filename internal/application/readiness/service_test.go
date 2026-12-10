package readiness

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lalvins/ai-base-go-project/internal/domain/system"
)

func TestServiceLiveness(t *testing.T) {
	t.Parallel()
	sys, err := system.New("base-go-project", "1.0.0")
	require.NoError(t, err)
	svc := NewService(sys)

	assert.NoError(t, svc.Liveness(context.Background()))
}

func TestServiceReadiness(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		version string
	}{
		"release version": {version: "1.2.3"},
		"dev version":     {version: "dev"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sys, err := system.New("base-go-project", tc.version)
			require.NoError(t, err)
			svc := NewService(sys)

			report, err := svc.Readiness(context.Background())
			require.NoError(t, err)
			assert.Equal(t, Report{
				Status:  StatusReady,
				System:  "base-go-project",
				Version: tc.version,
			}, report)
		})
	}
}
