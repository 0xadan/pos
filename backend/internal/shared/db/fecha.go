package db

import (
	"fmt"
	"time"
)

// formatoFecha es el único formato de fechas de la base (TEXT, UTC, ms).
// El orden de texto coincide con el orden temporal.
const formatoFecha = "2006-01-02T15:04:05.000Z"

// Fecha formatea t en UTC como 2006-01-02T15:04:05.000Z (milisegundos truncados).
func Fecha(t time.Time) string { return t.UTC().Format(formatoFecha) }

// LeerFecha interpreta una fecha guardada con Fecha; rechaza cualquier otro formato.
func LeerFecha(s string) (time.Time, error) {
	t, err := time.Parse(formatoFecha, s)
	if err != nil || Fecha(t) != s {
		return time.Time{}, fmt.Errorf("fecha fuera de formato: %q", s)
	}
	return t.UTC(), nil
}
