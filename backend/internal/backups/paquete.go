// Package backups implementa copias locales cifradas y restauración técnica.
package backups

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"

	_ "modernc.org/sqlite"
)

var (
	ErrFormato    = errors.New("formato de backup desconocido")
	ErrFrase      = errors.New("la frase no abre el backup")
	ErrPaquete    = errors.New("backup dañado")
	ErrRuta       = errors.New("ruta de backup inválida")
	ErrFraseVacia = errors.New("la frase está vacía")
	// ErrDemasiadoGrande: Restaurar no aceptaría el paquete, así que no se crea.
	ErrDemasiadoGrande = errors.New("los datos son demasiado grandes para una copia restaurable")
)

// Topes de tamaño: los mismos al crear y al restaurar. Son variables solo para bajarlos en las pruebas.
var (
	topePayload int64 = 4 << 30 // paquete cifrado
	topeBase    int64 = 4 << 30 // datos/pos.db
	topeArchivo int64 = 1 << 30 // cada uno de los demás archivos
)

const nombreBase = "datos/pos.db"

const (
	magic      = "POS-BKP1\n"
	aadPayload = "pos-backup/payload/v1"
	aadClave   = "pos-backup/clave-datos/v1"
	version    = 1
)

type Config struct {
	DirDatos, DirConfig, DirSecretos, DirBackups string
}

type cabecera struct {
	Version       int    `json:"version"`
	TurnoID       int64  `json:"turno_id"`
	Creado        string `json:"creado"`
	Sal           []byte `json:"sal"`
	Memoria       uint32 `json:"argon2_memoria_kib"`
	Pasadas       uint32 `json:"argon2_pasadas"`
	Hilos         uint8  `json:"argon2_hilos"`
	NoncePayload  []byte `json:"nonce_payload"`
	NonceClave    []byte `json:"nonce_clave"`
	ClaveEnvuelta []byte `json:"clave_envuelta"`
	SHA256        []byte `json:"sha256"`
}

func randBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	return b, nil
}

func aesAEAD(k []byte) (cipher.AEAD, error) {
	b, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(b)
	if err != nil {
		return nil, err
	}
	return g, nil
}

// Crear deriva la clave desde la frase (sal nueva) y crea el paquete con CrearConClave.
func Crear(ctx context.Context, cfg Config, clave *cifrado.ClaveDatos, frase registro.Secreto, turnoID int64) (string, error) {
	if frase == "" {
		return "", ErrFraseVacia
	}
	cf, err := cifrado.NuevaClaveFrase(frase)
	if err != nil {
		return "", err
	}
	return CrearConClave(ctx, cfg, clave, cf, turnoID)
}

