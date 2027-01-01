package servicio

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
)

// Combos sugeridos y resultado de ofertas (RF-85 a y b, RN-25): todo se deriva al leer, sin red ni IA.

// Redactor pide a la IA el título de un combo (T-NUE-34); un error deja el título armado por el sistema.
type Redactor interface {
	RedactarTituloCombo(ctx context.Context, nombres []string) (string, error)
}

// ConRedactor configura quién redacta el título de las sugerencias aceptadas.
func (s *Servicio) ConRedactor(r Redactor) *Servicio {
	s.redactor = r
	return s
}

// ImportesVentas son los importes de lo vendido; las marcas dicen si algo es estimado.
type ImportesVentas struct {
	MontoCentavos, CostoCentavos, GananciaCentavos, ComisionCentavos, NetaCentavos dinero.Centavos
	GananciaEstimada, ComisionEstimada                                             bool
	TuvoPagosDigitales                                                             bool // para el tipo de comisión: ninguna, estimada o real
}

// ConjuntoVentas es lo vendido de la oferta más sus disparadores, con el piso de RN-25 aplicado.
type ConjuntoVentas struct {
	ImportesVentas
	MargenRequeridoCentavos dinero.Centavos
	CumplePiso              bool
}

// AvisoComision avisa de una cuenta de cobro sin comisión cargada (se tomó como cero).
type AvisoComision struct {
	CuentaCobroID int64
	Mensaje       string
}

// ResultadoVentas es lo que dan las ventas de una oferta (RF-85 b).
type ResultadoVentas struct {
	VentasAsociadas int
	Oferta          ImportesVentas
	Conjunto        ConjuntoVentas
	Avisos          []AvisoComision
}

// Ventas es el puerto de lectura de ventas que usa el análisis; lo implementa un adaptador sobre pos.
type Ventas interface {
	// ProductosPorTicket da los productos distintos de cada venta confirmada de [desde, hasta).
	ProductosPorTicket(ctx context.Context, desde, hasta time.Time) ([]dominio.TicketProductos, error)
	// ResultadoVentas da ventas y margen de una oferta (por oferta_id, sin rango de fechas).
	ResultadoVentas(ctx context.Context, ofertaID int64, disparadores []int64, margenMinimoPB dinero.PuntosBasicos) (ResultadoVentas, error)
}

// VentasPorTicket es la parte opcional del puerto Ventas que necesita «Cómo le fue» de una escalera.
type VentasPorTicket interface {
	// UnidadesPorTicket da las unidades que llevó con la oferta cada venta confirmada que la tiene.
	UnidadesPorTicket(ctx context.Context, ofertaID int64) ([]int64, error)
}

// ConVentas configura el puerto Ventas y los umbrales de los combos sugeridos.
func (s *Servicio) ConVentas(v Ventas, cfg dominio.ConfigCombos) *Servicio {
	s.ventas, s.combos = v, cfg
	return s
}

func (s *Servicio) configCombos() dominio.ConfigCombos {
	if s.combos == (dominio.ConfigCombos{}) {
		return dominio.ConfigCombosPorDefecto()
	}
	return s.combos
}

// ProductoCombo es un producto de una sugerencia con los tickets en que aparece.
type ProductoCombo struct {
	ProductoID int64
	Nombre     string
	Tickets    int
}

// Sugerencia es un combo que se compra junto, con el descuento seguro (RN-25).
type Sugerencia struct {
	Titulo                        string
	Frase                         string // «A + B: llevá los dos y ahorrá»
	Disparadores                  []ProductoCombo
	Complemento                   ProductoCombo
	TicketsGrupo                  int
	TicketsDisparadores           int
	FrecuenciaPB                  int64
	PrecioNormalCentavos          dinero.Centavos
	CostoTotalCentavos            dinero.Centavos
	CostoEstimado                 bool
	DescuentoMaximoSeguroCentavos dinero.Centavos
	DescuentoPropuestoCentavos    dinero.Centavos
	Aviso                         string
	Aceptable                     bool
	OfertaExistenteID             *int64
	SolapaConOfertaID             *int64
}

// Sugerencias es la lista de combos sugeridos con el período mirado.
type Sugerencias struct {
	Dias           int
	Desde, Hasta   string
	TicketsPeriodo int
	MinimoTickets  int
	MargenMinimoPB dinero.PuntosBasicos
	Sugerencias    []Sugerencia
}

