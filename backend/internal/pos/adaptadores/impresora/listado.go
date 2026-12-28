package impresora

import (
	"context"
	"errors"

	hwdom "pos/backend/internal/hardware/dominio"
	"pos/backend/internal/pos/servicio"
)

var _ servicio.ImpresoraListados = (*Informe)(nil)

// ImprimirListado traduce y manda un informe de resumen y renglones.
func (i *Informe) ImprimirListado(ctx context.Context, d servicio.ListadoImpreso) error {
	imp, ok := i.imp.(interface {
		ImprimirListado(context.Context, hwdom.DatosListado) error
	})
	if !ok {
		return errors.New("impresora: no sabe imprimir listados")
	}
	filas := func(f []servicio.FilaImpresa) []hwdom.FilaListado {
		out := make([]hwdom.FilaListado, 0, len(f))
		for _, x := range f {
			out = append(out, hwdom.FilaListado{Rotulo: x.Rotulo, Detalle: x.Detalle, Valor: x.Valor})
		}
		return out
	}
	return imp.ImprimirListado(ctx, hwdom.DatosListado{Titulo: d.Titulo, Desde: d.Desde, Hasta: d.Hasta, Impreso: d.Impreso,
		Resumen: filas(d.Resumen), Filas: filas(d.Filas), Vacio: d.Vacio})
}
