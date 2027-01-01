package servicio

import (
	"cmp"
	"context"
	"slices"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// La oferta por monto (RF-14, RN-18, RN-31, CP-136): lo que la caja pregunta al cargar un producto, el ejemplo con el
// último ticket real y «Cómo le fue».

// RenglonVendido es un renglón de producto de un ticket confirmado, con sus descuentos menos el de monto.
type RenglonVendido struct {
	ProductoID        int64 // 0 = genérico o importe libre
	Descripcion       string
	Pesable           bool
	Generico          bool
	PorImporte        bool // importe tecleado o etiqueta con importe
	CantidadMilesimas dinero.Milesimas
	UnidadesPorPack   int64
	PrecioCentavos    dinero.Centavos // por unidad o por kg
	ImporteCentavos   dinero.Centavos
	CostoCentavos     dinero.Centavos // de todo el renglón
	SinCosto          bool            // sin costo real ese día
	ConOferta         bool
	ConDescuento      bool // a mano en el renglón
}

// TicketVendido es un ticket confirmado visto desde la oferta por monto.
type TicketVendido struct {
	Renglones []RenglonVendido
}

// ResumenMonto son los tickets de unos días: los que llegaron al monto, los que tuvieron el descuento de la oferta y
// cuánto se descontó, en positivo.
type ResumenMonto struct {
	Tickets, ConDescuento int
	Descontado            dinero.Centavos
}

// VentasPorMonto es la parte opcional del puerto Ventas que necesita la oferta por monto. La mercadería de un ticket se
// mide como en la caja: con las ofertas y los descuentos del renglón, sin recargos ni descuentos al total.
type VentasPorMonto interface {
	// UltimoTicketDe es el ticket confirmado más nuevo cuya mercadería llega al monto, si hay.
	UltimoTicketDe(ctx context.Context, minimo dinero.Centavos) (TicketVendido, bool, error)
	// ResumenMonto cuenta todos los confirmados de esos días locales.
	ResumenMonto(ctx context.Context, ofertaID int64, minimo dinero.Centavos, dias []time.Time) (ResumenMonto, error)
}

// ParticipaEnMonto son las ofertas por monto que rigen ahora en las que participa ese producto: tiene que haber entrado
// (su última fila de participante) y seguir cumpliendo con su precio, su costo y la comisión de hoy. La caja lo guarda
// como marca del renglón al cargarlo (RN-31). Mira solo ese producto, nunca el catálogo. q es la transacción del ticket.
func (s *Servicio) ParticipaEnMonto(ctx context.Context, q db.Ejecutor, productoID int64) ([]int64, error) {
	var out []int64
	err := s.enLectura(ctx, q, func(q db.Ejecutor) error {
		ahora := s.ahora()
		gs, err := s.repo.ActivasEn(ctx, q, ahora)
		if err != nil {
			return err
		}
		var (
			it       dominio.ItemOferta
			comision dominio.ComisionAlta
			leido    bool
		)
		for _, g := range gs {
			if g.Tipo != dominio.TipoMonto || g.Apagada != nil || !g.RigeEn(ahora, zonaLocal) {
				continue
			}
			entro, err := s.repo.ParticipaSegunLoGuardado(ctx, q, g.ID, productoID)
			if err != nil {
				return err
			}
			if !entro {
				continue
			}
			if !leido {
				items, err := s.cat.ProductosPorID(ctx, q, []int64{productoID})
				if err != nil {
					return err
				}
				var ok bool
				if it, ok = items[productoID]; !ok {
					return nil
				}
				if comision, err = s.comisionMasAlta(ctx, q); err != nil {
					return err
				}
				leido = true
			}
			if evaluar(it, g.Oferta, comision).Participa {
				out = append(out, g.ID)
			}
		}
		return nil
	})
	return out, err
}

// ordenarPorVentas deja los que quedan afuera de la de monto así: los que esperan «Sumarlo» (pedido del Dueño,
// 2027-01-01), los salidos y después los más vendidos en DiasRitmo días.
func (s *Servicio) ordenarPorVentas(ctx context.Context, tipo dominio.TipoOferta, p *Participantes) error {
	if tipo != dominio.TipoMonto || p == nil {
		return nil
	}
	dominio.SumarPrimero(p.Afuera)
	d, ok := s.ventas.(VentasPorUnidad)
	if !ok {
		return nil
	}
	ids := make([]int64, 0, len(p.Afuera))
	for _, a := range p.Afuera {
		ids = append(ids, a.ProductoID)
	}
	hasta := s.ahora().Add(time.Millisecond)
	vendido, err := d.VendidoDeProductos(ctx, ids, hasta.AddDate(0, 0, -DiasRitmo), hasta)
	if err != nil {
		return err
	}
	// Ya hay tres tramos: «Sumarlo», salidos y resto. Solo se ordena el último.
	resto := func(a dominio.Afuera) bool { return a.Situacion == dominio.SituacionNoCumple && a.SalioEn == nil }
	desde := slices.IndexFunc(p.Afuera, resto)
	if desde < 0 {
		return nil
	}
	fin := desde
	for fin < len(p.Afuera) && resto(p.Afuera[fin]) {
		fin++
	}
	slices.SortStableFunc(p.Afuera[desde:fin], func(a, b dominio.Afuera) int {
		return cmp.Compare(vendido[b.ProductoID], vendido[a.ProductoID])
	})
	return nil
}

// Motivos de un renglón del ejemplo, además de los del participante.
const (
	motivoYaTieneOferta    dominio.Motivo = "YA_TIENE_OFERTA"
	motivoYaTieneDescuento dominio.Motivo = "YA_TIENE_DESCUENTO"
	motivoNuevo            dominio.Motivo = "NUEVO"
)

// ejemplo arma «Ganás con este ticket de ejemplo»: el último ticket real que llega al monto, con su costo de ese día y
// los participantes de hoy; nil si ninguno llega.
func (s *Servicio) ejemplo(ctx context.Context, o dominio.Oferta, ofertaID int64) (*dominio.EjemploMonto, error) {
	v, ok := s.ventas.(VentasPorMonto)
	if !ok || o.Tipo != dominio.TipoMonto || o.MontoMinimoCentavos <= 0 {
		return nil, nil
	}
	ticket, hay, err := v.UltimoTicketDe(ctx, o.MontoMinimoCentavos)
	if err != nil || !hay {
		return nil, err
	}
	var hoy participantesHoy
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		hoy, err = s.participantesDeBorrador(ctx, q, o, ofertaID)
		return err
	}); err != nil {
		return nil, err
	}
	participa := make(map[int64]bool, len(hoy.participan))
	for _, it := range hoy.participan {
		participa[it.ProductoID] = true
	}
	afuera := make(map[int64]dominio.Afuera, len(hoy.Afuera))
	for _, a := range hoy.Afuera {
		afuera[a.ProductoID] = a
	}
	lineas := make([]dominio.LineaEjemplo, 0, len(ticket.Renglones))
	for _, r := range ticket.Renglones {
		l := dominio.LineaEjemplo{Descripcion: r.Descripcion, CantidadMilesimas: r.CantidadMilesimas, Pesable: r.Pesable,
			PrecioCentavos: r.PrecioCentavos, ImporteCentavos: r.ImporteCentavos, CostoCentavos: r.CostoCentavos}
		switch {
		case r.ConOferta:
			l.Motivo = motivoYaTieneOferta
		case r.ConDescuento:
			l.Motivo = motivoYaTieneDescuento
		case r.Generico:
			l.Motivo = dominio.MotivoPrecioLibre
		case r.SinCosto:
			l.Motivo = dominio.MotivoSinCosto
		case r.UnidadesPorPack > 1 || r.PorImporte:
			l.Motivo = dominio.MotivoNoAdmitido
		case participa[r.ProductoID]:
		default:
			a, esta := afuera[r.ProductoID]
			switch {
			case !esta:
				l.Motivo = dominio.MotivoDadoDeBaja
			case a.Situacion == dominio.SituacionNoCumple:
				l.Motivo = a.Motivo
			default:
				l.Motivo = motivoNuevo
			}
		}
		lineas = append(lineas, l)
	}
	e, err := dominio.ArmarEjemplo(lineas, o.DescuentoPB, hoy.Comision.PB)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// EjemploDeOferta es el ejemplo de una oferta guardada.
