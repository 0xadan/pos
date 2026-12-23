package dominio

import (
	"sort"
	"time"

	"pos/backend/internal/shared/dinero"
)

// CompraDeProducto es una línea de compra de un producto a un proveedor (RF-31, RF-66).
type CompraDeProducto struct {
	Fecha         string // YYYY-MM-DD, día local de la compra
	CostoUnitario dinero.Centavos
}

// ProductoDeProveedor es un producto que se le compra a un proveedor, con su ritmo de compra (RF-66).
type ProductoDeProveedor struct {
	ID           int64
	Nombre       string
	CadaDias     *int // nil con una sola fecha de compra
	UltimaCompra string
	Costo        dinero.Centavos // el de la última compra
	Stock        *dinero.Milesimas
	PorTerminar  bool
}

// CadaDias es el intervalo medio, en días y redondeado, entre las fechas distintas de compra: (última −
// primera) / (fechas − 1). nil con menos de dos fechas distintas o si alguna no es una fecha.
func CadaDias(fechas []string) *int {
	dias := map[string]bool{}
	for _, f := range fechas {
		dias[f] = true
	}
	if len(dias) < 2 {
		return nil
	}
	orden := make([]string, 0, len(dias))
	for f := range dias {
		orden = append(orden, f)
	}
	sort.Strings(orden)
	a, errA := time.Parse(time.DateOnly, orden[0])
	b, errB := time.Parse(time.DateOnly, orden[len(orden)-1])
	if errA != nil || errB != nil {
		return nil
	}
	total := int(b.Sub(a).Hours()/24 + 0.5)
	n := len(orden) - 1
	c := (total + n/2) / n // redondeo al entero más cercano, mitad hacia arriba
	return &c
}

// PorTerminar dice si lo que queda no alcanza para repetir lo vendido en la ventana de referencia (7 días,
// como la reposición). Sin control de stock (stock nil) nunca.
func PorTerminar(stock *dinero.Milesimas, vendido dinero.Milesimas) bool {
	return stock != nil && *stock <= vendido
}
