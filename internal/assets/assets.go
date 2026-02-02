package assets

import "embed"

// Templates embedded into the devkit binary.
//
//go:embed templates/**
var FS embed.FS
