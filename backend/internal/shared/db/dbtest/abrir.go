package dbtest

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// migrada devuelve los bytes de una base recién creada con todas las migraciones. Las aplica una sola vez por
// proceso de prueba (un paquete): hacerlo en cada prueba se llevaba nueve décimas partes del tiempo de la suite.
var migrada = sync.OnceValues(func() ([]byte, error) {
	dir, err := os.MkdirTemp("", "pos-dbtest-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	ruta := filepath.Join(dir, "pos.db")
	b, err := db.Abrir(context.Background(), ruta, migrations.Archivos)
	if err != nil {
		return nil, err
	}
	// Cerrar pasa el -wal a pos.db: el archivo solo tiene la base entera.
	if err := b.Cerrar(); err != nil {
		return nil, err
	}
	return os.ReadFile(ruta)
})

// Sembrar deja en ruta una base con todas las migraciones aplicadas y sin datos cargados. Si el archivo ya existe,
// devuelve un error y no lo toca.
func Sembrar(ctx context.Context, ruta string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	datos, err := migrada()
	if err != nil {
		return fmt.Errorf("preparar la base de prueba: %w", err)
	}
	f, err := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(datos)
	return errors.Join(err, f.Close())
}

// Abrir hace lo mismo que db.Abrir(ctx, ruta, migrations.Archivos), pero una base nueva sale de una copia ya migrada.
// db.Abrir corre igual sobre la copia: revisa permisos, PRAGMAs y checksums. Las pruebas de las migraciones
// mismas y del primer arranque usan db.Abrir directo.
func Abrir(ctx context.Context, ruta string) (*db.Base, error) {
	if err := Sembrar(ctx, ruta); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	return db.Abrir(ctx, ruta, migrations.Archivos)
}
