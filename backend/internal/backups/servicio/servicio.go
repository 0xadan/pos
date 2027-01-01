// Package servicio tiene los casos de uso del backup en Google Drive (RF-25,
// RN-07): registro del backup del Cierre Z, cola de subida, conexion y
// desconexion de Drive.
//
// servicio.go: registro, estado, listado y reintento. conexion.go: conectar y
// desconectar. frase.go: frase del Duenio y backup del Z. subidor.go: el worker propio de la cola de subida (no usa el
// outbox: una subida de minutos trabaria su unico worker).
package servicio

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
)

// Errores que cruzan la frontera (la API los traduce).
var (
	ErrSinCliente     = errors.New("backups: falta el client_id y el client_secret de Google")
	ErrSinConexion    = errors.New("backups: no hay una conexion en curso")
	ErrNoReintentable = errors.New("backups: solo se reintenta una subida en ERROR")
	ErrNoExiste       = dominio.ErrBackupNoExiste
	ErrSinDispositivo = errors.New("pedido sin dispositivo de sesion")
)

// Estados de drive_conexion.
const (
	ConexionDesconectada = "DESCONECTADA"
	ConexionConectada    = "CONECTADA"
	ConexionReautorizar  = "REAUTORIZAR"
)

// Estados de backup.estado.
const (
	BackupCreado   = dominio.BackupCreado
	BackupFallido  = dominio.BackupFallido
	BackupSinFrase = dominio.BackupSinFrase
)

// Codigos cortos de backup.error.
const (
	ErrorFalloCrear = "fallo_crear"
	ErrorSinFrase   = "sin_frase"
)

// Autorizador verifica el PIN del Duenio (usuarios.Servicio).
type Autorizador interface {
	RequierePIN(ctx context.Context, s usuarios.Solicitud) (usuarios.Autorizacion, error)
}

// Repositorio es el puerto de persistencia de backup, backup_subida y
// drive_conexion (adaptadores/sqlite). Cada metodo recibe el ejecutor de quien llama.
type Repositorio interface {
	BytesSubidos(ctx context.Context, q db.Ejecutor) (int64, error)
	InsertarBackup(ctx context.Context, q db.Ejecutor, b dominio.Backup, ahora time.Time) (int64, error)
	EncolarSubida(ctx context.Context, q db.Ejecutor, backupID int64, ahora time.Time) error
	Conexion(ctx context.Context, q db.Ejecutor) (dominio.Conexion, error)
	ListarBackups(ctx context.Context, q db.Ejecutor, limite int) ([]dominio.Backup, error)
	ObtenerSubida(ctx context.Context, q db.Ejecutor, backupID int64) (dominio.Subida, error)
	ReintentarSubida(ctx context.Context, q db.Ejecutor, backupID int64, ahora time.Time) (bool, error)
	UltimoZSinBackup(ctx context.Context, q db.Ejecutor) (int64, bool, error)

	// Cola de subida (subidor.go).
	ObtenerBackup(ctx context.Context, q db.Ejecutor, id int64) (dominio.Backup, error)
	SiguienteVencida(ctx context.Context, q db.Ejecutor, ahora time.Time) (int64, bool, error)
	IniciarIntento(ctx context.Context, q db.Ejecutor, backupID int64, ahora time.Time) (bool, error)
	GuardarDriveFileID(ctx context.Context, q db.Ejecutor, backupID int64, id string, ahora time.Time) error
	MarcarSubido(ctx context.Context, q db.Ejecutor, backupID int64, ahora time.Time) error
	ProgramarReintento(ctx context.Context, q db.Ejecutor, backupID int64, proximo time.Time, codigo string, ahora time.Time) error
	MarcarError(ctx context.Context, q db.Ejecutor, backupID int64, codigo string, ahora time.Time) error
	SoltarSinGastar(ctx context.Context, q db.Ejecutor, backupID int64, ahora time.Time) error
	RecuperarSubiendo(ctx context.Context, q db.Ejecutor, ahora time.Time) error
	RecuperarSubiendoViejas(ctx context.Context, q db.Ejecutor, antes, ahora time.Time) (int, error)

	// Conexion (conexion.go).
	LimpiarIDsPendientes(ctx context.Context, q db.Ejecutor, ahora time.Time) error
	FijarConectada(ctx context.Context, q db.Ejecutor, ahora time.Time, limpiarCarpeta bool) error
	FijarDesconectada(ctx context.Context, q db.Ejecutor, ahora time.Time) error
	FijarReautorizar(ctx context.Context, q db.Ejecutor, ahora time.Time) error
	GuardarCarpeta(ctx context.Context, q db.Ejecutor, id string, ahora time.Time) (string, error)
	LimpiarCarpeta(ctx context.Context, q db.Ejecutor, ahora time.Time) error
}

// AlmacenSecretos guarda client_id, client_secret y refresh_token cifrados.
type AlmacenSecretos interface {
	Guardar(ctx context.Context, q db.Ejecutor, ahora time.Time, cli dominio.ClienteOAuth, refresh registro.Secreto) error
	Cliente(ctx context.Context, q db.Ejecutor) (dominio.ClienteOAuth, bool, error)
	RefreshToken(ctx context.Context, q db.Ejecutor) (registro.Secreto, bool, error)
	Borrar(ctx context.Context, q db.Ejecutor) error
}

