// RF-16, CP-73 (T-PC6-18, tanda 1): partes del cartel, lote por ids y ofertas vigentes. SQLite temporal;
// reusa nuevoEntorno de ofertas_test.go.
//
// API que se prueba (ofertas/servicio, carteles.go):
//
//	func (s *Servicio) PartesCartel(ctx, id int64) (dominio.PartesCartel, error)            // no_existe «Esa oferta no existe.»
//	func (s *Servicio) CartelesPorIDs(ctx, ids []int64) (LoteCarteles, error)               // 1..20 ids sin repetir; no_existe «La oferta 7 no existe.»
//	func (s *Servicio) CartelesVigentes(ctx) (LoteCarteles, error)                          // ACTIVA con desde <= ahora < hasta; tope 200 por vencimiento
//	type LoteCarteles struct { Carteles []dominio.PartesCartel; Total int; Truncada bool; Salteadas int; Version string }
package servicio_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/dinero"
)

// precioUno es una oferta PRECIO de un producto con los datos de vigencia dados.
func (e *entorno) precioUno(titulo string, producto int64, precio int64, desde, hasta time.Time) servicio.PedidoOferta {
	return servicio.PedidoOferta{Titulo: titulo, Tipo: dominio.TipoPrecio, PrecioCentavos: dinero.Centavos(precio),
		VigenciaDesde: desde, VigenciaHasta: hasta,
		Items: []servicio.ItemPedido{{ProductoID: producto, CantidadMilesimas: 1000, Rol: dominio.RolItem}}}
}

// cruzadaOtra es una cruzada con productos que no usa ninguna otra oferta de las pruebas.
func (e *entorno) cruzadaOtra() servicio.PedidoOferta {
	return e.vigente(servicio.PedidoOferta{Titulo: "Yogur + pan lactal", Tipo: dominio.TipoCruzada, DescuentoCentavos: 10000,
		Items: []servicio.ItemPedido{
			{ProductoID: e.yogur2, CantidadMilesimas: 1000, Rol: dominio.RolDisparador},
			{ProductoID: e.pan2, CantidadMilesimas: 1000, Rol: dominio.RolComplemento}}})
}

func ids(carteles []dominio.PartesCartel) []int64 {
	var out []int64
	for _, c := range carteles {
		out = append(out, c.OfertaID)
	}
	return out
}

