// RF-64, RF-47, CP-42, RF-35, RN-21 (T-PC1-22, tanda 2). API que asumen estas pruebas:
//
//	GET  /api/ventas?desde&hasta&numero_ticket&limite   (días locales AAAA-MM-DD, opcionales)
//	POST /api/ventas/{id}/reimprimir                    202 {"numero_ticket"} | 404 no_existe | 409 venta_no_reimprimible
//	GET  /api/informes/ventas?desde&hasta               200
//		{tickets, ventas_centavos, devoluciones_centavos, neto_centavos,
//		 dias:[{fecha, tickets, ventas_centavos, devoluciones_centavos, neto_centavos}],
//		 medios:[{medio, monto_centavos}],
//		 productos:[{producto_id, nombre, cantidad_milesimas, unidad, monto_centavos}],
//		 rubros:[{rubro_id, nombre, monto_centavos}]}
//	GET  /api/informes/ventas.csv?desde&hasta&vista=dia|medio|producto|rubro
//		text/csv, attachment, BOM, ";", mismas filas y orden que el JSON:
//		Fecha;Tickets;Ventas;Devoluciones;Neto   (Fecha AAAA-MM-DD)
//		Medio;Importe
//		Producto;Cantidad;Unidad;Importe
//		Rubro;Importe
//	400 datos_invalidos: período faltante, inválido, > 366 días o vista desconocida.
package http_test

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
)

type informeJSON struct {
	Tickets      int   `json:"tickets"`
	Ventas       int64 `json:"ventas_centavos"`
	Devoluciones int64 `json:"devoluciones_centavos"`
	Neto         int64 `json:"neto_centavos"`
	Dias         []struct {
		Fecha        string `json:"fecha"`
		Tickets      int    `json:"tickets"`
		Ventas       int64  `json:"ventas_centavos"`
		Devoluciones int64  `json:"devoluciones_centavos"`
		Neto         int64  `json:"neto_centavos"`
	} `json:"dias"`
	Medios []struct {
		Medio string `json:"medio"`
		Monto int64  `json:"monto_centavos"`
	} `json:"medios"`
	Productos []struct {
		Nombre   string `json:"nombre"`
		Cantidad int64  `json:"cantidad_milesimas"`
		Unidad   string `json:"unidad"`
		Monto    int64  `json:"monto_centavos"`
	} `json:"productos"`
	Rubros []struct {
		Nombre string `json:"nombre"`
		Monto  int64  `json:"monto_centavos"`
	} `json:"rubros"`
}

func (a *cobroAPI) csv(ruta string) [][]string {
	a.t.Helper()
	req := httptest.NewRequest("GET", "http://"+hostPropio+ruta, nil)
	req.Host = hostPropio
	req.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: tokenCaja})
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		a.t.Fatalf("GET %s = %d %s", ruta, rec.Code, rec.Body)
	}
	if ct, cd := rec.Header().Get("Content-Type"), rec.Header().Get("Content-Disposition"); !strings.HasPrefix(ct, "text/csv") ||
		!strings.HasPrefix(cd, "attachment") || !strings.Contains(cd, ".csv") {
		a.t.Fatalf("cabeceras = %q / %q", ct, cd)
	}
	cuerpo, ok := strings.CutPrefix(rec.Body.String(), string([]byte{0xEF, 0xBB, 0xBF}))
	if !ok {
		a.t.Fatalf("%s sin BOM: %q", ruta, rec.Body)
	}
	r := csv.NewReader(strings.NewReader(cuerpo))
	r.Comma = ';'
	filas, err := r.ReadAll()
	if err != nil {
		a.t.Fatal(err)
	}
	return filas
}