// AlmacenFrase guarda la clave derivada de la frase del Duenio, cifrada con la clave de datos (ADR 0063).
type AlmacenFrase interface {
	// Guardar escribe o reemplaza la clave; devuelve true si ya habia una (tambien si era ilegible).
	Guardar(ctx context.Context, q db.Ejecutor, ahora time.Time, cf *cifrado.ClaveFrase) (reemplazo bool, err error)
	// Leer devuelve la clave y cuando se cargo; false si no hay. Fila danada: dominio.ErrFraseIlegible.
	Leer(ctx context.Context, q db.Ejecutor) (*cifrado.ClaveFrase, time.Time, bool, error)
}

// Deps son las dependencias del servicio.
type Deps struct {
	Base        *db.Base
	Reloj       reloj.Reloj
	Auditoria   *auditoria.Servicio
	Autorizador Autorizador
	Repo        Repositorio
	Secretos    AlmacenSecretos
	Frase       AlmacenFrase
	// CrearPaquete escribe el .posbkp del turno y devuelve su ruta (backups.CrearConClave).
	CrearPaquete func(ctx context.Context, cf *cifrado.ClaveFrase, turnoID int64) (string, error)
	Auth         dominio.AutorizacionDrive
	Archivos     dominio.ArchivosDrive
	DirBackups   string // carpeta de los .posbkp (backup.archivo es el nombre base)
	DuenoID      int64
	// DispositivoID es la caja a la que se anota la subida a Drive (0 = no se audita).
	DispositivoID int64
	Logger        *slog.Logger
	// AzarPermil da el azar del jitter de EsperaSubida en milesimas (0..1000;
	// 500 = sin jitter). nil = math/rand/v2. Entero para respetar la regla sin float.
	AzarPermil func() int
	// AnotarPrueba deja la marca de la ultima restauracion probada (backups.RegistrarRestauracionPrueba).
	AnotarPrueba func(ahora time.Time) error
	// SondeoAutomatico lanza el sondeo del codigo en una goroutine al conectar
	// (cmd/server). Las pruebas lo dejan en false y llaman a Sondear.
	SondeoAutomatico bool
	// InvalidarToken descarta el access token cacheado (al guardar o borrar los
	// secretos). nil = nada que descartar.
	InvalidarToken func()
}

// Servicio es el caso de uso del backup en Drive.
type Servicio struct {
	d Deps

	mu    sync.Mutex
	curso *enCurso // conexion en curso (solo memoria: el device_code nunca persiste)

	pasada    sync.Mutex       // una subida a la vez
	sesiones  map[int64]string // URL de sesion de subida por backup (credencial: solo memoria)
	carpetaOK string           // carpeta creada o confirmada en esta vida del proceso
	despertar chan struct{}
	avance    sync.Map // id de backup -> puntos básicos subidos (solo mientras sube)

	copiando atomic.Bool // una copia a mano a la vez

	muFrase sync.Mutex // cambiar la frase y crear un backup no se cruzan: la copia lleva la clave con que se cifro

	sondeos sync.WaitGroup // sondeos automaticos en marcha (Detener los espera)
}

func Nuevo(d Deps) *Servicio {
	if d.Logger == nil {
		d.Logger = slog.Default()
	}
	return &Servicio{d: d, sesiones: map[int64]string{}, despertar: make(chan struct{}, 1)}
}

// Subida y Backup son las filas de backup_subida y backup (ver dominio).
type (
	Subida = dominio.Subida
	Backup = dominio.Backup
)

// ConexionEnCurso es el codigo que el Duenio ingresa en google.com/device.
type ConexionEnCurso struct {
	CodigoUsuario   string
	URLVerificacion string
	VenceEn         time.Time
}

// EstadoDrive es lo que muestra la pantalla: nunca secretos.
type EstadoDrive struct {
	Estado       string // ConexionDesconectada | ConexionConectada | ConexionReautorizar
	TieneCliente bool
	Conexion     *ConexionEnCurso // nil si no hay conexion en curso
	// EspacioUsado: lo que este POS subió; nil si Drive está desconectada.
	EspacioUsado *int64
}

// Progreso dice cuánto va de una subida en curso, en puntos básicos.
func (s *Servicio) Progreso(backupID int64) (int, bool) {
	v, ok := s.avance.Load(backupID)
	if !ok {
		return 0, false
	}
	pb, ok := v.(int)
	return pb, ok
}

