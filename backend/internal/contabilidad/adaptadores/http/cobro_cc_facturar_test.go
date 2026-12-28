// RF-21 RN-01 RN-04 ADR 0096 (T-NUE-42): «Hacer factura por este pago» en un cobro de cuenta en efectivo.
package http_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestHTTP_CobroCC_EfectivoConFactura(t *testing.T) {
	a := nuevaAPIDigital(t) // cargo sin facturar de $8.000
	cuerpo := func(monto int, extra string) string {
		return fmt.Sprintf(`{"monto_centavos":%d,"clave_solicitud":"f-1"%s}`, monto, extra)
	}
	a.post(a.pagos(), cuerpo(500_000, `,"facturar":true`)).quiere(t, http.StatusCreated)
	if n := a.contar(`SELECT count(*) FROM imputacion_cc WHERE monto_centavos = 500000 AND facturable = 1`); n != 1 {
		t.Errorf("imputación facturable = %d; quiero 1", n)
	}
	if n := a.contar(`SELECT count(*) FROM cobro_cc_factura WHERE cuit_factura = '27123456780'`); n != 1 {
		t.Errorf("pedido de factura = %d; quiero 1", n)
	}
	if n := a.contar(`SELECT count(*) FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`); n != 1 {
		t.Errorf("eventos = %d; quiero 1", n)
	}
	if n := a.contar(`SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL AND medio = 'EFECTIVO' AND aprobado_manual = 0`); n != 1 {
		t.Errorf("pago en efectivo = %d; quiero 1", n)
	}
	// Reintento igual: el mismo cobro. Sin pedir factura con la misma clave: otros datos.
	a.post(a.pagos(), cuerpo(500_000, `,"facturar":true`)).quiere(t, http.StatusOK)
	if cod := a.post(a.pagos(), cuerpo(500_000, "")).quiere(t, http.StatusConflict).codigoError(t); cod != "clave_repetida" {
		t.Errorf("sin facturar = %s", cod)
	}
	if n := a.contar(`SELECT count(*) FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`); n != 1 {
		t.Errorf("eventos tras el reintento = %d; quiero 1", n)
	}
	if cod := a.post(a.pagos(), `{"monto_centavos":100,"clave_solicitud":"f-2","facturar":true,"cuit_factura":"20000000001"}`).
		quiere(t, http.StatusConflict).codigoError(t); cod != "cuit_factura_invalido" {
		t.Errorf("CUIT ajeno = %s", cod)
	}
	// Sin factura, el efectivo sigue como siempre.
	a.post(a.pagos(), `{"monto_centavos":100000,"clave_solicitud":"f-3"}`).quiere(t, http.StatusCreated)
	if n := a.contar(`SELECT count(*) FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`); n != 1 {
		t.Errorf("el efectivo sin pedido no factura: %d", n)
	}
}

func TestHTTP_CobroCC_EfectivoNadaParaFacturar(t *testing.T) {
	a := nuevaAPIDigital(t)
	a.post(a.pagos(), `{"monto_centavos":800000,"clave_solicitud":"n-1"}`).quiere(t, http.StatusCreated)
	if _, err := a.base.Escritor().ExecContext(t.Context(), `INSERT INTO movimiento_cc (cliente_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		SELECT cliente_id, usuario_id, 'SALDO_INICIAL', 100000, 0, fecha_hora, created_at FROM movimiento_cc LIMIT 1`); err != nil {
		t.Fatal(err)
	}
	if cod := a.post(a.pagos(), `{"monto_centavos":100000,"clave_solicitud":"n-2","facturar":true}`).quiere(t, http.StatusConflict).codigoError(t); cod != "nada_para_facturar" {
		t.Errorf("saldo inicial = %s; quiero nada_para_facturar", cod)
	}
	if n := a.contar(`SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL`); n != 1 {
		t.Errorf("pagos = %d; quiero 1 (no se cobró nada)", n)
	}
	// T-NUE-94: sin pedir factura se cobra, y la respuesta dice que no había nada para facturar.
	r := a.post(a.pagos(), `{"monto_centavos":100000,"clave_solicitud":"n-3"}`).quiere(t, http.StatusCreated)
	if !strings.Contains(string(r.cuerpo), `"sin_factura_motivo":"nada_para_facturar"`) {
		t.Errorf("cobro del saldo inicial = %s", r.cuerpo)
	}
}
