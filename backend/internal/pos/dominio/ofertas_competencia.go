package dominio

import (
	"slices"

	"pos/backend/internal/shared/dinero"
)

// Ofertas que se pisan (RF-14, ADR de T-NUE-33): cuando dos o más comparten un producto, la caja aplica la
// combinación que más le conviene al cliente y cada unidad entra en una sola. Las líneas de esos productos
// van a precio normal y sin oferta puesta: todo el descuento sale en AJUSTE, que se recalcula solo.

// maxEnDisputa acota las ofertas de un mismo grupo que se comparan en todos los órdenes (6!): las más
// recientes que alcanzan con lo que hay en el ticket. Las que sobran se prueban igual (ver repartirDisputa).
const maxEnDisputa = 6

// ofertasCon cuenta las ofertas que nombran al producto, en cualquier rol.
func ofertasCon(ofertas []OfertaTicket, productoID int64) int {
	n := 0
	for _, o := range ofertas {
		if nombra(o, productoID) {
			n++
		}
	}
	return n
}

func nombra(o OfertaTicket, productoID int64) bool {
	return slices.ContainsFunc(o.Items, func(it ItemOfertaTicket) bool { return it.ProductoID == productoID })
}

func comparten(a, b OfertaTicket) bool {
	return slices.ContainsFunc(a.Items, func(it ItemOfertaTicket) bool { return nombra(b, it.ProductoID) })
}

// loPuesto son las líneas donde mirar qué tenía puesto la oferta: la apagada cuenta además lo que anuló el Supr de una
// unidad (RN-25).
func (v *Venta) loPuesto(o OfertaTicket) []ItemVenta {
	if o.Apagada {
		return v.puestos()
	}
	return v.Items
}

// enLineaLibre dice si la oferta ya descontó, con AJUSTE, una línea sin oferta puesta.
func (v *Venta) enLineaLibre(o OfertaTicket) bool {
	for _, a := range v.loPuesto(o) {
		if a.Tipo != ItemAjuste || a.CantidadMilesimas <= 0 || a.OfertaID == nil || *a.OfertaID != o.ID || a.ItemAjustadoID == nil {
			continue
		}
		for _, l := range v.Items {
			if l.ID == *a.ItemAjustadoID && l.OfertaID == nil {
				return true
			}
		}
	}
	return false
}

// ajustaLinea dice si la oferta tiene un AJUSTE activo sobre la línea, o lo tenía hasta el Supr de una unidad. Solo
// cambia algo en las apagadas: el Supr de una unidad no toca las pesadas, que son las otras que lo consultan.
func (v *Venta) ajustaLinea(ofertaID, lineaID int64) bool {
	return slices.ContainsFunc(v.puestos(), func(a ItemVenta) bool {
		return a.Tipo == ItemAjuste && a.CantidadMilesimas > 0 && a.OfertaID != nil && *a.OfertaID == ofertaID &&
			a.ItemAjustadoID != nil && *a.ItemAjustadoID == lineaID
	})
}

// loQueConservan devuelve lo más que cada oferta puede descontar en una línea: sin límite, salvo las cruzadas terminadas,
// que no agrandan lo que ya tenían puesto (ver soloConservados).
func (v *Venta) loQueConservan(grupo []OfertaTicket) func(ofertaID, lineaID int64) dinero.Centavos {
	terminadas := map[int64]map[int64]dinero.Centavos{}
	for _, o := range grupo {
		if o.Tipo == OfertaCruzada && !o.Vigente && !o.Apagada {
			terminadas[o.ID] = map[int64]dinero.Centavos{}
		}
	}
	for _, a := range v.Items {
		if a.Tipo != ItemAjuste || a.CantidadMilesimas <= 0 || a.OfertaID == nil || a.ItemAjustadoID == nil {
			continue
		}
		if puesto, ok := terminadas[*a.OfertaID]; ok {
			puesto[*a.ItemAjustadoID] = max(puesto[*a.ItemAjustadoID], -a.ImporteCentavos)
		}
	}
	return func(ofertaID, lineaID int64) dinero.Centavos {
		if puesto, ok := terminadas[ofertaID]; ok {
			return puesto[lineaID]
		}
		return sinTope
	}
}

