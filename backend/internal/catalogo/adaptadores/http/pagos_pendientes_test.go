// RF-43, RN-21, RNF-12 (T-PC6-03): pagos pendientes a proveedores y su aviso de vencimiento, de punta a punta
// con SQLite, reloj falso y sin internet. Solo el Dueño (RN-21).
package http_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	catalogohttp "pos/backend/internal/catalogo/adaptadores/http"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/permisos"
	"pos/backend/internal/shared/servidor"
)

// pagoCuerpo arma el cuerpo de POST /api/pagos-pendientes.
func pagoCuerpo(clave string, prov int64, concepto string, monto int64, vence string) map[string]any {
	return map[string]any{"clave_solicitud": clave, "proveedor_id": prov, "concepto": concepto, "monto_centavos": monto, "vence": vence}
}

// ponerReloj fija el reloj falso en un instante UTC.
func (a *api) ponerReloj(t time.Time) { a.reloj.Avanzar(t.Sub(a.reloj.Ahora())) }

func rutaPago(pid int64, sufijo string) string {
	return fmt.Sprintf("/api/pagos-pendientes/%d%s", pid, sufijo)
}

// RF-43: alta, idempotencia, repetido, pagar, anular y listados. No mueve caja ni toca compras.
func TestHTTP_PagosPendientes_CicloEIdempotencia_RF43(t *testing.T) {
	a := nuevaAPI(t, true) // inicio = 30/11/2026 09:00 en Buenos Aires
	sur := a.altaProveedor("Distribuidora Sur", nil)
	norte := a.altaProveedor("Distribuidora Norte", nil)
	cajaAntes := a.contar("SELECT count(*) FROM movimiento_caja")

	// Alta: $150.000 vence el 05/12 (5 días).
	cuerpo := pagoCuerpo("p-1", sur, "Factura A-0001", 15_000_000, "2026-12-05")
	p := a.pedir("POST", "/api/pagos-pendientes", cuerpo).quiere(t, http.StatusCreated).objeto(t)
	if p["estado"] != "PENDIENTE" || p["situacion"] != "AL_DIA" || num(t, p, "dias_para_vencer") != 5 || num(t, p, "monto_centavos") != 15_000_000 ||
		p["proveedor_nombre"] != "Distribuidora Sur" || p["concepto"] != "Factura A-0001" || p["vence"] != "2026-12-05" ||
		num(t, p, "usuario_id") != a.dueno || p["usuario_nombre"] == nil || p["cerrado_por_usuario_id"] != nil || p["cerrado_en"] != nil ||
		num(t, p, "proveedor_id") != sur || p["created_at"] == nil {
		t.Errorf("alta = %v", p)
	}
	pid := id(t, p)
	// La misma clave con los mismos datos: 200 con el primero.
	if rep := a.pedir("POST", "/api/pagos-pendientes", cuerpo).quiere(t, http.StatusOK).objeto(t); id(t, rep) != pid {
		t.Errorf("clave repetida = %v; quiero el primero (%d)", rep, pid)
	}
	// La misma clave con otros datos: 409.
	otro := pagoCuerpo("p-1", sur, "Factura A-0001", 15_000_100, "2026-12-05")
	a.pedir("POST", "/api/pagos-pendientes", otro).quiereMsj(t, 409, "solicitud_repetida", "Esa carga ya se hizo con otros datos. Actualizá la pantalla.")
	if a.contar("SELECT count(*) FROM pago_pendiente_proveedor") != 1 {
		t.Fatalf("la repetición creó otro pago")
	}

	// Pago repetido: mismo proveedor, monto y vence con otra clave.
	igual := pagoCuerpo("p-2", sur, "Otra factura", 15_000_000, "2026-12-05")
	a.pedir("POST", "/api/pagos-pendientes", igual).quiereMsj(t, 409, "pago_repetido", "Ya hay un pago igual anotado para el 05/12. ¿Anotarlo de nuevo?")
	igual["aceptar_repetido"] = true
	if q := a.pedir("POST", "/api/pagos-pendientes", igual).quiere(t, http.StatusCreated).objeto(t); id(t, q) == pid {
		t.Errorf("aceptar_repetido no creó otro pago")
	}
	// Otro proveedor o otro monto no es repetido.
	a.pedir("POST", "/api/pagos-pendientes", pagoCuerpo("p-3", norte, "Factura N-1", 15_000_000, "2026-12-05")).quiere(t, http.StatusCreated)
	a.pedir("POST", "/api/pagos-pendientes", pagoCuerpo("p-4", sur, "Flete", 2_000_000, "2026-12-01")).quiere(t, http.StatusCreated)

	// La clave se busca antes de validar vence: el 30/11/2025 (hoy−365) vale hoy y dos días después ya no.
	borde := pagoCuerpo("p-5", sur, "Deuda vieja", 500_000, "2025-11-30")
	b := a.pedir("POST", "/api/pagos-pendientes", borde).quiere(t, http.StatusCreated).objeto(t)
	a.reloj.Avanzar(48 * time.Hour)
	if rep := a.pedir("POST", "/api/pagos-pendientes", borde).quiere(t, http.StatusOK).objeto(t); id(t, rep) != id(t, b) {
		t.Errorf("repetir con la fecha ya fuera de rango = %v; quiero el primero", rep)
	}
	a.pedir("POST", "/api/pagos-pendientes", pagoCuerpo("p-6", sur, "Deuda vieja 2", 500_000, "2025-11-30")).
		quiereMsj(t, 400, "datos_invalidos", "La fecha de vencimiento no es válida.")
	a.ponerReloj(inicio)

	// Validaciones.
	for _, c := range []struct {
		nombre string
		cuerpo map[string]any
		msj    string
	}{
		{"sin clave", pagoCuerpo("", sur, "x", 100, "2026-12-05"), "Falta la clave de la solicitud."},
		{"sin concepto", pagoCuerpo("v-1", sur, "  ", 100, "2026-12-05"), "Escribí el concepto (hasta 120 letras)."},
		{"concepto largo", pagoCuerpo("v-2", sur, strings.Repeat("a", 121), 100, "2026-12-05"), "Escribí el concepto (hasta 120 letras)."},
		{"monto cero", pagoCuerpo("v-3", sur, "x", 0, "2026-12-05"), "El monto tiene que ser mayor que cero."},
		{"monto negativo", pagoCuerpo("v-4", sur, "x", -1, "2026-12-05"), "El monto tiene que ser mayor que cero."},
		{"monto enorme", pagoCuerpo("v-5", sur, "x", 1<<60, "2026-12-05"), "El monto es demasiado grande."},
		{"vence mal escrito", pagoCuerpo("v-6", sur, "x", 100, "05/12/2026"), "La fecha de vencimiento no es válida."},
		{"vence inexistente", pagoCuerpo("v-7", sur, "x", 100, "2026-02-30"), "La fecha de vencimiento no es válida."},
		{"vence a +366 días", pagoCuerpo("v-8", sur, "x", 100, "2027-12-01"), "La fecha de vencimiento no es válida."},
		{"vence a −366 días", pagoCuerpo("v-9", sur, "x", 100, "2025-11-29"), "La fecha de vencimiento no es válida."},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			a.pedir("POST", "/api/pagos-pendientes", c.cuerpo).quiereMsj(t, 400, "datos_invalidos", c.msj)
		})
	}
	a.pedir("POST", "/api/pagos-pendientes", `{"clave_solicitud":"x","proveedor_id":1,"concepto":"x","monto_centavos":1,"vence":"2026-12-05","otro":1}`).
		quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/pagos-pendientes", pagoCuerpo("v-10", 9999, "x", 100, "2026-12-05")).quiereError(t, 404, "no_existe")
	baja := a.altaProveedor("Se va", nil)
	if r := a.pedir("POST", fmt.Sprintf("/api/proveedores/%d/baja", baja), nil); r.codigo != http.StatusNoContent {
		t.Fatalf("baja = %d %s", r.codigo, r.cuerpo)
	}
	a.pedir("POST", "/api/pagos-pendientes", pagoCuerpo("v-11", baja, "x", 100, "2026-12-05")).quiereMsj(t, 409, "padre_inactivo", "El proveedor está dado de baja.")

	// Ver y listar: PENDIENTE por vence, id.
	if g := a.pedir("GET", rutaPago(pid, ""), nil).quiere(t, 200).objeto(t); id(t, g) != pid {
		t.Errorf("ver = %v", g)
	}
	a.pedir("GET", rutaPago(9999, ""), nil).quiereError(t, 404, "no_existe")
	a.pedir("GET", "/api/pagos-pendientes/abc", nil).quiereError(t, 400, "datos_invalidos")
	l := a.pedir("GET", "/api/pagos-pendientes", nil).quiere(t, 200).lista(t)
	venceEn := func(l []map[string]any) string {
		var vs []string
		for _, p := range l {
			vs = append(vs, fmt.Sprint(p["vence"]))
		}
		return strings.Join(vs, ",")
	}
	if got := venceEn(l); got != "2025-11-30,2026-12-01,2026-12-05,2026-12-05,2026-12-05" {
		t.Errorf("orden de los pendientes = %s", got)
	}
	if l := a.pedir("GET", fmt.Sprintf("/api/pagos-pendientes?proveedor_id=%d", norte), nil).quiere(t, 200).lista(t); len(l) != 1 || l[0]["proveedor_nombre"] != "Distribuidora Norte" {
		t.Errorf("filtro por proveedor = %v", l)
	}
	if l := a.pedir("GET", "/api/pagos-pendientes?limite=2", nil).quiere(t, 200).lista(t); len(l) != 2 {
		t.Errorf("limite=2 = %d filas", len(l))
	}
	for _, q := range []string{"estado=XX", "limite=0", "limite=501", "proveedor_id=-1"} {
		a.pedir("GET", "/api/pagos-pendientes?"+q, nil).quiereError(t, 400, "datos_invalidos")
	}
	a.pedir("GET", "/api/pagos-pendientes?estado=XX", nil).quiereMsj(t, 400, "datos_invalidos", "Elegí un estado válido.")

	// Pagar: solo cambia el estado. Es final.
	a.reloj.Avanzar(time.Minute)
	pg := a.pedir("POST", rutaPago(pid, "/pagado"), "{}").quiere(t, 200).objeto(t)
	if pg["estado"] != "PAGADO" || pg["situacion"] != nil || pg["dias_para_vencer"] != nil || num(t, pg, "cerrado_por_usuario_id") != a.dueno || pg["cerrado_en"] == nil {
		t.Errorf("pagado = %v", pg)
	}
	a.pedir("POST", rutaPago(pid, "/pagado"), nil).quiereMsj(t, 409, "pago_cerrado", "Este pago ya lo marcó Dueño hoy a las 09:01.")
	a.pedir("POST", rutaPago(pid, "/anular"), nil).quiereError(t, 409, "pago_cerrado")
	// Anular otro.
	otroID := id(t, a.pedir("GET", fmt.Sprintf("/api/pagos-pendientes?proveedor_id=%d", norte), nil).quiere(t, 200).lista(t)[0])
	if an := a.pedir("POST", rutaPago(otroID, "/anular"), nil).quiere(t, 200).objeto(t); an["estado"] != "ANULADO" || an["cerrado_en"] == nil {
		t.Errorf("anulado = %v", an)
	}
	a.pedir("POST", rutaPago(otroID, "/pagado"), nil).quiereError(t, 409, "pago_cerrado")
	a.pedir("POST", rutaPago(9999, "/pagado"), nil).quiereError(t, 404, "no_existe")
	a.pedir("POST", rutaPago(9999, "/anular"), nil).quiereError(t, 404, "no_existe")

	// Los finales se listan por cerrado_en, id descendente; ya no están entre los pendientes.
	if f := a.pedir("GET", "/api/pagos-pendientes?estado=PAGADO", nil).quiere(t, 200).lista(t); len(f) != 1 || id(t, f[0]) != pid {
		t.Errorf("pagados = %v", f)
	}
	if f := a.pedir("GET", "/api/pagos-pendientes?estado=ANULADO", nil).quiere(t, 200).lista(t); len(f) != 1 || id(t, f[0]) != otroID {
		t.Errorf("anulados = %v", f)
	}
	if n := len(a.pedir("GET", "/api/pagos-pendientes", nil).quiere(t, 200).lista(t)); n != 3 {
		t.Errorf("pendientes = %d; quiero 3", n)
	}
	// No mueve caja (el efectivo sale aparte con Y, RN-22) ni toca compras.
	if a.contar("SELECT count(*) FROM movimiento_caja") != cajaAntes || a.contar("SELECT count(*) FROM compra") != 0 {
		t.Errorf("el pago pendiente tocó caja o compras")
	}
}

