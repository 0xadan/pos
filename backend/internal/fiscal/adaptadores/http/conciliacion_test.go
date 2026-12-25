// RF-89 RF-48 CP-68 CP-69 @PC-5 (T-PC5-08): API de la conciliación y la exportación mensual.
//
// Contrato (importes *_centavos; solo lectura de la base local; errores {"error":{"codigo","mensaje"}}):
//
//	GET /api/fiscal/conciliacion?mes=AAAA-MM[&cuit=11 dígitos] -> 200 {"mes","cuit","aclaracion_tope","cuits":[...],
//	    "inconsistencias":[{"tipo","cuit","fecha","detalle","monto_centavos","monto_comprobante_centavos","acciones":[...],"pantalla",...ids,"venta_numero"?}],
//	    "facturado_en_otro_mes":[],"notas_credito":[],"devoluciones":[{"id","venta_id","venta_numero","cuit","fecha_hora","monto_centavos",
//	    "digital_devuelto_centavos","pago_facturado","notas_credito","nota_credito_estado":null|"con_cae"|"en_tramite"|"trabada"}],"ultima_consulta_cuentas":[]}  (listas nunca null)
//	GET /api/fiscal/exportacion/comprobantes?mes=&cuit= -> 200 text/csv ; GET /api/fiscal/exportacion/paquete?mes=[&cuit=] -> 200 application/zip
//	Errores: 400 datos_invalidos (mes o CUIT mal formados, o CSV sin CUIT), 401 sin sesión.
package http_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	fiscalhttp "pos/backend/internal/fiscal/adaptadores/http"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

func nuevaAPIConc(t *testing.T) *api {
	t.Helper()
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	c := servicio.NuevoConciliador(e.Base, e.Repo, e.Svc, e.Reloj)
	mux := servidor.NuevoMux("v-prueba", fiscalhttp.RutasConciliacion(c, slog.Default()))
	return &api{Entorno: e, h: servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificadorSesion{}, mux, nil), nil)}
}

// descarga pide un archivo (no JSON) con la sesión de la caja.
func (a *api) descarga(ruta string) (codigo int, cab http.Header, cuerpo []byte) {
	a.T.Helper()
	req := httptest.NewRequest("GET", ruta, nil)
	req.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: tokenCaja})
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, req)
	return w.Code, w.Header(), w.Body.Bytes()
}

func TestConciliacion_HTTP(t *testing.T) {
	a := nuevaAPIConc(t)
	id := a.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 120_000})
	a.Facturar(id, 1)
	a.hacer("GET", "/api/fiscal/conciliacion?mes=2026-12", "", true, nil).quiere(t, http.StatusUnauthorized)

	r := a.get("/api/fiscal/conciliacion?mes=2026-12").quiere(t, http.StatusOK)
	var out struct {
		Mes   string `json:"mes"`
		Cuits []struct {
			CUIT      string `json:"cuit"`
			Facturado int64  `json:"facturado_centavos"`
			Tope      any    `json:"tope"`
		} `json:"cuits"`
		Inconsistencias []any `json:"inconsistencias"`
		OtroMes         []any `json:"facturado_en_otro_mes"`
		NC              []any `json:"notas_credito"`
		Devoluciones    []any `json:"devoluciones"`
		Consultas       []any `json:"ultima_consulta_cuentas"`
	}
	if err := json.Unmarshal(r.cuerpo, &out); err != nil {
		t.Fatalf("JSON %s: %v", r.cuerpo, err)
	}
	if out.Mes != "2026-12" || len(out.Cuits) != 1 || out.Cuits[0].Facturado != 120_000 || out.Cuits[0].Tope == nil {
		t.Errorf("respuesta = %s", r.cuerpo)
	}
	if out.Inconsistencias == nil || out.OtroMes == nil || out.NC == nil || out.Devoluciones == nil || out.Consultas == nil {
		t.Errorf("hay una lista null: %s", r.cuerpo)
	}
	for _, malo := range []string{"", "?mes=2026-13", "?mes=2026-12&cuit=123", "?mes=hoy"} {
		a.get("/api/fiscal/conciliacion"+malo).quiere(t, http.StatusBadRequest)
	}

	code, cab, cuerpo := a.descarga("/api/fiscal/exportacion/comprobantes?mes=2026-12&cuit=" + fiscaltest.CuitA)
	if code != 200 || !strings.HasPrefix(cab.Get("Content-Type"), "text/csv") || !strings.Contains(cab.Get("Content-Disposition"), "comprobantes-"+fiscaltest.CuitA+"-2026-12.csv") {
		t.Errorf("CSV: %d %v", code, cab)
	}
	if !strings.Contains(string(cuerpo), "1200,00") {
		t.Errorf("CSV = %q", cuerpo)
	}
	a.get("/api/fiscal/exportacion/comprobantes?mes=2026-12").quiere(t, http.StatusBadRequest)
	code, cab, cuerpo = a.descarga("/api/fiscal/exportacion/paquete?mes=2026-12")
	if code != 200 || cab.Get("Content-Type") != "application/zip" || len(cuerpo) < 4 || string(cuerpo[:2]) != "PK" {
		t.Errorf("paquete: %d %v %d bytes", code, cab, len(cuerpo))
	}
}

