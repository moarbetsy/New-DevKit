package cli

import (
	"fmt"
	"runtime"
)

var (
	// These can be injected at build time:
	//   go build -ldflags "-X github.com/moarbetsy/devkit/internal/cli.Version=1.2.3 -X github.com/moarbetsy/devkit/internal/cli.Commit=abc"
	Version = "0.1.0-dev"
	Commit  = "dirty"
)

func VersionString() string {
	return fmt.Sprintf("devkit %s (%s) %s/%s %s", Version, Commit, runtime.GOOS, runtime.GOARCH, runtime.Version())
}
