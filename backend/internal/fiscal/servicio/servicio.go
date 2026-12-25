// Package servicio implementa los casos de uso fiscales de T-PC3-01: datos
// fiscales y certificado de cada CUIT (PIN y auditoría, RN-21) y el TA de WSAA.
package servicio

import (
	"context"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

// VerificadorPIN valida el PIN del Dueño fuera de una transacción (RN-21).
// Devuelve los errores tipados dominio.ErrPIN*.
type VerificadorPIN interface {
	VerificarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error)
	// DuenoVerificado: el Dueño entró con su PIN en este dispositivo (RF-32).
	DuenoVerificado(ctx context.Context) bool
}

// Repositorio persiste las columnas fiscales de cuit_monotributo. El alta, la
// baja y la razón social siguen en pagos. Los secretos se guardan cifrados.
type Repositorio interface {
	DuenoConPIN(ctx context.Context, q db.Ejecutor) (int64, error)
	ObtenerFiscal(ctx context.Context, q db.Ejecutor, cuit string) (dominio.CuitFiscal, bool, error)
	ListarFiscal(ctx context.Context, q db.Ejecutor) ([]dominio.CuitFiscal, error)
	GuardarDatos(ctx context.Context, tx db.Ejecutor, cuit string, d dominio.DatosFiscalesCuit, ahora time.Time) error
	GuardarCertificado(ctx context.Context, tx db.Ejecutor, cuit string, certPEM []byte, clave registro.Secreto, vence, ahora time.Time) error
	// LeerCredencial devuelve el par descifrado (con Huella). ok=false si no hay certificado.
	LeerCredencial(ctx context.Context, q db.Ejecutor, cuit string) (dominio.Credencial, bool, error)
	LeerTA(ctx context.Context, q db.Ejecutor, cuit, servicio string) (dominio.TAGuardado, bool, error)
	GuardarTA(ctx context.Context, tx db.Ejecutor, cuit, servicio string, ta dominio.TAGuardado, ahora time.Time) error
	// T-PC3-06: lectura de comprobantes para listar e imprimir y marca de entrega.
	ListarComprobantesVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.ComprobanteEmitido, error)
	ObtenerComprobanteEmitido(ctx context.Context, q db.Ejecutor, id int64) (dominio.ComprobanteEmitido, bool, error)
	NombreCondicionIVA(ctx context.Context, q db.Ejecutor, id int) (string, error)
	// FijarEntrega escribe la entrega solo en comprobantes con CAE; con soloSiVacia no pisa una entrega previa.
	FijarEntrega(ctx context.Context, tx db.Ejecutor, id int64, e dominio.Entrega, soloSiVacia bool, ahora time.Time) error
	// T-PC3-07: Nota de Crédito por devolución.
	RepoNC
	// T-PC3-08: contingencia fiscal (listado, reenviar, descartar, destrabar).
	RepoContingencia
	// T-PC3-09: topes anuales por categoría y acumulado facturado.
	ListarTopes(ctx context.Context, q db.Ejecutor) ([]dominio.TopeMonotributo, error)
	ObtenerTope(ctx context.Context, q db.Ejecutor, id int64) (dominio.TopeMonotributo, error)
	InsertarTope(ctx context.Context, tx db.Ejecutor, t dominio.TopeMonotributo, ahora time.Time) (dominio.TopeMonotributo, error)
	ActualizarTope(ctx context.Context, tx db.Ejecutor, id int64, tope dinero.Centavos, vigenciaDesde string, ahora time.Time) (dominio.TopeMonotributo, error)
	FacturadoPorCuit(ctx context.Context, q db.Ejecutor, desdeExclusivo, hasta string) (map[string]dominio.AcumuladoCuit, error)
	// T-NUE-102: lo facturado fuera del sistema.
	ListarFacturadoExterno(ctx context.Context, q db.Ejecutor, cuit string) ([]dominio.FacturadoExterno, error)
	GuardarFacturadoExterno(ctx context.Context, tx db.Ejecutor, f dominio.FacturadoExterno, ahora time.Time) (int64, error)
	BorrarFacturadoExterno(ctx context.Context, tx db.Ejecutor, id int64) error
	CuitsSinFacturadoExterno(ctx context.Context, q db.Ejecutor) ([]string, error)
	MarcarSinFacturadoExterno(ctx context.Context, tx db.Ejecutor, cuit string) (bool, error)
}

// Servicio orquesta datos fiscales, certificado y prueba de conexión.
type Servicio struct {
	base  *db.Base
	repo  Repositorio
	pin   VerificadorPIN
	reloj reloj.Reloj
	aud   *auditoria.Servicio
	ta    *ProveedorTA
	cond  *Condiciones
	fact  *ManejadorFacturacion // T-PC3-07: bloqueos de facturación en curso (nil = no se miran)
	pub   PublicadorOutbox      // T-PC3-07: publica la emisión de la NC en la transacción de la devolución
	adel  AdelantadorOutbox     // T-DIS-06: «Reintentar ahora» (nil = no conectado)
	rev   RevisorPagos          // ADR 0124: ¿la plata del pago es de un cobro ya facturado? (al rehacer su factura)
	emi   *Emisor               // T-PC3-08: candado de la serie y cliente de ARCA para destrabar (nil = sin contingencia)
}

// Acciones es el catálogo de auditoría del módulo (CONFIGURACION_CAMBIADA).
func Acciones() []string {
	return []string{auditoria.AccionConfiguracionCambiada, AccionComprobanteReenviado, AccionComprobanteDescartado, AccionSerieDestrabada, AccionNotaCreditoCobro, AccionNotaCreditoVenta,
		AccionNotaCreditoCuenta, AccionFacturaDeNuevo, AccionRubroConfirmado}
}

// Nuevo arma el servicio.
func Nuevo(b *db.Base, repo Repositorio, pin VerificadorPIN, r reloj.Reloj, aud *auditoria.Servicio) *Servicio {
	return &Servicio{base: b, repo: repo, pin: pin, reloj: r, aud: aud}
}

// ConTA configura el proveedor de TA que usa ProbarConexion.
func (s *Servicio) ConTA(p *ProveedorTA) *Servicio {
	s.ta = p
	return s
}