// RF-16: las partes salen con los datos vigentes del catálogo (precio normal, contenido y EAN).
func TestPartesCartel_ServicioConContenidoYEAN(t *testing.T) {
	e := nuevoEntorno(t)
	var catID int64
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT categoria_id FROM producto WHERE id = ?", e.yogur).Scan(&catID); err != nil {
		t.Fatal(err)
	}
	pv, cont, unidad := dinero.Centavos(100000), int64(500), "G"
	p, err := e.cat.CrearProducto(e.ctx, catdominio.DatosProducto{Nombre: "Fideos Tallarín 500 g", CategoriaID: catID, Tipo: catdominio.TipoNormal,
		CostoCentavos: 50000, PrecioVentaCentavos: &pv, ContenidoMilesimas: &cont, UnidadContenido: &unidad, ContenidoEnPedido: true})
	if err != nil {
		t.Fatal(err)
	}
	// El primer código de unidad válido (EAN-13) sale en el cartel; un pack y un código no EAN, no.
	for _, c := range []struct {
		codigo string
		pack   int64
	}{{"7790001", 1}, {"4006381333931", 1}, {"4006381333948", 6}} {
		if _, err := e.cat.AgregarCodigo(e.ctx, p.ID, c.codigo, catdominio.DatosCodigoBarra{UnidadesPorPack: c.pack}); err != nil {
			t.Fatalf("AgregarCodigo(%s): %v", c.codigo, err)
		}
	}
	e.svc.ConComercio("El Molino")
	o := e.crear(servicio.PedidoOferta{Titulo: "3 fideos", Tipo: dominio.TipoCantidad, CantidadMinima: 3, PrecioCentavos: 250000,
		VigenciaDesde: inicio.Add(-24 * time.Hour), VigenciaHasta: inicio.Add(48 * time.Hour),
		Items: []servicio.ItemPedido{{ProductoID: p.ID, CantidadMilesimas: 1000, Rol: dominio.RolItem}}})
	got, err := e.svc.PartesCartel(e.ctx, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Comercio != "El Molino" || got.Banda != "LLEVANDO 3" || got.Estado != "ACTIVA" || !got.VigenteAhora {
		t.Errorf("partes = %+v", got)
	}
	pr := got.Productos[0]
	if pr.Presentacion == nil || *pr.Presentacion != "500 g" || pr.CodigoBarras == nil || *pr.CodigoBarras != "4006381333931" {
		t.Errorf("producto = %+v; quiero 500 g y el EAN-13 de unidad", pr)
	}
	if *got.AntesCentavos != 300000 || *got.AhorroCentavos != 50000 || *got.Porcentaje != 16 || *got.CadaUnaCentavos != 83333 {
		t.Errorf("importes = %v %v %v %v", *got.AntesCentavos, *got.AhorroCentavos, *got.Porcentaje, *got.CadaUnaCentavos)
	}
	if u := got.PrecioUnidad; u == nil || u.Unidad != "KG" || u.PorUnidadCentavos != 166667 || u.Por100Centavos != 16667 || *u.Llevando != 3 {
		t.Errorf("precio_unidad = %+v", u)
	}
	// La versión es estable y cambia si cambia el precio normal del producto (cartel viejo).
	otra, _ := e.svc.PartesCartel(e.ctx, o.ID)
	if otra.Version != got.Version {
		t.Error("la versión no es estable entre dos lecturas")
	}
	nuevoPrecio := dinero.Centavos(110000)
	d := p.DatosProducto
	d.PrecioVentaCentavos = &nuevoPrecio
	d.ContenidoEnPedido = false
	if _, err := e.cat.ModificarProducto(e.ctx, p.ID, d); err != nil {
		t.Fatal(err)
	}
	if cambio, _ := e.svc.PartesCartel(e.ctx, o.ID); cambio.Version == got.Version || *cambio.AntesCentavos != 330000 {
		t.Errorf("tras subir el precio normal: antes %v, versión igual = %v", *cambio.AntesCentavos, cambio.Version == got.Version)
	}
	// Una oferta que no existe.
	if _, err := e.svc.PartesCartel(e.ctx, 99999); err == nil {
		t.Fatal("quiero error")
	} else {
		quiere(t, err, "no_existe", "Esa oferta no existe.")
	}
}

