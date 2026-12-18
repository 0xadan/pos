// RF-15 CP-76, 7.2 (T-PC6-21, tanda 2, migración 0059_modelo_etiqueta, número
// provisorio): tabla modelo_etiqueta con la clásica sembrada, topes y triggers
// (sin DELETE, campos inmutables, un solo predeterminado, nombre único entre activos).
package migrations_test

import (
	"fmt"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
)

const insModelo = `INSERT INTO modelo_etiqueta
	(nombre, svg, alto_px, para_pesables, predeterminado, activo, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

const svgMin = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 200"></svg>`

// subir inserta un modelo subido (activo, no predeterminado).
func subirModelo(t *testing.T, b *db.Base, nombre string) (int64, error) {
	t.Helper()
	r, err := b.Escritor().ExecContext(t.Context(), insModelo, nombre, svgMin, 200, 0, 0, 1, ahora, ahora)
	if err != nil {
		return 0, err
	}
	id, _ := r.LastInsertId()
	return id, nil
}

func debeFallarModelo(t *testing.T, b *db.Base, q string, args ...any) {
	t.Helper()
	if _, err := b.Escritor().ExecContext(t.Context(), q, args...); err == nil {
		t.Errorf("%s con %v: andó; quiero que la base lo rechace", q, args)
	}
}

// RF-15 CP-76: la clásica viene sembrada (id 1, svg NULL, pesables, predeterminada).
func TestModeloEtiqueta_Semilla(t *testing.T) {
	b := abrir(t)
	var (
		id, pes, pred, act int64
		nombre             string
		svg, alto          any
	)
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT id, nombre, svg, alto_px, para_pesables, predeterminado, activo FROM modelo_etiqueta").
		Scan(&id, &nombre, &svg, &alto, &pes, &pred, &act); err != nil {
		t.Fatalf("la tabla modelo_etiqueta no tiene exactamente la clásica: %v", err)
	}
	if id != 1 || nombre != "Etiqueta clásica" || svg != nil || alto != nil || pes != 1 || pred != 1 || act != 1 {
		t.Errorf("semilla = %d %q svg=%v alto=%v pes=%d pred=%d act=%d; quiero 1 «Etiqueta clásica» NULL NULL 1 1 1",
			id, nombre, svg, alto, pes, pred, act)
	}
}

// RF-15 CP-76 (7.2): CHECKs de la tabla.
func TestModeloEtiqueta_Checks(t *testing.T) {
	b := abrir(t)
	grande := strings.Repeat("x", 262_145)
	casos := map[string][]any{
		"nombre vacío":            {"", svgMin, 200, 0, 0, 1, ahora, ahora},
		"nombre de 61":            {strings.Repeat("n", 61), svgMin, 200, 0, 0, 1, ahora, ahora},
		"svg sin alto":            {"A", svgMin, nil, 0, 0, 1, ahora, ahora},
		"alto sin svg":            {"A", nil, 200, 0, 0, 1, ahora, ahora},
		"alto 0":                  {"A", svgMin, 0, 0, 0, 1, ahora, ahora},
		"alto 4001":               {"A", svgMin, 4001, 0, 0, 1, ahora, ahora},
		"svg de más de 256 KiB":   {"A", grande, 200, 0, 0, 1, ahora, ahora},
		"booleano 2":              {"A", svgMin, 200, 2, 0, 1, ahora, ahora},
		"predeterminado inactivo": {"A", svgMin, 200, 0, 1, 0, ahora, ahora},
		"fecha mal formada":       {"A", svgMin, 200, 0, 0, 1, "ayer", ahora},
	}
	for nombre, args := range casos {
		t.Run(nombre, func(t *testing.T) { debeFallarModelo(t, b, insModelo, args...) })
	}
	if _, err := subirModelo(t, b, "Bueno"); err != nil {
		t.Fatalf("un modelo válido tiene que entrar: %v", err)
	}
	// 4000 y 262144 bytes entran.
	debeAndar(t, b, insModelo, "Alto 4000", svgMin, 4000, 0, 0, 1, ahora, ahora)
	debeAndar(t, b, insModelo, "Justo 256K", strings.Repeat("x", 262_144), 200, 0, 0, 1, ahora, ahora)
}

