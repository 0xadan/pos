package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// SubaDeCosto es la suba de costo por compra que todavía no se trasladó al precio (RF-40, ADR 0086).
type SubaDeCosto struct {
	Anterior, Nuevo dinero.Centavos
	// Compra es la fecha y hora del último cambio de costo hecho por una compra o una boleta.
	Compra time.Time
}

// SubaPendiente mira el historial de un producto (en orden de fecha): solo los cambios de costo hechos por
// una compra o una boleta, posteriores al último cambio de precio y con un costo anterior. ok=false si no
// quedó ninguno o si el costo no subió.
func SubaPendiente(historial []HistorialPrecio) (SubaDeCosto, bool) {
	var ultimoPrecio time.Time
	for _, h := range historial {
		if h.Campo == CampoPrecioVenta && h.FechaHora.After(ultimoPrecio) {
			ultimoPrecio = h.FechaHora
		}
	}
	var s SubaDeCosto
	for _, h := range historial {
		if h.Campo != CampoCosto || (h.Origen != OrigenCompra && h.Origen != OrigenBoletaIA) || !h.FechaHora.After(ultimoPrecio) ||
			h.ValorAnteriorCentavos == nil || *h.ValorAnteriorCentavos <= 0 || h.ValorNuevoCentavos == nil {
			continue
		}
		if s.Compra.IsZero() {
			s.Anterior = *h.ValorAnteriorCentavos
		}
		s.Nuevo, s.Compra = *h.ValorNuevoCentavos, h.FechaHora
	}
	return s, !s.Compra.IsZero() && s.Nuevo > s.Anterior
}

// PrecioConElMismoMargen lleva el precio en la proporción de la suba del costo (al centavo) y lo redondea
// al múltiplo más cercano; si el costo subió, el precio no queda igual ni más bajo, y el redondeo no lo
// deja por debajo del costo nuevo (RF-40).
func PrecioConElMismoMargen(precio, anterior, nuevo, multiplo dinero.Centavos) (dinero.Centavos, error) {
	p, err := dinero.MultiplicarDividir(int64(precio), int64(nuevo), int64(anterior))
	if err != nil {
		return 0, err
	}
	var v dinero.Centavos
	if nuevo > anterior {
		v, err = dinero.RedondearPrecioDeSuba(dinero.Centavos(p), precio, multiplo)
	} else {
		v, err = dinero.RedondearPrecio(dinero.Centavos(p), multiplo)
	}
	if err != nil {
		return 0, err
	}
	return dinero.RespetarCosto(v, dinero.Centavos(p), nuevo, multiplo)
}
