package dominio

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// El descuento por monto (RF-14, RN-18, RN-31): un porcentaje sobre las líneas marcadas cuando la compra llega a un
// importe. Se calcula después de todas las demás ofertas, así que no compite con ellas: toma lo que dejan. Nunca se
// suma a un descuento a mano al total: vale el que más descuenta y el de mano queda en pausa.

// OfertaMonto es «pb % llevando tanto o más».
const OfertaMonto TipoOferta = "MONTO"

// MarcasMonto son las ofertas por monto en las que una línea participa desde que se cargó. Es un texto para que
// ItemVenta se pueda comparar con ==.
type MarcasMonto string

// MarcarMonto arma la marca de esas ofertas; sin ninguna es "".
func MarcarMonto(ofertaIDs ...int64) MarcasMonto {
	ids := slices.Clone(ofertaIDs)
	slices.Sort(ids)
	textos := make([]string, 0, len(ids))
	for _, id := range slices.Compact(ids) {
		textos = append(textos, strconv.FormatInt(id, 10))
	}
	return MarcasMonto(strings.Join(textos, ","))
}

// IDs son las ofertas de la marca, de menor a mayor.
func (m MarcasMonto) IDs() []int64 {
	var ids []int64
	for texto := range strings.SplitSeq(string(m), ",") {
		if id, err := strconv.ParseInt(texto, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// DescuentoMonto es el descuento por monto puesto en el ticket.
type DescuentoMonto struct {
	OfertaID            int64
	DescuentoPB         dinero.PuntosBasicos
	MontoMinimoCentavos dinero.Centavos
	// BaseCentavos es sobre cuánto se descuenta: la suma de las líneas que lo reciben.
	BaseCentavos    dinero.Centavos
	ImporteCentavos dinero.Centavos // negativo
}

func (it ItemVenta) esDeMonto() bool {
	return it.Tipo == ItemAjuste && it.OfertaID != nil && it.OfertaTipo == OfertaMonto
}

// esDescuentoAlTotal es un descuento a mano sobre el total, puesto o en pausa.
func (it ItemVenta) esDescuentoAlTotal() bool {
	return it.Tipo == ItemAjuste && it.OfertaID == nil && it.ItemAjustadoID == nil &&
		(it.EnPausa || it.CantidadMilesimas > 0 && it.ImporteCentavos < 0)
}

func separarMontos(ofertas []OfertaTicket) (montos, otras []OfertaTicket) {
	for _, o := range ofertas {
		if o.Tipo == OfertaMonto {
			montos = append(montos, o)
		} else {
			otras = append(otras, o)
		}
	}
	return montos, otras
}

// netosParaMonto es lo que cada línea aporta para llegar al monto: sin señas ni envases, con las demás ofertas y los
// descuentos a mano de la línea restados; sin recargos, descuentos al total ni el propio descuento por monto.
func netosParaMonto(items []ItemVenta) map[int64]dinero.Centavos {
	netos := map[int64]dinero.Centavos{}
	for _, l := range items {
		if l.CantidadMilesimas > 0 && (l.Tipo == ItemProducto || l.Tipo == ItemPesable || l.Tipo == ItemGenerico) {
			netos[l.ID] = l.ImporteCentavos
		}
	}
	for _, a := range items {
		if a.Tipo != ItemAjuste || a.CantidadMilesimas <= 0 || a.ItemAjustadoID == nil || a.esDeMonto() ||
			(a.OfertaID == nil && a.ImporteCentavos > 0) {
			continue
		}
		if _, ok := netos[*a.ItemAjustadoID]; ok {
			netos[*a.ItemAjustadoID] += a.ImporteCentavos
		}
	}
	return netos
}

func (v *Venta) baseMonto() (dinero.Centavos, error) {
	var base dinero.Centavos
	for _, n := range netosParaMonto(v.Items) {
		var err error
		if base, err = sumarCentavos(base, n); err != nil {
			return 0, err
		}
	}
	return base, nil
}

// fueraDelMonto son las líneas que no reciben aunque estén marcadas: las que tienen otra oferta o un descuento propio,
// y las del disparador de una cruzada que está descontando.
func (v *Venta) fueraDelMonto(ofertas []OfertaTicket) map[int64]bool {
	fuera := map[int64]bool{}
	descuentan := map[int64]bool{}
	for _, a := range v.Items {
		if a.Tipo != ItemAjuste || a.CantidadMilesimas <= 0 || a.esDeMonto() {
			continue
		}
		if a.OfertaID != nil {
			descuentan[*a.OfertaID] = true
		}
		if a.ItemAjustadoID != nil && (a.OfertaID != nil || a.ImporteCentavos < 0) {
			fuera[*a.ItemAjustadoID] = true
		}
	}
	disparadores := map[int64]bool{}
	for _, o := range ofertas {
		if o.Tipo != OfertaCruzada || !descuentan[o.ID] {
			continue
		}
		for _, it := range o.Items {
			if it.Rol == RolDisparador {
				disparadores[it.ProductoID] = true
			}
		}
	}
	for _, l := range v.Items {
		precioDeOferta := l.OfertaID != nil && (l.OfertaTipo == OfertaPrecio || l.OfertaTipo == OfertaCategoria || l.OfertaTipo == "")
		if l.activaDeProducto() && (precioDeOferta || disparadores[*l.ProductoID]) {
			fuera[l.ID] = true
		}
	}
	return fuera
}

// repartoMonto es lo que una oferta por monto descontaría hoy, sin mirar si se llega al monto.
type repartoMonto struct {
	oferta OfertaTicket
	partes []ajusteDeLinea
	total  dinero.Centavos // positivo
}

// repartirMonto calcula el descuento de o. Una terminada o apagada solo lo da a las líneas que alguna vez lo tuvieron.
func (v *Venta) repartirMonto(o OfertaTicket, fuera map[int64]bool) (repartoMonto, error) {
	r := repartoMonto{oferta: o}
	var tuvo map[int64]bool
	if !o.Vigente || o.Apagada {
		tuvo = map[int64]bool{}
		for _, a := range v.Items {
			if a.esDeMonto() && *a.OfertaID == o.ID && a.ItemAjustadoID != nil {
				tuvo[*a.ItemAjustadoID] = true
			}
		}
	}
	for _, l := range v.Items {
		if !l.activaDeProducto() || l.UnidadesPorPack > 1 || l.PorImporte || fuera[l.ID] || (tuvo != nil && !tuvo[l.ID]) ||
			!slices.Contains(l.MontoOfertas.IDs(), o.ID) {
			continue
		}
		// Por unidad se trunca el descuento de una y se multiplica (RN-31); por gramos, sobre el importe.
		d := dinero.DescuentoTruncado(l.ImporteCentavos, o.DescuentoPB)
		if l.Tipo == ItemProducto {
			var err error
			if d, err = dinero.ImporteLinea(dinero.DescuentoTruncado(l.PrecioUnitarioCentavos, o.DescuentoPB), l.CantidadMilesimas); err != nil {
				return repartoMonto{}, err
			}
		}
		if d <= 0 || d >= l.ImporteCentavos {
			continue
		}
		var err error
		if r.total, err = sumarCentavos(r.total, d); err != nil {
			return repartoMonto{}, err
		}
		r.partes = append(r.partes, ajusteDeLinea{l.ID, -d})
	}
	return r, nil
}

// mejorMonto es, entre las que llegan al monto, la que más descuenta (empate: la más reciente); nil si ninguna.
func (v *Venta) mejorMonto(ofertas []OfertaTicket) (*repartoMonto, error) {
	base, err := v.baseMonto()
	if err != nil {
		return nil, err
	}
	fuera := v.fueraDelMonto(ofertas)
	var mejor *repartoMonto
	for _, o := range ofertas {
		if o.Tipo != OfertaMonto || base < o.MontoMinimoCentavos {
			continue
		}
		r, err := v.repartirMonto(o, fuera)
		if err != nil {
			return nil, err
		}
		if r.total > 0 && (mejor == nil || r.total > mejor.total || (r.total == mejor.total && masReciente(o, mejor.oferta))) {
			mejor = &r
		}
	}
	return mejor, nil
}

// descuentoAMano suma los descuentos al total, puestos o en pausa (positivo).
func (v *Venta) descuentoAMano() (dinero.Centavos, error) {
	var suma dinero.Centavos
	for _, a := range v.Items {
		if !a.esDescuentoAlTotal() {
			continue
		}
		valor := a.ImporteCentavos
		if a.EnPausa {
			valor = a.PrecioUnitarioCentavos
		}
		var err error
		if suma, err = sumarCentavos(suma, -valor); err != nil {
			return 0, err
		}
	}
	return suma, nil
}

// AplicarMonto es el último paso de AplicarOfertas: pone el descuento por monto, o pausa el descuento a mano al total,
// según cuál le conviene más al cliente (empate: el de monto). ofertas es la misma lista del ticket: usa las MONTO y
// mira las cruzadas para dejar afuera su disparador. Sin ninguna MONTO no toca nada. Devuelve primero las líneas que
// cambió (cantidad 0 las anuladas; los descuentos a mano, con o sin EnPausa) y al final las nuevas, que son las últimas
// de v.Items. Si falla, la venta no cambia.
func (v *Venta) AplicarMonto(ofertas []OfertaTicket, ahora time.Time) ([]ItemVenta, error) {
	if v.Estado != VentaEnCurso {
		return nil, ErrTransicionInvalida
	}
	montos, _ := separarMontos(ofertas)
	if len(montos) == 0 {
		return nil, nil
	}
	mejor, err := v.mejorMonto(ofertas)
	if err != nil {
		return nil, err
	}
	mano, err := v.descuentoAMano()
	if err != nil {
		return nil, err
	}
	pausar := mejor != nil && mano > 0 && mejor.total >= mano
	if mano > 0 && !pausar {
		mejor = nil
	}

	previos, prevBruto, prevAjustes, prevFinal := slices.Clone(v.Items), v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos
	restaurar := func() {
		v.Items = previos
		v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos = prevBruto, prevAjustes, prevFinal
	}
	var cambios []ItemVenta
	var usadas []bool
	if mejor != nil {
		usadas = make([]bool, len(mejor.partes))
	}
	despauso := false
	for i := range v.Items {
		a := &v.Items[i]
		switch {
		case a.esDescuentoAlTotal() && a.EnPausa != pausar:
			a.EnPausa = pausar
			if pausar {
				a.CantidadMilesimas, a.ImporteCentavos = 0, 0
			} else {
				a.CantidadMilesimas, a.ImporteCentavos = 1000, a.PrecioUnitarioCentavos
				despauso = true
			}
			cambios = append(cambios, *a)
		case a.esDeMonto() && a.CantidadMilesimas > 0:
			// Sin ganadora, la de una oferta que no vino en la lista no se toca.
			if mejor == nil {
				if !slices.ContainsFunc(montos, func(o OfertaTicket) bool { return o.ID == *a.OfertaID }) {
					continue
				}
			} else if j := mejor.igualA(*a, usadas); j >= 0 {
				usadas[j] = true
				continue
			}
			a.CantidadMilesimas, a.ImporteCentavos = 0, 0
			cambios = append(cambios, *a)
		}
	}
	if mejor != nil {
		o := mejor.oferta
		proximo := v.siguienteItemID()
		for j, p := range mejor.partes {
			if usadas[j] {
				continue
			}
			ofertaID, lineaID := o.ID, p.lineaID
			nuevo := ItemVenta{
				ID: proximo, VentaID: v.ID, OfertaID: &ofertaID, OfertaTipo: OfertaMonto, ItemAjustadoID: &lineaID,
				Tipo: ItemAjuste, Descripcion: textoDescuentoMonto(o.DescuentoPB, o.MontoMinimoCentavos),
				MontoMinimoCentavos: o.MontoMinimoCentavos, MontoDescuentoPB: o.DescuentoPB,
				CantidadMilesimas: 1000, UnidadesPorPack: 1,
				PrecioUnitarioCentavos: p.monto, ImporteCentavos: p.monto,
				CreatedAt: ahora.UTC().Truncate(time.Millisecond),
			}
			v.Items = append(v.Items, nuevo)
			cambios = append(cambios, nuevo)
			proximo++
		}
	}
	if err := v.RecalcularTotales(); err != nil {
		restaurar()
		return nil, err
	}
	if despauso && v.TotalFinalCentavos <= 0 {
		restaurar()
		return nil, DatosInvalidos("El descuento a mano dejaría el ticket en $0 o menos: sacalo primero.")
	}
	return cambios, nil
}

// igualA es la parte todavía no usada que coincide con el ajuste ya puesto, con su regla; -1 si ninguna.
func (r *repartoMonto) igualA(a ItemVenta, usadas []bool) int {
	if *a.OfertaID != r.oferta.ID || a.ItemAjustadoID == nil || a.MontoMinimoCentavos != r.oferta.MontoMinimoCentavos ||
		a.MontoDescuentoPB != r.oferta.DescuentoPB {
		return -1
	}
	for j, p := range r.partes {
		if !usadas[j] && p.lineaID == *a.ItemAjustadoID && p.monto == a.ImporteCentavos {
			return j
		}
	}
	return -1
}

// descuentoMontoDe junta los AJUSTE del monto de las líneas.
func descuentoMontoDe(items []ItemVenta) *DescuentoMonto {
	var d *DescuentoMonto
	recibe := map[int64]bool{}
	for _, a := range items {
		if !a.esDeMonto() || a.CantidadMilesimas <= 0 || a.ItemAjustadoID == nil {
			continue
		}
		if d == nil {
			d = &DescuentoMonto{OfertaID: *a.OfertaID, DescuentoPB: a.MontoDescuentoPB, MontoMinimoCentavos: a.MontoMinimoCentavos}
		}
		d.ImporteCentavos += a.ImporteCentavos
		recibe[*a.ItemAjustadoID] = true
	}
	if d == nil {
		return nil
	}
	for _, l := range items {
		if recibe[l.ID] && l.CantidadMilesimas > 0 {
			d.BaseCentavos += l.ImporteCentavos
		}
	}
	return d
}

// DescuentoMonto es el descuento por monto puesto en el ticket; nil si no hay.
func (v *Venta) DescuentoMonto() *DescuentoMonto { return descuentoMontoDe(v.Items) }

// textoDescuentoMonto es «Descuento 5 % por llevar $30.000 o más», armado con la regla y no con el título.
func textoDescuentoMonto(pb dinero.PuntosBasicos, minimo dinero.Centavos) string {
	// 1 punto básico = 0,01 %: en milésimas es ×10.
	return "Descuento " + dinero.FormatearCantidadCSV(dinero.Milesimas(pb*10)) + " % por llevar " +
		dinero.FormatearPantalla(minimo) + " o más"
}

// AvisoMonto es el «Le faltan $X» (RF-84): una oferta vigente a la que el ticket llega desde desdePB de su monto y que
// le ahorraría algo contra lo que paga hoy. Entre varias, la que más ahorra. No cambia el ticket; nada con el cobro
// abierto. DescuentoCentavos es el ahorro neto. ofertas es la lista del ticket.
func (v *Venta) AvisoMonto(ofertas []OfertaTicket, desdePB dinero.PuntosBasicos, pasa func(ofertaID int64) bool) *AvisoCruzada {
	if v.Estado != VentaEnCurso {
		return nil
	}
	base, err := v.baseMonto()
	if err != nil {
		return nil
	}
	hoy, err := v.descuentoAMano()
	if err != nil {
		return nil
	}
	if d := v.DescuentoMonto(); d != nil {
		hoy = -d.ImporteCentavos
	}
	fuera := v.fueraDelMonto(ofertas)
	var mejor *AvisoCruzada
	var deMejor OfertaTicket
	for _, o := range ofertas {
		if o.Tipo != OfertaMonto || !o.Vigente || o.Apagada || base >= o.MontoMinimoCentavos || !pasa(o.ID) {
			continue
		}
		if llega, err := dinero.ProporcionPB(base, o.MontoMinimoCentavos); err != nil || llega < desdePB {
			continue
		}
		r, err := v.repartirMonto(o, fuera)
		ahorro := r.total - hoy
		if err != nil || ahorro <= 0 ||
			(mejor != nil && (ahorro < mejor.DescuentoCentavos || (ahorro == mejor.DescuentoCentavos && !masReciente(o, deMejor)))) {
			continue
		}
		mejor, deMejor = &AvisoCruzada{OfertaID: o.ID, Titulo: o.Titulo, DescuentoCentavos: ahorro,
			FaltaCentavos: o.MontoMinimoCentavos - base, DescuentoPB: o.DescuentoPB}, o
	}
	return mejor
}
