package dominio

import "pos/backend/internal/shared/dinero"

// La oferta por escalera en el ticket (RF-14, RN-18): todas las unidades llevan el precio del escalón alcanzado. La línea
// queda a precio normal y la diferencia va en un AJUSTE exacto por línea: no hay resto que prorratear (RN-08).

// Escalon es un precio por unidad desde cierta cantidad de unidades.
type Escalon struct {
	CantidadDesde  int64
	PrecioCentavos dinero.Centavos
}

// PorEscalera es el escalón que se muestra al lado del precio.
type PorEscalera struct {
	OfertaID       int64
	CantidadDesde  int64
	PrecioCentavos dinero.Centavos
}

// seMezcla dice si, en una de grupo, las unidades de sus productos se suman entre sí.
func (o OfertaTicket) seMezcla() bool { return o.Tipo == OfertaCantidad || o.Tipo == OfertaEscalera }

// primerEscalon es la menor cantidad que descuenta (sin escalones, ninguna alcanza).
func (o OfertaTicket) primerEscalon() int64 {
	if len(o.Escalones) == 0 {
		return sinTope / 1000
	}
	return o.Escalones[0].CantidadDesde
}

// precioAlcanzado es el del último escalón que cubren esas unidades.
func (o OfertaTicket) precioAlcanzado(unidades int64) (precio dinero.Centavos, ok bool) {
	for _, e := range o.Escalones {
		if unidades >= e.CantidadDesde {
			precio, ok = e.PrecioCentavos, true
		}
	}
	return precio, ok
}

// MejorEscalon es el primer escalón que mejora el precio de hoy del producto (que puede ser el de una oferta de precio);
// entre dos escaleras, el que pide menos unidades, después el más barato y después la más reciente. Un pack no tiene.
func MejorEscalon(ofertas []OfertaTicket, productoID int64, tipo string, precioVenta *dinero.Centavos, esPack bool) *PorEscalera {
	if tipo != "NORMAL" || esPack || precioVenta == nil {
		return nil
	}
	hoy := *precioVenta
	if m := MejorPrecioOferta(ofertas, productoID, precioVenta); m != nil {
		hoy = m.PrecioCentavos
	}
	var mejor *PorEscalera
	var deMejor OfertaTicket
	for _, o := range ofertas {
		if o.Apagada || o.Tipo != OfertaEscalera || !incluye(o, productoID) {
			continue
		}
		for _, e := range o.Escalones {
			if e.PrecioCentavos >= hoy {
				continue
			}
			if mejor == nil || e.CantidadDesde < mejor.CantidadDesde || e.CantidadDesde == mejor.CantidadDesde &&
				(e.PrecioCentavos < mejor.PrecioCentavos || e.PrecioCentavos == mejor.PrecioCentavos && masReciente(o, deMejor)) {
				mejor, deMejor = &PorEscalera{OfertaID: o.ID, CantidadDesde: e.CantidadDesde, PrecioCentavos: e.PrecioCentavos}, o
			}
			break
		}
	}
	return mejor
}

// deseadoEscalera es el reparto de una escalera sola en el ticket: suma las unidades de sus líneas y cada una baja hasta
// el precio del escalón alcanzado, si le conviene.
func (v *Venta) deseadoEscalera(o OfertaTicket) ([]ajusteDeLinea, error) {
	var lineas []ItemVenta
	var unidades dinero.Milesimas
	for _, l := range v.lineasConOferta(o.ID) {
		if l.Tipo == ItemProducto {
			lineas = append(lineas, l)
			unidades += l.CantidadMilesimas
		}
	}
	precio, ok := o.precioAlcanzado(int64(unidades / 1000))
	if !ok {
		return nil, nil
	}
	out := make([]ajusteDeLinea, 0, len(lineas))
	for _, l := range lineas {
		promo, err := dinero.ImporteLinea(precio, l.CantidadMilesimas)
		if err != nil {
			return nil, err
		}
		if promo >= l.ImporteCentavos {
			continue
		}
		otros, err := v.otrosAjustes(l.ID, o.ID)
		if err != nil {
			return nil, err
		}
		if promo+otros <= 0 { // el neto que queda: promo más los descuentos ajenos
			return nil, DatosInvalidos(MsgOfertaNetoCero)
		}
		out = append(out, ajusteDeLinea{l.ID, promo - l.ImporteCentavos})
	}
	return out, nil
}

// unidadesEscalera es cuántas unidades libres puede juntar la escalera; cero si no llegan al primer escalón.
func (t *tanteo) unidadesEscalera(o OfertaTicket) int64 {
	if len(o.Items) == 0 {
		return 0
	}
	hay, _ := t.disponibles(o, o.Items[0].ProductoID)
	if n := int64(hay / 1000); n >= o.primerEscalon() {
		return n
	}
	return 0
}

// escalera pone en disputa hasta tope unidades, todas al escalón que alcancen. Si a ninguna le conviene, no toma nada.
func (t *tanteo) escalera(o OfertaTicket, tope int64, reparto []dinero.Milesimas) error {
	n := min(t.unidadesEscalera(o), tope)
	precio, ok := o.precioAlcanzado(n)
	if !ok {
		return nil
	}
	usados, err := t.tomar(o, o.Items[0].ProductoID, dinero.Milesimas(n*1000), reparto)
	if err != nil {
		return err
	}
	promos := make([]dinero.Centavos, len(usados))
	conviene := false
	for i, u := range usados {
		if promos[i], err = dinero.ImporteLinea(precio, u.cantidad); err != nil {
			return err
		}
		conviene = conviene || promos[i] < u.importe
	}
	for i, u := range usados {
		if conviene {
			t.descontar(o.ID, u.linea, u.importe-promos[i])
		} else {
			t.libre[u.linea] += u.cantidad
		}
	}
	return nil
}
