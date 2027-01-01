package servicio

import (
	"context"
	"errors"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// Mensajes de los ítems inválidos al aplicar la categorización.
const (
	msjProductoNoExiste  = "Ese producto no existe."
	msjProductoDeBaja    = "El producto está dado de baja."
	msjProductoGenerico  = "Los genéricos no se recategorizan."
	msjCategoriaNoExiste = "Esa categoría no existe."
	msjCategoriaDeBaja   = "La categoría está dada de baja."
	msjRubroNoExiste     = "Ese rubro no existe."
	msjRubroDeBaja       = "El rubro está dado de baja."
	msjSinCambios        = "No hay cambios para aplicar."
)

// rechazo es un ítem que no se aplica (no es un error de la base).
type rechazo struct{ motivo, mensaje string }

// aplicacion es el estado de un AplicarCategorizacion en curso.
type aplicacion struct {
	s       *Servicio
	ctx     context.Context
	tx      db.Ejecutor
	res     *dominio.ResultadoCategorizacion
	activas map[int64][]dominio.Categoria // categorías activas por rubro (incluye las creadas)
}

// AplicarCategorizacion aplica lo que el Dueño confirmó de las sugerencias
// de la IA (RF-62, HU-05), en una transacción: cambia categoría y marca de
// cada producto. Un ítem que no se puede aplicar ("cambiado" o "invalido")
// se informa y el resto se aplica igual; un error de la base revierte todo.
// Las categorías nuevas se crean una sola vez por rubro y nombre, con margen
// MargenCategoriaNueva, y solo si algún ítem aplicado las usa; si hay una
// activa con ese nombre, se reutiliza. Sin historial ni auditoría (RN-21 no
// lo lista); los precios no se tocan.
//
// Las lecturas (producto, categoría, rubro, categorías activas) y las
// escrituras van en la misma transacción, por la conexión de escritura: lo
// que se compara contra categoria_id_actual/marca_actual es lo mismo que se
// actualiza, sin que otra escritura se meta en el medio.
func (s *Servicio) AplicarCategorizacion(ctx context.Context, items []dominio.CambioCategorizacion) (dominio.ResultadoCategorizacion, error) {
	if err := categoriasSoloDueno(ctx); err != nil {
		return dominio.ResultadoCategorizacion{}, err
	}
	if err := dominio.ValidarLoteCategorizacion(items); err != nil {
		return dominio.ResultadoCategorizacion{}, err
	}
	var res dominio.ResultadoCategorizacion
	err := s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		res = dominio.ResultadoCategorizacion{
			Aplicados:         []int64{},
			CategoriasCreadas: []dominio.Categoria{},
			Rechazados:        []dominio.RechazoCategorizacion{},
		}
		a := &aplicacion{s: s, ctx: ctx, tx: tx, res: &res, activas: map[int64][]dominio.Categoria{}}
		for _, it := range items {
			r, err := a.aplicar(it)
			if err != nil {
				return err
			}
			if r != nil {
				res.Rechazados = append(res.Rechazados, dominio.RechazoCategorizacion{ProductoID: it.ProductoID, Motivo: r.motivo, Mensaje: r.mensaje})
				continue
			}
			res.Aplicados = append(res.Aplicados, it.ProductoID)
		}
		return nil
	})
	if err != nil {
		return dominio.ResultadoCategorizacion{}, fmt.Errorf("aplicar categorización: %w", err)
	}
	return res, nil
}

func invalidoCat(mensaje string) *rechazo {
	return &rechazo{motivo: dominio.MotivoInvalido, mensaje: mensaje}
}

