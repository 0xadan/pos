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
)

// MotivosARevisar es la lista exacta de códigos que viajan en `motivo_a_revisar` (contrato con el frontend).
func MotivosARevisar() []MotivoARevisar {
	return []MotivoARevisar{MotivoTipo, MotivoCuentaApagada, MotivoAntesDeActivar, MotivoTope, MotivoVencido, MotivoVinculado, MotivoRubroNoHabilitado}
}

// ElegibleRN23 decide si un cobro se factura solo: tipo, venta vinculada, cuenta activa,
// fecha desde la activación, tope (>=, 0 = sin tope) y plazo de 5 días. Función pura.
func ElegibleRN23(c CobroRecibido, cfg ConfigFacturacionCuenta, tope dinero.Centavos, ahora time.Time) (bool, MotivoARevisar) {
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
	if tope > 0 && c.Monto >= tope {
		return false, MotivoTope
	}
	if ahora.Sub(c.FechaPago) > LimiteDiasFacturacionCobro*24*time.Hour {
		return false, MotivoVencido
	}
	return true, MotivoNinguno
}
