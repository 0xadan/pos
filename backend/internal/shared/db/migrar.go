package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strconv"
	"strings"

	"pos/backend/internal/shared/reloj"
)

// Errores de Migrar.
var (
	// ErrMigracionInvalida: nombre fuera de NNNN_nombre.sql, repetida o con huecos desde 0001.
	ErrMigracionInvalida = errors.New("migración inválida")
	// ErrMigracionAlterada: cambió el contenido de una migración ya aplicada.
	ErrMigracionAlterada = errors.New("una migración ya aplicada cambió")
	// ErrBaseMasNueva: la base tiene migraciones que este programa no conoce.
	ErrBaseMasNueva = errors.New("la base es más nueva que el programa")
)

// nombreMigracion: 4 dígitos, _, minúsculas, dígitos y _ (sin _ al final), .sql.
var nombreMigracion = regexp.MustCompile(`^(\d{4})_[a-z0-9_]*[a-z0-9]\.sql$`)

const crearControl = `CREATE TABLE IF NOT EXISTS schema_migraciones (
	version     INTEGER PRIMARY KEY,
	nombre      TEXT NOT NULL,
	checksum    TEXT NOT NULL,
	aplicada_en TEXT NOT NULL CHECK (aplicada_en GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z')
) STRICT`

type archivoMigracion struct {
	version   int
	nombre    string
	contenido []byte
	checksum  string
}

// Migrar aplica en orden, una sola vez y cada una en su transacción, los
// archivos .sql de la raíz de archivos. Registra cada una en schema_migraciones.
// Antes de aplicar nada valida los nombres y que las ya aplicadas no hayan
// cambiado ni sean más que las conocidas.
func Migrar(ctx context.Context, escritor *sql.DB, archivos fs.FS) error {
	conocidas, err := leerMigraciones(archivos)
	if err != nil {
		return err
	}
	if _, err := escritor.ExecContext(ctx, crearControl); err != nil {
		return fmt.Errorf("crear schema_migraciones: %w", err)
	}

	aplicadas, err := leerAplicadas(ctx, escritor)
	if err != nil {
		return err
	}
	for _, a := range aplicadas {
		if a.version > len(conocidas) {
			return fmt.Errorf("%w: tiene aplicada la %04d (%s) y el programa conoce hasta la %04d",
				ErrBaseMasNueva, a.version, a.nombre, len(conocidas))
		}
		c := conocidas[a.version-1]
		if a.nombre != c.nombre || a.checksum != c.checksum {
			return fmt.Errorf("%w: %s (aplicada como %s)", ErrMigracionAlterada, c.nombre, a.nombre)
		}
	}

	for _, m := range conocidas[len(aplicadas):] {
		err := enTransaccion(ctx, escritor, func(tx Ejecutor) error {
			if _, err := tx.ExecContext(ctx, string(m.contenido)); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx,
				"INSERT INTO schema_migraciones (version, nombre, checksum, aplicada_en) VALUES (?, ?, ?, ?)",
				m.version, m.nombre, m.checksum, Fecha(reloj.Sistema{}.Ahora()))
			return err
		})
		if err != nil {
			return fmt.Errorf("aplicar la migración %s: %w", m.nombre, err)
		}
	}
	return nil
}

// leerMigraciones lista los .sql de la raíz, valida nombres y numeración
// (desde 0001, sin huecos ni repetidas) y calcula los checksums.
func leerMigraciones(archivos fs.FS) ([]archivoMigracion, error) {
	entradas, err := fs.ReadDir(archivos, ".")
	if err != nil {
		return nil, fmt.Errorf("leer las migraciones: %w", err)
	}
	var ms []archivoMigracion
	for _, e := range entradas {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		g := nombreMigracion.FindStringSubmatch(e.Name())
		if g == nil {
			return nil, fmt.Errorf("%w: el nombre %q no es NNNN_nombre.sql", ErrMigracionInvalida, e.Name())
		}
		v, _ := strconv.Atoi(g[1])
		contenido, err := fs.ReadFile(archivos, e.Name())
		if err != nil {
			return nil, fmt.Errorf("leer la migración %s: %w", e.Name(), err)
		}
		h := sha256.Sum256(contenido)
		ms = append(ms, archivoMigracion{version: v, nombre: e.Name(), contenido: contenido, checksum: hex.EncodeToString(h[:])})
	}
	// fs.ReadDir devuelve ordenado por nombre; con 4 dígitos fijos, es por número.
	for i, m := range ms {
		if m.version != i+1 {
			return nil, fmt.Errorf("%w: %s; se esperaba el número %04d (desde 0001, sin huecos ni repetidas)",
				ErrMigracionInvalida, m.nombre, i+1)
		}
	}
	return ms, nil
}

type migracionAplicada struct {
	version          int
	nombre, checksum string
}

func leerAplicadas(ctx context.Context, e Ejecutor) ([]migracionAplicada, error) {
	filas, err := e.QueryContext(ctx, "SELECT version, nombre, checksum FROM schema_migraciones ORDER BY version")
	if err != nil {
		return nil, fmt.Errorf("leer schema_migraciones: %w", err)
	}
	defer filas.Close()
	var as []migracionAplicada
	for filas.Next() {
		var a migracionAplicada
		if err := filas.Scan(&a.version, &a.nombre, &a.checksum); err != nil {
			return nil, fmt.Errorf("leer schema_migraciones: %w", err)
		}
		if a.version != len(as)+1 {
			return nil, fmt.Errorf("%w: schema_migraciones salta a la versión %d", ErrMigracionAlterada, a.version)
		}
		as = append(as, a)
	}
	if err := filas.Err(); err != nil {
		return nil, fmt.Errorf("leer schema_migraciones: %w", err)
	}
	return as, nil
}