// gruposEnDisputa junta las ofertas que se pisan (directa o indirectamente). Una oferta sola entra igual si
// ya había descontado una línea libre (la otra terminó con el ticket abierto); la cruzada sola no lo necesita.
func (v *Venta) gruposEnDisputa(ofertas []OfertaTicket) [][]OfertaTicket {
	resto := slices.Clone(ofertas)
	slices.SortFunc(resto, func(a, b OfertaTicket) int {
		if masReciente(a, b) {
			return -1
		}
		return 1
	})
	var grupos [][]OfertaTicket
	for len(resto) > 0 {
		grupo := []OfertaTicket{resto[0]}
		resto = resto[1:]
		for i := 0; i < len(grupo); i++ {
			resto = slices.DeleteFunc(resto, func(o OfertaTicket) bool {
				if !comparten(grupo[i], o) {
					return false
				}
				grupo = append(grupo, o)
				return true
			})
		}
		if len(grupo) > 1 || (grupo[0].Tipo != OfertaCruzada && v.enLineaLibre(grupo[0])) {
			grupos = append(grupos, grupo)
		}
	}
	return grupos
}

// lineasEnDisputa son las líneas que se reparten y su neto sin los ajustes de las ofertas de delGrupo.
func (v *Venta) lineasEnDisputa(delGrupo map[int64]bool, cuenta func(ItemVenta) bool) ([]ItemVenta, []dinero.Centavos, error) {
	var lineas []ItemVenta
	var netos []dinero.Centavos
	for _, l := range v.Items {
		if !l.activaDeProducto() || l.UnidadesPorPack > 1 || (l.OfertaID != nil && !delGrupo[*l.OfertaID]) || !cuenta(l) {
			continue
		}
		neto := l.ImporteCentavos
		for _, a := range v.Items {
			if a.Tipo == ItemAjuste && a.CantidadMilesimas > 0 && !a.esDeMonto() && a.ItemAjustadoID != nil && *a.ItemAjustadoID == l.ID &&
				(a.OfertaID == nil || !delGrupo[*a.OfertaID]) {
				var err error
				if neto, err = sumarCentavos(neto, a.ImporteCentavos); err != nil {
					return nil, nil, err
				}
			}
		}
		lineas, netos = append(lineas, l), append(netos, neto)
	}
	return lineas, netos, nil
}

func libres(lineas []ItemVenta) []dinero.Milesimas {
	libre := make([]dinero.Milesimas, len(lineas))
	for i, l := range lineas {
		libre[i] = l.CantidadMilesimas
	}
	return libre
}

// tanteo es un intento de reparto: lo que queda libre de cada línea y lo que descuenta cada oferta.
type tanteo struct {
	lineas []ItemVenta
	libre  []dinero.Milesimas
	neto   []dinero.Centavos // importe de la línea con los ajustes ajenos al grupo y lo ya descontado
	partes map[int64][]ajusteDeLinea
	total  dinero.Centavos
	puesta func(ofertaID, lineaID int64) bool // la oferta ya descuenta esa línea
	// conserva es lo más que una oferta puede descontar en la línea: una cruzada terminada, solo lo que ya tenía puesto.
	conserva func(ofertaID, lineaID int64) dinero.Centavos
	// topes: las apagadas de precio y cruzadas se recortan a lo que ya descontaban en cada línea (RN-25).
	topes map[int64]map[int64]dinero.Centavos
	// puestoCat es lo que cada categoría ya descontaba en cada línea.
	puestoCat map[int64]map[int64]dinero.Centavos
}