// RF-43 *Acepta*: «Vence mañana» avisa. Borde de medianoche local (America/Argentina/Buenos_Aires, UTC−3):
// 02:59Z del 01/12 es todavía el 30/11 (23:59); 03:00Z ya es el 01/12.
func TestHTTP_PagoQueVenceMananaApareceEnAvisos_RF43(t *testing.T) {
	a := nuevaAPI(t, true)
	sur := a.altaProveedor("Distribuidora Sur", nil)
	alta := func(clave, concepto, vence string, monto int64) int64 {
		t.Helper()
		return id(t, a.pedir("POST", "/api/pagos-pendientes", pagoCuerpo(clave, sur, concepto, monto, vence)).quiere(t, http.StatusCreated).objeto(t))
	}
	ayer := alta("a-1", "Boleta vieja", "2026-11-29", 15_000_000)
	hoy := alta("a-2", "Factura de hoy", "2026-11-30", 15_000_000)
	manana := alta("a-3", "Factura de mañana", "2026-12-01", 15_000_000)
	pasado := alta("a-4", "Factura lejana", "2026-12-02", 15_000_000)
	pagado := alta("a-5", "Ya pagada", "2026-12-01", 7_000_000)
	a.pedir("POST", rutaPago(pagado, "/pagado"), nil).quiere(t, 200)
	anulado := alta("a-6", "Anulada", "2026-11-29", 8_000_000)
	a.pedir("POST", rutaPago(anulado, "/anular"), nil).quiere(t, 200)

	quiere := func(av []any, i int, codigo, nivel string, pago, dias int64, texto string) {
		t.Helper()
		x := av[i].(map[string]any)
		d := x["datos"].(map[string]any)
		if x["codigo"] != codigo || x["nivel"] != nivel || num(t, d, "pago_pendiente_id") != pago || num(t, d, "dias_para_vencer") != dias ||
			num(t, d, "proveedor_id") != sur || d["proveedor_nombre"] != "Distribuidora Sur" || num(t, d, "monto_centavos") != 15_000_000 ||
			!strings.HasPrefix(fmt.Sprint(x["texto"]), texto+" a Distribuidora Sur") || !strings.Contains(fmt.Sprint(x["texto"]), "150.000") {
			t.Errorf("aviso %d = %v; quiero %s %s pago %d (%d días) «%s…»", i, x, codigo, nivel, pago, dias, texto)
		}
	}
	avisos := func() []any {
		t.Helper()
		r := a.pedir("GET", "/api/pagos-pendientes/avisos", nil).quiere(t, 200).objeto(t)
		av, _ := r["avisos"].([]any)
		return av
	}

	// 30/11 23:59 en Buenos Aires: ayer venció; hoy y mañana avisan; pasado mañana, el pagado y el anulado no.
	a.ponerReloj(time.Date(2026, 12, 1, 2, 59, 0, 0, time.UTC))
	av := avisos()
	if len(av) != 3 {
		t.Fatalf("a las 23:59 avisos = %v; quiero 3", av)
	}
	quiere(av, 0, "PAGO_PROVEEDOR_VENCIDO", "grave", ayer, -1, "Venció el pago")
	quiere(av, 1, "PAGO_PROVEEDOR_POR_VENCER", "advertencia", hoy, 0, "Vence hoy el pago")
	quiere(av, 2, "PAGO_PROVEEDOR_POR_VENCER", "advertencia", manana, 1, "Vence mañana el pago")
	if s := a.pedir("GET", rutaPago(manana, ""), nil).quiere(t, 200).objeto(t); s["situacion"] != "VENCE_MANANA" || num(t, s, "dias_para_vencer") != 1 {
		t.Errorf("situación a las 23:59 = %v", s)
	}
	if s := a.pedir("GET", rutaPago(pasado, ""), nil).quiere(t, 200).objeto(t); s["situacion"] != "AL_DIA" || num(t, s, "dias_para_vencer") != 2 {
		t.Errorf("situación del lejano = %v", s)
	}

	// 03:00Z: ya es 01/12 en Buenos Aires. Vencidos primero (por vence, id), después hoy y mañana.
	a.ponerReloj(time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC))
	av = avisos()
	if len(av) != 4 {
		t.Fatalf("a las 00:00 avisos = %v; quiero 4", av)
	}
	quiere(av, 0, "PAGO_PROVEEDOR_VENCIDO", "grave", ayer, -2, "Venció el pago")
	quiere(av, 1, "PAGO_PROVEEDOR_VENCIDO", "grave", hoy, -1, "Venció el pago")
	quiere(av, 2, "PAGO_PROVEEDOR_POR_VENCER", "advertencia", manana, 0, "Vence hoy el pago")
	quiere(av, 3, "PAGO_PROVEEDOR_POR_VENCER", "advertencia", pasado, 1, "Vence mañana el pago")

	// Sin pendientes, la lista va vacía (no null).
	for _, pid := range []int64{ayer, hoy, manana, pasado} {
		a.pedir("POST", rutaPago(pid, "/pagado"), nil).quiere(t, 200)
	}
	if r := a.pedir("GET", "/api/pagos-pendientes/avisos", nil).quiere(t, 200); !strings.Contains(string(r.cuerpo), `"avisos":[]`) {
		t.Errorf("sin pendientes = %s; quiero {\"avisos\":[]}", r.cuerpo)
	}
}

