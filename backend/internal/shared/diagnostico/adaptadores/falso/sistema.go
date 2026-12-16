// Package falso es el Sistema en memoria para las pruebas del diagnóstico.
package falso

import (
	"context"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	"pos/backend/internal/shared/diagnostico"
)

type nodo struct {
	info        diagnostico.InfoArchivo
	contenido   []byte
	modTime     time.Time
	tamano      int64
	sinLectura  bool
	sinEscribir bool
	denegado    bool
}

type salida struct {
	texto string
	err   error
}

// Sistema implementa diagnostico.Sistema.
type Sistema struct {
	nodos      map[string]*nodo
	comandos   map[string]salida
	Ejecutados []string // "cmd arg arg", en orden

	Usuario           string
	GruposDe          map[string][]string
	Libre, Total      uint64
	DuracionEscritura time.Duration
	ErrEscritura      error
	RSSDe             map[int]uint64
	UIDs              map[string]uint32
	ErrEspacio        error
}

// Nuevo: usuario "pos", 100 GiB libres de 200 GiB, escritura de 10 ms.
func Nuevo() *Sistema {
	return &Sistema{
		nodos: map[string]*nodo{}, comandos: map[string]salida{},
		Usuario: "pos", GruposDe: map[string][]string{},
		Libre: 100 << 30, Total: 200 << 30, DuracionEscritura: 10 * time.Millisecond,
		RSSDe: map[int]uint64{}, UIDs: map[string]uint32{"pos": 1000},
	}
}

func (s *Sistema) Dir(ruta string, uid, gid, modo uint32) {
	s.nodos[ruta] = &nodo{info: diagnostico.InfoArchivo{EsDir: true, Modo: modo, UID: uid, GID: gid}}
}

func (s *Sistema) Archivo(ruta, contenido string, uid, gid, modo uint32) {
	s.nodos[ruta] = &nodo{info: diagnostico.InfoArchivo{Modo: modo, UID: uid, GID: gid},
		contenido: []byte(contenido), tamano: int64(len(contenido))}
}

// ArchivoDe: archivo con fecha y tamaño fijos (backups).
func (s *Sistema) ArchivoDe(ruta string, tamano int64, mod time.Time) {
	s.nodos[ruta] = &nodo{info: diagnostico.InfoArchivo{Modo: 0o640}, tamano: tamano, modTime: mod}
}

func (s *Sistema) Dispositivo(ruta string) {
	s.nodos[ruta] = &nodo{info: diagnostico.InfoArchivo{EsDispositivo: true, Modo: 0o660}}
}

func (s *Sistema) SinEscritura(ruta string) { s.nodos[ruta].sinEscribir = true }
func (s *Sistema) SinLectura(ruta string)   { s.nodos[ruta].sinLectura = true }

// Denegar hace que Stat y Leer devuelvan fs.ErrPermission (EACCES).
func (s *Sistema) Denegar(ruta string) { s.nodos[ruta].denegado = true }

// Comando fija la salida de "cmd arg arg"; sin fijar, Ejecutar da ErrSinComando.
func (s *Sistema) Comando(linea, texto string, err error) { s.comandos[linea] = salida{texto, err} }

func (s *Sistema) Stat(ruta string) (diagnostico.InfoArchivo, error) {
	n, ok := s.nodos[ruta]
	if !ok {
		return diagnostico.InfoArchivo{}, fs.ErrNotExist
	}
	if n.denegado {
		return diagnostico.InfoArchivo{}, fs.ErrPermission
	}
	return n.info, nil
}

func (s *Sistema) PuedeEscribir(ruta string) error {
	n, ok := s.nodos[ruta]
	if !ok {
		return fs.ErrNotExist
	}
	if n.sinEscribir {
		return fs.ErrPermission
	}
	return nil
}

func (s *Sistema) PuedeLeer(ruta string) error {
	n, ok := s.nodos[ruta]
	if !ok {
		return fs.ErrNotExist
	}
	if n.sinLectura {
		return fs.ErrPermission
	}
	return nil
}

func (s *Sistema) Leer(ruta string) ([]byte, error) {
	n, ok := s.nodos[ruta]
	if !ok {
		return nil, fs.ErrNotExist
	}
	if n.sinLectura || n.denegado {
		return nil, fs.ErrPermission
	}
	return n.contenido, nil
}

func (s *Sistema) Listar(dir string) ([]diagnostico.Entrada, error) {
	n, ok := s.nodos[dir]
	if !ok {
		return nil, fs.ErrNotExist
	}
	if n.sinLectura || n.denegado {
		return nil, fs.ErrPermission
	}
	var out []diagnostico.Entrada
	for r, h := range s.nodos {
		if path.Dir(r) == dir && r != dir {
			out = append(out, diagnostico.Entrada{Nombre: path.Base(r), ModTime: h.modTime, Tamano: h.tamano, EsDir: h.info.EsDir})
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Nombre < out[b].Nombre })
	return out, nil
}

func (s *Sistema) Ejecutar(_ context.Context, cmd string, args ...string) (string, error) {
	linea := strings.TrimSpace(cmd + " " + strings.Join(args, " "))
	s.Ejecutados = append(s.Ejecutados, linea)
	o, ok := s.comandos[linea]
	if !ok {
		return "", diagnostico.ErrSinComando
	}
	return o.texto, o.err
}

func (s *Sistema) Espacio(string) (uint64, uint64, error) { return s.Libre, s.Total, s.ErrEspacio }

func (s *Sistema) UIDDe(usuario string) (uint32, error) {
	u, ok := s.UIDs[usuario]
	if !ok {
		return 0, fs.ErrNotExist
	}
	return u, nil
}
func (s *Sistema) UsuarioActual() (string, error) { return s.Usuario, nil }

func (s *Sistema) Grupos(usuario string) ([]string, error) {
	g, ok := s.GruposDe[usuario]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return g, nil
}

func (s *Sistema) EscribirPrueba(string, int) (time.Duration, error) {
	return s.DuracionEscritura, s.ErrEscritura
}

func (s *Sistema) RSS(pid int) (uint64, error) {
	v, ok := s.RSSDe[pid]
	if !ok {
		return 0, fs.ErrNotExist
	}
	return v, nil
}

// CargaFija implementa diagnostico.Carga con una Medicion fija.
type CargaFija struct {
	M               diagnostico.Medicion
	Err             error
	Llamadas        int
	Trabajo, Config string
}

func (c *CargaFija) Medir(_ context.Context, trabajo, config string) (diagnostico.Medicion, error) {
	c.Llamadas++
	c.Trabajo, c.Config = trabajo, config
	return c.M, c.Err
}

// Quitar borra una ruta (deja de existir).
func (s *Sistema) Quitar(ruta string) { delete(s.nodos, ruta) }
