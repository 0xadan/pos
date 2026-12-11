package dominio

import (
	"context"

	"pos/backend/internal/shared/registro"
)

// Credencial es el par certificado y clave PEM de un CUIT. La clave es un
// Secreto: nunca se escribe en logs.
type Credencial struct {
	CertPEM  []byte
	ClavePEM registro.Secreto
	// Huella es el SHA-256 (hex) del certificado; la completa el repositorio.
	Huella string
}

// WSAA es el puerto del servicio de autenticación de ARCA. Hay un adaptador
// real y uno falso.
type WSAA interface {
	// LoginCms firma el TRA con la credencial y pide el TA del servicio.
	LoginCms(ctx context.Context, cred Credencial, servicio, traXML string) (TA, error)
}

// Códigos de API de los errores de WSAA.
const (
	CodigoHoraDesfasada        = "hora_desfasada"
	CodigoTAYaEmitido          = "ta_ya_emitido"
	CodigoWSAANoDisponible     = "arca_no_disponible"
	CodigoCertificadoRechazado = "certificado_rechazado"
)

// Errores tipados de WSAA (no se reintentan a ciegas).
var (
	ErrHoraDesfasada        = &Error{CodigoHoraDesfasada, "La hora de la PC no está bien. Revisá la sincronización (NTP)."}
	ErrTAYaEmitido          = &Error{CodigoTAYaEmitido, "ARCA ya emitió un acceso para este CUIT y todavía no venció. Probá más tarde."}
	ErrWSAANoDisponible     = &Error{CodigoWSAANoDisponible, "No se pudo conectar con ARCA. Probá de nuevo en un rato."}
	ErrCertificadoRechazado = &Error{CodigoCertificadoRechazado, "ARCA no aceptó el certificado. Revisalo en su sitio."}
)
