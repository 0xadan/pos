package servicio

import (
	"context"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
)

// Resumen, color, botón en la caja y borrado de rubros (T-PC6-22, RF-54, RF-63, ADR 0086).

// entidadRubro es LOG_AUDITORIA.entidad del borrado de un rubro.
const entidadRubro = "rubro"

// RubroConProductos es un rubro activo con su cantidad de productos activos.
type RubroConProductos struct {
	dominio.Rubro
	Productos int
}

// ResumenRubros lista los rubros activos con su cantidad de productos.
func (s *Servicio) ResumenRubros(ctx context.Context) ([]RubroConProductos, error) {
	var out []RubroConProductos
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		rs, err := s.repo.ListarRubros(ctx, q, false)
		if err != nil {
			return err
		}
		n, err := s.repo.ContarProductosPorRubro(ctx, q)
		if err != nil {
			return err
		}
		out = make([]RubroConProductos, len(rs))
		for i, r := range rs {
			out[i] = RubroConProductos{Rubro: r, Productos: n[r.ID]}
		}
		return nil
	})
	return out, err
}

// ModificarAjustesRubro guarda el color y el «Botón en la caja» de un rubro activo.
func (s *Servicio) ModificarAjustesRubro(ctx context.Context, id int64, color *string, botonEnCaja bool) error {
	color, err := dominio.ValidarColorRubro(color)
	if err != nil {
		return err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		r, err := s.repo.LeerRubro(ctx, tx, id)
		if err != nil {
			return err
		}
		if !r.Activo {
			return dominio.ErrNoExiste
		}
		return s.repo.FijarAjustesRubro(ctx, tx, id, color, botonEnCaja, s.ahora())
	})
	if err != nil {
		return fmt.Errorf("ajustes del rubro %d: %w", id, err)
	}
	return nil
}

// BorrarRubro da de baja (baja lógica) un rubro sin productos activos que ningún CUIT ni cuenta de cobro
// activa use, junto con sus
// categorías vacías, y lo audita. Repetirlo no hace nada.
func (s *Servicio) BorrarRubro(ctx context.Context, id int64) error {
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		r, err := s.repo.LeerRubro(ctx, tx, id)
		if err != nil || !r.Activo {
			return err
		}
		n, err := s.repo.ContarProductosPorRubro(ctx, tx)
		if err != nil {
			return err
		}
		if n[id] > 0 {
			return dominio.ErrRubroConProductos
		}
		enCuit, err := s.repo.RubroEnCuit(ctx, tx, id)
		if err != nil {
			return err
		}
		if enCuit {
			return dominio.ErrRubroEnCuit
		}
		enCuenta, err := s.repo.RubroEnCuentaCobro(ctx, tx, id)
		if err != nil {
			return err
		}
		if enCuenta {
			return dominio.ErrRubroEnCuenta
		}
		cats, err := s.repo.ListarCategorias(ctx, tx, id, false)
		if err != nil {
			return err
		}
		quien, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		ahora := s.ahora()
		for _, c := range cats {
			if err := s.repo.FijarBajaCategoria(ctx, tx, c.ID, &ahora, ahora); err != nil {
				return err
			}
		}
		if err := s.repo.FijarBajaRubro(ctx, tx, id, &ahora, ahora); err != nil {
			return err
		}
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: quien.UsuarioID, DispositivoID: quien.DispositivoID, Accion: AccionRubroBorrado,
			Entidad: entidadRubro, EntidadID: &id,
			Detalle: struct {
				Nombre     string `json:"nombre"`
				Categorias int    `json:"categorias"`
			}{r.Nombre, len(cats)},
		})
		return err
	})
	if err != nil {
		return fmt.Errorf("borrar rubro %d: %w", id, err)
	}
	return nil
}