// CrearConClave genera VACUUM INTO y un paquete cifrado con la clave derivada de la frase del Dueño (ADR 0063):
// la cabecera lleva su sal y sus parámetros, así que Restaurar lo abre con la frase. Los nonces son nuevos en
// cada paquete. No modifica la base ni el Z.
func CrearConClave(ctx context.Context, cfg Config, clave *cifrado.ClaveDatos, cf *cifrado.ClaveFrase, turnoID int64) (string, error) {
	if cf == nil {
		return "", ErrFraseVacia
	}
	if cfg.DirDatos == "" || cfg.DirBackups == "" {
		return "", ErrRuta
	}
	if clave == nil {
		return "", cifrado.ErrClaveInvalida
	}
	if err := os.MkdirAll(cfg.DirBackups, 0o700); err != nil {
		return "", err
	}

	tmp, err := os.CreateTemp(cfg.DirBackups, ".backup-*.tmp")
	if err != nil {
		return "", err
	}
	tmpRuta := tmp.Name()
	_ = tmp.Close()
	_ = os.Remove(tmpRuta)
	defer os.Remove(tmpRuta)

	db, err := sql.Open("sqlite", filepath.Join(cfg.DirDatos, "pos.db"))
	if err != nil {
		return "", err
	}
	defer db.Close()
	escapada := strings.ReplaceAll(tmpRuta+".snapshot", "'", "''")
	// Antes del VACUUM: si falla a mitad de camino (disco lleno), la copia sin cifrar tampoco queda.
	defer os.Remove(tmpRuta + ".snapshot")
	defer os.Remove(tmpRuta + ".snapshot-journal")
	if _, err := db.ExecContext(ctx, "VACUUM INTO '"+escapada+"'"); err != nil {
		return "", err
	}

	// El paquete comprimido se junta en bloques: un búfer que crece duplicándose pediría hasta el doble y dejaría
	// copias viejas sin borrar (auditoría 2026-12-26, B-017).
	var b bloques
	defer b.borrar()
	// BestSpeed: la copia corre durante el Cierre Z en una PC lenta; ocupa algo más y tarda bastante menos (D13).
	gz, err := gzip.NewWriterLevel(&b, gzip.BestSpeed)
	if err != nil {
		return "", err
	}
	tw := tar.NewWriter(gz)
	if err := agregarArchivo(tw, tmpRuta+".snapshot", nombreBase); err != nil {
		return "", err
	}
	if cfg.DirConfig != "" {
		if err := agregarDirectorio(tw, cfg.DirConfig, "config"); err != nil {
			return "", err
		}
	}
	if cfg.DirSecretos != "" {
		if err := agregarArchivo(tw, filepath.Join(cfg.DirSecretos, "clave-datos"), "secretos/clave-datos"); err != nil {
			return "", err
		}
	}
	if err := tw.Close(); err != nil {
		return "", err
	}
	if err := gz.Close(); err != nil {
		return "", err
	}

	p := cf.Parametros()
	k := cf.CopiaPlano()
	defer clear(k[:])

	g, err := aesAEAD(k[:])
	if err != nil {
		return "", err
	}
	if tam := int64(b.largo + g.Overhead()); tam > topePayload {
		return "", fmt.Errorf("%w: paquete de %d bytes", ErrDemasiadoGrande, tam)
	}
	noncePayload, err := randBytes(g.NonceSize())
	if err != nil {
		return "", err
	}
	// Un solo bloque con lugar para la etiqueta: se cifra en el mismo lugar, sin otra copia del paquete. Lo que queda
	// en plano son los bloques, que unir borra a medida que los copia.
	plano := b.unir(g.Overhead())
	cifradoPayload := g.Seal(plano[:0], noncePayload, plano, []byte(aadPayload))

	planoClave := clave.CopiaPlano()
	defer clear(planoClave[:])
	nonceClave, err := randBytes(g.NonceSize())
	if err != nil {
		return "", err
	}
	claveEnvuelta := g.Seal(nil, nonceClave, planoClave[:], []byte(aadClave))

	sum := sha256.Sum256(cifradoPayload)
	cab := cabecera{
		Version: version, TurnoID: turnoID, Creado: time.Now().UTC().Format(time.RFC3339),
		Sal: cf.Sal(), Memoria: p.MemoriaKiB, Pasadas: p.Pasadas, Hilos: p.Hilos,
		NoncePayload: noncePayload, NonceClave: nonceClave,
		ClaveEnvuelta: claveEnvuelta, SHA256: sum[:],
	}
	j, err := json.Marshal(cab)
	if err != nil {
		return "", err
	}

	final, err := os.CreateTemp(cfg.DirBackups, "pos-backup-*.posbkp")
	if err != nil {
		return "", err
	}
	finalRuta := final.Name()
	if err := final.Chmod(0o600); err != nil {
		final.Close()
		os.Remove(finalRuta)
		return "", err
	}
	if _, err := final.Write([]byte(magic)); err != nil {
		final.Close()
		os.Remove(finalRuta)
		return "", err
	}
	var largo [4]byte
	binary.BigEndian.PutUint32(largo[:], uint32(len(j)))
	if _, err := final.Write(largo[:]); err != nil {
		final.Close()
		os.Remove(finalRuta)
		return "", err
	}
	if _, err := final.Write(j); err != nil {
		final.Close()
		os.Remove(finalRuta)
		return "", err
	}
	if _, err := final.Write(cifradoPayload); err != nil {
		final.Close()
		os.Remove(finalRuta)
		return "", err
	}
	if err := final.Sync(); err != nil {
		final.Close()
		os.Remove(finalRuta)
		return "", err
	}
	if err := final.Close(); err != nil {
		os.Remove(finalRuta)
		return "", err
	}
	if err := sincronizar(cfg.DirBackups); err != nil {
		os.Remove(finalRuta)
		return "", err
	}
	return finalRuta, nil
}

