package dominio

import "time"

// Subida es la fila de backup_subida (cola técnica de la subida a Drive).
type Subida struct {
	Estado         EstadoSubida
	DriveFileID    string
	Intentos       int
	ProximoIntento *time.Time
	UltimoError    string // lista cerrada ErroresCortos
	SubidoEn       *time.Time
}

// Backup es la fila de backup con su subida (nil si no hay cola).
type Backup struct {
	ID          int64
	TurnoID     int64
	Estado      string // CREADO | FALLIDO | SIN_FRASE
	Archivo     string // nombre base, sin ruta
	TamanoBytes int64
	SHA256      string
	Error       string // código corto: fallo_crear | sin_frase
	CreadoEn    time.Time
	Subida      *Subida
}

// Conexion es la fila única de drive_conexion.
type Conexion struct {
	Estado      string // DESCONECTADA | CONECTADA | REAUTORIZAR
	CarpetaID   string
	ConectadaEn *time.Time
}
