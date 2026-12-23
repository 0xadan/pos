// API HTTP de ajustes E/D, señas y envases, apertura de cajón sin venta (G),
// consulta de ventas y devoluciones con y sin ticket (plan T-PC1-19 "Tanda 2"):
//   - POST /api/caja/ticket/ajustes
//   - POST /api/caja/ticket/senas-envases
//   - POST /api/caja/cajon/abrir
//   - GET  /api/ventas?numero_ticket=&limite=
//   - GET  /api/ventas/{id}
//   - POST /api/ventas/{id}/devoluciones
//   - POST /api/caja/senas-envases/devolucion
//
// RF-33, RF-35, RN-08, RN-21, RN-22, HU-17, CP-41 @PC-1, RNF-04, RNF-12, RNF-15.
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// RF-33, RF-35, RN-08, RN-21, HU-17, CP-41 @PC-1
func TestHTTP_AjustesDevolucionesCajon(t *testing.T) {
	t.Run("rutas exigen sesión (401) y Host/Origin propio (403)", func(t *testing.T) {
		a := nuevaAPICobro(t)
		rutasPost := []string{
			"/api/caja/ticket/ajustes",
			"/api/caja/ticket/senas-envases",
			"/api/caja/cajon/abrir",
			"/api/ventas/1/devoluciones",
			"/api/caja/senas-envases/devolucion",
		}
		for _, r := range rutasPost {
			body := `{}`
			if s, b := a.hacer("POST", r, &body, map[string]string{"Origin": "http://" + hostPropio}, false); s != http.StatusUnauthorized || a.codigoErr(b) != "sin_sesion" {
				t.Fatalf("POST %s sin sesión = %d %s; quiero 401 sin_sesion", r, s, b)
			}
			if s, _ := a.hacer("POST", r, &body, map[string]string{"Host": "evil.example", "Origin": "http://" + hostPropio}, true); s != http.StatusForbidden {
				t.Fatalf("POST %s Host ajeno = %d; quiero 403", r, s)
			}
		}
		for _, r := range []string{"/api/ventas", "/api/ventas/1"} {
			if s, b := a.hacer("GET", r, nil, nil, false); s != http.StatusUnauthorized || a.codigoErr(b) != "sin_sesion" {
				t.Fatalf("GET %s sin sesión = %d %s; quiero 401 sin_sesion", r, s, b)
			}
		}
	})

	t.Run("ajustes E/D y señas/envases en ticket (200/400/403/409)", func(t *testing.T) {
		aSinTurno := nuevaAPICobro(t, conAPISinTurno())
		if s, b := aSinTurno.post("/api/caja/ticket/ajustes", `{"tipo":"RECARGO","alcance":"TOTAL","modo":"IMPORTE","valor":10000}`); s != http.StatusConflict || aSinTurno.codigoErr(b) != "sin_turno" {
			t.Fatalf("ajuste sin turno = %d %s; quiero 409 sin_turno", s, b)
		}

		a := nuevaAPICobro(t)
		// Ticket vacío -> 409 ticket_vacio.
		if s, b := a.post("/api/caja/ticket/ajustes", `{"tipo":"RECARGO","alcance":"TOTAL","modo":"IMPORTE","valor":10000}`); s != http.StatusConflict || a.codigoErr(b) != "ticket_vacio" {
			t.Fatalf("ajuste ticket vacío = %d %s; quiero 409 ticket_vacio", s, b)
		}

		a.sembrarProducto("Queso", 300_000, "7794001000011")
		a.escanear("7794001000011")

		// SENA y ENVASE al ticket (200).
		if s, b := a.post("/api/caja/ticket/senas-envases", `{"tipo":"SENA","monto_centavos":200000,"descripcion":"Seña"}`); s != http.StatusOK || reCampoDecimal.Match(b) {
			t.Fatalf("SENA = %d %s", s, b)
		}
		sEnv, bEnv := a.post("/api/caja/ticket/senas-envases", `{"tipo":"ENVASE","monto_centavos":50000,"cantidad":2}`)
		if sEnv != http.StatusOK || !strings.Contains(string(bEnv), `"total_final_centavos":600000`) {
			t.Fatalf("ENVASE = %d %s", sEnv, bEnv)
		}
		if s, b := a.post("/api/caja/ticket/senas-envases", `{"tipo":"SENA","monto_centavos":0}`); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
			t.Fatalf("SENA monto 0 = %d %s; quiero 400 datos_invalidos", s, b)
		}

		// E (recargo) sin PIN -> 200.
		sE, bE := a.post("/api/caja/ticket/ajustes", `{"tipo":"RECARGO","alcance":"TOTAL","modo":"PORCENTAJE","valor":1000,"descripcion":"Recargo 10%"}`)
		if sE != http.StatusOK || !strings.Contains(string(bE), `"total_final_centavos":660000`) {
			t.Fatalf("E sin PIN = %d %s", sE, bE)
		}
		var vResp struct {
			Venta struct {
				Items []struct {
					ID   int64  `json:"id"`
					Tipo string `json:"tipo"`
				} `json:"items"`
			} `json:"venta"`
		}
		if err := json.Unmarshal(bE, &vResp); err != nil {
			t.Fatal(err)
		}
		itemQuesoID := vResp.Venta.Items[0].ID

		// D (descuento): sin PIN -> 409; formato malo -> 400; PIN malo -> 403; PIN bueno por ítem -> 200.
		cuerpoD := fmt.Sprintf(`{"tipo":"DESCUENTO","alcance":"ITEM","item_id":%d,"modo":"IMPORTE","valor":60000}`, itemQuesoID)
		if s, b := a.post("/api/caja/ticket/ajustes", cuerpoD); s != http.StatusConflict || a.codigoErr(b) != "pin_requerido" {
			t.Fatalf("D sin PIN = %d %s; quiero 409 pin_requerido", s, b)
		}
		cuerpoDFmt := fmt.Sprintf(`{"tipo":"DESCUENTO","alcance":"ITEM","item_id":%d,"modo":"IMPORTE","valor":60000,"pin":"12"}`, itemQuesoID)
		if s, b := a.post("/api/caja/ticket/ajustes", cuerpoDFmt); s != http.StatusBadRequest || a.codigoErr(b) != "pin_formato" {
			t.Fatalf("D PIN formato = %d %s; quiero 400 pin_formato", s, b)
		}
		cuerpoDMalo := fmt.Sprintf(`{"tipo":"DESCUENTO","alcance":"ITEM","item_id":%d,"modo":"IMPORTE","valor":60000,"pin":"9999"}`, itemQuesoID)
		if s, b := a.post("/api/caja/ticket/ajustes", cuerpoDMalo); s != http.StatusForbidden || a.codigoErr(b) != "pin_incorrecto" {
			t.Fatalf("D PIN malo = %d %s; quiero 403 pin_incorrecto", s, b)
		}
		cuerpoDOK := fmt.Sprintf(`{"tipo":"DESCUENTO","alcance":"ITEM","item_id":%d,"modo":"IMPORTE","valor":60000,"pin":"%s"}`, itemQuesoID, pinHTTPPrueba)
		sD, bD := a.post("/api/caja/ticket/ajustes", cuerpoDOK)
		if sD != http.StatusOK || !strings.Contains(string(bD), `"total_final_centavos":600000`) || reCampoDecimal.Match(bD) {
			t.Fatalf("D PIN bueno = %d %s", sD, bD)
		}
		// D que deja total <= 0 -> 400 datos_invalidos.
		if s, b := a.post("/api/caja/ticket/ajustes", `{"tipo":"DESCUENTO","alcance":"TOTAL","modo":"IMPORTE","valor":600000,"pin":"`+pinHTTPPrueba+`"}`); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
			t.Fatalf("D total 0 = %d %s; quiero 400 datos_invalidos", s, b)
		}
	})

	t.Run("abrir cajón sin venta G con y sin turno (202/400/403/409)", func(t *testing.T) {
		for _, sinTurno := range []bool{false, true} {
			var a *cobroAPI
			if sinTurno {
				a = nuevaAPICobro(t, conAPISinTurno())
			} else {
				a = nuevaAPICobro(t)
			}
			if s, b := a.post("/api/caja/cajon/abrir", `{}`); s != http.StatusConflict || a.codigoErr(b) != "pin_requerido" {
				t.Fatalf("G sin PIN = %d %s; quiero 409 pin_requerido", s, b)
			}
			if s, b := a.post("/api/caja/cajon/abrir", `{"pin":"abc"}`); s != http.StatusBadRequest || a.codigoErr(b) != "pin_formato" {
				t.Fatalf("G PIN formato = %d %s; quiero 400 pin_formato", s, b)
			}
			if s, b := a.post("/api/caja/cajon/abrir", `{"pin":"9999"}`); s != http.StatusForbidden || a.codigoErr(b) != "pin_incorrecto" {
				t.Fatalf("G PIN malo = %d %s; quiero 403 pin_incorrecto", s, b)
			}
			s, b := a.post("/api/caja/cajon/abrir", `{"pin":"`+pinHTTPPrueba+`"}`)
			if s != http.StatusAccepted || !strings.Contains(string(b), `"abierto":true`) {
				t.Fatalf("G PIN bueno (sinTurno=%v) = %d %s; quiero 202 {\"abierto\":true}", sinTurno, s, b)
			}
		}
	})

	t.Run("GET /api/ventas, GET /api/ventas/{id}, POST devoluciones CP-41/HU-17 y devolución seña/envase (200/201/400/403/404/409)", func(t *testing.T) {
		a := nuevaAPICobro(t)
		cliID := a.crearCliente("Marta", 2_000_000, 0)
		a.sembrarProducto("Queso $3.000", 300_000, "7794002000011")
		a.sembrarProducto("Jamón $7.000", 700_000, "7794002000028")

		// Venta 1: $10.000 efectivo (CP-41).
		a.escanear("7794002000011")
		a.escanear("7794002000028")
		sC1, bC1 := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"EFECTIVO","monto_centavos":1000000,"efectivo_recibido_centavos":1000000}]}`)
		if sC1 != http.StatusOK {
			t.Fatalf("cobrar venta 1 = %d %s", sC1, bC1)
		}
		var v1 struct {
			Venta struct {
				ID           int64 `json:"id"`
				NumeroTicket int64 `json:"numero_ticket"`
				Items        []struct {
					ID int64 `json:"id"`
				} `json:"items"`
			} `json:"venta"`
		}
		if err := json.Unmarshal(bC1, &v1); err != nil {
			t.Fatal(err)
		}

		// Venta 2: $3.000 fiado (HU-17).
		a.escanear("7794002000011")
		a.asignarCliente(cliID)
		sC2, bC2 := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"FIADO","monto_centavos":300000}]}`)
		if sC2 != http.StatusOK {
			t.Fatalf("cobrar venta 2 = %d %s", sC2, bC2)
		}
		var v2 struct {
			Venta struct {
				ID int64 `json:"id"`
			} `json:"venta"`
		}
		if err := json.Unmarshal(bC2, &v2); err != nil {
			t.Fatal(err)
		}

		// GET /api/ventas y filtro por numero_ticket.
		if s, b := a.get("/api/ventas?limite=10"); s != http.StatusOK || !strings.Contains(string(b), `"ventas":[`) {
			t.Fatalf("GET /api/ventas = %d %s", s, b)
		}
		if s, b := a.get(fmt.Sprintf("/api/ventas?numero_ticket=%d", v1.Venta.NumeroTicket)); s != http.StatusOK || !strings.Contains(string(b), fmt.Sprintf(`"id":%d`, v1.Venta.ID)) {
			t.Fatalf("GET /api/ventas?numero_ticket = %d %s", s, b)
		}
		if s, b := a.get("/api/ventas?limite=abc"); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
			t.Fatalf("GET /api/ventas limite inválido = %d %s; quiero 400 datos_invalidos", s, b)
		}

		// GET /api/ventas/{id}.
		if s, b := a.get("/api/ventas/99999"); s != http.StatusNotFound || a.codigoErr(b) != "no_existe" {
			t.Fatalf("GET /api/ventas/99999 = %d %s; quiero 404 no_existe", s, b)
		}
		if s, b := a.get("/api/ventas/abc"); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
			t.Fatalf("GET /api/ventas/abc = %d %s; quiero 400 datos_invalidos", s, b)
		}
		sDet, bDet := a.get(fmt.Sprintf("/api/ventas/%d", v1.Venta.ID))
		if sDet != http.StatusOK {
			t.Fatalf("GET /api/ventas/%d = %d %s", v1.Venta.ID, sDet, bDet)
		}
		var det struct {
			Venta             map[string]any   `json:"venta"`
			Pagos             []map[string]any `json:"pagos"`
			Devoluciones      []map[string]any `json:"devoluciones"`
			RemanenteCentavos int64            `json:"remanente_centavos"`
			MediosRemanentes  map[string]int64 `json:"medios_remanentes"`
			ItemsDevolvibles  []map[string]any `json:"items_devolvibles"`
		}
		if err := json.Unmarshal(bDet, &det); err != nil {
			t.Fatal(err)
		}
		if det.RemanenteCentavos != 1_000_000 || det.MediosRemanentes["EFECTIVO"] != 1_000_000 || len(det.ItemsDevolvibles) != 2 {
			t.Fatalf("detalle = %+v", det)
		}

		// POST /api/ventas/{id}/devoluciones (CP-41): sin PIN -> 409, PIN malo -> 403, motivo vacío -> 400, válido -> 201.
		rutaDev1 := fmt.Sprintf("/api/ventas/%d/devoluciones", v1.Venta.ID)
		itemID := v1.Venta.Items[0].ID
		if s, b := a.post(rutaDev1, fmt.Sprintf(`{"clave_solicitud":"k-dev1","motivo":"Vencido","total":false,"items":[{"item_id":%d,"cantidad_milesimas":1000}]}`, itemID)); s != http.StatusConflict || a.codigoErr(b) != "pin_requerido" {
			t.Fatalf("dev sin PIN = %d %s; quiero 409 pin_requerido", s, b)
		}
		if s, b := a.post(rutaDev1, fmt.Sprintf(`{"clave_solicitud":"k-dev1","motivo":"Vencido","total":false,"items":[{"item_id":%d,"cantidad_milesimas":1000}],"pin":"9999"}`, itemID)); s != http.StatusForbidden || a.codigoErr(b) != "pin_incorrecto" {
			t.Fatalf("dev PIN malo = %d %s; quiero 403 pin_incorrecto", s, b)
		}
		if s, b := a.post(rutaDev1, fmt.Sprintf(`{"clave_solicitud":"k-dev1","motivo":"","total":false,"items":[{"item_id":%d,"cantidad_milesimas":1000}],"pin":"%s"}`, itemID, pinHTTPPrueba)); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
			t.Fatalf("dev motivo vacío = %d %s; quiero 400 datos_invalidos", s, b)
		}

		sDev1, bDev1 := a.post(rutaDev1, fmt.Sprintf(`{"clave_solicitud":"k-dev1","motivo":"Producto vencido","total":false,"items":[{"item_id":%d,"cantidad_milesimas":1000}],"pin":"%s"}`, itemID, pinHTTPPrueba))
		if sDev1 != http.StatusCreated || reCampoDecimal.Match(bDev1) {
			t.Fatalf("dev CP-41 = %d %s", sDev1, bDev1)
		}
		var resDev1 struct {
			Devolucion struct {
				ID            int64  `json:"id"`
				Tipo          string `json:"tipo"`
				MontoCentavos int64  `json:"monto_centavos"`
				FechaHora     string `json:"fecha_hora"`
			} `json:"devolucion"`
			Venta struct {
				Estado string `json:"estado"`
			} `json:"venta"`
			AbrirCajon bool `json:"abrir_cajon"`
		}
		if err := json.Unmarshal(bDev1, &resDev1); err != nil {
			t.Fatal(err)
		}
		if resDev1.Devolucion.MontoCentavos != 300_000 || resDev1.Devolucion.Tipo != "VENTA" ||
			resDev1.Venta.Estado != "DevueltaParcial" || !resDev1.AbrirCajon ||
			!reUTCISO.MatchString(resDev1.Devolucion.FechaHora) {
			t.Fatalf("resDev1 = %+v", resDev1)
		}

		// POST /api/ventas/{id}/devoluciones fiado total (HU-17) -> 201 abrir_cajon=false, luego 409 transicion_invalida.
		rutaDev2 := fmt.Sprintf("/api/ventas/%d/devoluciones", v2.Venta.ID)
		sDev2, bDev2 := a.post(rutaDev2, `{"clave_solicitud":"k-dev2","motivo":"Error pedido","total":true,"items":[],"pin":"`+pinHTTPPrueba+`"}`)
		if sDev2 != http.StatusCreated {
			t.Fatalf("dev fiado = %d %s", sDev2, bDev2)
		}
		var resDev2 struct {
			Venta struct {
				Estado string `json:"estado"`
			} `json:"venta"`
			AbrirCajon bool `json:"abrir_cajon"`
		}
		_ = json.Unmarshal(bDev2, &resDev2)
		if resDev2.Venta.Estado != "Anulada" || resDev2.AbrirCajon {
			t.Fatalf("resDev2 = %+v; quiero Anulada + abrir_cajon=false", resDev2)
		}
		if s, b := a.post(rutaDev2, `{"clave_solicitud":"k-dev2b","motivo":"Otra vez","total":true,"items":[],"pin":"`+pinHTTPPrueba+`"}`); s != http.StatusConflict || a.codigoErr(b) != "transicion_invalida" {
			t.Fatalf("dev ya anulada = %d %s; quiero 409 transicion_invalida", s, b)
		}

		// POST /api/caja/senas-envases/devolucion -> 201 abrir_cajon=true; sin PIN -> 409; PIN malo -> 403; monto 0 -> 400.
		if s, b := a.post("/api/caja/senas-envases/devolucion", `{"clave_solicitud":"k-sena","tipo":"SENA","monto_centavos":200000,"motivo":"No retiró"}`); s != http.StatusConflict || a.codigoErr(b) != "pin_requerido" {
			t.Fatalf("seña sin PIN = %d %s; quiero 409 pin_requerido", s, b)
		}
		if s, b := a.post("/api/caja/senas-envases/devolucion", `{"clave_solicitud":"k-sena","tipo":"SENA","monto_centavos":200000,"motivo":"No retiró","pin":"9999"}`); s != http.StatusForbidden || a.codigoErr(b) != "pin_incorrecto" {
			t.Fatalf("seña PIN malo = %d %s; quiero 403 pin_incorrecto", s, b)
		}
		if s, b := a.post("/api/caja/senas-envases/devolucion", `{"clave_solicitud":"k-sena","tipo":"ENVASE","monto_centavos":0,"motivo":"Envase","pin":"`+pinHTTPPrueba+`"}`); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
			t.Fatalf("envase monto 0 = %d %s; quiero 400 datos_invalidos", s, b)
		}
		sSena, bSena := a.post("/api/caja/senas-envases/devolucion", `{"clave_solicitud":"k-sena","tipo":"ENVASE","monto_centavos":50000,"motivo":"Devolvió envase","pin":"`+pinHTTPPrueba+`"}`)
		if sSena != http.StatusCreated || !strings.Contains(string(bSena), `"abrir_cajon":true`) || !strings.Contains(string(bSena), `"tipo":"ENVASE"`) {
			t.Fatalf("envase devuelto = %d %s", sSena, bSena)
		}

		// ADR 0084: el mismo envío otra vez -> 200 repetida, sin cajón; sin clave -> 400.
		if s, b := a.post("/api/caja/senas-envases/devolucion", `{"clave_solicitud":"k-sena","tipo":"ENVASE","monto_centavos":50000,"motivo":"Devolvió envase","pin":"`+pinHTTPPrueba+`"}`); s != http.StatusOK || !strings.Contains(string(b), `"repetida":true`) || !strings.Contains(string(b), `"abrir_cajon":false`) {
			t.Fatalf("envase repetido = %d %s; quiero 200 repetida", s, b)
		}
		for ruta, cuerpo := range map[string]string{
			rutaDev1:                             fmt.Sprintf(`{"motivo":"x","total":false,"items":[{"item_id":%d,"cantidad_milesimas":1000}],"pin":"%s"}`, itemID, pinHTTPPrueba),
			"/api/caja/senas-envases/devolucion": `{"tipo":"ENVASE","monto_centavos":50000,"motivo":"x","pin":"` + pinHTTPPrueba + `"}`,
		} {
			if s, b := a.post(ruta, cuerpo); s != http.StatusBadRequest || !strings.Contains(string(b), "Falta la clave de la solicitud.") {
				t.Fatalf("%s sin clave = %d %s; quiero 400", ruta, s, b)
			}
		}

		// Nunca se filtran los PINs en el log HTTP.
		for _, sec := range []string{pinHTTPPrueba, "9999"} {
			if strings.Contains(a.logBuf.String(), sec) {
				t.Fatalf("PIN %q filtrado en log HTTP", sec)
			}
		}
	})
}
