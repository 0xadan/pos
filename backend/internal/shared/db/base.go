// Package db maneja la base SQLite local del POS (10.1, RNF-14): una conexión
// de escritura, un pool de lectura, transacciones, fechas y migraciones.
package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"syscall"

	_ "modernc.org/sqlite" // driver "sqlite", sin CGO
)

// ErrPermisos: el archivo de la base (o su -wal o -shm) tiene permisos más
// abiertos que 0600 o es de otro usuario.
var ErrPermisos = errors.New("la base de datos tiene permisos o dueño inseguros")

// uidDe es la costura del dueño (uid) de pos.db, -wal y -shm (T-PC1-04, P1):
// las pruebas la reemplazan para simular un dueño ajeno sin ser root.
var uidDe = func(info fs.FileInfo) int {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return int(st.Uid)
	}
	return -1
}

// lectoras es el tamaño del pool de lectura.
const lectoras = 4

// Parámetros del DSN. Los PRAGMAs se aplican en cada conexión nueva.
const (
	pragmasComunes = "_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)"
	dsnEscritor    = "_pragma=journal_mode(WAL)&" + pragmasComunes +
		"&_pragma=synchronous(FULL)&_pragma=recursive_triggers(ON)&_txlock=immediate"
	dsnLector = "mode=ro&" + pragmasComunes + "&_pragma=query_only(1)"
)

// Valores que tienen que quedar en cada conexión (se verifican al abrir).
var (
	pragmasEscritor = map[string]string{
		"journal_mode":       "wal",
		"foreign_keys":       "1",
		"synchronous":        "2",
		"busy_timeout":       "5000",
		"recursive_triggers": "1",
		"query_only":         "0",
	}
	pragmasLector = map[string]string{
		"journal_mode": "wal",
		"foreign_keys": "1",
		"busy_timeout": "5000",
		"query_only":   "1",
	}
)

// Base agrupa la conexión de escritura y el pool de lectura.
type Base struct {
	escritor *sql.DB
	lector   *sql.DB
}

// Abrir abre (o crea con 0600) la base en ruta, verifica los PRAGMAs y aplica
// las migraciones de migraciones. No crea carpetas.
func Abrir(ctx context.Context, ruta string, migraciones fs.FS) (*Base, error) {
	if err := prepararArchivo(ruta); err != nil {
		return nil, err
	}
	return abrirBase(ctx, ruta, migraciones, true)
}

// AbrirExistenteSinMigrar abre una base existente en ruta verificando que el
// archivo exista, que pos.db, -wal y -shm pertenezcan al usuario del proceso
// con permisos 0600 (sin bits para grupo ni otros) y que los PRAGMAs queden
// aplicados, sin correr Migrar. No crea archivos ni carpetas.
func AbrirExistenteSinMigrar(ctx context.Context, ruta string) (*Base, error) {
	if err := revisarArchivo(ruta, false); err != nil {
		return nil, err
	}
	for _, r := range []string{ruta + "-wal", ruta + "-shm"} {
		if err := revisarArchivo(r, true); err != nil {
			return nil, err
		}
	}
	if info, err := os.Stat(ruta); err == nil && info.Size() == 0 {
		return nil, fmt.Errorf("base %s: %w", ruta, errBaseVacia)
	}
	return abrirBase(ctx, ruta, nil, false)
}

func abrirBase(ctx context.Context, ruta string, migraciones fs.FS, migrar bool) (*Base, error) {
	uri := uriArchivo(ruta)

	escritor, err := sql.Open("sqlite", uri+"?"+dsnEscritor)
	if err != nil {
		return nil, fmt.Errorf("abrir la base %s: %w", ruta, err)
	}
	escritor.SetMaxOpenConns(1)
	escritor.SetMaxIdleConns(1)
	escritor.SetConnMaxLifetime(0)
	escritor.SetConnMaxIdleTime(0)

	if err := verificarPragmas(ctx, escritor, 1, pragmasEscritor); err != nil {
		escritor.Close()
		return nil, fmt.Errorf("base %s, conexión de escritura: %w", ruta, err)
	}
	if migrar {
		if err := Migrar(ctx, escritor, migraciones); err != nil {
			escritor.Close()
			return nil, err
		}
	}

	// El lector se abre después de migrar (o con WAL ya verificado): la base ya está en WAL.
	lector, err := sql.Open("sqlite", uri+"?"+dsnLector)
	if err != nil {
		escritor.Close()
		return nil, fmt.Errorf("abrir la base %s para lectura: %w", ruta, err)
	}
	lector.SetMaxOpenConns(lectoras)
	lector.SetMaxIdleConns(lectoras)
	lector.SetConnMaxLifetime(0)
	lector.SetConnMaxIdleTime(0)

	if err := verificarPragmas(ctx, lector, lectoras, pragmasLector); err != nil {
		lector.Close()
		escritor.Close()
		return nil, fmt.Errorf("base %s, conexiones de lectura: %w", ruta, err)
	}
	return &Base{escritor: escritor, lector: lector}, nil
}

