package dominio

import (
	"slices"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Ofertas en la línea de venta (RF-14, RN-18, RN-08). Todo es puro: pos no
// importa el módulo ofertas; el servicio le pasa OfertaTicket ya filtradas.

// TipoOferta es el tipo de oferta tal como lo ve el ticket.
type TipoOferta string

const (
	OfertaPrecio   TipoOferta = "PRECIO"
	OfertaCantidad TipoOferta = "CANTIDAD"
	OfertaCombo    TipoOferta = "COMBO"
	OfertaCruzada  TipoOferta = "CRUZADA"
	OfertaEscalera TipoOferta = "ESCALERA"
	// OfertaCategoria es un porcentaje sobre los productos de una categoría (ver ofertas_categoria.go).
	OfertaCategoria TipoOferta = "CATEGORIA"
)

// RolOferta es el rol de un producto dentro de la oferta.
type RolOferta string

const (
	RolItem        RolOferta = "ITEM"
	RolDisparador  RolOferta = "DISPARADOR"
	RolComplemento RolOferta = "COMPLEMENTO"
)

// Mensajes al cajero.
const (
	MsgOfertaNetoCero   = "Ese producto tiene un descuento que, con la oferta, lo deja en $0 o menos: sacá el descuento primero."
	MsgAjusteOfertaSupr = "El descuento de la oferta se quita solo: sacá el producto que lo da."
)

// ItemOfertaTicket es un producto de la oferta.
type ItemOfertaTicket struct {
	ProductoID           int64
	Rol                  RolOferta
	CantidadMilesimas    dinero.Milesimas // unidades (1000 = 1) o gramos (pesable: 1 = 1 g)
	PrecioNormalCentavos dinero.Centavos  // por unidad o por kg, al leer la oferta
	Pesable              bool             // el precio de la oferta va por kilo (propuesta 0130)
	// Fuera es de una categoría: entró alguna vez y ya no participa. Conserva lo puesto y no toma nada nuevo (CP-135).
	Fuera bool
}

// OfertaTicket es lo que el puerto Ofertas le da a pos, ya filtrada por el servicio.
type OfertaTicket struct {
	ID                int64
	Titulo            string
	Tipo              TipoOferta
	PrecioCentavos    dinero.Centavos
	CantidadMinima    int64
	DescuentoCentavos dinero.Centavos
	DescuentoPB       dinero.PuntosBasicos
	VigenciaDesde     time.Time
	VigenciaHasta     time.Time
	// Vigente: ACTIVA y dentro de su vigencia ahora. Una oferta que solo está porque
	// ya hay líneas suyas en el ticket (finalizada o vencida) va en falso: no etiqueta líneas nuevas.
	Vigente bool
	// Apagada: quedó bajo el costo (RN-25) y llega con Vigente en falso. Conserva lo puesto y no toma nada nuevo.
	Apagada bool
	// Mezcla: es de un grupo de precio (propuesta 0144). Por cantidad, sus productos se suman entre sí.
	Mezcla      bool
	GrupoNombre string
	Items       []ItemOfertaTicket
	// Escalones es de una escalera, ordenados por cantidad.
	Escalones []Escalon
	// MargenMinimoPB es el margen mínimo de la oferta, para avisar al descontar a mano (RN-31).
	MargenMinimoPB dinero.PuntosBasicos
	// MontoMinimoCentavos es de una por monto: desde cuánto descuenta DescuentoPB. No lleva Items (ver ofertas_monto.go).
	MontoMinimoCentavos dinero.Centavos
}

// delJuego son los renglones que hacen un juego: todos o, en una por cantidad o escalera de un grupo, uno que vale por cualquiera.
func (o OfertaTicket) delJuego() []ItemOfertaTicket {
	if o.Mezcla && o.seMezcla() && len(o.Items) > 1 {
		return o.Items[:1]
	}
	return o.Items
}

// sirve dice si el producto cuenta para el renglón pedido de la oferta.
func (o OfertaTicket) sirve(pedido, productoID int64) bool {
	return pedido == productoID || (o.Mezcla && o.seMezcla() && nombra(o, productoID))
}

// DisparadorCruzada es un producto disparador de la venta cruzada propuesta.
type DisparadorCruzada struct {
	ProductoID        int64
	CantidadMilesimas dinero.Milesimas
}

// AvisoCruzada es la propuesta de venta cruzada (RF-84).
type AvisoCruzada struct {
	OfertaID                     int64
	Titulo                       string
	DescuentoCentavos            dinero.Centavos
	ComplementoProductoID        int64
	ComplementoCantidadMilesimas dinero.Milesimas
	// Disparadores son los que pide la oferta, con la cantidad de un juego.
	Disparadores []DisparadorCruzada
	// FaltaUna: no es una venta cruzada, sino una por cantidad a la que le falta una unidad (propuesta 0145). El
	// complemento es una más de lo que ya lleva y el descuento, lo que se ahorra de verdad.
	FaltaUna *OfertaTicket
	// FaltaCentavos es de un descuento por monto: cuánto falta para llegar. No lleva complemento.
	FaltaCentavos dinero.Centavos
	// DescuentoPB es el porcentaje de ese descuento por monto, para el texto del aviso.
	DescuentoPB dinero.PuntosBasicos
}

// masReciente dice si a le gana a b como «la más reciente» (desde, después ID).
func masReciente(a, b OfertaTicket) bool {
	if !a.VigenciaDesde.Equal(b.VigenciaDesde) {
		return a.VigenciaDesde.After(b.VigenciaDesde)
	}
	return a.ID > b.ID
}

// ConOferta devuelve p con la oferta PRECIO, CANTIDAD, COMBO o ESCALERA que le toca y que
// conviene a nivel unidad (AD-1): la de VigenciaDesde mayor (empate: mayor ID).
// En PRECIO además pone el precio de la oferta. Si ninguna conviene, vuelve igual.
// Con dos o más ofertas para el mismo producto no pone ninguna: decide AplicarOfertas (ver ofertas_competencia.go).
func (p ProductoTicket) ConOferta(ofertas []OfertaTicket) ProductoTicket {
	p, ofertas = p.sinApagadas(ofertas)
	if p.Tipo != "NORMAL" || p.PrecioVentaCentavos == nil || p.PrecioPackCentavos != nil || p.UnidadesPorPack > 1 || ofertasCon(ofertas, p.ProductoID) > 1 {
		return p
	}
	var mejor *OfertaTicket
	for i := range ofertas {
		o := ofertas[i]
		if !incluye(o, p.ProductoID) || !convieneUnidad(o, p) {
			continue
		}
		if mejor == nil || masReciente(o, *mejor) {
			mejor = &ofertas[i]
		}
	}
	if mejor == nil {
		return p
	}
	id := mejor.ID
	p.OfertaID, p.OfertaTipo = &id, mejor.Tipo
	if mejor.Tipo == OfertaPrecio {
		precio := mejor.PrecioCentavos
		p.PrecioVentaCentavos = &precio
	}
	return p
}

// PrecioOferta es el precio de oferta de una unidad o de un kilo, para mostrarlo al lado del normal.
type PrecioOferta struct {
	OfertaID       int64
	PrecioCentavos dinero.Centavos
}

// MejorPrecioOferta es la oferta PRECIO o CATEGORIA que deja más barato el producto (empate: la más reciente); nil si
// ninguna baja su precio normal.
func MejorPrecioOferta(ofertas []OfertaTicket, productoID int64, normal *dinero.Centavos) *PrecioOferta {
	if normal == nil {
		return nil
	}
	var mejor *OfertaTicket
	var deMejor dinero.Centavos
	for i, o := range ofertas {
		precio, ok := o.PrecioCentavos, false
		switch o.Tipo {
		case OfertaPrecio:
			ok = !o.Apagada && incluye(o, productoID) && precio < *normal
		case OfertaCategoria:
			precio, ok = o.precioCategoria(productoID, *normal)
		}
		if !ok {
			continue
		}
		if mejor == nil || precio < deMejor || (precio == deMejor && masReciente(o, *mejor)) {
			mejor, deMejor = &ofertas[i], precio
		}
	}
	if mejor == nil {
		return nil
	}
	return &PrecioOferta{OfertaID: mejor.ID, PrecioCentavos: deMejor}
}

// EnOferta es MejorPrecioOferta según el tipo del producto. Un pack no tiene: la oferta es de la unidad.
func EnOferta(ofertas []OfertaTicket, productoID int64, tipo string, precioVenta, precioKg *dinero.Centavos, esPack bool) *PrecioOferta {
	switch {
	case tipo == "PESABLE":
		return MejorPrecioOferta(ofertas, productoID, precioKg)
	case tipo == "NORMAL" && !esPack:
		return MejorPrecioOferta(ofertas, productoID, precioVenta)
	}
	return nil
}

// PorCantidad es una oferta «2 por $3.500», para mostrarla al lado del precio (propuesta 0146).
type PorCantidad struct {
	OfertaID       int64
	Cantidad       int64
	PrecioCentavos dinero.Centavos
}

// MejorPorCantidad es la oferta CANTIDAD del producto que deja la unidad más barata (empate: la más reciente); nil si no
// hay o si no le gana a su precio de hoy, que puede ser el de una oferta de precio. Un pack no tiene.
func MejorPorCantidad(ofertas []OfertaTicket, productoID int64, tipo string, precioVenta *dinero.Centavos, esPack bool) *PorCantidad {
	if tipo != "NORMAL" || esPack || precioVenta == nil {
		return nil
	}
	hoy := *precioVenta
	if m := MejorPrecioOferta(ofertas, productoID, precioVenta); m != nil {
		hoy = m.PrecioCentavos
	}
	var mejor *OfertaTicket
	for i, o := range ofertas {
		if o.Apagada || o.Tipo != OfertaCantidad || o.CantidadMinima < 2 || !incluye(o, productoID) || int64(o.PrecioCentavos) >= int64(hoy)*o.CantidadMinima {
			continue
		}
		if mejor != nil {
			esta, otra := int64(o.PrecioCentavos)*mejor.CantidadMinima, int64(mejor.PrecioCentavos)*o.CantidadMinima
			if esta > otra || (esta == otra && !masReciente(o, *mejor)) {
				continue
			}
		}
		mejor = &ofertas[i]
	}
	if mejor == nil {
		return nil
	}
	return &PorCantidad{OfertaID: mejor.ID, Cantidad: mejor.CantidadMinima, PrecioCentavos: mejor.PrecioCentavos}
}

// SinCategorias deja afuera las ofertas por categoría: donde el importe ya viene dado no descuentan (RN-31).
func SinCategorias(ofertas []OfertaTicket) []OfertaTicket {
	_, otras := separarCategorias(ofertas)
	return otras
}

// ConOfertaPorKilo es ConOferta para un pesable (RN-06, RN-18, propuesta 0130). Por gramos, igual que por unidad: una
// sola oferta va en el precio y, si se pisan, decide AplicarOfertas. Por importe (o con una etiqueta que trae el
// importe) la línea toma siempre la oferta por kilo más barata: el importe no cambia y suben los gramos.
func (p ProductoTicket) ConOfertaPorKilo(ofertas []OfertaTicket, porImporte bool) ProductoTicket {
	p, ofertas = p.sinApagadas(ofertas)
	if p.Tipo != "PESABLE" || (!porImporte && ofertasCon(ofertas, p.ProductoID) > 1) {
		return p
	}
	// Por gramos, una categoría no va en el precio: descuenta con un AJUSTE.
	if !porImporte {
		_, ofertas = separarCategorias(ofertas)
	}
	if m := MejorPrecioOferta(ofertas, p.ProductoID, p.PrecioKgCentavos); m != nil {
		tipo := ofertas[slices.IndexFunc(ofertas, func(o OfertaTicket) bool { return o.ID == m.OfertaID })].Tipo
		p.OfertaID, p.OfertaTipo, p.PrecioKgCentavos = &m.OfertaID, tipo, &m.PrecioCentavos
	}
	return p
}

// sinApagadas saca las apagadas, que no se ponen, y anota en p las que nombran al producto (RN-25). Igual con una
// categoría terminada o de la que el producto salió (CP-135).
func (p ProductoTicket) sinApagadas(ofertas []OfertaTicket) (ProductoTicket, []OfertaTicket) {
	p.apagadas = nil
	resto := make([]OfertaTicket, 0, len(ofertas))
	for _, o := range ofertas {
		sale := o.Apagada
		if o.Tipo == OfertaCategoria {
			it, ok := o.itemDe(p.ProductoID)
			sale = sale || !o.Vigente || (ok && it.Fuera)
		}
		switch {
		case !sale:
			resto = append(resto, o)
		case nombra(o, p.ProductoID):
			p.apagadas = append(p.apagadas, o.ID)
		}
	}
	return p, resto
}

func incluye(o OfertaTicket, productoID int64) bool {
	if o.Tipo == OfertaCruzada {
		return false
	}
	for _, it := range o.Items {
		if it.ProductoID == productoID {
			return true
		}
	}
	return false
}

// convieneUnidad dice si la oferta baja el precio con el precio vigente de p.
func convieneUnidad(o OfertaTicket, p ProductoTicket) bool {
	switch o.Tipo {
	case OfertaPrecio:
		return o.PrecioCentavos < *p.PrecioVentaCentavos
	case OfertaEscalera:
		// En una de grupo, la que ya está más barata que todos los escalones también junta unidades si alguno le sirve a
		// otro producto del grupo; a ella nunca se le sube el precio.
		return slices.ContainsFunc(o.Escalones, func(e Escalon) bool {
			return e.PrecioCentavos < *p.PrecioVentaCentavos || o.Mezcla && slices.ContainsFunc(o.Items,
				func(it ItemOfertaTicket) bool { return e.PrecioCentavos < it.PrecioNormalCentavos })
		})
	case OfertaCantidad:
		normal, err := dinero.ImporteLinea(*p.PrecioVentaCentavos, dinero.Milesimas(o.CantidadMinima*1000))
		return err == nil && o.PrecioCentavos < normal
	case OfertaCombo:
		var normal dinero.Centavos
		for _, it := range o.Items {
			precio := it.PrecioNormalCentavos
			if it.ProductoID == p.ProductoID {
				precio = *p.PrecioVentaCentavos
			}
			imp, err := dinero.ImporteLinea(precio, it.CantidadMilesimas)
			if err != nil {
				return false
			}
			normal += imp
		}
		return o.PrecioCentavos < normal
	}
	return false
}

func (it ItemVenta) activaDeProducto() bool {
	return (it.Tipo == ItemProducto || it.Tipo == ItemPesable) && it.CantidadMilesimas > 0 && it.ProductoID != nil
}

// ajusteDeLinea es lo que AplicarOfertas quiere dejar sobre una línea.
type ajusteDeLinea struct {
	lineaID int64
	monto   dinero.Centavos // negativo
}

// otrosAjustes suma los ajustes activos de la línea que no son de la oferta ofertaID.
func (v *Venta) otrosAjustes(lineaID, ofertaID int64) (dinero.Centavos, error) {
	var suma dinero.Centavos
	for _, a := range v.Items {
		if a.Tipo != ItemAjuste || a.CantidadMilesimas <= 0 || a.ItemAjustadoID == nil || *a.ItemAjustadoID != lineaID {
			continue
		}
		// El del monto no cuenta: se calcula después de todas y se acomoda a ellas.
		if a.esDeMonto() || (a.OfertaID != nil && *a.OfertaID == ofertaID) {
			continue
		}
		var err error
		if suma, err = sumarCentavos(suma, a.ImporteCentavos); err != nil {
			return 0, err
		}
	}
	return suma, nil
}

func (v *Venta) lineasConOferta(ofertaID int64) []ItemVenta {
	var out []ItemVenta
	for _, it := range v.Items {
		if it.activaDeProducto() && it.OfertaID != nil && *it.OfertaID == ofertaID && it.UnidadesPorPack <= 1 {
			out = append(out, it)
		}
	}
	return out
}

func (v *Venta) unidadesDe(productoID int64) dinero.Milesimas {
	var total dinero.Milesimas
	for _, it := range v.Items {
		if it.activaDeProducto() && *it.ProductoID == productoID {
			total += it.CantidadMilesimas
		}
	}
	return total
}

// precioMinimoLineas devuelve el menor precio unitario de las líneas que cuentan.
func precioMinimoLineas(lineas []ItemVenta, cuenta func(ItemVenta) bool) (dinero.Centavos, bool) {
	var min dinero.Centavos
	var hay bool
	for _, l := range lineas {
		if !cuenta(l) {
			continue
		}
		if !hay || l.PrecioUnitarioCentavos < min {
			min, hay = l.PrecioUnitarioCentavos, true
		}
	}
	return min, hay
}

// deseadoCantidadCombo calcula el reparto de CANTIDAD y COMBO (AD-1, AD-3).
func (v *Venta) deseadoCantidadCombo(o OfertaTicket) ([]ajusteDeLinea, error) {
	lineas := v.lineasConOferta(o.ID)
	if len(lineas) == 0 || len(o.Items) == 0 {
		return nil, nil
	}
	var juegos int64 = -1
	var normalConjunto dinero.Centavos
	for _, it := range o.delJuego() {
		// Las líneas ya son de esta oferta: si se mezclan cuentan todas, aunque el producto haya salido del grupo.
		cuenta := func(l ItemVenta) bool {
			return *l.ProductoID == it.ProductoID || (o.Mezcla && o.Tipo == OfertaCantidad)
		}
		precio, hay := precioMinimoLineas(lineas, cuenta)
		if !hay {
			return nil, nil
		}
		var unidades dinero.Milesimas
		for _, l := range lineas {
			if cuenta(l) {
				unidades += l.CantidadMilesimas
			}
		}
		cantidad := it.CantidadMilesimas
		if o.Tipo == OfertaCantidad {
			cantidad = dinero.Milesimas(o.CantidadMinima * 1000)
		}
		if cantidad <= 0 {
			return nil, nil
		}
		j := int64(unidades / cantidad)
		if juegos < 0 || j < juegos {
			juegos = j
		}
		imp, err := dinero.ImporteLinea(precio, cantidad)
		if err != nil {
			return nil, err
		}
		normalConjunto += imp
	}
	if juegos <= 0 || normalConjunto <= o.PrecioCentavos {
		return nil, nil
	}
	porJuego := normalConjunto - o.PrecioCentavos
	total, err := multiplicarEnteros(juegos, int64(porJuego))
	if err != nil {
		return nil, err
	}
	pesos := make([]dinero.Centavos, len(lineas))
	for i, l := range lineas {
		pesos[i] = l.ImporteCentavos
	}
	partes, err := dinero.Prorratear(dinero.Centavos(-total), pesos)
	if err != nil {
		return nil, err
	}
	out := make([]ajusteDeLinea, 0, len(lineas))
	for i, l := range lineas {
		otros, err := v.otrosAjustes(l.ID, o.ID)
		if err != nil {
			return nil, err
		}
		if l.ImporteCentavos+otros+partes[i] <= 0 {
			return nil, DatosInvalidos(MsgOfertaNetoCero)
		}
		if partes[i] != 0 {
			out = append(out, ajusteDeLinea{l.ID, partes[i]})
		}
	}
	return out, nil
}

// vecesCruzada devuelve cuántos juegos completos de disparadores hay en el ticket.
func (v *Venta) vecesCruzada(o OfertaTicket) int64 {
	veces := int64(-1)
	for _, it := range o.Items {
		if it.Rol != RolDisparador || it.CantidadMilesimas <= 0 {
			continue
		}
		j := int64(v.unidadesDe(it.ProductoID) / it.CantidadMilesimas)
		if veces < 0 || j < veces {
			veces = j
		}
	}
	if veces < 0 {
		return 0
	}
	return veces
}

// deseadoCruzada calcula el descuento sobre el complemento (RN-18). El
// descuento por juego se aplica al primer complemento de la oferta.
func (v *Venta) deseadoCruzada(o OfertaTicket) ([]ajusteDeLinea, error) {
	veces := v.vecesCruzada(o)
	if veces <= 0 {
		return nil, nil
	}
	var comp *ItemOfertaTicket
	for i := range o.Items {
		if o.Items[i].Rol == RolComplemento {
			comp = &o.Items[i]
			break
		}
	}
	if comp == nil || comp.CantidadMilesimas <= 0 {
		return nil, nil
	}
	var lineas []ItemVenta
	var enTicket dinero.Milesimas
	for _, l := range v.Items {
		if l.activaDeProducto() && *l.ProductoID == comp.ProductoID && l.OfertaID == nil {
			lineas = append(lineas, l)
			enTicket += l.CantidadMilesimas
		}
	}
	pedido, err := multiplicarEnteros(veces, int64(comp.CantidadMilesimas))
	if err != nil {
		return nil, err
	}
	restante := dinero.Milesimas(pedido)
	if enTicket < restante {
		restante = enTicket
	}

	var out []ajusteDeLinea
	var cantAcum dinero.Milesimas
	var impAcum, descAnterior dinero.Centavos
	for _, l := range lineas {
		if restante <= 0 {
			break
		}
		q := l.CantidadMilesimas
		if q > restante {
			q = restante
		}
		restante -= q
		cantAcum += q
		imp := l.ImporteCentavos
		if q != l.CantidadMilesimas {
			if imp, err = dinero.ImporteLinea(l.PrecioUnitarioCentavos, q); err != nil {
				return nil, err
			}
		}
		impAcum += imp

		var acumulado int64
		if o.DescuentoPB > 0 {
			acumulado, err = dinero.MultiplicarDividirHaciaCero(int64(impAcum), int64(o.DescuentoPB), 10_000)
		} else {
			acumulado, err = dinero.MultiplicarDividirHaciaCero(int64(o.DescuentoCentavos), int64(cantAcum), int64(comp.CantidadMilesimas))
		}
		if err != nil {
			return nil, err
		}
		parte := dinero.Centavos(acumulado) - descAnterior
		descAnterior = dinero.Centavos(acumulado)

		otros, err := v.otrosAjustes(l.ID, o.ID)
		if err != nil {
			return nil, err
		}
		if tope := l.ImporteCentavos + otros - 1; parte > tope { // la línea nunca queda en $0
			parte = tope
		}
		if parte > 0 {
			out = append(out, ajusteDeLinea{l.ID, -parte})
		}
	}
	return out, nil
}

// soloConservados deja, de lo deseado de una oferta ya no vigente, lo que no crea ni agranda
// un ajuste activo existente sobre la misma línea (lo puesto se mantiene, nada nuevo).
func (v *Venta) soloConservados(ofertaID int64, d []ajusteDeLinea) []ajusteDeLinea {
	out := make([]ajusteDeLinea, 0, len(d))
	usado := make([]bool, len(v.Items))
	for _, x := range d {
		for i := range v.Items {
			a := v.Items[i]
			if usado[i] || a.Tipo != ItemAjuste || a.CantidadMilesimas <= 0 || a.OfertaID == nil || *a.OfertaID != ofertaID ||
				a.ItemAjustadoID == nil || *a.ItemAjustadoID != x.lineaID {
				continue
			}
			if x.monto >= a.ImporteCentavos { // descuentos negativos: no más grande que el existente
				usado[i] = true
				out = append(out, x)
				break
			}
		}
	}
	return out
}

// puestoPorLinea es lo que una oferta apagada ya descontaba en cada línea, antes del Supr de una unidad si lo hubo.
func (v *Venta) puestoPorLinea(ofertaID int64) map[int64]dinero.Centavos {
	puesto := map[int64]dinero.Centavos{}
	for _, a := range v.puestos() {
		if a.Tipo == ItemAjuste && a.CantidadMilesimas > 0 && a.OfertaID != nil && *a.OfertaID == ofertaID && a.ItemAjustadoID != nil {
			puesto[*a.ItemAjustadoID] = max(puesto[*a.ItemAjustadoID], -a.ImporteCentavos)
		}
	}
	return puesto
}

// topeadoEnLoPuesto recorta lo deseado de una oferta apagada a lo que ya descontaba en cada línea (RN-25).
func (v *Venta) topeadoEnLoPuesto(ofertaID int64, d []ajusteDeLinea) []ajusteDeLinea {
	puesto := v.puestoPorLinea(ofertaID)
	out := make([]ajusteDeLinea, 0, len(d))
	for _, x := range d {
		if monto := max(x.monto, -puesto[x.lineaID]); monto < 0 { // descuentos negativos
			out = append(out, ajusteDeLinea{x.lineaID, monto})
		}
	}
	return out
}

// AplicarOfertas recalcula desde cero los AJUSTE de las ofertas pasadas (los de
// otras ofertas no se tocan) y devuelve los cambios: primero los anulados
// (cantidad 0) y después los nuevos. Es idempotente. Si una línea quedara con
// neto <= 0 devuelve un error de datos inválidos y la venta no cambia.
//
// Las ofertas por monto van al final, con AplicarMonto, que además puede pausar o
// devolver un descuento a mano al total (sin OfertaID): esos van entre los anulados.
func (v *Venta) AplicarOfertas(ofertas []OfertaTicket, ahora time.Time) ([]ItemVenta, error) {
	if v.Estado != VentaEnCurso {
		return nil, ErrTransicionInvalida
	}
	deseados := make(map[int64][]ajusteDeLinea, len(ofertas))
	disputadas := map[int64]bool{}
	_, sinMontos := separarMontos(ofertas)
	cats, otras := separarCategorias(sinMontos)
	grupos := v.gruposEnDisputa(otras)
	if len(cats) > 0 {
		grupos = v.solasContraCategoria(grupos, otras, cats)
	}
	for _, grupo := range grupos {
		reparto, err := v.repartirDisputa(grupo, v.categoriasDe(grupo, cats))
		if err != nil {
			return nil, err
		}
		for id, d := range reparto {
			deseados[id], disputadas[id] = append(deseados[id], d...), true
		}
	}
	if len(cats) > 0 {
		reparto, err := v.repartirCategorias(cats, grupos)
		if err != nil {
			return nil, err
		}
		for _, c := range cats {
			deseados[c.ID] = append(deseados[c.ID], reparto[c.ID]...)
			slices.SortFunc(deseados[c.ID], func(a, b ajusteDeLinea) int { return int(a.lineaID - b.lineaID) })
		}
	}
	for _, o := range otras {
		if disputadas[o.ID] {
			continue
		}
		var d []ajusteDeLinea
		var err error
		switch o.Tipo {
		case OfertaCantidad, OfertaCombo:
			d, err = v.deseadoCantidadCombo(o)
		case OfertaCruzada:
			d, err = v.deseadoCruzada(o)
		case OfertaEscalera:
			d, err = v.deseadoEscalera(o)
		}
		if err != nil {
			return nil, err
		}
		switch {
		case o.Tipo == OfertaEscalera && (!o.Vigente || o.Apagada): // conserva lo puesto, no toma nada nuevo
			d = v.topeadoEnLoPuesto(o.ID, d)
		case o.Tipo != OfertaCruzada:
		case o.Apagada:
			d = v.topeadoEnLoPuesto(o.ID, d)
		case !o.Vigente:
			d = v.soloConservados(o.ID, d)
		}
		deseados[o.ID] = d
	}

	prevItems := make([]ItemVenta, len(v.Items))
	copy(prevItems, v.Items)
	prevBruto, prevAjustes, prevFinal := v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos

	var anulados, nuevos []ItemVenta
	proximoID := v.siguienteItemID()
	for _, o := range sinMontos {
		d := deseados[o.ID]
		usado := make([]bool, len(d))
		for i := range v.Items {
			a := &v.Items[i]
			if a.Tipo != ItemAjuste || a.CantidadMilesimas <= 0 || a.OfertaID == nil || *a.OfertaID != o.ID {
				continue
			}
			igual := false
			for j := range d {
				if !usado[j] && a.ItemAjustadoID != nil && d[j].lineaID == *a.ItemAjustadoID && d[j].monto == a.ImporteCentavos {
					usado[j], igual = true, true
					break
				}
			}
			if !igual {
				a.CantidadMilesimas, a.ImporteCentavos = 0, 0
				anulados = append(anulados, *a)
			}
		}
		for j := range d {
			if usado[j] {
				continue
			}
			ofertaID, lineaID := o.ID, d[j].lineaID
			nuevos = append(nuevos, ItemVenta{
				ID: proximoID, VentaID: v.ID, OfertaID: &ofertaID, OfertaTipo: o.Tipo, ItemAjustadoID: &lineaID,
				Tipo: ItemAjuste, Descripcion: "Oferta: " + o.Titulo,
				OfertaPrecioCentavos: o.PrecioCentavos, OfertaPideMilesimas: v.pideDeLinea(o, lineaID),
				CantidadMilesimas: 1000, UnidadesPorPack: 1,
				PrecioUnitarioCentavos: d[j].monto, ImporteCentavos: d[j].monto,
				CreatedAt: ahora.UTC().Truncate(time.Millisecond),
			})
			proximoID++
		}
	}
	v.Items = append(v.Items, nuevos...)
	restaurar := func() {
		v.Items = prevItems
		v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos = prevBruto, prevAjustes, prevFinal
	}
	if err := v.RecalcularTotales(); err != nil {
		restaurar()
		return nil, err
	}
	antesDelMonto := len(v.Items)
	delMonto, err := v.AplicarMonto(ofertas, ahora)
	if err != nil {
		restaurar()
		return nil, err
	}
	// Las nuevas quedan al final, en el mismo orden que en v.Items.
	cambiadas := len(delMonto) - (len(v.Items) - antesDelMonto)
	return slices.Concat(anulados, delMonto[:cambiadas], nuevos, delMonto[cambiadas:]), nil
}

// AvisoCruzada devuelve como mucho un candidato: la CRUZADA más reciente con los
// disparadores completos, sin el complemento en el ticket y que de verdad baja lo que
// se paga (RF-84). Nada con el cobro abierto. ofertas son las vigentes: el ahorro se
// calcula con todas, para contar las que se pisan; pasa dice cuáles se pueden avisar.
func (v *Venta) AvisoCruzada(ofertas []OfertaTicket, pasa func(ofertaID int64) bool) *AvisoCruzada {
	if v.Estado != VentaEnCurso {
		return nil
	}
	var mejor *AvisoCruzada
	var deMejor *OfertaTicket
	for i := range ofertas {
		o := ofertas[i]
		if o.Tipo != OfertaCruzada || !pasa(o.ID) || v.vecesCruzada(o) < 1 || !v.sinComplemento(o) {
			continue
		}
		if deMejor != nil && !masReciente(o, *deMejor) {
			continue
		}
		comp, ok := o.complemento()
		if !ok {
			continue
		}
		ahorro := v.ahorroConComplemento(ofertas, o.ID, comp)
		if ahorro <= 0 {
			continue
		}
		var disparadores []DisparadorCruzada
		for _, d := range o.Items {
			if d.Rol == RolDisparador {
				disparadores = append(disparadores, DisparadorCruzada{ProductoID: d.ProductoID, CantidadMilesimas: d.CantidadMilesimas})
			}
		}
		mejor, deMejor = &AvisoCruzada{Disparadores: disparadores, OfertaID: o.ID, Titulo: o.Titulo, DescuentoCentavos: ahorro,
			ComplementoProductoID: comp.ProductoID, ComplementoCantidadMilesimas: comp.CantidadMilesimas}, &ofertas[i]
	}
	return mejor
}

// complemento es el primer complemento de la cruzada: el que recibe el descuento.
func (o OfertaTicket) complemento() (ItemOfertaTicket, bool) {
	for _, it := range o.Items {
		if it.Rol == RolComplemento && it.CantidadMilesimas > 0 {
			return it, true
		}
	}
	return ItemOfertaTicket{}, false
}

// ahorroConComplemento prueba en una copia del ticket sumar el complemento de la cruzada: cuánto menos se paga que
// llevándolo sin ella, con las demás ofertas compitiendo igual (de precio, por cantidad o combo). 0 si la cruzada no
// entraría, por ejemplo porque conviene otra oferta (auditoría 2026-12-26, B-013). El ticket no cambia.
func (v *Venta) ahorroConComplemento(ofertas []OfertaTicket, ofertaID int64, comp ItemOfertaTicket) dinero.Centavos {
	importe, err := dinero.ImporteLinea(comp.PrecioNormalCentavos, comp.CantidadMilesimas)
	if err != nil {
		return 0
	}
	productoID := comp.ProductoID
	linea := ItemVenta{ID: v.siguienteItemID(), VentaID: v.ID, ProductoID: &productoID, Tipo: ItemProducto,
		CantidadMilesimas: comp.CantidadMilesimas, UnidadesPorPack: 1,
		PrecioUnitarioCentavos: comp.PrecioNormalCentavos, ImporteCentavos: importe}
	if comp.Pesable {
		linea.Tipo = ItemPesable
	}
	if n := len(v.Items); n > 0 {
		linea.CreatedAt = v.Items[n-1].CreatedAt
	}
	con, ok := v.copiaConLinea(linea, ofertas)
	if !ok || !slices.ContainsFunc(con.Items, func(a ItemVenta) bool { return a.esAjusteOferta() && *a.OfertaID == ofertaID }) {
		return 0
	}
	// La base: el mismo ticket sin venta cruzada sobre ese complemento (dos cruzadas iguales no se tapan entre sí).
	// Quedan en la lista, sin descuento, para que las demás ofertas se repartan igual.
	sinDescuento := slices.Clone(ofertas)
	for i := range sinDescuento {
		if c, ok := sinDescuento[i].complemento(); ok && sinDescuento[i].Tipo == OfertaCruzada && c.ProductoID == comp.ProductoID {
			sinDescuento[i].DescuentoCentavos, sinDescuento[i].DescuentoPB = 0, 0
		}
	}
	sin, ok := v.copiaConLinea(linea, sinDescuento)
	if !ok {
		return 0
	}
	return sin.TotalFinalCentavos - con.TotalFinalCentavos
}

// copiaConLinea devuelve una copia del ticket con la línea sumada y las ofertas aplicadas. El ticket no cambia.
func (v *Venta) copiaConLinea(linea ItemVenta, ofertas []OfertaTicket) (*Venta, bool) {
	copia := *v
	copia.Items = append(slices.Clone(v.Items), linea)
	if err := copia.RecalcularTotales(); err != nil {
		return nil, false
	}
	if _, err := copia.AplicarOfertas(ofertas, linea.CreatedAt); err != nil {
		return nil, false
	}
	return &copia, true
}

func (v *Venta) sinComplemento(o OfertaTicket) bool {
	hay := false
	for _, it := range o.Items {
		if it.Rol != RolComplemento {
			continue
		}
		hay = true
		if v.unidadesDe(it.ProductoID) > 0 {
			return false
		}
	}
	return hay
}