// PedidoSugerencia identifica la sugerencia que se acepta; el servidor recalcula todo.
type PedidoSugerencia struct {
	Disparadores  []int64
	ComplementoID int64
	// Tipo: CRUZADA (por defecto) o COMBO. Dias: el período con que se vio la sugerencia (0 = configuración).
	Tipo dominio.TipoOferta
	Dias int
}

const avisoCostoEstimado = "El costo es estimado: cargá el costo real antes de activarla."

var errSinVentas = errors.New("ofertas: combos sugeridos sin el puerto Ventas")

// zonaLocal es America/Argentina/Buenos_Aires.
var zonaLocal = reloj.ZonaAR()

// rangoAnalisis va del inicio del día local de hace dias−1 al inicio de mañana.
func rangoAnalisis(ahora time.Time, dias int) (desde, hasta time.Time, dia time.Time) {
	l := ahora.In(zonaLocal)
	dia = time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, zonaLocal)
	hasta = time.Date(l.Year(), l.Month(), l.Day()+1, 0, 0, 0, 0, zonaLocal).UTC()
	desde = time.Date(l.Year(), l.Month(), l.Day()-(dias-1), 0, 0, 0, 0, zonaLocal).UTC()
	return desde, hasta, dia
}

// analisis es el resultado de mirar las ventas: los grupos frecuentes y sus datos de catálogo.
type analisis struct {
	tickets int
	grupos  []dominio.GrupoCombo
	datos   map[int64]dominio.ItemOferta
}

func (s *Servicio) analizar(ctx context.Context, ahora time.Time, dias int) (analisis, error) {
	if s.ventas == nil {
		return analisis{}, errSinVentas
	}
	desde, hasta, _ := rangoAnalisis(ahora, dias)
	tickets, err := s.ventas.ProductosPorTicket(ctx, desde, hasta)
	if err != nil {
		return analisis{}, err
	}
	return analisis{tickets: len(tickets), grupos: dominio.ContarCombos(tickets, s.configCombos().MinimoTickets), datos: map[int64]dominio.ItemOferta{}}, nil
}

func idsGrupo(g dominio.GrupoCombo) []int64 {
	return append(slices.Clone(g.Disparadores), g.Complemento)
}

// cargar trae del catálogo los productos del grupo que todavía no están en el mapa.
func (s *Servicio) cargar(ctx context.Context, q db.Ejecutor, a analisis, g dominio.GrupoCombo) error {
	var faltan []int64
	for _, id := range idsGrupo(g) {
		if _, ok := a.datos[id]; !ok {
			faltan = append(faltan, id)
		}
	}
	if len(faltan) == 0 {
		return nil
	}
	datos, err := s.cat.ProductosParaOferta(ctx, q, faltan)
	if err != nil {
		return err
	}
	for _, id := range faltan {
		// Un producto ausente o dado de baja queda marcado para descartarlo.
		a.datos[id] = datos[id]
	}
	return nil
}

func (s *Servicio) ofertaDelGrupo(a analisis, g dominio.GrupoCombo, desde, hasta time.Time) (dominio.Oferta, bool) {
	o := dominio.Oferta{Tipo: dominio.TipoCruzada, MargenMinimoPB: s.margenPB, VigenciaDesde: desde, VigenciaHasta: hasta}
	for _, id := range idsGrupo(g) {
		d := a.datos[id]
		// Segunda barrera: ausente, baja o no NORMAL se descarta; sin costo real ni margen estimado, tampoco.
		if d.ProductoID == 0 || d.TipoProducto != dominio.TipoProductoNormal {
			return o, false
		}
		if (d.CostoReal && d.CostoCentavos <= 0) || (!d.CostoReal && d.MargenEstimadoPB <= 0) {
			return o, false
		}
		d.CantidadMilesimas, d.Rol = 1000, dominio.RolDisparador
		if id == g.Complemento {
			d.Rol = dominio.RolComplemento
		}
		o.Items = append(o.Items, d)
	}
	return o, true
}

