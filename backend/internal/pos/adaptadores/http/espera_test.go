// API HTTP de tickets en espera (plan T-PC1-14): GET /api/caja/espera,
// POST /api/caja/ticket/espera y POST /api/caja/espera/{id}/retomar bajo
// servidor.ProtegerOrigen y sesion.Exigir (RNF-04, ADR 0010).
// RF-02, RF-20, RF-68, RN-21, RNF-09, RNF-12 (enteros *_centavos/*_milesimas),
// RNF-15 (fechas UTC 2006-01-02T15:04:05.000Z), 7.4.
//
// Contrato que asumen estas pruebas (backend/internal/pos/adaptadores/http):
//
//   - GET  /api/caja/espera                → 200 {"tickets": [VentaJSON, ...], "cantidad": int}
//     ("tickets" nunca null; 409 sin_turno sin turno abierto)
//   - POST /api/caja/ticket/espera         → 200 {"venta": null, "pausada": VentaJSON, "en_espera": int}
//     (cuerpo vacío; 409 sin_turno | ticket_vacio)
//   - POST /api/caja/espera/{id}/retomar   → 200 {"venta": VentaJSON, "auto_pausada": VentaJSON | null, "en_espera": int}
//     (cuerpo vacío; 400 datos_invalidos, 404 no_existe, 409 sin_turno | transicion_invalida)
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
)

type ventaEsperaJSON struct {
	ID                 int64  `json:"id"`
	NumeroTicket       int64  `json:"numero_ticket"`
	TurnoID            int64  `json:"turno_id"`
	Estado             string `json:"estado"`
	FechaHora          string `json:"fecha_hora"`
	TotalBrutoCentavos int64  `json:"total_bruto_centavos"`
	TotalFinalCentavos int64  `json:"total_final_centavos"`
	Unidades           int64  `json:"unidades"`
	UltimoItemID       *int64 `json:"ultimo_item_id"`
	Items              []struct {
		ID                     int64  `json:"id"`
		Tipo                   string `json:"tipo"`
		Descripcion            string `json:"descripcion"`
		CantidadMilesimas      int64  `json:"cantidad_milesimas"`
		UnidadesPorPack        int64  `json:"unidades_por_pack"`
		PrecioUnitarioCentavos int64  `json:"precio_unitario_centavos"`
		ImporteCentavos        int64  `json:"importe_centavos"`
	} `json:"items"`
}

// RF-02, RF-20, RNF-04, RNF-09: las 3 rutas de espera exigen sesión (401
// sin_sesion), Origin propio (403), método válido (405) y turno abierto (409
// sin_turno); con lista vacía GET /api/caja/espera devuelve tickets=[] y cantidad=0.
func TestHTTP_Espera_SeguridadTurnoYListaVacia(t *testing.T) {
	a := nuevaAPI(t, true)
	vacio := `{}`

	for _, p := range []pedido{
		{metodo: "GET", ruta: "/api/caja/espera"},
		{metodo: "POST", ruta: "/api/caja/ticket/espera"},
		{metodo: "POST", ruta: "/api/caja/espera/1/retomar"},
	} {
		t.Run("sin sesión "+p.metodo+" "+p.ruta, func(t *testing.T) {
			p.sinCookie = true
			r := a.hacer(p).quiere(t, http.StatusUnauthorized)
			if cod := r.codigoError(t); cod != "sin_sesion" || !strings.Contains(string(r.cuerpo), msjSinSesion) {
				t.Errorf("error = %s; quiero sin_sesion", r.cuerpo)
			}
		})
		t.Run("Origin ajeno "+p.metodo+" "+p.ruta, func(t *testing.T) {
			p.cabeceras = map[string]string{"Origin": "http://evil.example"}
			a.hacer(p).quiere(t, http.StatusForbidden)
		})
	}

	for _, p := range []pedido{
		{metodo: "POST", ruta: "/api/caja/espera", cuerpo: &vacio},
		{metodo: "DELETE", ruta: "/api/caja/espera"},
		{metodo: "GET", ruta: "/api/caja/ticket/espera"},
		{metodo: "PUT", ruta: "/api/caja/ticket/espera", cuerpo: &vacio},
		{metodo: "GET", ruta: "/api/caja/espera/1/retomar"},
		{metodo: "DELETE", ruta: "/api/caja/espera/1/retomar"},
	} {
		if r := a.hacer(p); r.codigo != http.StatusMethodNotAllowed {
			t.Errorf("%s %s = %d; quiero 405", p.metodo, p.ruta, r.codigo)
		}
	}

	// Sin turno abierto → 409 sin_turno en las 3 rutas.
	sin := nuevaAPI(t, false)
	if cod := sin.get("/api/caja/espera").quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("GET espera sin turno = %s; quiero sin_turno", cod)
	}
	if cod := sin.post("/api/caja/ticket/espera", "").quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("POST ticket/espera sin turno = %s; quiero sin_turno", cod)
	}
	if cod := sin.post("/api/caja/espera/1/retomar", "").quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("POST retomar sin turno = %s; quiero sin_turno", cod)
	}

	// Lista vacía devuelve [] (nunca null) y cantidad 0.
	r := a.get("/api/caja/espera").quiere(t, http.StatusOK)
	if strings.Contains(string(r.cuerpo), `"tickets":null`) {
		t.Fatalf("tickets es null: %s", r.cuerpo)
	}
	var lista struct {
		Tickets  []ventaEsperaJSON `json:"tickets"`
		Cantidad *int              `json:"cantidad"`
	}
	if err := json.Unmarshal(r.cuerpo, &lista); err != nil {
		t.Fatalf("JSON inválido: %v (%s)", err, r.cuerpo)
	}
	if lista.Tickets == nil || len(lista.Tickets) != 0 || lista.Cantidad == nil || *lista.Cantidad != 0 {
		t.Errorf("lista vacía = %+v (%s); quiero [] y 0", lista, r.cuerpo)
	}
}

