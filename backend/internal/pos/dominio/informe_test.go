// Pruebas del informe básico de ventas (T-PC1-22): RF-64, CP-42, RN-08, RF-35,
// HU-19 "Informe del día coincide con las ventas", HU-17 "Seña y envase no son ventas".
//
// API esperada en informe.go (función pura):
//
//	func ArmarInforme(d DatosInforme) (Informe, error)
//
//	DatosInforme{Zona *time.Location; Ventas []VentaInforme; Devoluciones []DevolucionInforme; Rubros map[int64]string}
//	VentaInforme{Venta Venta; Pagos []TramoDevolucion}          // pagos APROBADO, sin el vuelto
//	DevolucionInforme{FechaHora; MontoCentavos; Lineas []LineaDevolucionInforme; Tramos []TramoDevolucion}
//	    // solo devoluciones de tipo VENTA; Lineas vacío = anterior a la migración 0012
//	LineaDevolucionInforme{Tipo TipoItem; ProductoID, RubroID *int64; Descripcion;
//	    CantidadMilesimas; UnidadesPorPack int64; MontoCentavos}
//	Informe{Tickets int; VentasCentavos, DevolucionesCentavos, NetoCentavos;
//	    Dias []FilaDiaInforme; Medios []FilaMedioInforme; Productos []FilaProductoInforme; Rubros []FilaRubroInforme}
//	FilaDiaInforme{Fecha "AAAA-MM-DD"; Tickets int; VentasCentavos, DevolucionesCentavos, NetoCentavos}
//	FilaMedioInforme{Medio MedioPago; MontoCentavos}
//	FilaProductoInforme{ProductoID *int64; Nombre; CantidadMilesimas; MontoCentavos}
//	FilaRubroInforme{RubroID *int64; Nombre; MontoCentavos}
//	const MedioSenasEnvases MedioPago; NombreSinRubro; NombreDevolucionesSinDetalle
//
// El rango de fechas lo filtra el servicio; el dominio agrupa por día local.
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

var zonaInforme = time.FixedZone("America/Argentina/Buenos_Aires", -3*60*60)

var rubrosInforme = map[int64]string{1: "Almacén", 2: "Fiambrería"}

func mediodia(dia int) time.Time { return time.Date(2026, 12, dia, 15, 0, 0, 0, time.UTC) }

func itemInf(id int64, tipo dominio.TipoItem, prod, rubro int64, desc string, cant, importe int64) dominio.ItemVenta {
	it := dominio.ItemVenta{
		ID: id, Tipo: tipo, Descripcion: desc, UnidadesPorPack: 1,
		CantidadMilesimas: dinero.Milesimas(cant), ImporteCentavos: dinero.Centavos(importe),
	}
	if prod > 0 {
		it.ProductoID = ptrID(prod)
	}
	if rubro > 0 {
		it.RubroID = ptrID(rubro)
	}
	return it
}

func ajusteInf(id int64, sobre *int64, importe int64) dominio.ItemVenta {
	it := itemInf(id, dominio.ItemAjuste, 0, 0, "Ajuste", 1000, importe)
	it.ItemAjustadoID = sobre
	return it
}

func tramo(m dominio.MedioPago, monto int64) dominio.TramoDevolucion {
	return dominio.TramoDevolucion{Medio: m, MontoCentavos: dinero.Centavos(monto)}
}

// ventaInf arma una venta Confirmada; sin pagos explícitos, paga todo en efectivo.
func ventaInf(t *testing.T, fecha time.Time, items []dominio.ItemVenta, pagos ...dominio.TramoDevolucion) dominio.VentaInforme {
	t.Helper()
	v := dominio.Venta{Estado: dominio.VentaConfirmada, FechaHora: fecha, Items: items}
	if err := v.RecalcularTotales(); err != nil {
		t.Fatalf("RecalcularTotales: %v", err)
	}
	if len(pagos) == 0 {
		pagos = []dominio.TramoDevolucion{tramo(dominio.MedioEfectivo, int64(v.TotalFinalCentavos))}
	}
	return dominio.VentaInforme{Venta: v, Pagos: pagos}
}