// efectivo es lo que de verdad puede descontar la oferta de la línea si pide parte: la línea nunca queda en $0.
func (t *tanteo) efectivo(ofertaID int64, linea int, parte dinero.Centavos) dinero.Centavos {
	parte = min(parte, t.neto[linea]-1)
	if puesto, ok := t.topes[ofertaID]; ok {
		parte = min(parte, puesto[t.lineas[linea].ID])
	}
	if parte <= 0 || parte > t.conserva(ofertaID, t.lineas[linea].ID) {
		return 0
	}
	return parte
}

// puede es usable más lo de la apagada (y la escalera terminada): por cantidad, combo y precio toma solo sus líneas o las que ya ajustaba. La
// cruzada necesita los disparadores, que no ajusta: a ella la frena el tope.
func (t *tanteo) puede(o OfertaTicket, l ItemVenta) bool {
	conserva := o.Apagada && o.Tipo != OfertaCruzada || o.Tipo == OfertaEscalera && !o.Vigente
	if conserva && (l.OfertaID == nil || *l.OfertaID != o.ID) && !t.puesta(o.ID, l.ID) {
		return false
	}
	return usable(o, l)
}

// usable dice si la oferta puede tomar unidades de la línea: la de precio y la cruzada solo de líneas libres
// (una línea con la oferta de precio puesta ya la tiene en el precio).
func usable(o OfertaTicket, l ItemVenta) bool {
	if o.Tipo == OfertaEscalera && l.Tipo != ItemProducto {
		return false
	}
	if l.OfertaID == nil {
		return true
	}
	return *l.OfertaID == o.ID && (o.Tipo == OfertaCantidad || o.Tipo == OfertaCombo || o.Tipo == OfertaEscalera)
}

func (t *tanteo) disponibles(o OfertaTicket, productoID int64) (total dinero.Milesimas, minimo dinero.Centavos) {
	for i, l := range t.lineas {
		if !o.sirve(productoID, *l.ProductoID) || t.libre[i] <= 0 || !t.puede(o, l) {
			continue
		}
		if total == 0 || l.PrecioUnitarioCentavos < minimo {
			minimo = l.PrecioUnitarioCentavos
		}
		total += t.libre[i]
	}
	return total, minimo
}

// alcanza dice si el ticket tiene lo que pide la oferta, con todo libre. Si no, no descuenta en ningún orden.
// De una cruzada cuenta solo el primer complemento, el único que descuenta (ver cruzada).
func (t *tanteo) alcanza(o OfertaTicket) bool {
	hay := func(it ItemOfertaTicket) bool {
		pide := it.CantidadMilesimas
		switch {
		case o.Tipo == OfertaPrecio || it.Rol == RolComplemento:
			pide = 1
		case o.Tipo == OfertaCantidad:
			pide = dinero.Milesimas(o.CantidadMinima * 1000)
		case o.Tipo == OfertaEscalera:
			pide = dinero.Milesimas(o.primerEscalon() * 1000)
		}
		total, _ := t.disponibles(o, it.ProductoID)
		return total >= pide
	}
	if o.Tipo == OfertaPrecio {
		return slices.ContainsFunc(o.Items, hay)
	}
	primero := slices.IndexFunc(o.Items, func(it ItemOfertaTicket) bool { return it.Rol == RolComplemento })
	for i, it := range o.delJuego() {
		if (it.Rol != RolComplemento || i == primero) && !hay(it) {
			return false
		}
	}
	return true
}

type tomado struct {
	linea    int
	cantidad dinero.Milesimas
	importe  dinero.Centavos
}

// tomar consume hasta cantidad del producto: lo que dice reparto por línea o, si es nil, en el orden del ticket.
func (t *tanteo) tomar(o OfertaTicket, productoID int64, cantidad dinero.Milesimas, reparto []dinero.Milesimas) ([]tomado, error) {
	var out []tomado
	for i, l := range t.lineas {
		if cantidad <= 0 {
			break
		}
		if !o.sirve(productoID, *l.ProductoID) || t.libre[i] <= 0 || !t.puede(o, l) {
			continue
		}
		q := min(t.libre[i], cantidad)
		if reparto != nil {
			q = min(q, reparto[i])
		}
		if q <= 0 {
			continue
		}
		imp := l.ImporteCentavos
		if q != l.CantidadMilesimas {
			var err error
			if imp, err = dinero.ImporteLinea(l.PrecioUnitarioCentavos, q); err != nil {
				return nil, err
			}
		}
		t.libre[i] -= q
		cantidad -= q
		out = append(out, tomado{i, q, imp})
	}
	return out, nil
}

