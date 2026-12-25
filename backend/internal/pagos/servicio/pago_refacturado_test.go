package servicio_test

import (
	"testing"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
)

// RN-23 RF-38 (ADR 0124): un pago con su factura anulada y otra rehecha sale una sola vez, con la vigente.
func TestPagosAnotadosPosibles_PagoRefacturado(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.sinClavesAjenas()
	ahora := e.reloj.Ahora()
	e.pagoAnotado(1, "TARJETA", e.manualID, 100_000, 1, nil, ahora)
	f := db.Fecha(ahora)
	factura := func() {
		e.sql(`INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
			monto_centavos, estado, intentos, created_at, updated_at) VALUES (1, 1, '20111111112', 3, 11, 99, '0', 5, 100000, 'PendienteCAE', 0, ?, ?)`, f, f)
	}
	estados := func() (out []string) {
		l, err := e.repo.PagosAnotadosPosibles(e.ctx, e.base.Lector(), dominio.BusquedaDe(
			dominio.CobroRecibido{Monto: 100_000, FechaPago: ahora}, ahora, dominio.ConfigCobrosRecibidosPorDefecto()))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range l {
			out = append(out, p.Factura.Estado)
		}
		return out
	}
	factura()
	e.sql(`DROP TRIGGER comprobante_fiscal_nc_asociado`)
	e.sql(`DROP TRIGGER comprobante_fiscal_transicion`)
	e.sql(`PRAGMA ignore_check_constraints = ON`)
	e.sql(`UPDATE comprobante_fiscal SET estado = 'AnuladaConNC'`)
	if got := estados(); len(got) != 1 || got[0] != "AnuladaConNC" {
		t.Fatalf("anulada = %v", got)
	}
	factura()
	if got := estados(); len(got) != 1 || got[0] != "PendienteCAE" {
		t.Fatalf("rehecha = %v; quiero una sola fila con la vigente", got)
	}
}
