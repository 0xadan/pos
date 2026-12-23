// T-PC6-22 (ADR 0086): datos extra del consultor de precios (RF-30, RF-19, RF-93, RF-84) y alta rápida con
// IVA del costo y grupo de precio (RF-92, RF-93, CP-02).
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func (a *api) fila(consulta string, args ...any) int64 {
	a.t.Helper()
	var n int64
	if err := a.base.Lector().QueryRowContext(a.t.Context(), consulta, args...).Scan(&n); err != nil {
		a.t.Fatal(err)
	}
	return n
}

func TestConsultorExtra_StockYGrupo_RF30(t *testing.T) {
	a := nuevaAPI(t, false)
	a.cat.ConStockGlobal(func() bool { return true })
	a.sembrarProducto("Coca-Cola 2,25 L", 310_000, "7790895000997")
	extra := func() map[string]any {
		var m map[string]any
		r := a.get("/api/caja/consultor/7790895000997/extra?origen=lector").quiere(t, http.StatusOK)
		if err := json.Unmarshal([]byte(r.cuerpo), &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	if m := extra(); len(m) != 4 || m["stock"] != nil || m["stock_milesimas"] != nil || m["grupo"] != nil || m["oferta"] != nil {
		t.Errorf("sin datos = %v", m)
	}
	if _, err := a.base.Escritor().ExecContext(t.Context(), `INSERT INTO grupo_precio (nombre, costo_real, precio_venta_centavos, created_at, updated_at)
		VALUES ('Coca-Cola 2,25 L', 0, 310000, '2026-12-01T00:00:00.000Z', '2026-12-01T00:00:00.000Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE producto SET grupo_precio_id = 1, controla_stock = 1 WHERE nombre LIKE 'Coca%'"); err != nil {
		t.Fatal(err)
	}
	if m := extra(); m["stock"] != "0" || m["stock_milesimas"] != float64(0) || m["grupo"] != "Coca-Cola 2,25 L" {
		t.Errorf("con datos = %v", m)
	}
	if cod := a.get("/api/caja/consultor/7799999000071/extra?origen=lector").quiere(t, http.StatusNotFound).codigoError(t); cod != "codigo_inexistente" {
		t.Errorf("inexistente = %s", cod)
	}
}

func TestProductoRapido_IVAyGrupo_RF92_RF93(t *testing.T) {
	a := nuevaAPI(t, true)
	cat := a.categoriaGeneral()
	cuerpo := func(cod string, extra string) string {
		return fmt.Sprintf(`{"codigo":%q,"nombre":"Alfajor %s","precio_venta_centavos":150000,"categoria_id":%d%s}`, cod, cod, cat, extra)
	}
	const ruta = "/api/caja/ticket/producto-rapido"

	// IVA: se guarda el costo final y el desglose.
	a.post(ruta, cuerpo("7799999000011", `,"costo_centavos":100000,"iva_pb":2100`)).quiere(t, http.StatusCreated)
	if n := a.fila("SELECT costo_centavos * 1000000 + costo_neto_centavos FROM producto WHERE nombre LIKE '%000011'"); n != 121_000*1_000_000+100_000 {
		t.Errorf("costo con IVA = %d", n)
	}
	a.post(ruta, cuerpo("7799999000028", `,"costo_centavos":100000,"iva_pb":500`)).quiere(t, http.StatusBadRequest)
	a.post(ruta, cuerpo("7799999000028", `,"iva_pb":2100`)).quiere(t, http.StatusBadRequest)

	// Grupo con otro precio: pide confirmación y no crea nada; confirmado, toma el del grupo.
	if _, err := a.base.Escritor().ExecContext(t.Context(), `INSERT INTO grupo_precio (nombre, costo_centavos, costo_real, precio_venta_centavos, created_at, updated_at)
		VALUES ('Alfajores', 90000, 1, 200000, '2026-12-01T00:00:00.000Z', '2026-12-01T00:00:00.000Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE producto SET grupo_precio_id = 1 WHERE nombre LIKE '%000011'"); err != nil {
		t.Fatal(err)
	}
	antes := a.fila("SELECT count(*) FROM producto")
	if cod := a.post(ruta, cuerpo("7799999000035", `,"grupo_precio_id":1`)).quiere(t, http.StatusConflict).codigoError(t); cod != "precio_distinto" {
		t.Errorf("sin confirmar = %s", cod)
	}
	if n := a.fila("SELECT count(*) FROM producto"); n != antes {
		t.Fatalf("quedó un producto a medias: %d", n)
	}
	a.post(ruta, cuerpo("7799999000035", `,"grupo_precio_id":1,"confirmar_diferencia":true`)).quiere(t, http.StatusCreated)
	if n := a.fila("SELECT precio_venta_centavos + costo_centavos FROM producto WHERE nombre LIKE '%000035' AND grupo_precio_id = 1"); n != 290_000 {
		t.Errorf("precio + costo del grupo = %d", n)
	}
	if n := a.fila("SELECT precio_unitario_centavos FROM item_venta ORDER BY id DESC LIMIT 1"); n != 200_000 {
		t.Errorf("precio en el ticket = %d", n)
	}
	a.post(ruta, cuerpo("7799999000042", `,"grupo_precio_id":99`)).quiere(t, http.StatusNotFound)
}
