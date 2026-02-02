package core

import (
	"os"
	"runtime"
)

type Platform struct {
	OS   string
	Arch string
}

func DetectPlatform() Platform {
	return Platform{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
	}
}

func HomeDir() (string, error) {
	// os.UserHomeDir handles Windows/mac/linux
	return os.UserHomeDir()
}