// tamBloque es el tamaño de cada bloque donde se junta el paquete comprimido.
const tamBloque = 1 << 20

// bloques es un io.Writer que guarda lo escrito en bloques de tamaño fijo, sin copiar lo anterior al crecer.
type bloques struct {
	partes [][]byte
	largo  int
}

func (b *bloques) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		if u := len(b.partes) - 1; u < 0 || len(b.partes[u]) == cap(b.partes[u]) {
			b.partes = append(b.partes, make([]byte, 0, tamBloque))
		}
		u := len(b.partes) - 1
		c := min(len(p), cap(b.partes[u])-len(b.partes[u]))
		b.partes[u] = append(b.partes[u], p[:c]...)
		p = p[c:]
	}
	b.largo += n
	return n, nil
}

// unir devuelve todo lo escrito en un solo bloque, con lugar para extra bytes más, y borra y suelta los bloques.
func (b *bloques) unir(extra int) []byte {
	out := make([]byte, 0, b.largo+extra)
	for i, parte := range b.partes {
		out = append(out, parte...)
		clear(parte)
		b.partes[i] = nil
	}
	b.partes, b.largo = nil, 0
	return out
}

// borrar pone en cero lo que quede escrito: si la copia se corta antes de cifrar, el plano no queda en memoria.
func (b *bloques) borrar() {
	for _, parte := range b.partes {
		clear(parte[:cap(parte)])
	}
	b.partes, b.largo = nil, 0
}

func topeDe(nombre string) int64 {
	if nombre == nombreBase {
		return topeBase
	}
	return topeArchivo
}

func agregarArchivo(tw *tar.Writer, origen, destino string) error {
	i, err := os.Lstat(origen)
	if err != nil {
		return err
	}
	if !i.Mode().IsRegular() {
		return fmt.Errorf("%w: %s", ErrPaquete, origen)
	}
	if i.Size() > topeDe(destino) {
		return fmt.Errorf("%w: %s de %d bytes", ErrDemasiadoGrande, destino, i.Size())
	}
	f, err := os.Open(origen)
	if err != nil {
		return err
	}
	defer f.Close()
	h := &tar.Header{Name: destino, Mode: 0600, Size: i.Size(), ModTime: i.ModTime().UTC()}
	if err := tw.WriteHeader(h); err != nil {
		return err
	}
	_, err = io.Copy(tw, f)
	return err
}

func agregarDirectorio(tw *tar.Writer, origen, prefijo string) error {
	return filepath.WalkDir(origen, func(ruta string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(origen, ruta)
		if err != nil {
			return err
		}
		destino := filepath.ToSlash(filepath.Join(prefijo, rel))
		return agregarArchivo(tw, ruta, destino)
	})
}