// devolver usa ValidarDevolucion para que las líneas sean las mismas que guarda la caja.
func devolver(t *testing.T, vi dominio.VentaInforme, fecha time.Time, req dominio.PedidoDevolucion) dominio.DevolucionInforme {
	t.Helper()
	disp := map[dominio.MedioPago]dinero.Centavos{}
	for _, p := range vi.Pagos {
		disp[p.Medio] += p.MontoCentavos
	}
	req.Motivo = "Prueba"
	res, err := dominio.ValidarDevolucion(&vi.Venta, 0, disp, req)
	if err != nil {
		t.Fatalf("ValidarDevolucion: %v", err)
	}
	d := dominio.DevolucionInforme{FechaHora: fecha, MontoCentavos: res.MontoCentavos, Tramos: res.Tramos}
	porID := map[int64]dominio.ItemVenta{}
	for _, it := range vi.Venta.Items {
		porID[it.ID] = it
	}
	for _, l := range res.Items {
		it := porID[l.ItemID]
		d.Lineas = append(d.Lineas, dominio.LineaDevolucionInforme{
			Tipo: it.Tipo, ProductoID: it.ProductoID, RubroID: it.RubroID, Descripcion: it.Descripcion,
			CantidadMilesimas: l.CantidadMilesimas, UnidadesPorPack: it.UnidadesPorPack, MontoCentavos: l.MontoCentavos,
		})
	}
	return d
}

func armar(t *testing.T, ventas []dominio.VentaInforme, devs ...dominio.DevolucionInforme) dominio.Informe {
	t.Helper()
	inf, err := dominio.ArmarInforme(dominio.DatosInforme{
		Zona: zonaInforme, Ventas: ventas, Devoluciones: devs, Rubros: rubrosInforme,
	})
	if err != nil {
		t.Fatalf("ArmarInforme: %v", err)
	}
	cuadran(t, inf)
	return inf
}

// cuadran verifica que las 4 vistas den el mismo Neto (CP-42).
func cuadran(t *testing.T, inf dominio.Informe) {
	t.Helper()
	if inf.NetoCentavos != inf.VentasCentavos-inf.DevolucionesCentavos {
		t.Errorf("neto %d != ventas %d - devoluciones %d", inf.NetoCentavos, inf.VentasCentavos, inf.DevolucionesCentavos)
	}
	var dia, medio, prod, rubro, ventas, devs dinero.Centavos
	tickets := 0
	for _, f := range inf.Dias {
		dia += f.NetoCentavos
		ventas += f.VentasCentavos
		devs += f.DevolucionesCentavos
		tickets += f.Tickets
	}
	for _, f := range inf.Medios {
		medio += f.MontoCentavos
	}
	for _, f := range inf.Productos {
		prod += f.MontoCentavos
	}
	for _, f := range inf.Rubros {
		rubro += f.MontoCentavos
	}
	n := inf.NetoCentavos
	if dia != n || medio != n || prod != n || rubro != n {
		t.Errorf("vistas no cuadran: neto %d, día %d, medio %d, producto %d, rubro %d", n, dia, medio, prod, rubro)
	}
	if ventas != inf.VentasCentavos || devs != inf.DevolucionesCentavos || tickets != inf.Tickets {
		t.Errorf("Día no suma los totales: %d/%d/%d vs %d/%d/%d",
			ventas, devs, tickets, inf.VentasCentavos, inf.DevolucionesCentavos, inf.Tickets)
	}
}

func totales(t *testing.T, inf dominio.Informe, tickets int, ventas, devs dinero.Centavos) {
	t.Helper()
	if inf.Tickets != tickets || inf.VentasCentavos != ventas || inf.DevolucionesCentavos != devs {
		t.Errorf("tickets/ventas/devoluciones = %d/%d/%d, want %d/%d/%d",
			inf.Tickets, inf.VentasCentavos, inf.DevolucionesCentavos, tickets, ventas, devs)
	}
}

func mediosDe(inf dominio.Informe) map[dominio.MedioPago]dinero.Centavos {
	m := map[dominio.MedioPago]dinero.Centavos{}
	for _, f := range inf.Medios {
		m[f.Medio] += f.MontoCentavos
	}
	return m
}

func productoDe(t *testing.T, inf dominio.Informe, nombre string, cant dinero.Milesimas, monto dinero.Centavos) {
	t.Helper()
	n := 0
	for _, f := range inf.Productos {
		if f.Nombre != nombre {
			continue
		}
		n++
		if f.CantidadMilesimas != cant || f.MontoCentavos != monto {
			t.Errorf("producto %q = %d / %d, want %d / %d", nombre, f.CantidadMilesimas, f.MontoCentavos, cant, monto)
		}
	}
	if n != 1 {
		t.Errorf("producto %q aparece %d veces en %+v", nombre, n, inf.Productos)
	}
}

