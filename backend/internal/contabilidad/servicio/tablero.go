package servicio

import (
	"context"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
)

// Tablero arma el día para el celular del Dueño (RF-79): lo vendido hoy contra ayer hasta esta misma hora, el turno
// abierto, el último cierre y el % de tope de cada CUIT. Solo lee y no se audita: no muestra el efectivo esperado.
func (s *Servicio) Tablero(ctx context.Context) (dominio.Tablero, error) {
	ahora := s.ahoraMs()
	local := ahora.In(reloj.ZonaAR())
	hoy := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, local.Location())
	out := dominio.Tablero{Hasta: ahora, Topes: []dominio.TopeCUIT{}}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		// Hoy no corta en «ahora»: como el Cierre X, cuenta lo anotado con la hora de la PC adelantada.
		deHoy, ventas, err := s.repo.VentasEntre(ctx, q, hoy, hoy.AddDate(0, 0, 1))
		if err != nil {
			return err
		}
		deAyer, _, err := s.repo.VentasEntre(ctx, q, hoy.AddDate(0, 0, -1), local.AddDate(0, 0, -1).Add(time.Millisecond))
		if err != nil {
			return err
		}
		out.Ventas, out.Medios = ventas, dominio.ArmarMedios(deHoy, deAyer)
		out.HoyCentavos, out.AyerCentavos = dominio.SumarMedios(deHoy), dominio.SumarMedios(deAyer)
		t, err := s.repo.TurnoAbierto(ctx, q)
		if err != nil {
			return err
		}
		if t != nil {
			r, err := s.resumenEntero(ctx, q, t.ID, ahora)
			if err != nil {
				return err
			}
			out.Turno = &dominio.TurnoDelTablero{Operador: r.Operador, Apertura: r.Apertura, VendidoCentavos: dominio.SumarMedios(r.VentasPorMedio)}
		}
		cierres, err := s.repo.ListarCerrados(ctx, q, 1, 0)
		if err == nil && len(cierres) > 0 {
			out.UltimoCierre = &cierres[0]
		}
		return err
	})
	if err != nil {
		return dominio.Tablero{}, err
	}
	if s.salud != nil && s.salud.fiscal != nil {
		if t, err := s.salud.fiscal.Topes(ctx); err != nil {
			omitida("topes", err)
		} else if t != nil {
			out.Topes = t
		}
	}
	return out, nil
}
