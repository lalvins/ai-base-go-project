package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lalvins/ai-base-go-project/internal/application/readiness"
)

// fakeHealthService is the verified fake of the HealthService port.
type fakeHealthService struct {
	livenessErr  error
	readinessRep readiness.Report
	readinessErr error
}

func (f *fakeHealthService) Liveness(context.Context) error { return f.livenessErr }

func (f *fakeHealthService) Readiness(context.Context) (readiness.Report, error) {
	return f.readinessRep, f.readinessErr
}

func TestLiveness(t *testing.T) {
	tests := map[string]struct {
		livenessErr error
		wantCode    int
		wantStatus  string
	}{
		"alive":       {wantCode: http.StatusOK, wantStatus: "alive"},
		"unavailable": {livenessErr: context.Canceled, wantCode: http.StatusServiceUnavailable, wantStatus: "unavailable"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			engine := NewEngine(&fakeHealthService{livenessErr: tc.livenessErr}, gin.TestMode)

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/health/liveness", nil)
			engine.ServeHTTP(rec, req)

			require.Equal(t, tc.wantCode, rec.Code)
			var body livenessResponse
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, tc.wantStatus, body.Status)
		})
	}
}

func TestReadiness(t *testing.T) {
	tests := map[string]struct {
		readinessErr error
		readinessRep readiness.Report
		wantCode     int
		wantBody     readinessResponse
	}{
		"ready": {
			readinessRep: readiness.Report{Status: "ready", System: "base-go-project", Version: "1.0.0"},
			wantCode:     http.StatusOK,
			wantBody:     readinessResponse{Status: "ready", System: "base-go-project", Version: "1.0.0"},
		},
		"unavailable": {
			readinessErr: context.DeadlineExceeded,
			wantCode:     http.StatusServiceUnavailable,
			wantBody:     readinessResponse{Status: "unavailable"},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			svc := &fakeHealthService{readinessRep: tc.readinessRep, readinessErr: tc.readinessErr}
			engine := NewEngine(svc, gin.TestMode)

			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/health/readiness", nil)
			engine.ServeHTTP(rec, req)

			require.Equal(t, tc.wantCode, rec.Code)
			var body readinessResponse
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, tc.wantBody, body)
		})
	}
}

func TestNewServer(t *testing.T) {
	t.Parallel()
	engine := NewEngine(&fakeHealthService{}, gin.TestMode)

	srv := NewServer("127.0.0.1", 8080, engine)

	assert.Equal(t, "127.0.0.1:8080", srv.Addr)
	assert.Equal(t, http.Handler(engine), srv.Handler)
	assert.Positive(t, srv.ReadHeaderTimeout)
}
