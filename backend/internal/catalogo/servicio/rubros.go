package servicio

import (
	"context"
	"errors"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

// Rubro devuelve un rubro (también de baja).
func (s *Servicio) Rubro(ctx context.Context, id int64) (dominio.Rubro, error) {
	return s.repo.LeerRubro(ctx, s.base.Lector(), id)
}

// Rubros lista los rubros en orden de id; con incluirBajas, también los de baja.
func (s *Servicio) Rubros(ctx context.Context, incluirBajas bool) ([]dominio.Rubro, error) {
	return s.repo.ListarRubros(ctx, s.base.Lector(), incluirBajas)
}

// rubroRepetido dice si otro rubro activo (distinto de excepto) tiene el nombre.
func (s *Servicio) rubroRepetido(ctx context.Context, tx db.Ejecutor, nombre string, excepto int64) (bool, error) {
	rs, err := s.repo.ListarRubros(ctx, tx, false)
	if err != nil {
		return false, err
	}
	for _, r := range rs {
		if r.ID != excepto && dominio.MismoNombre(r.Nombre, nombre) {
			return true, nil
		}
	}
	return false, nil
}

// CrearRubro da de alta un rubro con nombre único entre activos (criterio 20).
func (s *Servicio) CrearRubro(ctx context.Context, nombre string) (dominio.Rubro, error) {
	nombre, err := dominio.ValidarNombre(nombre)
	if err != nil {
		return dominio.Rubro{}, err
	}
	var r dominio.Rubro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		rep, err := s.rubroRepetido(ctx, tx, nombre, 0)
		if err != nil {
			return err
		}
		if rep {
			return dominio.ErrNombreRepetido
		}
		id, err := s.repo.InsertarRubro(ctx, tx, nombre, s.ahora())
		if err != nil {
			return err
		}
		r, err = s.repo.LeerRubro(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Rubro{}, fmt.Errorf("crear rubro: %w", err)
	}
	return r, nil
}

// ModificarRubro cambia el nombre de un rubro.
func (s *Servicio) ModificarRubro(ctx context.Context, id int64, nombre string) (dominio.Rubro, error) {
	nombre, err := dominio.ValidarNombre(nombre)
	if err != nil {
		return dominio.Rubro{}, err
	}
	var r dominio.Rubro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		actual, err := s.repo.LeerRubro(ctx, tx, id)
		if err != nil {
			return err
		}
		if actual.Activo {
			rep, err := s.rubroRepetido(ctx, tx, nombre, id)
			if err != nil {
				return err
			}
			if rep {
				return dominio.ErrNombreRepetido
			}
		}
		if err := s.repo.ActualizarRubro(ctx, tx, id, nombre, s.ahora()); err != nil {
			return err
		}
		r, err = s.repo.LeerRubro(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Rubro{}, fmt.Errorf("modificar rubro %d: %w", id, err)
	}
	return r, nil
}

// BajaRubro da de baja un rubro sin categorías activas (criterio 20).
// Dar de baja uno ya dado de baja no hace nada.
func (s *Servicio) BajaRubro(ctx context.Context, id int64) error {
	if err := soloDueno(ctx, dominio.ErrRubrosSoloDueno); err != nil {
		return err
	}
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		r, err := s.repo.LeerRubro(ctx, tx, id)
		if err != nil || !r.Activo {
			return err
		}
		hijos, err := s.repo.ListarCategorias(ctx, tx, id, false)
		if err != nil {
			return err
		}
		if len(hijos) > 0 {
			return dominio.ErrTieneActivos
		}
		ahora := s.ahora()
		return s.repo.FijarBajaRubro(ctx, tx, id, &ahora, ahora)
	})
	if err != nil {
		return fmt.Errorf("baja de rubro %d: %w", id, err)
	}
	return nil
}

