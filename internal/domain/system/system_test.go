package system

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		name        string
		version     string
		wantErr     error
		wantName    string
		wantVersion string
	}{
		"valid system":  {name: "base-go-project", version: "1.0.0", wantName: "base-go-project", wantVersion: "1.0.0"},
		"empty name":    {name: "", version: "1.0.0", wantErr: ErrEmptyName},
		"empty version": {name: "base-go-project", version: "", wantErr: ErrEmptyVersion},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sys, err := New(tc.name, tc.version)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				assert.Equal(t, System{}, sys)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantName, sys.Name())
			assert.Equal(t, tc.wantVersion, sys.Version())
		})
	}
}

func TestNewSentinelErrorsAreDistinct(t *testing.T) {
	t.Parallel()
	assert.NotErrorIs(t, ErrEmptyName, ErrEmptyVersion)
}
