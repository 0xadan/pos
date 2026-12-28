// RF-43 RN-21 (T-NUE-08): volver a pendiente un pago marcado pagado por error.
package http_test

import (
	"fmt"
	"testing"
)

// RF-43 RN-21: el pagado no se toca; nace un pendiente que lo reemplaza, queda auditado y el del mes
// siguiente no se duplica al volver a pagar.
func TestHTTP_PagosPendientes_Reabrir_RF43_RN21(t *testing.T) {
	a := nuevaAPI(t, true)
	sur := a.altaProveedor("Contador", nil)
	cuerpo := pagoCuerpo("r-1", sur, "Honorarios", 8_000_000, "2026-12-05")
	cuerpo["repite"] = "mensual"
	p := a.pedir("POST", "/api/pagos-pendientes", cuerpo).quiere(t, 201).objeto(t)
	pid := id(t, p)

	a.pedir("POST", rutaPago(pid, "/reabrir"), nil).quiereError(t, 409, "pago_no_pagado")
	sig := a.pedir("POST", rutaPago(pid, "/pagado"), nil).quiere(t, 200).objeto(t)["siguiente"].(map[string]any)

	n := a.pedir("POST", rutaPago(pid, "/reabrir"), nil).quiere(t, 200).objeto(t)
	nid := id(t, n)
	if nid == pid || n["estado"] != "PENDIENTE" || num(t, n, "reabre_pago_id") != pid || n["vence"] != "2026-12-05" ||
		num(t, n, "monto_centavos") != 8_000_000 || n["repite"] != "mensual" {
		t.Fatalf("reabierto = %v", n)
	}
	viejo := a.pedir("GET", rutaPago(pid, ""), nil).quiere(t, 200).objeto(t)
	if viejo["estado"] != "PAGADO" || num(t, viejo, "reabierto_como_id") != nid {
		t.Errorf("el original = %v", viejo)
	}
	if l := a.pedir("GET", "/api/pagos-pendientes?estado=PAGADO", nil).quiere(t, 200).lista(t); len(l) != 0 {
		t.Errorf("pagados = %v", l)
	}
	if l := a.pedir("GET", "/api/pagos-pendientes", nil).quiere(t, 200).lista(t); len(l) != 2 {
		t.Errorf("pendientes = %v", l)
	}
	a.pedir("POST", rutaPago(pid, "/reabrir"), nil).quiereError(t, 409, "pago_ya_reabierto")
	a.pedir("POST", rutaPago(pid, "/pagado"), nil).quiereError(t, 409, "pago_cerrado")
	if got := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PAGO_PENDIENTE_REABIERTO'"); got != 1 {
		t.Errorf("auditoría = %d", got)
	}

	// Volver a pagarlo (dos vueltas) no anota otro mes siguiente.
	for range 2 {
		r := a.pedir("POST", rutaPago(nid, "/pagado"), nil).quiere(t, 200).objeto(t)
		if r["siguiente"] != nil {
			t.Fatalf("duplicó el siguiente: %v", r)
		}
		nid = id(t, a.pedir("POST", rutaPago(nid, "/reabrir"), nil).quiere(t, 200).objeto(t))
	}
	if got := a.contar("SELECT count(*) FROM pago_pendiente_proveedor WHERE origen_id IS NOT NULL"); got != 1 {
		t.Errorf("siguientes = %d", got)
	}
	// El del mes siguiente sigue pendiente y al pagarlo anota el suyo.
	r := a.pedir("POST", rutaPago(id(t, sig), "/pagado"), nil).quiere(t, 200).objeto(t)
	if s, ok := r["siguiente"].(map[string]any); !ok || s["vence"] != "2027-02-05" {
		t.Errorf("siguiente del siguiente = %v", r)
	}
	a.pedir("POST", rutaPago(9999, "/reabrir"), nil).quiereError(t, 404, "no_existe")
	// Lo anulado no se reabre.
	a.pedir("POST", rutaPago(nid, "/anular"), nil).quiere(t, 200)
	a.pedir("POST", rutaPago(nid, "/reabrir"), nil).quiereError(t, 409, "pago_no_pagado")
}

// RF-43 RF-65: la compra ligada vuelve a «Se debe» al reabrir su pago y a «Pagada» al pagarlo de nuevo.
func TestHTTP_PagosPendientes_ReabrirDeCompra_RF43(t *testing.T) {
	a := nuevaAPI(t, true)
	prov := a.altaProveedor("Lácteos", nil)
	prod := a.altaProducto("Queso", nil, 50_000)
	compra := a.compraConPago("c-1", prov, "0001-1", map[string]any{"estado": "PENDIENTE", "vence": "2026-12-10"},
		lineaUnidad(prod, 1000, 50_000)).quiere(t, 201).objeto(t)
	estado := func() any {
		c := a.pedir("GET", fmt.Sprintf("/api/compras/%d", id(t, compra)), nil).quiere(t, 200).objeto(t)
		pago, _ := c["pago"].(map[string]any)
		return pago["estado"]
	}
	l := a.pedir("GET", "/api/pagos-pendientes", nil).quiere(t, 200).lista(t)
	pid := id(t, l[0])
	a.pedir("POST", rutaPago(pid, "/pagado"), nil).quiere(t, 200)
	if estado() != "PAGADA" {
		t.Fatalf("estado = %v", estado())
	}
	n := a.pedir("POST", rutaPago(pid, "/reabrir"), nil).quiere(t, 200).objeto(t)
	if estado() != "PENDIENTE" || num(t, n, "compra_id") != id(t, compra) {
		t.Fatalf("estado = %v, %v", estado(), n)
	}
	a.pedir("POST", rutaPago(id(t, n), "/pagado"), nil).quiere(t, 200)
	if estado() != "PAGADA" {
		t.Errorf("estado = %v", estado())
	}
	// Con la compra anulada no se reabre.
	a.pedir("POST", fmt.Sprintf("/api/compras/%d/anular", id(t, compra)), nil).quiere(t, 200)
	a.pedir("POST", rutaPago(id(t, n), "/reabrir"), nil).quiereError(t, 409, "compra_anulada")
}
