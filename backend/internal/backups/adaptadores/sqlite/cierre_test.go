package sqlite_test

import (
	"errors"
	"testing"

	bsqlite "pos/backend/internal/backups/adaptadores/sqlite"
	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/db"
)

// RF-25 (revision T-PC4-03, hallazgo 2): los UPDATE de cierre exigen una fila en
// el estado esperado; si no, devuelven error y no cambian nada.
func TestRepositorio_CierreExigeEstadoEsperado(t *testing.T) {
	e := nuevaBD(t)
	bk := e.backupCreado(7)
	e.cola(bk, "PENDIENTE") // no esta SUBIENDO
	repo := bsqlite.NuevoRepositorio()

	for nombre, f := range map[string]func(q db.Ejecutor) error{
		"MarcarSubido": func(q db.Ejecutor) error { return repo.MarcarSubido(e.t.Context(), q, bk, ahora) },
		"ProgramarReintento": func(q db.Ejecutor) error {
			return repo.ProgramarReintento(e.t.Context(), q, bk, ahora, "sin_red", ahora)
		},
		"MarcarError":        func(q db.Ejecutor) error { return repo.MarcarError(e.t.Context(), q, bk, "rechazado", ahora) },
		"SoltarSinGastar":    func(q db.Ejecutor) error { return repo.SoltarSinGastar(e.t.Context(), q, bk, ahora) },
		"GuardarDriveFileID": func(q db.Ejecutor) error { return repo.GuardarDriveFileID(e.t.Context(), q, bk, "id-a", ahora) },
	} {
		if err := f(e.base.Escritor()); !errors.Is(err, dominio.ErrSubidaCambio) {
			t.Errorf("%s sobre una fila PENDIENTE = %v; quiero ErrSubidaCambio", nombre, err)
		}
	}
	if n := e.contar("SELECT count(*) FROM backup_subida WHERE estado = 'PENDIENTE' AND intentos = 0 AND drive_file_id IS NULL"); n != 1 {
		t.Errorf("la fila cambio igual (%d coinciden)", n)
	}
}