// ReactivarRubro reactiva un rubro si su nombre no choca con otro activo.
func (s *Servicio) ReactivarRubro(ctx context.Context, id int64) error {
	if err := soloDueno(ctx, dominio.ErrRubrosSoloDueno); err != nil {
		return err
	}
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		r, err := s.repo.LeerRubro(ctx, tx, id)
		if err != nil || r.Activo {
			return err
		}
		rep, err := s.rubroRepetido(ctx, tx, r.Nombre, id)
		if err != nil {
			return err
		}
		if rep {
			return dominio.ErrNombreRepetido
		}
		return s.repo.FijarBajaRubro(ctx, tx, id, nil, s.ahora())
	})
	if err != nil {
		return fmt.Errorf("reactivar rubro %d: %w", id, err)
	}
	return nil
}

// Categoria devuelve una categoría (también de baja).
func (s *Servicio) Categoria(ctx context.Context, id int64) (dominio.Categoria, error) {
	return s.CategoriaEn(ctx, nil, id)
}

// CategoriaEn es Categoria con la conexión de quien llama: dentro de una lectura o transacción
// no pide otra conexión del pool (AUDITORIA-PC-6 H1). q nil = el pool de lectura.
func (s *Servicio) CategoriaEn(ctx context.Context, q db.Ejecutor, id int64) (dominio.Categoria, error) {
	return s.repo.LeerCategoria(ctx, s.ejecutorLectura(q), id)
}

// Categorias lista las categorías en orden de id; rubroID 0 = de todos los rubros.
func (s *Servicio) Categorias(ctx context.Context, rubroID int64, incluirBajas bool) ([]dominio.Categoria, error) {
	return s.repo.ListarCategorias(ctx, s.base.Lector(), rubroID, incluirBajas)
}

// rubroActivo exige que el rubro exista y esté activo.
func (s *Servicio) rubroActivo(ctx context.Context, tx db.Ejecutor, id int64) error {
	r, err := s.repo.LeerRubro(ctx, tx, id)
	if errors.Is(err, dominio.ErrNoExiste) {
		return dominio.DatosInvalidos("Ese rubro no existe.")
	}
	if err != nil {
		return err
	}
	if !r.Activo {
		return dominio.ErrPadreInactivo
	}
	return nil
}

// categoriaRepetida dice si otra categoría activa del rubro tiene el nombre.
func (s *Servicio) categoriaRepetida(ctx context.Context, tx db.Ejecutor, rubroID int64, nombre string, excepto int64) (bool, error) {
	cs, err := s.repo.ListarCategorias(ctx, tx, rubroID, false)
	if err != nil {
		return false, err
	}
	for _, c := range cs {
		if c.ID != excepto && dominio.MismoNombre(c.Nombre, nombre) {
			return true, nil
		}
	}
	return false, nil
}

// CrearCategoria da de alta una categoría en un rubro activo, con nombre
// único dentro del rubro (criterio 20).
func (s *Servicio) CrearCategoria(ctx context.Context, d dominio.DatosCategoria) (dominio.Categoria, error) {
	d, err := dominio.ValidarCategoria(d)
	if err != nil {
		return dominio.Categoria{}, err
	}
	var c dominio.Categoria
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := s.rubroActivo(ctx, tx, d.RubroID); err != nil {
			return err
		}
		rep, err := s.categoriaRepetida(ctx, tx, d.RubroID, d.Nombre, 0)
		if err != nil {
			return err
		}
		if rep {
			return dominio.ErrNombreRepetido
		}
		marca, err := resolverMarca(ctx, false, d.ControlaStock)
		if err != nil {
			return err
		}
		d.ControlaStock = &marca
		id, err := s.repo.InsertarCategoria(ctx, tx, d, s.ahora())
		if err != nil {
			return err
		}
		c, err = s.repo.LeerCategoria(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Categoria{}, fmt.Errorf("crear categoría: %w", err)
	}
	return c, nil
}

