package servicio

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// Facturas de los cobros recibidos (RF-81, RN-23, ADR 0114): la automática no sale al llegar el cobro sino al Cierre Z, y
// solo si nada hace pensar que esa plata ya tiene o va a tener otra factura.

const (
	// maxCobrosVista es cuántos cobros lista cada grupo de la vista previa; las sumas cuentan todos.
	maxCobrosVista = 200
	// Esperas cuando no se puede preguntarle a Mercado Pago si el cobro tiene una devolución.
	esperaSinDevolucion = time.Minute
	margenBuscarCobro   = time.Second
)

// ConProyeccionTope conecta el cálculo del tope del Monotributo (RN-02) para la vista previa del cierre.
func (s *Servicio) ConProyeccionTope(f func(ctx context.Context, extra map[string]dinero.Centavos) ([]dominio.AvisoTope, error)) *Servicio {
	s.proyectarTope = f
	return s
}

// duda es por qué facturar un cobro solo puede duplicar (o sobrar) una factura.
type duda struct {
	motivo   dominio.MotivoARevisar
	anotados []dominio.CandidatoPagoAnotado
	tickets  []dominio.TicketEsperando
	venta    *int64 // monto_distinto_venta
	fiados   []dominio.FiadoPosible
}

// datosDudas es lo que dudasDe necesita y no depende del cobro: quien mira muchos cobros lo lee una sola vez.
type datosDudas struct {
	// fiados son los de FiadosFacturadosSinPagar.
	fiados []dominio.FiadoFacturado
	// restaurada es cuándo se recuperó una copia por última vez; hayRestaurada false si nunca.
	restaurada    time.Time
	hayRestaurada bool
}

// leerDatosDudas lee los fiados facturados sin pagar y la última recuperación (auditoría 2026-12-26, N-10: antes la
// recuperación se buscaba en toda la auditoría una vez por cobro).
func (s *Servicio) leerDatosDudas(ctx context.Context, q db.Ejecutor) (datosDudas, error) {
	var (
		d   datosDudas
		err error
	)
	if d.fiados, err = s.repo.FiadosFacturadosSinPagar(ctx, q); err != nil {
		return d, err
	}
	d.restaurada, d.hayRestaurada, err = s.repo.UltimaRestauracion(ctx, q)
	return d, err
}

// dudaDe es el motivo principal por el que facturar el cobro solo puede duplicar (o sobrar) una factura; cero si no hay.
func (s *Servicio) dudaDe(ctx context.Context, q db.Ejecutor, c dominio.CobroRecibido, datos datosDudas) (duda, error) {
	dudas, err := s.dudasDe(ctx, q, c, datos)
	if err != nil || len(dudas) == 0 {
		return duda{}, err
	}
	return dudas[0], nil
}