// descontar anota la parte de la oferta sobre la línea; la línea nunca queda en $0.
func (t *tanteo) descontar(ofertaID int64, linea int, parte dinero.Centavos) {
	if parte = t.efectivo(ofertaID, linea, parte); parte <= 0 {
		return
	}
	t.neto[linea] -= parte
	t.total += parte
	if t.partes != nil {
		t.partes[ofertaID] = append(t.partes[ofertaID], ajusteDeLinea{t.lineas[linea].ID, -parte})
	}
}

// aplicar pone la oferta sobre lo que queda libre; por cantidad, combo y cruzada, tope juegos como mucho. En una de grupo,
// reparto dice de qué líneas salen las unidades (nil: en el orden del ticket).
func (t *tanteo) aplicar(o OfertaTicket, tope int64, reparto []dinero.Milesimas) error {
	switch o.Tipo {
	case OfertaPrecio:
		return t.precio(o)
	case OfertaCantidad, OfertaCombo:
		return t.juegos(o, tope, reparto)
	case OfertaCruzada:
		return t.cruzada(o, tope)
	case OfertaEscalera:
		return t.escalera(o, tope, reparto)
	}
	return nil
}

// admitePrecio dice si la oferta de precio puede descontar la línea. Por peso (RN-06, RN-18): una línea por importe vale
// lo que dice, y una oferta terminada conserva lo que ya había puesto pero no toma pesadas nuevas.
func (t *tanteo) admitePrecio(o OfertaTicket, l ItemVenta) bool {
	return l.Tipo == ItemProducto || (l.Tipo == ItemPesable && !l.PorImporte && (o.Vigente || t.puesta(o.ID, l.ID)))
}

func (t *tanteo) precio(o OfertaTicket) error {
	for _, it := range o.Items {
		for i, l := range t.lineas {
			if *l.ProductoID != it.ProductoID || t.libre[i] <= 0 || !t.puede(o, l) || !t.admitePrecio(o, l) {
				continue
			}
			q := t.libre[i]
			normal := l.ImporteCentavos
			var err error
			if q != l.CantidadMilesimas {
				if normal, err = dinero.ImporteLinea(l.PrecioUnitarioCentavos, q); err != nil {
					return err
				}
			}
			promo, err := dinero.ImporteLinea(o.PrecioCentavos, q)
			if err != nil {
				return err
			}
			if promo >= normal {
				continue
			}
			t.libre[i] = 0
			t.descontar(o.ID, i, normal-promo)
		}
	}
	return nil
}

// porJuego es cuánto pide un juego de ese renglón.
func (o OfertaTicket) porJuego(it ItemOfertaTicket) dinero.Milesimas {
	if o.Tipo == OfertaEscalera { // en la búsqueda, un juego de la escalera es una unidad
		return 1000
	}
	if o.Tipo == OfertaCantidad {
		return dinero.Milesimas(o.CantidadMinima * 1000)
	}
	return it.CantidadMilesimas
}

// juegosPosibles es cuántos juegos de la oferta por cantidad o combo entran en lo que queda libre y cuánto baja cada uno;
// cero si no alcanza o no conviene.
func (t *tanteo) juegosPosibles(o OfertaTicket) (juegos int64, baja dinero.Centavos, err error) {
	juegos = -1
	var normalConjunto dinero.Centavos
	for _, it := range o.delJuego() {
		cantidad := o.porJuego(it)
		disponible, precio := t.disponibles(o, it.ProductoID)
		if cantidad <= 0 || disponible < cantidad {
			return 0, 0, nil
		}
		if j := int64(disponible / cantidad); juegos < 0 || j < juegos {
			juegos = j
		}
		imp, err := dinero.ImporteLinea(precio, cantidad)
		if err != nil {
			return 0, 0, err
		}
		normalConjunto += imp
	}
	if juegos <= 0 || normalConjunto <= o.PrecioCentavos {
		return 0, 0, nil
	}
	return juegos, normalConjunto - o.PrecioCentavos, nil
}

