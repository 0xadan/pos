package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// FondoFijoMaximo es el tope del fondo fijo: $100.000.000 (C4, RNF-12).
const FondoFijoMaximo dinero.Centavos = dinero.MaxImporteCentavos

// ValidarFondoFijo acepta de $0 a FondoFijoMaximo (RF-20, C4).
func ValidarFondoFijo(c dinero.Centavos) error {
	if c < 0 || c > FondoFijoMaximo {
		return ErrFondoInvalido
	}
	return nil
}

// EstadoTurno es el estado de CAJA_TURNO, escrito como en la base.
type EstadoTurno string

// Estados del turno. CERRADO es final.
const (
	EstadoAbierto EstadoTurno = "ABIERTO"
	EstadoCerrado EstadoTurno = "CERRADO"
)

// Turno es un turno de caja con quién lo abrió y en qué dispositivo.
type Turno struct {
	ID                int64
	Estado            EstadoTurno
	FondoFijoCentavos dinero.Centavos
	Apertura          time.Time // UTC, milisegundos
	UsuarioID         int64
	UsuarioNombre     string
	DispositivoID     int64
	DispositivoNombre string
}
