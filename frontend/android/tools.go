//go:build tools

// Package tools keeps in go.mod what gomobile needs of its own module to bind
// the bridge package, which nothing else here imports.
package tools

import _ "golang.org/x/mobile/bind"