// juegos aplica la oferta por cantidad o combo, con tope juegos como mucho.
func (t *tanteo) juegos(o OfertaTicket, tope int64, reparto []dinero.Milesimas) error {
	juegos, baja, err := t.juegosPosibles(o)
	if err != nil {
		return err
	}
	if juegos = min(juegos, tope); juegos <= 0 {
		return nil
	}
	total, err := multiplicarEnteros(juegos, int64(baja))
	if err != nil {
		return err
	}
	var usados []tomado
	for _, it := range o.delJuego() {
		x, err := t.tomar(o, it.ProductoID, o.porJuego(it)*dinero.Milesimas(juegos), reparto)
		if err != nil {
			return err
		}
		usados = append(usados, x...)
	}
	slices.SortFunc(usados, func(a, b tomado) int { return a.linea - b.linea })
	pesos := make([]dinero.Centavos, len(usados))
	for i, u := range usados {
		pesos[i] = u.importe
	}
	partes, err := dinero.Prorratear(dinero.Centavos(total), pesos)
	if err != nil {
		return err
	}
	for i, u := range usados {
		t.descontar(o.ID, u.linea, partes[i])
	}
	return nil
}

// vecesPosibles es cuántas veces alcanzan los disparadores de la cruzada y cuál es el complemento que baja.
func (t *tanteo) vecesPosibles(o OfertaTicket) (comp *ItemOfertaTicket, veces int64) {
	veces = -1
	for i := range o.Items {
		it := &o.Items[i]
		if it.Rol == RolComplemento {
			if comp == nil {
				comp = it
			}
			continue
		}
		if it.CantidadMilesimas <= 0 {
			continue
		}
		disponible, _ := t.disponibles(o, it.ProductoID)
		if j := int64(disponible / it.CantidadMilesimas); veces < 0 || j < veces {
			veces = j
		}
	}
	if comp == nil || comp.CantidadMilesimas <= 0 || veces <= 0 {
		return nil, 0
	}
	return comp, veces
}

// cruzada aplica la venta cruzada, con tope veces como mucho.
func (t *tanteo) cruzada(o OfertaTicket, tope int64) error {
	comp, veces := t.vecesPosibles(o)
	if veces = min(veces, tope); veces <= 0 {
		return nil
	}
	pedido, err := multiplicarEnteros(veces, int64(comp.CantidadMilesimas))
	if err != nil {
		return err
	}
	usados, err := t.tomar(o, comp.ProductoID, dinero.Milesimas(pedido), nil)
	if err != nil || len(usados) == 0 {
		return err
	}
	var cantAcum dinero.Milesimas
	var impAcum, descAnterior dinero.Centavos
	for _, u := range usados {
		cantAcum += u.cantidad
		impAcum += u.importe
		var acumulado int64
		if o.DescuentoPB > 0 {
			acumulado, err = dinero.MultiplicarDividirHaciaCero(int64(impAcum), int64(o.DescuentoPB), 10_000)
		} else {
			acumulado, err = dinero.MultiplicarDividirHaciaCero(int64(o.DescuentoCentavos), int64(cantAcum), int64(comp.CantidadMilesimas))
		}
		if err != nil {
			return err
		}
		t.descontar(o.ID, u.linea, dinero.Centavos(acumulado)-descAnterior)
		descAnterior = dinero.Centavos(acumulado)
	}
	// Los disparadores de los juegos usados ya no cuentan para otra oferta.
	usadas := int64((cantAcum + comp.CantidadMilesimas - 1) / comp.CantidadMilesimas)
	for _, it := range o.Items {
		if it.Rol == RolComplemento || it.CantidadMilesimas <= 0 {
			continue
		}
		if _, err := t.tomar(o, it.ProductoID, it.CantidadMilesimas*dinero.Milesimas(usadas), nil); err != nil {
			return err
		}
	}
	return nil
}