// dudasDe junta en un solo lugar los criterios del cierre, de la vista previa, del worker, de la lista y de «Facturar»,
// con el principal primero. Un cobro ya usado por un cobro integrado o una venta corta ahí. datos sale de
// leerDatosDudas.
func (s *Servicio) dudasDe(ctx context.Context, q db.Ejecutor, c dominio.CobroRecibido, datos datosDudas) ([]duda, error) {
	usado, err := s.repo.PagoExternoUsado(ctx, q, c.IDExterno)
	if err != nil || usado {
		return []duda{{motivo: dominio.MotivoVinculado}}, err
	}
	var out []duda
	if c.MontoDevuelto > 0 {
		out = append(out, duda{motivo: dominio.MotivoDevuelto})
	}
	if c.MotivoGuardado == dominio.MotivoNoFigura {
		out = append(out, duda{motivo: dominio.MotivoNoFigura})
	}
	sinSistema, err := s.repo.VentaSinSistemaPara(ctx, q, c.CuentaCobroID, c.Monto, c.FechaPago)
	if err != nil {
		return nil, err
	}
	if sinSistema {
		out = append(out, duda{motivo: dominio.MotivoVentaSinSistema})
	}
	anotados, err := s.pagosAnotadosDe(ctx, q, c)
	if err != nil {
		return nil, err
	}
	porAnotado := duda{motivo: dominio.MotivoPagoAnotado, anotados: anotados}
	exacto := slices.ContainsFunc(anotados, func(a dominio.CandidatoPagoAnotado) bool { return a.Monto == c.Monto })
	if exacto {
		out = append(out, porAnotado)
	}
	// Cualquier ticket sin cobrar con ese monto, haya llegado el cobro antes o después.
	tickets, err := s.repo.TicketsPorCobrar(ctx, q, c.Monto, s.ahora().Add(time.Millisecond))
	if err != nil {
		return nil, err
	}
	if len(tickets) > 0 {
		out = append(out, duda{motivo: dominio.MotivoTicketEnEspera, tickets: tickets})
	}
	abierto, err := s.repo.CobroAbiertoPara(ctx, q, c.CuentaCobroID, c.Monto, c.FechaPago, s.ventanaVinculo.Antes, dominio.TopeEsperaTransferenciaCC)
	if err != nil {
		return nil, err
	}
	if abierto {
		out = append(out, duda{motivo: dominio.MotivoCobroAbierto})
	}
	if f := dominio.FiadosQueCoinciden(c.Monto, datos.fiados); len(f) > 0 {
		out = append(out, duda{motivo: dominio.MotivoFiadoFacturado, fiados: f})
	}
	hay, venta, err := s.repo.VentaConOtroMonto(ctx, q, c.CuentaCobroID, c.Monto, c.FechaPago.Add(-margenOtraVenta), c.FechaPago.Add(margenOtraVenta))
	if err != nil {
		return nil, err
	}
	if hay {
		out = append(out, duda{motivo: dominio.MotivoMontoDistintoVenta, venta: venta})
	}
	// Un monto parecido anotado el mismo día, al final: «no es el de la venta N» explica más.
	if !exacto && len(anotados) > 0 {
		out = append(out, porAnotado)
	}
	if datos.hayRestaurada && c.FechaPago.Before(datos.restaurada) {
		out = append(out, duda{motivo: dominio.MotivoRestaurado})
	}
	return out, nil
}

// cobroEvaluado es un cobro Recibido y lo que le toca en el cierre.
type cobroEvaluado struct {
	cobro dominio.CobroRecibido
	duda  duda
	cuit  string
}

type planCierre struct {
	pedir, revisar, sinFacturar, yaPedidas []cobroEvaluado
}

// planDelCierre reparte los cobros recibidos sin factura, de cualquier día. No escribe nada. Con soloFacturables lee
// nada más que los de cuentas con la facturación prendida, desde que se prendió: es lo único que el Cierre Z toca
// (pedir y revisar); sinFacturar y yaPedidas quedan vacíos y solo los usa la vista previa (auditoría 2026-12-26, B-006).
func (s *Servicio) planDelCierre(ctx context.Context, q db.Ejecutor, soloFacturables bool) (planCierre, error) {
	var p planCierre
	activas, err := s.repo.ListarCuentas(ctx, q, false, "")
	if err != nil {
		return p, err
	}
	cuentas := map[int64]dominio.CuentaCobro{}
	var (
		prendidas []int64
		desde     time.Time
	)
	if soloFacturables {
		prendidas = []int64{}
	}
	for _, c := range activas {
		cuentas[c.ID] = c
		if cfg := configFacturacion(c); soloFacturables && cfg.Activo {
			if len(prendidas) == 0 || cfg.Desde.Before(desde) {
				desde = cfg.Desde
			}
			prendidas = append(prendidas, c.ID)
		}
	}
	cobros, err := s.repo.ListarRecibidosSinFactura(ctx, q, prendidas, desde)
	if err != nil {
		return p, err
	}
	pedidas, err := s.repo.FacturasPedidas(ctx, q)
	if err != nil {
		return p, err
	}
	datos, err := s.leerDatosDudas(ctx, q)
	if err != nil {
		return p, err
	}
	tope := s.topeCongelado(ctx, q)
	ahora := s.ahora()
	// Viejo primero: las facturas se piden en el orden en que entró la plata.
	for i := len(cobros) - 1; i >= 0; i-- {
		c := cobros[i]
		if c.PagoID != nil || c.Comprobante != nil {
			continue
		}
		cuenta := cuentas[c.CuentaCobroID]
		e := cobroEvaluado{cobro: c, cuit: cuenta.CUIT}
		if _, ok := pedidas[c.ID]; ok {
			p.yaPedidas = append(p.yaPedidas, e)
			continue
		}
		cfg := configFacturacion(cuenta)
		switch {
		case !cfg.Activo:
			e.duda.motivo = dominio.MotivoCuentaApagada
			p.sinFacturar = append(p.sinFacturar, e)
			continue
		case c.FechaPago.Before(cfg.Desde):
			e.duda.motivo = dominio.MotivoAntesDeActivar
			p.sinFacturar = append(p.sinFacturar, e)
			continue
		}
		if e.duda, err = s.dudaDe(ctx, q, c, datos); err != nil {
			return p, err
		}
		if e.duda.motivo == dominio.MotivoNinguno {
			if e.duda.motivo, err = s.noCumpleRN23(ctx, q, c, cuenta, cfg, tope, ahora); err != nil {
				return p, err
			}
		}
		if e.duda.motivo != dominio.MotivoNinguno {
			p.revisar = append(p.revisar, e)
		} else {
			p.pedir = append(p.pedir, e)
		}
	}
	return p, nil
}

