// Package logger builds the process logger.
//
// This package is the single swap point for bm-logging-go: replace the
// handler internals of newLogger and every call site keeps working unchanged.
package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"
)

// New builds the process logger: JSON records to stdout at the given level.
func New(level string) (*slog.Logger, error) {
	return newLogger(os.Stdout, level)
}

// NewWithWriter builds a logger writing JSON records to w, for embedding and
// tests.
func NewWithWriter(w io.Writer, level string) (*slog.Logger, error) {
	return newLogger(w, level)
}

func newLogger(w io.Writer, level string) (*slog.Logger, error) {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		return nil, fmt.Errorf("logger: parse level %q: %w", level, err)
	}
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: lvl})), nil
}
