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
// T-PC1-13 (RF-01, RF-30): GET /api/caja/busqueda (exige turno) y GET
// /api/caja/consultor/{codigo} (sin turno) montadas con sesión.
func TestRun_RutasCajaMontadas(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}

	for _, r := range []struct{ metodo, ruta string }{
		{"GET", "/api/caja/turno"}, {"POST", "/api/caja/turno/apertura"}, {"GET", "/api/caja/turno/mas-usados"},
		// T-PC1-13 (RF-01, RF-30): búsqueda y consultor también exigen sesión.
		{"GET", "/api/caja/busqueda?tipo=nombre&texto=pan"}, {"GET", "/api/caja/consultor/02?origen=teclado"},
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
	// T-PC1-13 RF-20 RF-30: sin turno la búsqueda da 409 sin_turno y el consultor anda (rutas montadas).
	if s, b := c.pedir("GET", "/api/caja/busqueda?tipo=nombre&texto=pan", nil, nil); s != http.StatusConflict || !strings.Contains(string(b), `"sin_turno"`) {
		t.Errorf("GET /api/caja/busqueda sin turno = %d %s; quiero 409 sin_turno", s, b)
	}
	if s, b := c.pedir("GET", "/api/caja/consultor/02?origen=teclado", nil, nil); s != 200 || !strings.Contains(string(b), `"nombre":"Pan"`) {
		t.Errorf("GET /api/caja/consultor/02 sin turno = %d %s; quiero 200 con Pan", s, b)
	}
	s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), map[string]string{"Origin": "http://" + e.addr})
	if s != http.StatusCreated || !strings.Contains(string(b), `"fondo_fijo_centavos":2000000`) || !strings.Contains(string(b), `"nombre":"Caja PC"`) {
		t.Fatalf("POST /api/caja/turno/apertura = %d %s; quiero 201 con el turno", s, b)
	}
	if s, b := c.pedir("GET", "/api/caja/turno/mas-usados", nil, nil); s != 200 || !strings.Contains(string(b), `"codigo_generico":"01"`) {
		t.Errorf("GET mas-usados = %d %s; quiero 200 con los genéricos", s, b)
	}
	if s, b := c.pedir("GET", "/api/caja/busqueda?tipo=nombre&texto=pan", nil, nil); s != 200 || !strings.Contains(string(b), `"nombre":"Pan"`) || !strings.Contains(string(b), `"hay_mas":false`) {
		t.Errorf("GET /api/caja/busqueda con turno = %d %s; quiero 200 con Pan", s, b)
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

// RF-63, ADR 0011: desde T-PC1-10 existe item_venta y cmd/server cablea
// contabilidadsqlite.NuevoVentas() en lugar de SinVentas{}. Además verifica
// el ranking real en GET /api/caja/turno/mas-usados sembrando ventas
// Confirmada/DevueltaParcial (excluyendo Cancelada, AJUSTE, ítems en 0 por
// Supr e ítems devueltos por completo).
func TestVentasRecientes_PendienteT_PC1_10(t *testing.T) {
	_, dir := envBase(t)
	base := abrirBase(t, dir)
	var hayItemVenta bool
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT EXISTS (SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name = 'item_venta')").Scan(&hayItemVenta); err != nil {
		t.Fatal(err)
	}
	if !hayItemVenta {
		t.Error("falta la tabla item_venta (migración 0006_ventas.sql de T-PC1-10)")
	}

	entradas, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var cableaSinVentas, cableaNuevoVentas, cableaContabilidad bool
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
		if strings.Contains(string(fuente), "NuevoVentas()") {
			cableaNuevoVentas = true
		}
	}
	if !cableaContabilidad {
		t.Fatal("cmd/server no cablea el módulo contabilidad")
	}
	if cableaSinVentas || !cableaNuevoVentas {
		t.Errorf("cmd/server debe cablear contabilidadsqlite.NuevoVentas() en lugar de SinVentas{} (SinVentas=%v NuevoVentas=%v)",
			cableaSinVentas, cableaNuevoVentas)
	}

	t.Run("ranking real en mas-usados", func(t *testing.T) {
		if !hayItemVenta {
			t.Skip("pendiente migración 0006_ventas.sql")
		}
		env, dir2 := envBase(t)
		fijarPINPrevio(t, env)
		b := abrirBase(t, dir2)

		var dueno, caja, cat, rubro int64
		if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM usuario WHERE rol = 'DUENO'").Scan(&dueno); err != nil {
			t.Fatal(err)
		}
		if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
			t.Fatal(err)
		}
		if err := b.Lector().QueryRowContext(t.Context(), "SELECT id, rubro_id FROM categoria WHERE nombre = 'General'").Scan(&cat, &rubro); err != nil {
			t.Fatal(err)
		}
		hace2h := db.Fecha(time.Now().UTC().Add(-2 * time.Hour))
		hace30d := db.Fecha(time.Now().UTC().Add(-30 * 24 * time.Hour))

		exec := func(q string, args ...any) int64 {
			r, err := b.Escritor().ExecContext(t.Context(), q, args...)
			if err != nil {
				t.Fatalf("%s: %v", q, err)
			}
			id, _ := r.LastInsertId()
			return id
		}
		hielo := exec(`INSERT INTO producto (nombre, categoria_id, tipo, costo_centavos, costo_real,
			precio_venta_centavos, precio_actualizado_en, activo, created_at, updated_at)
			VALUES ('Hielo 2 kg', ?, 'NORMAL', 0, 0, 100000, ?, 1, ?, ?)`, cat, hace30d, hace30d, hace30d)
		jamon := exec(`INSERT INTO producto (nombre, categoria_id, tipo, plu, costo_centavos, costo_real,
			precio_kg_centavos, precio_actualizado_en, activo, created_at, updated_at)
			VALUES ('Jamón cocido', ?, 'PESABLE', 120, 0, 0, 1200000, ?, 1, ?, ?)`, cat, hace30d, hace30d, hace30d)
		turnoPrev := exec(`INSERT INTO caja_turno (usuario_id, dispositivo_id, estado, fondo_fijo_centavos,
			esperado_efectivo_centavos, contado_efectivo_centavos, diferencia_centavos, apertura, cierre, created_at)
			VALUES (?, ?, 'CERRADO', 0, 0, 0, 0, ?, ?, ?)`, dueno, caja, hace30d, hace30d, hace30d)

		var pan, facturas, huevos int64
		_ = b.Lector().QueryRowContext(t.Context(), "SELECT id FROM producto WHERE codigo_generico = '02'").Scan(&pan)
		_ = b.Lector().QueryRowContext(t.Context(), "SELECT id FROM producto WHERE codigo_generico = '03'").Scan(&facturas)
		_ = b.Lector().QueryRowContext(t.Context(), "SELECT id FROM producto WHERE codigo_generico = '05'").Scan(&huevos)

		// Hielo en 2 ventas (Confirmada + DevueltaParcial); Jamón parcialmente
		// devuelto en 1 venta; Facturas en 0 por Supr; Pan devuelto completo;
		// Huevos en venta Cancelada; línea AJUSTE excluida.
		v1 := exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (1, ?, ?, ?, ?, 100000, 0, 100000, 'Confirmada', 0, ?)`, turnoPrev, dueno, caja, hace2h, hace2h)
		exec(`INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion, cantidad_milesimas,
			unidades_por_pack, precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, 'PRODUCTO', 'Hielo 2 kg', 1000, 1, 100000, 100000, 0, 1, 0, ?)`, v1, hielo, rubro, hace2h)
		exec(`INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion, cantidad_milesimas,
			unidades_por_pack, precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, NULL, NULL, 'AJUSTE', 'Recargo', 1000, 1, 10000, 10000, 0, 0, 0, ?)`, v1, hace2h)

		v2 := exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (2, ?, ?, ?, ?, 400000, 0, 400000, 'DevueltaParcial', 0, ?)`, turnoPrev, dueno, caja, hace2h, hace2h)
		exec(`INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion, cantidad_milesimas,
			unidades_por_pack, precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, 'PRODUCTO', 'Hielo 2 kg', 1000, 1, 100000, 100000, 0, 1, 0, ?),
			       (?, ?, ?, 'PESABLE', 'Jamón cocido', 500, 1, 1200000, 600000, 0, 1, 250, ?),
			       (?, ?, ?, 'GENERICO', 'Facturas', 0, 1, 50000, 0, 0, 1, 0, ?),
			       (?, ?, ?, 'GENERICO', 'Pan', 1000, 1, 150000, 150000, 0, 1, 1000, ?)`,
			v2, hielo, rubro, hace2h,
			v2, jamon, rubro, hace2h,
			v2, facturas, rubro, hace2h,
			v2, pan, rubro, hace2h)

		v3 := exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (3, ?, ?, ?, ?, 100000, 0, 100000, 'Cancelada', 0, ?)`, turnoPrev, dueno, caja, hace2h, hace2h)
		exec(`INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion, cantidad_milesimas,
			unidades_por_pack, precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, 'GENERICO', 'Huevos', 1000, 1, 100000, 100000, 0, 1, 0, ?)`, v3, huevos, rubro, hace2h)

		if err := b.Cerrar(); err != nil {
			t.Fatal(err)
		}

		e := arrancar(t, env)
		defer apagar(t, e)
		c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
		c.cookie = sembrarSesion(t, dir2)
		if s, body := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), map[string]string{"Origin": "http://" + e.addr}); s != http.StatusCreated {
			t.Fatalf("POST apertura = %d %s", s, body)
		}
		s, body := c.pedir("GET", "/api/caja/turno/mas-usados", nil, nil)
		if s != 200 {
			t.Fatalf("GET mas-usados = %d %s", s, body)
		}
		var mu struct {
			Productos []struct {
				Posicion       int     `json:"posicion"`
				ProductoID     int64   `json:"producto_id"`
				Nombre         string  `json:"nombre"`
				CodigoGenerico *string `json:"codigo_generico"`
			} `json:"productos"`
		}
		if err := json.Unmarshal(body, &mu); err != nil {
			t.Fatalf("JSON mas-usados: %v (%s)", err, body)
		}
		if len(mu.Productos) != 8 {
			t.Fatalf("productos = %d; quiero 8 (%s)", len(mu.Productos), body)
		}
		if mu.Productos[0].ProductoID != hielo || mu.Productos[1].ProductoID != jamon {
			t.Errorf("ranking real = [%s, %s]; quiero [Hielo 2 kg, Jamón cocido]", mu.Productos[0].Nombre, mu.Productos[1].Nombre)
		}
		if mu.Productos[2].CodigoGenerico == nil || *mu.Productos[2].CodigoGenerico != "01" {
			t.Errorf("posición 3 = %+v; quiero relleno desde genérico 01", mu.Productos[2])
		}
	})
}
