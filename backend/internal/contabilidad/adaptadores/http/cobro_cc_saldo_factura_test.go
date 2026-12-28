package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// B-060: la factura de un cobro dice cuánto le queda: su monto menos las Notas de Crédito con CAE.
func TestHTTP_MovimientosCC_SaldoDeLaFactura(t *testing.T) {
	a := nuevaAPIDigital(t)
	cuerpo := fmt.Sprintf(`{"monto_centavos":300000,"medio":"QR","cuenta_cobro_id":%d,"clave_solicitud":"s-1"}`, a.cuenta)
	var cobro respCobroJSON
	if err := json.Unmarshal(a.post(a.pagos(), cuerpo).quiere(t, http.StatusCreated).cuerpo, &cobro); err != nil {
		t.Fatal(err)
	}
	saldo := func() int64 {
		t.Helper()
		var out struct {
			Movimientos []struct {
				Factura *struct {
					Saldo *int64 `json:"saldo_centavos"`
				} `json:"factura"`
			} `json:"movimientos"`
		}
		if err := json.Unmarshal(a.get(fmt.Sprintf("/api/clientes/%d/movimientos", a.cliente)).quiere(t, http.StatusOK).cuerpo, &out); err != nil {
			t.Fatal(err)
		}
		for _, m := range out.Movimientos {
			if m.Factura != nil {
				if m.Factura.Saldo == nil {
					t.Fatal("la factura no trae saldo_centavos")
				}
				return *m.Factura.Saldo
			}
		}
		t.Fatal("ningún movimiento trae factura")
		return 0
	}
	if s := saldo(); s != 300000 {
		t.Errorf("en trámite: saldo %d; quiero 300000", s)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := a.base.Escritor().ExecContext(t.Context(), q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	exec(`INSERT INTO comprobante_fiscal (pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at)
		SELECT ?, cuit, 2, 11, 99, '0', 5, 300000, 'PendienteCAE', 0, ?, ? FROM cuenta_cobro WHERE id = ?`,
		cobro.Pago.ID, "2026-12-11T15:00:00.000Z", "2026-12-11T15:00:00.000Z", a.cuenta)
	autorizar := func(tipo, numero int64, cae string) {
		t.Helper()
		donde := ` WHERE pago_id = ? AND tipo_cbte = ? AND estado = 'PendienteCAE' AND numero IS NULL`
		exec(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = '2026-12-11'`+donde, numero, cobro.Pago.ID, tipo)
		exec(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = ?, cae_vto = '2027-01-10'
			WHERE pago_id = ? AND tipo_cbte = ? AND numero = ?`, cae, cobro.Pago.ID, tipo, numero)
	}
	autorizar(11, 1, "71000000000001")
	nota := func(monto int64) {
		t.Helper()
		exec(`INSERT INTO comprobante_fiscal (pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
			monto_centavos, cbte_asociado_id, estado, intentos, created_at, updated_at)
			SELECT pago_id, cuit, punto_venta, 13, doc_tipo, doc_nro, condicion_iva_receptor, ?, id, 'PendienteCAE', 0, created_at, created_at
			FROM comprobante_fiscal WHERE pago_id = ? AND tipo_cbte = 11`, monto, cobro.Pago.ID)
	}
	if s := saldo(); s != 300000 {
		t.Errorf("con CAE y sin notas: saldo %d; quiero 300000", s)
	}
	nota(100050)
	autorizar(13, 1, "72000000000001")
	nota(50000) // queda pendiente: no resta
	if s := saldo(); s != 199950 {
		t.Errorf("con una nota con CAE y otra pendiente: saldo %d; quiero 199950", s)
	}
	autorizar(13, 2, "72000000000002")
	if s := saldo(); s != 149950 {
		t.Errorf("con dos notas con CAE: saldo %d; quiero 149950", s)
	}
}
