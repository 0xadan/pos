// T-DIS-04 (decisión 6): GET /api/ventas trae "medios" y "factura" por venta
// y acepta total_centavos (importe exacto, AND con los demás filtros).
//
//	GET /api/ventas?desde&hasta&numero_ticket&total_centavos&limite
//	→ {"ventas":[{…, "medios":["EFECTIVO"], "factura":"SIN"}]}
//	"factura_omitida": true (solo si un VentaFacturacionPedida se cerró con omitido_receptor; si no, no va).
//	400 datos_invalidos si total_centavos no es un entero > 0.
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"pos/backend/internal/shared/db"
)

// RF-47 T-DIS-04
func TestHTTPVentas_MediosFacturaYTotal(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Galletitas", 150_000, "7790000000101")
	a.sembrarProducto("Fideos", 99_000, "7790000000102")
	a.escanear("7790000000101")
	id1, _ := a.cobrarEfectivo(150_000)
	// Revisión F4: el pedido de facturación de la primera se cerró dejando un pago sin factura a propósito.
	if err := a.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(t.Context(), `INSERT INTO outbox (evento, payload_json, estado, intentos, ultimo_error,
			proximo_intento, procesado_en, created_at) VALUES ('VentaFacturacionPedida', ?, 'PROCESADO', 1, 'omitido_receptor',
			'2026-12-11T15:00:00.000Z', '2026-12-11T15:00:01.000Z', '2026-12-11T15:00:00.000Z')`, fmt.Sprintf(`{"venta_id":%d}`, id1))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	a.escanear("7790000000102")
	a.cobrarEfectivo(99_000)

	type venta struct {
		ID      int64    `json:"id"`
		Medios  []string `json:"medios"`
		Factura string   `json:"factura"`
		Omitida *bool    `json:"factura_omitida"`
	}
	leer := func(ruta string) []venta {
		s, b := a.get(ruta)
		var r struct {
			Ventas []venta `json:"ventas"`
		}
		if err := json.Unmarshal(b, &r); s != http.StatusOK || err != nil {
			t.Fatalf("GET %s = %d %s", ruta, s, b)
		}
		return r.Ventas
	}
	todas := leer("/api/ventas")
	if len(todas) != 2 {
		t.Fatalf("ventas = %+v", todas)
	}
	for _, v := range todas {
		if !slices.Equal(v.Medios, []string{"EFECTIVO"}) || v.Factura != "SIN" {
			t.Errorf("venta %d: medios %v factura %q", v.ID, v.Medios, v.Factura)
		}
		if quiero := v.ID == id1; (v.Omitida != nil) != quiero || (quiero && !*v.Omitida) {
			t.Errorf("venta %d: factura_omitida = %v, quiero %v", v.ID, v.Omitida, quiero)
		}
	}
	if solo := leer("/api/ventas?total_centavos=150000"); len(solo) != 1 || solo[0].ID != id1 {
		t.Fatalf("total_centavos=150000 → %+v", solo)
	}
	if nada := leer("/api/ventas?total_centavos=150001"); len(nada) != 0 {
		t.Fatalf("total_centavos=150001 → %+v", nada)
	}
	for _, malo := range []string{"0", "-5", "15,5", "abc"} {
		if s, b := a.get("/api/ventas?total_centavos=" + malo); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
			t.Errorf("total_centavos=%s → %d %s", malo, s, b)
		}
	}
}