// permutaciones llama a f con cada orden de 0..n-1, empezando por el dado.
func permutaciones(n int, f func([]int) error) error {
	orden := make([]int, 0, n)
	usado := make([]bool, n)
	var paso func() error
	paso = func() error {
		if len(orden) == n {
			return f(orden)
		}
		for i := range n {
			if usado[i] {
				continue
			}
			usado[i] = true
			orden = append(orden, i)
			if err := paso(); err != nil {
				return err
			}
			orden = orden[:len(orden)-1]
			usado[i] = false
		}
		return nil
	}
	return paso()
}

// repartirDisputa prueba las ofertas del grupo en todos los órdenes (cada una toma los juegos que puede de
// lo que quedó libre) y se queda con el que más descuenta; en un empate, el que empieza por la más reciente. Después
// prueba con menos juegos (ver ofertas_menos_juegos.go).
// Pasadas las maxEnDisputa, las que sobran van al final de cada orden y además cada una se prueba primera.
// cats son las categorías que alcanzan a este grupo: van sobre lo que dejan libre las demás (ver ofertas_categoria.go).
func (v *Venta) repartirDisputa(grupo, cats []OfertaTicket) (map[int64][]ajusteDeLinea, error) {
	delGrupo := map[int64]bool{}
	for _, o := range slices.Concat(grupo, cats) {
		delGrupo[o.ID] = true
	}
	// Con categorías, el grupo solo toca sus productos: las demás líneas se reparten aparte.
	propia := func(l ItemVenta) bool {
		return len(cats) == 0 || slices.ContainsFunc(grupo, func(o OfertaTicket) bool {
			return nombra(o, *l.ProductoID) || l.OfertaID != nil && *l.OfertaID == o.ID
		})
	}
	mejor, err := v.mejorReparto(grupo, cats, delGrupo, propia)
	if err != nil {
		return nil, err
	}
	out := make(map[int64][]ajusteDeLinea, len(grupo)+len(cats))
	for _, o := range cats {
		out[o.ID] = mejor.partes[o.ID]
	}
	for _, o := range grupo {
		out[o.ID] = mejor.partes[o.ID]
		if o.Tipo == OfertaCruzada && !o.Vigente && !o.Apagada {
			out[o.ID] = v.soloConservados(o.ID, out[o.ID])
		}
	}
	return out, nil
}

