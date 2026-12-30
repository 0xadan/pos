package dominio

import (
	"strconv"
	"time"

	"pos/backend/internal/shared/dinero"
)

// «Esperar transferencia» en el cobro de cuenta (RF-08, RF-21, RN-03, ADR 0102): la detección de la caja, sin orden y
// con confirmación del cajero.

// Estados de la espera: los del intento de cobro (7.4) que aplican a una transferencia.
const (
	EsperaAbierta   = "EsperandoPago"
	EsperaAprobada  = "Aprobado"
	EsperaCancelada = "Cancelado"
)

// MargenIndexadoTransferencia es lo que se sigue buscando después de la ventana: Mercado Pago tarda en indexar un pago.
const MargenIndexadoTransferencia = 30 * time.Second

// TopeBuscarDeNuevo es hasta cuánto después de abrir la espera llega «Buscar de nuevo».
const TopeBuscarDeNuevo = 12 * time.Hour

var (
	ErrTransferenciaApagada    = &Error{Codigo: "no_disponible", Mensaje: "El cobro automático por transferencia está apagado."}
	ErrEsperaNoExiste          = &Error{Codigo: "no_existe", Mensaje: "Esa espera no existe."}
	ErrEsperaYaAbierta         = &Error{Codigo: "espera_abierta", Mensaje: "Ya se está esperando una transferencia de este cliente."}
	ErrEsperaCerrada           = &Error{Codigo: "espera_cerrada", Mensaje: "Esa espera ya se cerró."}
	ErrTransferenciaNoOfrecida = &Error{Codigo: "transferencia_no_ofrecida", Mensaje: "Esa transferencia no está en la lista. Elegí otra."}
	ErrTransferenciaUsada      = &Error{Codigo: "transferencia_usada", Mensaje: "Esa transferencia ya se usó. Elegí otra."}
)

// EsperaMP es un 429 de Mercado Pago, con la espera que pidió.
type EsperaMP struct{ Espera time.Duration }

func (*EsperaMP) Error() string { return "Mercado Pago pide esperar" }

// TransferenciaCC es una transferencia informada por Mercado Pago que espera «Confirmar». Nunca lleva datos del pagador.
type TransferenciaCC struct {
	ID            int64           `json:"id"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	Creado        time.Time       `json:"creado"`
	E2EFin        string          `json:"e2e_fin"`
	// ComisionCentavos (RN-26) es interna: la API no la devuelve.
	ComisionCentavos *dinero.Centavos `json:"comision_centavos,omitempty"`
}

// IDExternoMP es el ID externo del pago en el registro (RN-12): mp:<id>.
func IDExternoMP(id int64) string { return "mp:" + strconv.FormatInt(id, 10) }

// EsperaTransferencia es una espera guardada.
type EsperaTransferencia struct {
	ID, ClienteID, CuentaCobroID int64
	MontoCentavos                dinero.Centavos
	Estado, ClaveSolicitud       string
	Desde, VenceEn, CreatedAt    time.Time
	Nota                         *string
	Receptor                     *ReceptorCC
	AFavor, Imprimir             bool
	UsuarioID                    int64
	// DispositivoID: quien inició la espera; nil en las anteriores a la migración 0135.
	DispositivoID *int64
	Candidatas    []TransferenciaCC
	PagoID        *int64
}

// EsperaDeCuenta es una espera abierta como se lista en la caja y en el Cierre Z: sin nada de quien pagó.
type EsperaDeCuenta struct {
	EsperaID, ClienteID int64
	ClienteNombre       string
	MontoCentavos       dinero.Centavos
	Llego               bool // hay al menos una transferencia sin usar para confirmar
}

// HastaBuscarDeNuevo es hasta dónde busca «Buscar de nuevo»: el momento en que se toca, con el tope y nunca antes de que
// venza la ventana de RN-03.
func (e EsperaTransferencia) HastaBuscarDeNuevo(ahora time.Time) time.Time {
	hasta := ahora
	if tope := e.CreatedAt.Add(TopeBuscarDeNuevo); hasta.After(tope) {
		hasta = tope
	}
	if hasta.Before(e.VenceEn) {
		return e.VenceEn
	}
	return hasta
}

// Buscando dice si todavía se consulta a Mercado Pago por ella.
func (e EsperaTransferencia) Buscando(ahora time.Time) bool {
	return e.Estado == EsperaAbierta && !ahora.After(e.VenceEn.Add(MargenIndexadoTransferencia))
}
