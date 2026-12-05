package servicio

import (
	"context"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
)

// ResultadoPausa devuelve el ticket enviado a espera y la cantidad actual de
// tickets pausados en el dispositivo.
type ResultadoPausa struct {
	Pausada  dominio.Venta
	EnEspera int
}

// ResultadoRetoma devuelve el ticket retomado, el ticket auto-pausado si
// había otro EnCurso con ítems activos, y los tickets pausados restantes.
type ResultadoRetoma struct {
	Venta       dominio.Venta
	AutoPausada *dominio.Venta
	EnEspera    int
}

// PausarTicketEnCurso envía el ticket EnCurso del dispositivo a Pausada (F3,
// RF-02, 7.4). Exige turno abierto y al menos un ítem activo.
func (s *Servicio) PausarTicketEnCurso(ctx context.Context) (ResultadoPausa, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return ResultadoPausa{}, err
	}
	var out ResultadoPausa
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		v, err := s.repo.LeerEnCurso(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrTicketVacio
		}
		if err := v.Pausar(s.ahora()); err != nil {
			return err
		}
		if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEnCurso); err != nil {
			return err
		}
		enEspera, err := s.repo.ContarPausadas(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}
		out = ResultadoPausa{Pausada: *v, EnEspera: enEspera}
		return nil
	})
	if err != nil {
		return ResultadoPausa{}, err
	}
	return out, nil
}

// ListarTicketsEnEspera devuelve los tickets pausados del dispositivo ordenados
// del más reciente al más antiguo (Q, RF-02, RF-20).
func (s *Servicio) ListarTicketsEnEspera(ctx context.Context) ([]dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return nil, err
	}
	var out []dominio.Venta
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, q); err != nil {
			return err
		}
		lista, err := s.repo.ListarPausadas(ctx, q, disp.ID)
		if err != nil {
			return err
		}
		for i := range lista {
			if err := s.hidratarCliente(ctx, q, &lista[i]); err != nil {
				return err
			}
		}
		out = lista
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// RetomarTicketEnEspera retoma un ticket Pausada del dispositivo (Q + Enter,
// RF-02, 7.4). Si existe un EnCurso con ítems activos lo auto-pausa en la
// misma transacción; si el EnCurso quedó vacío (p. ej. tras Supr) lo cierra
// como Cancelada sin motivo y sin borrar filas.
func (s *Servicio) RetomarTicketEnEspera(ctx context.Context, ventaID int64) (ResultadoRetoma, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return ResultadoRetoma{}, err
	}
	var out ResultadoRetoma
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		if ventaID <= 0 {
			return dominio.DatosInvalidos("Ese ticket no es válido.")
		}
		elegida, err := s.repo.LeerPorID(ctx, tx, disp.ID, ventaID)
		if err != nil {
			return err
		}
		if elegida == nil {
			return dominio.ErrNoExiste
		}
		ahora := s.ahora()
		if err := elegida.Retomar(ahora); err != nil {
			return err
		}

		actual, err := s.repo.LeerEnCurso(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		var autoPausada *dominio.Venta
		if actual != nil {
			if actual.TieneItemsActivos() {
				if err := actual.Pausar(ahora); err != nil {
					return err
				}
				copia := *actual
				autoPausada = &copia
			} else if err := actual.CancelarVacia(ahora); err != nil {
				return err
			}
			if err := s.repo.ActualizarEstadoVenta(ctx, tx, *actual, dominio.VentaEnCurso); err != nil {
				return err
			}
		}

		if err := s.repo.ActualizarEstadoVenta(ctx, tx, *elegida, dominio.VentaPausada); err != nil {
			return err
		}
		if err := s.hidratarCliente(ctx, tx, elegida); err != nil {
			return err
		}
		if autoPausada != nil {
			if err := s.hidratarCliente(ctx, tx, autoPausada); err != nil {
				return err
			}
		}
		enEspera, err := s.repo.ContarPausadas(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		out = ResultadoRetoma{
			Venta:       *elegida,
			AutoPausada: autoPausada,
			EnEspera:    enEspera,
		}
		return nil
	})
	if err != nil {
		return ResultadoRetoma{}, err
	}
	return out, nil
}
