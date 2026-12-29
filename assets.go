package registry

import "embed"

// PreviewSources is the pinned editor build context shipped with the CLI.
// assets.go itself is omitted so the temporary runner does not embed another copy.
//
//go:embed go.mod go.sum LICENSE community/confirm/component.go internal/layout/layout.go registry.go components/*/component.go components/*/component.json internal/manifest/*.go internal/playground/*.go internal/personalize/*.go internal/remote/*.go internal/source/*.go internal/policy/*.go
var PreviewSources embed.FS
