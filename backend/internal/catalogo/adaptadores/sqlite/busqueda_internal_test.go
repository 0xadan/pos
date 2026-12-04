// Pruebas internas de la búsqueda de la caja sobre el SQL real (revisión F4
// de T-PC1-13, ronda 1, puntos 2, 3 y 5): planes de consulta con las
// constantes y parámetros que se usan, B sin codigo_barra, y el invariante
// del prefiltro LIKE (deja pasar de más, nunca de menos). RF-01, RNF-01.
package sqlite

import (
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func abrirInterno(t *testing.T) *db.Base {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b
}

func planDe(t *testing.T, b *db.Base, consulta string, args ...any) string {
	t.Helper()
	filas, err := b.Lector().QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+consulta, args...)
	if err != nil {
		t.Fatalf("EXPLAIN %s: %v", consulta, err)
	}
	defer filas.Close()
	var detalle []string
	for filas.Next() {
		var id, padre, nada int
		var d string
		if err := filas.Scan(&id, &padre, &nada, &d); err != nil {
			t.Fatal(err)
		}
		detalle = append(detalle, d)
	}
	return strings.Join(detalle, " | ")
}

// RNF-01 (punto 5): EXPLAIN QUERY PLAN de las consultas reales, con los
// mismos parámetros que arma consultaCandidatos.
func TestPlanes_ConsultasReales_RNF01(t *testing.T) {
	b := abrirInterno(t)

	t.Run("B: solo referencia, por el índice parcial, sin codigo_barra (punto 2)", func(t *testing.T) {
		q, args := consultaCandidatos(servicio.FiltroCandidatos{PrefijoReferencia: "779"})
		if strings.Contains(q, "codigo_barra") {
			t.Errorf("la consulta de B mira codigo_barra: %s", q)
		}
		if p := planDe(t, b, q, args...); !strings.Contains(p, "producto_referencia_activo") || strings.Contains(p, "SCAN p") {
			t.Errorf("plan B = %q; quiero SEARCH por producto_referencia_activo", p)
		}
	})

	t.Run("A con dígitos: un IN por la PK de codigo_barra y el EXISTS por producto", func(t *testing.T) {
		q, args := consultaCandidatos(servicio.FiltroCandidatos{Palabras: []string{"779"}, PrefijoReferencia: "779", PrefijoBarra: "779"})
		if n := strings.Count(q, condBarra); n != 1 {
			t.Errorf("el IN de códigos aparece %d veces; quiero 1 (se calcula una vez)", n)
		}
		p := planDe(t, b, q, args...)
		if strings.Contains(p, "SCAN cb") || !strings.Contains(p, "sqlite_autoindex_codigo_barra_1 (codigo>? AND codigo<?)") ||
			!strings.Contains(p, "codigo_barra_producto") {
			t.Errorf("plan A dígitos = %q; quiero rango por la PK y EXISTS por codigo_barra_producto, sin SCAN cb", p)
		}
		if strings.Contains(p, "CORRELATED LIST SUBQUERY") {
			t.Errorf("plan A dígitos = %q; el IN no tiene que ser correlacionado", p)
		}
	})

	t.Run("M y A con letras: sin codigo_barra", func(t *testing.T) {
		q, _ := consultaCandidatos(servicio.FiltroCandidatos{Palabras: []string{"yerba", "mate"}})
		if strings.Contains(q, "codigo_barra") || strings.Contains(q, "referencia GLOB") {
			t.Errorf("búsqueda por palabras con códigos: %s", q)
		}
	})

	t.Run("sin filtro no hay consulta", func(t *testing.T) {
		if q, _ := consultaCandidatos(servicio.FiltroCandidatos{PrefijoReferencia: "7*", PrefijoBarra: "abc"}); q != "" {
			t.Errorf("filtro inválido = %q; quiero vacío", q)
		}
	})

	t.Run("detalle: primer código de unidad por codigo_barra_producto", func(t *testing.T) {
		if p := planDe(t, b, selectResultados+` AND p.id IN (?)`, int64(1)); !strings.Contains(p, "codigo_barra_producto") || strings.Contains(p, "SCAN cb") {
			t.Errorf("plan detalle = %q; quiero codigo_barra_producto", p)
		}
	})
}

// RF-01 RNF-01 (punto 3): el prefiltro LIKE nunca deja afuera lo que el
// filtro exacto en Go encontraría. Para cada dato, toda subcadena de cada
// palabra normalizada (lo que el cajero podría tipear, con o sin acentos)
// tiene que pasar el LIKE contra el dato crudo, en SQLite de verdad.
func TestPrefiltroLike_NuncaDeMenos(t *testing.T) {
	b := abrirInterno(t)
	datos := []string{
		"Jamón Cocido", "JAMÓN CRUDO", "ÑANDÚ Yerba", "Mañanita 500g", "Pingüino", "PINGÜINO",
		"Çedilla ÇA", "Façade", "Crème Brûlée", "ÀÉÎÕÜ äëïö", "Ölmühle", "Yerba\u00a0Mate", "Kelvin \u212A grados",
		"Emoji 🧉 mate", "Pack_x6", "100% natural", `Ruta C:\x\y`, "Ωmega Ψ", "Coca-Cola 2.25L", "Azúcar   Ledesma",
		"a_b%c\\d",
	}
	like := func(dato, patron string) bool {
		t.Helper()
		var ok bool
		if err := b.Lector().QueryRowContext(t.Context(), `SELECT ? LIKE ? ESCAPE '\'`, dato, patron).Scan(&ok); err != nil {
			t.Fatalf("LIKE %q %q: %v", dato, patron, err)
		}
		return ok
	}
	probadas := 0
	for _, dato := range datos {
		normal := dominio.NormalizarTexto(dato)
		for _, palabra := range dominio.Palabras(dato) {
			rs := []rune(palabra)
			for i := range rs {
				for j := i + 1; j <= len(rs); j++ {
					w := string(rs[i:j])
					if !dominio.CoincideTodas([]string{w}, normal) {
						t.Fatalf("armado: %q no está en %q", w, normal)
					}
					if p := patronLike(w); !like(dato, p) {
						t.Errorf("prefiltro pierde: %q (patrón %q) no pasa contra %q", w, p, dato)
					}
					probadas++
				}
			}
		}
	}
	if probadas < 500 {
		t.Errorf("solo %d subcadenas probadas", probadas)
	}
	// Lo tipeado con acentos o mayúsculas se normaliza antes (Palabras).
	for _, c := range []struct{ tipeado, dato string }{
		{"JAMÓN", "Jamon"}, {"ñandu", "ÑANDÚ"}, {"PINGÜINO", "pinguino"}, {"façade", "FACADE"},
	} {
		for _, w := range dominio.Palabras(c.tipeado) {
			if !like(c.dato, patronLike(w)) {
				t.Errorf("%q tipeado no pasa contra %q", c.tipeado, c.dato)
			}
		}
	}
	// Los comodines del usuario se escapan: no matchean cualquier cosa.
	for _, c := range []struct{ palabra, dato string }{
		{"%", "sin porcentaje"}, {"_", "sin guion bajo"}, {`\`, "sin barra"}, {"a%c", "abc"}, {"a_c", "abc"},
	} {
		if like(c.dato, patronLike(c.palabra)) {
			t.Errorf("%q pasa contra %q; el comodín tenía que escaparse", c.palabra, c.dato)
		}
	}
	if like("Yerba Mate", patronLike("zzz")) {
		t.Error("zzz pasa contra Yerba Mate")
	}
}
