package servicio

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

// EventoComprobanteEmisionPedida pide emitir un comprobante; payload {"comprobante_id": <id>}.
// Lo publican la facturación (venta y cobro), la NC y la contingencia (publicarEmision).
const EventoComprobanteEmisionPedida = "ComprobanteEmisionPedida"

// payloadEmision es ComprobanteEmisionPedida. Otros módulos leen comprobante_id con json_extract.
type payloadEmision struct {
	ID int64 `json:"comprobante_id"`
}

// publicarEmision pone el pedido de emisión en el outbox, dentro de la transacción de quien llama. Sin datos
// personales: solo el id del comprobante.
func publicarEmision(ctx context.Context, pub PublicadorOutbox, tx db.Ejecutor, id int64) error {
	_, err := pub.Publicar(ctx, tx, EventoComprobanteEmisionPedida, payloadEmision{ID: id})
	return err
}

// EsperaSerieOcupada es lo que espera un comprobante cuando otro de su serie está en vuelo.
const EsperaSerieOcupada = 30 * time.Second

// codigoRechazo es el código fijo de un rechazo firme de ARCA (sin texto de ARCA).
const codigoRechazo = "rechazo_arca"

// ManejadorEmision procesa ComprobanteEmisionPedida con el Emisor. Es idempotente: el outbox entrega
// al menos una vez y Emitir no hace nada sobre un comprobante ya resuelto.
type ManejadorEmision struct{ emisor *Emisor }

// NuevoManejadorEmision arma el manejador.
func NuevoManejadorEmision(e *Emisor) *ManejadorEmision { return &ManejadorEmision{emisor: e} }

// Registrar lo suma al outbox, sin tope de intentos: un incierto se reintenta hasta resolverse. Va en el carril fiscal:
// es el único manejador que llama a ARCA y no tiene que frenar el cajón ni el ticket (ADR 0074).
func (m *ManejadorEmision) Registrar(o *outbox.Outbox) {
	o.Registrar(EventoComprobanteEmisionPedida, m, outbox.Politica{MaxIntentos: outbox.SinTope, Carril: outbox.CarrilFiscal})
}

// Manejar emite el comprobante. Incierto o sin conexión: error (el outbox reintenta con espera).
// Serie ocupada: sigue pendiente sin sumar intento. Rechazo o incidente: termina con un código fijo.
func (m *ManejadorEmision) Manejar(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error) {
	var p payloadEmision
	if err := json.Unmarshal(ev.Payload, &p); err != nil || p.ID <= 0 {
		return terminal("payload_invalido"), nil
	}
	err := m.emisor.Emitir(ctx, p.ID)
	if err == nil {
		return outbox.Resultado{}, nil
	}
	var rech *dominio.RechazoARCA
	switch {
	case errors.As(err, &rech):
		return terminal(codigoRechazo), nil
	case errors.Is(err, dominio.ErrSerieOcupada):
		return outbox.Resultado{SeguirEn: EsperaSerieOcupada}, nil
	}
	for _, t := range []*dominio.Error{dominio.ErrConflictoCAE, dominio.ErrPVCambiado, dominio.ErrVencido, dominio.ErrComprobanteNoExiste} {
		if errors.Is(err, t) {
			return terminal(t.Codigo), nil
		}
	}
	// Solo errores fijos del dominio llegan al outbox: uno crudo (transporte, URL) no se guarda.
	var de *dominio.Error
	if errors.As(err, &de) {
		return outbox.Resultado{}, de
	}
	return outbox.Resultado{}, dominio.ErrResultadoIncierto
}

// terminal cierra el evento sin reintento y deja solo el código fijo en ultimo_error.
func terminal(codigo string) outbox.Resultado { return outbox.Resultado{Cierre: codigo} }
