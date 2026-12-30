package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// LimiteDiasFacturacionCobro es el plazo (días corridos desde fecha_pago) para facturar solo (RN-23.4, RN-19).
const LimiteDiasFacturacionCobro = 5

// ConfigFacturacionCuenta es la configuración de facturación automática de una cuenta (RF-81).
type ConfigFacturacionCuenta struct {
	Activo  bool
	Desde   time.Time
	RubroID int64
}

// MotivoARevisar dice por qué un cobro no se factura solo.
type MotivoARevisar string

// Motivos de RN-23.
const (
	MotivoNinguno        MotivoARevisar = ""
	MotivoTipo           MotivoARevisar = "tipo"
	MotivoCuentaApagada  MotivoARevisar = "cuenta_apagada"
	MotivoAntesDeActivar MotivoARevisar = "antes_de_activar"
	MotivoTope           MotivoARevisar = "tope"
	MotivoVencido        MotivoARevisar = "vencido"
	MotivoVinculado      MotivoARevisar = "vinculado"
	// MotivoRubroNoHabilitado: el CUIT de la cuenta ya no habilita el rubro elegido (AD-4, lo decide el worker).
	MotivoRubroNoHabilitado MotivoARevisar = "rubro_no_habilitado"
	// MotivoPagoAnotado: puede ser un pago que ya se anotó a mano, con su propia factura (ADR 0085).
	MotivoPagoAnotado MotivoARevisar = "pago_anotado"
	// MotivoMontoDistintoVenta: hay una venta cobrada a mano por la misma cuenta, a esa hora, con otro monto (ADR 0100).
	MotivoMontoDistintoVenta MotivoARevisar = "monto_distinto_venta"
	// MotivoCobroAbierto: la caja está esperando una transferencia igual (venta o cuenta corriente): no se factura
	// sola hasta que se sepa si es esa.
	MotivoCobroAbierto MotivoARevisar = "cobro_abierto"
	// MotivoTicketEnEspera: coincidía con un ticket sin cobrar cuando llegó; lo resuelve el cobro de ese ticket o una
	// persona (ADR 0113).
	MotivoTicketEnEspera MotivoARevisar = "ticket_en_espera"
	// MotivoDevuelto: Mercado Pago devolvió parte o todo, o ya no lo muestra como acreditado (ADR 0114).
	MotivoDevuelto MotivoARevisar = "devuelto"
)

// MotivoRestaurado: el cobro es anterior a la última recuperación de una copia: puede haberse facturado después de ella.
// MotivoNoFigura: la búsqueda de Mercado Pago no lo trae como acreditado (ADR 0114).
const (
	MotivoRestaurado MotivoARevisar = "restaurado"
	MotivoNoFigura   MotivoARevisar = "no_figura"
	// MotivoFiadoFacturado: puede ser el pago de un fiado que ya tiene factura (RN-23.3, propuesta 0124).
	MotivoFiadoFacturado MotivoARevisar = "fiado_facturado"
	// MotivoVentaSinSistema: hay ventas hechas sin sistema de esa cuenta sin pasar o sin unir a su cobro (RN-23.7).
	MotivoVentaSinSistema MotivoARevisar = "venta_sin_sistema"
)

// MotivosARevisar es la lista exacta de códigos que viajan en `motivo_a_revisar` (contrato con el frontend).
func MotivosARevisar() []MotivoARevisar {
	return []MotivoARevisar{MotivoTipo, MotivoCuentaApagada, MotivoAntesDeActivar, MotivoTope, MotivoVencido, MotivoVinculado, MotivoRubroNoHabilitado, MotivoPagoAnotado, MotivoMontoDistintoVenta, MotivoCobroAbierto, MotivoTicketEnEspera, MotivoDevuelto, MotivoRestaurado, MotivoNoFigura, MotivoFiadoFacturado, MotivoVentaSinSistema}
}

// ReglaTope es la regla de RN-09 (monto igual o superior al tope); la canónica es fiscal/dominio.ExigeIdentificacion
// y llega inyectada desde main.go.
type ReglaTope func(monto, tope dinero.Centavos) bool

// SuperaTope aplica RN-09 con la regla inyectada: tope 0 (o negativo) = sin tope y no consulta la regla; sin regla y
// tope > 0 falla cerrado (true).
func SuperaTope(exige ReglaTope, monto, tope dinero.Centavos) bool {
	if tope <= 0 {
		return false
	}
	if exige == nil {
		return true
	}
	return exige(monto, tope)
}

// ElegibleRN23 decide si un cobro se factura solo: tipo, venta vinculada, cuenta activa,
// fecha desde la activación, tope (RN-09 con la regla inyectada; 0 = sin tope) y plazo de 5 días. Función pura.
func ElegibleRN23(c CobroRecibido, cfg ConfigFacturacionCuenta, tope dinero.Centavos, exige ReglaTope, ahora time.Time) (bool, MotivoARevisar) {
	if c.Tipo != TipoCobroTransferenciaCVU && c.Tipo != TipoCobroEnvioMP {
		return false, MotivoTipo
	}
	if c.PagoID != nil {
		return false, MotivoVinculado
	}
	if !cfg.Activo {
		return false, MotivoCuentaApagada
	}
	if c.FechaPago.Before(cfg.Desde) {
		return false, MotivoAntesDeActivar
	}
	if SuperaTope(exige, c.Monto, tope) {
		return false, MotivoTope
	}
	if ahora.Sub(c.FechaPago) > LimiteDiasFacturacionCobro*24*time.Hour {
		return false, MotivoVencido
	}
	return true, MotivoNinguno
}
