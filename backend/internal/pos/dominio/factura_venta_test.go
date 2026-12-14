// T-DIS-04 (decisión 6): columnas Medio y Factura de la lista de ventas
// (modal Ventas). La factura resume el estado de los comprobantes de la venta
// (7.4: el estado fiscal vive en cada comprobante) con el peor estado.
package dominio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/pos/dominio"
)

// RN-04 T-DIS-04
func TestResumirFactura(t *testing.T) {
	casos := []struct {
		nombre string
		c      dominio.ConteoFiscalVenta
		want   dominio.EstadoFacturaVenta
	}{
		{"sin comprobantes ni pedido", dominio.ConteoFiscalVenta{}, dominio.FacturaSin},
		{"todas con CAE", dominio.ConteoFiscalVenta{ConCAE: 2}, dominio.FacturaFacturada},
		{"una pendiente", dominio.ConteoFiscalVenta{ConCAE: 1, Pendientes: 1}, dominio.FacturaEnTramite},
		{"pedido sin comprobantes todavía", dominio.ConteoFiscalVenta{PedidoAbierto: true}, dominio.FacturaEnTramite},
		{"pendiente que se reintenta", dominio.ConteoFiscalVenta{Pendientes: 1, Reintentando: 1}, dominio.FacturaReintentando},
		{"pedido que se reintenta", dominio.ConteoFiscalVenta{PedidoAbierto: true, PedidoReintentando: true}, dominio.FacturaReintentando},
		{"falló y no se reintenta solo", dominio.ConteoFiscalVenta{Pendientes: 1, Reintentando: 1, ConError: 1}, dominio.FacturaConError},
		{"pedido en error y abierto", dominio.ConteoFiscalVenta{PedidoAbierto: true, PedidoConError: true}, dominio.FacturaConError},
		{"con CAE y pendientes", dominio.ConteoFiscalVenta{ConCAE: 2, Pendientes: 1}, dominio.FacturaEnTramite},
		{"con CAE y rechazadas", dominio.ConteoFiscalVenta{ConCAE: 2, Rechazadas: 1}, dominio.FacturaRechazada},
		{"rechazada gana", dominio.ConteoFiscalVenta{ConCAE: 1, Rechazadas: 1, ConError: 1, Pendientes: 1}, dominio.FacturaRechazada},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.ResumirFactura(c.c); got != c.want {
				t.Errorf("ResumirFactura(%+v) = %q, quiero %q", c.c, got, c.want)
			}
		})
	}
}

// T-DIS-04: medios sin repetir, en el orden fijo de la caja.
func TestOrdenarMedios(t *testing.T) {
	got := dominio.OrdenarMedios([]dominio.MedioPago{"FIADO", "QR", "EFECTIVO", "QR", "OTRO", "TARJETA", "TRANSFERENCIA"})
	want := []dominio.MedioPago{"EFECTIVO", "TRANSFERENCIA", "QR", "TARJETA", "FIADO", "OTRO"}
	if !slices.Equal(got, want) {
		t.Errorf("OrdenarMedios = %v, quiero %v", got, want)
	}
	if got := dominio.OrdenarMedios(nil); got == nil || len(got) != 0 {
		t.Errorf("sin medios = %#v, quiero lista vacía", got)
	}
}
