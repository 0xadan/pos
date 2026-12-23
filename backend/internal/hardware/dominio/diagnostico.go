package dominio

import (
	"fmt"
	"time"
)

// DatosDiagnostico es la tabla «Cómo está todo» para imprimir (ADR 0092).
type DatosDiagnostico struct {
	Impreso time.Time // ya en hora de Buenos Aires
	Filas   []FilaDiagnostico
}

// FilaDiagnostico es un renglón: rótulo, estado (OK, FALLA o AVISO) y detalle.
type FilaDiagnostico struct{ Nombre, Estado, Detalle string }

// maxRenglonesDetalle acota el detalle de una fila en el papel.
const maxRenglonesDetalle = 6

// ImpresoDiagnostico compone y codifica el diagnóstico (un corte, sin pulso).
func ImpresoDiagnostico(d DatosDiagnostico, columnas int) ([]byte, error) {
	if err := validarColumnas(columnas); err != nil {
		return nil, fmt.Errorf("componer diagnóstico: %w", err)
	}
	n := columnas
	l := []Linea{
		{Texto: "DIAGNÓSTICO", Alineacion: AlinearCentro, Negrita: true},
		izquierda(dosColumnas("Impreso", fechaImpresa(d.Impreso), n)),
		separadorLinea(n),
	}
	for _, f := range d.Filas {
		l = append(l, Linea{Texto: dosColumnas(normalizar(f.Nombre), f.Estado, n), Negrita: f.Estado != "OK"})
		for _, r := range partirPorPalabra(f.Detalle, n-2, maxRenglonesDetalle) {
			l = append(l, izquierda("  "+r))
		}
	}
	return CodificarLineas(l), nil
}
