package boletas

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

// Ubicacion dice dónde está la foto de una boleta.
type Ubicacion int

const (
	// SinArchivo: no hay foto de ese token.
	SinArchivo Ubicacion = iota
	// EnPendientes: leída y todavía sin compra (boletas/pendientes/).
	EnPendientes
	// EnFinal: ya archivada con su compra (boletas/).
	EnFinal
)

var (
	// ErrTokenInvalido: el token no es un UUID en minúsculas.
	ErrTokenInvalido = errors.New("el token de la boleta no es válido")
	// ErrSinArchivo: no hay foto para mover.
	ErrSinArchivo = errors.New("no hay foto de esa boleta")
)

var (
	tokenRe     = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	archivoRe   = regexp.MustCompile(`^([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})\.(jpg|png)$`)
	extensiones = []string{"jpg", "png"}
)

// Disco guarda las fotos bajo <dirDatos>/boletas/ (fuera del backup). Un
// candado comparten guardar, mover y purgar.
type Disco struct {
	dir string
	mu  sync.Mutex
}

// Nuevo apunta a POS_DIR_DATOS; las carpetas se crean (0700) al usarse.
func Nuevo(dirDatos string) *Disco { return &Disco{dir: dirDatos} }

func (d *Disco) carpetaFinal() string      { return filepath.Join(d.dir, "boletas") }
func (d *Disco) carpetaPendientes() string { return filepath.Join(d.dir, "boletas", "pendientes") }

func (d *Disco) crearCarpetas() error {
	for _, c := range []string{d.carpetaFinal(), d.carpetaPendientes()} {
		if err := os.MkdirAll(c, 0o700); err != nil {
			return fmt.Errorf("boletas: no se pudo crear la carpeta: %w", err)
		}
	}
	return nil
}

// GuardarPendiente escribe la foto en boletas/pendientes/<token>.<ext> (0600).
// ext es "jpg" o "png".
func (d *Disco) GuardarPendiente(token, ext string, datos []byte) error {
	if !tokenRe.MatchString(token) {
		return ErrTokenInvalido
	}
	if ext != "jpg" && ext != "png" {
		return errors.New("boletas: extensión no admitida")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.crearCarpetas(); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(d.carpetaPendientes(), ".tmp-*")
	if err != nil {
		return fmt.Errorf("boletas: no se pudo guardar la foto: %w", err)
	}
	nombreTmp := tmp.Name()
	_, errEsc := tmp.Write(datos)
	errCer := tmp.Close()
	if errEsc != nil || errCer != nil {
		os.Remove(nombreTmp)
		return errors.New("boletas: no se pudo guardar la foto")
	}
	if err := os.Chmod(nombreTmp, 0o600); err != nil {
		os.Remove(nombreTmp)
		return fmt.Errorf("boletas: permisos de la foto: %w", err)
	}
	if err := os.Rename(nombreTmp, filepath.Join(d.carpetaPendientes(), token+"."+ext)); err != nil {
		os.Remove(nombreTmp)
		return fmt.Errorf("boletas: no se pudo guardar la foto: %w", err)
	}
	return nil
}

func existe(ruta string) bool {
	st, err := os.Stat(ruta)
	return err == nil && st.Mode().IsRegular()
}

// ubicar busca primero en el destino final y después en pendientes. Devuelve
// la ruta relativa a dirDatos (con «/»).
func (d *Disco) ubicar(token string) (Ubicacion, string, string) {
	for _, ext := range extensiones {
		if existe(filepath.Join(d.carpetaFinal(), token+"."+ext)) {
			return EnFinal, "boletas/" + token + "." + ext, ext
		}
	}
	for _, ext := range extensiones {
		if existe(filepath.Join(d.carpetaPendientes(), token+"."+ext)) {
			return EnPendientes, "boletas/pendientes/" + token + "." + ext, ext
		}
	}
	return SinArchivo, "", ""
}

// Ubicar dice dónde está la foto del token y su ruta relativa. Sin foto es
// SinArchivo, no un error.
func (d *Disco) Ubicar(token string) (Ubicacion, string, error) {
	if !tokenRe.MatchString(token) {
		return SinArchivo, "", ErrTokenInvalido
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	u, rel, _ := d.ubicar(token)
	return u, rel, nil
}

// Mover archiva la foto en boletas/<token>.<ext> y devuelve esa ruta
// relativa. Es idempotente: si el destino ya existe, es éxito.
func (d *Disco) Mover(token string) (string, error) {
	if !tokenRe.MatchString(token) {
		return "", ErrTokenInvalido
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.mover(token)
}

func (d *Disco) mover(token string) (string, error) {
	u, rel, ext := d.ubicar(token)
	switch u {
	case EnFinal:
		// Un pendiente sobrante de un intento anterior ya no sirve.
		os.Remove(filepath.Join(d.carpetaPendientes(), token+"."+ext))
		return rel, nil
	case EnPendientes:
		if err := os.MkdirAll(d.carpetaFinal(), 0o700); err != nil {
			return "", fmt.Errorf("boletas: no se pudo crear la carpeta: %w", err)
		}
		destino := filepath.Join(d.carpetaFinal(), token+"."+ext)
		if err := os.Rename(filepath.Join(d.carpetaPendientes(), token+"."+ext), destino); err != nil {
			return "", fmt.Errorf("boletas: no se pudo archivar la foto: %w", err)
		}
		if err := os.Chmod(destino, 0o600); err != nil {
			return "", fmt.Errorf("boletas: permisos de la foto: %w", err)
		}
		return "boletas/" + token + "." + ext, nil
	}
	return "", ErrSinArchivo
}

// Purgar borra los pendientes de más de maxEdad (estrictamente) y mueve a
// boletas/ los que confirmado dice que ya figuran en una compra. Solo toca
// archivos con nombre de token dentro de boletas/pendientes/.
func (d *Disco) Purgar(ahora time.Time, maxEdad time.Duration, confirmado func(token string) (bool, error)) (borradas, movidas int, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	entradas, err := os.ReadDir(d.carpetaPendientes())
	if errors.Is(err, fs.ErrNotExist) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, fmt.Errorf("boletas: no se pudo recorrer pendientes: %w", err)
	}
	var primero error
	for _, e := range entradas {
		m := archivoRe.FindStringSubmatch(e.Name())
		if m == nil || !e.Type().IsRegular() {
			continue
		}
		info, errInfo := e.Info()
		if errInfo != nil {
			if !errors.Is(errInfo, fs.ErrNotExist) && primero == nil {
				primero = errInfo
			}
			continue
		}
		if ahora.Sub(info.ModTime()) <= maxEdad {
			continue
		}
		var esConfirmado bool
		if confirmado != nil {
			var errConf error
			esConfirmado, errConf = confirmado(m[1])
			if errConf != nil { // ante la duda (error de lectura) la foto se conserva
				if primero == nil {
					primero = errConf
				}
				continue
			}
		}
		if esConfirmado {
			if _, errMover := d.mover(m[1]); errMover != nil {
				if primero == nil {
					primero = errMover
				}
				continue
			}
			movidas++
			continue
		}
		if errBorrar := os.Remove(filepath.Join(d.carpetaPendientes(), e.Name())); errBorrar != nil {
			if !errors.Is(errBorrar, fs.ErrNotExist) && primero == nil {
				primero = errBorrar
			}
			continue
		}
		borradas++
	}
	return borradas, movidas, primero
}