// ModificarCategoria cambia rubro, nombre o margen objetivo (PUT completo).
func (s *Servicio) ModificarCategoria(ctx context.Context, id int64, d dominio.DatosCategoria) (dominio.Categoria, error) {
	d, err := dominio.ValidarCategoria(d)
	if err != nil {
		return dominio.Categoria{}, err
	}
	var c dominio.Categoria
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		actual, err := s.repo.LeerCategoria(ctx, tx, id)
		if err != nil {
			return err
		}
		if actual.Activo {
			if d.RubroID != actual.RubroID {
				if err := s.rubroActivo(ctx, tx, d.RubroID); err != nil {
					return err
				}
			}
			rep, err := s.categoriaRepetida(ctx, tx, d.RubroID, d.Nombre, id)
			if err != nil {
				return err
			}
			if rep {
				return dominio.ErrNombreRepetido
			}
		} else if d.RubroID != actual.RubroID {
			if _, err := s.repo.LeerRubro(ctx, tx, d.RubroID); errors.Is(err, dominio.ErrNoExiste) {
				return dominio.DatosInvalidos("Ese rubro no existe.")
			} else if err != nil {
				return err
			}
		}
		marca, err := resolverMarca(ctx, actual.ControlaStock, d.ControlaStock)
		if err != nil {
			return err
		}
		d.ControlaStock = &marca
		if err := s.repo.ActualizarCategoria(ctx, tx, id, d, s.ahora()); err != nil {
			return err
		}
		c, err = s.repo.LeerCategoria(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Categoria{}, fmt.Errorf("modificar categoría %d: %w", id, err)
	}
	return c, nil
}

// soloDueno le devuelve ese rechazo al Cajero, aunque la ruta lo dejara pasar. Sin operador en el contexto (importador,
// workers) no se mira el rol: solo los pedidos HTTP lo llevan.
func soloDueno(ctx context.Context, rechazo *dominio.Error) error {
	if op, ok := operador.De(ctx); ok && op.Rol != operador.RolDueno {
		return rechazo
	}
	return nil
}

func categoriasSoloDueno(ctx context.Context) error {
	return soloDueno(ctx, dominio.ErrCategoriasSoloDueno)
}

// BajaCategoria da de baja una categoría sin productos activos (criterio 20).
func (s *Servicio) BajaCategoria(ctx context.Context, id int64) error {
	if err := categoriasSoloDueno(ctx); err != nil {
		return err
	}
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		c, err := s.repo.LeerCategoria(ctx, tx, id)
		if err != nil || !c.Activo {
			return err
		}
		n, err := s.repo.ContarProductosActivos(ctx, tx, id)
		if err != nil {
			return err
		}
		if n > 0 {
			return dominio.ErrTieneActivos
		}
		ahora := s.ahora()
		return s.repo.FijarBajaCategoria(ctx, tx, id, &ahora, ahora)
	})
	if err != nil {
		return fmt.Errorf("baja de categoría %d: %w", id, err)
	}
	return nil
}

// ReactivarCategoria reactiva una categoría con el rubro activo y sin choque de nombre.
func (s *Servicio) ReactivarCategoria(ctx context.Context, id int64) error {
	if err := categoriasSoloDueno(ctx); err != nil {
		return err
	}
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		c, err := s.repo.LeerCategoria(ctx, tx, id)
		if err != nil || c.Activo {
			return err
		}
		if err := s.rubroActivo(ctx, tx, c.RubroID); err != nil {
			return err
		}
		rep, err := s.categoriaRepetida(ctx, tx, c.RubroID, c.Nombre, id)
		if err != nil {
			return err
		}
		if rep {
			return dominio.ErrNombreRepetido
		}
		return s.repo.FijarBajaCategoria(ctx, tx, id, nil, s.ahora())
	})
	if err != nil {
		return fmt.Errorf("reactivar categoría %d: %w", id, err)
	}
	return nil
}