// H16 (CIERRE-PC-5): una NC rechazada sale con "nota_credito": true y el id de la NC; la factura con CAE no la trae.
func TestConciliacion_HTTP_NCTrabada(t *testing.T) {
	a := nuevaAPIConc(t)
	f := a.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 120_000})
	a.Facturar(f, 1)
	nc := a.NuevaNC(f, 50_000)
	a.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, nc)

	r := a.get("/api/fiscal/conciliacion?mes=2026-12").quiere(t, http.StatusOK)
	var out struct {
		Inconsistencias []map[string]any `json:"inconsistencias"`
	}
	if err := json.Unmarshal(r.cuerpo, &out); err != nil {
		t.Fatalf("JSON %s: %v", r.cuerpo, err)
	}
	var de []map[string]any
	for _, i := range out.Inconsistencias {
		if i["comprobante_id"] == float64(nc) {
			de = append(de, i)
		}
	}
	if len(de) != 1 || de[0]["tipo"] != "rechazado" || de[0]["nota_credito"] != true || de[0]["monto_centavos"] != float64(50_000) ||
		de[0]["cuit"] != fiscaltest.CuitA || de[0]["pantalla"] != "contingencia" {
		t.Fatalf("inconsistencias = %s; quiero la NC %d rechazada con nota_credito", r.cuerpo, nc)
	}
	for _, i := range out.Inconsistencias {
		if _, ok := i["nota_credito"]; ok && i["comprobante_id"] != float64(nc) {
			t.Errorf("nota_credito en una inconsistencia que no es de NC: %v", i)
		}
	}
}