// Escritor devuelve la única conexión de escritura.
func (b *Base) Escritor() *sql.DB { return b.escritor }

// Lector devuelve el pool de lectura (solo consulta).
func (b *Base) Lector() *sql.DB { return b.lector }

// Cerrar cierra el pool de lectura y después la conexión de escritura. Antes
// de cerrar el escritor hace el checkpoint a mano: si database/sql descartó la
// conexión de escritura (una transacción con el ctx cancelado), la última en
// cerrarse sería una de solo lectura y el -wal quedaría sin borrar. El pool abre
// una conexión nueva para el checkpoint.
func (b *Base) Cerrar() error {
	errLector := b.lector.Close()
	b.escritor.SetMaxIdleConns(1)
	_, errCheckpoint := b.escritor.ExecContext(context.WithoutCancel(context.Background()), "PRAGMA wal_checkpoint(TRUNCATE)")
	if errCheckpoint != nil {
		errCheckpoint = fmt.Errorf("checkpoint al cerrar la base: %w", errCheckpoint)
	}
	return errors.Join(errLector, errCheckpoint, b.escritor.Close())
}

// prepararArchivo exige que pos.db, -wal y -shm, si existen, sean archivos
// comunes del uid del proceso y no sean legibles por otros. Los -wal y -shm se
// revisan aunque pos.db no exista (restos de otra base). Después, si pos.db no
// existe, la crea vacía en 0600 (sin crear carpetas).
func prepararArchivo(ruta string) error {
	for _, r := range []string{ruta + "-wal", ruta + "-shm"} {
		if err := revisarArchivo(r, true); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(ruta, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err == nil {
		return f.Close()
	}
	if !errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("crear la base %s: %w", ruta, err)
	}
	return revisarArchivo(ruta, false)
}

// revisarArchivo verifica tipo, dueño y permisos de r. Con opcional, que no
// exista no es error.
func revisarArchivo(r string, opcional bool) error {
	info, err := os.Lstat(r)
	if opcional && errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("revisar la base %s: %w", r, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("la base %s no es un archivo común", r)
	}
	if uidDe(info) != os.Geteuid() {
		return fmt.Errorf("%w: %s es de otro usuario", ErrPermisos, r)
	}
	if p := info.Mode().Perm(); p&0o077 != 0 {
		return fmt.Errorf("%w: %s tiene %04o", ErrPermisos, r, p)
	}
	return nil
}

// uriArchivo arma "file:<ruta escapada>" para que espacios, ?, # y % de la
// ruta no se lean como parámetros del DSN (SQLite decodifica los %XX).
func uriArchivo(ruta string) string {
	const hex = "0123456789ABCDEF"
	var s strings.Builder
	s.WriteString("file:")
	for i := 0; i < len(ruta); i++ {
		c := ruta[i]
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9',
			c == '/', c == '-', c == '_', c == '.', c == '~':
			s.WriteByte(c)
		default:
			s.WriteByte('%')
			s.WriteByte(hex[c>>4])
			s.WriteByte(hex[c&0x0f])
		}
	}
	return s.String()
}

// verificarPragmas toma n conexiones a la vez (así son distintas) y revisa
// en cada una los valores esperados.
func verificarPragmas(ctx context.Context, d *sql.DB, n int, quiero map[string]string) error {
	conns := make([]*sql.Conn, 0, n)
	defer func() {
		for _, c := range conns {
			c.Close()
		}
	}()
	for range n {
		c, err := d.Conn(ctx)
		if err != nil {
			return err
		}
		conns = append(conns, c)
	}
	for i, c := range conns {
		for nombre, valor := range quiero {
			var v string
			if err := c.QueryRowContext(ctx, "PRAGMA "+nombre).Scan(&v); err != nil {
				return fmt.Errorf("conexión %d, PRAGMA %s: %w", i+1, nombre, err)
			}
			if v != valor {
				return fmt.Errorf("conexión %d: PRAGMA %s = %q; se esperaba %q", i+1, nombre, v, valor)
			}
		}
	}
	return nil
}
