package servicio

import (
	"context"
	"log/slog"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Oferta que se apaga sola bajo el costo (RN-25, CP-150, ADR 0153). El apagado se guarda al cambiar un costo
// (RevisarCostos, dentro de la transacción de catálogo) y al arrancar (RevisarTodas); vuelve solo cuando el Dueño la
// guarda o activa. Además, quien lee mira el costo: sin la fila guardada tampoco rige.

// Motivos del apagado.
const (
	motivoSubioCosto = "SUBIO_COSTO"
	motivoBajoCosto  = "BAJO_COSTO"
)

// bajoCosto dice si la oferta quedó bajo el costo, sin contar el que el Dueño aprobó con su PIN; g trae los ítems con los
// datos del catálogo. Una cuenta que no entra queda en el registro y no frena una compra ni la caja.
func bajoCosto(g Guardada) (dominio.Apagada, bool) {
	a, bajo, err := dominio.BajoCostoSinAutorizar(g.Oferta, g.CostosAutorizados)
	if err != nil {
		slog.Error("ofertas: no se pudo comparar con el costo", "oferta_id", g.ID, "error", err)
		return dominio.Apagada{}, false
	}
	return a, bajo
}

// paraMostrar deja el costo como se muestra: el de una unidad (o 1 kg) cuando la causa es un producto, aunque la oferta
// sea por cantidad (lo guardado es N × costo, así que la división es exacta); el del conjunto si no. El nombre del
// producto sale de los ítems de o, ya resueltos con el catálogo (no se guarda).
func paraMostrar(a dominio.Apagada, o dominio.Oferta) *dominio.Apagada {
	a.PorKilo = o.PorKilo()
	for _, it := range o.Items {
		if it.ProductoID == a.ProductoID {
			a.ProductoNombre = it.Nombre
		}
	}
	if o.Tipo == dominio.TipoCantidad && a.ProductoID != 0 && o.CantidadMinima > 0 {
		a.CostoCentavos /= dinero.Centavos(o.CantidadMinima)
	}
	return &a
}

// nombrar completa el nombre cuando el producto del apagado ya no está en la oferta (salió del grupo). Va donde el
// apagado se muestra; la caja no lo necesita.
func (s *Servicio) nombrar(ctx context.Context, q db.Ejecutor, a *dominio.Apagada) error {
	if a == nil || a.ProductoID == 0 || a.ProductoNombre != "" {
		return nil
	}
	datos, err := s.cat.ProductosParaOferta(ctx, q, []int64{a.ProductoID})
	if err != nil {
		return err
	}
	a.ProductoNombre = datos[a.ProductoID].Nombre
	return nil
}

// apagadaDe es el apagado de una ACTIVA no vencida: el guardado o, si falta, el que sale de mirar el costo (nil = rige).
func (s *Servicio) apagadaDe(g Guardada) *dominio.Apagada {
	if g.Apagada != nil {
		return paraMostrar(*g.Apagada, g.Oferta)
	}
	a, bajo := bajoCosto(g)
	if !bajo {
		return nil
	}
	a.Motivo, a.Desde = motivoBajoCosto, s.ahora()
	return paraMostrar(a, g.Oferta)
}

// noRige: apagada o bajo el costo; g trae los ítems con los datos del catálogo.
func (s *Servicio) noRige(g Guardada) bool {
	if g.Apagada != nil {
		return true
	}
	_, bajo := bajoCosto(g)
	return bajo
}

// rige es !noRige para una oferta tal como está en la base (sin los datos del catálogo).
func (s *Servicio) rige(ctx context.Context, q db.Ejecutor, g Guardada) (bool, error) {
	items, err := s.resolverItems(ctx, q, g.Items, false)
	if err != nil {
		return false, err
	}
	g.Items = items
	return !s.noRige(g), nil
}

// revisar apaga g si es una ACTIVA no vencida (aunque todavía no haya empezado) que quedó bajo el costo. subio dice de
// qué productos subió el costo, para el motivo.
func (s *Servicio) revisar(ctx context.Context, tx db.Ejecutor, g Guardada, subio map[int64]bool) error {
	ahora := s.ahora()
	if g.Estado != EstadoActiva || g.Apagada != nil || g.VigenciaHasta.Before(ahora) {
		return nil
	}
	items, err := s.resolverItems(ctx, tx, g.Items, false)
	if err != nil {
		return err
	}
	g.Items = items
	a, bajo := bajoCosto(g)
	if !bajo {
		return nil
	}
	a.Motivo, a.Desde = motivoBajoCosto, ahora
	for _, it := range g.Items {
		if subio[it.ProductoID] {
			a.Motivo = motivoSubioCosto
		}
	}
	return s.repo.Apagar(ctx, tx, g.ID, a)
}

// RevisarCostos apaga las ofertas que quedaron bajo el costo con un cambio de catálogo, en su misma transacción.
// productos son los que cambiaron; el valor dice si subió su costo.
func (s *Servicio) RevisarCostos(ctx context.Context, tx db.Ejecutor, productos map[int64]bool) error {
	gs, err := s.repo.Listar(ctx, tx, EstadoActiva)
	if err != nil {
		return err
	}
	for _, g := range gs {
		if err := s.revisarParticipantes(ctx, tx, g, productos); err != nil {
			return err
		}
		for _, it := range g.Items {
			if _, cambio := productos[it.ProductoID]; cambio {
				if err := s.revisar(ctx, tx, g, productos); err != nil {
					return err
				}
				break
			}
		}
	}
	return nil
}

// RevisarTodas apaga, al arrancar, las que ya estaban bajo el costo, y saca de las categorías a los que ya no cumplen (una
// comisión con fecha futura puede haber empezado a regir). Correrla de nuevo no cambia nada.
func (s *Servicio) RevisarTodas(ctx context.Context) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		gs, err := s.repo.Listar(ctx, tx, EstadoActiva)
		if err != nil {
			return err
		}
		for _, g := range gs {
			if err := s.revisar(ctx, tx, g, nil); err != nil {
				return err
			}
			if err := s.revisarParticipantes(ctx, tx, g, nil); err != nil {
				return err
			}
		}
		return nil
	})
}