// RF-16: vigentes = ACTIVA con desde <= ahora < hasta, en hora UTC y con la zona de Buenos Aires para los días.
func TestCartelesVigentes_BordeHoraYZona(t *testing.T) {
	e := nuevoEntorno(t)
	desde := inicio.Add(-time.Hour)
	vence := inicio.Add(2 * time.Hour)
	a := e.crear(e.precioUno("vence en 2 h", e.hamburguesa, 150000, desde, vence))
	b := e.crear(e.precioUno("empieza en 3 h", e.pan, 95000, inicio.Add(3*time.Hour), inicio.Add(48*time.Hour)))
	c := e.crear(e.precioUno("larga", e.yogur, 170000, desde, inicio.Add(10*24*time.Hour)))
	borrador := e.precioUno("borrador", e.pan2, 95000, desde, inicio.Add(10*24*time.Hour))
	borrador.Estado = servicio.EstadoBorrador
	e.crear(borrador)
	fin := e.crear(e.precioUno("finalizada", e.yogur2, 170000, desde, inicio.Add(10*24*time.Hour)))
	if _, err := e.svc.Finalizar(e.ctx, fin.ID); err != nil {
		t.Fatal(err)
	}
	cruz := e.crear(e.cruzadaOtra())

	l, err := e.svc.CartelesVigentes(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Por vencimiento: la que vence primero va primera.
	if got, want := fmt.Sprint(ids(l.Carteles)), fmt.Sprint([]int64{a.ID, c.ID, cruz.ID}); got != want {
		t.Fatalf("vigentes = %s; quiero %s (por vencimiento)", got, want)
	}
	if l.Total != 3 || l.Truncada || l.Salteadas != 1 || len(l.Version) != 16 {
		t.Errorf("lote = total %d truncada %v salteadas %d versión %q", l.Total, l.Truncada, l.Salteadas, l.Version)
	}
	// Borde: justo al vencer deja de estar vigente (hasta exclusivo); un milisegundo antes todavía.
	e.reloj.Avanzar(vence.Add(-time.Millisecond).Sub(inicio))
	if l, _ = e.svc.CartelesVigentes(e.ctx); len(l.Carteles) != 3 || l.Carteles[0].OfertaID != a.ID {
		t.Errorf("1 ms antes del hasta: %v", ids(l.Carteles))
	}
	e.reloj.Avanzar(time.Millisecond)
	if l, _ = e.svc.CartelesVigentes(e.ctx); len(l.Carteles) != 2 || !c2(l.Carteles, a.ID, false) {
		t.Errorf("en el hasta: %v; quiero sin la oferta a", ids(l.Carteles))
	}
	// La que empieza en 3 h entra justo al empezar (desde inclusivo).
	e.reloj.Avanzar(b.VigenciaDesde.Sub(e.reloj.Ahora()) - time.Millisecond)
	if l, _ = e.svc.CartelesVigentes(e.ctx); c2(l.Carteles, b.ID, true) {
		t.Error("1 ms antes del desde ya figura")
	}
	e.reloj.Avanzar(time.Millisecond)
	if l, _ = e.svc.CartelesVigentes(e.ctx); !c2(l.Carteles, b.ID, true) {
		t.Errorf("en el desde: %v; quiero la oferta b", ids(l.Carteles))
	}
	// Los días y el texto se cuentan en Buenos Aires (UTC−3): 02:59 UTC del 16/12 es todavía el 15/12 local.
	z := e.crear(e.precioUno("zona", e.queso, 180000, time.Date(2026, 12, 16, 2, 59, 0, 0, time.UTC), time.Date(2026, 12, 17, 3, 0, 0, 0, time.UTC)))
	p, err := e.svc.PartesCartel(e.ctx, z.ID)
	if err != nil {
		t.Fatal(err)
	}
	if p.Vigencia.Dias != 2 || p.Vigencia.Texto != "Del 15/12/2026 al 16/12/2026" {
		t.Errorf("vigencia = %+v; quiero 2 días «Del 15/12/2026 al 16/12/2026»", p.Vigencia)
	}
}

func c2(carteles []dominio.PartesCartel, id int64, quiero bool) bool {
	for _, c := range carteles {
		if c.OfertaID == id {
			return quiero
		}
	}
	return !quiero
}

// RF-16: con más de 200 vigentes salen 200 (las que vencen primero), el total real y truncada.
func TestCartelesVigentes_ListaTope200Truncada(t *testing.T) {
	e := nuevoEntorno(t)
	var catID int64
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT categoria_id FROM producto WHERE id = ?", e.yogur).Scan(&catID); err != nil {
		t.Fatal(err)
	}
	var primero, ultimo int64
	for i := 0; i < 201; i++ {
		p := e.producto(catID, fmt.Sprintf("Producto %03d", i), 100000, 50000)
		o := e.crear(e.precioUno(fmt.Sprintf("Oferta %03d", i), p, 90000, inicio.Add(-time.Hour), inicio.Add(time.Duration(i+1)*time.Hour)))
		if i == 0 {
			primero = o.ID
		}
		ultimo = o.ID
	}
	l, err := e.svc.CartelesVigentes(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Carteles) != 200 || l.Total != 201 || !l.Truncada {
		t.Fatalf("lote = %d carteles, total %d, truncada %v; quiero 200, 201, true", len(l.Carteles), l.Total, l.Truncada)
	}
	if l.Carteles[0].OfertaID != primero || c2(l.Carteles, ultimo, true) {
		t.Errorf("tendría que salir la que vence primero y quedar afuera la última (ids %d…%d)", primero, l.Carteles[199].OfertaID)
	}
	// Con exactamente 200 no se trunca.
	e.reloj.Avanzar(time.Hour + time.Minute) // vence la primera
	if l, _ = e.svc.CartelesVigentes(e.ctx); len(l.Carteles) != 200 || l.Total != 200 || l.Truncada {
		t.Errorf("con 200 vigentes: %d carteles, total %d, truncada %v", len(l.Carteles), l.Total, l.Truncada)
	}
}

