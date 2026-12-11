// RF-10 RN-16 @PC-3 (T-PC3-04, revisión F4 ronda 1, fila 10): mutantes vivos del cobro con C.
package servicio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
)

// Con C y dos CUIT aptos, un cobro solo digital (sin parte efectivo/fiado) no pide elegir CUIT ni lo lleva en el evento.
func TestCobrarTicket_C_SoloDigital_NoPideCuit(t *testing.T) {
	e := nuevoEntornoPagosManual(t, nil)
	conCuits(e.entornoCobro, cuitPruebaA, cuitPruebaB)
	cuenta := e.cuenta("Cuenta QR", false, true, false)
	e.prepararProducto("Yerba", 250_000, "7790001000011")
	e.escanear("7790001000011", 1)
	if _, err := e.pos.AlternarFactura(conCaja(t), true); err != nil {
		t.Fatal(err)
	}
	_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioQR, MontoCentavos: 250_000, CuentaCobroID: &cuenta}}})
	if err != nil {
		t.Fatalf("CobrarTicket solo digital con C y 2 CUIT: %v", err)
	}
	if got := e.confirmada(); !got.FacturarManual || got.CuitFactura != "" {
		t.Fatalf("payload = %+v; quiero C y sin CUIT", got)
	}
}

// Con un cobro abierto (venta EsperandoPago) la marca de factura no se cambia.
func TestAlternarFactura_ConCobroAbierto(t *testing.T) {
	e := nuevoEntornoQR(t)
	conCuits(e.entornoCobro, cuitPruebaA)
	e.vender() // deja un intento QR abierto
	if _, err := e.pos.AlternarFactura(conCaja(t), true); !errors.Is(err, dominio.ErrFacturaTrasCobro) {
		t.Fatalf("err = %v; quiero ErrFacturaTrasCobro", err)
	}
}

// Con C, parte fiado y sin puerto de CUIT no se cobra (el fiado nacería facturado sin que haya con qué facturar).
func TestCobrarTicket_C_ConParteSinPuerto_Error(t *testing.T) {
	e := nuevoEntornoCobro(t)
	conCuits(e, cuitPruebaA)
	e.prepararProducto("Café", 200_000, "7795555555551")
	e.escanear("7795555555551", 1)
	if _, err := e.pos.AlternarFactura(conCaja(t), true); err != nil {
		t.Fatal(err)
	}
	e.pos.ConFacturacion(nil, "digitales")
	if _, err := e.pos.CobrarTicket(conCaja(t), e.efectivoExacto(200_000)); !errors.Is(err, dominio.ErrSinCuitFacturable) {
		t.Fatalf("err = %v; quiero ErrSinCuitFacturable", err)
	}
	if n := e.contar(`SELECT count(*) FROM venta WHERE estado = 'Confirmada'`); n != 0 {
		t.Fatalf("ventas confirmadas = %d; quiero 0", n)
	}
}
