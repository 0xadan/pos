package servicio

import (
	"context"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Lo que «Cómo le fue» y el simulador suman a la oferta (T-NUE-82 y T-NUE-83, RF-85 b).

// gananciaSinOferta es «Habrías ganado sin ella»: las unidades del producto principal que se vendían en esos
// días, por lo que dejaba a precio normal el juego de la oferta, con el costo de hoy. nil si no venía vendiendo.
func (s *Servicio) gananciaSinOferta(ctx context.Context, g Guardada, porDia dinero.Milesimas, dias int) (*dinero.Centavos, error) {
	if porDia <= 0 || dias <= 0 {
		return nil, nil
	}
	var o Oferta
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		o, err = s.componer(ctx, q, g)
		return err
	})
	if err != nil {
		return nil, err
	}
	principal := productoPrincipal(o.Oferta)
	var porJuego int64
	for _, it := range o.Items {
		if it.ProductoID != principal {
			continue
		}
		switch o.Tipo {
		case dominio.TipoPrecio:
			porJuego = 1000
		case dominio.TipoCantidad:
			porJuego = o.CantidadMinima * 1000
		default:
			porJuego = int64(it.CantidadMilesimas)
		}
		break
	}
	if porJuego <= 0 {
		return nil, nil
	}
	v, err := dinero.MultiplicarDividir(int64(o.Evaluacion.MargenSinOfertaCentavos), int64(porDia)*int64(dias), porJuego)
	if err != nil {
		return nil, nil // fuera de rango: no se informa
	}
	out := dinero.Centavos(v)
	return &out, nil
}

// comprasDeProducto es la parte opcional del puerto Catalogo que da la fecha de la última compra.
type comprasDeProducto interface {
	UltimaCompraDeProducto(ctx context.Context, productoID int64) (*string, error)
}

// CostoCompraFecha es el día (AAAA-MM-DD) de la última compra del producto principal, para «Se usa el costo
// real, de la compra del …»; nil con costo estimado o sin compras.
func (s *Servicio) CostoCompraFecha(ctx context.Context, o dominio.Oferta, ev dominio.Evaluacion) (*string, error) {
	c, ok := s.cat.(comprasDeProducto)
	id := productoPrincipal(o)
	if !ok || id == 0 || ev.CostoEstimado {
		return nil, nil
	}
	return c.UltimaCompraDeProducto(ctx, id)
}
