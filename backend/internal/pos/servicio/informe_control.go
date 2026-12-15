package servicio

import (
	"context"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
)

// InformeControl arma el informe de control de los días locales desde..hasta,
// ambos incluidos: aperturas de cajón sin venta, anulaciones y descuentos con
// usuario, autorizante y motivo (RF-76, HU-19). Solo lectura: no exige turno
// ni PIN, igual que el informe de ventas.
func (s *Servicio) InformeControl(ctx context.Context, desde, hasta string) (dominio.InformeControl, error) {
	if _, err := dispositivoDe(ctx); err != nil {
		return dominio.InformeControl{}, err
	}
	ini, fin, err := rangoDias(desde, hasta)
	if err != nil {
		return dominio.InformeControl{}, err
	}
	if ini == nil || fin == nil {
		return dominio.InformeControl{}, dominio.DatosInvalidos("Elegí desde y hasta qué fecha.")
	}
	var filas []dominio.FilaAuditoriaControl
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		filas, err = s.repo.EventosControl(ctx, q, *ini, *fin)
		return err
	})
	if err != nil {
		return dominio.InformeControl{}, err
	}
	return dominio.ArmarInformeControl(filas), nil
}