// noCumpleRN23 son las reglas de siempre: tipo, tope de RN-09 (ilegible: falla cerrado), plazo y rubro.
func (s *Servicio) noCumpleRN23(ctx context.Context, q db.Ejecutor, c dominio.CobroRecibido, cuenta dominio.CuentaCobro,
	cfg dominio.ConfigFacturacionCuenta, tope *int64, ahora time.Time) (dominio.MotivoARevisar, error) {
	if tope == nil {
		return dominio.MotivoTope, nil
	}
	if ok, motivo := dominio.ElegibleRN23(c, cfg, dinero.Centavos(*tope), s.exigeTope, ahora); !ok {
		return motivo, nil
	}
	habilitado, err := s.repo.RubroHabilitado(ctx, q, cuenta.CUIT, cfg.RubroID)
	if err != nil || !habilitado {
		return dominio.MotivoRubroNoHabilitado, err
	}
	return dominio.MotivoNinguno, nil
}

func (s *Servicio) retener(ctx context.Context, tx db.Ejecutor, id int64, d duda) error {
	if err := s.repo.Retener(ctx, tx, id, d.motivo, s.ahora()); err != nil {
		return err
	}
	// Los tickets quedan anotados: el cierre los cancela y la lista los tiene que seguir mostrando.
	if len(d.tickets) > 0 {
		return s.repo.RetenerPorTicket(ctx, tx, id, d.tickets, s.ahora())
	}
	return nil
}

// PedirFacturasDelCierre corre dentro de la transacción del Cierre Z, antes de cancelar los tickets en espera: publica el
// pedido de factura de los cobros sin ninguna duda y deja a revisar los demás. No llama a ARCA ni a Mercado Pago.
// Con vistos (no nil) solo pide los de esos ids, los que se mostraron antes de confirmar: el resto queda para el próximo.
func (s *Servicio) PedirFacturasDelCierre(ctx context.Context, tx db.Ejecutor, vistos []int64) (dominio.FacturasDelCierre, error) {
	var out dominio.FacturasDelCierre
	if s.pubFacturacion == nil {
		return out, nil
	}
	plan, err := s.planDelCierre(ctx, tx, true)
	if err != nil {
		return out, err
	}
	for _, e := range plan.revisar {
		if err := s.retener(ctx, tx, e.cobro.ID, e.duda); err != nil {
			return out, err
		}
		out.Retenidas = append(out.Retenidas, e.cobro.ID)
	}
	for _, e := range plan.pedir {
		if vistos != nil && !slices.Contains(vistos, e.cobro.ID) {
			continue
		}
		if err := s.publicarFacturacionCobro(ctx, tx, e.cobro.ID, false); err != nil {
			return out, err
		}
		out.Pedidas = append(out.Pedidas, e.cobro.ID)
		out.Monto += e.cobro.MontoAFacturar()
	}
	return out, s.resolverSinOpciones(ctx, tx)
}

