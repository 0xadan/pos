// T-DIS-04 (decisión 6), RF-64: «Ticket promedio» en el informe y el informe
// impreso desde el modal.
//
//	GET  /api/informes/ventas?desde&hasta → … "ticket_promedio_centavos": int (ventas / tickets, mitad lejos de cero; 0 sin ventas)
//	POST /api/informes/ventas/imprimir {"desde","hasta","vista"} → 200 {"impreso":true}
//	     400 datos_invalidos (período o vista); 409 no_disponible (sin impresora o falló)
package http_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"pos/backend/internal/hardware/adaptadores/falso"
	hwdominio "pos/backend/internal/hardware/dominio"
	hwservicio "pos/backend/internal/hardware/servicio"
	posimp "pos/backend/internal/pos/adaptadores/impresora"
)

const periodoRef = "2026-12-01" // fechaRef en Buenos Aires

func (a *cobroAPI) conImpresoraInforme() *falso.Impresora {
	a.t.Helper()
	imp := falso.NuevaImpresora("")
	e, err := hwservicio.NuevaImpresoraEtiquetas(imp, hwdominio.ConfigImpresora{Columnas: 48, CajonPin: 2})
	if err != nil {
		a.t.Fatal(err)
	}
	a.pos.FijarImpresoraInforme(posimp.NuevoInforme(e))
	return imp
}

// RF-64 T-DIS-04
func TestHTTPInforme_TicketPromedio(t *testing.T) {
	a := nuevaAPICobro(t)
	ruta := "/api/informes/ventas?desde=" + periodoRef + "&hasta=" + periodoRef
	leer := func() map[string]json.RawMessage {
		s, b := a.get(ruta)
		var m map[string]json.RawMessage
		if err := json.Unmarshal(b, &m); s != http.StatusOK || err != nil {
			t.Fatalf("informe = %d %s", s, b)
		}
		return m
	}
	if p := string(leer()["ticket_promedio_centavos"]); p != "0" {
		t.Fatalf("sin ventas: ticket_promedio_centavos = %q, quiero 0", p)
	}
	a.sembrarProducto("Galletitas", 100_000, "7790000000101")
	a.sembrarProducto("Fideos", 100_001, "7790000000102")
	a.escanear("7790000000101")
	a.cobrarEfectivo(100_000)
	a.escanear("7790000000102")
	a.cobrarEfectivo(100_001)
	// (100.000 + 100.001) / 2 = 100.000,5 → 100.001 (mitad lejos de cero).
	if p := string(leer()["ticket_promedio_centavos"]); p != "100001" {
		t.Fatalf("ticket_promedio_centavos = %q, quiero 100001", p)
	}
	// Relevamiento completo 50: $1000,005 en pesos enteros, redondeado en el backend.
	if p := string(leer()["ticket_promedio_pesos"]); p != "1000" {
		t.Fatalf("ticket_promedio_pesos = %q, quiero 1000", p)
	}
}

// RF-64 T-DIS-04: imprime la vista pedida con la impresora falsa, una vez.
func TestHTTPInforme_Imprimir(t *testing.T) {
	a := nuevaAPICobro(t)
	imp := a.conImpresoraInforme()
	a.sembrarProducto("Galletitas", 150_000, "7790000000101")
	a.escanear("7790000000101")
	a.cobrarEfectivo(150_000)

	s, b := a.post("/api/informes/ventas/imprimir", fmt.Sprintf(`{"desde":%q,"hasta":%q,"vista":"medio"}`, periodoRef, periodoRef))
	if s != http.StatusOK || string(bytes.TrimSpace(b)) != `{"impreso":true}` {
		t.Fatalf("imprimir = %d %s", s, b)
	}
	env := imp.Envios()
	if len(env) != 1 {
		t.Fatalf("envíos = %d, quiero 1", len(env))
	}
	for _, txt := range []string{"INFORME DE VENTAS", "Por medio", "01/12/2026", "Efectivo", "Ticket promedio", "$1.500,00"} {
		if !bytes.Contains(env[0], []byte(txt)) {
			t.Errorf("el impreso no tiene %q", txt)
		}
	}
	if bytes.Contains(env[0], []byte{0x1B, 0x70}) {
		t.Error("el informe no abre el cajón")
	}
}

// RF-64 T-DIS-04
func TestHTTPInforme_ImprimirErrores(t *testing.T) {
	a := nuevaAPICobro(t)
	cuerpo := func(vista string) string {
		return fmt.Sprintf(`{"desde":%q,"hasta":%q,"vista":%q}`, periodoRef, periodoRef, vista)
	}
	if s, b := a.post("/api/informes/ventas/imprimir", cuerpo("medio")); s != http.StatusConflict || a.codigoErr(b) != "no_disponible" {
		t.Fatalf("sin impresora = %d %s", s, b)
	}
	imp := a.conImpresoraInforme()
	casos := []struct{ nombre, cuerpo string }{
		{"vista desconocida", cuerpo("semana")},
		{"sin período", `{"vista":"dia"}`},
		{"json roto", `{`},
	}
	for _, c := range casos {
		if s, b := a.post("/api/informes/ventas/imprimir", c.cuerpo); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
			t.Errorf("%s = %d %s", c.nombre, s, b)
		}
	}
	imp.FallarProximos(fmt.Errorf("%w: sin papel", hwservicio.ErrNoEnviado))
	if s, b := a.post("/api/informes/ventas/imprimir", cuerpo("dia")); s != http.StatusConflict || a.codigoErr(b) != "no_disponible" {
		t.Fatalf("impresora con falla = %d %s", s, b)
	}
	if len(imp.Envios()) != 0 {
		t.Error("no tendría que haber impreso nada")
	}
}

// RF-22 RF-76: planilla e impresión de Ganancia y de Movimientos de caja (la impresora falsa recibe una vez cada una).
func TestHTTPInforme_GananciaYMovimientos(t *testing.T) {
	a := nuevaAPICobro(t)
	imp := a.conImpresoraInforme()
	a.sembrarProducto("Galletitas", 150_000, "7790000000101")
	a.escanear("7790000000101")
	a.cobrarEfectivo(150_000)

	q := "?desde=" + periodoRef + "&hasta=" + periodoRef
	s, b := a.get("/api/informes/rentabilidad.csv" + q)
	if s != http.StatusOK || !bytes.Contains(b, []byte("Galletitas;1;")) || !bytes.HasPrefix(b, []byte("\ufeffProducto;")) {
		t.Errorf("csv = %d %q", s, b)
	}
	for _, ruta := range []string{"/api/informes/rentabilidad/imprimir", "/api/informes/control/imprimir"} {
		if s, b := a.post(ruta+q, ""); s != http.StatusNoContent {
			t.Errorf("%s = %d %s", ruta, s, b)
		}
		if s, _ := a.post(ruta+"?desde=ayer&hasta="+periodoRef, ""); s != http.StatusBadRequest {
			t.Errorf("%s con fecha mala = %d; quiero 400", ruta, s)
		}
	}
	if n := len(imp.Envios()); n != 2 {
		t.Errorf("envíos = %d; quiero 2", n)
	}
}
