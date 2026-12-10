package main

import "testing"

func TestMainRunsCleanlyWithoutArguments(t *testing.T) {
	t.Parallel()

	// Runs the real main(): without arguments the root command prints help
	// and returns nil, so main must return instead of calling os.Exit.
	assertNoPanic := func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("main panicked: %v", r)
			}
		}()
		main()
	}
	assertNoPanic()
}
