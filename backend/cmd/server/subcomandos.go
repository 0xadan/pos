//go:build !e2e

package main

import (
	"context"
	"io"
)

// subcomandoExtra: sin -tags e2e no hay subcomandos de prueba (make build).
func subcomandoExtra([]string) (func(ctx context.Context, getenv func(string) string, stdout, stderr io.Writer) error, bool) {
	return nil, false
}
