package servicio

import (
	"fmt"
	"time"

	"pos/backend/internal/pos/dominio"
)

// Espera ante el 429 de Mercado Pago ("demasiados pedidos"). El límite es por
// token, así que la espera es por cuenta (ADR 0031). Todo el estado vive en
// memoria: al reiniciar se vuelve al ritmo normal.
const (
	// esperaMinimaMP y esperaMaximaMP acotan un Retry-After ilegible o absurdo.
	esperaMinimaMP = 2 * time.Second
	esperaMaximaMP = 120 * time.Second
	// limiteHastaManual: con la espera sostenida este tiempo se habilita
	// "Pasar a Manual" (RF-77).
	limiteHastaManual = 60 * time.Second

	avisoLimiteManual = "Mercado Pago sigue pidiendo esperar. Si el cliente ya pagó con el QR, cobrá QR a mano en esta cuenta; si no, que no escanee el QR de la caja."
)

// escalonLimiteMP es la espera sin Retry-After: 4, 8, 16 y 30 s (después 30 s).
var escalonLimiteMP = [...]time.Duration{4 * time.Second, 8 * time.Second, 16 * time.Second, 30 * time.Second}

// rachaLimiteMP son los 429 seguidos de una cuenta. El valor cero es "sin racha".
type rachaLimiteMP struct {
	Desde    time.Time // primer 429 de la racha
	Seguidos int
}

// Registrar anota un 429 y devuelve cuánto esperar hasta la próxima consulta.
// retryAfter cero: sin encabezado.
func (r *rachaLimiteMP) Registrar(ahora time.Time, retryAfter time.Duration) time.Duration {
	if !r.Activa() {
		r.Desde = ahora
	}
	r.Seguidos++
	if retryAfter > 0 {
		return min(max(retryAfter, esperaMinimaMP), esperaMaximaMP)
	}
	return escalonLimiteMP[min(r.Seguidos, len(escalonLimiteMP))-1]
}

// Activa indica si hay una racha en curso.
func (r rachaLimiteMP) Activa() bool { return !r.Desde.IsZero() }

// HabilitaManual indica si la racha ya duró lo suficiente.
func (r rachaLimiteMP) HabilitaManual(ahora time.Time) bool {
	return r.Activa() && ahora.Sub(r.Desde) >= limiteHastaManual
}

// Cerrar borra la racha: llegó una respuesta válida.
func (r *rachaLimiteMP) Cerrar() { *r = rachaLimiteMP{} }

// EsperaMP es el 429 de Mercado Pago tal como llega a pos. Espera cero: sin
// Retry-After (la fija el poller).
type EsperaMP struct{ Espera time.Duration }

var errEsperaMP = &dominio.Error{Codigo: "mp_limite", Mensaje: "Mercado Pago pide esperar un momento."}

func (e *EsperaMP) Error() string { return errEsperaMP.Error() }

// Unwrap da el código mp_limite a errors.As sobre *dominio.Error.
func (e *EsperaMP) Unwrap() error { return errEsperaMP }

// errProbarEn es lo que ve el cajero si pide verificar o cancelar antes de la
// próxima consulta permitida.
func errProbarEn(resto time.Duration) error {
	n := int((resto + time.Second - 1) / time.Second)
	return &dominio.Error{Codigo: "mp_limite", Mensaje: fmt.Sprintf("Mercado Pago pide esperar. Probá en %d s.", max(n, 1))}
}
