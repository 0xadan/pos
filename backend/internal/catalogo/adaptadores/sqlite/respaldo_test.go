// Respaldo de unicidad del adaptador (traducirUnico, plan T-PC1-05 "Reglas
// del servicio": los índices únicos de la base son el respaldo de lo que
// revisa el servicio). Si el servicio no lo frenó, la base devuelve el error
// de dominio, no el de SQLite. RF-34, RF-66. T-PC1-05 (b), revisión b.
package sqlite_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/sqlite"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/migrations"
)

var ahora = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

func abrir(t *testing.T) (*db.Base, *sqlite.Repositorio) {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b, sqlite.NuevoRepositorio(b)
}

// RF-34: un código repetido (PK de codigo_barra) da ErrCodigoBarraRepetido.
func TestRespaldo_CodigoRepetido_RF34(t *testing.T) {
	b, repo := abrir(t)
	ctx := t.Context()
	var cat int64
	if err := b.Lector().QueryRowContext(ctx, "SELECT id FROM categoria ORDER BY id LIMIT 1").Scan(&cat); err != nil {
		t.Fatal(err)
	}
	precio := dinero.Centavos(450000)
	pid, err := repo.InsertarProducto(ctx, b.Escritor(), dominio.Producto{
		DatosProducto: dominio.DatosProducto{Nombre: "Yerba", CategoriaID: cat, Tipo: dominio.TipoNormal,
			PrecioVentaCentavos: &precio},
		PrecioActualizadoEn: ahora, Activo: true, CreatedAt: ahora, UpdatedAt: ahora,
	})
	if err != nil {
		t.Fatal(err)
	}
	c := dominio.CodigoBarra{Codigo: "7790387000013", ProductoID: pid,
		DatosCodigoBarra: dominio.DatosCodigoBarra{UnidadesPorPack: 1}, CreatedAt: ahora, UpdatedAt: ahora}
	if err := repo.InsertarCodigo(ctx, b.Escritor(), c); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertarCodigo(ctx, b.Escritor(), c); !errors.Is(err, dominio.ErrCodigoBarraRepetido) {
		t.Errorf("código repetido = %v; quiero ErrCodigoBarraRepetido", err)
	}
}

// RF-66 criterio 19: nombre de proveedor repetido entre activos (índice
// NOCASE) da ErrNombreRepetido.
func TestRespaldo_ProveedorRepetido_RF66(t *testing.T) {
	b, repo := abrir(t)
	ctx := t.Context()
	if _, err := repo.InsertarProveedor(ctx, b.Escritor(), dominio.DatosProveedor{Nombre: "Distribuidora Sur"}, ahora); err != nil {
		t.Fatal(err)
	}
	_, err := repo.InsertarProveedor(ctx, b.Escritor(), dominio.DatosProveedor{Nombre: "DISTRIBUIDORA SUR"}, ahora)
	if !errors.Is(err, dominio.ErrNombreRepetido) {
		t.Errorf("alta repetida = %v; quiero ErrNombreRepetido", err)
	}
	id, err := repo.InsertarProveedor(ctx, b.Escritor(), dominio.DatosProveedor{Nombre: "Ñandú Lácteos"}, ahora)
	if err != nil {
		t.Fatal(err)
	}
	err = repo.ActualizarProveedor(ctx, b.Escritor(), id, dominio.DatosProveedor{Nombre: "distribuidora sur"}, ahora)
	if !errors.Is(err, dominio.ErrNombreRepetido) {
		t.Errorf("modificación repetida = %v; quiero ErrNombreRepetido", err)
	}
}
