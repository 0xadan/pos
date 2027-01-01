package dominio

import (
	"slices"

	"pos/backend/internal/shared/dinero"
)

// La oferta por categoría en el ticket (RF-14, RN-31, RN-18): un porcentaje sobre cada línea, en un AJUSTE
// propio y con la línea a precio normal. Como no depende de otras líneas, no une grupos en disputa: se suma a los que
// arman las demás ofertas y toma lo que ellas dejan libre.

func (o OfertaTicket) itemDe(productoID int64) (ItemOfertaTicket, bool) {
	i := slices.IndexFunc(o.Items, func(it ItemOfertaTicket) bool { return it.ProductoID == productoID })
	if i < 0 {
		return ItemOfertaTicket{}, false
	}
	return o.Items[i], true
}

// tomaNuevas dice si la categoría descuenta unidades nuevas del producto (CP-135).
func (o OfertaTicket) tomaNuevas(it ItemOfertaTicket) bool {
	return o.Vigente && !o.Apagada && !it.Fuera
}

// precioCategoria es el precio con descuento de una unidad o un kilo. El piso se miró con el precio de hoy de la
// oferta: sobre uno menor no se aplica (RN-31).
func (o OfertaTicket) precioCategoria(productoID int64, normal dinero.Centavos) (dinero.Centavos, bool) {
	it, ok := o.itemDe(productoID)
	if !ok || !o.tomaNuevas(it) || normal < it.PrecioNormalCentavos {
		return 0, false
	}
	precio := normal - dinero.DescuentoTruncado(normal, o.DescuentoPB)
	return precio, precio < normal
}

// descuentoCategoria es lo que la categoría puede descontar de q de la línea, que valen importe. puesto es lo que ya le
// descontaba: si la línea ya no califica (salió, terminó o su precio quedó bajo el de hoy), de ahí no pasa. Por unidad se
// trunca el descuento de una y se multiplica, así ninguna queda bajo el piso que se miró por unidad (RN-31); por peso,
// sobre el importe.
func (o OfertaTicket) descuentoCategoria(l ItemVenta, q dinero.Milesimas, importe, puesto dinero.Centavos) dinero.Centavos {
	suelta := l.Tipo == ItemProducto && l.UnidadesPorPack <= 1
	porGramos := l.Tipo == ItemPesable && !l.PorImporte
	if l.OfertaID != nil || !l.activaDeProducto() || !(suelta || porGramos) {
		return 0
	}
	it, ok := o.itemDe(*l.ProductoID)
	if !ok {
		return 0
	}
	d := dinero.DescuentoTruncado(importe, o.DescuentoPB)
	if suelta {
		var err error
		if d, err = dinero.ImporteLinea(dinero.DescuentoTruncado(l.PrecioUnitarioCentavos, o.DescuentoPB), q); err != nil {
			return 0
		}
	}
	if !o.tomaNuevas(it) || l.PrecioUnitarioCentavos < it.PrecioNormalCentavos {
		d = min(d, puesto)
	}
	return d
}

func separarCategorias(ofertas []OfertaTicket) (cats, otras []OfertaTicket) {
	for _, o := range ofertas {
		if o.Tipo == OfertaCategoria {
			cats = append(cats, o)
		} else {
			otras = append(otras, o)
		}
	}
	return cats, otras
}

func (v *Venta) puestoDeCategorias(cats []OfertaTicket) map[int64]map[int64]dinero.Centavos {
	puesto := map[int64]map[int64]dinero.Centavos{}
	for _, c := range cats {
		puesto[c.ID] = v.puestoPorLinea(c.ID)
	}
	return puesto
}

// categoriasDe son las categorías que pueden descontar alguna línea libre de un producto de esas ofertas.
func (v *Venta) categoriasDe(ofertas, cats []OfertaTicket) []OfertaTicket {
	puesto := v.puestoDeCategorias(cats)
	var out []OfertaTicket
	for _, c := range cats {
		if slices.ContainsFunc(v.Items, func(l ItemVenta) bool {
			return c.descuentoCategoria(l, l.CantidadMilesimas, l.ImporteCentavos, puesto[c.ID][l.ID]) > 0 &&
				slices.ContainsFunc(ofertas, func(o OfertaTicket) bool { return nombra(o, *l.ProductoID) })
		}) {
			out = append(out, c)
		}
	}
	return out
}

