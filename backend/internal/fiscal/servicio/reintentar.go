package servicio

import (
	"context"
	"errors"
	"log/slog"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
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

// ResultadoReintento dice qué hizo «Reintentar ahora».
type ResultadoReintento string

const (
	// ReintentoAdelantado: el evento esperaba y ahora le toca; el worker ya fue despertado.
	ReintentoAdelantado ResultadoReintento = "ADELANTADO"
	// ReintentoEnCurso: el worker ya lo está procesando o le toca en la próxima pasada; no se tocó nada.
	ReintentoEnCurso ResultadoReintento = "EN_CURSO"
)

// Errores de «Reintentar ahora» (409, salvo no_existe).
var (
	ErrReintentoSerieTrabada = &dominio.Error{Codigo: "SERIE_TRABADA",
		Mensaje: "Esa factura no se vuelve a probar sola: destrabala con el PIN."}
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
	var (
		eventoID int64
		estado   string
	)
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
		eventoID, estado, ok, err = s.repo.EventoEmisionAbierto(ctx, q, id)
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
	if estado != "PENDIENTE" {
		return ReintentoEnCurso, nil
	}
	movido, err := s.adel.Adelantar(ctx, eventoID)
	if err != nil {
		return "", err
	}
	if !movido {
		return ReintentoEnCurso, nil
	}
	slog.Info("fiscal: reintento de emisión adelantado", "comprobante_id", id, "evento_id", eventoID)
	return ReintentoAdelantado, nil
}
