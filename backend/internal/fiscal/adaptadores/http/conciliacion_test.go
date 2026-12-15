// RF-89 RF-48 CP-68 CP-69 @PC-5 (T-PC5-08): API de la conciliación y la exportación mensual.
//
// Contrato (importes *_centavos; solo lectura de la base local; errores {"error":{"codigo","mensaje"}}):
//
//	GET /api/fiscal/conciliacion?mes=AAAA-MM[&cuit=11 dígitos] -> 200 {"mes","cuit","aclaracion_tope","cuits":[...],
//	    "inconsistencias":[{"tipo","cuit","fecha","detalle","monto_centavos","monto_comprobante_centavos","acciones":[...],"pantalla",...ids}],
//	    "facturado_en_otro_mes":[],"notas_credito":[],"devoluciones":[],"ultima_consulta_cuentas":[]}  (listas nunca null)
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
