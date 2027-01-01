package servicio

import (
	"context"

	"pos/backend/internal/shared/db"
)

// Aviso de cambios de precio y costo (RN-25, ADR 0153). Cada transacción que los cambia avisa una sola vez, al final y
// con todos los productos juntos: en el medio de una boleta o de un grupo hay costos a medio cambiar.

// CambioProducto es un producto cuyo precio, costo o grupo cambió.
type CambioProducto struct {
	ProductoID int64
	SubioCosto bool
}

// AlCambiarPrecios es el puerto que se entera, dentro de la misma transacción; un error deshace el cambio.
type AlCambiarPrecios interface {
	PreciosCambiados(ctx context.Context, tx db.Ejecutor, cambios []CambioProducto) error
}

// ConAlCambiarPrecios cablea el puerto (nil = nadie escucha).
func (s *Servicio) ConAlCambiarPrecios(p AlCambiarPrecios) *Servicio {
	s.alCambiarPrecios = p
	return s
}

// juntador acumula los productos tocados de una transacción; viaja en el contexto.
type juntador struct{ cambios []CambioProducto }

type claveJuntador struct{}

func (j *juntador) anotar(c CambioProducto) {
	for i := range j.cambios {
		if j.cambios[i].ProductoID == c.ProductoID {
			j.cambios[i].SubioCosto = j.cambios[i].SubioCosto || c.SubioCosto
			return
		}
	}
	j.cambios = append(j.cambios, c)
}

// anotarCambio suma el producto al juntador de la transacción; sin juntador avisa en el acto, para que un camino
// olvidado no pierda el aviso.
func (s *Servicio) anotarCambio(ctx context.Context, tx db.Ejecutor, productoID int64, subioCosto bool) error {
	if s.alCambiarPrecios == nil {
		return nil
	}
	c := CambioProducto{ProductoID: productoID, SubioCosto: subioCosto}
	if j, ok := ctx.Value(claveJuntador{}).(*juntador); ok {
		j.anotar(c)
		return nil
	}
	return s.alCambiarPrecios.PreciosCambiados(ctx, tx, []CambioProducto{c})
}

// juntarCambios corre fn con un juntador y avisa al final. Si ya hay uno, avisa quien lo puso.
func (s *Servicio) juntarCambios(ctx context.Context, tx db.Ejecutor, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(claveJuntador{}).(*juntador); ok {
		return fn(ctx)
	}
	j := &juntador{}
	ctx = context.WithValue(ctx, claveJuntador{}, j)
	if err := fn(ctx); err != nil {
		return err
	}
	if s.alCambiarPrecios == nil || len(j.cambios) == 0 {
		return nil
	}
	return s.alCambiarPrecios.PreciosCambiados(ctx, tx, j.cambios)
}

// enTxConPrecios es la transacción de todo lo que puede cambiar precios, costos o grupos.
func (s *Servicio) enTxConPrecios(ctx context.Context, fn func(ctx context.Context, tx db.Ejecutor) error) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return s.juntarCambios(ctx, tx, func(ctx context.Context) error { return fn(ctx, tx) })
	})
}

// fijarGrupoTx cambia el grupo de un producto: las ofertas de grupo cambian de productos con él (0128).
func (s *Servicio) fijarGrupoTx(ctx context.Context, tx db.Ejecutor, productoID int64, grupoID *int64) error {
	if err := s.repo.FijarGrupoProducto(ctx, tx, productoID, grupoID); err != nil {
		return err
	}
	return s.anotarCambio(ctx, tx, productoID, false)
}