// solasContraCategoria son las ofertas que no se pisan con otra pero comparten una línea libre con una categoría: entran
// en disputa. Una terminada, solo si ya descontaba con AJUSTE.
func (v *Venta) solasContraCategoria(grupos [][]OfertaTicket, otras, cats []OfertaTicket) [][]OfertaTicket {
	for _, o := range otras {
		if slices.ContainsFunc(grupos, func(g []OfertaTicket) bool {
			return slices.ContainsFunc(g, func(x OfertaTicket) bool { return x.ID == o.ID })
		}) {
			continue
		}
		if (o.Vigente || v.enLineaLibre(o)) && len(v.categoriasDe([]OfertaTicket{o}, cats)) > 0 {
			grupos = append(grupos, []OfertaTicket{o})
		}
	}
	return grupos
}

// repartirCategorias reparte las categorías sobre las líneas de los productos que no están en ninguna disputa.
func (v *Venta) repartirCategorias(cats []OfertaTicket, grupos [][]OfertaTicket) (map[int64][]ajusteDeLinea, error) {
	delGrupo := map[int64]bool{}
	for _, c := range cats {
		delGrupo[c.ID] = true
	}
	lineas, netos, err := v.lineasEnDisputa(delGrupo, func(l ItemVenta) bool {
		return !slices.ContainsFunc(grupos, func(g []OfertaTicket) bool {
			return slices.ContainsFunc(g, func(o OfertaTicket) bool { return nombra(o, *l.ProductoID) })
		})
	})
	if err != nil {
		return nil, err
	}
	t := &tanteo{lineas: lineas, neto: netos, partes: map[int64][]ajusteDeLinea{}, libre: libres(lineas),
		conserva:  func(int64, int64) dinero.Centavos { return sinTope },
		puestoCat: v.puestoDeCategorias(cats)}
	if err := t.resto(nil, cats); err != nil {
		return nil, err
	}
	return t.partes, nil
}

// resto pone sobre lo que quedó libre las ofertas que se resuelven línea por línea. Sin categorías, las de precio en el
// orden dado; con ellas, cada línea toma la que más baja y, en un empate, la más reciente.
func (t *tanteo) resto(precios, cats []OfertaTicket) error {
	if len(cats) == 0 {
		for _, o := range precios {
			if err := t.precio(o); err != nil {
				return err
			}
		}
		return nil
	}
	for i, l := range t.lineas {
		q := t.libre[i]
		if q <= 0 {
			continue
		}
		normal := l.ImporteCentavos
		if q != l.CantidadMilesimas {
			var err error
			if normal, err = dinero.ImporteLinea(l.PrecioUnitarioCentavos, q); err != nil {
				return err
			}
		}
		var mejor *OfertaTicket
		var baja dinero.Centavos
		considerar := func(o *OfertaTicket, parte dinero.Centavos) {
			x := t.efectivo(o.ID, i, parte)
			if x > 0 && (mejor == nil || x > baja || x == baja && masReciente(*o, *mejor)) {
				mejor, baja = o, x
			}
		}
		for j := range precios {
			o := &precios[j]
			if !nombra(*o, *l.ProductoID) || !t.puede(*o, l) || !t.admitePrecio(*o, l) {
				continue
			}
			promo, err := dinero.ImporteLinea(o.PrecioCentavos, q)
			if err != nil {
				return err
			}
			considerar(o, normal-promo)
		}
		for j := range cats {
			considerar(&cats[j], cats[j].descuentoCategoria(l, q, normal, t.puestoCat[cats[j].ID][l.ID]))
		}
		if mejor != nil {
			t.libre[i] = 0
			t.descontar(mejor.ID, i, baja)
		}
	}
	return nil
}