// RN-21: las 9 rutas nuevas son solo del Dueño; el Cajero recibe 403 sin_permiso y el Dueño pasa.
func TestHTTP_Cajero403_AgendaProveedores(t *testing.T) {
	a := nuevaAPI(t, true)
	rutas := []struct{ metodo, ruta string }{
		{"GET", "/api/pedidos/1/comparacion"}, {"POST", "/api/pedidos/1/recibido"}, {"POST", "/api/pedidos/1/anular"},
		{"GET", "/api/pagos-pendientes"}, {"POST", "/api/pagos-pendientes"}, {"GET", "/api/pagos-pendientes/1"},
		{"POST", "/api/pagos-pendientes/1/pagado"}, {"POST", "/api/pagos-pendientes/1/anular"}, {"GET", "/api/pagos-pendientes/avisos"},
	}
	mux := servidor.NuevoMux("v-prueba", catalogohttp.Rutas(a.svc))
	for _, rol := range []string{"CAJERO", "DUENO"} {
		a.mux = conCaja(permisos.Aplicar(usuariosFijos{operador.Operador{UsuarioID: a.dueno, Rol: rol}}, mux))
		for _, c := range rutas {
			r := a.pedir(c.metodo, c.ruta, "{}")
			switch {
			case rol == "CAJERO":
				r.quiereMsj(t, http.StatusForbidden, "sin_permiso", "Esto lo puede hacer solo el Dueño.")
			case r.codigo == http.StatusForbidden || r.codigo == http.StatusNotFound && !strings.Contains(string(r.cuerpo), "no_existe"):
				t.Errorf("Dueño %s %s: %d %s", c.metodo, c.ruta, r.codigo, r.cuerpo)
			}
		}
	}
}