// mejorReparto es la búsqueda de repartirDisputa sobre las líneas que cuentan, sin los ajustes de las ofertas de delGrupo.
// Con categorías compara además con el reparto sin ellas (sobre todas las líneas), poniéndolas sobre lo que quede libre:
// la búsqueda tiene un tope (maxPruebas) y las categorías la agrandan, así el ticket nunca sale más caro por tenerlas (RN-18).
func (v *Venta) mejorReparto(grupo, cats []OfertaTicket, delGrupo map[int64]bool, cuenta func(ItemVenta) bool) (*tanteo, error) {
	lineas, netos, err := v.lineasEnDisputa(delGrupo, func(ItemVenta) bool { return true })
	if err != nil {
		return nil, err
	}
	// Las que no cuentan quedan sin nada libre: ninguna oferta del grupo las nombra y las categorías no las tocan.
	var propias []ItemVenta
	fuera := make([]bool, len(lineas))
	for i, l := range lineas {
		if cuenta(l) {
			propias = append(propias, l)
		} else {
			fuera[i] = true
		}
	}
	conserva := v.loQueConservan(grupo)
	topes := map[int64]map[int64]dinero.Centavos{}
	for _, o := range grupo {
		if o.Apagada && (o.Tipo == OfertaPrecio || o.Tipo == OfertaCruzada) || o.Tipo == OfertaEscalera && (!o.Vigente || o.Apagada) {
			topes[o.ID] = v.puestoPorLinea(o.ID)
		}
	}
	puestoCat := v.puestoDeCategorias(cats)
	nuevo := func() *tanteo {
		libre := libres(lineas)
		for i := range libre {
			if fuera[i] {
				libre[i] = 0
			}
		}
		return &tanteo{lineas: lineas, neto: slices.Clone(netos), partes: map[int64][]ajusteDeLinea{}, puesta: v.ajustaLinea,
			conserva: conserva, topes: topes, puestoCat: puestoCat, libre: libre}
	}
	// Una cruzada vencida solo compite si ya estaba puesta, y no agrega nada.
	entero := nuevo()
	candidatas := slices.DeleteFunc(slices.Clone(grupo), func(o OfertaTicket) bool {
		return !entero.alcanza(o) || o.Tipo == OfertaCruzada && !o.Vigente && !slices.ContainsFunc(v.loPuesto(o), func(a ItemVenta) bool {
			return a.Tipo == ItemAjuste && a.CantidadMilesimas > 0 && a.OfertaID != nil && *a.OfertaID == o.ID
		})
	})
	slices.SortFunc(candidatas, func(a, b OfertaTicket) int {
		if masReciente(a, b) {
			return -1
		}
		return 1
	})
	comparadas := min(len(candidatas), maxEnDisputa)
	var sobran []int
	for i := comparadas; i < len(candidatas); i++ {
		sobran = append(sobran, i)
	}
	var precios []OfertaTicket
	if len(cats) > 0 {
		for _, o := range candidatas {
			if o.Tipo == OfertaPrecio {
				precios = append(precios, o)
			}
		}
	}
	var mejor *tanteo // permutaciones prueba al menos un orden
	// El mejor orden sin las categorías sale de la misma pasada: es lo descontado antes de ponerlas.
	var ordenSin []int
	var totalSin dinero.Centavos
	probar := func(orden []int) error {
		// Con categorías se prueban dos: las de precio en su turno, o al final, línea por línea contra las categorías.
		for _, alFinal := range []bool{false, true} {
			if alFinal && len(precios) == 0 {
				break
			}
			t := nuevo()
			for _, i := range orden {
				if alFinal && candidatas[i].Tipo == OfertaPrecio {
					continue
				}
				if err := t.aplicar(candidatas[i], sinTope, nil); err != nil {
					return err
				}
			}
			if len(cats) > 0 {
				if !alFinal && (ordenSin == nil || t.total > totalSin) {
					ordenSin, totalSin = slices.Clone(orden), t.total
				}
				var quedan []OfertaTicket
				if alFinal {
					quedan = precios
				}
				if err := t.resto(quedan, cats); err != nil {
					return err
				}
			}
			if mejor == nil || t.total > mejor.total {
				mejor = t
			}
		}
		return nil
	}
	err = permutaciones(comparadas, func(orden []int) error { return probar(slices.Concat(orden, sobran)) })
	if err != nil {
		return nil, err
	}
	for _, primera := range sobran {
		orden := []int{primera}
		for i := range candidatas {
			if i != primera {
				orden = append(orden, i)
			}
		}
		if err := probar(orden); err != nil {
			return nil, err
		}
	}
	// Y con menos juegos de los que entran: a veces conviene dejarle unidades a otra oferta. Solo gana si baja más.
	mejor, err = mejorConMenosJuegos(candidatas, cats, nuevo, mejor, preciosMezclados(propias))
	if err != nil || len(cats) == 0 {
		return mejor, err
	}
	sin := nuevo()
	for _, i := range ordenSin {
		if err := sin.aplicar(candidatas[i], sinTope, nil); err != nil {
			return nil, err
		}
	}
	if sin, err = mejorConMenosJuegos(candidatas, nil, nuevo, sin, preciosMezclados(lineas)); err != nil {
		return nil, err
	}
	if err := sin.resto(nil, cats); err != nil {
		return nil, err
	}
	if sin.total > mejor.total {
		mejor = sin
	}
	return mejor, nil
}
