// Package impresora adapta la impresión a pedido de hardware al puerto
// servicio.ImpresoraInforme de la caja (T-DIS-04, RF-64). pos no importa
// hardware: la traducción vive acá.
package impresora

import (
	"context"

	hwdom "pos/backend/internal/hardware/dominio"
	"pos/backend/internal/pos/servicio"
)

// Imprimidor es lo que usa el adaptador de hardware/servicio
// (*servicio.ImpresoraEtiquetas, que también imprime el informe).
type Imprimidor interface {
	ImprimirInformeVentas(ctx context.Context, d hwdom.DatosInformeVentas) error
}

// Informe cumple servicio.ImpresoraInforme.
type Informe struct {
	imp Imprimidor
}

var _ servicio.ImpresoraInforme = (*Informe)(nil)

// NuevoInforme arma el adaptador.
func NuevoInforme(imp Imprimidor) *Informe { return &Informe{imp: imp} }

// ImprimirInformeVentas traduce los datos y manda el informe. RF-64.
func (i *Informe) ImprimirInformeVentas(ctx context.Context, d servicio.InformeImpreso) error {
	hw := hwdom.DatosInformeVentas{
		Vista:                  d.Titulo,
		Desde:                  d.Desde,
		Hasta:                  d.Hasta,
		Impreso:                d.Impreso,
		Tickets:                d.Informe.Tickets,
		VentasCentavos:         d.Informe.VentasCentavos,
		DevolucionesCentavos:   d.Informe.DevolucionesCentavos,
		NetoCentavos:           d.Informe.NetoCentavos,
		TicketPromedioCentavos: d.Informe.TicketPromedioCentavos,
	}
	for _, f := range d.Filas {
		hw.Filas = append(hw.Filas, hwdom.FilaInformeVentas{Rotulo: f.Rotulo, Detalle: f.Detalle, MontoCentavos: f.MontoCentavos})
	}
	return i.imp.ImprimirInformeVentas(ctx, hw)
}