// VistaPreviaCierre dice qué pasaría con los cobros recibidos sin factura si se cerrara la caja ahora. Solo lee.
func (s *Servicio) VistaPreviaCierre(ctx context.Context) (dominio.VistaCierre, error) {
	var v dominio.VistaCierre
	extra := map[string]dinero.Centavos{}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		plan, err := s.planDelCierre(ctx, q, false)
		if err != nil {
			return err
		}
		sumar := func(g *dominio.GrupoCierre, e cobroEvaluado, motivoCuenta dominio.MotivoARevisar) {
			g.Sumar(dominio.CobroDelCierre{Cobro: e.cobro, Candidatos: e.duda.anotados}, motivoCuenta, maxCobrosVista)
		}
		for _, e := range plan.pedir {
			sumar(&v.SeFacturan, e, "")
			extra[e.cuit] += e.cobro.MontoAFacturar()
		}
		for _, e := range plan.yaPedidas {
			sumar(&v.YaPedidas, e, "")
			extra[e.cuit] += e.cobro.MontoAFacturar()
		}
		for _, e := range plan.sinFacturar {
			sumar(&v.SinFacturar, e, e.duda.motivo)
		}
		for _, e := range plan.revisar {
			e.cobro.MotivoARevisar, e.cobro.Tickets, e.cobro.VentaSugerida = e.duda.motivo, e.duda.tickets, e.duda.venta
			e.cobro.Fiados = e.duda.fiados
			if len(e.duda.anotados) > 0 {
				d, err := s.repo.DatosPagoAnotado(ctx, q, e.duda.anotados[0].PagoID)
				if err != nil {
					return err
				}
				e.cobro.PagoAnotado = &d
			}
			sumar(&v.ARevisar, e, "")
		}
		// Los que ya estaban a revisar, de cualquier día.
		viejos, err := s.repo.ListarARevisarSueltos(ctx, q)
		if err != nil {
			return err
		}
		activas, err := s.repo.ListarCuentas(ctx, q, false, "")
		if err != nil {
			return err
		}
		var sinFactura []dominio.CobroRecibido
		for _, c := range viejos {
			if c.PagoID == nil && c.Comprobante == nil {
				sinFactura = append(sinFactura, c)
			}
		}
		// El motivo se calcula solo para los que se van a listar: los viejos sin resolver se acumulan.
		s.completarMotivos(ctx, q, sinFactura[:min(len(sinFactura), maxCobrosVista)], activas)
		for _, c := range sinFactura {
			var anotados []dominio.CandidatoPagoAnotado
			if c.MotivoARevisar == dominio.MotivoPagoAnotado {
				if anotados, err = s.pagosAnotadosDe(ctx, q, c); err != nil {
					return err
				}
			}
			v.ARevisar.Sumar(dominio.CobroDelCierre{Cobro: c, Candidatos: anotados}, "", maxCobrosVista)
		}
		return nil
	})
	if err != nil || s.proyectarTope == nil || len(extra) == 0 {
		return v, err
	}
	v.Tope, err = s.proyectarTope(ctx, extra)
	return v, err
}

// FrenarSiDuplica es el último control del worker fiscal, dentro de la transacción que crearía la factura automática: si
// desde el cierre apareció una duda, el cobro queda a revisar.
func (s *Servicio) FrenarSiDuplica(ctx context.Context, tx db.Ejecutor, cobroID int64) (bool, error) {
	c, ok, err := s.repo.ObtenerCobroRecibido(ctx, tx, cobroID)
	if err != nil || !ok || c.Estado != dominio.CobroRecibidoRecibido || c.PagoID != nil {
		return false, err
	}
	datos, err := s.leerDatosDudas(ctx, tx)
	if err != nil {
		return false, err
	}
	d, err := s.dudaDe(ctx, tx, c, datos)
	if err != nil || d.motivo == dominio.MotivoNinguno {
		return false, err
	}
	if err := s.retener(ctx, tx, cobroID, d); err != nil {
		return false, err
	}
	return true, s.resolverSinOpciones(ctx, tx)
}

// ComprobarDevolucion le pregunta a Mercado Pago, antes de facturar solo un cobro, si sigue acreditado y sin devoluciones:
// el poller no vuelve a leer lo viejo. Corre fuera de toda transacción. Con una espera, hay que volver más tarde.
func (s *Servicio) ComprobarDevolucion(ctx context.Context, cobroID int64) (time.Duration, error) {
	espera, _, err := s.comprobarDevolucion(ctx, cobroID, false)
	return espera, err
}

