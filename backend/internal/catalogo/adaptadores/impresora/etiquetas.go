// Package impresora adapta la impresión de etiquetas de hardware al puerto
// servicio.ImpresoraEtiquetas del catálogo (T-PC1-20, RF-15). El catálogo no
// importa hardware: la traducción vive acá.
package impresora

import (
	"context"

	catdom "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	hwdom "pos/backend/internal/hardware/dominio"
	"pos/backend/internal/shared/raster"
)

// Imprimidor es lo que usa el adaptador de hardware/servicio
// (*servicio.ImpresoraEtiquetas).
type Imprimidor interface {
	ImprimirEtiqueta(ctx context.Context, d hwdom.DatosEtiqueta) error
	ImprimirEtiquetaImagen(ctx context.Context, m *raster.Mapa) error
}

// Etiquetas cumple servicio.ImpresoraEtiquetas.
type Etiquetas struct {
	imp Imprimidor
}

var _ servicio.ImpresoraEtiquetas = (*Etiquetas)(nil)

// NuevasEtiquetas arma el adaptador.
func NuevasEtiquetas(imp Imprimidor) *Etiquetas { return &Etiquetas{imp: imp} }

// ImprimirEtiqueta traduce los datos y manda la etiqueta. RF-15.
func (e *Etiquetas) ImprimirEtiqueta(ctx context.Context, d catdom.DatosEtiqueta) error {
	return e.imp.ImprimirEtiqueta(ctx, hwdom.DatosEtiqueta{
		Nombre:              d.Nombre,
		Pesable:             d.Pesable,
		PrecioCentavos:      d.PrecioCentavos,
		CodigoBarras:        d.CodigoBarras,
		PrecioActualizadoEn: d.PrecioActualizadoEn,
		PorMedidaCentavos:   d.PorMedidaCentavos,
		Medida:              d.Medida,
	})
}

// ImprimirImagen manda una etiqueta con modelo como imagen (GS v 0), sin pulso. RF-15, T-PC6-21.
func (e *Etiquetas) ImprimirImagen(ctx context.Context, m *raster.Mapa) error {
	return e.imp.ImprimirEtiquetaImagen(ctx, m)
}
