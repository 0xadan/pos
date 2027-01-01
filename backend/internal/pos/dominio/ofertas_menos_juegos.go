package dominio

import (
	"encoding/binary"
	"errors"
	"math"
	"slices"

	"pos/backend/internal/shared/dinero"
)

// Tomar menos juegos de los que entran (RN-18, ADR 0098): con «3 por $2.000» y «2 por $1.380», 7 unidades salen mejor con
// un juego de 3 y dos de 2 que con dos de 3 y una suelta.

const (
	sinTope = math.MaxInt64
	// maxPruebas acota los repartos que se prueban por ticket (RNF-01). Solo lo alcanzan tickets con muchas unidades de
	// muchos productos encadenados: ahí queda lo mejor que se encontró, que nunca baja menos que con todos los órdenes.
	maxPruebas = 6_000
)

var errMuchasPruebas = errors.New("pos: se alcanzó el tope de repartos")

// busqueda recorre las ofertas en un orden y prueba cada cantidad de juegos. Lo que falta decidir depende solo de lo que
// quedó libre, así que cada situación se calcula una vez.
type busqueda struct {
	conJuegos []OfertaTicket // por cantidad, combos y cruzadas
	precios   []OfertaTicket // van al final, sobre lo que quedó suelto: de la más barata a la más cara
	cats      []OfertaTicket // van al final, junto con las de precio
	hechas    map[string]eleccion
	quedan    int
}

// eleccion es cuántos juegos conviene tomar, de qué líneas (nil: en el orden del ticket) y lo que bajan, sumado a lo que
// baja todo lo que sigue.
type eleccion struct {
	juegos  int64
	reparto []dinero.Milesimas
	baja    dinero.Centavos
}

func (t *tanteo) copia() *tanteo {
	return &tanteo{lineas: t.lineas, libre: slices.Clone(t.libre), neto: slices.Clone(t.neto), total: t.total, puesta: t.puesta,
		conserva: t.conserva, topes: t.topes, puestoCat: t.puestoCat}
}

// lineasDistintas agrupa las líneas que puede tomar una oferta de grupo según lo que importa para las ofertas que siguen: de
// dos productos que siguen igual (mismo precio y las mismas ofertas) da lo mismo cuál se use.
func (t *tanteo) lineasDistintas(o OfertaTicket, siguen []OfertaTicket) [][]int {
	type clase struct {
		producto int64 // 0 si da igual cuál de los productos sea
		precio   dinero.Centavos
		puesta   int64
		ofertas  string
	}
	var orden []clase
	lineas := map[clase][]int{}
	for i, l := range t.lineas {
		if t.libre[i] <= 0 || !nombra(o, *l.ProductoID) || !t.puede(o, l) {
			continue
		}
		c := clase{precio: l.PrecioUnitarioCentavos}
		if l.OfertaID != nil {
			c.puesta = *l.OfertaID
		}
		var ids []byte
		for _, s := range siguen {
			if !nombra(s, *l.ProductoID) || s.Apagada && !t.puede(s, l) {
				continue
			}
			ids = binary.AppendVarint(ids, s.ID)
			if s.Tipo == OfertaCategoria {
				// Dan lo mismo los productos a los que les descuenta igual; si solo conserva lo puesto, cada uno es distinto.
				if it, _ := s.itemDe(*l.ProductoID); !s.tomaNuevas(it) || l.PrecioUnitarioCentavos < it.PrecioNormalCentavos {
					c.producto = *l.ProductoID
				}
			} else if s.Tipo != OfertaPrecio && !(s.Mezcla && s.seMezcla()) {
				c.producto = *l.ProductoID
			}
		}
		c.ofertas = string(ids)
		if _, ok := lineas[c]; !ok {
			orden = append(orden, c)
		}
		lineas[c] = append(lineas[c], i)
	}
	out := make([][]int, len(orden))
	for i, c := range orden {
		out[i] = lineas[c]
	}
	return out
}

// repartos llama a f con cada forma de juntar n juegos de la oferta; f devuelve false para cortar. Solo hay más de una en
// una oferta de grupo.
func (t *tanteo) repartos(o OfertaTicket, n int64, siguen []OfertaTicket, f func([]dinero.Milesimas) (bool, error)) error {
	var clases [][]int
	// En una escalera importa de qué línea sale cada unidad aunque sea de un solo producto: pueden estar a otro precio.
	if n > 0 && (o.Mezcla && o.Tipo == OfertaCantidad || o.Tipo == OfertaEscalera) {
		clases = t.lineasDistintas(o, siguen)
	}
	if len(clases) < 2 {
		_, err := f(nil)
		return err
	}
	reparto := make([]dinero.Milesimas, len(t.lineas))
	var paso func(clase int, falta dinero.Milesimas) (bool, error)
	paso = func(clase int, falta dinero.Milesimas) (bool, error) {
		if clase == len(clases) {
			if falta > 0 {
				return true, nil
			}
			return f(slices.Clone(reparto))
		}
		var hay dinero.Milesimas
		for _, i := range clases[clase] {
			hay += t.libre[i]
		}
		for q := min(hay, falta); q >= 0; q -= 1000 {
			resta := q
			for _, i := range clases[clase] {
				reparto[i] = min(resta, t.libre[i])
				resta -= reparto[i]
			}
			if sigue, err := paso(clase+1, falta-q); err != nil || !sigue {
				return false, err
			}
			if clase == len(clases)-1 {
				break // la última pone todo lo que falta
			}
		}
		return true, nil
	}
	_, err := paso(0, o.porJuego(o.Items[0])*dinero.Milesimas(n))
	return err
}

