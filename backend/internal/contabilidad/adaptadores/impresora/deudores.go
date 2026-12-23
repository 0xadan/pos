// Package impresora adapta la impresión a pedido de hardware al puerto servicio.ImpresoraDeudores (T-NUE-47).
// contabilidad no importa hardware: la traducción vive acá.
package impresora

import (
	"context"

	"pos/backend/internal/contabilidad/servicio"
	hwdom "pos/backend/internal/hardware/dominio"
)

// ImprimidorDeudores es lo que usa el adaptador de hardware/servicio (*servicio.ImpresoraEtiquetas).
type ImprimidorDeudores interface {
	ImprimirDeudores(ctx context.Context, d hwdom.DatosDeudores) error
}

// Deudores cumple servicio.ImpresoraDeudores.
type Deudores struct{ imp ImprimidorDeudores }

var _ servicio.ImpresoraDeudores = (*Deudores)(nil)

// NuevaDeudores arma el adaptador.
func NuevaDeudores(imp ImprimidorDeudores) *Deudores { return &Deudores{imp: imp} }

// ImprimirDeudores traduce la lista y la manda.
func (a *Deudores) ImprimirDeudores(ctx context.Context, l servicio.ListaDeudores) error {
	d := hwdom.DatosDeudores{Titulo: l.Titulo, Impreso: l.Impreso}
	for _, x := range l.Deudores {
		c := x.Cliente
		d.Filas = append(d.Filas, hwdom.FilaDeudor{Nombre: c.Nombre, Debe: c.SaldoCentavos,
			Hasta30: c.Antiguedad.Tramo0a30Centavos, De31a60: c.Antiguedad.Tramo31a60Centavos, Mas60: c.Antiguedad.TramoMas60Centavos,
			Vencido: c.Antiguedad.VencidoCentavos, PasoLimite: c.LimiteCentavos > 0 && c.SaldoCentavos > c.LimiteCentavos})
	}
	return a.imp.ImprimirDeudores(ctx, d)
}
