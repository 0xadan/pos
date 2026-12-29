// Package diagnostico arma el informe de puesta en marcha (T-PC6-12): chequeos
// puros sobre el puerto Sistema, sin tocar la base ni la red. No importa
// adaptadores ni cmd/server.
package diagnostico

import (
	"context"
	"errors"
	"time"
)

// ErrSinComando: el comando no existe en el PATH (Ejecutar).
var ErrSinComando = errors.New("diagnostico: comando no disponible")

// ErrConfigCarga: la carga de prueba no arrancó por la configuración
// (archivos de POS_DIR_CONFIG faltantes o inválidos). El informe dice la
// causa sin repetir el texto del error.
var ErrConfigCarga = errors.New("diagnostico: configuración inválida para la carga")

// InfoArchivo es lo que devuelve Stat (siguiendo enlaces). Un archivo que
// no existe devuelve un error que cumple errors.Is(err, fs.ErrNotExist); sin
// permiso, fs.ErrPermission.
type InfoArchivo struct {
	EsDir         bool
	EsDispositivo bool   // dispositivo de caracteres
	Modo          uint32 // solo los bits de permiso (0o640)
	UID, GID      uint32
}

// Entrada de una carpeta (Listar).
type Entrada struct {
	Nombre  string
	ModTime time.Time
	Tamano  int64
	EsDir   bool
}

// Sistema es el puerto del sistema operativo (real: adaptadores/linux).
type Sistema interface {
	Stat(ruta string) (InfoArchivo, error)
	PuedeEscribir(ruta string) error
	PuedeLeer(ruta string) error
	Leer(ruta string) ([]byte, error)
	Listar(dir string) ([]Entrada, error)
	Ejecutar(ctx context.Context, cmd string, args ...string) (string, error)
	Espacio(ruta string) (libre, total uint64, err error)
	UsuarioActual() (string, error)
	UIDDe(usuario string) (uint32, error)
	Grupos(usuario string) ([]string, error)
	EscribirPrueba(dir string, n int) (time.Duration, error)
	RSS(pid int) (uint64, error)
}

// Medicion es el resultado de la carga sintética.
type Medicion struct {
	RSSBytes     uint64
	PeorBusqueda time.Duration
	PeorSQLite   time.Duration
	Productos    int
	Items        int
}

// Carga mide con 4.000 productos y un ticket de 50 ítems (real: cmd/server).
type Carga interface {
	Medir(ctx context.Context, dirTrabajo, dirConfig string) (Medicion, error)
}

// Rutas que revisa el diagnóstico.
type Rutas struct {
	Datos, Config, Backups, Secretos string
	Impresora                        string // POS_IMPRESORA
}

// Unidad es lo que se lee de pos.service con una sola llamada a systemctl.
type Unidad struct {
	Existe               bool
	Usuario              string
	GruposSuplementarios []string
	// Del Environment se toman solo estas variables.
	POSARCA         string
	OrigenRemoto    string
	DireccionRemota string
	MainPID         int
}

type Marca int

const (
	OK Marca = iota + 1
	Falla
	Aviso
)

// Resultado de un chequeo.
type Resultado struct {
	Marca    Marca
	Etiqueta string
	Detalle  string
}

// Etiquetas de los 14 chequeos (orden fijo del informe).
const (
	EtImpresora = "Impresora"
	EtUdev      = "Regla udev"
	EtGrupos    = "Grupos"
	EtCUPS      = "CUPS"
	EtPermisos  = "Carpetas y permisos"
	EtReloj     = "Reloj"
	EtEspacio   = "Espacio en disco"
	EtEscritura = "Escritura en disco"
	EtRAM       = "RAM del backend"
	EtBusqueda  = "Búsqueda"
	EtBackup    = "Último backup"
	EtUPS       = "UPS"
	EtARCA      = "Modo de ARCA"
	EtCelulares = "Celulares"
)

// Umbrales (valores del plan; a validar en T-PC6-08).
const (
	MaxRSSBytes      = 100 << 20
	MaxBusqueda      = 50 * time.Millisecond
	MaxSQLite        = 10 * time.Millisecond
	MaxEscritura     = 250 * time.Millisecond
	BytesEscritura   = 1 << 20
	MinLibreBytes    = 5 << 30
	MinLibrePorMil   = 100 // 10 %
	BackupViejoHoras = 48
)
