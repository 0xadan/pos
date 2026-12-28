// API de movimientos y cierres de caja (plan T-PC1-18, "API"), montada bajo
// servidor.ProtegerOrigen y sesion.Exigir (RNF-04, ADR 0003, ADR 0010):
// RF-50 (R, Y), RF-69 (Alt+I), HU-20 (proveedor activo), RF-20 (X, F2, Z),
// RN-22, RN-21, CP-45, ADR 0016/0019 (la caja no ve el esperado antes de
// declarar; esperado_visto). httptest, SQLite temporal, reloj falso y outbox real.
// T-PC1-18 tanda 2.
//
// Contrato que asumen estas pruebas (rutas nuevas en contabilidadhttp.Rutas):
//
//	POST /api/caja/movimientos {tipo, monto_centavos, concepto?, proveedor_id?}
//	  → 201 {id, tipo, monto_centavos, concepto, proveedor_id, proveedor_nombre, fecha_hora}
//	  sin turno 409 sin_turno; monto/concepto/tipo (GASTO o desconocido)/JSON roto 400 datos_invalidos;
//	  proveedor inexistente o de baja 400 datos_invalidos «Elegí un proveedor activo.»
//	POST /api/caja/turno/cierre-x {imprimir, hasta?} → 200 {turno_id, hasta, resumen}   (sin claves esperado*/diferencia*)
//	POST /api/caja/turno/cierre-z/previa {contado_efectivo_centavos}
//	  → 200 {resumen, esperado_efectivo_centavos, contado_efectivo_centavos, diferencia_centavos}
//	  contado faltante o fuera de rango 400 datos_invalidos (mensaje de ErrContadoInvalido)
//	POST /api/caja/turno/cierre-z {contado_efectivo_centavos, esperado_visto_centavos}
//	  → 200 {turno_id, resumen, esperado_efectivo_centavos, contado_efectivo_centavos, diferencia_centavos, cierre, tickets_en_espera}
//	  409 ticket_en_curso, 409 esperado_cambio, 409 sin_turno, 400 si falta un campo
//	GET  /api/caja/cierres?limite=10 → 200 [{turno_id, apertura, cierre, diferencia_centavos}]
//	POST /api/caja/cierres/{turno_id}/reimprimir → 202; abierto o inexistente 404 no_existe
//
//	resumen = {turno_id, apertura, hasta, operador, cantidad_ventas, fondo_fijo_centavos,
//	           ventas_por_medio: [{medio, monto_centavos}], cobros_cc_efectivo_centavos,
//	           ingresos_centavos, retiros_centavos, pagos_proveedor_centavos, gastos_centavos,
//	           devoluciones_efectivo_centavos,
//	           movimientos: [{id, tipo, monto_centavos, concepto, proveedor_id, proveedor_nombre, fecha_hora}]}
//	Fechas UTC 2006-01-02T15:04:05.000Z; importes enteros en *_centavos.
package http_test

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/falso"
	contabilidadhttp "pos/backend/internal/contabilidad/adaptadores/http"
	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const (
	msjProveedor = "Elegí un proveedor activo."
	msjContado   = "El efectivo contado tiene que ser un importe entre $0 y $100.000.000."
	msjEnCurso   = "Cobrá, cancelá o poné en espera el ticket antes de cerrar."
)

type apiCaja struct {
	*api
	reloj *reloj.Falso
	num   int64
	movs  int
}

// mover registra un movimiento con una clave de envío nueva (ADR 0019).
func (a *apiCaja) mover(cuerpo string) respuesta {
	a.t.Helper()
	a.movs++
	return a.post("/api/caja/movimientos", strings.Replace(cuerpo, "{", fmt.Sprintf(`{"clave_solicitud":"mov-%d",`, a.movs), 1))
}

