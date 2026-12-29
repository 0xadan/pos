// Package linux es el Sistema real del diagnóstico (T-PC6-12): archivos, permisos,
// espacio y unos pocos comandos de solo lectura. Sin dependencias fuera de la
// biblioteca estándar.
package linux

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"pos/backend/internal/shared/diagnostico"
)

const (
	maxLectura   = 64 << 10
	plazoComando = 5 * time.Second
	accesoLeer   = 4 // R_OK
	accesoEscr   = 2 // W_OK
)

// comandosPermitidos es la lista cerrada de lo que se puede ejecutar.
var comandosPermitidos = map[string]bool{"systemctl": true, "timedatectl": true, "lpstat": true, "tailscale": true}

// Sistema implementa diagnostico.Sistema. Raiz antepone una carpeta a todas las
// rutas de archivos (por defecto "/"); /proc/<pid> de RSS no la usa.
type Sistema struct {
	Raiz string
	// DirsBin son las únicas carpetas donde se busca un comando permitido (por
	// defecto, las del sistema). No se usa el PATH del proceso.
	DirsBin []string
}

const pathSeguro = "/usr/bin:/bin:/usr/sbin:/sbin"

var dirsBinPorDefecto = []string{"/usr/bin", "/bin", "/usr/sbin", "/sbin"}

// buscarBin devuelve la ruta de un ejecutable regular de las carpetas permitidas.
func (s *Sistema) buscarBin(cmd string) (string, bool) {
	dirs := s.DirsBin
	if dirs == nil {
		dirs = dirsBinPorDefecto
	}
	for _, d := range dirs {
		p := filepath.Join(d, cmd)
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() && fi.Mode().Perm()&0o111 != 0 {
			return p, true
		}
	}
	return "", false
}

var _ diagnostico.Sistema = (*Sistema)(nil)

// Nuevo devuelve el Sistema sobre la raíz real.
func Nuevo() *Sistema { return &Sistema{Raiz: "/"} }

func (s *Sistema) ruta(r string) string {
	raiz := s.Raiz
	if raiz == "" {
		raiz = "/"
	}
	return filepath.Join(raiz, filepath.Clean("/"+r))
}

func (s *Sistema) Stat(ruta string) (diagnostico.InfoArchivo, error) {
	fi, err := os.Stat(s.ruta(ruta))
	if err != nil {
		return diagnostico.InfoArchivo{}, err
	}
	info := diagnostico.InfoArchivo{
		EsDir:         fi.IsDir(),
		EsDispositivo: fi.Mode()&fs.ModeDevice != 0 && fi.Mode()&fs.ModeCharDevice != 0,
		Modo:          uint32(fi.Mode().Perm()),
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		info.UID, info.GID = st.Uid, st.Gid
	}
	return info, nil
}

func (s *Sistema) acceso(ruta string, modo uint32) error {
	if err := syscall.Access(s.ruta(ruta), modo); err != nil {
		return &fs.PathError{Op: "access", Path: ruta, Err: err}
	}
	return nil
}

func (s *Sistema) PuedeEscribir(ruta string) error { return s.acceso(ruta, accesoEscr) }
func (s *Sistema) PuedeLeer(ruta string) error     { return s.acceso(ruta, accesoLeer) }

// Leer devuelve hasta 64 KiB del archivo.
func (s *Sistema) Leer(ruta string) ([]byte, error) {
	f, err := os.Open(s.ruta(ruta))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, maxLectura))
}

func (s *Sistema) Listar(dir string) ([]diagnostico.Entrada, error) {
	es, err := os.ReadDir(s.ruta(dir))
	if err != nil {
		return nil, err
	}
	out := make([]diagnostico.Entrada, 0, len(es))
	for _, e := range es {
		fi, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, diagnostico.Entrada{Nombre: e.Name(), ModTime: fi.ModTime(), Tamano: fi.Size(), EsDir: fi.IsDir()})
	}
	return out, nil
}

// Ejecutar corre solo systemctl, timedatectl, lpstat o tailscale, con plazo de 5 s. Devuelve
// solo stdout; ErrSinComando si no está en el PATH.
func (s *Sistema) Ejecutar(ctx context.Context, cmd string, args ...string) (string, error) {
	if !comandosPermitidos[cmd] {
		return "", errors.New("diagnostico: comando no permitido")
	}
	bin, hay := s.buscarBin(cmd)
	if !hay {
		return "", diagnostico.ErrSinComando
	}
	ctx, cancel := context.WithTimeout(ctx, plazoComando)
	defer cancel()
	var out bytes.Buffer
	c := exec.CommandContext(ctx, bin, args...)
	c.Env = []string{"PATH=" + pathSeguro, "LC_ALL=C"} // no hereda POS_*
	c.Stdout = &limitado{w: &out, resta: maxLectura}
	err := c.Run()
	return out.String(), err
}

// limitado descarta lo que pasa del tope sin cortar el comando.
type limitado struct {
	w     *bytes.Buffer
	resta int
}

func (l *limitado) Write(p []byte) (int, error) {
	n := len(p)
	if l.resta > 0 {
		if len(p) > l.resta {
			p = p[:l.resta]
		}
		l.w.Write(p)
		l.resta -= len(p)
	}
	return n, nil
}

func (s *Sistema) Espacio(ruta string) (libre, total uint64, err error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(s.ruta(ruta), &st); err != nil {
		return 0, 0, err
	}
	bs := uint64(st.Bsize)
	return st.Bavail * bs, st.Blocks * bs, nil
}

func (s *Sistema) UsuarioActual() (string, error) {
	u, err := user.Current()
	if err != nil {
		return "", err
	}
	return u.Username, nil
}

func (s *Sistema) UIDDe(usuario string) (uint32, error) {
	u, err := user.Lookup(usuario)
	if err != nil {
		return 0, err
	}
	n, err := strconv.ParseUint(u.Uid, 10, 32)
	return uint32(n), err
}

func (s *Sistema) Grupos(usuario string) ([]string, error) {
	u, err := user.Lookup(usuario)
	if err != nil {
		return nil, err
	}
	ids, err := u.GroupIds()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, id := range ids {
		if g, err := user.LookupGroupId(id); err == nil {
			out = append(out, g.Name)
		}
	}
	return out, nil
}

// EscribirPrueba escribe n bytes en un temporal de dir, hace fsync y lo borra
// siempre. Devuelve lo que tardó (crear, escribir, fsync y cerrar).
func (s *Sistema) EscribirPrueba(dir string, n int) (dur time.Duration, err error) {
	ini := time.Now()
	f, err := os.CreateTemp(s.ruta(dir), ".diagnostico-escritura-*")
	if err != nil {
		return 0, err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(make([]byte, n)); err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return 0, err
	}
	return time.Since(ini), nil
}

// RSS devuelve el VmRSS en bytes del proceso (pid <= 0: este proceso).
func (s *Sistema) RSS(pid int) (uint64, error) {
	p := "/proc/self/status"
	if pid > 0 {
		p = "/proc/" + strconv.Itoa(pid) + "/status"
	}
	f, err := os.Open(p)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	sc := bufio.NewScanner(io.LimitReader(f, maxLectura))
	for sc.Scan() {
		if v, ok := strings.CutPrefix(sc.Text(), "VmRSS:"); ok {
			campos := strings.Fields(v)
			if len(campos) == 0 {
				break
			}
			kb, err := strconv.ParseUint(campos[0], 10, 64)
			return kb << 10, err
		}
	}
	return 0, errors.New("diagnostico: sin VmRSS")
}