// posibles es cuántos juegos de la oferta entran en lo que queda libre.
func (t *tanteo) posibles(o OfertaTicket) (int64, error) {
	if o.Tipo == OfertaEscalera {
		return t.unidadesEscalera(o), nil
	}
	if o.Tipo != OfertaCruzada {
		n, _, err := t.juegosPosibles(o)
		return n, err
	}
	comp, veces := t.vecesPosibles(o)
	if veces <= 0 {
		return 0, nil
	}
	hay, _ := t.disponibles(o, comp.ProductoID)
	return min(veces, int64((hay+comp.CantidadMilesimas-1)/comp.CantidadMilesimas)), nil
}

func (t *tanteo) clave(paso int) string {
	b := binary.AppendVarint(make([]byte, 0, 8+4*len(t.libre)), int64(paso))
	for _, l := range t.libre {
		b = binary.AppendVarint(b, int64(l))
	}
	return string(b)
}

// decidir devuelve lo más que se puede bajar desde t con las ofertas que faltan.
func (b *busqueda) decidir(t *tanteo, paso int) (dinero.Centavos, error) {
	if paso == len(b.conJuegos) {
		fin := t.copia()
		err := fin.resto(b.precios, b.cats)
		return fin.total - t.total, err
	}
	clave := t.clave(paso)
	if e, ok := b.hechas[clave]; ok {
		return e.baja, nil
	}
	o := b.conJuegos[paso]
	posibles, err := t.posibles(o)
	if err != nil {
		return 0, err
	}
	mejor := eleccion{baja: -1}
	siguen := slices.Concat(b.conJuegos[paso+1:], b.precios, b.cats)
	for n := posibles; n >= 0; n-- {
		if o.Tipo == OfertaEscalera && n > 0 && n < o.primerEscalon() {
			continue // no llega a ningún escalón
		}
		if b.quedan <= 0 && mejor.baja >= 0 {
			break
		}
		if err := t.repartos(o, n, siguen, func(reparto []dinero.Milesimas) (bool, error) {
			b.quedan--
			con := t.copia()
			if err := con.aplicar(o, n, reparto); err != nil {
				return false, err
			}
			sigue, err := b.decidir(con, paso+1)
			if err != nil {
				return false, err
			}
			if baja := con.total - t.total + sigue; baja > mejor.baja {
				mejor = eleccion{juegos: n, reparto: reparto, baja: baja}
			}
			return b.quedan > 0, nil
		}); err != nil {
			return 0, err
		}
	}
	b.hechas[clave] = mejor
	return mejor.baja, nil
}

// armar rehace, ya con el reparto por línea, lo que eligió decidir.
func (b *busqueda) armar(t *tanteo) error {
	for paso, o := range b.conJuegos {
		e := b.hechas[t.clave(paso)]
		if err := t.aplicar(o, e.juegos, e.reparto); err != nil {
			return err
		}
	}
	return t.resto(b.precios, b.cats)
}

// preciosMezclados dice si un mismo producto está en líneas que no son iguales entre sí (otro precio u otra oferta puesta):
// recién ahí importa qué oferta toma primero.
func preciosMezclados(lineas []ItemVenta) bool {
	for i, a := range lineas {
		for _, b := range lineas[:i] {
			if *a.ProductoID == *b.ProductoID && (a.PrecioUnitarioCentavos != b.PrecioUnitarioCentavos ||
				(a.OfertaID == nil) != (b.OfertaID == nil) || (a.OfertaID != nil && *a.OfertaID != *b.OfertaID)) {
				return true
			}
		}
	}
	return false
}

// mejorConMenosJuegos devuelve el reparto que más baja contando también los que no toman todos los juegos; actual si
// ninguno le gana. mezclados es preciosMezclados de las líneas que se reparten.
func mejorConMenosJuegos(ofertas, cats []OfertaTicket, nuevo func() *tanteo, actual *tanteo, mezclados bool) (*tanteo, error) {
	b := busqueda{quedan: maxPruebas, cats: cats}
	for _, o := range ofertas { // vienen de la más reciente a la más vieja
		if o.Tipo == OfertaPrecio {
			b.precios = append(b.precios, o)
		} else {
			b.conJuegos = append(b.conJuegos, o)
		}
	}
	if len(b.conJuegos) == 0 || len(ofertas)+len(cats) < 2 {
		return actual, nil
	}
	slices.SortStableFunc(b.precios, func(x, y OfertaTicket) int { return int(x.PrecioCentavos - y.PrecioCentavos) })
	base := b.conJuegos
	mejor := actual
	probar := func(orden []int) error {
		if b.quedan <= 0 {
			return errMuchasPruebas
		}
		b.hechas = map[string]eleccion{}
		b.conJuegos = make([]OfertaTicket, 0, len(base))
		for _, i := range orden {
			b.conJuegos = append(b.conJuegos, base[i])
		}
		inicio := nuevo()
		inicio.partes = nil
		if _, err := b.decidir(inicio, 0); err != nil {
			return err
		}
		t := nuevo()
		if err := b.armar(t); err != nil {
			return err
		}
		if t.total > mejor.total {
			mejor = t
		}
		return nil
	}
	enOrden := make([]int, len(base))
	for i := range enOrden {
		enOrden[i] = i
	}
	var err error
	if mezclados {
		err = permutaciones(len(base), probar)
	} else {
		err = probar(enOrden)
	}
	if err != nil && !errors.Is(err, errMuchasPruebas) {
		return nil, err
	}
	return mejor, nil
}
