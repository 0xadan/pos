package cifrado

import (
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"syscall"

	"pos/backend/internal/shared/registro"
)

// TamClave es el tamaño de la clave de datos en bytes.
const TamClave = 32

// archivoClave es el nombre del archivo de la clave dentro de la carpeta de secretos.
const archivoClave = "clave-datos"

// Errores de la clave de datos y de los secretos. Nunca llevan datos.
var (
	ErrClaveInexistente = errors.New("falta la clave de datos")
	ErrClaveInvalida    = errors.New("la clave de datos no es válida")
	ErrPermisos         = errors.New("permisos o dueño inseguros")
	ErrSecretoDanado    = errors.New("secreto dañado")
	ErrFormatoCifrado   = errors.New("formato de secreto desconocido")
	ErrProposito        = errors.New("propósito vacío o inválido")
)

// ClaveDatos es la clave de datos local (32 bytes). Nunca se muestra: todos
// los métodos de formato (por valor y por puntero) devuelven [REDACTADO].
type ClaveDatos struct{ b [TamClave]byte }

// CopiaPlano devuelve una copia separada de los 32 bytes. Es solo para envolver
// la clave dentro de un backup autenticado; el llamador debe usar clear().
func (c *ClaveDatos) CopiaPlano() [TamClave]byte {
	if c == nil {
		return [TamClave]byte{}
	}
	var copia [TamClave]byte
	copy(copia[:], c.b[:])
	return copia
}

// String implementa fmt.Stringer.
func (ClaveDatos) String() string { return registro.Redactado }

// GoString implementa fmt.GoStringer (%#v).
func (ClaveDatos) GoString() string { return registro.Redactado }

// Format implementa fmt.Formatter: ningún verbo muestra los bytes.
func (ClaveDatos) Format(f fmt.State, verbo rune) {
	if verbo == 'q' {
		_, _ = io.WriteString(f, strconv.Quote(registro.Redactado))
		return
	}
	_, _ = io.WriteString(f, registro.Redactado)
}

// LogValue implementa slog.LogValuer.
func (ClaveDatos) LogValue() slog.Value { return slog.StringValue(registro.Redactado) }

// MarshalJSON implementa json.Marshaler.
func (ClaveDatos) MarshalJSON() ([]byte, error) {
	return []byte(strconv.Quote(registro.Redactado)), nil
}

// GenerarClave crea <dirSecretos>/clave-datos (0600) con 32 bytes aleatorios.
// Nunca pisa nada: si ya hay algo con ese nombre (archivo, enlace) devuelve
// un error que cumple errors.Is(err, fs.ErrExist). No crea la carpeta.
//
// La clave se escribe completa (con fsync) en un temporal de la misma carpeta
// y recién entonces se publica con link(2), que falla con EEXIST si el nombre
// ya existe. Así otro proceso nunca ve una clave a medio escribir.
func GenerarClave(dirSecretos string) (*ClaveDatos, error) {
	ruta := filepath.Join(dirSecretos, archivoClave)
	c := ClaveAleatoria()

	tmp, err := os.CreateTemp(dirSecretos, ".clave-datos-*.tmp") // O_EXCL, 0600
	if err != nil {
		return nil, fmt.Errorf("crear la clave de datos en %s: %w", dirSecretos, err)
	}
	nombreTmp := tmp.Name()
	defer os.Remove(nombreTmp)

	err = tmp.Chmod(0o600)
	if err == nil {
		_, err = tmp.Write(c.b[:])
	}
	if err == nil {
		err = tmp.Sync()
	}
	if errC := tmp.Close(); err == nil {
		err = errC
	}
	if err != nil {
		return nil, fmt.Errorf("escribir la clave de datos en %s: %w", dirSecretos, err)
	}
	if err := os.Link(nombreTmp, ruta); err != nil {
		return nil, fmt.Errorf("crear la clave de datos %s: %w", ruta, err)
	}
	if err := sincronizarCarpeta(dirSecretos); err != nil {
		return nil, fmt.Errorf("guardar la clave de datos %s: %w", ruta, err)
	}
	return c, nil
}

// sincronizarCarpeta hace fsync de la carpeta para que la entrada nueva
// sobreviva a un corte de luz.
func sincronizarCarpeta(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

// CargarClave lee <dirSecretos>/clave-datos y valida tipo, permisos, dueño y
// tamaño. No sigue enlaces y no se cuelga con una FIFO. Solo devuelve
// ErrClaveInexistente si el nombre no existe.
func CargarClave(dirSecretos string) (*ClaveDatos, error) {
	ruta := filepath.Join(dirSecretos, archivoClave)
	f, err := os.OpenFile(ruta, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", ErrClaveInexistente, ruta)
	}
	if errors.Is(err, syscall.ELOOP) {
		return nil, fmt.Errorf("%w: %s es un enlace", ErrClaveInvalida, ruta)
	}
	if err != nil {
		return nil, fmt.Errorf("abrir la clave de datos %s: %w", ruta, err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("revisar la clave de datos %s: %w", ruta, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %s no es un archivo común", ErrClaveInvalida, ruta)
	}
	if err := VerificarArchivoPrivado(f); err != nil {
		return nil, err
	}
	if info.Size() != TamClave {
		return nil, fmt.Errorf("%w: %s no tiene %d bytes", ErrClaveInvalida, ruta, TamClave)
	}
	var buf [TamClave + 1]byte
	n, err := io.ReadFull(f, buf[:])
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, fmt.Errorf("leer la clave de datos %s: %w", ruta, err)
	}
	if n != TamClave {
		return nil, fmt.Errorf("%w: %s no tiene %d bytes", ErrClaveInvalida, ruta, TamClave)
	}
	c := &ClaveDatos{}
	copy(c.b[:], buf[:TamClave])
	clear(buf[:])
	return c, nil
}

// ClaveAleatoria devuelve una clave nueva solo en memoria.
func ClaveAleatoria() *ClaveDatos {
	c := &ClaveDatos{}
	_, _ = rand.Read(c.b[:]) // crypto/rand.Read no falla (Go ≥ 1.24)
	return c
}

// Subclave deriva con HKDF-SHA256 la subclave de un uso (salt vacío,
// info = "pos/" + uso). La clave de datos nunca se usa directa.
func (c *ClaveDatos) Subclave(uso string) [32]byte {
	var s [32]byte
	k, err := hkdf.Key(sha256.New, c.b[:], nil, "pos/"+uso, len(s))
	if err != nil { // solo pasa con un largo de salida imposible
		panic("cifrado: HKDF: " + err.Error())
	}
	copy(s[:], k)
	clear(k)
	return s
}