// RF-16: lote por ids, hasta 20, en el orden pedido y en cualquier estado.
func TestCartelesVigentes_LotePorIds(t *testing.T) {
	e := nuevoEntorno(t)
	a := e.crear(e.yogures("yogures"))
	b := e.crear(e.combo(250000))
	borrador := e.yogures("borrador")
	borrador.Estado = servicio.EstadoBorrador
	borrador.Items = []servicio.ItemPedido{{ProductoID: e.yogur2, CantidadMilesimas: 1000, Rol: dominio.RolItem}}
	d := e.crear(borrador)

	l, err := e.svc.CartelesPorIDs(e.ctx, []int64{d.ID, a.ID, b.ID, a.ID})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := fmt.Sprint(ids(l.Carteles)), fmt.Sprint([]int64{d.ID, a.ID, b.ID}); got != want {
		t.Errorf("ids = %s; quiero %s (en el orden pedido, sin repetir)", got, want)
	}
	if l.Total != 3 || l.Truncada || l.Salteadas != 0 || l.Carteles[0].Estado != "BORRADOR" {
		t.Errorf("lote = %+v", l)
	}
	if _, err := e.svc.CartelesPorIDs(e.ctx, []int64{a.ID, 99999}); err == nil {
		t.Fatal("quiero error")
	} else {
		quiere(t, err, "no_existe", "La oferta 99999 no existe.")
	}
	if _, err := e.svc.CartelesPorIDs(e.ctx, nil); err == nil {
		t.Fatal("quiero error")
	} else {
		quiere(t, err, "datos_invalidos", "Elegí entre 1 y 20 ofertas.")
	}
	var veintiuno []int64
	for i := int64(1); i <= 21; i++ {
		veintiuno = append(veintiuno, i)
	}
	if _, err := e.svc.CartelesPorIDs(e.ctx, veintiuno); err == nil {
		t.Fatal("quiero error")
	} else {
		quiere(t, err, "datos_invalidos", "Elegí entre 1 y 20 ofertas.")
	}
	// Veinte justos sí (repetidos cuentan una vez).
	veinte := make([]int64, 0, 20)
	for i := 0; i < 20; i++ {
		veinte = append(veinte, a.ID)
	}
	if l, err = e.svc.CartelesPorIDs(e.ctx, veinte); err != nil || len(l.Carteles) != 1 {
		t.Errorf("20 ids iguales: %v %v", l, err)
	}
	// Solo lectura.
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion LIKE '%CARTEL%'"); n != 0 {
		t.Errorf("auditó %d veces", n)
	}
}

// RF-16: la venta cruzada no tiene cartel de 80 mm ni tira: viaja en el lote y cuenta como salteada.
func TestCartelesVigentes_Salteadas(t *testing.T) {
	e := nuevoEntorno(t)
	x := e.crear(e.cruzada(10000))
	y := e.crear(e.yogures("yogures"))
	l, err := e.svc.CartelesVigentes(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	vigentes := l
	if l.Salteadas != 1 || len(l.Carteles) != 2 {
		t.Fatalf("lote = %d carteles, %d salteadas; quiero 2 y 1", len(l.Carteles), l.Salteadas)
	}
	for _, c := range l.Carteles {
		sin80 := len(c.Modelos.Vertical) == 0
		if (c.OfertaID == x.ID) != sin80 {
			t.Errorf("oferta %d: modelos 80 mm = %v", c.OfertaID, c.Modelos.Vertical)
		}
		if c.OfertaID == y.ID && len(c.Modelos.Tira) != 0 {
			t.Errorf("2 x $3.500 sobre $1.900 no es dos por uno: tira = %v", c.Modelos.Tira)
		}
	}
	// Por ids se cuenta igual.
	if l, err = e.svc.CartelesPorIDs(e.ctx, []int64{x.ID, y.ID}); err != nil || l.Salteadas != 1 {
		t.Errorf("por ids: %+v %v", l, err)
	}
	// La versión de la lista cambia si cambia una de las ofertas.
	v := vigentes.Version
	mod := e.yogures("yogures")
	mod.PrecioCentavos = 340000
	if _, err := e.svc.Modificar(e.ctx, y.ID, mod); err != nil {
		t.Fatal(err)
	}
	if l2, _ := e.svc.CartelesVigentes(e.ctx); l2.Version == "" || strings.EqualFold(l2.Version, v) {
		t.Errorf("la versión de la lista no cambió: %q", l2.Version)
	}
}
