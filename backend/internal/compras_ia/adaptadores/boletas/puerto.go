package boletas

import (
	"time"

	"pos/backend/internal/compras_ia/servicio"
)

// Puerto adapta el Disco al puerto servicio.ArchivoBoletas.
type Puerto struct{ d *Disco }

var _ servicio.ArchivoBoletas = (*Puerto)(nil)

// ParaServicio devuelve el Disco como servicio.ArchivoBoletas.
func ParaServicio(d *Disco) *Puerto { return &Puerto{d: d} }

// GuardarPendiente guarda la foto leída, todavía sin compra.
func (p *Puerto) GuardarPendiente(token, ext string, datos []byte) error {
	return p.d.GuardarPendiente(token, ext, datos)
}

// Ubicar dice dónde está la foto del token.
func (p *Puerto) Ubicar(token string) (servicio.UbicacionFoto, string, error) {
	u, rel, err := p.d.Ubicar(token)
	switch u {
	case EnPendientes:
		return servicio.FotoPendiente, rel, err
	case EnFinal:
		return servicio.FotoFinal, rel, err
	}
	return servicio.FotoSinArchivo, rel, err
}

// Mover archiva la foto con su compra.
func (p *Puerto) Mover(token string) (string, error) { return p.d.Mover(token) }

// Purgar borra los pendientes vencidos sin compra.
func (p *Puerto) Purgar(ahora time.Time, maxEdad time.Duration, confirmado func(string) (bool, error)) (int, int, error) {
	return p.d.Purgar(ahora, maxEdad, confirmado)
}
