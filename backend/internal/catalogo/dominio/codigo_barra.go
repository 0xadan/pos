package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// MaxCodigoBarra es el largo máximo de un código de barras (7.2).
const MaxCodigoBarra = 20

// MaxUnidadesPorPack es el tope máximo de unidades en un pack (RF-34, T-PC1-06).
const MaxUnidadesPorPack int64 = 10_000

// DatosCodigoBarra es lo que se escribe de un código, además del código y
// del producto (RF-34). PrecioPackCentavos nil = sin precio de pack (se
// calcula al escanear, T-PC1-10).
type DatosCodigoBarra struct {
	UnidadesPorPack    int64
	PrecioPackCentavos *dinero.Centavos
}

// CodigoBarra es un CODIGO_BARRA guardado (7.2). Quitarlo es DELETE real
// (ADR 0007), así que no tiene baja lógica.
type CodigoBarra struct {
	Codigo     string
	ProductoID int64
	DatosCodigoBarra
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ValidarCodigoBarra exige de 1 a 20 dígitos fuera de los rangos reservados
// 01–09 (genéricos) y 100–399 (PLU) (criterio 4, resolución 5).
func ValidarCodigoBarra(cod string) error {
	if !soloDigitos(cod) || len(cod) > MaxCodigoBarra {
		return DatosInvalidos("El código de barras lleva solo números, hasta 20.")
	}
	if esGenerico(cod) {
		return DatosInvalidos("De 01 a 09 son códigos genéricos: usá otro código.")
	}
	if esPLU(cod) {
		return DatosInvalidos("De 100 a 399 son PLU de pesables: usá otro código.")
	}
	return nil
}

// ValidarPack exige al menos una unidad (hasta MaxUnidadesPorPack), y un precio
// de pack (opcional) solo con más de una unidad y entre 0 y MaxImporteCentavos.
func ValidarPack(d DatosCodigoBarra) error {
	if d.UnidadesPorPack < 1 {
		return DatosInvalidos("Las unidades por pack son 1 o más.")
	}
	if d.UnidadesPorPack > MaxUnidadesPorPack {
		return DatosInvalidos("Las unidades por pack no pueden superar 10.000.")
	}
	if d.PrecioPackCentavos == nil {
		return nil
	}
	if d.UnidadesPorPack == 1 {
		return DatosInvalidos("El precio de pack va solo con más de una unidad.")
	}
	if *d.PrecioPackCentavos < 0 {
		return DatosInvalidos("El precio de pack no puede ser negativo.")
	}
	if *d.PrecioPackCentavos > dinero.MaxImporteCentavos {
		return DatosInvalidos("El precio de pack no puede superar $100.000.000.")
	}
	return nil
}

// MismoPrecioPack dice si dos precios de pack son iguales (nil = sin precio).
func MismoPrecioPack(a, b *dinero.Centavos) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
