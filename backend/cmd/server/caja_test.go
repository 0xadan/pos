// Cableado del turno de caja en el servidor (plan T-PC1-09, "Armado y
// proceso"): rutas /api/caja/turno* montadas bajo ProtegerOrigen y
// sesion.Exigir (RNF-04), acción TURNO_ABIERTO registrada en la auditoría
// (RN-21, RF-46), config mas_usados validada al arrancar (10.5, RNF-10), el
// turno y su lista de Más usados sobreviven al reinicio sin recalcular (RF-20,
// RF-63 A3, RNF-03) y control de la decisión 7 (VentasRecientes = SinVentas
// hasta T-PC1-10). Pruebas de proceso con run real. T-PC1-09.
package main

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

const aperturaCuerpo = `{"fondo_fijo_centavos":2000000}`

// RF-20 RN-21 RNF-04: con sesión, GET y POST andan y la apertura queda
// auditada con «Caja PC»; sin cookie, 401 sin_sesion en las tres rutas.
func TestRun_RutasCajaMontadas(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}

	for _, r := range []struct{ metodo, ruta string }{
		{"GET", "/api/caja/turno"}, {"POST", "/api/caja/turno/apertura"}, {"GET", "/api/caja/turno/mas-usados"},
	} {
		s, b := c.pedir(r.metodo, r.ruta, map[string]any{"fondo_fijo_centavos": 2000000}, nil)
		if s != http.StatusUnauthorized || !mismoJSONProceso(b, cuerpoSinSesion) {
			t.Errorf("%s %s sin cookie = %d %s; quiero 401 sin_sesion", r.metodo, r.ruta, s, b)
		}
	}

	c.cookie = sembrarSesion(t, dir)
	if s, b := c.pedir("GET", "/api/caja/turno", nil, nil); s != 200 || !mismoJSONProceso(b, `{"turno":null}`) {
		t.Errorf("GET /api/caja/turno = %d %s; quiero 200 {\"turno\":null}", s, b)
	}
	if s, b := c.pedir("GET", "/api/caja/turno/mas-usados", nil, nil); s != http.StatusConflict || !strings.Contains(string(b), `"sin_turno"`) {
		t.Errorf("GET mas-usados sin turno = %d %s; quiero 409 sin_turno", s, b)
	}
	s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), map[string]string{"Origin": "http://" + e.addr})
	if s != http.StatusCreated || !strings.Contains(string(b), `"fondo_fijo_centavos":2000000`) || !strings.Contains(string(b), `"nombre":"Caja PC"`) {
		t.Fatalf("POST /api/caja/turno/apertura = %d %s; quiero 201 con el turno", s, b)
	}
	if s, b := c.pedir("GET", "/api/caja/turno/mas-usados", nil, nil); s != 200 || !strings.Contains(string(b), `"codigo_generico":"01"`) {
		t.Errorf("GET mas-usados = %d %s; quiero 200 con los genéricos", s, b)
	}
	apagar(t, e)

	base := abrirBase(t, dir)
	var disp, n int64
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT dispositivo_id, count(*) FROM log_auditoria WHERE accion = 'TURNO_ABIERTO'").Scan(&disp, &n); err != nil {
		t.Fatal(err)
	}
	if n != 1 || disp != 1 {
		t.Errorf("TURNO_ABIERTO: %d filas con dispositivo %d; quiero 1 con «Caja PC» (1)", n, disp)
	}
}

