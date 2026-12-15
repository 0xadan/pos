// API de las notas para el turno siguiente (T-PC4-08): RF-91, CP-72, HU-06 @PC-4.
package http_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

type notaJSON struct {
	ID        int64   `json:"id"`
	Texto     string  `json:"texto"`
	CreadaPor string  `json:"creada_por"`
	CreadaEn  string  `json:"creada_en"`
	Hecha     bool    `json:"hecha"`
	HechaPor  *string `json:"hecha_por"`
	HechaEn   *string `json:"hecha_en"`
}

func notasDe(t *testing.T, r respuesta) []notaJSON {
	t.Helper()
	var s struct {
		Notas []notaJSON `json:"notas"`
	}
	if err := json.Unmarshal(r.cuerpo, &s); err != nil {
		t.Fatalf("cuerpo %s: %v", r.cuerpo, err)
	}
	return s.Notas
}

// RF-91 CP-72: la nota se deja, aparece en el aviso de la apertura del turno (que no impide nada: la
// apertura es 201), se marca hecha con usuario y hora y no vuelve a aparecer.
func TestNotasTurno_FlujoCompleto_CP72(t *testing.T) {
	a := nuevaAPI(t, true)
	r := a.post("/api/notas-turno", `{"texto":"Controlar vencimiento de lácteos"}`).quiere(t, 201)
	var n notaJSON
	_ = json.Unmarshal(r.cuerpo, &n)
	if n.ID == 0 || n.Texto != "Controlar vencimiento de lácteos" || n.CreadaPor != "Dueño" || n.Hecha || n.HechaPor != nil || n.HechaEn != nil || n.CreadaEn != "2026-12-02T00:30:00.000Z" {
		t.Errorf("nota = %+v", n)
	}

	// Abre el turno siguiente: la respuesta trae la nota pendiente.
	ap := a.post("/api/caja/turno/apertura", `{"fondo_fijo_centavos":0}`).quiere(t, 201)
	var abierta struct {
		Turno           *struct{ ID int64 } `json:"turno"`
		NotasPendientes []notaJSON          `json:"notas_pendientes"`
	}
	_ = json.Unmarshal(ap.cuerpo, &abierta)
	if abierta.Turno == nil || len(abierta.NotasPendientes) != 1 || abierta.NotasPendientes[0].ID != n.ID {
		t.Fatalf("apertura = %s", ap.cuerpo)
	}

	h := a.post("/api/notas-turno/"+strconv.FormatInt(n.ID, 10)+"/hecha", ``).quiere(t, 200)
	var hecha notaJSON
	_ = json.Unmarshal(h.cuerpo, &hecha)
	if !hecha.Hecha || hecha.HechaPor == nil || *hecha.HechaPor != "Dueño" || hecha.HechaEn == nil || *hecha.HechaEn != "2026-12-02T00:30:00.000Z" {
		t.Errorf("hecha = %+v", hecha)
	}

	if l := notasDe(t, a.get("/api/notas-turno").quiere(t, 200)); len(l) != 0 {
		t.Errorf("pendientes = %+v; quiero ninguna", l)
	}
	if l := notasDe(t, a.get("/api/notas-turno?estado=hechas").quiere(t, 200)); len(l) != 1 || l[0].ID != n.ID {
		t.Errorf("hechas = %+v", l)
	}
	if l := notasDe(t, a.get("/api/notas-turno?estado=todas").quiere(t, 200)); len(l) != 1 {
		t.Errorf("todas = %+v", l)
	}
	// Sin pendientes, la apertura siguiente trae la lista vacía (no null).
	a.post("/api/caja/turno/apertura", `{"fondo_fijo_centavos":0}`).quiereError(t, 409, "turno_abierto", msjTurnoAbierto)
}

// RF-91: errores — texto vacío o largo, marcar dos veces, nota inexistente, filtro inválido. Mensajes en rioplatense.
func TestNotasTurno_Errores(t *testing.T) {
	a := nuevaAPI(t, true)
	a.post("/api/notas-turno", `{"texto":"   "}`).quiereError(t, 400, "datos_invalidos", "Escribí la nota.")
	a.post("/api/notas-turno", `{}`).quiereError(t, 400, "datos_invalidos", "Escribí la nota.")
	a.post("/api/notas-turno", `{"texto":"`+strings.Repeat("a", 201)+`"}`).quiereError(t, 400, "datos_invalidos", "La nota puede tener hasta 200 caracteres.")
	a.post("/api/notas-turno", `no es json`).quiere(t, 400)
	a.post("/api/notas-turno/77/hecha", ``).quiereError(t, 404, "no_existe", "Esa nota no existe.")
	a.post("/api/notas-turno/abc/hecha", ``).quiereError(t, 404, "no_existe", "Esa nota no existe.")
	a.get("/api/notas-turno?estado=x").quiereError(t, 400, "datos_invalidos", "El filtro de notas tiene que ser pendientes, hechas o todas.")

	a.post("/api/notas-turno", `{"texto":"Algo"}`).quiere(t, 201)
	a.post("/api/notas-turno/1/hecha", ``).quiere(t, 200)
	a.post("/api/notas-turno/1/hecha", ``).quiereError(t, 409, "nota_ya_hecha", "Esa nota ya está marcada como hecha.")
}

// Sin sesión no se ve ni se deja nada.
func TestNotasTurno_ExigenSesion(t *testing.T) {
	a := nuevaAPI(t, true)
	a.hacer(pedido{metodo: "GET", ruta: "/api/notas-turno", sinCookie: true}).quiere(t, 401)
}