// RegistrarBackup anota el resultado del backup local del Z (despues del
// commit). ruta es el .posbkp creado (vacia si errCrear != nil o sinFrase).
// Calcula tamano y sha256 del archivo; inserta backup y, si Drive esta
// CONECTADA o REAUTORIZAR y el backup es CREADO, backup_subida PENDIENTE con
// proximo_intento = ahora. Un backup FALLIDO o SIN_FRASE no devuelve error.
// Nunca llama a Drive: el cierre no espera a la subida.
func (s *Servicio) RegistrarBackup(ctx context.Context, turnoID int64, ruta string, errCrear error, sinFrase bool) error {
	b := dominio.Backup{TurnoID: turnoID}
	switch {
	case sinFrase:
		b.Estado, b.Error = BackupSinFrase, ErrorSinFrase
	case errCrear != nil || ruta == "":
		b.Estado, b.Error = BackupFallido, ErrorFalloCrear
	default:
		tam, sha, err := huella(ruta)
		if err != nil {
			s.d.Logger.Warn("backup: no se pudo leer el archivo creado", "turno", turnoID, "error", ErrorFalloCrear)
			b.Estado, b.Error = BackupFallido, ErrorFalloCrear
			break
		}
		b.Estado, b.Archivo, b.TamanoBytes, b.SHA256 = BackupCreado, filepath.Base(ruta), tam, sha
	}
	if errCrear != nil && !errors.Is(errCrear, errCorteZ) {
		s.d.Logger.Warn("backup: no se pudo crear el backup local", "turno", turnoID, "error", ErrorFalloCrear)
	}

	encolado := false
	err := s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := s.d.Reloj.Ahora()
		id, err := s.d.Repo.InsertarBackup(ctx, tx, b, ahora)
		if err != nil {
			return err
		}
		if b.Estado != BackupCreado {
			return nil
		}
		c, err := s.d.Repo.Conexion(ctx, tx)
		if err != nil {
			return err
		}
		if c.Estado == ConexionDesconectada {
			return nil
		}
		encolado = true
		return s.d.Repo.EncolarSubida(ctx, tx, id, ahora)
	})
	if err != nil {
		return fmt.Errorf("registrar backup del turno %d: %w", turnoID, err)
	}
	if encolado {
		s.Despertar()
	}
	if b.Estado == BackupCreado { // ya confirmada: una copia que no salió no hace lugar borrando las viejas
		s.recortarCopias(ctx)
	}
	return nil
}

// huella devuelve el tamano y el sha256 (hex) del archivo.
func huella(ruta string) (int64, string, error) {
	f, err := os.Open(ruta)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return 0, "", err
	}
	return n, hex.EncodeToString(h.Sum(nil)), nil
}

// Estado devuelve el estado de la conexion con Drive para la pantalla (nunca secretos).
func (s *Servicio) Estado(ctx context.Context) (EstadoDrive, error) {
	c, err := s.d.Repo.Conexion(ctx, s.d.Base.Lector())
	if err != nil {
		return EstadoDrive{}, err
	}
	_, tiene, err := s.d.Secretos.Cliente(ctx, s.d.Base.Lector())
	if err != nil {
		return EstadoDrive{}, err
	}
	out := EstadoDrive{Estado: c.Estado, TieneCliente: tiene}
	if c.Estado != ConexionDesconectada {
		total, err := s.d.Repo.BytesSubidos(ctx, s.d.Base.Lector())
		if err != nil {
			return EstadoDrive{}, err
		}
		out.EspacioUsado = &total
	}
	s.mu.Lock()
	if s.curso != nil && s.curso.VenceEn.After(s.d.Reloj.Ahora()) {
		cp := s.curso.ConexionEnCurso
		out.Conexion = &cp
	}
	s.mu.Unlock()
	return out, nil
}

// Listar devuelve los ultimos backups, el mas reciente primero (1 a 100; por defecto 10).
func (s *Servicio) Listar(ctx context.Context, limite int) ([]Backup, error) {
	if limite <= 0 {
		limite = 10
	}
	limite = min(limite, 100)
	return s.d.Repo.ListarBackups(ctx, s.d.Base.Lector(), limite)
}

// EnDisco dice si el archivo de una copia sigue en la carpeta de backups: la fila queda aunque se haya borrado. Solo mira
// que exista; que esté sano lo controla CopiaLocal al recuperar. Si no se puede saber, no lo da por borrado.
func (s *Servicio) EnDisco(b Backup) bool {
	if b.Estado != BackupCreado || b.Archivo == "" {
		return false
	}
	_, err := os.Lstat(filepath.Join(s.d.DirBackups, filepath.Base(b.Archivo)))
	return !errors.Is(err, os.ErrNotExist)
}

// Reintentar pasa una subida de ERROR a PENDIENTE (sin PIN) y despierta la cola.
// Fuera de ERROR: ErrNoReintentable; backup inexistente o sin cola: ErrNoExiste.
func (s *Servicio) Reintentar(ctx context.Context, backupID int64) error {
	err := s.d.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		sub, err := s.d.Repo.ObtenerSubida(ctx, tx, backupID)
		if errors.Is(err, ErrNoExiste) {
			return ErrNoExiste
		}
		if err != nil {
			return err
		}
		if _, ok := dominio.Transicion(sub.Estado, dominio.EventoReintentar); !ok {
			return ErrNoReintentable
		}
		ok, err := s.d.Repo.ReintentarSubida(ctx, tx, backupID, s.d.Reloj.Ahora())
		if err != nil {
			return err
		}
		if !ok {
			return ErrNoReintentable
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.Despertar()
	return nil
}