// propuesto es la mitad del tope seguro (un cuarto con costo estimado), sin dejar al complemento con menos de la mitad de su precio.
func propuesto(o dominio.Oferta, ev dominio.Evaluacion) (dinero.Centavos, error) {
	if ev.DescuentoMaximoSeguroCentavos <= 0 {
		return 0, nil
	}
	divisor := int64(2)
	if ev.CostoEstimado {
		divisor = 4
	}
	p, err := dinero.MultiplicarDividirHaciaCero(int64(ev.DescuentoMaximoSeguroCentavos), 1, divisor)
	if err != nil {
		return 0, err
	}
	for _, it := range o.Items {
		if it.Rol == dominio.RolComplemento {
			m, err := dinero.MultiplicarDividirHaciaCero(int64(it.PrecioNormalCentavos), 1, 2)
			if err != nil {
				return 0, err
			}
			p = min(p, m)
		}
	}
	return dinero.Centavos(p), nil
}

// Sugerencias lista los combos que se compran juntos en el período configurado (RF-85 a).
func (s *Servicio) Sugerencias(ctx context.Context) (Sugerencias, error) {
	return s.SugerenciasDe(ctx, 0)
}

// SugerenciasDe es Sugerencias mirando los últimos pedido días (0 = los de la configuración).
func (s *Servicio) SugerenciasDe(ctx context.Context, pedido int) (Sugerencias, error) {
	cfg := s.configCombos()
	dias, err := cfg.Ventana(pedido)
	if err != nil {
		return Sugerencias{}, err
	}
	ahora := s.ahora()
	a, err := s.analizar(ctx, ahora, dias)
	if err != nil {
		return Sugerencias{}, err
	}
	desde, _, dia := rangoAnalisis(ahora, dias)
	salida := Sugerencias{Dias: dias, Desde: desde.In(zonaLocal).Format(time.DateOnly), Hasta: dia.Format(time.DateOnly),
		TicketsPeriodo: a.tickets, MinimoTickets: cfg.MinimoTickets, MargenMinimoPB: s.margenPB, Sugerencias: []Sugerencia{}}
	vig := ahora.AddDate(0, 0, cfg.VigenciaDias)
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		for _, g := range a.grupos {
			if len(salida.Sugerencias) >= cfg.MaximoSugerencias {
				break
			}
			if err := s.cargar(ctx, q, a, g); err != nil {
				return err
			}
			o, ok := s.ofertaDelGrupo(a, g, ahora, vig)
			if !ok {
				continue
			}
			sug, err := s.sugerencia(ctx, q, a, g, o)
			if err != nil {
				return err
			}
			salida.Sugerencias = append(salida.Sugerencias, sug)
		}
		return nil
	})
	return salida, err
}

func (s *Servicio) sugerencia(ctx context.Context, q db.Ejecutor, a analisis, g dominio.GrupoCombo, o dominio.Oferta) (Sugerencia, error) {
	ev, err := dominio.Evaluar(o)
	if err != nil {
		return Sugerencia{}, err
	}
	prop, err := propuesto(o, ev)
	if err != nil {
		return Sugerencia{}, err
	}
	sug := Sugerencia{TicketsGrupo: g.TicketsGrupo, TicketsDisparadores: g.TicketsDisparadores, FrecuenciaPB: g.FrecuenciaPB,
		PrecioNormalCentavos: ev.PrecioNormalCentavos, CostoTotalCentavos: ev.CostoTotalCentavos, CostoEstimado: ev.CostoEstimado,
		DescuentoMaximoSeguroCentavos: ev.DescuentoMaximoSeguroCentavos, DescuentoPropuestoCentavos: prop}
	if ev.CostoEstimado {
		sug.Aviso = avisoCostoEstimado
	}
	nombres := make([]string, 0, len(g.Disparadores))
	for _, id := range g.Disparadores {
		sug.Disparadores = append(sug.Disparadores, ProductoCombo{ProductoID: id, Nombre: a.datos[id].Nombre, Tickets: g.TicketsPorProducto[id]})
		nombres = append(nombres, a.datos[id].Nombre)
	}
	sug.Complemento = ProductoCombo{ProductoID: g.Complemento, Nombre: a.datos[g.Complemento].Nombre, Tickets: g.TicketsPorProducto[g.Complemento]}
	sug.Frase = fraseCombo(append(nombres, sug.Complemento.Nombre))
	sug.Titulo = sug.Frase
	dup, hay, err := s.repo.Duplicada(ctx, q, g.Disparadores, g.Complemento)
	if err != nil {
		return Sugerencia{}, err
	}
	if hay {
		id := dup.OfertaID
		sug.OfertaExistenteID = &id
	}
	cs, err := s.repo.Solapadas(ctx, q, idsGrupo(g), o.VigenciaDesde, o.VigenciaHasta, 0, true)
	if err != nil {
		return Sugerencia{}, err
	}
	if len(cs) > 0 {
		id := cs[0].OfertaID
		sug.SolapaConOfertaID = &id
	}
	sug.Aceptable = prop >= 1 && !hay && len(cs) == 0
	return sug, nil
}

