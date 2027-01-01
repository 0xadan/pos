package dominio

import "time"

// CartelColgado es una oferta con un cartel impreso que nadie marcó como sacado (RF-16, propuesta 0134, ADR 0119).
type CartelColgado struct {
	OfertaID      int64
	Titulo        string
	Estado        string
	VigenciaHasta time.Time
	ActualizadaEn time.Time // en una FINALIZADA, cuándo se terminó (ya no se puede modificar)
	ImpresoEn     time.Time // cero = sin cartel impreso
	Apagada       *Apagada  // nil = no está apagada
	// SinProductosDesde: una oferta por categoría activa que se quedó sin participantes; nil = no.
	SinProductosDesde *time.Time
}

// Tipos de aviso de cartel.
const (
	AvisoTerminada    = "TERMINADA"
	AvisoApagada      = "APAGADA"
	AvisoSinProductos = "SIN_PRODUCTOS"
)

// AvisoCartel es el aviso «Sacá el cartel de…» de una oferta que terminó o que se apagó (RN-25).
type AvisoCartel struct {
	OfertaID   int64
	Titulo     string
	ImpresoEn  time.Time
	TerminoEn  time.Time
	TerminoDia string // último día de la oferta en la zona del local, AAAA-MM-DD
	Tipo       string // TERMINADA o APAGADA
	Apagada    *Apagada
}

// Aviso dice si la oferta ya terminó, por fecha o a mano (lo que haya pasado primero), y arma su aviso. La apagada avisa
// siempre, con la fecha del apagado: gana sobre la terminada.
func (c CartelColgado) Aviso(ahora time.Time, zona *time.Location) (AvisoCartel, bool) {
	if a := c.Apagada; a != nil {
		return AvisoCartel{OfertaID: c.OfertaID, Titulo: c.Titulo, ImpresoEn: c.ImpresoEn, TerminoEn: a.Desde,
			TerminoDia: a.Desde.In(zona).Format(time.DateOnly), Tipo: AvisoApagada, Apagada: a}, true
	}
	if d := c.SinProductosDesde; d != nil && c.Estado == EstadoOfertaActiva && !ahora.After(c.VigenciaHasta) {
		return AvisoCartel{OfertaID: c.OfertaID, Titulo: c.Titulo, ImpresoEn: c.ImpresoEn, TerminoEn: *d,
			TerminoDia: d.In(zona).Format(time.DateOnly), Tipo: AvisoSinProductos}, true
	}
	termino := c.VigenciaHasta
	switch {
	case c.Estado == EstadoOfertaFinalizada:
		if c.ActualizadaEn.Before(termino) {
			termino = c.ActualizadaEn
		}
	case c.Estado != EstadoOfertaActiva || !ahora.After(termino):
		return AvisoCartel{}, false
	}
	return AvisoCartel{OfertaID: c.OfertaID, Titulo: c.Titulo, ImpresoEn: c.ImpresoEn, TerminoEn: termino,
		TerminoDia: ultimoDiaVigencia(termino, zona).Format(time.DateOnly), Tipo: AvisoTerminada}, true
}
