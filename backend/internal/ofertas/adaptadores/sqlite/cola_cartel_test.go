package sqlite_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/ofertas/adaptadores/sqlite"
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// B-054, ADR 0068: el tope de la base (20 pendientes) sigue dando cola_llena.
func TestInsertarCartel_ColaLlena(t *testing.T) {
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	repo := sqlite.NuevoRepositorio(b)
	ahora := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	insertar := func(i int) error {
		_, err := repo.InsertarCartel(t.Context(), b.Escritor(), servicio.NuevaFilaCartel{
			Version: "0123456789abcdef", Descripcion: "Cartel", Copias: 1, AltoPx: 10,
			Huella: fmt.Sprintf("%064d", i), Imagen: []byte{1},
		}, ahora)
		return err
	}
	for i := range 20 {
		if err := insertar(i); err != nil {
			t.Fatal(err)
		}
	}
	var e *dominio.Error
	if err := insertar(20); !errors.As(err, &e) || e.Codigo != dominio.CodigoColaLlena {
		t.Errorf("21.º cartel = %v; quiero cola_llena", err)
	}
}
