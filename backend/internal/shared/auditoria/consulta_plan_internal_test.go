// I3 de RENDIMIENTO-PC-6 (H10 de la auditoría de PC-6, T-PC6-06): el tablero de
// auditoría (RF-46, RN-21, HU-15 @PC-6) sobre un período viejo no recorre toda
// la tabla de atrás para adelante; busca por el índice de fecha_hora. RNF-01.
package auditoria

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func planDe(t *testing.T, b *db.Base, consulta string, args ...any) string {
	t.Helper()
	filas, err := b.Lector().QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+consulta, args...)
	if err != nil {
		t.Fatalf("EXPLAIN %s: %v", consulta, err)
	}
	defer func() { _ = filas.Close() }()
	var detalle []string
	for filas.Next() {
		var id, padre, nada int
		var d string
		if err := filas.Scan(&id, &padre, &nada, &d); err != nil {
			t.Fatal(err)
		}
		detalle = append(detalle, d)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	return strings.Join(detalle, " | ")
}

func abrirPlan(t *testing.T) *db.Base {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b
}

var (
	desdePlan = time.Date(2024, 3, 1, 3, 0, 0, 0, time.UTC)
	hastaPlan = desdePlan.AddDate(0, 0, 7)
	casosPlan = map[string]FiltroConsulta{
		"solo período":           {Desde: desdePlan, Hasta: hastaPlan, Limite: 50},
		"con acción":             {Desde: desdePlan, Hasta: hastaPlan, Accion: "ANULAR_VENTA", Limite: 50},
		"con usuario":            {Desde: desdePlan, Hasta: hastaPlan, UsuarioID: 1, Limite: 50},
		"página siguiente":       {Desde: desdePlan, Hasta: hastaPlan, AntesDe: 1000, Limite: 50},
		"todos los filtros":      {Desde: desdePlan, Hasta: hastaPlan, Accion: "ANULAR_VENTA", UsuarioID: 1, AntesDe: 1000, Limite: 50},
		"período de un solo día": {Desde: desdePlan, Hasta: desdePlan.AddDate(0, 0, 1), Limite: 1},
	}
)

// RNF-01, RF-46: los dos planes que arma consultaSQL, con cualquier combinación
// de filtros. Por índice: SEARCH por el rango de log_auditoria_fecha, sin SCAN.
// Por rowid: el recorrido de siempre (SCAN a o rango de rowid), sin el índice
// y sin TEMP B-TREE (corta al juntar el límite).
func TestPlan_ConsultaPorIndiceDeFecha_I3(t *testing.T) {
	b := abrirPlan(t)
	for nombre, f := range casosPlan {
		t.Run(nombre, func(t *testing.T) {
			q, args := consultaSQL(f, true)
			p := planDe(t, b, q, args...)
			if !strings.Contains(p, "SEARCH a USING INDEX log_auditoria_fecha (fecha_hora>? AND fecha_hora<?)") ||
				strings.Contains(p, "SCAN a") {
				t.Errorf("plan por índice = %q; quiero SEARCH a por log_auditoria_fecha (rango de fecha), sin SCAN a", p)
			}
			q, args = consultaSQL(f, false)
			p = planDe(t, b, q, args...)
			if strings.Contains(p, "log_auditoria_fecha") || strings.Contains(p, "TEMP B-TREE") {
				t.Errorf("plan por rowid = %q; quiero el recorrido por rowid, sin el índice de fecha ni orden aparte", p)
			}
		})
	}
}

