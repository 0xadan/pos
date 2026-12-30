// RF-26 RF-32 RN-21 RF-33 RF-39: permisos por cajero (descuentos, abrir el cajón, devoluciones) sin el PIN del Dueño.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func (c cajaOperador) permisos(id int64) string {
	c.t.Helper()
	s, b := c.pedir("GET", fmt.Sprintf("/api/usuarios/%d/permisos", id), nil, nil)
	if s != http.StatusOK {
		c.t.Fatalf("GET permisos = %d %s", s, b)
	}
	return string(b)
}

func (c cajaOperador) fijarPermisos(id int64, descuentos, cajon, devoluciones bool, pin string) (int, []byte) {
	c.t.Helper()
	return c.put(fmt.Sprintf("/api/usuarios/%d/permisos", id), map[string]any{
		"descuentos": descuentos, "abrir_cajon": cajon, "devoluciones": devoluciones, "pin": pin})
}

func TestPermisosDelCajero(t *testing.T) {
	c := arrancarOperador(t)
	if s, b := c.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != 201 {
		t.Fatalf("apertura = %d %s", s, b)
	}
	sembrarNormalPorAPI(t, c.clienteAPI, "Aceite N", 113_000, "7799001000011", 1, nil)
	ana := c.cajeroEnCaja()

	escanear := func(n int) {
		t.Helper()
		if s, b := c.post("/api/caja/ticket/escanear", map[string]any{"codigo": "7799001000011", "origen": "lector", "multiplicador": n}); s != 200 {
			t.Fatalf("escanear = %d %s", s, b)
		}
	}
	descuento := map[string]any{"tipo": "DESCUENTO", "alcance": "TOTAL", "modo": "PORCENTAJE", "valor": 1000}
	abrir := func() (int, []byte) { return c.post("/api/caja/cajon/abrir", map[string]any{}) }
	sena := func(clave string) (int, []byte) {
		return c.post("/api/caja/senas-envases/devolucion", map[string]any{"tipo": "ENVASE", "monto_centavos": 10_000,
			"motivo": "Trajo el envase", "clave_solicitud": clave})
	}
	pide := func(que string, s int, b []byte) {
		t.Helper()
		if s != http.StatusConflict || codigoDe(b) != "pin_requerido" {
			t.Fatalf("%s = %d %s; quiero 409 pin_requerido", que, s, b)
		}
	}

	// Por defecto, todo apagado: como hoy.
	if got := c.permisos(ana); got != `{"descuentos":false,"abrir_cajon":false,"devoluciones":false,"compras":false}`+"\n" {
		t.Fatalf("permisos iniciales = %q", got)
	}
	escanear(2)
	s, b := c.post("/api/caja/ticket/ajustes", descuento)
	pide("descuento sin permiso", s, b)
	s, b = abrir()
	pide("cajón sin permiso", s, b)
	s, b = sena("sena-0")
	pide("envase sin permiso", s, b)

	// Cambiar permisos pide el PIN del Dueño.
	s, b = c.fijarPermisos(ana, true, true, true, "")
	pide("fijar sin PIN", s, b)
	if s, b = c.fijarPermisos(ana, true, true, true, "0000"); s != 403 {
		t.Fatalf("PIN malo = %d %s", s, b)
	}
	if s, b = c.fijarPermisos(ana, true, false, false, pinBueno); s != 204 {
		t.Fatalf("fijar = %d %s", s, b)
	}
	// Cada permiso abre solo lo suyo.
	s, b = abrir()
	pide("cajón con solo descuentos", s, b)
	if s, b = c.post("/api/caja/ticket/ajustes", descuento); s != 200 {
		t.Fatalf("descuento con permiso = %d %s", s, b)
	}
	if s, b = c.fijarPermisos(ana, true, true, true, pinBueno); s != 204 {
		t.Fatalf("fijar todos = %d %s", s, b)
	}
	if s, b = abrir(); s != 202 {
		t.Fatalf("cajón con permiso = %d %s", s, b)
	}
	// Un PIN mal escrito sigue siendo un PIN mal escrito.
	if s, b = c.post("/api/caja/cajon/abrir", map[string]any{"pin": "0000"}); s != 403 {
		t.Fatalf("cajón con PIN malo = %d %s", s, b)
	}

	// Devolución: parcial con permiso; la que deja la venta anulada sigue pidiendo PIN.
	s, b = c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": 203_400, "efectivo_recibido_centavos": 203_400}}})
	var venta struct {
		Venta struct {
			ID    int64 `json:"id"`
			Items []struct {
				ID   int64  `json:"id"`
				Tipo string `json:"tipo"`
			} `json:"items"`
		} `json:"venta"`
	}
	if s != 200 || json.Unmarshal(b, &venta) != nil || len(venta.Venta.Items) == 0 {
		t.Fatalf("cobrar = %d %s", s, b)
	}
	devolver := func(clave string, total bool, pin string) (int, []byte) {
		cuerpo := map[string]any{"motivo": "No la quiso", "total": total, "clave_solicitud": clave, "pin": pin}
		if !total {
			cuerpo["items"] = []map[string]any{{"item_id": venta.Venta.Items[0].ID, "cantidad_milesimas": 1000}}
		}
		return c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", venta.Venta.ID), cuerpo)
	}
	s, b = devolver("dev-total", true, "")
	pide("total con permiso", s, b)
	if s, b = devolver("dev-parcial", false, ""); s != 201 {
		t.Fatalf("parcial con permiso = %d %s", s, b)
	}
	if s, b = devolver("dev-parcial", false, ""); s != 200 {
		t.Fatalf("repetida = %d %s", s, b)
	}
	s, b = devolver("dev-resto", false, "")
	pide("parcial que anula", s, b)
	if s, b = devolver("dev-resto", false, pinBueno); s != 201 {
		t.Fatalf("anular con PIN = %d %s", s, b)
	}
	// Seña y envase sin ticket quedan fuera del permiso: PIN siempre.
	s, b = sena("sena-1")
	pide("envase con permiso", s, b)

	// Sin PIN solo hasta la mitad de la venta, sumando lo ya devuelto: no se esquiva devolviendo de a poco.
	escanear(3)
	s, b = c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": 339_000, "efectivo_recibido_centavos": 339_000}}})
	if s != 200 || json.Unmarshal(b, &venta) != nil {
		t.Fatalf("cobrar la segunda = %d %s", s, b)
	}
	de := func(clave string, unidades int, pin string) (int, []byte) {
		return c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", venta.Venta.ID), map[string]any{"motivo": "No la quiso",
			"clave_solicitud": clave, "pin": pin, "total": false, "items": []map[string]any{{"item_id": venta.Venta.Items[0].ID, "cantidad_milesimas": unidades * 1000}}})
	}
	s, b = de("mitad-1", 2, "")
	pide("dos tercios de una vez", s, b)
	if s, b = de("mitad-1", 1, ""); s != 201 {
		t.Fatalf("un tercio = %d %s", s, b)
	}
	s, b = de("mitad-2", 1, "")
	pide("otro tercio", s, b)
	if s, b = de("mitad-2", 1, pinBueno); s != 201 {
		t.Fatalf("con PIN = %d %s", s, b)
	}

	// Sacar el permiso rige en el pedido siguiente.
	if s, b = c.fijarPermisos(ana, false, false, false, pinBueno); s != 204 {
		t.Fatalf("quitar = %d %s", s, b)
	}
	s, b = abrir()
	pide("cajón sin permiso de nuevo", s, b)

	// El Dueño no tiene permisos de cajero; un id que no es cajero activo, tampoco.
	if s, b = c.fijarPermisos(1, true, true, true, pinBueno); s != 409 || codigoDe(b) != "es_dueno" {
		t.Errorf("permisos del Dueño = %d %s", s, b)
	}
	if s, b = c.fijarPermisos(999, true, true, true, pinBueno); s != 404 {
		t.Errorf("permisos de nadie = %d %s", s, b)
	}
	if s, b = c.put(fmt.Sprintf("/api/usuarios/%d/permisos", ana), map[string]any{"descuentos": true, "pin": pinBueno}); s != 400 {
		t.Errorf("cuerpo incompleto = %d %s", s, b)
	}

	base := abrirBase(t, c.dir)
	cuantas := func(sql string) (n int) {
		if err := base.Lector().QueryRowContext(t.Context(), sql).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	porPermiso := fmt.Sprintf(`SELECT count(*) FROM log_auditoria WHERE usuario_id = %d AND autorizado_por IS NULL
		AND json_extract(detalle_json, '$.por_permiso') = 1 AND accion = `, ana)
	for accion, n := range map[string]int{"DESCUENTO_MANUAL": 1, "CAJON_ABIERTO": 1, "DEVOLUCION_REGISTRADA": 2} {
		if got := cuantas(porPermiso + "'" + accion + "'"); got != n {
			t.Errorf("%s por permiso = %d; quiero %d", accion, got, n)
		}
	}
	// La que se hizo con el PIN queda autorizada por el Dueño, sin la marca.
	if got := cuantas(`SELECT count(*) FROM log_auditoria WHERE accion = 'DEVOLUCION_REGISTRADA' AND autorizado_por IS NOT NULL
		AND json_extract(detalle_json, '$.por_permiso') IS NULL`); got != 2 {
		t.Errorf("devoluciones con PIN = %d; quiero 2", got)
	}
	if got := cuantas(`SELECT count(*) FROM log_auditoria WHERE accion = 'USUARIO_PERMISOS_CAMBIADOS' AND autorizado_por IS NOT NULL`); got != 3 {
		t.Errorf("cambios de permisos auditados = %d; quiero 3", got)
	}
}