// RF-15 CP-76 (7.2): una sola clásica, un solo predeterminado, nombre único entre activos (sin distinguir mayúsculas).
func TestModeloEtiqueta_Unicidad(t *testing.T) {
	b := abrir(t)
	debeFallarModelo(t, b, insModelo, "Otra clásica", nil, nil, 1, 0, 1, ahora, ahora)
	debeFallarModelo(t, b, insModelo, "Con predeterminado", svgMin, 200, 0, 1, 1, ahora, ahora) // ya hay uno (la clásica)

	debeAndar(t, b, insModelo, "Góndola chica", svgMin, 200, 0, 0, 1, ahora, ahora)
	debeFallarModelo(t, b, insModelo, "góndola chica", svgMin, 200, 0, 0, 1, ahora, ahora)
	debeFallarModelo(t, b, insModelo, "ETIQUETA CLÁSICA", svgMin, 200, 0, 0, 1, ahora, ahora)

	// Un nombre dado de baja se puede volver a usar.
	debeAndar(t, b, "UPDATE modelo_etiqueta SET activo = 0, updated_at = ? WHERE nombre = 'Góndola chica'", ahora)
	debeAndar(t, b, insModelo, "Góndola chica", svgMin, 200, 0, 0, 1, ahora, ahora)

	// Cambiar el predeterminado: primero se baja el actual.
	id := debeAndar(t, b, insModelo, "Nuevo favorito", svgMin, 200, 0, 0, 1, ahora, ahora)
	debeFallarModelo(t, b, "UPDATE modelo_etiqueta SET predeterminado = 1 WHERE id = ?", id)
	debeAndar(t, b, "UPDATE modelo_etiqueta SET predeterminado = 0 WHERE id = 1")
	debeAndar(t, b, "UPDATE modelo_etiqueta SET predeterminado = 1 WHERE id = ?", id)
	if n := contar(t, b, "SELECT count(*) FROM modelo_etiqueta WHERE predeterminado = 1"); n != 1 {
		t.Errorf("predeterminados = %d; quiero 1", n)
	}
}

// RF-15 CP-76 (7.2) D5: sin DELETE, campos inmutables, la clásica no se da de baja, baja es final.
func TestModeloEtiqueta_Triggers(t *testing.T) {
	b := abrir(t)
	id := debeAndar(t, b, insModelo, "Mío", svgMin, 200, 1, 0, 1, ahora, ahora)

	debeFallarModelo(t, b, "DELETE FROM modelo_etiqueta WHERE id = ?", id)
	debeFallarModelo(t, b, "DELETE FROM modelo_etiqueta WHERE id = 1")
	for _, set := range []string{
		"nombre = 'Otro'", "svg = '" + svgMin + " '", "alto_px = 201", "para_pesables = 0", "created_at = '2026-01-01T00:00:00.000Z'",
	} {
		debeFallarModelo(t, b, "UPDATE modelo_etiqueta SET "+set+" WHERE id = ?", id)
	}
	debeFallarModelo(t, b, "UPDATE modelo_etiqueta SET nombre = 'Otra' WHERE id = 1")
	debeFallarModelo(t, b, "UPDATE modelo_etiqueta SET activo = 0 WHERE id = 1")

	debeAndar(t, b, "UPDATE modelo_etiqueta SET activo = 0, updated_at = ? WHERE id = ?", ahora, id)
	debeFallarModelo(t, b, "UPDATE modelo_etiqueta SET activo = 1 WHERE id = ?", id)
	// Un dado de baja no puede ser predeterminado.
	debeFallarModelo(t, b, "UPDATE modelo_etiqueta SET predeterminado = 1 WHERE id = ?", id)
}

// RF-15 CP-76 D6: respaldo del tope de 20 modelos activos subidos (la clásica no cuenta).
func TestModeloEtiqueta_TopeDe20Activos(t *testing.T) {
	b := abrir(t)
	for i := 1; i <= 20; i++ {
		if _, err := subirModelo(t, b, fmt.Sprintf("Modelo %02d", i)); err != nil {
			t.Fatalf("el modelo %d tiene que entrar: %v", i, err)
		}
	}
	if _, err := subirModelo(t, b, "Modelo 21"); err == nil {
		t.Errorf("el modelo 21 entró; quiero que la base lo rechace")
	}
	// Dar de baja uno libera un lugar.
	debeAndar(t, b, "UPDATE modelo_etiqueta SET activo = 0, updated_at = ? WHERE nombre = 'Modelo 01'", ahora)
	if _, err := subirModelo(t, b, "Modelo 21"); err != nil {
		t.Errorf("tras una baja, el modelo 21 tiene que entrar: %v", err)
	}
}

// RF-15 CP-76 D1: cola_etiqueta no cambia (sin columnas nuevas) y sigue andando.
func TestModeloEtiqueta_ColaSinCambios(t *testing.T) {
	b := abrir(t)
	filas, err := b.Escritor().QueryContext(t.Context(), "SELECT name FROM pragma_table_info('cola_etiqueta') ORDER BY cid")
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var cols []string
	for filas.Next() {
		var c string
		if err := filas.Scan(&c); err != nil {
			t.Fatal(err)
		}
		cols = append(cols, c)
	}
	for _, c := range cols {
		if strings.Contains(c, "modelo") || strings.Contains(c, "png") || strings.Contains(c, "imagen") {
			t.Errorf("cola_etiqueta tiene la columna %q; D1 pide no agregar columnas", c)
		}
	}
}