func nuevaAPICaja(t *testing.T) *apiCaja {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(apertura)
	aud := auditoria.NuevoServicio(r, b, servicio.Acciones()...)
	ventas := falso.NuevoVentas()
	svc, err := servicio.Nuevo(b, sqlite.NuevoRepositorio(b), ventas, r, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	svc.ConOutbox(outbox.Nuevo(b, r, slog.New(slog.NewTextHandler(io.Discard, nil))))
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", u.ID); err != nil {
		t.Fatal(err)
	}
	mux := servidor.NuevoMux("v-prueba", contabilidadhttp.Rutas(svc, nil))
	h := servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificador{}, mux, nil), nil)
	return &apiCaja{api: &api{t: t, h: h, base: b, ventas: ventas, dueno: u.ID}, reloj: r, num: 100}
}

func (a *apiCaja) exec(q string, args ...any) int64 {
	a.t.Helper()
	r, err := a.base.Escritor().ExecContext(a.t.Context(), q, args...)
	if err != nil {
		a.t.Fatalf("%s: %v", q, err)
	}
	id, _ := r.LastInsertId()
	return id
}

func (a *apiCaja) abrir(fondo int64) int64 {
	a.t.Helper()
	r := a.post("/api/caja/turno/apertura", fmt.Sprintf(`{"fondo_fijo_centavos":%d}`, fondo)).quiere(a.t, http.StatusCreated)
	var out struct {
		Turno struct {
			ID int64 `json:"id"`
		} `json:"turno"`
	}
	if err := json.Unmarshal(r.cuerpo, &out); err != nil {
		a.t.Fatal(err)
	}
	return out.Turno.ID
}

func (a *apiCaja) proveedor(nombre string, deBaja bool) int64 {
	a.t.Helper()
	f := db.Fecha(apertura.Add(-24 * time.Hour))
	id := a.exec(`INSERT INTO proveedor (nombre, activo, created_at, updated_at) VALUES (?, 1, ?, ?)`, nombre, f, f)
	if deBaja {
		a.exec(`UPDATE proveedor SET activo = 0, deleted_at = ?, updated_at = ? WHERE id = ?`, f, f, id)
	}
	return id
}