// fraseCombo es «A + B: llevá los dos y ahorrá».
func fraseCombo(nombres []string) string {
	cuantos := "dos"
	if len(nombres) == 3 {
		cuantos = "tres"
	}
	return strings.Join(nombres, " + ") + ": llevá los " + cuantos + " y ahorrá"
}

// redactar devuelve el título de la IA, o el de siempre si está apagada o no contesta.
func (s *Servicio) redactar(ctx context.Context, nombres []string, defecto string) (string, bool) {
	if s.redactor == nil {
		return defecto, false
	}
	t, err := s.redactor.RedactarTituloCombo(ctx, nombres)
	if err != nil || t == "" {
		return defecto, false
	}
	return t, true
}

func errSugerenciaInvalida() error {
	return dominio.DatosInvalidos("Elegí una sugerencia de la lista.")
}

// AceptarSugerencia crea la venta cruzada en BORRADOR (origen SUGERIDA) de una sugerencia (RF-85 a).
// El servidor recalcula todo antes de abrir la transacción de escritura; el cliente no manda números.
func (s *Servicio) AceptarSugerencia(ctx context.Context, p PedidoSugerencia) (Oferta, error) {
	if len(p.Disparadores) < 1 || len(p.Disparadores) > 2 || p.ComplementoID <= 0 {
		return Oferta{}, errSugerenciaInvalida()
	}
	vistos := map[int64]bool{p.ComplementoID: true}
	for _, id := range p.Disparadores {
		if id <= 0 || vistos[id] {
			return Oferta{}, errSugerenciaInvalida()
		}
		vistos[id] = true
	}
	tipo := p.Tipo
	switch tipo {
	case "":
		tipo = dominio.TipoCruzada
	case dominio.TipoCruzada, dominio.TipoCombo:
	default:
		return Oferta{}, dominio.DatosInvalidos("Elegí si la idea es un combo o una venta cruzada.")
	}
	dias, err := s.configCombos().Ventana(p.Dias)
	if err != nil {
		return Oferta{}, err
	}
	ahora := s.ahora()
	a, err := s.analizar(ctx, ahora, dias)
	if err != nil {
		return Oferta{}, err
	}
	pedido := slices.Clone(p.Disparadores)
	slices.Sort(pedido)
	vencida := dominio.NuevoError(dominio.CodigoSugerenciaVencida, "Esa sugerencia ya no sale de las ventas. Actualizá los combos sugeridos.")
	var grupo dominio.GrupoCombo
	var hallado bool
	for _, g := range a.grupos {
		if g.Complemento != p.ComplementoID || len(g.Disparadores) != len(pedido) {
			continue
		}
		if ids := slices.Sorted(slices.Values(g.Disparadores)); slices.Equal(ids, pedido) {
			grupo, hallado = g, true
			break
		}
	}
	if !hallado {
		return Oferta{}, vencida
	}
	var o dominio.Oferta
	var ev dominio.Evaluacion
	var prop dinero.Centavos
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if err := s.cargar(ctx, q, a, grupo); err != nil {
			return err
		}
		var ok bool
		if o, ok = s.ofertaDelGrupo(a, grupo, ahora, ahora.AddDate(0, 0, s.configCombos().VigenciaDias)); !ok {
			return vencida
		}
		var err error
		if ev, err = dominio.Evaluar(o); err != nil {
			return err
		}
		prop, err = propuesto(o, ev)
		return err
	})
	if err != nil {
		return Oferta{}, err
	}
	if prop < 1 {
		return Oferta{}, dominio.NuevoError(dominio.CodigoSinMargen, "Ese combo no deja margen para hacer descuento.")
	}
	nombres := make([]string, 0, len(grupo.Disparadores))
	items := make([]ItemPedido, 0, len(o.Items))
	for _, id := range grupo.Disparadores {
		nombres = append(nombres, a.datos[id].Nombre)
		items = append(items, ItemPedido{ProductoID: id, CantidadMilesimas: 1000, Rol: dominio.RolDisparador})
	}
	items = append(items, ItemPedido{ProductoID: grupo.Complemento, CantidadMilesimas: 1000, Rol: dominio.RolComplemento})
	complemento := a.datos[grupo.Complemento].Nombre
	todos := append(slices.Clone(nombres), complemento)
	// Sin IA, el título es el mismo texto que muestra la idea: es el que sale en el cartel y en WhatsApp.
	titulo, _ := s.redactar(ctx, todos, fraseCombo(todos))
	pedidoOferta := PedidoOferta{Titulo: titulo, Tipo: tipo,
		DescuentoCentavos: prop, VigenciaDesde: o.VigenciaDesde, VigenciaHasta: o.VigenciaHasta, Items: items, Estado: EstadoBorrador}
	if tipo == dominio.TipoCombo {
		// El combo es un precio por el conjunto: el normal menos el descuento propuesto.
		// Al múltiplo, como el combo armado desde los productos (RF-40).
		var multiplo dinero.Centavos
		if s.multiplo != nil {
			multiplo = s.multiplo()
		}
		precio, err := precioBorrador(ev.PrecioNormalCentavos, prop, ev.DescuentoMaximoSeguroCentavos, multiplo)
		if err != nil {
			return Oferta{}, err
		}
		if precio >= ev.PrecioNormalCentavos {
			return Oferta{}, dominio.NuevoError(dominio.CodigoSinMargen, "Ese combo no deja margen para hacer descuento.")
		}
		pedidoOferta.DescuentoCentavos, pedidoOferta.PrecioCentavos = 0, precio
		for i := range pedidoOferta.Items {
			pedidoOferta.Items[i].Rol = dominio.RolItem
		}
	}
	return s.crear(ctx, pedidoOferta, "SUGERIDA", func(tx db.Ejecutor, nueva dominio.Oferta) error {
		dup, hay, err := s.repo.Duplicada(ctx, tx, grupo.Disparadores, grupo.Complemento)
		if err != nil {
			return err
		}
		if hay {
			return dominio.NuevoError(dominio.CodigoSugerenciaYaHecha, fmt.Sprintf(`Ya hay una oferta con esos productos: "%s". Revisala en Ofertas.`, dup.Titulo))
		}
		cs, err := s.repo.Solapadas(ctx, tx, idsDe(nueva), nueva.VigenciaDesde, nueva.VigenciaHasta, 0, true)
		if err != nil || len(cs) == 0 {
			return err
		}
		for _, it := range nueva.Items {
			for _, c := range cs {
				if c.ProductoID == it.ProductoID {
					return dominio.NuevoError(dominio.CodigoOfertaSolapada, fmt.Sprintf(`"%s" ya está en la oferta "%s". Revisala en Ofertas.`, it.Nombre, c.Titulo))
				}
			}
		}
		return nil
	}, nil)
}