// costosAprobados son los costos que el Dueño aprobó con su PIN al guardar o (nil = no hizo falta). Salen de la misma
// lectura que se evaluó: si el costo subió en el medio, prender la vuelve a apagar.
func costosAprobados(aut *autorizacion, o dominio.Oferta) (map[int64]dinero.Centavos, error) {
	if aut == nil {
		return nil, nil
	}
	return dominio.CostosVigentes(o)
}

// prender va en la transacción de un guardado o activación: anota los costos que aprobó el Dueño (ninguno = sin
// autorización), cierra el apagado y vuelve a mirar el costo, que pudo cambiar en el medio.
func (s *Servicio) prender(ctx context.Context, tx db.Ejecutor, id int64, aprobados map[int64]dinero.Centavos) error {
	if err := s.repo.FijarBajoPiso(ctx, tx, id, aprobados); err != nil {
		return err
	}
	if err := s.repo.ResolverApagado(ctx, tx, id, s.ahora()); err != nil {
		return err
	}
	g, ok, err := s.repo.Leer(ctx, tx, id)
	if err != nil || !ok {
		return err
	}
	return s.revisar(ctx, tx, g, nil)
}

// QuedaBajoCosto dice, al simular, si el pedido quedaría bajo el costo.
func (s *Servicio) QuedaBajoCosto(ctx context.Context, p PedidoOferta) (bool, error) {
	o, _, err := s.simular(ctx, p)
	if err != nil {
		return false, err
	}
	_, bajo, err := dominio.BajoCosto(o)
	return bajo, err
}
