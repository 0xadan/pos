package dominio

import "time"

// CartelColgado es una oferta con un cartel impreso que nadie marcó como sacado (RF-16, propuesta 0134, ADR 0119).
type CartelColgado struct {
	OfertaID      int64
	Titulo        string
	Estado        string
	VigenciaHasta time.Time
	ActualizadaEn time.Time // en una FINALIZADA, cuándo se terminó (ya no se puede modificar)
	ImpresoEn     time.Time
}

// AvisoCartel es el aviso «Sacá el cartel de…» de una oferta que terminó.
type AvisoCartel struct {
	OfertaID   int64
	Titulo     string
	ImpresoEn  time.Time
	TerminoEn  time.Time
	TerminoDia string // último día de la oferta en la zona del local, AAAA-MM-DD
}

// Aviso dice si la oferta ya terminó, por fecha o a mano (lo que haya pasado primero), y arma su aviso.
func (c CartelColgado) Aviso(ahora time.Time, zona *time.Location) (AvisoCartel, bool) {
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
		TerminoDia: ultimoDiaVigencia(termino, zona).Format(time.DateOnly)}, true
}
