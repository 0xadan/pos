// Package ofertas conecta hardware/servicio (FuenteCuponSorteo) con los sorteos de ofertas (T-NUE-161).
package ofertas

import (
	"context"

	hwdominio "pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	ofservicio "pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

// Fuente implementa servicio.FuenteCuponSorteo.
type Fuente struct{ svc *ofservicio.Sorteos }

var _ servicio.FuenteCuponSorteo = (*Fuente)(nil)

// Nueva arma la fuente.
func Nueva(svc *ofservicio.Sorteos) *Fuente { return &Fuente{svc} }

// DatosCupon traduce los datos leídos al momento de imprimir.
func (f *Fuente) DatosCupon(ctx context.Context, impresionID int64) (hwdominio.DatosCuponSorteo, bool, error) {
	c, imprimir, err := f.svc.DatosImpresion(ctx, impresionID)
	if err != nil || !imprimir {
		return hwdominio.DatosCuponSorteo{}, false, err
	}
	d := hwdominio.DatosCuponSorteo{Sorteo: c.Sorteo, FechaSorteo: c.FechaSorteo, RetiraHasta: c.RetiraHasta,
		Numeros: c.Numeros, NumeroTicket: c.NumeroTicket, Creado: c.Creado, Enlace: c.Enlace, Reimpresion: c.Reimpresion}
	for _, p := range c.Premio {
		d.Premio = append(d.Premio, hwdominio.PremioCupon{Nombre: p.Nombre, CantidadMilesimas: p.CantidadMilesimas})
	}
	return d, true, nil
}

// MarcarImpresoTx anota que el papel salió.
func (f *Fuente) MarcarImpresoTx(ctx context.Context, tx db.Ejecutor, impresionID int64) error {
	return f.svc.MarcarImpresoTx(ctx, tx, impresionID)
}