// RF-02, RF-68, RN-21, RNF-09, RNF-12, RNF-15, 7.4: contrato completo de
// pausar, listar y retomar (incl. auto-pausa, Supr vacío, errores 400/404/409,
// enteros sin floats, fechas UTC y sin auditoría extra).
func TestHTTP_Espera_PausarListarRetomar_Y_Errores(t *testing.T) {
	a := nuevaAPI(t, true)
	a.sembrarProducto("Coca-Cola 2.25L", 150_000, "7790895000997")
	a.sembrarProducto("Galletitas", 80_000, "7790005000001")
	jamonID := a.sembrarPesable("Jamón cocido", 101, 1_200_000, a.categoriaPorNombre("Fiambrería", "Fiambrería"))

	// Ticket vacío → 409 ticket_vacio.
	if cod := a.post("/api/caja/ticket/espera", "").quiere(t, http.StatusConflict).codigoError(t); cod != "ticket_vacio" {
		t.Errorf("pausar sin venta = %s; quiero ticket_vacio", cod)
	}

	// Armar Ticket 1: Coca x2 ($3.000) + Pan 02 ($1.500) + Jamón 250 g ($3.000) = $7.500, 4 u.
	a.post("/api/caja/ticket/escanear", `{"codigo":"7790895000997","origen":"teclado","multiplicador":2}`).quiere(t, http.StatusOK)
	a.post("/api/caja/ticket/escanear", `{"codigo":"02","origen":"teclado","multiplicador":1,"importe_centavos":150000}`).quiere(t, http.StatusOK)
	a.post("/api/caja/ticket/pesables", fmt.Sprintf(`{"producto_id":%d,"gramos_milesimas":250}`, jamonID)).quiere(t, http.StatusOK)

	rp1 := a.post("/api/caja/ticket/espera", "").quiere(t, http.StatusOK)
	if conDecimales.Match(rp1.cuerpo) {
		t.Errorf("respuesta pausa con decimales: %s", rp1.cuerpo)
	}
	if !strings.Contains(string(rp1.cuerpo), `"venta":null`) {
		t.Errorf("pausa debía devolver venta:null: %s", rp1.cuerpo)
	}
	if !strings.Contains(string(rp1.cuerpo), `"fecha_hora":"2026-12-02T00:30:00.000Z"`) {
		t.Errorf("fecha_hora sin UTC ...000Z: %s", rp1.cuerpo)
	}
	var respPausa struct {
		Venta    *ventaEsperaJSON `json:"venta"`
		Pausada  *ventaEsperaJSON `json:"pausada"`
		EnEspera int              `json:"en_espera"`
	}
	if err := json.Unmarshal(rp1.cuerpo, &respPausa); err != nil || respPausa.Pausada == nil || respPausa.Venta != nil {
		t.Fatalf("JSON pausa inválido: %v (%s)", err, rp1.cuerpo)
	}
	t1 := respPausa.Pausada
	if t1.Estado != "Pausada" || t1.TotalFinalCentavos != 750_000 || t1.Unidades != 4 ||
		len(t1.Items) != 3 || t1.UltimoItemID == nil || respPausa.EnEspera != 1 {
		t.Errorf("pausada 1 = %+v (en_espera=%d)", t1, respPausa.EnEspera)
	}
	if gt := a.get("/api/caja/ticket").quiere(t, http.StatusOK); strings.TrimSpace(string(gt.cuerpo)) != `{"venta":null}` {
		t.Errorf("GET ticket tras pausar = %s; quiero {\"venta\":null}", gt.cuerpo)
	}

	// Armar Ticket 2 (Galletitas $800) y pausarlo.
	a.post("/api/caja/ticket/escanear", `{"codigo":"7790005000001","origen":"lector"}`).quiere(t, http.StatusOK)
	rp2 := a.post("/api/caja/ticket/espera", "").quiere(t, http.StatusOK)
	var respPausa2 struct {
		Pausada  *ventaEsperaJSON `json:"pausada"`
		EnEspera int              `json:"en_espera"`
	}
	if err := json.Unmarshal(rp2.cuerpo, &respPausa2); err != nil || respPausa2.Pausada == nil {
		t.Fatalf("pausa 2: %v (%s)", err, rp2.cuerpo)
	}
	t2 := respPausa2.Pausada
	if respPausa2.EnEspera != 2 {
		t.Errorf("en_espera = %d; quiero 2", respPausa2.EnEspera)
	}

	// GET /api/caja/espera devuelve [t2, t1], cantidad 2, sin floats.
	rl := a.get("/api/caja/espera").quiere(t, http.StatusOK)
	if conDecimales.Match(rl.cuerpo) {
		t.Errorf("GET espera con decimales: %s", rl.cuerpo)
	}
	var lista struct {
		Tickets  []ventaEsperaJSON `json:"tickets"`
		Cantidad int               `json:"cantidad"`
	}
	if err := json.Unmarshal(rl.cuerpo, &lista); err != nil {
		t.Fatal(err)
	}
	if lista.Cantidad != 2 || len(lista.Tickets) != 2 || lista.Tickets[0].ID != t2.ID || lista.Tickets[1].ID != t1.ID {
		t.Fatalf("lista = %+v; quiero [t2=%d, t1=%d]", lista, t2.ID, t1.ID)
	}

	// Sembrar ticket pausado en otro dispositivo → retomar desde Caja PC da 404 no_existe.
	resD, err := a.base.Escritor().ExecContext(t.Context(), `INSERT INTO dispositivo (nombre, tipo, activo, created_at, updated_at)
		VALUES ('PWA Celu', 'PWA', 1, ?, ?)`, db.Fecha(fechaRef), db.Fecha(fechaRef))
	if err != nil {
		t.Fatal(err)
	}
	pwaID, _ := resD.LastInsertId()
	resV, err := a.base.Escritor().ExecContext(t.Context(), `INSERT INTO venta
		(numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		VALUES (901, ?, 1, ?, ?, 100000, 0, 100000, 'Pausada', 0, ?)`,
		t1.TurnoID, pwaID, db.Fecha(fechaRef), db.Fecha(fechaRef))
	if err != nil {
		t.Fatal(err)
	}
	idOtroDisp, _ := resV.LastInsertId()

	// Errores 400 / 404 al retomar.
	for _, malo := range []string{"abc", "0", "-3"} {
		if cod := a.post(fmt.Sprintf("/api/caja/espera/%s/retomar", malo), "").quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
			t.Errorf("retomar %s = %s; quiero datos_invalidos", malo, cod)
		}
	}
	for _, noExiste := range []int64{999_999, idOtroDisp} {
		if cod := a.post(fmt.Sprintf("/api/caja/espera/%d/retomar", noExiste), "").quiere(t, http.StatusNotFound).codigoError(t); cod != "no_existe" {
			t.Errorf("retomar %d = %s; quiero no_existe", noExiste, cod)
		}
	}

	// Iniciar un ticket 3 EnCurso activo y retomar t1 → auto-pausa ticket 3.
	r3 := a.post("/api/caja/ticket/escanear", `{"codigo":"7790895000997","origen":"lector"}`).quiere(t, http.StatusOK)
	var resp3 struct {
		Venta struct {
			ID int64 `json:"id"`
		} `json:"venta"`
	}
	_ = json.Unmarshal(r3.cuerpo, &resp3)
	t3ID := resp3.Venta.ID

	rr1 := a.post(fmt.Sprintf("/api/caja/espera/%d/retomar", t1.ID), "").quiere(t, http.StatusOK)
	if conDecimales.Match(rr1.cuerpo) {
		t.Errorf("respuesta retomar con decimales: %s", rr1.cuerpo)
	}
	var ret1 struct {
		Venta       *ventaEsperaJSON `json:"venta"`
		AutoPausada *ventaEsperaJSON `json:"auto_pausada"`
		EnEspera    int              `json:"en_espera"`
	}
	if err := json.Unmarshal(rr1.cuerpo, &ret1); err != nil || ret1.Venta == nil {
		t.Fatalf("JSON retomar inválido: %v (%s)", err, rr1.cuerpo)
	}
	if ret1.Venta.ID != t1.ID || ret1.Venta.Estado != "EnCurso" || ret1.Venta.TotalFinalCentavos != 750_000 ||
		ret1.Venta.Unidades != 4 || len(ret1.Venta.Items) != 3 {
		t.Errorf("venta retomada = %+v", ret1.Venta)
	}
	if ret1.AutoPausada == nil || ret1.AutoPausada.ID != t3ID || ret1.AutoPausada.Estado != "Pausada" || ret1.EnEspera != 2 {
		t.Errorf("auto_pausada = %+v (en_espera=%d); quiero t3=%d y 2", ret1.AutoPausada, ret1.EnEspera, t3ID)
	}

	// Reintentar retomar t1 que ya está EnCurso → 409 transicion_invalida.
	if cod := a.post(fmt.Sprintf("/api/caja/espera/%d/retomar", t1.ID), "").quiere(t, http.StatusConflict).codigoError(t); cod != "transicion_invalida" {
		t.Errorf("retomar EnCurso = %s; quiero transicion_invalida", cod)
	}

	// Vaciar el EnCurso actual (t1) con Supr (el ticket queda EnCurso vacío) →
	// pausar falla 409 ticket_vacio y retomar t2 cierra el vacío sin auto_pausada.
	for _, it := range ret1.Venta.Items {
		veces := 1
		if it.Tipo == "PRODUCTO" {
			veces = int(it.CantidadMilesimas / 1000)
		}
		for range veces {
			a.post(fmt.Sprintf("/api/caja/ticket/items/%d/supr", it.ID), "").quiere(t, http.StatusOK)
		}
	}
	if cod := a.post("/api/caja/ticket/espera", "").quiere(t, http.StatusConflict).codigoError(t); cod != "ticket_vacio" {
		t.Errorf("pausar tras Supr = %s; quiero ticket_vacio", cod)
	}

	rr2 := a.post(fmt.Sprintf("/api/caja/espera/%d/retomar", t2.ID), "").quiere(t, http.StatusOK)
	var ret2 struct {
		Venta       *ventaEsperaJSON `json:"venta"`
		AutoPausada *ventaEsperaJSON `json:"auto_pausada"`
		EnEspera    int              `json:"en_espera"`
	}
	if err := json.Unmarshal(rr2.cuerpo, &ret2); err != nil || ret2.Venta == nil {
		t.Fatal(err)
	}
	if ret2.Venta.ID != t2.ID || ret2.AutoPausada != nil || ret2.EnEspera != 1 {
		t.Errorf("retomar con EnCurso vacío = %+v; quiero t2, auto_pausada=nil, en_espera=1", ret2)
	}

	// RN-21: ninguna fila extra en log_auditoria por pausar/listar/retomar.
	var nExtra int
	if err := a.base.Lector().QueryRowContext(t.Context(),
		"SELECT count(*) FROM log_auditoria WHERE accion NOT IN ('TURNO_ABIERTO', 'ITEM_BORRADO')").Scan(&nExtra); err != nil {
		t.Fatal(err)
	}
	if nExtra != 0 {
		t.Errorf("log_auditoria tiene %d filas inesperadas", nExtra)
	}
}