func (a *cobroAPI) cobrarEfectivo(monto int64) (id, numero int64) {
	a.t.Helper()
	s, b := a.post("/api/caja/ticket/cobrar", fmt.Sprintf(
		`{"pagos":[{"medio":"EFECTIVO","monto_centavos":%d,"efectivo_recibido_centavos":%d}]}`, monto, monto))
	var r struct {
		Venta struct {
			ID     int64 `json:"id"`
			Numero int64 `json:"numero_ticket"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(b, &r); s != http.StatusOK || err != nil {
		a.t.Fatalf("cobrar = %d %s (%v)", s, b, err)
	}
	return r.Venta.ID, r.Venta.Numero
}

// CP-42 RF-64 RF-35 @PC-1
func TestHTTPInformes_CSVIgualAlJSON_CP42(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Queso; \"cremoso\"", 300_000, "7794002000011")
	ctx := sesion.ConDispositivo(t.Context(), cajaPC)
	var catID int64
	if err := a.base.Lector().QueryRowContext(t.Context(), `SELECT c.id FROM categoria c JOIN rubro r ON r.id = c.rubro_id
		WHERE r.nombre = 'Almacén' AND c.nombre = 'General'`).Scan(&catID); err != nil {
		t.Fatal(err)
	}
	plu, pkg := int64(101), dinero.Centavos(1_200_000)
	jamon, err := a.cat.CrearProducto(ctx, catdominio.DatosProducto{
		Nombre: "Jamón", CategoriaID: catID, Tipo: catdominio.TipoPesable, PLU: &plu, PrecioKgCentavos: &pkg,
	})
	if err != nil {
		t.Fatal(err)
	}

	a.escanear("7794002000011")
	if s, b := a.post("/api/caja/ticket/pesables", fmt.Sprintf(`{"producto_id":%d,"gramos_milesimas":250}`, jamon.ID)); s != http.StatusOK {
		t.Fatalf("pesable = %d %s", s, b)
	}
	if s, b := a.post("/api/caja/ticket/senas-envases", `{"tipo":"ENVASE","monto_centavos":50000,"cantidad":1}`); s != http.StatusOK {
		t.Fatalf("envase = %d %s", s, b)
	}
	id, _ := a.cobrarEfectivo(650_000)
	if s, b := a.post(fmt.Sprintf("/api/ventas/%d/devoluciones", id),
		`{"clave_solicitud":"k-informe","motivo":"x","total":true,"items":[],"pin":"`+pinHTTPPrueba+`"}`); s != http.StatusCreated {
		t.Fatalf("devolución = %d %s", s, b)
	}
	a.escanear("7794002000011")
	a.cobrarEfectivo(300_000)

	// fechaRef es 2026-12-01 21:30 en Buenos Aires.
	const periodo = "desde=2026-12-01&hasta=2026-12-01"
	s, b := a.get("/api/informes/ventas?" + periodo)
	if s != http.StatusOK || reCampoDecimal.Match(b) {
		t.Fatalf("informe = %d %s", s, b)
	}
	var inf informeJSON
	if err := json.Unmarshal(b, &inf); err != nil {
		t.Fatal(err)
	}
	if inf.Tickets != 2 || inf.Neto != inf.Ventas-inf.Devoluciones || len(inf.Dias) != 1 || len(inf.Productos) < 2 {
		t.Fatalf("informe = %s", b)
	}
	var porMedio int64
	for _, m := range inf.Medios {
		porMedio += m.Monto
	}
	if porMedio != inf.Neto {
		t.Fatalf("suma por medio = %d; neto = %d (%s)", porMedio, inf.Neto, b)
	}
	unidades := map[string]string{}
	for _, p := range inf.Productos {
		unidades[p.Nombre] = p.Unidad
	}
	if unidades["Jamón"] != "kg" || unidades["Queso; \"cremoso\""] != "u" {
		t.Fatalf("unidades = %v", unidades)
	}

	pesos := func(v int64) string { return dinero.FormatearCSV(dinero.Centavos(v)) }
	comparar := func(vista string, quiero [][]string) {
		got := a.csv("/api/informes/ventas.csv?" + periodo + "&vista=" + vista)
		if vista == "medio" { // el rótulo del medio no se fija: se compara el importe
			for i := 1; i < len(got); i++ {
				if len(got[i]) != 2 || got[i][0] == "" {
					t.Fatalf("fila de medio = %q", got[i])
				}
				got[i] = got[i][1:]
			}
			if len(got) > 0 && !slices.Equal(got[0], []string{"Medio", "Importe"}) {
				t.Fatalf("encabezado medio = %q", got[0])
			}
			if len(got) > 0 {
				got[0] = got[0][1:]
			}
		}
		if !slices.EqualFunc(got, quiero, slices.Equal[[]string]) {
			t.Errorf("CSV %s = %q; quiero %q", vista, got, quiero)
		}
	}
	dia := [][]string{{"Fecha", "Tickets", "Ventas", "Devoluciones", "Neto"}}
	for _, f := range inf.Dias {
		dia = append(dia, []string{f.Fecha, strconv.Itoa(f.Tickets), pesos(f.Ventas), pesos(f.Devoluciones), pesos(f.Neto)})
	}
	medio := [][]string{{"Importe"}}
	for _, f := range inf.Medios {
		medio = append(medio, []string{pesos(f.Monto)})
	}
	producto := [][]string{{"Producto", "Cantidad", "Unidad", "Importe"}}
	for _, f := range inf.Productos {
		producto = append(producto, []string{f.Nombre, dinero.FormatearCantidadCSV(dinero.Milesimas(f.Cantidad)), f.Unidad, pesos(f.Monto)})
	}
	rubro := [][]string{{"Rubro", "Importe"}}
	for _, f := range inf.Rubros {
		rubro = append(rubro, []string{f.Nombre, pesos(f.Monto)})
	}
	comparar("dia", dia)
	comparar("medio", medio)
	comparar("producto", producto)
	comparar("rubro", rubro)
}

// RF-64 RF-47 RN-21 @PC-1
func TestHTTPInformes_FiltrosYCodigos(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Queso", 300_000, "7794002000011")
	a.escanear("7794002000011")
	id, numero := a.cobrarEfectivo(300_000)

	body := `{}`
	if s, _ := a.hacer("POST", fmt.Sprintf("/api/ventas/%d/reimprimir", id), &body, map[string]string{"Origin": "http://evil.example"}, true); s != http.StatusForbidden {
		t.Errorf("reimprimir con Origin ajeno = %d; quiero 403", s)
	}
	for _, r := range []string{"/api/informes/ventas?desde=2026-12-01&hasta=2026-12-01", "/api/informes/ventas.csv?desde=2026-12-01&hasta=2026-12-01&vista=dia"} {
		if s, _ := a.hacer("GET", r, nil, nil, false); s != http.StatusUnauthorized {
			t.Errorf("GET %s sin sesión = %d; quiero 401", r, s)
		}
	}

	esta := fmt.Sprintf(`"id":%d`, id)
	for _, c := range []struct {
		q    string
		esta bool
	}{
		{"desde=2026-12-01&hasta=2026-12-01", true},
		{"desde=2026-12-02&hasta=2026-12-02", false},
		{"desde=2026-11-01&hasta=2026-11-30", false},
		{fmt.Sprintf("desde=2026-12-01&hasta=2026-12-01&numero_ticket=%d", numero), true},
		{fmt.Sprintf("desde=2026-12-02&hasta=2026-12-02&numero_ticket=%d", numero), false},
	} {
		s, b := a.get("/api/ventas?" + c.q)
		if s != http.StatusOK || strings.Contains(string(b), esta) != c.esta {
			t.Errorf("GET /api/ventas?%s = %d %s; venta presente: quiero %v", c.q, s, b, c.esta)
		}
	}

	for _, q := range []string{"desde=ayer&hasta=2026-12-01", "desde=2026-12-02&hasta=2026-12-01", "desde=2026-01-01&hasta=2027-01-02"} {
		for _, r := range []string{"/api/ventas?" + q, "/api/informes/ventas?" + q, "/api/informes/ventas.csv?vista=dia&" + q} {
			if s, b := a.get(r); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
				t.Errorf("GET %s = %d %s; quiero 400 datos_invalidos", r, s, b)
			}
		}
	}
	for _, r := range []string{"/api/informes/ventas", "/api/informes/ventas.csv?desde=2026-12-01&hasta=2026-12-01&vista=otra"} {
		if s, b := a.get(r); s != http.StatusBadRequest {
			t.Errorf("GET %s = %d %s; quiero 400", r, s, b)
		}
	}

	if s, b := a.post(fmt.Sprintf("/api/ventas/%d/reimprimir", id), `{}`); s != http.StatusAccepted ||
		!strings.Contains(string(b), fmt.Sprintf(`"numero_ticket":%d`, numero)) {
		t.Errorf("reimprimir = %d %s; quiero 202", s, b)
	}
	if s, b := a.post("/api/ventas/99999/reimprimir", `{}`); s != http.StatusNotFound || !strings.Contains(string(b), "no_existe") {
		t.Errorf("reimprimir inexistente = %d %s; quiero 404 no_existe", s, b)
	}
	a.escanear("7794002000011")
	var enCurso int64
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT id FROM venta WHERE estado = 'EnCurso'").Scan(&enCurso); err != nil {
		t.Fatal(err)
	}
	if s, b := a.post(fmt.Sprintf("/api/ventas/%d/reimprimir", enCurso), `{}`); s != http.StatusConflict || a.codigoErr(b) != "venta_no_reimprimible" {
		t.Errorf("reimprimir en curso = %d %s; quiero 409 venta_no_reimprimible", s, b)
	}
}

// CWE-1236 RF-64: nombres que la planilla tomaría como fórmula salen
// neutralizados, también con espacios iniciales.
func TestHTTPInformes_CSVNeutralizaFormulas_CWE1236(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Queso", 300_000, "7794002000011")
	a.sembrarProducto("Pan", 100_000, "7794002000028")
	sql := func(q string, args ...any) {
		t.Helper()
		if _, err := a.base.Escritor().ExecContext(t.Context(), q, args...); err != nil {
			t.Fatal(err)
		}
	}
	// Directo a la base: el alta recorta los espacios.
	sql("UPDATE producto SET nombre = ? WHERE nombre = 'Queso'", "  =HYPERLINK(1)")
	sql("UPDATE producto SET nombre = ? WHERE nombre = 'Pan'", "@SUMA(1)")
	sql("UPDATE rubro SET nombre = ? WHERE nombre = 'Almacén'", " +CMD")
	a.escanear("7794002000011")
	a.escanear("7794002000028")
	a.cobrarEfectivo(400_000)

	for vista, quiero := range map[string][]string{
		"producto": {"'  =HYPERLINK(1)", "'@SUMA(1)"},
		"rubro":    {"' +CMD"},
	} {
		filas := a.csv("/api/informes/ventas.csv?desde=2026-12-01&hasta=2026-12-01&vista=" + vista)
		var got []string
		for _, f := range filas[1:] {
			got = append(got, f[0])
		}
		slices.Sort(got)
		if !slices.Equal(got, quiero) {
			t.Errorf("CSV %s = %q; quiero %q", vista, got, quiero)
		}
	}
}

// RF-64: hora pico por API (null sin ventas; hora argentina) y cantidad de cobros por medio.
func TestHTTPInformes_HoraPicoYCobros_RF64(t *testing.T) {
	a := nuevaAPICobro(t)
	const periodo = "desde=2026-12-01&hasta=2026-12-01"
	if s, b := a.get("/api/informes/ventas/hora-pico?" + periodo); s != http.StatusOK || strings.TrimSpace(string(b)) != "null" {
		t.Fatalf("sin ventas = %d %s", s, b)
	}
	a.sembrarProducto("Queso", 300_000, "7794002000011")
	a.escanear("7794002000011")
	a.cobrarEfectivo(300_000)
	// fechaRef es 2026-12-01 21:30 en Buenos Aires.
	s, b := a.get("/api/informes/ventas/hora-pico?" + periodo)
	if s != http.StatusOK || !strings.Contains(string(b), `"hora_desde":21,"hora_hasta":23,"porcentaje_pb":10000`) {
		t.Fatalf("hora pico = %d %s", s, b)
	}
	if s, b := a.get("/api/informes/ventas?" + periodo); s != http.StatusOK || !strings.Contains(string(b), `"medio":"EFECTIVO","monto_centavos":300000,"cobros":1`) {
		t.Fatalf("informe = %d %s", s, b)
	}
	if s, _ := a.get("/api/informes/ventas/hora-pico"); s != http.StatusBadRequest {
		t.Fatalf("sin período = %d; quiero 400", s)
	}
}
