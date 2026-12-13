// Package dominio: puertos y reglas puras del backup en Drive (RF-25, RN-07).
package dominio

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"pos/backend/internal/shared/registro"
)

// TamanoTrozo es el tamano de cada trozo de una subida resumable: 8 MiB,
// multiplo de 256 KiB (salvo el ultimo trozo).
const TamanoTrozo = 8 << 20

// AlcanceDrive es el unico alcance que se pide (no sensible).
const AlcanceDrive = "https://www.googleapis.com/auth/drive.file"

var (
	ErrSinRed       = errors.New("drive: sin red")
	ErrServidor     = errors.New("drive: error del servidor")
	ErrNoAutorizado = errors.New("drive: no autorizado")
	ErrReautorizar  = errors.New("drive: hay que volver a conectar")
	ErrDriveLleno   = errors.New("drive: sin espacio")
	ErrYaExiste     = errors.New("drive: ya existe")
	ErrNoExiste     = errors.New("drive: no existe")
	ErrRechazado    = errors.New("drive: rechazado")

	// ErrSubidaCambio: un UPDATE de cierre no encontro la subida en el estado esperado.
	ErrSubidaCambio = errors.New("backups: la subida ya no estaba en el estado esperado")

	// Al sondear el codigo de dispositivo (no son fallas: son la espera normal).
	ErrAutorizacionPendiente = errors.New("drive: autorizacion pendiente")
	ErrSondearMasLento       = errors.New("drive: sondear mas espaciado")
	ErrAccesoDenegado        = errors.New("drive: el usuario rechazo el acceso")
)

// ErrLimite es 429 o 403 rateLimitExceeded/userRateLimitExceeded.
type ErrLimite struct{ RetryAfter time.Duration }

func (ErrLimite) Error() string { return "drive: límite de pedidos" }

// ClienteOAuth son las credenciales de la app de Google del Dueno.
type ClienteOAuth struct {
	ClientID     string
	ClientSecret registro.Secreto
}

// CodigoDispositivo es la respuesta de device/code. DeviceCode nunca se persiste.
type CodigoDispositivo struct {
	DeviceCode      registro.Secreto
	CodigoUsuario   string
	URLVerificacion string
	ExpiraEn        time.Duration
	Intervalo       time.Duration
}

// TokensDrive es el resultado de un sondeo exitoso.
type TokensDrive struct {
	AccessToken  registro.Secreto
	RefreshToken registro.Secreto
	ExpiraEn     time.Duration
}

// AccesoDrive es un access token renovado (el refresh token no cambia).
type AccesoDrive struct {
	AccessToken registro.Secreto
	ExpiraEn    time.Duration
}

// AutorizacionDrive es el puerto del device flow de Google (host oauth2).
// Sondear devuelve ErrAutorizacionPendiente, ErrSondearMasLento o
// ErrAccesoDenegado mientras no hay tokens; un invalid_grant es ErrReautorizar.
type AutorizacionDrive interface {
	PedirCodigo(ctx context.Context, clientID string) (CodigoDispositivo, error)
	Sondear(ctx context.Context, cli ClienteOAuth, deviceCode string) (TokensDrive, error)
	Refrescar(ctx context.Context, cli ClienteOAuth, refreshToken string) (AccesoDrive, error)
	Revocar(ctx context.Context, token string) error
}

// FuenteToken da el access token vigente (en memoria, renueva 60 s antes de
// vencer). Invalidar descarta el token cacheado (tras un 401).
type FuenteToken interface {
	Token(ctx context.Context) (string, error)
	Invalidar()
}

// ArchivoDrive es lo que Drive informa de un archivo (files.get).
type ArchivoDrive struct {
	ID            string
	Nombre        string
	Tamano        int64
	SHA256        string // sha256Checksum; vacio si Drive no lo informa
	Padres        []string
	AppProperties map[string]string
}

// MetaSubida son los metadatos con que se abre una subida resumable.
type MetaSubida struct {
	ID            string
	Nombre        string
	CarpetaID     string
	Total         int64
	AppProperties map[string]string
}

// ProgresoSubida: Recibido son los bytes que Drive ya tiene; Archivo no es nil
// solo cuando la subida termino (200/201).
type ProgresoSubida struct {
	Recibido int64
	Archivo  *ArchivoDrive
}

// ArchivosDrive es el puerto de archivos (host www.googleapis.com). El token
// sale de la FuenteToken del adaptador; un 401 refresca una sola vez.
// Errores: ErrSinRed, ErrLimite, ErrServidor, ErrNoAutorizado, ErrReautorizar,
// ErrDriveLleno, ErrYaExiste (409), ErrNoExiste (404), ErrRechazado.
type ArchivosDrive interface {
	GenerarID(ctx context.Context) (string, error)
	CrearCarpeta(ctx context.Context, id, nombre string) error
	Obtener(ctx context.Context, id string) (ArchivoDrive, error)
	// IniciarSubida devuelve la URL de sesion (credencial: solo en memoria).
	IniciarSubida(ctx context.Context, m MetaSubida) (sesion string, err error)
	// SubirTrozo envia datos desde el byte `desde` de un total de `total`.
	SubirTrozo(ctx context.Context, sesion string, desde int64, datos []byte, total int64) (ProgresoSubida, error)
	ConsultarSubida(ctx context.Context, sesion string, total int64) (ProgresoSubida, error)
}

// Las credenciales no salen en logs ni en errores aunque se formateen enteras
// (%v, %+v, %#v, slog): los campos secretos ya son registro.Secreto y estos
// metodos cubren tambien el volcado de la estructura completa.

func (c ClienteOAuth) String() string {
	return "ClienteOAuth{" + c.ClientID + ", " + registro.Redactado + "}"
}
func (c ClienteOAuth) GoString() string { return c.String() }
func (c ClienteOAuth) LogValue() slog.Value {
	return slog.StringValue(c.String())
}

func (CodigoDispositivo) String() string     { return "CodigoDispositivo{" + registro.Redactado + "}" }
func (c CodigoDispositivo) GoString() string { return c.String() }
func (c CodigoDispositivo) LogValue() slog.Value {
	return slog.StringValue(c.String())
}

func (TokensDrive) String() string     { return "TokensDrive{" + registro.Redactado + "}" }
func (t TokensDrive) GoString() string { return t.String() }
func (t TokensDrive) LogValue() slog.Value {
	return slog.StringValue(t.String())
}

func (AccesoDrive) String() string     { return "AccesoDrive{" + registro.Redactado + "}" }
func (a AccesoDrive) GoString() string { return a.String() }
func (a AccesoDrive) LogValue() slog.Value {
	return slog.StringValue(a.String())
}
