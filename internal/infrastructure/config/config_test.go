package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, Config{
		HTTP: HTTPConfig{Host: "0.0.0.0", Port: 8080},
		Log:  LogConfig{Level: "info"},
	}, cfg)
}

func TestLoadEnvOverrides(t *testing.T) {
	t.Setenv("BASE_GO_PROJECT_HTTP_HOST", "127.0.0.1")
	t.Setenv("BASE_GO_PROJECT_HTTP_PORT", "9090")
	t.Setenv("BASE_GO_PROJECT_LOG_LEVEL", "debug")

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1", cfg.HTTP.Host)
	assert.Equal(t, 9090, cfg.HTTP.Port)
	assert.Equal(t, "debug", cfg.Log.Level)
}

func TestLoadInvalid(t *testing.T) {
	tests := map[string]struct {
		envs map[string]string
		want []string
	}{
		"invalid port": {
			envs: map[string]string{"BASE_GO_PROJECT_HTTP_PORT": "0"},
			want: []string{"http.port 0 must be in [1, 65535]"},
		},
		"invalid level": {
			envs: map[string]string{"BASE_GO_PROJECT_LOG_LEVEL": "verbose"},
			want: []string{`log.level "verbose" must be one of debug, info, warn, error`},
		},
		"both invalid": {
			envs: map[string]string{
				"BASE_GO_PROJECT_HTTP_PORT": "70000",
				"BASE_GO_PROJECT_LOG_LEVEL": "nope",
			},
			want: []string{
				"http.port 70000 must be in [1, 65535]",
				`log.level "nope" must be one of debug, info, warn, error`,
			},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			for k, v := range tc.envs {
				t.Setenv(k, v)
			}
			cfg, err := Load()
			require.Error(t, err)
			for _, want := range tc.want {
				assert.Contains(t, err.Error(), want)
			}
			assert.Equal(t, Config{}, cfg)
		})
	}
}

// Empty environment variables are treated as unset by viper, so the empty
// host invariant is covered through Validate directly.
func TestValidateEmptyHost(t *testing.T) {
	t.Parallel()
	cfg := Config{HTTP: HTTPConfig{Host: "", Port: 8080}, Log: LogConfig{Level: "info"}}
	err := cfg.Validate()
	require.Error(t, err)
	assert.ErrorContains(t, err, "http.host must not be empty")
}

func TestValidateAllowsEdgePort(t *testing.T) {
	t.Parallel()
	for _, port := range []int{1, 65535} {
		cfg := Config{HTTP: HTTPConfig{Host: "0.0.0.0", Port: port}, Log: LogConfig{Level: "info"}}
		assert.NoError(t, cfg.Validate(), "port %d", port)
	}
}

func TestValidateAcceptsAnyLevelCase(t *testing.T) {
	t.Parallel()
	for _, level := range []string{"DEBUG", "Info", "warn", "ERROR"} {
		cfg := Config{HTTP: HTTPConfig{Host: "0.0.0.0", Port: 8080}, Log: LogConfig{Level: level}}
		assert.NoError(t, cfg.Validate(), "level %q", level)
	}
}