// HU-12 RF-89 (T-PC5-08, tanda 0): cada devolución trae "nota_credito_estado" (null sin NC; "trabada" con la NC rechazada) y
// "venta_numero" (el ticket); la inconsistencia con venta trae "venta_numero" y la de un cobro recibido no.
func TestConciliacion_HTTP_DevolucionEstadoNC(t *testing.T) {
	a := nuevaAPIConc(t)
	f := a.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 120_000})
	a.Facturar(f, 1)
	var venta, ticket int64
	if err := a.Base.Lector().QueryRowContext(t.Context(), `SELECT v.id, v.numero_ticket FROM comprobante_fiscal c JOIN venta v ON v.id = c.venta_id WHERE c.id = ?`, f).Scan(&venta, &ticket); err != nil || ticket == 0 {
		t.Fatalf("venta del comprobante: %d, %v", ticket, err)
	}
	fh := "2026-12-10T15:00:00.000Z"
	nuevaDev := func(monto int64) int64 {
		a.SQL(`INSERT INTO devolucion (venta_id, tipo, usuario_id, motivo, total, monto_centavos, fecha_hora, created_at)
			VALUES (?, 'VENTA', ?, 'Devuelve', 0, ?, ?, ?)`, venta, a.Dueno, monto, fh, fh)
		var id int64
		a.Base.Lector().QueryRowContext(t.Context(), `SELECT max(id) FROM devolucion`).Scan(&id)
		return id
	}
	sinNC := nuevaDev(10_000)
	conNC := nuevaDev(50_000)
	nc := a.NuevaNC(f, 50_000)
	a.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, nc)
	a.SQL(`INSERT INTO devolucion_nc (devolucion_id, comprobante_id, nota_credito_id, monto_centavos, created_at) VALUES (?, ?, ?, 50000, ?)`, conNC, f, nc, fh)
	a.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at, nombre_pagador)
		VALUES (?, 'mp:9', 70000, ?, 'TRANSFERENCIA_CVU', 'ARevisar', ?, 'Juan P.')`, a.CuentaCobro(fiscaltest.CuitA), fh, fh)

	r := a.get("/api/fiscal/conciliacion?mes=2026-12").quiere(t, http.StatusOK)
	var out struct {
		Inconsistencias []map[string]any `json:"inconsistencias"`
		Devoluciones    []map[string]any `json:"devoluciones"`
	}
	if err := json.Unmarshal(r.cuerpo, &out); err != nil {
		t.Fatalf("JSON %s: %v", r.cuerpo, err)
	}
	if len(out.Devoluciones) != 2 {
		t.Fatalf("devoluciones = %s; quiero 2", r.cuerpo)
	}
	for _, d := range out.Devoluciones {
		est, ok := d["nota_credito_estado"]
		if !ok {
			t.Fatalf("falta la clave nota_credito_estado: %v", d)
		}
		quiero := any(nil)
		if d["id"] == float64(conNC) {
			quiero = "trabada"
		}
		if d["id"] != float64(sinNC) && d["id"] != float64(conNC) || est != quiero || d["venta_numero"] != float64(ticket) {
			t.Errorf("devolución %v: estado %v, venta_numero %v; quiero %v y %d", d["id"], est, d["venta_numero"], quiero, ticket)
		}
	}
	vistas := 0
	for _, i := range out.Inconsistencias {
		switch {
		case i["tipo"] == "cobro_sin_factura":
			vistas++
			if _, ok := i["venta_numero"]; ok {
				t.Errorf("venta_numero en un cobro recibido: %v", i)
			}
			if i["nombre_pagador"] != "Juan P." { // ADR 0100
				t.Errorf("nombre_pagador = %v", i["nombre_pagador"])
			}
		case i["venta_id"] == float64(venta):
			vistas++
			if i["venta_numero"] != float64(ticket) {
				t.Errorf("venta_numero = %v; quiero %d: %v", i["venta_numero"], ticket, i)
			}
		}
	}
	if vistas < 2 {
		t.Errorf("inconsistencias = %s; quiero la de un cobro y alguna con venta", r.cuerpo)
	}
}

// RF-89 (T-NUE-123, ADR 0126): los cobros de cuenta anulados cuya plata entró van en su propia lista; nunca null.
func TestConciliacion_HTTP_CobrosAnulados(t *testing.T) {
	a := nuevaAPIConc(t)
	leer := func() []map[string]any {
		t.Helper()
		var out struct {
			Cobros []map[string]any `json:"cobros_anulados"`
		}
		if err := json.Unmarshal(a.get("/api/fiscal/conciliacion?mes=2026-12").quiere(t, http.StatusOK).cuerpo, &out); err != nil {
			t.Fatal(err)
		}
		return out.Cobros
	}
	pago := a.NuevoPagoCC(fiscaltest.CuitA, 50_000)
	if l := leer(); l == nil || len(l) != 0 {
		t.Fatalf("sin anulados = %v; quiero []", l)
	}
	a.SQL(`UPDATE pago SET id_externo = 'mp:1' WHERE id = ?`, pago)
	f := "2026-12-20T15:00:00.000Z"
	a.SQL(`INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		SELECT m.cliente_id, m.turno_id, m.usuario_id, 'AJUSTE', 50000, 0, ?, ? FROM pago p JOIN movimiento_cc m ON m.id = p.movimiento_cc_id WHERE p.id = ?`, f, f, pago)
	a.SQL(`INSERT INTO anulacion_cobro_cc (pago_id, movimiento_cc_id, turno_id, monto_centavos, motivo, usuario_id, autorizado_por, clave_solicitud, created_at)
		SELECT id, (SELECT max(id) FROM movimiento_cc), turno_id, 50000, 'x', ?, ?, 'k1', ? FROM pago WHERE id = ?`, a.Dueno, a.Dueno, f, pago)
	l := leer()
	if len(l) != 1 || l[0]["pago_id"] != float64(pago) || l[0]["monto_centavos"] != float64(50_000) || l[0]["cliente_nombre"] != "Juan Pérez" ||
		l[0]["cuit"] != fiscaltest.CuitA || l[0]["medio"] != "QR" || l[0]["anulado_fecha_hora"] != f || l[0]["cobro_fecha_hora"] == "" || l[0]["cuenta_nombre"] == "" {
		t.Errorf("cobros_anulados = %v", l)
	}
}