// escribirFeatures copia config/features.json con mas_usados cambiado.
func escribirFeatures(t *testing.T, dirConfig string, masUsados string) {
	t.Helper()
	ruta := filepath.Join(dirConfig, "features.json")
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["mas_usados"]; !ok {
		t.Fatal("config/features.json sin mas_usados")
	}
	m["mas_usados"] = json.RawMessage(masUsados)
	b, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// 10.5 RNF-10: con mas_usados.cantidad o .dias inválidos el servidor no
// arranca y el registro dice por qué.
func TestRun_MasUsadosConfigInvalida(t *testing.T) {
	for _, mu := range []string{
		`{"cantidad":0,"dias":7}`,
		`{"cantidad":16,"dias":0}`,
		`{"cantidad":16,"dias":-1}`,
	} {
		t.Run(mu, func(t *testing.T) {
			env, _ := envBase(t)
			escribirFeatures(t, env["POS_DIR_CONFIG"], mu)
			salida := esperarError(t, env)
			if !strings.Contains(salida, "mas_usados") {
				t.Errorf("el registro no menciona mas_usados:\n%s", salida)
			}
		})
	}
}

// RF-20 RF-63 A3 RNF-03: apagar y volver a arrancar con la misma carpeta
// deja el mismo turno y la misma lista, sin otra auditoría ni recálculo
// (aunque entre medio aparezca un genérico 07 que entraría si se recalculara).
func TestRun_TurnoSobreviveReinicio(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	c.cookie = sembrarSesion(t, dir)
	if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), map[string]string{"Origin": "http://" + e.addr}); s != http.StatusCreated {
		t.Fatalf("POST apertura = %d %s", s, b)
	}
	s1, turno := c.pedir("GET", "/api/caja/turno", nil, nil)
	s2, lista := c.pedir("GET", "/api/caja/turno/mas-usados", nil, nil)
	if s1 != 200 || s2 != 200 {
		t.Fatalf("GET turno = %d %s; mas-usados = %d %s", s1, turno, s2, lista)
	}
	apagar(t, e)

	// Con el servidor apagado: un genérico 07 nuevo.
	base := abrirBase(t, dir)
	var cat int64
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT id FROM categoria ORDER BY id LIMIT 1").Scan(&cat); err != nil {
		t.Fatal(err)
	}
	f := db.Fecha(time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC))
	if _, err := base.Escritor().ExecContext(t.Context(), `INSERT INTO producto (nombre, categoria_id, tipo, codigo_generico,
		costo_centavos, costo_real, margen_estimado_pb, precio_actualizado_en, activo, created_at, updated_at)
		VALUES ('Rotisería', ?, 'PRECIO_LIBRE', '07', 0, 0, 3000, ?, 1, ?, ?)`, cat, f, f, f); err != nil {
		t.Fatal(err)
	}
	if err := base.Cerrar(); err != nil {
		t.Fatal(err)
	}

	e = arrancar(t, env)
	c.addr = e.addr
	if s, b := c.pedir("GET", "/api/caja/turno", nil, nil); s != 200 || !mismoJSONProceso(b, string(turno)) {
		t.Errorf("después de reiniciar GET turno = %d %s; quiero %s", s, b, turno)
	}
	if s, b := c.pedir("GET", "/api/caja/turno/mas-usados", nil, nil); s != 200 || !mismoJSONProceso(b, string(lista)) {
		t.Errorf("después de reiniciar mas-usados = %d %s; quiero %s (sin recalcular)", s, b, lista)
	}
	apagar(t, e)

	base = abrirBase(t, dir)
	if n := filasAuditoria(t, base, "TURNO_ABIERTO"); n != 1 {
		t.Errorf("TURNO_ABIERTO = %d; quiero 1", n)
	}
	var n int
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM caja_turno_mas_usado").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 6 {
		t.Errorf("caja_turno_mas_usado = %d filas; quiero 6 (los genéricos de la apertura)", n)
	}
}

// RF-63, decisión 7 (control): hasta T-PC1-10 no existen venta/item_venta y
// el servidor cablea contabilidad con el adaptador SinVentas. Cuando T-PC1-10
// cree item_venta, esta prueba falla mientras siga cableado SinVentas: ahí
// se conecta el VentasRecientes real con sus filtros (y se ajusta este control).
func TestVentasRecientes_PendienteT_PC1_10(t *testing.T) {
	_, dir := envBase(t)
	base := abrirBase(t, dir)
	var hayItemVenta bool
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT EXISTS (SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name = 'item_venta')").Scan(&hayItemVenta); err != nil {
		t.Fatal(err)
	}

	entradas, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var cableaSinVentas, cableaContabilidad bool
	for _, en := range entradas {
		n := en.Name()
		if en.IsDir() || filepath.Ext(n) != ".go" || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), n, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, i := range f.Imports {
			if strings.HasPrefix(strings.Trim(i.Path.Value, `"`), "pos/backend/internal/contabilidad/") {
				cableaContabilidad = true
			}
		}
		fuente, err := os.ReadFile(n)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(fuente), "SinVentas{}") {
			cableaSinVentas = true
		}
	}
	if !cableaContabilidad {
		t.Fatal("cmd/server no cablea el módulo contabilidad")
	}
	switch {
	case hayItemVenta && cableaSinVentas:
		t.Error("ya existe item_venta (T-PC1-10) y sigue cableado SinVentas: conectá el VentasRecientes real (decisión 7)")
	case !hayItemVenta && !cableaSinVentas:
		t.Error("sin item_venta, contabilidad tiene que usar SinVentas{} (decisión 7)")
	}
}