// venta inserta una venta en el estado dado; con monto > 0 y EFECTIVO, un pago.
func (a *apiCaja) venta(turno int64, estado string, efectivo int64) int64 {
	a.t.Helper()
	a.num++
	f := db.Fecha(a.reloj.Ahora())
	v := a.exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
		total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		VALUES (?, ?, ?, 1, ?, 0, 0, 0, ?, 0, ?)`, a.num, turno, a.dueno, f, estado, f)
	var prod int64
	if err := a.base.Lector().QueryRowContext(a.t.Context(), "SELECT id FROM producto WHERE codigo_generico = '01'").Scan(&prod); err != nil {
		a.t.Fatal(err)
	}
	a.exec(`INSERT INTO item_venta (venta_id, producto_id, tipo, descripcion, cantidad_milesimas, unidades_por_pack,
		precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
		VALUES (?, ?, 'GENERICO', 'Almacén', 1000, 1, 100000, 100000, 0, 1, 0, ?)`, v, prod, f)
	if efectivo > 0 {
		a.exec(`INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at)
			VALUES (?, ?, 'EFECTIVO', ?, 0, 'APROBADO', ?)`, v, turno, efectivo, f)
	}
	return v
}

func decodificarMapa(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("JSON ilegible: %v (%s)", err, b)
	}
	return m
}

// clavesProhibidas busca, en todo el árbol, claves que revelen el esperado.
func clavesProhibidas(v any, camino string) []string {
	var out []string
	switch x := v.(type) {
	case map[string]any:
		for k, hijo := range x {
			if strings.HasPrefix(k, "esperado") || strings.HasPrefix(k, "diferencia") || strings.HasPrefix(k, "contado") {
				out = append(out, camino+"."+k)
			}
			out = append(out, clavesProhibidas(hijo, camino+"."+k)...)
		}
	case []any:
		for i, hijo := range x {
			out = append(out, clavesProhibidas(hijo, fmt.Sprintf("%s[%d]", camino, i))...)
		}
	}
	return out
}

func num(t *testing.T, m map[string]any, clave string) int64 {
	t.Helper()
	v, ok := m[clave].(float64)
	if !ok {
		t.Fatalf("falta %q numérico en %v", clave, m)
	}
	return int64(v)
}

// RF-50 RF-69 HU-20 RNF-04: movimientos por API.
func TestHTTP_Movimientos(t *testing.T) {
	a := nuevaAPICaja(t)

	// Sin turno: 409 sin_turno.
	a.mover(`{"tipo":"RETIRO","monto_centavos":5000000}`).quiereError(t, http.StatusConflict, "sin_turno", msjSinTurno)

	turno := a.abrir(2_000_000)
	sur := a.proveedor("Distribuidora Sur", false)
	baja := a.proveedor("Lácteos del Oeste", true)
	a.reloj.Avanzar(time.Hour)

	t.Run("Alt+I HU-18 201 con cuerpo", func(t *testing.T) {
		r := a.mover(`{"tipo":"INGRESO","monto_centavos":1000000,"concepto":"Cambio del banco"}`).quiere(t, http.StatusCreated)
		m := decodificarMapa(t, r.cuerpo)
		if num(t, m, "id") <= 0 || m["tipo"] != "INGRESO" || num(t, m, "monto_centavos") != 1_000_000 || m["concepto"] != "Cambio del banco" ||
			m["proveedor_id"] != nil || m["proveedor_nombre"] != nil || m["fecha_hora"] != "2026-12-02T01:30:00.000Z" {
			t.Fatalf("cuerpo = %s", r.cuerpo)
		}
	})
	t.Run("Y HU-20 con el nombre del proveedor", func(t *testing.T) {
		r := a.mover(fmt.Sprintf(`{"tipo":"PAGO_PROVEEDOR","monto_centavos":4000000,"proveedor_id":%d}`, sur)).quiere(t, http.StatusCreated)
		m := decodificarMapa(t, r.cuerpo)
		if num(t, m, "proveedor_id") != sur || m["proveedor_nombre"] != "Distribuidora Sur" || m["concepto"] != nil {
			t.Fatalf("cuerpo = %s", r.cuerpo)
		}
	})
	t.Run("R CP-15 sin concepto", func(t *testing.T) {
		a.mover(`{"tipo":"RETIRO","monto_centavos":500000}`).quiere(t, http.StatusCreated)
	})

	movAntes := a.contar("SELECT count(*) FROM movimiento_caja")
	for _, c := range []struct {
		nombre, cuerpo, mensaje string
	}{
		{"monto 0", `{"tipo":"RETIRO","monto_centavos":0}`, "El monto tiene que ser un importe entre $0,01 y $100.000.000."},
		{"monto negativo", `{"tipo":"RETIRO","monto_centavos":-1}`, "El monto tiene que ser un importe entre $0,01 y $100.000.000."},
		{"monto sobre el tope", `{"tipo":"RETIRO","monto_centavos":10000000001}`, "El monto tiene que ser un importe entre $0,01 y $100.000.000."},
		{"ingreso sin concepto", `{"tipo":"INGRESO","monto_centavos":100}`, "Escribí un concepto de hasta 80 caracteres."},
		{"concepto de 81", `{"tipo":"RETIRO","monto_centavos":100,"concepto":"` + strings.Repeat("ñ", 81) + `"}`, "Escribí un concepto de hasta 80 caracteres."},
		{"proveedor de baja", fmt.Sprintf(`{"tipo":"PAGO_PROVEEDOR","monto_centavos":100,"proveedor_id":%d}`, baja), msjProveedor},
		{"proveedor inexistente", `{"tipo":"PAGO_PROVEEDOR","monto_centavos":100,"proveedor_id":9999}`, msjProveedor},
		{"pago sin proveedor", `{"tipo":"PAGO_PROVEEDOR","monto_centavos":100}`, msjProveedor},
		{"GASTO", `{"tipo":"GASTO","monto_centavos":100,"concepto":"Limpieza"}`, ""},
		{"tipo desconocido", `{"tipo":"PROPINA","monto_centavos":100}`, ""},
		{"JSON roto", `{"tipo":`, ""},
		{"monto con decimales", `{"tipo":"RETIRO","monto_centavos":10.5}`, ""},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			r := a.mover(c.cuerpo)
			if c.mensaje != "" {
				r.quiereError(t, http.StatusBadRequest, "datos_invalidos", c.mensaje)
				return
			}
			r.quiere(t, http.StatusBadRequest)
			if m := decodificarMapa(t, r.cuerpo); m["error"] == nil {
				t.Fatalf("cuerpo sin error: %s", r.cuerpo)
			}
		})
	}
	if n := a.contar("SELECT count(*) FROM movimiento_caja"); n != movAntes {
		t.Fatalf("movimientos = %d; quiero %d (los rechazos no escriben)", n, movAntes)
	}
	if n := a.contar("SELECT count(*) FROM movimiento_caja WHERE turno_id = ?", turno); n != 3 {
		t.Fatalf("movimientos del turno = %d; quiero 3", n)
	}

	t.Run("sin sesión y con origen ajeno", func(t *testing.T) {
		cuerpo := `{"tipo":"RETIRO","monto_centavos":100}`
		r := a.hacer(pedido{metodo: "POST", ruta: "/api/caja/movimientos", cuerpo: &cuerpo, sinCookie: true,
			cabeceras: map[string]string{"Origin": "http://" + hostPropio}})
		r.quiereError(t, http.StatusUnauthorized, "sin_sesion", msjSinSesion)
		r = a.hacer(pedido{metodo: "POST", ruta: "/api/caja/movimientos", cuerpo: &cuerpo,
			cabeceras: map[string]string{"Origin": "http://evil.example"}})
		if r.codigo != http.StatusForbidden {
			t.Fatalf("origen ajeno = %d; quiero 403", r.codigo)
		}
		if n := a.contar("SELECT count(*) FROM movimiento_caja"); n != movAntes {
			t.Fatal("un pedido rechazado escribió un movimiento")
		}
	})
}

// RF-20 ADR 0016/0019 CP-45: cierres por API.
func TestHTTP_Cierres(t *testing.T) {
	a := nuevaAPICaja(t)
	// Sin turno.
	a.post("/api/caja/turno/cierre-x", `{"imprimir":false}`).quiereError(t, http.StatusConflict, "sin_turno", msjSinTurno)
	a.post("/api/caja/turno/cierre-z/previa", `{"contado_efectivo_centavos":0}`).quiereError(t, http.StatusConflict, "sin_turno", msjSinTurno)
	a.post("/api/caja/turno/cierre-z", `{"contado_efectivo_centavos":0,"esperado_visto_centavos":0}`).quiereError(t, http.StatusConflict, "sin_turno", msjSinTurno)

	turno := a.abrir(2_000_000)
	a.reloj.Avanzar(time.Minute)
	a.mover(`{"tipo":"INGRESO","monto_centavos":1000000,"concepto":"Cambio del banco"}`).quiere(t, http.StatusCreated)
	a.reloj.Avanzar(time.Minute)

	t.Run("cierre-x sin esperado ni diferencia", func(t *testing.T) {
		r := a.post("/api/caja/turno/cierre-x", `{"imprimir":true}`).quiere(t, http.StatusOK)
		m := decodificarMapa(t, r.cuerpo)
		if p := clavesProhibidas(m, ""); len(p) != 0 {
			t.Fatalf("el X revela %v: %s", p, r.cuerpo)
		}
		res, ok := m["resumen"].(map[string]any)
		if !ok || num(t, m, "turno_id") != turno || m["hasta"] != "2026-12-02T00:32:00.000Z" {
			t.Fatalf("cuerpo = %s", r.cuerpo)
		}
		if num(t, res, "fondo_fijo_centavos") != 2_000_000 || num(t, res, "ingresos_centavos") != 1_000_000 ||
			res["operador"] != "Dueño" || res["apertura"] != "2026-12-02T00:30:00.000Z" {
			t.Fatalf("resumen = %v", res)
		}
		movs, ok := res["movimientos"].([]any)
		if !ok || len(movs) != 1 || movs[0].(map[string]any)["concepto"] != "Cambio del banco" {
			t.Fatalf("movimientos = %v", res["movimientos"])
		}
		if _, ok := res["ventas_por_medio"].([]any); !ok {
			t.Fatalf("ventas_por_medio no es una lista: %v", res["ventas_por_medio"])
		}
		if n := a.contar("SELECT count(*) FROM outbox WHERE evento = 'CajaImpresionPedida' AND payload_json LIKE '%CIERRE_X%'"); n != 1 {
			t.Fatalf("eventos CIERRE_X = %d; quiero 1", n)
		}
	})
	t.Run("GET turno sigue sin esperado", func(t *testing.T) {
		r := a.get("/api/caja/turno").quiere(t, http.StatusOK)
		if p := clavesProhibidas(decodificarMapa(t, r.cuerpo), ""); len(p) != 0 {
			t.Fatalf("GET /api/caja/turno revela %v", p)
		}
	})
	t.Run("previa 200 con esperado y diferencia, sin cerrar", func(t *testing.T) {
		r := a.post("/api/caja/turno/cierre-z/previa", `{"contado_efectivo_centavos":2950000}`).quiere(t, http.StatusOK)
		m := decodificarMapa(t, r.cuerpo)
		if num(t, m, "esperado_efectivo_centavos") != 3_000_000 || num(t, m, "contado_efectivo_centavos") != 2_950_000 ||
			num(t, m, "diferencia_centavos") != -50_000 || m["resumen"] == nil {
			t.Fatalf("previa = %s", r.cuerpo)
		}
		if a.contar("SELECT count(*) FROM caja_turno WHERE estado = 'ABIERTO'") != 1 {
			t.Fatal("la previa cerró el turno")
		}
		for _, cuerpo := range []string{`{}`, `{"contado_efectivo_centavos":-1}`, `{"contado_efectivo_centavos":10000000001}`, `{"contado_efectivo_centavos":null}`} {
			a.post("/api/caja/turno/cierre-z/previa", cuerpo).quiereError(t, http.StatusBadRequest, "datos_invalidos", msjContado)
		}
	})
	t.Run("cierre-z 409 ticket_en_curso", func(t *testing.T) {
		v := a.venta(turno, "EnCurso", 0)
		// T-NUE-24: dice qué ticket traba.
		r := a.post("/api/caja/turno/cierre-z", `{"contado_efectivo_centavos":3000000,"esperado_visto_centavos":3000000}`)
		if r.codigo != http.StatusConflict || !strings.Contains(string(r.cuerpo), `"ticket_en_curso"`) ||
			!strings.Contains(string(r.cuerpo), msjEnCurso) || !strings.Contains(string(r.cuerpo), `"productos":1`) {
			t.Fatalf("ticket_en_curso = %d %s", r.codigo, r.cuerpo)
		}
		// Se pone en espera: ya no bloquea (queda para CP-45).
		a.exec("UPDATE venta SET estado = 'Pausada' WHERE id = ?", v)
	})
	t.Run("cierre-z 409 esperado_cambio", func(t *testing.T) {
		a.venta(turno, "Confirmada", 170_000)
		r := a.post("/api/caja/turno/cierre-z", `{"contado_efectivo_centavos":3170000,"esperado_visto_centavos":3000000}`)
		if r.codigo != http.StatusConflict || !strings.Contains(string(r.cuerpo), `"esperado_cambio"`) {
			t.Fatalf("cierre-z con esperado viejo = %d %s; quiero 409 esperado_cambio", r.codigo, r.cuerpo)
		}
		if !strings.Contains(string(r.cuerpo), `"cambio_centavos":170000`) {
			t.Fatalf("sin el cambio: %s", r.cuerpo)
		}
		// T-NUE-24: «Declarar» deja anotado lo contado; la vista previa común no.
		a.post("/api/caja/turno/cierre-z/previa", `{"contado_efectivo_centavos":3000000,"anotar":true}`).quiere(t, http.StatusOK)
		if a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'ARQUEO_DECLARADO'") != 1 {
			t.Fatal("tiene que quedar un solo arqueo declarado")
		}
		if a.contar("SELECT count(*) FROM caja_turno WHERE estado = 'ABIERTO'") != 1 {
			t.Fatal("cerró con el esperado viejo")
		}
	})
	t.Run("cierre-z faltan campos 400", func(t *testing.T) {
		for _, cuerpo := range []string{`{"contado_efectivo_centavos":3170000}`, `{"esperado_visto_centavos":3170000}`, `{`} {
			r := a.post("/api/caja/turno/cierre-z", cuerpo)
			if r.codigo != http.StatusBadRequest || !strings.Contains(string(r.cuerpo), `"datos_invalidos"`) {
				t.Errorf("cierre-z %s = %d %s; quiero 400 datos_invalidos", cuerpo, r.codigo, r.cuerpo)
			}
		}
	})
	t.Run("cierre-z 200 con tickets en espera (CP-45)", func(t *testing.T) {
		a.reloj.Avanzar(time.Minute)
		r := a.post("/api/caja/turno/cierre-z", `{"contado_efectivo_centavos":3150000,"esperado_visto_centavos":3170000}`).quiere(t, http.StatusOK)
		m := decodificarMapa(t, r.cuerpo)
		if num(t, m, "turno_id") != turno || num(t, m, "esperado_efectivo_centavos") != 3_170_000 ||
			num(t, m, "contado_efectivo_centavos") != 3_150_000 || num(t, m, "diferencia_centavos") != -20_000 ||
			num(t, m, "tickets_en_espera") != 1 || m["cierre"] != "2026-12-02T00:33:00.000Z" || m["resumen"] == nil {
			t.Fatalf("cierre-z = %s", r.cuerpo)
		}
		a.get("/api/caja/turno").quiereJSON(t, `{"turno":null}`)
	})
	t.Run("GET cierres y reimprimir", func(t *testing.T) {
		r := a.get("/api/caja/cierres?limite=10").quiere(t, http.StatusOK)
		var l []map[string]any
		if err := json.Unmarshal(r.cuerpo, &l); err != nil {
			t.Fatalf("cierres no es una lista: %v (%s)", err, r.cuerpo)
		}
		if len(l) != 1 || num(t, l[0], "turno_id") != turno || l[0]["apertura"] != "2026-12-02T00:30:00.000Z" ||
			l[0]["cierre"] != "2026-12-02T00:33:00.000Z" || num(t, l[0], "diferencia_centavos") != -20_000 {
			t.Fatalf("cierres = %s", r.cuerpo)
		}
		// T-NUE-18: quién abrió y cerró, lo que quedó en el cajón y lo vendido.
		if l[0]["abierto_por"] != "Dueño" || l[0]["cerrado_por"] != "Dueño" || num(t, l[0], "contado_efectivo_centavos") != 3_150_000 ||
			num(t, l[0], "vendido_centavos") != 170_000 || num(t, l[0], "cantidad_ventas") != 1 {
			t.Fatalf("cierres = %s", r.cuerpo)
		}
		// RN-21, ADR 0141: lo que se muestra al abrir el próximo turno.
		a.get("/api/caja/ultimo-cierre").quiereJSON(t, `{"ultimo":{"cierre":"2026-12-02T00:33:00.000Z","cerrado_por":"Dueño","contado_efectivo_centavos":3150000,"diferencia_centavos":-20000}}`)
		// Sin turno abierto, reimprime.
		r = a.post(fmt.Sprintf("/api/caja/cierres/%d/reimprimir", turno), `{}`)
		if r.codigo != http.StatusAccepted {
			t.Fatalf("reimprimir = %d %s; quiero 202", r.codigo, r.cuerpo)
		}
		if n := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'CIERRE_REIMPRESO'"); n != 1 {
			t.Fatalf("CIERRE_REIMPRESO = %d; quiero 1", n)
		}
		a.post("/api/caja/cierres/9999/reimprimir", `{}`).quiereError(t, http.StatusNotFound, "no_existe", "Ese cierre no existe.")
		abierto := a.abrir(2_000_000)
		a.post(fmt.Sprintf("/api/caja/cierres/%d/reimprimir", abierto), `{}`).quiereError(t, http.StatusNotFound, "no_existe", "Ese cierre no existe.")
		r = a.post("/api/caja/cierres/abc/reimprimir", `{}`)
		if r.codigo != http.StatusBadRequest && r.codigo != http.StatusNotFound {
			t.Fatalf("reimprimir id inválido = %d; quiero 400 o 404", r.codigo)
		}
	})
}

// RNF-04: las rutas nuevas exigen sesión (401) y Origin propio en POST (403).
func TestHTTP_Caja_SinSesionYOrigenAjeno(t *testing.T) {
	a := nuevaAPICaja(t)
	rutas := []struct{ metodo, ruta string }{
		{"POST", "/api/caja/movimientos"},
		{"POST", "/api/caja/turno/cierre-x"},
		{"POST", "/api/caja/turno/cierre-z/previa"},
		{"POST", "/api/caja/turno/cierre-z"},
		{"GET", "/api/caja/cierres"},
		{"GET", "/api/caja/ultimo-cierre"},
		{"POST", "/api/caja/cierres/1/reimprimir"},
	}
	for _, r := range rutas {
		t.Run(r.metodo+" "+r.ruta, func(t *testing.T) {
			cuerpo := `{}`
			res := a.hacer(pedido{metodo: r.metodo, ruta: r.ruta, cuerpo: &cuerpo, sinCookie: true,
				cabeceras: map[string]string{"Origin": "http://" + hostPropio}})
			res.quiereError(t, http.StatusUnauthorized, "sin_sesion", msjSinSesion)
			if r.metodo == "POST" {
				res = a.hacer(pedido{metodo: r.metodo, ruta: r.ruta, cuerpo: &cuerpo,
					cabeceras: map[string]string{"Origin": "http://evil.example"}})
				if res.codigo != http.StatusForbidden {
					t.Fatalf("origen ajeno = %d; quiero 403", res.codigo)
				}
			}
		})
	}
}

// RF-20, RN-21 (T-NUE-21): «Efectivo en el cajón ahora» sale solo con el PIN del Dueño y queda auditado.
func TestHTTP_EfectivoEnCajon(t *testing.T) {
	a := nuevaAPICaja(t)
	const ruta = "/api/caja/turno/efectivo-en-cajon"
	a.abrir(2_000_000)
	r := a.post(ruta, `{}`)
	if r.codigo == http.StatusOK || !strings.Contains(string(r.cuerpo), `"pin_requerido"`) {
		t.Fatalf("sin PIN = %d %s", r.codigo, r.cuerpo)
	}
	if n := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'EFECTIVO_ESPERADO_VISTO'"); n != 0 {
		t.Fatalf("auditorías = %d", n)
	}
}