// comprobarDevolucion es ComprobarDevolucion y además dice si Mercado Pago ya no muestra el cobro como acreditado
// (noFigura): un cobro que ya estaba «A revisar» no guarda ese motivo, y «Facturar» a mano lo tiene que avisar igual.
// Con otraVez pregunta aunque ya tenga una parte devuelta anotada: después pueden haber devuelto el resto.
func (s *Servicio) comprobarDevolucion(ctx context.Context, cobroID int64, otraVez bool) (espera time.Duration, noFigura bool, err error) {
	if s.pagosMP == nil {
		return esperaSinDevolucion, false, nil
	}
	var c dominio.CobroRecibido
	var hay bool
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		c, hay, err = s.repo.ObtenerCobroRecibido(ctx, q, cobroID)
		return err
	}); err != nil || !hay || c.MontoDevuelto >= c.Monto || (c.MontoDevuelto > 0 && !otraVez) {
		return 0, false, err
	}
	mu := s.limiteMP.LockCuenta(c.CuentaCobroID)
	mu.Lock()
	defer mu.Unlock()
	if hasta, ok := s.limiteMP.PuedeConsultar(c.CuentaCobroID, s.ahora()); !ok {
		return max(hasta.Sub(s.ahora()), time.Second), false, nil
	}
	if hasta, ok := s.limiteMP.PuedeComprobar(c.CuentaCobroID, s.ahora()); !ok {
		return max(hasta.Sub(s.ahora()), time.Second), false, nil
	}
	pago, err := s.buscarCobro(ctx, c)
	if err != nil {
		if ctx.Err() != nil {
			return 0, false, ctx.Err()
		}
		slog.WarnContext(ctx, "pagos: no se pudo comprobar un cobro antes de facturarlo", "cobro_recibido_id", cobroID, "error", err)
		if limite, ok := errors.AsType[*dominio.LimiteMP](err); ok {
			hasta, _ := s.limiteMP.Registrar429(c.CuentaCobroID, s.ahora(), limite.Espera)
			return max(hasta.Sub(s.ahora()), time.Second), false, nil
		}
		// Espera por cuenta: los demás cobros de ella no vuelven a colgarse ni traban el carril fiscal.
		return s.limiteMP.RegistrarSinRespuesta(c.CuentaCobroID, s.ahora()), false, nil
	}
	s.limiteMP.RegistrarExito(c.CuentaCobroID)
	s.limiteMP.RegistrarRespuesta(c.CuentaCobroID)
	if pago != nil && pago.Estado == "approved" && pago.Devuelto <= 0 && pago.Detalle == "accredited" {
		return 0, false, nil
	}
	devuelto := devueltoSegunMP(pago)
	return 0, devuelto == 0, s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if devuelto > 0 {
			return s.repo.AnotarDevolucion(ctx, tx, cobroID, devuelto, s.ahora())
		}
		// Que la búsqueda no lo traiga no prueba que se haya devuelto: queda a revisar sin anotar monto.
		if err := s.repo.Retener(ctx, tx, cobroID, dominio.MotivoNoFigura, s.ahora()); err != nil {
			return err
		}
		return s.resolverSinOpciones(ctx, tx)
	})
}

// devueltoSegunMP es lo devuelto de un pago como lo muestra Mercado Pago: lo que informa y, si quedó «refunded» o con
// contracargo («charged_back»), por lo menos todo el pago aunque no informe el monto. 0 = no dice que se devolvió.
func devueltoSegunMP(p *dominio.PagoMP) dinero.Centavos {
	if p == nil {
		return 0
	}
	if p.Estado == "refunded" || p.Estado == "charged_back" {
		return max(p.Devuelto, p.Monto)
	}
	return max(p.Devuelto, 0)
}

// buscarCobro trae de Mercado Pago el pago de ese cobro, en el estado que esté (un pago devuelto entero deja de estar
// aprobado); nil si no aparece.
func (s *Servicio) buscarCobro(ctx context.Context, c dominio.CobroRecibido) (*dominio.PagoMP, error) {
	id, err := strconv.ParseInt(c.OperacionID, 10, 64)
	if err != nil {
		return nil, err
	}
	var token registro.Secreto
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.cuentaConectada(ctx, q, c.CuentaCobroID); err != nil {
			return err
		}
		var err error
		token, err = s.repo.LeerTokenMP(ctx, q, c.CuentaCobroID)
		return err
	}); err != nil {
		return nil, err
	}
	pagos, err := s.pagosMP.BuscarPagos(ctx, token, dominio.FiltroPagos{
		Desde: c.FechaPago.Add(-margenBuscarCobro), Hasta: c.FechaPago.Add(margenBuscarCobro), Completa: true, CualquierEstado: true})
	s.anotarMP(ctx, c.CuentaCobroID, err)
	if err != nil {
		return nil, err
	}
	for i := range pagos {
		if pagos[i].ID == id {
			return &pagos[i], nil
		}
	}
	return nil, nil
}
