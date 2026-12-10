package cli

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRootCommandVersion(t *testing.T) {
	root := NewRootCommand("1.0.0-test")
	require.Equal(t, "1.0.0-test", root.Version)

	var hasServe bool
	for _, cmd := range root.Commands() {
		if cmd.Name() == "serve" {
			hasServe = true
		}
	}
	assert.True(t, hasServe, "root command must expose serve")
}

func TestServeRejectsExtraArgs(t *testing.T) {
	cmd := newServeCmd("1.0.0-test")
	cmd.SetArgs([]string{"unexpected"})
	err := cmd.Execute()
	require.Error(t, err)
}

func TestExecuteRootWithoutArguments(t *testing.T) {
	err := Execute("1.0.0-test")
	require.NoError(t, err)
}

func TestServeBindFailure(t *testing.T) {
	// Keep a listener open so the address is taken and ListenAndServe fails.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { require.NoError(t, l.Close()) }()
	addr := l.Addr().String()
	host, portStr, err := net.SplitHostPort(addr)
	require.NoError(t, err)

	t.Setenv("BASE_GO_PROJECT_HTTP_HOST", host)
	t.Setenv("BASE_GO_PROJECT_HTTP_PORT", portStr)

	cmd := newServeCmd("1.0.0-test")
	cmd.SetContext(context.Background())
	cmd.SetArgs(nil)
	err = cmd.Execute()
	require.Error(t, err)
	assert.ErrorContains(t, err, "http server:")
}

func TestServeInvalidConfigFailsFast(t *testing.T) {
	t.Setenv("BASE_GO_PROJECT_LOG_LEVEL", "verbose")

	cmd := newServeCmd("1.0.0-test")
	cmd.SetContext(context.Background())
	cmd.SetArgs(nil)
	err := cmd.Execute()
	require.Error(t, err)
	assert.ErrorContains(t, err, "load config")
}

func TestServeRunsUntilCanceled(t *testing.T) {
	addr := freeAddr(t)
	host, portStr, err := net.SplitHostPort(addr)
	require.NoError(t, err)

	t.Setenv("BASE_GO_PROJECT_HTTP_HOST", host)
	t.Setenv("BASE_GO_PROJECT_HTTP_PORT", portStr)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	cmd := newServeCmd("1.0.0-test")
	cmd.SetContext(ctx)
	cmd.SetArgs(nil)
	go func() { done <- cmd.Execute() }()

	healthURL := "http://" + net.JoinHostPort(host, portStr) + "/health/readiness"
	assertEventuallyServing(t, healthURL)

	resp, err := http.Get(healthURL)
	require.NoError(t, err)
	defer func() { require.NoError(t, resp.Body.Close()) }()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body struct {
		Status  string `json:"status"`
		System  string `json:"system"`
		Version string `json:"version"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	assert.Equal(t, "ready", body.Status)
	assert.Equal(t, "base-go-project", body.System)
	assert.Equal(t, "1.0.0-test", body.Version)

	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(15 * time.Second):
		t.Fatal("serve did not shut down after context cancellation")
	}
}

// freeAddr reserves a loopback address on an ephemeral port, then releases it.
func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := l.Addr().String()
	require.NoError(t, l.Close())
	return addr
}

func assertEventuallyServing(t *testing.T, url string) {
	t.Helper()
	client := &http.Client{Timeout: 500 * time.Millisecond}
	deadline := time.Now().Add(10 * time.Second)
	for {
		resp, err := client.Get(url)
		if err == nil {
			_ = resp.Body.Close()
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("service did not start serving %s: %v", url, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
