// Package tiemporeal lleva los avisos de la impresora a la caja por el
// WebSocket (mensaje "impresora", RF-47).
package tiemporeal

import (
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/tiemporeal"
)

// TipoMensaje es el tipo del mensaje WS.
const TipoMensaje = "impresora"

// Avisador publica los avisos en el difusor.
type Avisador struct {
	d *tiemporeal.Difusor
}

var _ servicio.Avisador = (*Avisador)(nil)

// NuevoAvisador arma el avisador sobre el difusor del WebSocket.
func NuevoAvisador(d *tiemporeal.Difusor) *Avisador {
	return &Avisador{d: d}
}

type datosAviso struct {
	Estado        string `json:"estado"`
	Objeto        string `json:"objeto"`
	NumeroTicket  int64  `json:"numero_ticket"`
	DispositivoID int64  `json:"dispositivo_id"`
	Mensaje       string `json:"mensaje"`
}

// Avisar publica {"tipo":"impresora","datos":{…}}. No bloquea; si el difusor
// ya se cerró (apagado), el aviso se pierde.
func (a *Avisador) Avisar(av servicio.Aviso) {
	_ = a.d.Publicar(TipoMensaje, datosAviso{
		Estado:        av.Estado,
		Objeto:        av.Objeto,
		NumeroTicket:  av.NumeroTicket,
		DispositivoID: av.DispositivoID,
		Mensaje:       av.Mensaje,
	})
}
