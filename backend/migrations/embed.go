// Package migrations tiene las migraciones SQL del POS, numeradas
// (NNNN_nombre.sql) y embebidas en el binario. Las aplica db.Migrar al
// arrancar. Nunca se edita una migración ya aplicada: se agrega una nueva.
package migrations

import "embed"

// Archivos son los .sql de esta carpeta.
//
//go:embed *.sql
var Archivos embed.FS
