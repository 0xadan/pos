// RF-85 a, RF-85 b, RN-17, RN-25 @PC-5 HU-11 (T-PC5-12, tanda 2): lo que `pos` le da a `ofertas` para combos sugeridos y
// resultado de ofertas. SQLite temporal, reloj falso, ofertas y catálogo reales (arnés de ofertas_test.go). Sin red.
//
// API que dev-backend tiene que crear (nombres definidos por qa-pruebas a partir del plan; ajustar acá solo con aviso):
//
//	pos/servicio (ofertas_analisis.go):
//	  type TicketProductos struct { VentaID int64; ProductoIDs []int64 }   // productos distintos del ticket, ids ascendentes
//	  func (s *Servicio) ProductosPorTicket(ctx, desde, hasta time.Time) ([]TicketProductos, error)   // [desde, hasta), por venta_id asc
//	  func (s *Servicio) RentabilidadOferta(ctx, ofertaID int64, disparadores []int64, margenMinimoPB dinero.PuntosBasicos) (dominio.RentabilidadOferta, error)
//	    // toma los venta_id con item_venta.oferta_id = ofertaID, carga Repositorio.DatosRentabilidadVentas(ctx, q, ids) y arma
//	    // dominio.ArmarRentabilidadOferta; NUNCA llama a las lecturas por fechas del Repositorio (VentasRentabilidad, DatosRentabilidadSinVentas).
//	  Repositorio suma: VentasDeOferta(ctx, q, ofertaID) ([]int64, error) y DatosRentabilidadVentas(ctx, q, ids []int64) (dominio.DatosRentabilidad, error).
package servicio_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	catdominio "pos/backend/internal/catalogo/dominio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posusuarios "pos/backend/internal/pos/adaptadores/usuarios"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

type itemSembrado struct {
	producto  int64
	tipo      string // "" = PRODUCTO
	cantidad  int64  // milésimas; 0 = 1000
	devuelto  int64
	importe   int64
	costoUnit int64
	suprimida bool // cantidad 0, como una línea suprimida del ticket
}

