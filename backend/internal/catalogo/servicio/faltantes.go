package servicio

import (
	"context"
	"fmt"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

// «Se acabó» (T-NUE-136, RF-18, RF-30, CP-87, ADR 0118). Lo usa cualquier operador, sin PIN ni turno, y corre en la
// base local. No toca stock, precios ni tickets; la marca guarda quién y cuándo, así que no se audita aparte.

// Faltantes son los productos anotados hoy vigentes, del más nuevo al más viejo.
func (s *Servicio) Faltantes(ctx context.Context) ([]dominio.Faltante, error) {
	return s.repo.ListarFaltantes(ctx, s.base.Lector(), 0, s.ahora())
}

// AnotarFaltante deja anotado que el producto se acabó o que queda poco. Si ya estaba así devuelve esa marca con
// nueva = false; si estaba con el otro nivel, la reemplaza.
func (s *Servicio) AnotarFaltante(ctx context.Context, productoID int64, nivel dominio.NivelFaltante) (f dominio.Faltante, nueva bool, err error) {
	if !nivel.Valido() {
		return f, false, dominio.DatosInvalidos("Elegí «Se acabó» o «Queda poco».")
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		nueva = false
		if err := s.sePuedeAnotar(ctx, tx, productoID); err != nil {
			return err
		}
		usuario, err := s.quienAnota(ctx, tx)
		if err != nil {
			return err
		}
		ahora := s.ahora()
		vigentes, err := s.repo.ListarFaltantes(ctx, tx, productoID, ahora)
		if err != nil {
			return err
		}
		if len(vigentes) > 0 && vigentes[0].Nivel != nivel {
			if err := s.repo.QuitarFaltante(ctx, tx, productoID, usuario, ahora); err != nil {
				return err
			}
			vigentes = nil
		}
		if len(vigentes) == 0 {
			if err := s.repo.InsertarFaltante(ctx, tx, productoID, usuario, nivel, ahora); err != nil {
				return err
			}
			nueva = true
			if vigentes, err = s.repo.ListarFaltantes(ctx, tx, productoID, ahora); err != nil {
				return err
			}
			if len(vigentes) == 0 {
				return fmt.Errorf("la marca del producto %d no quedó vigente", productoID)
			}
		}
		f = vigentes[0]
		return nil
	})
	if err != nil {
		return dominio.Faltante{}, false, fmt.Errorf("anotar faltante del producto %d: %w", productoID, err)
	}
	return f, nueva, nil
}

func (s *Servicio) sePuedeAnotar(ctx context.Context, tx db.Ejecutor, productoID int64) error {
	p, err := s.repo.LeerProducto(ctx, tx, productoID)
	switch {
	case err != nil:
		return err
	case !p.Activo:
		return dominio.ErrProductoDeBaja
	case p.Tipo == dominio.TipoPrecioLibre:
		return dominio.ErrFaltantePrecioLibre
	}
	return nil
}

// faltanteDeAntesTx anota uno que se vio a esa hora, sin conexión (RN-29). Si ya estaba igual, si la marca con el otro
// nivel es más nueva o si después alguien lo quitó, no hace nada; si después entró una compra, la marca queda pero no
// vuelve a aparecer.
func (s *Servicio) faltanteDeAntesTx(ctx context.Context, tx db.Ejecutor, productoID, usuarioID int64, nivel dominio.NivelFaltante, cuando time.Time) error {
	if !nivel.Valido() {
		return dominio.DatosInvalidos("Elegí «Se acabó» o «Queda poco».")
	}
	if err := s.sePuedeAnotar(ctx, tx, productoID); err != nil {
		return err
	}
	vigentes, err := s.repo.ListarFaltantes(ctx, tx, productoID, s.ahora())
	if err != nil {
		return err
	}
	if len(vigentes) > 0 && (vigentes[0].Nivel == nivel || vigentes[0].AnotadoEn.After(cuando)) {
		return nil
	}
	if resuelto, err := s.repo.FaltanteResueltoDesde(ctx, tx, productoID, cuando); err != nil || resuelto {
		return err
	}
	if len(vigentes) > 0 {
		// El reemplazo quita a la hora en que se vio: con la hora de subida, lo que se vio después se daría por resuelto.
		if err := s.repo.QuitarFaltante(ctx, tx, productoID, usuarioID, cuando); err != nil {
			return err
		}
	}
	return s.repo.InsertarFaltante(ctx, tx, productoID, usuarioID, nivel, cuando)
}

// QuitarFaltante saca la marca del producto. Si no estaba anotado no hace nada.
func (s *Servicio) QuitarFaltante(ctx context.Context, productoID int64) error {
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.repo.LeerProducto(ctx, tx, productoID); err != nil {
			return err
		}
		usuario, err := s.quienAnota(ctx, tx)
		if err != nil {
			return err
		}
		return s.repo.QuitarFaltante(ctx, tx, productoID, usuario, s.ahora())
	})
	if err != nil {
		return fmt.Errorf("quitar faltante del producto %d: %w", productoID, err)
	}
	return nil
}

// quienAnota es el operador del momento o, sin operador, el Dueño.
func (s *Servicio) quienAnota(ctx context.Context, tx db.Ejecutor) (int64, error) {
	if id := operador.ID(ctx, 0); id != 0 {
		return id, nil
	}
	act, err := s.actor(ctx, tx)
	return act.UsuarioID, err
}

// faltaEnBorrador cuenta los anotados que no están en el borrador abierto del proveedor (0 si no tiene borrador). Con
// más de uno mira el último, el mismo que abre la pantalla.
func (s *Servicio) faltaEnBorrador(ctx context.Context, q db.Ejecutor, proveedorID int64, items []dominio.ItemReposicion) (int, error) {
	ps, err := s.repo.ListarPedidos(ctx, q, FiltroPedidos{Estado: dominio.PedidoBorrador, ProveedorID: proveedorID, Limite: 1})
	if err != nil || len(ps) == 0 {
		return 0, err
	}
	p, err := s.repo.LeerPedido(ctx, q, ps[0].ID)
	if err != nil {
		return 0, err
	}
	pedidos := make(map[int64]bool, len(p.Items))
	for _, it := range p.Items {
		pedidos[it.ProductoID] = true
	}
	faltan := 0
	for _, it := range items {
		if it.Anotado != nil && !pedidos[it.ProductoID] {
			faltan++
		}
	}
	return faltan, nil
}