// ResultadoOferta es el resultado de una oferta: avisos, ventas y margen (RF-85 b).
type ResultadoOferta struct {
	OfertaID        int64
	Titulo          string
	Tipo            dominio.TipoOferta
	Estado          Estado
	VigenciaDesde   time.Time
	VigenciaHasta   time.Time
	Final           bool
	AvisosMostrados int
	AvisosAceptados int
	VentasAsociadas int
	MargenMinimoPB  dinero.PuntosBasicos
	Oferta          ImportesVentas
	Conjunto        ConjuntoVentas
	Avisos          []AvisoComision
	// «Vendidas en N días» y «Antes de la oferta» (T-NUE-32); Dias son los que rigió; 0 = ninguno o sin el puerto de ventas.
	Vendidas    dinero.Milesimas
	Dias        int
	AntesPorDia dinero.Milesimas
	// SinOferta es lo que se habría ganado en esos días al ritmo anterior y a precio normal (T-NUE-82); nil si
	// no venía vendiendo.
	SinOferta *dinero.Centavos
	// TicketsPorEscalon es solo de una escalera (RF-93).
	TicketsPorEscalon []dominio.TicketsEscalon
	// Solo en una oferta por categoría: los gramos vendidos y los que se vendían antes en los mismos días; nil si no.
	VendidasGramos *dinero.Milesimas
	AntesGramos    *dinero.Milesimas
	// Monto es solo de una oferta por monto.
	Monto *ResultadoMonto
}