func rubrosDe(inf dominio.Informe) map[string]dinero.Centavos {
	m := map[string]dinero.Centavos{}
	for _, f := range inf.Rubros {
		m[f.Nombre] += f.MontoCentavos
	}
	return m
}

func mismoMapa[K comparable](t *testing.T, que string, got, want map[K]dinero.Centavos) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("%s = %v, want %v", que, got, want)
		return
	}
	for k, v := range want {
		if g, ok := got[k]; !ok || g != v {
			t.Errorf("%s = %v, want %v", que, got, want)
			return
		}
	}
}

// RF-64 CP-42 @PC-1 HU-19 "Informe del día coincide con las ventas".
func TestInforme_DiaCon59VentasYUnaDevolucion_CP42(t *testing.T) {
	var ventas []dominio.VentaInforme
	for range 59 {
		ventas = append(ventas, ventaInf(t, mediodia(7), []dominio.ItemVenta{
			itemInf(1, dominio.ItemProducto, 10, 1, "Coca Cola", 1000, 300000),
		}))
	}
	dev := devolver(t, ventas[0], mediodia(7), dominio.PedidoDevolucion{Total: true})
	// La venta devuelta por completo queda Anulada y sigue contando como venta.
	ventas[0].Venta.Estado = dominio.VentaAnulada

	inf := armar(t, ventas, dev)
	totales(t, inf, 59, 59*300000, 300000)
	mismoMapa(t, "medios", mediosDe(inf), map[dominio.MedioPago]dinero.Centavos{dominio.MedioEfectivo: 58 * 300000})
	productoDe(t, inf, "Coca Cola", 58000, 58*300000)
	mismoMapa(t, "rubros", rubrosDe(inf), map[string]dinero.Centavos{"Almacén": 58 * 300000})
	if len(inf.Dias) != 1 || inf.Dias[0].Fecha != "2026-12-07" {
		t.Errorf("días = %+v", inf.Dias)
	}
}

// RF-64: solo cuentan Confirmada, DevueltaParcial y Anulada.
func TestInforme_EstadosDeVenta_RF64(t *testing.T) {
	casos := []struct {
		estado dominio.EstadoVenta
		cuenta bool
	}{
		{dominio.VentaConfirmada, true},
		{dominio.VentaDevueltaParcial, true},
		{dominio.VentaAnulada, true},
		{dominio.VentaEnCurso, false},
		{dominio.VentaPausada, false},
		{dominio.VentaCancelada, false},
		{dominio.VentaEsperandoPago, false},
	}
	for _, c := range casos {
		t.Run(string(c.estado), func(t *testing.T) {
			vi := ventaInf(t, mediodia(7), []dominio.ItemVenta{itemInf(1, dominio.ItemProducto, 10, 1, "Coca Cola", 1000, 300000)})
			vi.Venta.Estado = c.estado
			inf := armar(t, []dominio.VentaInforme{vi})
			if c.cuenta {
				totales(t, inf, 1, 300000, 0)
				return
			}
			totales(t, inf, 0, 0, 0)
			if len(inf.Dias)+len(inf.Medios)+len(inf.Productos)+len(inf.Rubros) != 0 {
				t.Errorf("no tiene que haber filas: %+v", inf)
			}
		})
	}
}

// RF-64: el día es el de Buenos Aires; la devolución resta el día en que se hace.
func TestInforme_BordeDeDiaYDevolucionPosterior_RF64(t *testing.T) {
	items := func() []dominio.ItemVenta {
		return []dominio.ItemVenta{itemInf(1, dominio.ItemProducto, 10, 1, "Coca Cola", 1000, 300000)}
	}
	antes := ventaInf(t, time.Date(2026, 12, 8, 2, 59, 59, 999e6, time.UTC), items()) // 07/12 23:59 local
	despues := ventaInf(t, time.Date(2026, 12, 8, 3, 0, 0, 0, time.UTC), items())     // 08/12 00:00 local
	dev := devolver(t, antes, mediodia(9), dominio.PedidoDevolucion{Total: true})

	inf := armar(t, []dominio.VentaInforme{despues, antes}, dev)
	want := []dominio.FilaDiaInforme{
		{Fecha: "2026-12-07", Tickets: 1, VentasCentavos: 300000, NetoCentavos: 300000},
		{Fecha: "2026-12-08", Tickets: 1, VentasCentavos: 300000, NetoCentavos: 300000},
		{Fecha: "2026-12-09", DevolucionesCentavos: 300000, NetoCentavos: -300000},
	}
	if len(inf.Dias) != len(want) {
		t.Fatalf("días = %+v, want %+v", inf.Dias, want)
	}
	for i := range want {
		if inf.Dias[i] != want[i] {
			t.Errorf("día %d = %+v, want %+v", i, inf.Dias[i], want[i])
		}
	}
}

