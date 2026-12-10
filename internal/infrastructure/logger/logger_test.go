package logger

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewValidLevels(t *testing.T) {
	t.Parallel()
	for _, level := range []string{"debug", "info", "warn", "error", "DEBUG", "ERROR"} {
		log, err := New(level)
		require.NoError(t, err, "level %q", level)
		require.NotNil(t, log)
	}
}

func TestNewInvalidLevel(t *testing.T) {
	t.Parallel()
	log, err := New("verbose")
	require.Error(t, err)
	assert.Nil(t, log)
	assert.ErrorContains(t, err, `logger: parse level "verbose"`)
}

func TestNewWithWriterJSONShape(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	log, err := NewWithWriter(&buf, "debug")
	require.NoError(t, err)

	log.Info("hello", slog.String("serviceName", "base-go-project"))

	var record map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &record))
	assert.Equal(t, "hello", record["msg"])
	assert.Equal(t, "base-go-project", record["serviceName"])
	assert.Equal(t, "INFO", record["level"])
}

func TestNewWithWriterLevelFiltering(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	log, err := NewWithWriter(&buf, "error")
	require.NoError(t, err)

	log.Info("dropped")

	assert.Empty(t, buf.Bytes(), "info records must not pass an error-level logger")
}
