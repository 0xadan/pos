// Package impresora adapta la impresión a pedido de hardware al puerto servicio.ImpresoraMermas (RF-51). contabilidad
// no importa hardware en su núcleo: la traducción vive acá.
package impresora

import (
	"context"

	"pos/backend/internal/contabilidad/servicio"
	hwdom "pos/backend/internal/hardware/dominio"
)

// Imprimidor lo cumple hardware/servicio.ImpresoraEtiquetas.
type Imprimidor interface {
	ImprimirListado(ctx context.Context, d hwdom.DatosListado) error
}

// Mermas cumple servicio.ImpresoraMermas.
type Mermas struct{ imp Imprimidor }

var _ servicio.ImpresoraMermas = (*Mermas)(nil)

// NuevasMermas arma el adaptador.
func NuevasMermas(imp Imprimidor) *Mermas { return &Mermas{imp: imp} }

// ImprimirMermas traduce y manda el informe.
func (m *Mermas) ImprimirMermas(ctx context.Context, d servicio.MermasImpresas) error {
	filas := func(f []servicio.FilaImpresa) []hwdom.FilaListado {
		out := make([]hwdom.FilaListado, 0, len(f))
		for _, x := range f {
			out = append(out, hwdom.FilaListado{Rotulo: x.Rotulo, Detalle: x.Detalle, Valor: x.Valor})
		}
		return out
	}
	return m.imp.ImprimirListado(ctx, hwdom.DatosListado{Titulo: "MERMAS", Desde: d.Desde, Hasta: d.Hasta, Impreso: d.Impreso,
		Resumen: filas(d.Resumen), Filas: filas(d.Filas), Vacio: "Sin bajas en el período"})
}
