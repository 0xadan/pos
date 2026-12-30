package servicio

import (
	"context"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Copia del catálogo que el celular guarda para consultar sin conexión (RF-24).

// solapeCopia es cuánto para atrás mira cada actualización: cubre lo que se estaba guardando a la vez. Repetir un
// producto no cambia nada en el celular.
const solapeCopia = 5 * time.Minute

// ProductoCopia es un producto que cambió: activo, con todos sus códigos, o dado de baja (solo el ID).
type ProductoCopia struct {
	ID             int64
	Nombre         string
	Marca          *string
	Tipo           dominio.Tipo
	CategoriaID    int64
	ProveedorID    *int64
	CodigoGenerico *string
	PLU            *int64
	Costo          dinero.Centavos
	// Precio es el del kilo en un pesable; nil en uno de precio libre.
	Precio  *dinero.Centavos
	Activo  bool
	Codigos []dominio.CodigoBarra
}

// ControlCopia es lo que el celular compara después de aplicar una diferencia; si no le da, pide la copia entera.
type ControlCopia struct {
	Productos   int64
	Codigos     int64
	SumaPrecios dinero.Centavos
}

// CopiaCatalogo es la respuesta; Completa dice que reemplaza a la anterior.
type CopiaCatalogo struct {
	Cursor      time.Time
	Completa    bool
	Productos   []ProductoCopia
	Borrados    []int64
	Rubros      []dominio.Rubro
	Categorias  []dominio.Categoria
	Proveedores []dominio.Proveedor
	Control     ControlCopia
	// Redondeo es el múltiplo de los precios calculados (RF-40): el celular calcula el precio sugerido sin conexión (RF-42).
	Redondeo dinero.Centavos
}

// CopiaCatalogo trae lo que cambió desde el cursor. Sin cursor, o con uno posterior a la hora de esta PC (el reloj fue
// para atrás), trae todo.
func (s *Servicio) CopiaCatalogo(ctx context.Context, desde time.Time) (CopiaCatalogo, error) {
	ahora := s.ahora()
	c := CopiaCatalogo{Cursor: ahora.Add(-solapeCopia), Completa: desde.IsZero() || desde.After(ahora), Redondeo: s.multiplo()}
	if c.Completa {
		desde = time.Time{}
	}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		productos, err := s.repo.ProductosCambiados(ctx, q, desde)
		if err != nil {
			return err
		}
		for _, p := range productos {
			switch {
			case p.Activo:
				c.Productos = append(c.Productos, p)
			case !c.Completa:
				c.Borrados = append(c.Borrados, p.ID)
			}
		}
		if c.Rubros, err = s.repo.ListarRubros(ctx, q, false); err != nil {
			return err
		}
		if c.Categorias, err = s.repo.ListarCategorias(ctx, q, 0, false); err != nil {
			return err
		}
		if c.Proveedores, err = s.repo.ListarProveedores(ctx, q, false); err != nil {
			return err
		}
		c.Control, err = s.repo.ControlCopia(ctx, q)
		return err
	})
	if err != nil {
		return CopiaCatalogo{}, fmt.Errorf("armar la copia del catálogo: %w", err)
	}
	return c, nil
}