// RF-64 CP-42: total por medio = pagos menos reintegros; el fiado es un medio.
func TestInforme_PagoMixtoYFiado_CP42(t *testing.T) {
	mixta := ventaInf(t, mediodia(7),
		[]dominio.ItemVenta{itemInf(1, dominio.ItemProducto, 10, 1, "Coca Cola", 2000, 600000)},
		tramo(dominio.MedioEfectivo, 200000), tramo(dominio.MedioFiado, 400000))
	dev := devolver(t, mixta, mediodia(7), dominio.PedidoDevolucion{
		Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 1, CantidadMilesimas: 1000}},
		Tramos: []dominio.TramoDevolucion{tramo(dominio.MedioFiado, 300000)},
	})
	mixta.Venta.Estado = dominio.VentaDevueltaParcial

	inf := armar(t, []dominio.VentaInforme{mixta}, dev)
	totales(t, inf, 1, 600000, 300000)
	mismoMapa(t, "medios", mediosDe(inf), map[dominio.MedioPago]dinero.Centavos{
		dominio.MedioEfectivo: 200000, dominio.MedioFiado: 100000,
	})
}

// RF-64 RN-08 CP-42: producto y rubro van con el ajuste prorrateado y suman exacto.
func TestInforme_ProrrateoDeAjustes_RN08(t *testing.T) {
	// Tres líneas de $100: -$10 propio en la primera y -$1,00 global (resto a la mayor).
	vi := ventaInf(t, mediodia(7), []dominio.ItemVenta{
		itemInf(1, dominio.ItemProducto, 10, 1, "Coca Cola", 1000, 10000),
		itemInf(2, dominio.ItemProducto, 11, 1, "Fideos", 1000, 10000),
		itemInf(3, dominio.ItemProducto, 12, 2, "Salame", 1000, 10000),
		ajusteInf(4, ptrID(1), -1000),
		ajusteInf(5, nil, -100),
	})
	inf := armar(t, []dominio.VentaInforme{vi})
	totales(t, inf, 1, 28900, 0)

	// Pesos 9000/10000/10000: partes truncadas -31/-34/-34 y el resto (-1) a Fideos.
	productoDe(t, inf, "Coca Cola", 1000, 8969)
	productoDe(t, inf, "Fideos", 1000, 9965)
	productoDe(t, inf, "Salame", 1000, 9966)
	mismoMapa(t, "rubros", rubrosDe(inf), map[string]dinero.Centavos{"Almacén": 18934, "Fiambrería": 9966})

	// Devolver una línea resta exactamente lo prorrateado.
	dev := devolver(t, vi, mediodia(7), dominio.PedidoDevolucion{
		Items: []dominio.ItemDevolucionSolicitado{{ItemID: 2, CantidadMilesimas: 1000}},
	})
	inf = armar(t, []dominio.VentaInforme{vi}, dev)
	totales(t, inf, 1, 28900, 9965)
	productoDe(t, inf, "Fideos", 0, 0)
}

