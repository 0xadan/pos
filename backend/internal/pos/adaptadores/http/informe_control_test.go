// RF-76, HU-19 @PC-4 (T-PC4-05): GET /api/informes/control[.csv].
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// RF-76 HU-19 @PC-4
func TestHTTPInformeControl_JSONyCSV_RF76(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Yerba", 100_000, "7790387000019")
	a.escanear("7790387000019")
	id, _ := a.cobrarEfectivo(100_000)
	for range 3 {
		if s, b := a.post("/api/caja/cajon/abrir", `{"pin":"`+pinHTTPPrueba+`"}`); s != http.StatusOK && s != http.StatusAccepted && s != http.StatusNoContent {
			t.Fatalf("cajón = %d %s", s, b)
		}
	}
	if s, b := a.post(fmt.Sprintf("/api/ventas/%d/devoluciones", id),
		`{"clave_solicitud":"k-informe","motivo":"=1+1; \"feo\"","total":true,"items":[],"pin":"`+pinHTTPPrueba+`"}`); s != http.StatusCreated {
		t.Fatalf("devolución = %d %s", s, b)
	}

	const periodo = "desde=2026-12-01&hasta=2026-12-01"
	s, b := a.get("/api/informes/control?" + periodo)
	if s != http.StatusOK {
		t.Fatalf("informe = %d %s", s, b)
	}
	var inf struct {
		Cajones     int   `json:"cajones"`
		Anulaciones int   `json:"anulaciones"`
		Anulado     int64 `json:"anulado_centavos"`
		Usuarios    []struct {
			Usuario string `json:"usuario"`
			Cajones int    `json:"cajones"`
		} `json:"usuarios"`
		Eventos []struct {
			FechaHora   string `json:"fecha_hora"`
			Tipo        string `json:"tipo"`
			Usuario     string `json:"usuario"`
			Autorizante string `json:"autorizante"`
			Motivo      string `json:"motivo"`
			Monto       int64  `json:"monto_centavos"`
		} `json:"eventos"`
	}
	if err := json.Unmarshal(b, &inf); err != nil {
		t.Fatal(err)
	}
	if inf.Cajones != 3 || inf.Anulaciones != 1 || inf.Anulado != 100_000 || len(inf.Eventos) != 4 || len(inf.Usuarios) != 1 {
		t.Fatalf("informe = %s", b)
	}
	ult := inf.Eventos[3]
	if ult.Tipo != "ANULACION" || ult.Motivo != "Venta 1 · «=1+1; \"feo\"»" || ult.Usuario == "" || ult.Autorizante == "" ||
		ult.Monto != 100_000 || len(ult.FechaHora) < 25 || ult.FechaHora[len(ult.FechaHora)-6:] != "-03:00" {
		t.Fatalf("anulación = %+v", ult)
	}

	filas := a.csv("/api/informes/control.csv?" + periodo)
	if len(filas) != 5 || filas[0][0] != "Fecha" || len(filas[0]) != 8 {
		t.Fatalf("csv = %q", filas)
	}
	if filas[1][1] != "Cajón sin venta" || filas[4][1] != "Anulación" || filas[4][4] != "Venta 1 · «=1+1; \"feo\"»" || filas[4][7] != "1000,00" {
		t.Fatalf("csv = %q", filas)
	}

	for _, ruta := range []string{
		"/api/informes/control", "/api/informes/control?desde=2026-12-05&hasta=2026-12-01",
		"/api/informes/control?desde=x&hasta=2026-12-01", "/api/informes/control.csv",
	} {
		if s, b := a.get(ruta); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
			t.Fatalf("GET %s = %d %s", ruta, s, b)
		}
	}
}