// Resultado devuelve los avisos de la oferta (SQLite) y sus ventas y margen (puerto Ventas). Un borrador no tiene.
func (s *Servicio) Resultado(ctx context.Context, id int64) (ResultadoOferta, error) {
	if s.ventas == nil {
		return ResultadoOferta{}, errSinVentas
	}
	var g Guardada
	var mostrados, aceptados int
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var ok bool
		var err error
		if g, ok, err = s.repo.Leer(ctx, q, id); err != nil {
			return err
		} else if !ok {
			return errNoExiste()
		}
		if g.Estado == EstadoBorrador {
			return dominio.NuevoError(dominio.CodigoOfertaSinResultado, "Esa oferta todavía es un borrador: no tiene resultado.")
		}
		mostrados, aceptados, err = s.repo.ContarAvisos(ctx, q, id)
		return err
	})
	if err != nil {
		return ResultadoOferta{}, err
	}
	var disparadores []int64
	if g.Tipo == dominio.TipoCruzada {
		for _, it := range g.Items {
			if it.Rol == dominio.RolDisparador {
				disparadores = append(disparadores, it.ProductoID)
			}
		}
	}
	v, err := s.ventas.ResultadoVentas(ctx, id, disparadores, g.MargenMinimoPB)
	if err != nil {
		return ResultadoOferta{}, err
	}
	res := ResultadoOferta{OfertaID: id, Titulo: g.Titulo, Tipo: g.Tipo, Estado: g.Estado, VigenciaDesde: g.VigenciaDesde, VigenciaHasta: g.VigenciaHasta,
		Final:           g.Estado == EstadoFinalizada || g.VigenciaHasta.Before(s.ahora()),
		AvisosMostrados: mostrados, AvisosAceptados: aceptados, VentasAsociadas: v.VentasAsociadas, MargenMinimoPB: g.MargenMinimoPB,
		Oferta: v.Oferta, Conjunto: v.Conjunto, Avisos: v.Avisos}
	if d, ok := s.ventas.(VentasPorTicket); ok && g.Tipo == dominio.TipoEscalera {
		unidades, err := d.UnidadesPorTicket(ctx, id)
		if err != nil {
			return ResultadoOferta{}, err
		}
		res.TicketsPorEscalon = dominio.TicketsPorEscalon(g.Escalones, unidades)
	}
	if d, ok := s.ventas.(VentasPorMonto); ok && g.Tipo == dominio.TipoMonto {
		if err := s.resultadoMonto(ctx, d, g, &res); err != nil {
			return ResultadoOferta{}, err
		}
	} else if d, ok := s.ventas.(VentasPorUnidad); ok && g.Tipo == dominio.TipoCategoria {
		if err := s.resultadoCategoria(ctx, d, g, &res); err != nil {
			return ResultadoOferta{}, err
		}
	} else if d, ok := s.ventas.(VentasDetalle); ok {
		vendido, err := d.VendidoPorOferta(ctx)
		if err != nil {
			return ResultadoOferta{}, err
		}
		res.Vendidas = vendido[id]
		res.Dias = diasQueRigio(g, s.ahora())
		r, err := s.ritmoDe(ctx, g.Oferta, dominio.Evaluacion{})
		if err != nil {
			return ResultadoOferta{}, err
		}
		if r != nil {
			res.AntesPorDia = r.VendiaPorDia
			if res.SinOferta, err = s.gananciaSinOferta(ctx, g, r.VendiaPorDia, res.Dias); err != nil {
				return ResultadoOferta{}, err
			}
		}
	}
	return res, nil
}

// diasQueRigio cuenta los días locales en que la oferta rigió, el de hoy incluido: hasta el fin de la vigencia o
// hasta que se terminó, si fue antes (nada cambia UpdatedAt de una FINALIZADA), y solo sus días de la semana.
func diasQueRigio(g Guardada, ahora time.Time) int {
	hasta := ahora
	if g.VigenciaHasta.Before(hasta) {
		hasta = g.VigenciaHasta
	}
	if g.Estado == EstadoFinalizada && g.UpdatedAt.Before(hasta) {
		hasta = g.UpdatedAt
	}
	if !hasta.After(g.VigenciaDesde) {
		return 0
	}
	d := g.VigenciaDesde.In(zonaLocal)
	n := 0
	for dia := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, zonaLocal); !dia.After(hasta); dia = dia.AddDate(0, 0, 1) {
		if g.RigeEn(dia, zonaLocal) {
			n++
		}
	}
	return n
}
