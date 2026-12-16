// Package impresora adapta la impresión de carteles de hardware al puerto servicio.ImpresoraCarteles de
// ofertas (T-PC6-18, RF-16). Ofertas no importa hardware: la traducción vive acá.
package impresora

import (
	"context"

	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/raster"
)

// Imprimidor es lo que ofrece hardware/servicio.ImpresoraEtiquetas: una copia, un Enviar.
type Imprimidor interface {
	ImprimirCartel(ctx context.Context, m *raster.Mapa) error
}

// Carteles cumple servicio.ImpresoraCarteles.
type Carteles struct{ imp Imprimidor }

var _ servicio.ImpresoraCarteles = (*Carteles)(nil)

// NuevoCarteles arma el adaptador.
func NuevoCarteles(imp Imprimidor) *Carteles { return &Carteles{imp: imp} }

// ImprimirCartel manda una copia del cartel.
func (c *Carteles) ImprimirCartel(ctx context.Context, m *raster.Mapa) error {
	return c.imp.ImprimirCartel(ctx, m)
}