// Restaurar valida todo el paquete antes de instalarlo en destino.
func Restaurar(ctx context.Context, ruta, destino string, frase registro.Secreto) error {
	if frase == "" {
		return ErrFraseVacia
	}
	if ruta == "" || destino == "" {
		return ErrRuta
	}
	f, err := os.Open(ruta)
	if err != nil {
		return err
	}
	defer f.Close()
	m := make([]byte, len(magic))
	if _, err := io.ReadFull(f, m); err != nil || string(m) != magic {
		return ErrFormato
	}
	var largo [4]byte
	if _, err := io.ReadFull(f, largo[:]); err != nil {
		return ErrFormato
	}
	n := binary.BigEndian.Uint32(largo[:])
	if n == 0 || n > 1<<20 {
		return ErrFormato
	}
	j := make([]byte, n)
	if _, err := io.ReadFull(f, j); err != nil {
		return ErrFormato
	}
	var cab cabecera
	if err := json.Unmarshal(j, &cab); err != nil || cab.Version != version {
		return ErrFormato
	}
	cifradoPayload, err := io.ReadAll(io.LimitReader(f, topePayload+1))
	if err != nil {
		return err
	}
	if len(cifradoPayload) == 0 || int64(len(cifradoPayload)) > topePayload {
		return ErrPaquete
	}
	sum := sha256.Sum256(cifradoPayload)
	if !bytes.Equal(sum[:], cab.SHA256) {
		return ErrPaquete
	}

	p := cifrado.ParametrosArgon2{MemoriaKiB: cab.Memoria, Pasadas: cab.Pasadas, Hilos: cab.Hilos}
	k, err := cifrado.DerivarClaveFrase(frase, cab.Sal, p)
	if err != nil {
		return err
	}
	defer clear(k[:])
	g, err := aesAEAD(k[:])
	if err != nil {
		return err
	}
	planoClave, err := g.Open(nil, cab.NonceClave, cab.ClaveEnvuelta, []byte(aadClave))
	if err != nil {
		return ErrFrase
	}
	if len(planoClave) != cifrado.TamClave {
		clear(planoClave)
		return ErrPaquete
	}
	defer clear(planoClave)
	plano, err := g.Open(nil, cab.NoncePayload, cifradoPayload, []byte(aadPayload))
	if err != nil {
		clear(plano)
		return ErrFrase
	}
	defer clear(plano)

	gz, err := gzip.NewReader(bytes.NewReader(plano))
	if err != nil {
		return ErrPaquete
	}
	tr := tar.NewReader(gz)
	tmp, err := os.MkdirTemp(filepath.Dir(destino), ".restauracion-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	vista := map[string]string{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return ErrPaquete
		}
		limpia, ok := rutaSegura(h.Name)
		if !ok || h.Size < 0 || h.Size > topeDe(filepath.ToSlash(limpia)) {
			return ErrPaquete
		}
		salida := filepath.Join(tmp, limpia)
		if err := os.MkdirAll(filepath.Dir(salida), 0o700); err != nil {
			return err
		}
		of, err := os.OpenFile(salida, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return err
		}
		_, errCopiar := io.Copy(of, tr)
		errCerrar := of.Close()
		if errDisco := errors.Join(errCopiar, errCerrar); errors.Is(errDisco, syscall.ENOSPC) {
			return errDisco // el backup está sano: falta lugar
		} else if errDisco != nil {
			return ErrPaquete
		}
		vista[limpia] = salida
	}
	if err := gz.Close(); err != nil {
		return ErrPaquete
	}

	base := filepath.Join(tmp, "datos", "pos.db")
	if _, ok := vista[nombreBase]; !ok {
		return ErrPaquete
	}
	ro, err := sql.Open("sqlite", "file:"+base+"?mode=ro")
	if err != nil {
		return err
	}
	var integridad string
	errIntegridad := ro.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&integridad)
	errCerrar := ro.Close()
	if errIntegridad != nil || errCerrar != nil || integridad != "ok" {
		return ErrPaquete
	}
	if err := copiarDirectorio(tmp, destino); err != nil {
		return err
	}
	return nil
}

