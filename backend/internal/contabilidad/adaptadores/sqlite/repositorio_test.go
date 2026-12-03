// RF-20 (un solo turno abierto, decisión 9): el adaptador traduce el rechazo
// de caja_turno_sin_reemplazo (0005) a dominio.ErrTurnoAbierto comparando
// contra el mensaje del RAISE, no contra el texto del driver. T-PC1-09 F4 r1.
package sqlite_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func TestInsertarTurno_SegundoAbiertoEsErrTurnoAbierto(t *testing.T) {
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	const ahora = "2026-12-02T00:30:00.000Z"
	r, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO usuario
		(nombre, rol, intentos_fallidos, activo, created_at, updated_at) VALUES ('Ana', 'DUENO', 0, 1, ?, ?)`, ahora, ahora)
	if err != nil {
		t.Fatal(err)
	}
	usuario, _ := r.LastInsertId()
	var caja int64
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}

	repo := sqlite.NuevoRepositorio(b)
	turno := dominio.Turno{Estado: dominio.EstadoAbierto, FondoFijoCentavos: 2_000_000,
		Apertura: time.Date(2026, 12, 2, 0, 30, 0, 0, time.UTC)}
	if _, err := repo.InsertarTurno(t.Context(), b.Escritor(), usuario, caja, turno); err != nil {
		t.Fatalf("primer turno: %v", err)
	}
	turno.Apertura = turno.Apertura.Add(time.Hour)
	_, err = repo.InsertarTurno(t.Context(), b.Escritor(), usuario, caja, turno)
	if !errors.Is(err, dominio.ErrTurnoAbierto) {
		t.Fatalf("segundo turno: err = %v; quiero dominio.ErrTurnoAbierto", err)
	}
}