func (s *Servicio) EjemploDeOferta(ctx context.Context, o Oferta) (*dominio.EjemploMonto, error) {
	return s.ejemplo(ctx, o.Oferta, o.ID)
}

// EjemploDePedido es el ejemplo de lo que se está armando.
func (s *Servicio) EjemploDePedido(ctx context.Context, p PedidoOferta) (*dominio.EjemploMonto, error) {
	if p.Tipo != dominio.TipoMonto {
		return nil, nil
	}
	var o dominio.Oferta
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		o, err = s.armar(ctx, q, p, true)
		return err
	}); err != nil {
		return nil, err
	}
	return s.ejemplo(ctx, o, p.OfertaID)
}

// ResultadoMonto es «Cómo le fue»: los tickets del monto o más en los días que rigió y en los anteriores iguales.
type ResultadoMonto struct {
	Tickets, Dias          int
	AntesTickets, AntesDia int
	ConDescuento           int
	Descontado             dinero.Centavos
}

// diasLocales son hasta n días en que g rige, desde el de desde, avanzando de a paso y sin pasar de hasta hacia adelante.
func diasLocales(g Guardada, desde, hasta time.Time, paso, n int) []time.Time {
	var out []time.Time
	l := desde.In(zonaLocal)
	d := time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, zonaLocal)
	for i := 0; len(out) < n && i < 400; i++ {
		if paso > 0 && d.After(hasta) {
			break
		}
		if g.RigeEn(d, zonaLocal) {
			out = append(out, d)
		}
		d = d.AddDate(0, 0, paso)
	}
	return out
}

func (s *Servicio) resultadoMonto(ctx context.Context, v VentasPorMonto, g Guardada, res *ResultadoOferta) error {
	res.Dias = diasQueRigio(g, s.ahora())
	m := &ResultadoMonto{Dias: res.Dias, AntesDia: res.Dias}
	rigio, err := v.ResumenMonto(ctx, g.ID, g.MontoMinimoCentavos, diasLocales(g, g.VigenciaDesde, s.ahora(), 1, res.Dias))
	if err != nil {
		return err
	}
	vispera := g.VigenciaDesde.In(zonaLocal).AddDate(0, 0, -1)
	antes, err := v.ResumenMonto(ctx, g.ID, g.MontoMinimoCentavos, diasLocales(g, vispera, vispera, -1, res.Dias))
	if err != nil {
		return err
	}
	m.Tickets, m.ConDescuento, m.Descontado, m.AntesTickets = rigio.Tickets, rigio.ConDescuento, rigio.Descontado, antes.Tickets
	res.Monto = m
	return nil
}