func rutaSegura(nombre string) (string, bool) {
	if nombre == "" || filepath.IsAbs(nombre) || strings.Contains(nombre, "\\") {
		return "", false
	}
	c := filepath.Clean(filepath.FromSlash(nombre))
	if c == "." || c == ".." || strings.HasPrefix(c, ".."+string(os.PathSeparator)) {
		return "", false
	}
	return c, true
}

func copiarDirectorio(origen, destino string) error {
	parent := filepath.Dir(destino)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(parent, ".instalacion-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := copiarArbol(origen, tmp); err != nil {
		return err
	}
	rollback := ""
	if info, err := os.Lstat(destino); err == nil {
		if !info.IsDir() {
			return ErrPaquete
		}
		rollback = destino + ".rollback"
		_ = os.RemoveAll(rollback)
		if err := os.Rename(destino, rollback); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Rename(tmp, destino); err != nil {
		if rollback != "" {
			_ = os.Rename(rollback, destino)
		}
		return err
	}
	if rollback != "" {
		_ = os.RemoveAll(rollback)
	}
	return sincronizar(parent)
}

func copiarArbol(origen, destino string) error {
	return filepath.WalkDir(origen, func(ruta string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(origen, ruta)
		if err != nil {
			return err
		}
		salida := filepath.Join(destino, rel)
		if d.IsDir() {
			return os.MkdirAll(salida, 0o700)
		}
		i, err := d.Info()
		if err != nil {
			return err
		}
		if !i.Mode().IsRegular() {
			return ErrPaquete
		}
		entrada, err := os.Open(ruta)
		if err != nil {
			return err
		}
		defer entrada.Close()
		salidaF, err := os.OpenFile(salida, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
		if err != nil {
			return err
		}
		_, errCopia := io.Copy(salidaF, entrada)
		if errCopia == nil {
			errCopia = salidaF.Sync()
		}
		return errors.Join(errCopia, salidaF.Close())
	})
}

func sincronizar(ruta string) error {
	d, err := os.Open(ruta)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

type estadoRestauracion struct {
	Ultima string `json:"ultima_restauracion_prueba"`
}

// AvisoRestauracionPrueba avisa cada 30 días; no bloquea ninguna operación.
func AvisoRestauracionPrueba(dirDatos string, ahora time.Time) (bool, error) {
	ruta := filepath.Join(dirDatos, "restauracion-prueba.json")
	b, err := os.ReadFile(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	var e estadoRestauracion
	if err := json.Unmarshal(b, &e); err != nil {
		return false, err
	}
	ultima, err := time.Parse(time.RFC3339, e.Ultima)
	if err != nil {
		return false, err
	}
	return !ahora.Before(ultima.Add(30 * 24 * time.Hour)), nil
}

// DiasSinProbar son los días desde la última prueba de restauración; ok=false si nunca se probó.
func DiasSinProbar(dirDatos string, ahora time.Time) (int, bool) {
	b, err := os.ReadFile(filepath.Join(dirDatos, "restauracion-prueba.json"))
	if err != nil {
		return 0, false
	}
	var e estadoRestauracion
	if json.Unmarshal(b, &e) != nil {
		return 0, false
	}
	ultima, err := time.Parse(time.RFC3339, e.Ultima)
	if err != nil || ahora.Before(ultima) {
		return 0, false
	}
	return int(ahora.Sub(ultima) / (24 * time.Hour)), true
}

// RegistrarRestauracionPrueba persiste una prueba exitosa sin guardar la frase.
func RegistrarRestauracionPrueba(dirDatos string, ahora time.Time) error {
	if err := os.MkdirAll(dirDatos, 0o700); err != nil {
		return err
	}
	j, err := json.Marshal(estadoRestauracion{Ultima: ahora.UTC().Format(time.RFC3339)})
	if err != nil {
		return err
	}
	ruta := filepath.Join(dirDatos, "restauracion-prueba.json")
	return os.WriteFile(ruta, j, 0o600)
}
