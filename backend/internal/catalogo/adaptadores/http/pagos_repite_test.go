// RF-43 (T-NUE-07): pagos de la agenda que se repiten todos los meses.
package http_test

import (
	"fmt"
	"net/http"
	"testing"
)

// RF-43: pagar uno mensual anota el del mes siguiente en la misma operación; una sola vez.
func TestHTTP_PagosPendientes_SeRepite_RF43(t *testing.T) {
	a := nuevaAPI(t, true)
	sur := a.altaProveedor("Alquiler", nil)

	cuerpo := pagoCuerpo("r-1", sur, "Alquiler del local", 30_000_000, "2026-12-31")
	cuerpo["repite"] = "mensual"
	p := a.pedir("POST", "/api/pagos-pendientes", cuerpo).quiere(t, http.StatusCreated).objeto(t)
	if p["repite"] != "mensual" {
		t.Fatalf("alta = %v", p)
	}
	delete(cuerpo, "repite")
	a.pedir("POST", "/api/pagos-pendientes", cuerpo).quiereError(t, 409, "solicitud_repetida")
	cuerpo["repite"] = "semanal"
	a.pedir("POST", "/api/pagos-pendientes", cuerpo).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/pagos-pendientes", pagoCuerpo("repite:1", sur, "x", 100, "2026-12-05")).quiereError(t, 400, "datos_invalidos")

	pagado := a.pedir("POST", rutaPago(id(t, p), "/pagado"), nil).quiere(t, 200).objeto(t)
	sig, ok := pagado["siguiente"].(map[string]any)
	if !ok || sig["vence"] != "2027-01-31" {
		t.Fatalf("pagado = %v", pagado)
	}
	n := a.pedir("GET", rutaPago(id(t, sig), ""), nil).quiere(t, 200).objeto(t)
	if n["estado"] != "PENDIENTE" || n["repite"] != "mensual" || num(t, n, "monto_centavos") != 30_000_000 ||
		n["concepto"] != "Alquiler del local" || n["siguiente"] != nil {
		t.Errorf("siguiente = %v", n)
	}
	// Repetir el clic no anota otro.
	a.pedir("POST", rutaPago(id(t, p), "/pagado"), nil).quiereError(t, 409, "pago_cerrado")
	if got := a.contar("SELECT count(*) FROM pago_pendiente_proveedor"); got != 2 {
		t.Fatalf("hay %d pagos; quiero 2", got)
	}
	// El día no se corre: enero 31 → febrero 28.
	feb := a.pedir("POST", rutaPago(id(t, sig), "/pagado"), nil).quiere(t, 200).objeto(t)["siguiente"].(map[string]any)
	if feb["vence"] != "2027-02-28" {
		t.Errorf("febrero = %v", feb)
	}
	// Anular corta la repetición.
	anulado := a.pedir("POST", rutaPago(id(t, feb), "/anular"), nil).quiere(t, 200).objeto(t)
	if anulado["siguiente"] != nil || a.contar("SELECT count(*) FROM pago_pendiente_proveedor") != 3 {
		t.Errorf("anular = %v", anulado)
	}
	// Uno que no se repite no anota nada.
	solo := a.pedir("POST", "/api/pagos-pendientes", pagoCuerpo("r-2", sur, "Flete", 100, "2026-12-05")).quiere(t, 201).objeto(t)
	if r := a.pedir("POST", rutaPago(id(t, solo), "/pagado"), nil).quiere(t, 200).objeto(t); r["siguiente"] != nil || r["repite"] != nil {
		t.Errorf("pagado sin repetir = %v", r)
	}
	// Con el proveedor dado de baja tampoco.
	otro := pagoCuerpo("r-3", sur, "Luz", 100, "2026-12-10")
	otro["repite"] = "mensual"
	luz := a.pedir("POST", "/api/pagos-pendientes", otro).quiere(t, 201).objeto(t)
	if r := a.pedir("POST", fmt.Sprintf("/api/proveedores/%d/baja", sur), nil); r.codigo != http.StatusNoContent {
		t.Fatalf("baja = %d %s", r.codigo, r.cuerpo)
	}
	if r := a.pedir("POST", rutaPago(id(t, luz), "/pagado"), nil).quiere(t, 200).objeto(t); r["siguiente"] != nil {
		t.Errorf("proveedor de baja = %v", r)
	}
}
