package dominio

import (
	"errors"
	"time"
)

// ErrBackupNoExiste lo devuelve el repositorio cuando no hay backup (o cola) con ese id.
var ErrBackupNoExiste = errors.New("backups: no existe")

// Estados de backup.estado.
const (
	BackupCreado   = "CREADO"
	BackupFallido  = "FALLIDO"
	BackupSinFrase = "SIN_FRASE"
)

// EstadosBackup lista todos los estados de backup.estado (la prueba de contrato recorre esta lista).
var EstadosBackup = []string{BackupCreado, BackupFallido, BackupSinFrase}

// EstadosSubida lista todos los estados de backup_subida.estado.
var EstadosSubida = []EstadoSubida{SubidaPendiente, SubidaSubiendo, SubidaSubida, SubidaError}

// Subida es la fila de backup_subida (cola técnica de la subida a Drive).
type Subida struct {
	Estado         EstadoSubida
	DriveFileID    string
	Intentos       int
	ProximoIntento *time.Time
	UltimoError    string // lista cerrada ErroresCortos
	SubidoEn       *time.Time
}

// Orígenes de backup.origen.
const (
	OrigenCierreZ = "CIERRE_Z"
	OrigenManual  = "MANUAL"
	// OrigenActualizacion es la copia previa a actualizar el sistema (RF-74).
	OrigenActualizacion = "ACTUALIZACION"
)

// Backup es la fila de backup con su subida (nil si no hay cola).
type Backup struct {
	ID          int64
	TurnoID     int64  // 0 en una copia a mano
	Origen      string // OrigenCierreZ (por defecto) u OrigenManual
	Estado      string // CREADO | FALLIDO | SIN_FRASE
	Archivo     string // nombre base, sin ruta
	TamanoBytes int64
	SHA256      string
	Error       string // código corto: fallo_crear | sin_frase
	CreadoEn    time.Time
	Subida      *Subida
	// CajeroNombre solo viene al listar: el del turno cerrado o quien pidió la copia a mano. Vacío = no se sabe.
	CajeroNombre string
}

// Conexion es la fila única de drive_conexion.
type Conexion struct {
	Estado      string // DESCONECTADA | CONECTADA | REAUTORIZAR
	CarpetaID   string
	ConectadaEn *time.Time
}

// SinTurno dice si la copia no viene de un Cierre Z.
func (b Backup) SinTurno() bool { return b.Origen == OrigenManual || b.Origen == OrigenActualizacion }