// sembrar agrega n filas desde inicio, una cada paso, en una sola sentencia.
func sembrar(t *testing.T, b *db.Base, inicio time.Time, paso time.Duration, n int) {
	t.Helper()
	w := b.Escritor()
	if _, err := w.ExecContext(t.Context(), `INSERT OR IGNORE INTO usuario (id, nombre, rol, created_at, updated_at)
		VALUES (1, 'Dueño', 'DUENO', ?, ?)`, db.Fecha(inicio), db.Fecha(inicio)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.ExecContext(t.Context(), `WITH RECURSIVE n(i) AS (SELECT 0 UNION ALL SELECT i+1 FROM n WHERE i < ?)
		INSERT INTO log_auditoria (usuario_id, dispositivo_id, accion, entidad, fecha_hora, created_at)
		SELECT 1, (SELECT min(id) FROM dispositivo), CASE i % 3 WHEN 0 THEN 'ANULAR_VENTA' ELSE 'CAJON_ABIERTO' END, 'venta',
			strftime('%Y-%m-%dT%H:%M:%fZ', ?, '+' || (i * ?) || ' seconds'),
			strftime('%Y-%m-%dT%H:%M:%fZ', ?, '+' || (i * ?) || ' seconds') FROM n`,
		n-1, inicio.Format("2006-01-02 15:04:05"), int(paso/time.Second), inicio.Format("2006-01-02 15:04:05"), int(paso/time.Second)); err != nil {
		t.Fatal(err)
	}
}

// RNF-01: el índice se usa solo cuando el período tiene menos filas que el
// tope y las posteriores superan costoRelativoOrden veces las del período
// (período viejo). Un período reciente o ancho sigue por rowid (I3: con el
// índice, un año costaba 0,5 s; por rowid, un período viejo de 4.900 filas, 0,25 s).
func TestUsarIndiceFecha_I3(t *testing.T) {
	b := abrirPlan(t)
	inicio := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	// 20.000 filas, una cada 30 minutos (48 por día): del 2024-01-01 al 2025-02-21.
	const total = 20000
	sembrar(t, b, inicio, 30*time.Minute, total)
	fila := func(i int) time.Time { return inicio.Add(time.Duration(i) * 30 * time.Minute) }
	casos := []struct {
		nombre       string
		desde, hasta time.Time
		quiero       bool
	}{
		{"semana vieja (336 filas, 19.300 posteriores)", fila(0).AddDate(0, 0, 7), fila(0).AddDate(0, 0, 14), true},
		{"período viejo vacío", inicio.AddDate(-1, 0, 0), inicio.AddDate(-1, 0, 7), true},
		{"semana reciente (sin posteriores)", fila(total).AddDate(0, 0, -7), fila(total).AddDate(0, 0, 1), false},
		{"período viejo de 2.000 filas (16.000 posteriores, justo más de 8 veces)", fila(1999), fila(3999), true},
		{"período viejo de 2.000 filas con 16.000 posteriores (8 veces justas: no alcanza)", fila(2000), fila(4000), false},
		{"período viejo de 2.001 filas con 15.999 posteriores", fila(2000), fila(4001), false},
		{"período de 10.000 filas (el tope)", fila(0), fila(10000), false},
		{"período de 9.999 filas sin 8 veces posteriores", fila(1), fila(10000), false},
		{"todo el rango", inicio, fila(total).AddDate(0, 0, 1), false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var got bool
			err := b.EnLectura(t.Context(), func(tx db.Ejecutor) error {
				var err error
				got, err = usarIndiceFecha(t.Context(), tx, FiltroConsulta{Desde: c.desde, Hasta: c.hasta, Limite: 50})
				return err
			})
			if err != nil || got != c.quiero {
				t.Errorf("usarIndiceFecha = %v, %v; quiero %v", got, err, c.quiero)
			}
		})
	}
}

// RF-46: los dos planes devuelven exactamente las mismas filas y en el mismo
// orden (id descendente), también con fechas que no siguen al id (reloj
// corregido, RNF-15) y con cada filtro y página.
func TestConsultaSQL_MismasFilasConLosDosPlanes_I3(t *testing.T) {
	b := abrirPlan(t)
	inicio := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	sembrar(t, b, inicio, time.Hour, 600)
	sembrar(t, b, inicio.AddDate(0, 0, 3), 30*time.Minute, 300) // reloj corrido: ids nuevos con fechas viejas
	leer := func(f FiltroConsulta, porIndice bool) []int64 {
		t.Helper()
		q, args := consultaSQL(f, porIndice)
		filas, err := b.Lector().QueryContext(t.Context(), q, args...)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = filas.Close() }()
		var out []int64
		for filas.Next() {
			var id int64
			var nada any
			dest := []any{&id}
			for range 11 {
				dest = append(dest, &nada)
			}
			if err := filas.Scan(dest...); err != nil {
				t.Fatal(err)
			}
			out = append(out, id)
		}
		if err := filas.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}
	desde, hasta := inicio.AddDate(0, 0, 4), inicio.AddDate(0, 0, 9)
	filtros := []FiltroConsulta{
		{Desde: desde, Hasta: hasta, Limite: 20},
		{Desde: desde, Hasta: hasta, Limite: 500},
		{Desde: desde, Hasta: hasta, Accion: "ANULAR_VENTA", Limite: 20},
		{Desde: desde, Hasta: hasta, UsuarioID: 1, AntesDe: 700, Limite: 20},
		{Desde: desde, Hasta: hasta, Accion: "CAJON_ABIERTO", AntesDe: 650, Limite: 7},
	}
	for i, f := range filtros {
		porIndice, porRowid := leer(f, true), leer(f, false)
		if len(porRowid) == 0 || !reflect.DeepEqual(porIndice, porRowid) {
			t.Errorf("filtro %d: por índice %v, por rowid %v; quiero las mismas filas (y alguna)", i, porIndice, porRowid)
		}
	}
}
