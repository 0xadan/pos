// RN-09 RN-11 RN-04 CP-08 @PC-3 HU-08 (T-PC3-05, tanda 1): la política aplica el receptor de la venta y el tope congelado.
package dominio_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/dominio"
)

func ptr[T any](v T) *T { return &v }

const topeDiezMillones = 1_000_000_000

var dniCliente = dominio.Receptor{DocTipo: 96, DocNro: "30111222", CondicionIVA: 5}

func TestPolitica_ReceptorAplicado(t *testing.T) {
	v := dominio.VentaAFacturar{VentaID: 7, FacturarManual: true, CuitFactura: cuitA, Receptor: &dniCliente,
		TopeCentavos: ptr(int64(topeDiezMillones)),
		Pagos: []dominio.PagoAFacturar{pago(1, "QR", 1_000_000_000, cuitA), pago(2, "EFECTIVO", 500_000, ""),
			pago(3, "FIADO", 100_000, "")}}
	exigir(t, politica(t).Decidir(v), []dominio.ComprobanteAPedir{
		{VentaID: 7, PagoID: 1, CUIT: cuitA, MontoCentavos: 1_000_000_000, Receptor: dniCliente},
		{VentaID: 7, CUIT: cuitA, MontoCentavos: 600_000, Receptor: dniCliente},
	})
}

func TestPolitica_SinReceptorSobreTope_NoCrea(t *testing.T) {
	var buf bytes.Buffer
	p := dominio.PoliticaDigitales{Log: slog.New(slog.NewTextHandler(&buf, nil))}
	v := dominio.VentaAFacturar{VentaID: 7, TopeCentavos: ptr(int64(topeDiezMillones)),
		Pagos: []dominio.PagoAFacturar{pago(1, "TRANSFERENCIA", 1_000_000_000, cuitA), pago(2, "QR", 1_300_000, cuitB)}}
	// El comprobante sobre el tope no se crea; el otro (mixto) sí, como consumidor final.
	exigir(t, p.Decidir(v), []dominio.ComprobanteAPedir{
		{VentaID: 7, PagoID: 2, CUIT: cuitB, MontoCentavos: 1_300_000, Receptor: consumidorFinal}})
	log := buf.String()
	if !strings.Contains(log, "level=WARN") || !strings.Contains(log, "venta_id=7") || !strings.Contains(log, "pago_id=1") {
		t.Fatalf("falta el Warn con venta_id y pago_id: %q", log)
	}
	if strings.Contains(log, "pago_id=2") {
		t.Fatalf("el Warn nombra un comprobante que sí se creó: %q", log)
	}
}

func TestPolitica_SinReceptorSobreTope_SinLoggerNoPanica(t *testing.T) {
	p := dominio.PoliticaDigitales{}
	v := dominio.VentaAFacturar{VentaID: 7, TopeCentavos: ptr(int64(topeDiezMillones)),
		Pagos: []dominio.PagoAFacturar{pago(1, "QR", 1_000_000_000, cuitA)}}
	exigir(t, p.Decidir(v), nil)
}

func TestPolitica_BajoElTope_SinReceptor_Anonimo(t *testing.T) {
	v := dominio.VentaAFacturar{VentaID: 7, TopeCentavos: ptr(int64(topeDiezMillones)),
		Pagos: []dominio.PagoAFacturar{pago(1, "QR", 999_999_999, cuitA)}}
	exigir(t, politica(t).Decidir(v), []dominio.ComprobanteAPedir{
		{VentaID: 7, PagoID: 1, CUIT: cuitA, MontoCentavos: 999_999_999, Receptor: consumidorFinal}})
}

func TestPolitica_EventoViejo99(t *testing.T) {
	// Sin tope en el evento (anterior a T-PC3-05): 99/"0"/5 aunque el monto supere el tope y aunque haya receptor.
	v := dominio.VentaAFacturar{VentaID: 7, Receptor: &dniCliente,
		Pagos: []dominio.PagoAFacturar{pago(1, "QR", 2_000_000_000, cuitA)}}
	exigir(t, politica(t).Decidir(v), []dominio.ComprobanteAPedir{
		{VentaID: 7, PagoID: 1, CUIT: cuitA, MontoCentavos: 2_000_000_000, Receptor: consumidorFinal}})
}

func TestPolitica_TopeCero_ConReceptor(t *testing.T) {
	v := dominio.VentaAFacturar{VentaID: 7, TopeCentavos: ptr(int64(0)), Receptor: &dniCliente,
		Pagos: []dominio.PagoAFacturar{pago(1, "QR", 2_000_000_000, cuitA)}}
	exigir(t, politica(t).Decidir(v), []dominio.ComprobanteAPedir{
		{VentaID: 7, PagoID: 1, CUIT: cuitA, MontoCentavos: 2_000_000_000, Receptor: dniCliente}})
	// Tope 0 sin receptor: nunca exige, sale anónimo.
	v.Receptor = nil
	exigir(t, politica(t).Decidir(v), []dominio.ComprobanteAPedir{
		{VentaID: 7, PagoID: 1, CUIT: cuitA, MontoCentavos: 2_000_000_000, Receptor: consumidorFinal}})
}