// RF-64: pesables en milésimas, packs en unidades, genéricos y "Sin rubro";
// líneas suprimidas (cantidad 0) no figuran.
func TestInforme_PesablesPacksYSinRubro_RF64(t *testing.T) {
	pack := itemInf(2, dominio.ItemProducto, 10, 1, "Coca Cola", 2000, 3000000)
	pack.UnidadesPorPack = 6
	a := ventaInf(t, mediodia(7), []dominio.ItemVenta{
		itemInf(1, dominio.ItemPesable, 20, 2, "Jamón cocido", 350, 420000),
		pack,
		itemInf(3, dominio.ItemGenerico, 30, 0, "Varios", 1000, 50000),
		itemInf(4, dominio.ItemProducto, 11, 1, "Fideos", 0, 0),
	})
	b := ventaInf(t, mediodia(7), []dominio.ItemVenta{
		itemInf(1, dominio.ItemPesable, 20, 2, "Jamón cocido", 150, 180000),
		itemInf(2, dominio.ItemProducto, 10, 1, "Coca Cola", 1000, 300000),
	})
	devPack := devolver(t, a, mediodia(7), dominio.PedidoDevolucion{
		Items: []dominio.ItemDevolucionSolicitado{{ItemID: 2, CantidadMilesimas: 1000}},
	})

	inf := armar(t, []dominio.VentaInforme{a, b}, devPack)
	productoDe(t, inf, "Jamón cocido", 500, 600000)
	productoDe(t, inf, "Coca Cola", 7000, 1800000) // 12 + 1 - 6 unidades
	productoDe(t, inf, "Varios", 1000, 50000)
	if len(inf.Productos) != 3 {
		t.Errorf("productos = %+v", inf.Productos)
	}
	mismoMapa(t, "rubros", rubrosDe(inf), map[string]dinero.Centavos{
		"Almacén": 1800000, "Fiambrería": 600000, dominio.NombreSinRubro: 50000,
	})
}

// RF-64: devoluciones sin líneas (anteriores a 0012) van en un renglón aparte.
func TestInforme_DevolucionSinDetalle_RF64(t *testing.T) {
	vi := ventaInf(t, mediodia(7), []dominio.ItemVenta{itemInf(1, dominio.ItemProducto, 10, 1, "Coca Cola", 1000, 300000)})
	vieja := dominio.DevolucionInforme{
		FechaHora: mediodia(7), MontoCentavos: 100000,
		Tramos: []dominio.TramoDevolucion{tramo(dominio.MedioEfectivo, 100000)},
	}
	inf := armar(t, []dominio.VentaInforme{vi}, vieja)
	totales(t, inf, 1, 300000, 100000)
	productoDe(t, inf, "Coca Cola", 1000, 300000)
	productoDe(t, inf, dominio.NombreDevolucionesSinDetalle, 0, -100000)
	mismoMapa(t, "rubros", rubrosDe(inf), map[string]dinero.Centavos{
		"Almacén": 300000, dominio.NombreDevolucionesSinDetalle: -100000,
	})
}

// RF-35 RF-64 @PC-1 HU-17 "Seña y envase no son ventas".
func TestInforme_SenaYEnvaseNoSonVentas_RF35(t *testing.T) {
	// Seña $5.000 y envase $1.000 cobrados solos: no hay ventas.
	solo := ventaInf(t, mediodia(7), []dominio.ItemVenta{
		itemInf(1, dominio.ItemSena, 0, 0, "Seña", 1000, 500000),
		itemInf(2, dominio.ItemEnvase, 0, 0, "Envase retornable", 1000, 100000),
	})
	inf := armar(t, []dominio.VentaInforme{solo})
	totales(t, inf, 0, 0, 0)
	if len(inf.Productos) != 0 || len(inf.Rubros) != 0 {
		t.Errorf("seña/envase no van en producto ni rubro: %+v %+v", inf.Productos, inf.Rubros)
	}
	mismoMapa(t, "medios", mediosDe(inf), map[dominio.MedioPago]dinero.Centavos{
		dominio.MedioEfectivo: 600000, dominio.MedioSenasEnvases: -600000,
	})

	// En un ticket con mercadería, la devolución total tampoco resta la seña.
	mixta := ventaInf(t, mediodia(7), []dominio.ItemVenta{
		itemInf(1, dominio.ItemProducto, 10, 1, "Coca Cola", 1000, 300000),
		itemInf(2, dominio.ItemSena, 0, 0, "Seña", 1000, 500000),
	})
	inf = armar(t, []dominio.VentaInforme{mixta})
	totales(t, inf, 1, 300000, 0)
	mismoMapa(t, "medios", mediosDe(inf), map[dominio.MedioPago]dinero.Centavos{
		dominio.MedioEfectivo: 800000, dominio.MedioSenasEnvases: -500000,
	})

	dev := devolver(t, mixta, mediodia(7), dominio.PedidoDevolucion{Total: true})
	inf = armar(t, []dominio.VentaInforme{mixta}, dev)
	totales(t, inf, 1, 300000, 300000)
	// Seña cobrada y devuelta: el renglón queda en 0 y no se muestra.
	for medio, monto := range mediosDe(inf) {
		if monto != 0 || medio == dominio.MedioSenasEnvases {
			t.Errorf("medio %s = %d", medio, monto)
		}
	}
}
