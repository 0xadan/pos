package servicio

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// «Armar oferta con estos» (RF-83, ADR 0089): el mismo borrador del asistente (ADR 0073) sin pasar por la IA. El
// precio sale de la regla de los combos sugeridos (la mitad del descuento seguro, un cuarto con costo estimado),
// redondeado hacia arriba como todo precio calculado (RF-40). Nunca activa nada.

const (
	maxProductosBorrador = 5
	maxLetrasTitulo      = 120
)

// ConRedondeoPrecio fija el múltiplo de los precios calculados (RF-40); 0 = sin redondeo.
func (s *Servicio) ConRedondeoPrecio(multiplo dinero.Centavos) *Servicio {
	s.multiplo = multiplo
	return s
}

// BorradorConProductos deja en BORRADOR una oferta de precio (un producto) o un combo (hasta 5).
func (s *Servicio) BorradorConProductos(ctx context.Context, ids []int64) (Oferta, error) {
	if len(ids) < 1 || len(ids) > maxProductosBorrador {
		return Oferta{}, dominio.DatosInvalidos(fmt.Sprintf("Una oferta lleva de 1 a %d productos. Armala desde Ofertas.", maxProductosBorrador))
	}
	if repetidos(ids) {
		return Oferta{}, dominio.DatosInvalidos("No repitas productos.")
	}
	items := make([]dominio.ItemOferta, 0, len(ids))
	pedido := PedidoOferta{Tipo: dominio.TipoCombo}
	if len(ids) == 1 {
		pedido.Tipo = dominio.TipoPrecio
	}
	for _, id := range ids {
		items = append(items, dominio.ItemOferta{ProductoID: id, CantidadMilesimas: 1000, Rol: dominio.RolItem})
		pedido.Items = append(pedido.Items, ItemPedido{ProductoID: id, CantidadMilesimas: 1000, Rol: dominio.RolItem})
	}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		items, err = s.resolverItems(ctx, q, items, true)
		return err
	})
	if err != nil {
		return Oferta{}, err
	}
	nombres := make([]string, 0, len(items))
	var normal dinero.Centavos
	for _, it := range items {
		if it.TipoProducto == dominio.TipoProductoPesable {
			return Oferta{}, dominio.DatosInvalidos("Los productos por peso solo van en una venta cruzada. Armala desde Ofertas.")
		}
		if (it.CostoReal && it.CostoCentavos <= 0) || (!it.CostoReal && it.MargenEstimadoPB <= 0) {
			return Oferta{}, dominio.NuevoError(dominio.CodigoSinMargen,
				fmt.Sprintf("A %s le falta el costo o el margen. Cargalo y probá de nuevo.", it.Nombre))
		}
		nombres = append(nombres, it.Nombre)
		normal += it.PrecioNormalCentavos
	}
	o := dominio.Oferta{Tipo: pedido.Tipo, PrecioCentavos: normal, MargenMinimoPB: s.margenPB, Items: items}
	ev, err := dominio.Evaluar(o)
	if err != nil {
		return Oferta{}, err
	}
	descuento, err := propuesto(o, ev)
	if err != nil {
		return Oferta{}, err
	}
	precio, err := dinero.RedondearPrecio(normal-descuento, s.multiplo)
	if err != nil {
		return Oferta{}, err
	}
	if descuento < 1 || precio >= normal {
		return Oferta{}, dominio.NuevoError(dominio.CodigoSinMargen, "Con esos productos no queda margen para hacer descuento. Armala desde Ofertas.")
	}
	pedido.PrecioCentavos = precio
	pedido.Titulo = strings.Join(nombres, " + ")
	if utf8.RuneCountInString(pedido.Titulo) > maxLetrasTitulo {
		pedido.Titulo = string([]rune(pedido.Titulo)[:maxLetrasTitulo])
	}
	pedido.VigenciaDesde = s.ahora()
	pedido.VigenciaHasta = pedido.VigenciaDesde.AddDate(0, 0, s.configCombos().VigenciaDias)
	return s.CrearBorradorAsistente(ctx, pedido, nil)
}
