// Package system holds the System domain entity describing the running service.
package system

import "errors"

// Sentinel errors returned when System invariants are violated.
var (
	// ErrEmptyName is returned when the system name is empty.
	ErrEmptyName = errors.New("system: name must not be empty")

	// ErrEmptyVersion is returned when the system version is empty.
	ErrEmptyVersion = errors.New("system: version must not be empty")
)

// System is the domain entity describing the running service.
type System struct {
	name    string
	version string
}

// New creates a System, enforcing the entity invariants.
func New(name, version string) (System, error) {
	if name == "" {
		return System{}, ErrEmptyName
	}
	if version == "" {
		return System{}, ErrEmptyVersion
	}
	return System{name: name, version: version}, nil
}

// Name returns the system name.
func (s System) Name() string { return s.name }

// Version returns the system version.
func (s System) Version() string { return s.version }
