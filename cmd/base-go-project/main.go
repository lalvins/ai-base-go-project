// Command base-go-project runs the base Go backend service.
package main

import (
	"fmt"
	"os"

	"github.com/lalvins/ai-base-go-project/internal/cli"
)

// version is overridden at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := cli.Execute(version); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
