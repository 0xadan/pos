// RF-11 RF-70 RN-02 @PC-3 (T-PC3-09, tanda 2): migración 0029_tope_monotributo.sql.
// Tabla tope_monotributo (categoría A-K, tope > 0, vigencia ISO, UNIQUE(categoria, vigencia_desde)) e índice parcial
// comprobante_fiscal_tope para el acumulado de los últimos 12 meses.
//
// Contrato fijado:
//
//	tope_monotributo (id, categoria, tope_anual_centavos, vigencia_desde, created_at, updated_at)
//	índice comprobante_fiscal_tope ON comprobante_fiscal (cuit, fecha_cbte)
//	  WHERE tipo_cbte IN (11,13) AND estado NOT IN ('RechazadaARCA','Descartado')
package migrations_test

import (
	"strings"
	"testing"

	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
)

const altaTope = `INSERT INTO tope_monotributo (categoria, tope_anual_centavos, vigencia_desde, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?)`

// 7.2: 0029 aplicada, con la tabla y sin semilla (la carga el Dueño).
func TestMigracion0029_Aplicada(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 29 AND nombre = '0029_tope_monotributo.sql'"); n != 1 {
		t.Fatal("falta 0029_tope_monotributo.sql en schema_migraciones")
	}
	if n := contar(t, b, "SELECT count(*) FROM tope_monotributo"); n != 0 {
		t.Errorf("la tabla nació con %d filas; quiero 0 (sin semilla)", n)
	}
}

// RN-02: CHECK de categoría (solo A-K en mayúscula), tope > 0 y vigencia con forma de fecha.
func TestMigracion0029_Checks(t *testing.T) {
	b := abrir(t)
	for _, c := range []string{"A", "K"} {
		debeAndar(t, b, altaTope, c, 1_000_000_000, "2026-01-01", ahora, ahora)
	}
	casos := []struct {
		nombre, cat string
		tope        int64
		vigencia    string
	}{
		{"categoría L", "L", 1, "2026-02-01"},
		{"categoría minúscula", "a", 1, "2026-02-01"},
		{"categoría de dos letras", "AB", 1, "2026-02-01"},
		{"categoría vacía", "", 1, "2026-02-01"},
		{"tope cero", "B", 0, "2026-02-01"},
		{"tope negativo", "B", -1, "2026-02-01"},
		{"vigencia sin forma de fecha", "B", 1, "ayer"},
		{"vigencia sin ceros", "B", 1, "2026-1-1"},
	}
	for _, c := range casos {
		if err := exec(t, b, altaTope, c.cat, c.tope, c.vigencia, ahora, ahora); err == nil {
			t.Errorf("%s: aceptó la fila", c.nombre)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM tope_monotributo"); n != 2 {
		t.Errorf("filas = %d; quiero 2 (solo las válidas)", n)
	}
}

// RF-11: no hay dos filas de la misma categoría con la misma vigencia; otra vigencia u otra categoría sí.
func TestMigracion0029_Unico(t *testing.T) {
	b := abrir(t)
	debeAndar(t, b, altaTope, "C", 1_000_000_000, "2026-01-01", ahora, ahora)
	if err := exec(t, b, altaTope, "C", 2_000_000_000, "2026-01-01", ahora, ahora); err == nil {
		t.Fatal("aceptó dos topes de la categoría C con la misma vigencia")
	}
	debeAndar(t, b, altaTope, "C", 2_000_000_000, "2027-01-01", ahora, ahora)
	debeAndar(t, b, altaTope, "D", 2_000_000_000, "2026-01-01", ahora, ahora)
	// Se edita (no es tabla de registro).
	debeAndar(t, b, `UPDATE tope_monotributo SET tope_anual_centavos = 1_500_000_000, updated_at = ? WHERE categoria = 'C' AND vigencia_desde = '2026-01-01'`, luego)
}

// RN-02: el acumulado por CUIT y ventana usa el índice parcial, sin recorrer la tabla de comprobantes.
func TestMigracion0029_IndiceUsado(t *testing.T) {
	b := abrir(t)
	filas, err := b.Escritor().QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+fiscalsqlite.ConsultaFacturadoPorCuit, "2025-12-11", "2026-12-11",
		"2025-12-12T03:00:00.000Z", "2026-12-12T03:00:00.000Z")
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var plan []string
	for filas.Next() {
		var id, padre, nada int
		var detalle string
		if err := filas.Scan(&id, &padre, &nada, &detalle); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, detalle)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	todo := strings.Join(plan, " | ")
	if !strings.Contains(todo, "comprobante_fiscal_tope") || !strings.Contains(todo, "comprobante_fiscal_tope_sin_fecha") {
		t.Errorf("el plan no usa los dos índices del acumulado: %s", todo)
	}
	for _, d := range plan {
		// "SCAN c" recorre el resultado ya filtrado de la subconsulta; cualquier otro SCAN sin índice es la tabla entera.
		if strings.HasPrefix(d, "SCAN ") && d != "SCAN c" && !strings.Contains(d, "USING") {
			t.Errorf("el plan recorre una tabla entera: %s", todo)
			break
		}
	}
}
