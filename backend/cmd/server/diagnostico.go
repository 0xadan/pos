package main

import (
	"context"
	"errors"
	"io"

	"pos/backend/internal/shared/diagnostico"
	"pos/backend/internal/shared/reloj"
)

// Esqueleto de T-PC6-12 (tanda B): las pruebas de diagnostico_test.go fallan
// hasta que dev-backend lo implemente.

const (
	subcomandoDiagnostico = "diagnostico"
	argImprimir           = "imprimir"
	txtUsoDiagnostico     = "Uso: pos-server diagnostico [imprimir]"
)

// runDiagnostico corre el subcomando y devuelve el código de salida (0, 1 o 2).
func runDiagnostico(ctx context.Context, getenv func(string) string, args []string, sis diagnostico.Sistema, carga diagnostico.Carga, rel reloj.Reloj, stdout, stderr io.Writer) int {
	return -1
}

// cargaSintetica es la Carga real: servidor real en el mismo proceso sobre
// <dirTrabajo>/.diagnostico-* con 4.000 productos y un ticket de 50 ítems.
type cargaSintetica struct{}

func (cargaSintetica) Medir(ctx context.Context, dirTrabajo, dirConfig string) (diagnostico.Medicion, error) {
	return diagnostico.Medicion{}, errors.New("sin implementar")
}