// sembrarVenta inserta una venta con sus líneas por SQL (ventas de hace meses, estados que la caja no deja armar).
func (e *entornoCobro) sembrarVenta(numero int, fecha time.Time, estado string, items ...itemSembrado) int64 {
	e.t.Helper()
	var turno int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT id FROM caja_turno LIMIT 1`).Scan(&turno); err != nil {
		e.t.Fatal(err)
	}
	f := db.Fecha(fecha)
	var bruto int64
	for _, it := range items {
		bruto += it.importe
	}
	r, err := e.base.Escritor().ExecContext(e.t.Context(), `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
		total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at) VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?, 0, ?)`,
		numero, turno, e.dueno, cajaPC.ID, f, bruto, bruto, estado, f)
	if err != nil {
		e.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	for _, it := range items {
		tipo, cant := it.tipo, it.cantidad
		if tipo == "" {
			tipo = "PRODUCTO"
		}
		if cant == 0 && !it.suprimida {
			cant = 1000
		}
		if _, err := e.base.Escritor().ExecContext(e.t.Context(), `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion, cantidad_milesimas,
			unidades_por_pack, precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			SELECT ?, p.id, c.rubro_id, ?, p.nombre, ?, 1, ?, ?, ?, 0, ?, ? FROM producto p JOIN categoria c ON c.id = p.categoria_id WHERE p.id = ?`,
			id, tipo, cant, it.importe, it.importe, it.costoUnit, it.devuelto, f, it.producto); err != nil {
			e.t.Fatalf("item de la venta %d: %v", id, err)
		}
	}
	return id
}

// RF-85 a @PC-5 HU-11: lo que entra al análisis de combos. Afuera: fuera del rango de 90 días, anulada, en curso, pesable,
// genérico, producto dado de baja, AJUSTE, línea devuelta del todo o suprimida (cantidad 0).
func TestProductosPorTicket_Filtros(t *testing.T) {
	e := nuevoEntornoCobro(t)
	a := e.prepararProducto("Hamburguesa", 170_000, "7790387000019").ID
	b := e.prepararProducto("Pan", 102_000, "7790387000026").ID
	queso := e.prepararProducto("Queso", 90_000, "7790387000064").ID
	baja := e.prepararProducto("Descontinuado", 50_000, "7790387000033").ID
	kg := dinero.Centavos(1_200_000)
	plu := int64(101)
	pes, err := e.cat.CrearProducto(conCaja(t), catdominio.DatosProducto{Nombre: "Cheddar", CategoriaID: e.categoriaGeneral(), Tipo: catdominio.TipoPesable,
		PLU: &plu, CostoCentavos: 800_000, PrecioKgCentavos: &kg})
	if err != nil {
		t.Fatal(err)
	}
	hoy := fechaRef
	v1 := e.sembrarVenta(1, hoy.Add(-2*time.Hour), "Confirmada",
		itemSembrado{producto: a, importe: 170_000}, itemSembrado{producto: b, importe: 102_000},
		itemSembrado{producto: pes.ID, tipo: "PESABLE", cantidad: 100, importe: 120_000},
		itemSembrado{producto: baja, importe: 50_000}, itemSembrado{producto: a, tipo: "GENERICO", importe: 1_000},
		itemSembrado{producto: a, tipo: "AJUSTE", importe: 0, cantidad: 1000})
	e.sembrarVenta(2, hoy.AddDate(0, 0, -100), "Confirmada", itemSembrado{producto: a, importe: 170_000}, itemSembrado{producto: b, importe: 102_000})
	e.sembrarVenta(3, hoy.Add(-time.Hour), "Anulada", itemSembrado{producto: a, importe: 170_000}, itemSembrado{producto: b, importe: 102_000})
	e.sembrarVenta(4, hoy.Add(-time.Minute), "EnCurso", itemSembrado{producto: a, importe: 170_000}, itemSembrado{producto: b, importe: 102_000})
	v5 := e.sembrarVenta(5, hoy.Add(-3*time.Hour), "DevueltaParcial", itemSembrado{producto: a, importe: 170_000},
		itemSembrado{producto: b, importe: 102_000, devuelto: 1000}, itemSembrado{producto: queso, importe: 90_000, suprimida: true})
	if err := e.cat.BajaProducto(conCaja(t), baja); err != nil {
		t.Fatal(err)
	}

	desde, hasta := hoy.AddDate(0, 0, -89), hoy.AddDate(0, 0, 1)
	ts, err := e.pos.ProductosPorTicket(conCaja(t), desde, hasta)
	if err != nil {
		t.Fatal(err)
	}
	if len(ts) != 2 || ts[0].VentaID != v1 || ts[1].VentaID != v5 {
		t.Fatalf("tickets = %+v; quiero solo las ventas %d y %d", ts, v1, v5)
	}
	if !slices.Equal(ts[0].ProductoIDs, []int64{a, b}) {
		t.Errorf("venta %d: productos = %v; quiero [%d %d] (sin pesable, genérico, baja ni AJUSTE)", v1, ts[0].ProductoIDs, a, b)
	}
	if !slices.Equal(ts[1].ProductoIDs, []int64{a}) {
		t.Errorf("venta %d: productos = %v; quiero [%d] (el pan está devuelto del todo)", v5, ts[1].ProductoIDs, a)
	}
	// El rango es [desde, hasta): una venta justo en `hasta` queda afuera.
	if ts, err = e.pos.ProductosPorTicket(conCaja(t), desde, hoy.Add(-2*time.Hour)); err != nil || len(ts) != 1 || ts[0].VentaID != v5 {
		t.Errorf("con hasta = fecha de la venta %d: %+v, %v; quiero solo la %d", v1, ts, err, v5)
	}
}

// vendeYogures vende 2 yogures con la oferta «2 Yogures a $3.500» (costo $950 c/u) y devuelve la oferta, la venta y el producto.
func vendeYogures(t *testing.T, e *entornoCobro) (ofertaID int64, venta dominio.Venta, yogur int64) {
	t.Helper()
	y := e.prepararProducto("Yogur", 190_000, "7790387000040")
	svc := cablearOfertas(t, e, e.pos)
	o, err := svc.Crear(ctxDueno(e), yogures2x3500(y.ID))
	if err != nil {
		t.Fatal(err)
	}
	e.escanear("7790387000040", 2)
	venta = e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 350_000, EfectivoRecibidoCentavos: cent(350_000)}).Venta
	return o.ID, venta, y.ID
}

// RF-85 b, RN-17: el resultado sale de lo vendido con la oferta; una devolución posterior (hasta ahora) la resta.
func TestRentabilidadOferta_VentasYDevolucionPosterior(t *testing.T) {
	e := nuevoEntornoCobro(t)
	oferta, venta, _ := vendeYogures(t, e)
	e.pos.ConComisiones(&comisionesFalsas{}, dominio.ConfigRentabilidadPorDefecto())
	r, err := e.pos.RentabilidadOferta(conCaja(t), oferta, nil, 1500)
	if err != nil {
		t.Fatal(err)
	}
	// 2 × $1.900 − $300 de la oferta = $3.500; costo 2 × $950.
	if r.VentasAsociadas != 1 || r.Oferta.MontoCentavos != 350_000 || r.Oferta.CostoCentavos != 190_000 || r.Oferta.GananciaCentavos != 160_000 {
		t.Fatalf("oferta = %+v (ventas %d); quiero 350.000 / 190.000 / 160.000", r.Oferta, r.VentasAsociadas)
	}
	if r.Conjunto.MargenRequeridoCentavos != 28_500 || !r.Conjunto.CumplePiso { // ⌈190.000 × 15 %⌉
		t.Fatalf("conjunto = %+v; quiero requerido 28.500 y cumple", r.Conjunto)
	}

	e.reloj.Avanzar(24 * time.Hour) // devolución en otro día: igual se descuenta (sin rango de fechas)
	if _, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{VentaID: venta.ID, Motivo: "Vencido", Total: true,
		PIN: registro.Secreto(pinDuenoPrueba)}); err != nil {
		t.Fatal(err)
	}
	r, err = e.pos.RentabilidadOferta(conCaja(t), oferta, nil, 1500)
	if err != nil {
		t.Fatal(err)
	}
	if r.VentasAsociadas != 0 || r.Oferta.MontoCentavos != 0 || r.Oferta.CostoCentavos != 0 || r.Oferta.GananciaCentavos != 0 {
		t.Fatalf("tras devolver todo: %+v (ventas %d); quiero ceros", r.Oferta, r.VentasAsociadas)
	}
}

// RF-85 b: una venta ajena del mismo día no suma, y las ventas de otra oferta tampoco.
func TestRentabilidadOferta_SoloVentasDeLaOferta(t *testing.T) {
	e := nuevoEntornoCobro(t)
	oferta, _, _ := vendeYogures(t, e)
	e.prepararProducto("Yerba", 100_000, "7790387000057")
	e.escanear("7790387000057", 1)
	e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 100_000, EfectivoRecibidoCentavos: cent(100_000)})
	e.pos.ConComisiones(&comisionesFalsas{}, dominio.ConfigRentabilidadPorDefecto())
	r, err := e.pos.RentabilidadOferta(conCaja(t), oferta, nil, 1500)
	if err != nil {
		t.Fatal(err)
	}
	if r.VentasAsociadas != 1 || r.Oferta.MontoCentavos != 350_000 {
		t.Fatalf("la venta ajena sumó: %+v (ventas %d)", r.Oferta, r.VentasAsociadas)
	}
	if r, err = e.pos.RentabilidadOferta(conCaja(t), oferta+99, nil, 1500); err != nil || r.VentasAsociadas != 0 || r.Oferta.MontoCentavos != 0 || !r.Conjunto.CumplePiso {
		t.Fatalf("oferta sin ventas: %+v, %v", r, err)
	}
}

// repoSinRango delega todo en el repositorio real salvo la lectura por rango de fechas, que no se tiene que usar.
type repoSinRango struct {
	*possqlite.Repositorio
	llamadasRango int
}

func (r *repoSinRango) DatosRentabilidadSinVentas(context.Context, db.Ejecutor, time.Time, time.Time) (dominio.DatosRentabilidad, error) {
	r.llamadasRango++
	return dominio.DatosRentabilidad{}, errors.New("la lectura por fechas no se usa para el resultado de una oferta")
}

func (r *repoSinRango) VentasRentabilidad(context.Context, db.Ejecutor, time.Time, time.Time) ([]dominio.VentaRentabilidad, error) {
	r.llamadasRango++
	return nil, errors.New("la lectura por fechas no se usa para el resultado de una oferta")
}

// RF-85 b: la ventana es única (por oferta_id), sin rango de fechas.
func TestRentabilidadOferta_NoUsaRangoDeFechas(t *testing.T) {
	e := nuevoEntornoCobro(t)
	oferta, _, _ := vendeYogures(t, e)
	repo := &repoSinRango{Repositorio: possqlite.NuevoRepositorio(e.base)}
	adaptador := poscont.Nuevo(e.cont)
	pos := servicio.NuevoCompleto(e.base, repo, adaptador, poscat.Nuevo(e.cat), adaptador, adaptador, posusuarios.Nuevo(e.usu),
		e.outbox, e.reloj, e.aud, true, true, "preguntar", "no_imprimir")
	pos.ConComisiones(&comisionesFalsas{}, dominio.ConfigRentabilidadPorDefecto())
	e.reloj.Avanzar(200 * 24 * time.Hour) // mucho después: igual la venta es de la oferta
	r, err := pos.RentabilidadOferta(conCaja(t), oferta, nil, 1500)
	if err != nil || repo.llamadasRango != 0 || r.Oferta.MontoCentavos != 350_000 {
		t.Fatalf("resultado = %+v, %v; llamadas al rango = %d; quiero 350.000 y 0 llamadas", r.Oferta, err, repo.llamadasRango)
	}
}

// RF-85 b (T-NUE-32): lo vendido y lo ganado con ofertas, sin contar las devoluciones.
func TestVendidoYGananciaDeOfertas(t *testing.T) {
	e := nuevoEntornoCobro(t)
	oferta, venta, prod := vendeYogures(t, e)
	e.pos.ConComisiones(&comisionesFalsas{}, dominio.ConfigRentabilidadPorDefecto())
	ayer, manana := e.reloj.Ahora().Add(-24*time.Hour), e.reloj.Ahora().Add(24*time.Hour)
	v, err := e.pos.VendidoPorOferta(conCaja(t))
	if err != nil || v[oferta] != 2000 {
		t.Fatalf("vendido por oferta = %v, %v; quiero 2000", v, err)
	}
	if n, err := e.pos.VendidoDeProducto(conCaja(t), prod, ayer, manana); err != nil || n != 2000 {
		t.Fatalf("vendido del producto = %d, %v", n, err)
	}
	g, _, err := e.pos.GananciaDeOfertas(conCaja(t), ayer, manana)
	if err != nil || g != 160_000 {
		t.Fatalf("ganancia = %d, %v; quiero 160.000", g, err)
	}
	if _, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{VentaID: venta.ID, Motivo: "Vencido", Total: true,
		PIN: registro.Secreto(pinDuenoPrueba)}); err != nil {
		t.Fatal(err)
	}
	v, _ = e.pos.VendidoPorOferta(conCaja(t))
	g, _, _ = e.pos.GananciaDeOfertas(conCaja(t), ayer, manana)
	if v[oferta] != 0 || g != 0 {
		t.Fatalf("tras devolver todo: vendido %d, ganancia %d", v[oferta], g)
	}
}
