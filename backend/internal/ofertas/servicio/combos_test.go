// RF-85 a, RF-85 b, RN-17, RN-21, RN-25, RF-84 CP-58 CP-61 @PC-5 HU-11 T-PC5-12 (tanda 3): combos sugeridos y resultado de
// ofertas. SQLite temporal, reloj falso, catálogo y usuarios reales; el puerto Ventas es un falso en memoria. Sin red.
//
// API que dev-backend tiene que crear (nombres definidos por qa-pruebas a partir del plan; ajustar acá solo con aviso):
//
//	ofertas/servicio (servicio.go, combos.go):
//	  type Ventas interface {
//	    ProductosPorTicket(ctx, desde, hasta time.Time) ([]dominio.TicketProductos, error)   // [desde, hasta), productos distintos por ticket
//	    ResultadoVentas(ctx, ofertaID int64, disparadores []int64, margenMinimoPB dinero.PuntosBasicos) (ResultadoVentas, error)
//	  }
//	  type ImportesVentas struct { MontoCentavos, CostoCentavos, GananciaCentavos, ComisionCentavos, NetaCentavos dinero.Centavos
//	                               GananciaEstimada, ComisionEstimada bool }
//	  type ConjuntoVentas struct { ImportesVentas; MargenRequeridoCentavos dinero.Centavos; CumplePiso bool }
//	  type ResultadoVentas struct { VentasAsociadas int; Oferta ImportesVentas; Conjunto ConjuntoVentas }
//	  func (s *Servicio) ConVentas(v Ventas, cfg dominio.ConfigCombos) *Servicio   // disparadores = ítems DISPARADOR de una CRUZADA (nil si no)
//	  func (s *Servicio) Sugerencias(ctx) (Sugerencias, error)
//	  type Sugerencias struct { Dias int; Desde, Hasta string; TicketsPeriodo, MinimoTickets int; MargenMinimoPB dinero.PuntosBasicos; Sugerencias []Sugerencia }
//	  type ProductoCombo struct { ProductoID int64; Nombre string; Tickets int }
//	  type Sugerencia struct { Titulo string; Disparadores []ProductoCombo; Complemento ProductoCombo; TicketsGrupo, TicketsDisparadores int
//	    FrecuenciaPB int64; PrecioNormalCentavos, CostoTotalCentavos dinero.Centavos; CostoEstimado bool
//	    DescuentoMaximoSeguroCentavos, DescuentoPropuestoCentavos dinero.Centavos; Aviso string; Aceptable bool
//	    OfertaExistenteID, SolapaConOfertaID *int64 }
//	  type PedidoSugerencia struct { Disparadores []int64; ComplementoID int64 }
//	  func (s *Servicio) AceptarSugerencia(ctx, PedidoSugerencia) (Oferta, error)   // errores: datos_invalidos, sugerencia_vencida, sin_margen,
//	                                                                                // sugerencia_ya_aceptada, oferta_solapada
//	  type ResultadoOferta struct { OfertaID int64; Titulo string; Tipo dominio.TipoOferta; Estado Estado; VigenciaDesde, VigenciaHasta time.Time
//	    Final bool; AvisosMostrados, AvisosAceptados, VentasAsociadas int; MargenMinimoPB dinero.PuntosBasicos; Oferta ImportesVentas; Conjunto ConjuntoVentas }
//	  func (s *Servicio) Resultado(ctx, id int64) (ResultadoOferta, error)           // errores: no_existe, oferta_sin_resultado (BORRADOR)
//	  Repositorio suma: ContarAvisos, Duplicada, y Solapadas(…, incluirBorradores bool).
package servicio_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	ofcatalogo "pos/backend/internal/ofertas/adaptadores/catalogo"
	ofsqlite "pos/backend/internal/ofertas/adaptadores/sqlite"
	ofusuarios "pos/backend/internal/ofertas/adaptadores/usuarios"
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// ventasFalsas es el puerto Ventas en memoria.
type ventasFalsas struct {
	tickets    []dominio.TicketProductos
	err        error
	antes      func(donde string)
	desde      time.Time
	hasta      time.Time
	resultado  servicio.ResultadoVentas
	ofertaPed  int64
	disparPed  []int64
	margenPed  dinero.PuntosBasicos
	llamadasPT int
}

func (v *ventasFalsas) ProductosPorTicket(_ context.Context, desde, hasta time.Time) ([]dominio.TicketProductos, error) {
	if v.antes != nil {
		v.antes("ProductosPorTicket")
	}
	v.llamadasPT++
	v.desde, v.hasta = desde, hasta
	return v.tickets, v.err
}

func (v *ventasFalsas) ResultadoVentas(_ context.Context, ofertaID int64, disparadores []int64, margen dinero.PuntosBasicos) (servicio.ResultadoVentas, error) {
	v.ofertaPed, v.disparPed, v.margenPed = ofertaID, disparadores, margen
	return v.resultado, v.err
}

