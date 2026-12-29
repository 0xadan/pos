package servicio

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

// «Reintentar ahora» de Facturación pendiente (T-DIS-06; ADR 0039, 0043 y 0045).
//
// Solo adelanta el ComprobanteEmisionPedida que ya está abierto para un comprobante PendienteCAE no vencido: el worker
// corre Emitir antes de que venza la espera, con el mismo candado de la serie y la misma regla de consultar
// FECompConsultar antes de reenviar un número guardado. No publica eventos, no toca el comprobante ni libera números:
// cambia cuándo, no qué. Por eso no pide PIN ni se audita (RN-21 no lo lista y ADR 0045 §6: sin cambio de estado no se
// audita). Una serie trabada, un vencido o un rechazado siguen con su acción con PIN (Destrabar, Reenviar).

// AdelantadorOutbox adelanta un evento PENDIENTE que espera su reintento (outbox.Outbox.Adelantar).
type AdelantadorOutbox interface {
	Adelantar(ctx context.Context, id int64) (bool, error)
}

// EventoEmision es el ComprobanteEmisionPedida abierto de un comprobante, con lo justo para saber cuándo fue su último
// intento (el outbox no lo guarda aparte).
type EventoEmision struct {
	ID       int64
	Estado   string
	Intentos int
	Proximo  time.Time
	// ConError: ultimo_error no es NULL (el último intento falló). Sin error y con proximo en el futuro, el último pase
	// devolvió SeguirEn por serie ocupada (EsperaSerieOcupada).
	ConError bool
}

// EsperaMinimaReintento: «Reintentar ahora» no adelanta si el último intento fue hace menos que esto (revisión F4 de
// T-DIS-06): muchos clics no gastan los intentos del outbox ni golpean a ARCA.
const EsperaMinimaReintento = 30 * time.Second

// EmisionDetenida es el próximo intento de una emisión retenida al restaurar un backup (ADR 0083): no sale sola nunca.
// La suelta el Dueño con «Destrabar» (PIN y auditoría), después de mirar en ARCA.
var EmisionDetenida = outbox.Detenido

// ultimoIntento estima cuándo terminó el último intento: proximo_intento menos la espera que puso el outbox.
func (e EventoEmision) ultimoIntento() time.Time {
	if !e.ConError {
		return e.Proximo.Add(-EsperaSerieOcupada)
	}
	return e.Proximo.Add(-outbox.Espera(e.Intentos))
}

// ResultadoReintento dice qué hizo «Reintentar ahora».
type ResultadoReintento string

const (
	// ReintentoAdelantado: el evento esperaba y ahora le toca; el worker ya fue despertado.
	ReintentoAdelantado ResultadoReintento = "ADELANTADO"
	// ReintentoEnCurso: el worker ya lo está procesando, le toca en la próxima pasada o lo intentó hace menos de
	// EsperaMinimaReintento; no se tocó nada.
	ReintentoEnCurso ResultadoReintento = "EN_CURSO"
)

// Errores de «Reintentar ahora» (409, salvo no_existe).
var (
	ErrReintentoSerieTrabada = &dominio.Error{Codigo: "SERIE_TRABADA",
		Mensaje: "Esa factura no se vuelve a probar sola: destrabala con el PIN."}
	ErrReintentoDetenida = &dominio.Error{Codigo: "DETENIDA",
		Mensaje: "Esa factura quedó detenida al restaurar un backup: buscala en ARCA y, si no está, destrabala con el PIN."}
	ErrReintentoRechazado = &dominio.Error{Codigo: "RECHAZADO",
		Mensaje: "ARCA rechazó esa factura: corregila y reenviala con el PIN."}
	ErrReintentoVencido = &dominio.Error{Codigo: "VENCIDO",
		Mensaje: "Pasaron más de 5 días: hay que destrabarla con el PIN."}
	ErrReintentoNoPendiente = &dominio.Error{Codigo: "NO_PENDIENTE", Mensaje: "Esa factura ya no está pendiente."}
)

// ReintentarAhora adelanta el próximo intento de emisión del comprobante. Ver el comentario del archivo.
func (s *Servicio) ReintentarAhora(ctx context.Context, id int64) (ResultadoReintento, error) {
	if s.adel == nil {
		return "", errors.New("fiscal: la contingencia no está conectada al outbox")
	}
	var ev EventoEmision
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		f, err := s.leerPendiente(ctx, q, id)
		if err != nil {
			return err
		}
		switch f.Estado {
		case dominio.PendienteCAE:
		case dominio.RechazadaARCA:
			return ErrReintentoRechazado
		default:
			return ErrReintentoNoPendiente
		}
		if dominio.CbteVencido(f.FechaCbte, s.reloj.Ahora()) {
			return ErrReintentoVencido
		}
		var ok bool
		ev, ok, err = s.repo.EventoEmisionAbierto(ctx, q, id)
		if err != nil {
			return err
		}
		if !ok {
			return ErrReintentoSerieTrabada
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	ahora := s.reloj.Ahora()
	if ev.Proximo.Equal(EmisionDetenida) {
		return "", ErrReintentoDetenida
	}
	reciente := ahora.Sub(ev.ultimoIntento()) < EsperaMinimaReintento && !outbox.DeHoraCorregida(ev.Proximo, ahora)
	if ev.Estado != "PENDIENTE" || !ev.Proximo.After(ahora) || reciente {
		return ReintentoEnCurso, nil
	}
	movido, err := s.adel.Adelantar(ctx, ev.ID)
	if err != nil {
		return "", err
	}
	if !movido {
		return ReintentoEnCurso, nil
	}
	slog.Info("fiscal: reintento de emisión adelantado", "comprobante_id", id, "evento_id", ev.ID)
	return ReintentoAdelantado, nil
}