// aplicar aplica un ítem. Devuelve el rechazo, o un error de la base.
func (a *aplicacion) aplicar(it dominio.CambioCategorizacion) (*rechazo, error) {
	p, err := a.s.repo.LeerProducto(a.ctx, a.tx, it.ProductoID)
	if errors.Is(err, dominio.ErrNoExiste) {
		return invalidoCat(msjProductoNoExiste), nil
	}
	if err != nil {
		return nil, err
	}
	if !p.Activo {
		return invalidoCat(msjProductoDeBaja), nil
	}
	if p.CodigoGenerico != nil {
		return invalidoCat(msjProductoGenerico), nil
	}
	it, msj := dominio.NormalizarCambio(it)
	if msj != "" {
		return invalidoCat(msj), nil
	}
	marcaActual := ""
	if p.Marca != nil {
		marcaActual = *p.Marca
	}
	if p.CategoriaID != it.CategoriaIDActual || marcaActual != it.MarcaActual {
		return &rechazo{motivo: dominio.MotivoCambiado, mensaje: dominio.MensajeCambiado}, nil
	}

	destino := p.CategoriaID
	var crear *dominio.CategoriaNueva
	switch {
	case it.CategoriaID != nil:
		r, err := a.categoriaDestino(*it.CategoriaID)
		if r != nil || err != nil {
			return r, err
		}
		destino = *it.CategoriaID
	case it.CategoriaNueva != nil:
		id, r, err := a.categoriaPorNombre(*it.CategoriaNueva)
		if r != nil || err != nil {
			return r, err
		}
		if id == 0 {
			crear = it.CategoriaNueva
		} else {
			destino = id
		}
	}
	marca := p.Marca
	if it.Marca != nil {
		marca = it.Marca
	}
	if crear == nil && destino == p.CategoriaID && (it.Marca == nil || *it.Marca == marcaActual) {
		return invalidoCat(msjSinCambios), nil
	}

	if crear != nil {
		c, err := a.crearCategoria(*crear)
		if err != nil {
			return nil, err
		}
		destino = c.ID
	}
	cambioCategoria := destino != p.CategoriaID
	p.CategoriaID = destino
	p.Marca = marca
	p.UpdatedAt = a.s.ahora()
	if err := a.s.repo.ActualizarProducto(a.ctx, a.tx, p); err != nil {
		return nil, err
	}
	if cambioCategoria { // RN-31: sale de las ofertas de la categoría anterior
		return nil, a.s.anotarCambio(a.ctx, a.tx, p.ID, false)
	}
	return nil, nil
}

// categoriaDestino exige que la categoría exista, esté activa y su rubro también.
func (a *aplicacion) categoriaDestino(id int64) (*rechazo, error) {
	c, err := a.s.repo.LeerCategoria(a.ctx, a.tx, id)
	if errors.Is(err, dominio.ErrNoExiste) {
		return invalidoCat(msjCategoriaNoExiste), nil
	}
	if err != nil {
		return nil, err
	}
	if !c.Activo {
		return invalidoCat(msjCategoriaDeBaja), nil
	}
	return a.rubroActivo(c.RubroID)
}

func (a *aplicacion) rubroActivo(id int64) (*rechazo, error) {
	r, err := a.s.repo.LeerRubro(a.ctx, a.tx, id)
	if errors.Is(err, dominio.ErrNoExiste) {
		return invalidoCat(msjRubroNoExiste), nil
	}
	if err != nil {
		return nil, err
	}
	if !r.Activo {
		return invalidoCat(msjRubroDeBaja), nil
	}
	return nil, nil
}

// categoriaPorNombre busca una categoría activa del rubro con ese nombre
// (MismoNombre), también entre las creadas en este pedido. 0 = no hay.
// MismoNombre pliega mayúsculas acentuadas y el índice categoria_nombre_activo
// (COLLATE NOCASE) solo ASCII: se usa el más amplio a propósito, para
// reutilizar «LÁCTEOS» si ya existe «Lácteos» en vez de crear un duplicado.
func (a *aplicacion) categoriaPorNombre(n dominio.CategoriaNueva) (int64, *rechazo, error) {
	if r, err := a.rubroActivo(n.RubroID); r != nil || err != nil {
		return 0, r, err
	}
	cats, ok := a.activas[n.RubroID]
	if !ok {
		var err error
		cats, err = a.s.repo.ListarCategorias(a.ctx, a.tx, n.RubroID, false)
		if err != nil {
			return 0, nil, err
		}
		a.activas[n.RubroID] = cats
	}
	for _, c := range cats {
		if dominio.MismoNombre(c.Nombre, n.Nombre) {
			return c.ID, nil, nil
		}
	}
	return 0, nil, nil
}

// crearCategoria da de alta la categoría nueva y la anota como activa del rubro.
func (a *aplicacion) crearCategoria(n dominio.CategoriaNueva) (dominio.Categoria, error) {
	id, err := a.s.repo.InsertarCategoria(a.ctx, a.tx, dominio.DatosCategoria{
		RubroID: n.RubroID, Nombre: n.Nombre, MargenObjetivoPB: dominio.MargenCategoriaNueva,
	}, a.s.ahora())
	if err != nil {
		return dominio.Categoria{}, err
	}
	c, err := a.s.repo.LeerCategoria(a.ctx, a.tx, id)
	if err != nil {
		return dominio.Categoria{}, err
	}
	a.activas[n.RubroID] = append(a.activas[n.RubroID], c)
	a.res.CategoriasCreadas = append(a.res.CategoriasCreadas, c)
	return c, nil
}