// ticketsN arma n tickets con los mismos productos.
func ticketsN(base int64, n int, prods ...int64) []dominio.TicketProductos {
	out := make([]dominio.TicketProductos, 0, n)
	for i := range n {
		out = append(out, dominio.TicketProductos{VentaID: base + int64(i), Productos: slices.Clone(prods)})
	}
	return out
}

// entornoCombos suma al entorno el cheddar de feta ($1.000, costo $600) y las ventas falsas con el ejemplo del documento:
// 120 tickets con hamburguesa y pan, 35 de ellos también con cheddar. Mínimo 5 tickets, 20 sugerencias, 30 días.
type entornoCombos struct {
	*entorno
	feta   int64
	ventas *ventasFalsas
}

func nuevoEntornoCombos(t *testing.T) *entornoCombos {
	t.Helper()
	e := nuevoEntorno(t)
	var cat int64
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT c.id FROM categoria c JOIN rubro ru ON ru.id = c.rubro_id
		WHERE ru.nombre = 'Almacén' AND c.nombre = 'General' AND c.deleted_at IS NULL`).Scan(&cat); err != nil {
		t.Fatal(err)
	}
	c := &entornoCombos{entorno: e, feta: e.producto(cat, "Cheddar feta", 100_000, 60_000)}
	c.ventas = &ventasFalsas{tickets: append(ticketsN(1, 35, e.hamburguesa, e.pan, c.feta), ticketsN(100, 85, e.hamburguesa, e.pan)...)}
	e.svc.ConVentas(c.ventas, dominio.ConfigCombos{MinimoTickets: 5, MaximoSugerencias: 20, VigenciaDias: 30, DiasAnalisis: 90})
	return c
}

func (c *entornoCombos) productoLibre(nombre string, precio, costo int64) int64 {
	c.t.Helper()
	var cat int64
	if err := c.base.Lector().QueryRowContext(c.t.Context(), `SELECT categoria_id FROM producto WHERE id = ?`, c.feta).Scan(&cat); err != nil {
		c.t.Fatal(err)
	}
	return c.producto(cat, nombre, precio, costo)
}

func (c *entornoCombos) sugerencias() servicio.Sugerencias {
	c.t.Helper()
	s, err := c.svc.Sugerencias(c.ctx)
	if err != nil {
		c.t.Fatalf("Sugerencias: %v", err)
	}
	return s
}

// buscar devuelve la sugerencia del complemento con esos disparadores (ids en el orden de la lista).
func buscarSug(s servicio.Sugerencias, compl int64, disp ...int64) (servicio.Sugerencia, bool) {
	for _, g := range s.Sugerencias {
		ids := make([]int64, 0, len(g.Disparadores))
		for _, d := range g.Disparadores {
			ids = append(ids, d.ProductoID)
		}
		if g.Complemento.ProductoID == compl && slices.Equal(ids, disp) {
			return g, true
		}
	}
	return servicio.Sugerencia{}, false
}

func (c *entornoCombos) terna() servicio.Sugerencia {
	c.t.Helper()
	g, ok := buscarSug(c.sugerencias(), c.feta, c.hamburguesa, c.pan)
	if !ok {
		c.t.Fatalf("falta la sugerencia Hamburguesa + Pan → Cheddar feta")
	}
	return g
}

func (c *entornoCombos) aceptarTerna() (servicio.Oferta, error) {
	return c.svc.AceptarSugerencia(c.ctx, servicio.PedidoSugerencia{Disparadores: []int64{c.hamburguesa, c.pan}, ComplementoID: c.feta})
}

// @PC-5 HU-11 «Combo sugerido desde las ventas»: Hamburguesa + Pan → Cheddar, 35 de 120 tickets (2916 pb).
// Máximo seguro: $3.720 de precio − $2.600 de costo − $390 (15 %) = $730; propuesto: la mitad, $365.
func TestSugerencias_EjemploHU11(t *testing.T) {
	c := nuevoEntornoCombos(t)
	s := c.sugerencias()
	if s.Dias != 90 || s.Desde != "2026-09-17" || s.Hasta != "2026-12-15" || s.TicketsPeriodo != 120 || s.MinimoTickets != 5 || s.MargenMinimoPB != 1500 {
		t.Fatalf("encabezado = %+v", s)
	}
	// Rango: del inicio del día local de hace 89 días al inicio de mañana (America/Argentina/Buenos_Aires, UTC-3).
	if !c.ventas.desde.Equal(time.Date(2026, 9, 17, 3, 0, 0, 0, time.UTC)) || !c.ventas.hasta.Equal(time.Date(2026, 12, 16, 3, 0, 0, 0, time.UTC)) {
		t.Fatalf("rango pedido = %v → %v", c.ventas.desde, c.ventas.hasta)
	}
	g := c.terna()
	if g.Titulo != "Hamburguesa + Pan + Cheddar feta: llevá los tres y ahorrá" || g.Titulo != g.Frase || g.TicketsGrupo != 35 || g.TicketsDisparadores != 120 || g.FrecuenciaPB != 2916 {
		t.Fatalf("sugerencia = %+v", g)
	}
	if g.Disparadores[0].Nombre != "Hamburguesa" || g.Disparadores[0].Tickets != 120 || g.Complemento.Nombre != "Cheddar feta" || g.Complemento.Tickets != 35 {
		t.Fatalf("roles = %+v / %+v", g.Disparadores, g.Complemento)
	}
	if g.PrecioNormalCentavos != 372_000 || g.CostoTotalCentavos != 260_000 || g.CostoEstimado || g.DescuentoMaximoSeguroCentavos != 73_000 ||
		g.DescuentoPropuestoCentavos != 36_500 || g.Aviso != "" || !g.Aceptable || g.OfertaExistenteID != nil || g.SolapaConOfertaID != nil {
		t.Fatalf("importes = %+v; quiero precio 372.000, costo 260.000, máximo 73.000, propuesto 36.500, aceptable", g)
	}
}

// CP-58 RN-25: el descuento máximo seguro cumple el piso del 15 % y un centavo más no.
func TestSugerencias_DMSCumplePisoYUnCentavoMasNo(t *testing.T) {
	c := nuevoEntornoCombos(t)
	dms := c.terna().DescuentoMaximoSeguroCentavos
	pedido := func(desc dinero.Centavos) servicio.PedidoOferta {
		return c.vigente(servicio.PedidoOferta{Titulo: "t", Tipo: dominio.TipoCruzada, DescuentoCentavos: desc, Items: []servicio.ItemPedido{
			{ProductoID: c.hamburguesa, CantidadMilesimas: 1000, Rol: dominio.RolDisparador},
			{ProductoID: c.pan, CantidadMilesimas: 1000, Rol: dominio.RolDisparador},
			{ProductoID: c.feta, CantidadMilesimas: 1000, Rol: dominio.RolComplemento}}})
	}
	ev, err := c.svc.Simular(c.ctx, pedido(dms))
	if err != nil || !ev.CumplePiso {
		t.Fatalf("con el máximo seguro %d: %+v, %v; quiero que cumpla", dms, ev, err)
	}
	if ev, err = c.svc.Simular(c.ctx, pedido(dms+1)); err != nil || ev.CumplePiso {
		t.Fatalf("con %d (un centavo más): %+v, %v; quiero que no cumpla", dms+1, ev, err)
	}
}

// RN-25: el propuesto es la mitad del tope y el complemento conserva al menos la mitad de su precio.
func TestSugerencias_PropuestoEsMitadYComplementoConservaMitad(t *testing.T) {
	c := nuevoEntornoCombos(t)
	chicle := c.productoLibre("Chicle", 10_001, 2_000) // el tope es enorme: manda la mitad del precio, hacia cero
	c.ventas.tickets = ticketsN(1, 30, c.hamburguesa, chicle)
	g, ok := buscarSug(c.sugerencias(), chicle, c.hamburguesa)
	if !ok {
		t.Fatalf("falta Hamburguesa → Chicle")
	}
	if g.DescuentoPropuestoCentavos != 5_000 {
		t.Fatalf("propuesto = %d; quiero ⌊10.001 / 2⌋ = 5.000", g.DescuentoPropuestoCentavos)
	}
	if 10_001-g.DescuentoPropuestoCentavos < 5_001 {
		t.Fatalf("el complemento quedó con menos de la mitad de su precio: %d", 10_001-g.DescuentoPropuestoCentavos)
	}
	// Con el ejemplo manda la mitad del tope (se vuelven a poner las ventas del ejemplo).
	c.ventas.tickets = append(ticketsN(1, 35, c.hamburguesa, c.pan, c.feta), ticketsN(100, 85, c.hamburguesa, c.pan)...)
	if g2 := c.terna(); g2.DescuentoPropuestoCentavos != g2.DescuentoMaximoSeguroCentavos/2 {
		t.Fatalf("propuesto = %d; quiero ⌊%d / 2⌋", g2.DescuentoPropuestoCentavos, g2.DescuentoMaximoSeguroCentavos)
	}
}

// RN-17 RN-25: con costo estimado el propuesto es un cuarto del tope y hay aviso.
func TestSugerencias_CostoEstimadoPropuestoCuartoYAviso(t *testing.T) {
	c := nuevoEntornoCombos(t)
	c.ventas.tickets = ticketsN(1, 30, c.hamburguesa, c.queso) // queso: $2.000 sin costo, margen estimado 30 %
	g, ok := buscarSug(c.sugerencias(), c.queso, c.hamburguesa)
	if !ok {
		t.Fatalf("falta Hamburguesa → Queso")
	}
	if !g.CostoEstimado || g.DescuentoMaximoSeguroCentavos <= 0 || g.DescuentoPropuestoCentavos != g.DescuentoMaximoSeguroCentavos/4 ||
		g.Aviso != "El costo es estimado: cargá el costo real antes de activarla." {
		t.Fatalf("sugerencia = %+v; quiero estimado, propuesto = ⌊tope / 4⌋ y el aviso", g)
	}
}

// RN-17: sin costo real ni margen estimado, el producto no se sugiere (el estimado con margen 0 daría costo = precio).
func TestSugerencias_CostoCeroSinMargenNoSeSugiere(t *testing.T) {
	c := nuevoEntornoCombos(t)
	sin := c.productoLibre("Sin dato", 50_000, 0)
	if _, err := c.base.Escritor().ExecContext(t.Context(), `UPDATE producto SET margen_estimado_pb = 0 WHERE id = ?`, sin); err != nil {
		t.Fatal(err)
	}
	c.ventas.tickets = ticketsN(1, 30, c.hamburguesa, sin)
	if s := c.sugerencias(); len(s.Sugerencias) != 0 {
		t.Fatalf("no se sugiere un producto sin costo ni margen: %+v", s.Sugerencias)
	}
}

// RN-17: «costo real» con valor 0 tampoco alcanza.
func TestSugerencias_CostoRealCeroNoSeSugiere(t *testing.T) {
	c := nuevoEntornoCombos(t)
	sin := c.productoLibre("Costo cero", 50_000, 0)
	if _, err := c.base.Escritor().ExecContext(t.Context(), `UPDATE producto SET costo_real = 1, margen_estimado_pb = 0 WHERE id = ?`, sin); err != nil {
		t.Fatal(err)
	}
	c.ventas.tickets = ticketsN(1, 30, c.hamburguesa, sin)
	if s := c.sugerencias(); len(s.Sugerencias) != 0 {
		t.Fatalf("no se sugiere un producto con costo real 0: %+v", s.Sugerencias)
	}
}

// RF-85 a: segunda barrera: productos dados de baja o que no son NORMAL no se sugieren (aunque estén en los tickets).
func TestSugerencias_ExcluyeBajaYNoNormal(t *testing.T) {
	c := nuevoEntornoCombos(t)
	c.ventas.tickets = append(ticketsN(1, 35, c.hamburguesa, c.pan, c.feta), ticketsN(100, 20, c.hamburguesa, c.cheddar, c.yogur)...)
	if err := c.cat.BajaProducto(c.ctx, c.yogur); err != nil {
		t.Fatal(err)
	}
	s := c.sugerencias()
	for _, g := range s.Sugerencias {
		for _, id := range append([]int64{g.Complemento.ProductoID}, idsDe(g.Disparadores)...) {
			if id == c.cheddar || id == c.yogur {
				t.Fatalf("sugerencia con un pesable o una baja: %+v", g)
			}
		}
	}
	if _, ok := buscarSug(s, c.feta, c.hamburguesa, c.pan); !ok {
		t.Fatalf("la sugerencia válida desapareció: %+v", s.Sugerencias)
	}
}

func idsDe(ps []servicio.ProductoCombo) []int64 {
	out := make([]int64, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.ProductoID)
	}
	return out
}

// RN-25: un combo sin margen se lista igual, con descuento 0 y no aceptable.
func TestSugerencias_SinMargenNoAceptable(t *testing.T) {
	c := nuevoEntornoCombos(t)
	remate := c.productoLibre("Remate", 100_000, 125_000) // vende bajo costo: el combo no llega al piso del 15 %
	c.ventas.tickets = ticketsN(1, 30, c.hamburguesa, remate)
	g, ok := buscarSug(c.sugerencias(), remate, c.hamburguesa)
	if !ok {
		t.Fatalf("se lista igual")
	}
	if g.DescuentoPropuestoCentavos != 0 || g.Aceptable {
		t.Fatalf("sin margen: %+v; quiero propuesto 0 y no aceptable", g)
	}
}

// RF-85 a: el tope de sugerencias corta la lista; una oferta existente con lo mismo marca la sugerencia.
func TestSugerencias_TopeYOfertaExistente(t *testing.T) {
	c := nuevoEntornoCombos(t)
	c.svc.ConVentas(c.ventas, dominio.ConfigCombos{MinimoTickets: 5, MaximoSugerencias: 1, VigenciaDias: 30, DiasAnalisis: 90})
	s := c.sugerencias()
	if len(s.Sugerencias) != 1 || s.Sugerencias[0].TicketsGrupo != 120 {
		t.Fatalf("con máximo 1: %+v; quiero solo la de 120 tickets", s.Sugerencias)
	}
	c.svc.ConVentas(c.ventas, dominio.ConfigCombos{MinimoTickets: 5, MaximoSugerencias: 20, VigenciaDias: 30, DiasAnalisis: 90})
	o := c.crear(c.cruzada(30_000)) // Hamburguesa dispara, Pan lleva el descuento: la misma que la sugerida
	g, ok := buscarSug(c.sugerencias(), c.pan, c.hamburguesa)
	if !ok || g.OfertaExistenteID == nil || *g.OfertaExistenteID != o.ID || g.Aceptable {
		t.Fatalf("sugerencia = %+v (%v); quiero oferta_existente_id = %d y no aceptable", g, ok, o.ID)
	}
}

// RF-85 a: si algún producto ya está en otra oferta con vigencia cruzada, la sugerencia no es aceptable.
func TestSugerencias_SolapadaNoAceptable(t *testing.T) {
	c := nuevoEntornoCombos(t)
	o := c.crear(c.combo(250_000)) // Hamburguesa + Pan a un precio, ACTIVA ahora
	g := c.terna()
	if g.SolapaConOfertaID == nil || *g.SolapaConOfertaID != o.ID || g.Aceptable || g.OfertaExistenteID != nil {
		t.Fatalf("sugerencia = %+v; quiero solapa_con_oferta_id = %d, sin oferta existente y no aceptable", g, o.ID)
	}
}

// @PC-5 HU-11 RN-21: aceptar crea un BORRADOR SUGERIDA/CRUZADA sobre el piso, con el descuento propuesto, 30 días de vigencia y sin auditoría.
func TestAceptar_BorradorSugerida(t *testing.T) {
	c := nuevoEntornoCombos(t)
	o, err := c.aceptarTerna()
	if err != nil {
		t.Fatalf("AceptarSugerencia: %v", err)
	}
	if o.Estado != servicio.EstadoBorrador || o.Origen != "SUGERIDA" || o.Tipo != dominio.TipoCruzada || o.DescuentoCentavos != 36_500 ||
		o.MargenMinimoPB != 1500 || o.Titulo != "Hamburguesa + Pan + Cheddar feta: llevá los tres y ahorrá" || !o.Evaluacion.CumplePiso {
		t.Fatalf("oferta = %+v", o)
	}
	ahora := inicio
	if !o.VigenciaDesde.Equal(ahora) || !o.VigenciaHasta.Equal(ahora.AddDate(0, 0, 30)) {
		t.Fatalf("vigencia = %v → %v; quiero [ahora, ahora + 30 días]", o.VigenciaDesde, o.VigenciaHasta)
	}
	roles := map[int64]dominio.Rol{}
	for _, it := range o.Items {
		roles[it.ProductoID] = it.Rol
		if it.CantidadMilesimas != 1000 {
			t.Errorf("cantidad de %d = %d; quiero 1000", it.ProductoID, it.CantidadMilesimas)
		}
	}
	if roles[c.hamburguesa] != dominio.RolDisparador || roles[c.pan] != dominio.RolDisparador || roles[c.feta] != dominio.RolComplemento || len(roles) != 3 {
		t.Fatalf("roles = %v", roles)
	}
	g, err := c.svc.Oferta(c.ctx, o.ID)
	if err != nil || g.Estado != servicio.EstadoBorrador || g.Origen != "SUGERIDA" {
		t.Fatalf("leída = %+v, %v", g, err)
	}
	if n := c.contar(`SELECT COUNT(*) FROM log_auditoria WHERE accion = 'OFERTA_BAJO_PISO'`); n != 0 {
		t.Fatalf("auditoría OFERTA_BAJO_PISO = %d; quiero 0 (nace sobre el piso, sin PIN)", n)
	}
}

// RF-85 a: errores al aceptar.
func TestAceptar_Errores(t *testing.T) {
	c := nuevoEntornoCombos(t)
	invalidos := map[string]servicio.PedidoSugerencia{
		"vacío":                   {},
		"sin complemento":         {Disparadores: []int64{c.hamburguesa, c.pan}},
		"sin disparadores":        {ComplementoID: c.feta},
		"repetidos":               {Disparadores: []int64{c.hamburguesa, c.hamburguesa}, ComplementoID: c.feta},
		"complemento entre ellos": {Disparadores: []int64{c.hamburguesa, c.feta}, ComplementoID: c.feta},
		"más de 3 productos":      {Disparadores: []int64{c.hamburguesa, c.pan, c.yogur}, ComplementoID: c.feta},
	}
	for _, p := range invalidos {
		_, err := c.svc.AceptarSugerencia(c.ctx, p)
		quiere(t, err, "datos_invalidos", "Elegí una sugerencia de la lista.")
	}
	// Vencida: el grupo ya no llega al mínimo.
	_, err := c.svc.AceptarSugerencia(c.ctx, servicio.PedidoSugerencia{Disparadores: []int64{c.hamburguesa, c.yogur}, ComplementoID: c.feta})
	quiere(t, err, "sugerencia_vencida", "Esa sugerencia ya no sale de las ventas. Actualizá los combos sugeridos.")
	// Sin margen.
	remate := c.productoLibre("Remate", 100_000, 125_000)
	c.ventas.tickets = ticketsN(1, 30, c.hamburguesa, remate)
	_, err = c.svc.AceptarSugerencia(c.ctx, servicio.PedidoSugerencia{Disparadores: []int64{c.hamburguesa}, ComplementoID: remate})
	quiere(t, err, "sin_margen", "Ese combo no deja margen para hacer descuento.")
	// Doble aceptación seguida: la segunda es «ya aceptada» y no «solapada».
	c.ventas.tickets = append(ticketsN(1, 35, c.hamburguesa, c.pan, c.feta), ticketsN(100, 85, c.hamburguesa, c.pan)...)
	if _, err := c.aceptarTerna(); err != nil {
		t.Fatal(err)
	}
	_, err = c.aceptarTerna()
	quiere(t, err, "sugerencia_ya_aceptada", `Ya hay una oferta con esos productos: "Hamburguesa + Pan + Cheddar feta: llevá los tres y ahorrá". Revisala en Ofertas.`)
	if n := c.contar(`SELECT COUNT(*) FROM oferta WHERE origen = 'SUGERIDA'`); n != 1 {
		t.Fatalf("ofertas sugeridas = %d; quiero 1", n)
	}
}

// RF-85 a: el duplicado cuenta aunque la oferta esté activa y vencida; una finalizada ya no cuenta.
func TestAceptar_DuplicadoActivaVencidaNoFinalizada(t *testing.T) {
	c := nuevoEntornoCombos(t)
	o, err := c.aceptarTerna()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.svc.Activar(c.ctx, o.ID, servicio.Forzado{}); err != nil {
		t.Fatalf("Activar: %v", err)
	}
	c.reloj.Avanzar(40 * 24 * time.Hour) // vigencia vencida, sigue ACTIVA
	_, err = c.aceptarTerna()
	quiere(t, err, "sugerencia_ya_aceptada", "")
	if _, err := c.svc.Finalizar(c.ctx, o.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := c.aceptarTerna(); err != nil {
		t.Fatalf("con la anterior finalizada se puede aceptar de nuevo: %v", err)
	}
}

// RF-85 a RF-84: un producto en otra oferta ACTIVA con vigencia cruzada → oferta_solapada.
func TestAceptar_SolapaConActiva(t *testing.T) {
	c := nuevoEntornoCombos(t)
	c.crear(c.combo(250_000))
	_, err := c.aceptarTerna()
	de, ok := errors.AsType[*dominio.Error](err)
	if !ok || de.Codigo != "oferta_solapada" || !strings.Contains(de.Mensaje, `en la oferta "Combo hamburguesa". Revisala en Ofertas.`) {
		t.Fatalf("err = %v; quiero oferta_solapada con el título de la oferta", err)
	}
}

// RF-85 a RF-84: un BORRADOR con vigencia cruzada también solapa.
func TestAceptar_SolapaConBorrador(t *testing.T) {
	c := nuevoEntornoCombos(t)
	p := c.combo(250_000)
	p.Estado = servicio.EstadoBorrador
	c.crear(p)
	_, err := c.aceptarTerna()
	quiere(t, err, "oferta_solapada", "")
}

// RF-85 a RF-84: una oferta de los mismos productos con vigencia posterior a los 30 días no solapa.
func TestAceptar_SinSolapeFueraDeVigencia(t *testing.T) {
	c := nuevoEntornoCombos(t)
	p := c.combo(250_000)
	p.VigenciaDesde, p.VigenciaHasta = inicio.AddDate(0, 0, 60), inicio.AddDate(0, 0, 70)
	c.crear(p)
	if _, err := c.aceptarTerna(); err != nil {
		t.Fatalf("no debería solapar: %v", err)
	}
}

// marcadores: fallan si corren con la transacción de escritura abierta (la conexión de escritura es una sola).
func (e *entorno) sinEscrituraAbierta(donde string) {
	e.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	conn, err := e.base.Escritor().Conn(ctx)
	if err != nil {
		e.t.Errorf("%s corrió con la transacción de escritura abierta: %v", donde, err)
		return
	}
	_ = conn.Close()
}

type catalogoMarcador struct {
	servicio.Catalogo
	e *entorno
}

func (m catalogoMarcador) ProductosParaOferta(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64]dominio.ItemOferta, error) {
	m.e.sinEscrituraAbierta("Catalogo.ProductosParaOferta")
	return m.Catalogo.ProductosParaOferta(ctx, q, ids)
}

// RF-85 a: el análisis (ventas, conteo, catálogo, piso) corre antes de abrir la transacción de escritura.
func TestAceptar_AnalisisFueraDeLaTransaccion(t *testing.T) {
	c := nuevoEntornoCombos(t)
	c.ventas.antes = c.sinEscrituraAbierta
	svc := servicio.Nuevo(c.base, ofsqlite.NuevoRepositorio(c.base), catalogoMarcador{Catalogo: ofcatalogo.Nuevo(c.cat), e: c.entorno},
		c.reloj, c.aud, ofusuarios.Nuevo(c.usu), 1500).ConVentas(c.ventas, dominio.ConfigCombos{MinimoTickets: 5, MaximoSugerencias: 20, VigenciaDias: 30, DiasAnalisis: 90})
	if _, err := svc.AceptarSugerencia(c.ctx, servicio.PedidoSugerencia{Disparadores: []int64{c.hamburguesa, c.pan}, ComplementoID: c.feta}); err != nil {
		t.Fatalf("AceptarSugerencia: %v", err)
	}
	if c.ventas.llamadasPT == 0 {
		t.Fatal("no se consultaron las ventas")
	}
}

// aviso inserta el aviso de una oferta en una venta (mostrado, y aceptado si corresponde).
func (e *entorno) avisar(ofertaID int64, numero int, aceptado bool) {
	e.t.Helper()
	venta := e.ventaEnCurso(numero)
	if _, err := e.svc.MarcarAviso(e.ctx, venta, ofertaID, aceptado); err != nil {
		e.t.Fatalf("MarcarAviso: %v", err)
	}
}

// RF-85 b, RN-25: avisos mostrados y aceptados de SQLite; ventas y margen de oferta y conjunto del puerto Ventas.
func TestResultado_AvisosVentasMargen(t *testing.T) {
	c := nuevoEntornoCombos(t)
	o := c.crear(c.cruzada(30_000)) // hamburguesa dispara, pan es el complemento
	c.avisar(o.ID, 1, false)
	c.avisar(o.ID, 2, true)
	c.avisar(o.ID, 3, false)
	c.ventas.resultado = servicio.ResultadoVentas{VentasAsociadas: 2,
		Oferta: servicio.ImportesVentas{MontoCentavos: 72_000, CostoCentavos: 80_000, GananciaCentavos: -8_000, NetaCentavos: -8_000},
		Conjunto: servicio.ConjuntoVentas{ImportesVentas: servicio.ImportesVentas{MontoCentavos: 412_000, CostoCentavos: 320_000, GananciaCentavos: 92_000, NetaCentavos: 92_000},
			MargenRequeridoCentavos: 48_000, CumplePiso: true}}
	r, err := c.svc.Resultado(c.ctx, o.ID)
	if err != nil {
		t.Fatalf("Resultado: %v", err)
	}
	if r.OfertaID != o.ID || r.Titulo != o.Titulo || r.Tipo != dominio.TipoCruzada || r.Estado != servicio.EstadoActiva || r.Final ||
		r.AvisosMostrados != 3 || r.AvisosAceptados != 1 || r.VentasAsociadas != 2 || r.MargenMinimoPB != 1500 {
		t.Fatalf("resultado = %+v", r)
	}
	if r.Oferta.GananciaCentavos != -8_000 || r.Conjunto.GananciaCentavos != 92_000 || r.Conjunto.MargenRequeridoCentavos != 48_000 || !r.Conjunto.CumplePiso {
		t.Fatalf("oferta %+v / conjunto %+v", r.Oferta, r.Conjunto)
	}
	if c.ventas.ofertaPed != o.ID || !slices.Equal(c.ventas.disparPed, []int64{c.hamburguesa}) || c.ventas.margenPed != 1500 {
		t.Fatalf("pedido a Ventas = oferta %d, disparadores %v, margen %d; quiero %d, [%d], 1500", c.ventas.ofertaPed, c.ventas.disparPed, c.ventas.margenPed, o.ID, c.hamburguesa)
	}
	// FINALIZADA: final = true.
	if _, err := c.svc.Finalizar(c.ctx, o.ID); err != nil {
		t.Fatal(err)
	}
	if r, err = c.svc.Resultado(c.ctx, o.ID); err != nil || !r.Final || r.Estado != servicio.EstadoFinalizada {
		t.Fatalf("finalizada: %+v, %v", r, err)
	}
}

// RF-84: un borrador no tiene resultado; una oferta inexistente tampoco.
func TestResultado_BorradorEs409(t *testing.T) {
	c := nuevoEntornoCombos(t)
	o, err := c.aceptarTerna()
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.svc.Resultado(c.ctx, o.ID)
	quiere(t, err, "oferta_sin_resultado", "Esa oferta todavía es un borrador: no tiene resultado.")
	_, err = c.svc.Resultado(c.ctx, 9_999)
	quiere(t, err, "no_existe", "Esa oferta no existe.")
}

// RF-85 b: una ACTIVA en vigencia es parcial (final:false); al vencerse, final.
func TestResultado_ActivaParcial(t *testing.T) {
	c := nuevoEntornoCombos(t)
	o := c.crear(c.cruzada(30_000))
	r, err := c.svc.Resultado(c.ctx, o.ID)
	if err != nil || r.Final || r.Estado != servicio.EstadoActiva {
		t.Fatalf("activa en vigencia: %+v, %v; quiero final:false", r, err)
	}
	c.reloj.Avanzar(20 * 24 * time.Hour) // la vigencia llega a +15 días
	if r, err = c.svc.Resultado(c.ctx, o.ID); err != nil || !r.Final {
		t.Fatalf("activa vencida: %+v, %v; quiero final:true", r, err)
	}
}

type redactorFalso struct {
	titulo  string
	err     error
	nombres []string
}

func (r *redactorFalso) RedactarTituloCombo(_ context.Context, nombres []string) (string, error) {
	r.nombres = nombres
	return r.titulo, r.err
}

// RF-85 a (T-NUE-34): el período se puede pedir (30 por defecto) y la idea puede quedar como combo,
// con el título de la IA o, apagada, el mismo texto que muestra la idea, sin flecha.
func TestIdeas_PeriodoComboYTitulo(t *testing.T) {
	c := nuevoEntornoCombos(t)
	c.svc.ConVentas(c.ventas, dominio.ConfigCombos{MinimoTickets: 5, MaximoSugerencias: 20, VigenciaDias: 30})
	s, err := c.svc.Sugerencias(c.ctx)
	if err != nil || s.Dias != 90 || s.Desde != "2026-09-17" {
		t.Fatalf("por defecto = %d días desde %s, %v", s.Dias, s.Desde, err)
	}
	if s, err = c.svc.SugerenciasDe(c.ctx, 90); err != nil || s.Dias != 90 || s.Desde != "2026-09-17" {
		t.Fatalf("pedidos = %d días desde %s, %v", s.Dias, s.Desde, err)
	}
	if !strings.HasSuffix(s.Sugerencias[0].Frase, "y ahorrá") {
		t.Errorf("frase = %q", s.Sugerencias[0].Frase)
	}
	if _, err := c.svc.SugerenciasDe(c.ctx, 3); err == nil {
		t.Error("3 días tenía que fallar")
	}
	red := &redactorFalso{titulo: "Picada completa: llevá los tres y ahorrá"}
	c.svc.ConRedactor(red)
	pedido := servicio.PedidoSugerencia{Disparadores: []int64{c.hamburguesa, c.pan}, ComplementoID: c.feta, Tipo: dominio.TipoCombo}
	o, err := c.svc.AceptarSugerencia(c.ctx, pedido)
	if err != nil || o.Tipo != dominio.TipoCombo || o.Titulo != red.titulo || o.Estado != servicio.EstadoBorrador || len(red.nombres) != 3 {
		t.Fatalf("combo = %+v (%v), nombres %v", o, err, red.nombres)
	}
	// Normal $3.720 menos el descuento propuesto de $365.
	if o.PrecioCentavos != 335_500 {
		t.Errorf("precio del combo = %d; quiero 335500", o.PrecioCentavos)
	}
	if _, err := c.svc.AceptarSugerencia(c.ctx, pedido); err == nil {
		t.Error("el mismo combo dos veces tenía que fallar")
	}
	if _, err := c.svc.Finalizar(c.ctx, o.ID); err != nil {
		if _, err := c.svc.Activar(c.ctx, o.ID, servicio.Forzado{}); err != nil {
			t.Fatal(err)
		}
		if _, err := c.svc.Finalizar(c.ctx, o.ID); err != nil {
			t.Fatal(err)
		}
	}
	red.err = errors.New("sin conexión")
	if o, err = c.svc.AceptarSugerencia(c.ctx, pedido); err != nil || o.Titulo != s.Sugerencias[0].Frase && !strings.HasSuffix(o.Titulo, ": llevá los tres y ahorrá") {
		t.Fatalf("con la IA caída = %q, %v", o.Titulo, err)
	}
}

// B-042, RF-40: el combo aceptado desde una sugerencia se redondea al múltiplo, igual que el armado desde los productos.
// Normal $3.720, descuento propuesto $365 → $3.355; con múltiplo de $50 queda $3.350.
func TestAceptar_ComboSugeridoRedondeaAlMultiplo(t *testing.T) {
	c := nuevoEntornoCombos(t)
	c.svc.ConRedondeoPrecio(func() dinero.Centavos { return 5000 })
	o, err := c.svc.AceptarSugerencia(c.ctx, servicio.PedidoSugerencia{Disparadores: []int64{c.hamburguesa, c.pan},
		ComplementoID: c.feta, Tipo: dominio.TipoCombo})
	if err != nil {
		t.Fatalf("AceptarSugerencia: %v", err)
	}
	if o.PrecioCentavos != 335_000 {
		t.Fatalf("precio del combo = %d; quiero 335000", o.PrecioCentavos)
	}
}
