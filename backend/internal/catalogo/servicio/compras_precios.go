package servicio

import (
	"context"
	"fmt"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// PrecioAAplicar es el precio de venta nuevo de un producto de una compra (RF-72). En un pesable es el
// precio por kg.
type PrecioAAplicar struct {
	ProductoID int64
	Precio     dinero.Centavos
}

// AplicarPreciosCompra cambia los precios de venta de productos de una compra, todos juntos o ninguno
// (RF-72, RF-40, RF-93). Cada cambio pasa por cambiarPreciosTx: propaga al grupo de precio, deja el
// historial y la auditoría, y encola la etiqueta como un cambio de precio normal (origen MANUAL: el
// Dueño decide el precio). Devuelve cuántos productos cambiaron de verdad (los hermanos de un grupo
// cuentan). Los renglones cuyo precio ya era ese se saltean; si ninguno cambia, ErrPreciosSinCambio.
// Dos productos del mismo grupo con precios distintos: ErrPreciosDeGrupoDistintos, sin cambiar nada.
func (s *Servicio) AplicarPreciosCompra(ctx context.Context, compraID int64, precios []PrecioAAplicar) (int, error) {
	if len(precios) == 0 || len(precios) > 500 {
		return 0, dominio.DatosInvalidos("Elegí los precios para cambiar.")
	}
	vistos := map[int64]bool{}
	for _, p := range precios {
		if p.ProductoID <= 0 || p.Precio < 0 || p.Precio > dinero.MaxImporteCentavos || vistos[p.ProductoID] {
			return 0, dominio.DatosInvalidos("Los precios no son válidos.")
		}
		vistos[p.ProductoID] = true
	}
	cambiados := 0
	err := s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		cambiados = 0
		c, err := s.repo.LeerCompra(ctx, tx, compraID)
		if err != nil {
			return err
		}
		if c.Anulada {
			return dominio.ErrCompraAnulada
		}
		enCompra := map[int64]bool{}
		for _, it := range c.Items {
			enCompra[it.ProductoID] = true
		}
		for _, p := range precios {
			if !enCompra[p.ProductoID] {
				return dominio.ErrProductoFueraDeCompra
			}
		}
		// Un grupo de precio lleva un solo precio (RF-93): dos productos del mismo grupo con precios distintos se
		// rechazan nombrándolos. Antes ganaba el último sin aviso. Con el mismo precio pasan y el grupo cuenta una vez.
		prods := make([]dominio.Producto, len(precios))
		type elegido struct {
			precio dinero.Centavos
			nombre string
		}
		porGrupo := map[int64]elegido{}
		for i, p := range precios {
			prod, err := s.repo.LeerProducto(ctx, tx, p.ProductoID)
			if err != nil {
				return err
			}
			prods[i] = prod
			if prod.GrupoPrecioID == nil {
				continue
			}
			if e, ok := porGrupo[*prod.GrupoPrecioID]; ok && e.precio != p.Precio {
				return dominio.PreciosDeGrupoDistintos(e.nombre, prod.Nombre)
			}
			porGrupo[*prod.GrupoPrecioID] = elegido{p.Precio, prod.Nombre}
		}
		lote := fmt.Sprintf("compra-%d", compraID)
		for i, p := range precios {
			prod := prods[i]
			precio := p.Precio
			pedido := dominio.PreciosACambiar{PrecioVentaCentavos: &precio}
			if prod.Tipo == dominio.TipoPesable {
				pedido = dominio.PreciosACambiar{PrecioKgCentavos: &precio}
			}
			_, n, err := s.cambiarPreciosContandoTx(ctx, tx, p.ProductoID, pedido, dominio.OrigenManual, lote)
			if err != nil {
				return err
			}
			cambiados += n
		}
		if cambiados == 0 {
			return dominio.ErrPreciosSinCambio
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("aplicar precios de la compra %d: %w", compraID, err)
	}
	s.despertarPLU()
	return cambiados, nil
}
