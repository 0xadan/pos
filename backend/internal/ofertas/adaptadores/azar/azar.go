// Package azar elige el índice del ganador del sorteo (RN-32): crypto/rand en producción y uno fijo para pruebas.
package azar

import (
	"crypto/rand"
	"errors"
	"math/big"

	"pos/backend/internal/ofertas/servicio"
)

var errSinNumeros = errors.New("azar: no hay de dónde elegir")

// Sistema usa el generador del sistema, sin sesgo.
type Sistema struct{}

// Fijo devuelve siempre ese índice (módulo n): es el adaptador falso.
type Fijo int

var (
	_ servicio.Azar = Sistema{}
	_ servicio.Azar = Fijo(0)
)

// Indice elige en [0, n).
func (Sistema) Indice(n int) (int, error) {
	if n <= 0 {
		return 0, errSinNumeros
	}
	x, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		return 0, err
	}
	return int(x.Int64()), nil
}

// Indice devuelve el fijado.
func (f Fijo) Indice(n int) (int, error) {
	if n <= 0 || f < 0 {
		return 0, errSinNumeros
	}
	return int(f) % n, nil
}
