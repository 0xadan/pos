package servicio

import (
	"context"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

// VigentesParaCaja devuelve las ofertas ACTIVA con desde <= ahora <= hasta (reloj
// inyectado), con los precios normales de hoy. q nil = una lectura propia. No evalúa
// el piso: la caja solo necesita lo que aplica.
func (s *Servicio) VigentesParaCaja(ctx context.Context, q db.Ejecutor) ([]Oferta, error) {
	var out []Oferta
	err := s.enLectura(ctx, q, func(q db.Ejecutor) error {
		ahora := s.ahora()
		gs, err := s.repo.ActivasEn(ctx, q, ahora)
		if err != nil {
			return err
		}
		var comision dominio.ComisionAlta
		conComision := false
		for _, g := range gs {
			if ahora.Before(g.VigenciaDesde) || ahora.After(g.VigenciaHasta) || !g.RigeEn(ahora, zonaLocal) {
				continue
			}
			var items []dominio.ItemOferta
			switch g.Tipo {
			case dominio.TipoMonto: // va sin productos: la caja pregunta de a uno (ParticipaEnMonto)
			case dominio.TipoCategoria:
				if !conComision {
					if comision, err = s.comisionMasAlta(ctx, q); err != nil {
						return err
					}
					conComision = true
				}
				items, err = s.itemsDeCaja(ctx, q, g, comision)
			default:
				items, err = s.resolverItems(ctx, q, g.Items, false)
			}
			if err != nil {
				return err
			}
			g.Items = items
			if s.noRige(g) {
				continue
			}
			out = append(out, Oferta{ID: g.ID, Oferta: g.Oferta, Estado: g.Estado, Origen: g.Origen, Vigente: true,
				CreatedAt: g.CreatedAt, UpdatedAt: g.UpdatedAt})
		}
		return nil
	})
	return out, err
}

// ParaCopia son las ofertas activas que todavía no terminaron, con las que empiezan después: el celular mira la fecha y
// el día, porque puede pasar días sin conexión (RF-24).
func (s *Servicio) ParaCopia(ctx context.Context) ([]Guardada, error) {
	var out []Guardada
	err := s.enLectura(ctx, nil, func(q db.Ejecutor) error {
		gs, err := s.repo.Listar(ctx, q, EstadoActiva)
		if err != nil {
			return err
		}
		ahora := s.ahora()
		for _, g := range gs {
			if ahora.After(g.VigenciaHasta) {
				continue
			}
			rige, err := s.rige(ctx, q, g)
			if err != nil {
				return err
			}
			if rige {
				out = append(out, g)
			}
		}
		return nil
	})
	return out, err
}

// MarcarAviso registra que se mostró (o aceptó) la venta cruzada en la venta (RF-84).
// Es idempotente: una fila por venta y oferta; «aceptado» crea el «mostrado» si faltaba
// y nunca baja. La oferta tiene que ser una cruzada, una por cantidad o una por monto vigente.
func (s *Servicio) MarcarAviso(ctx context.Context, ventaID, ofertaID int64, aceptado bool) (Aviso, error) {
	usuario := operador.ID(ctx, 0)
	if usuario == 0 {
		return Aviso{}, errSinOperador
	}
	var out Aviso
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		g, ok, err := s.repo.Leer(ctx, tx, ofertaID)
		if err != nil {
			return err
		}
		ahora := s.ahora()
		if !ok || g.Estado != EstadoActiva ||
			(g.Tipo != dominio.TipoCruzada && g.Tipo != dominio.TipoCantidad && g.Tipo != dominio.TipoMonto) ||
			ahora.Before(g.VigenciaDesde) || ahora.After(g.VigenciaHasta) || !g.RigeEn(ahora, zonaLocal) {
			return dominio.NuevoError(dominio.CodigoAvisoNoCorresponde, "Ese aviso ya no corresponde.")
		}
		if rige, err := s.rige(ctx, tx, g); err != nil {
			return err
		} else if !rige {
			return dominio.NuevoError(dominio.CodigoAvisoNoCorresponde, "Ese aviso ya no corresponde.")
		}
		if a, hay, err := s.repo.LeerAviso(ctx, tx, ventaID, ofertaID); err != nil {
			return err
		} else if hay {
			if aceptado && !a.Aceptado {
				if err := s.repo.AceptarAviso(ctx, tx, a.ID); err != nil {
					return err
				}
				a.Aceptado = true
			}
			out = a
			return nil
		}
		a := Aviso{OfertaID: ofertaID, VentaID: ventaID, UsuarioID: usuario, MostradoEn: ahora, Aceptado: aceptado}
		if a.ID, err = s.repo.InsertarAviso(ctx, tx, a, ahora); err != nil {
			return err
		}
		out = a
		return nil
	})
	return out, err
}

// AvisoDe devuelve el aviso de la oferta en la venta, si existe. q nil = una lectura propia.
func (s *Servicio) AvisoDe(ctx context.Context, q db.Ejecutor, ventaID, ofertaID int64) (Aviso, bool, error) {
	var (
		a  Aviso
		ok bool
	)
	err := s.enLectura(ctx, q, func(q db.Ejecutor) error {
		var err error
		a, ok, err = s.repo.LeerAviso(ctx, q, ventaID, ofertaID)
		return err
	})
	return a, ok, err
}

// ParaCaja devuelve la oferta id en cualquier estado, con los precios normales de hoy y
// sin evaluar el piso, para que el ticket mantenga lo ya puesto (hueco 12) y la
// devolución la lea tal como era (AD-2). Vigente dice si hoy aplica a líneas nuevas.
// q nil = una lectura propia.
func (s *Servicio) ParaCaja(ctx context.Context, q db.Ejecutor, id int64) (Oferta, bool, error) {
	var (
		out Oferta
		ok  bool
	)
	err := s.enLectura(ctx, q, func(q db.Ejecutor) error {
		g, hay, err := s.repo.Leer(ctx, q, id)
		if err != nil || !hay {
			return err
		}
		var items []dominio.ItemOferta
		switch g.Tipo {
		case dominio.TipoMonto: // sin productos, como en VigentesParaCaja
		case dominio.TipoCategoria:
			var comision dominio.ComisionAlta
			if comision, err = s.comisionMasAlta(ctx, q); err == nil {
				items, err = s.itemsDeCaja(ctx, q, g, comision)
			}
		default:
			items, err = s.resolverItems(ctx, q, g.Items, false)
		}
		if err != nil {
			return err
		}
		g.Items = items
		ahora := s.ahora()
		var apagada *dominio.Apagada
		if g.Estado == EstadoActiva && !ahora.After(g.VigenciaHasta) {
			apagada = s.apagadaDe(g)
		}
		out = Oferta{ID: g.ID, Oferta: g.Oferta, Estado: g.Estado, Origen: g.Origen, Apagada: apagada,
			Vigente:   apagada == nil && g.Estado == EstadoActiva && !ahora.Before(g.VigenciaDesde) && !ahora.After(g.VigenciaHasta) && g.RigeEn(ahora, zonaLocal),
			CreatedAt: g.CreatedAt, UpdatedAt: g.UpdatedAt}
		ok = true
		return nil
	})
	return out, ok, err
}
