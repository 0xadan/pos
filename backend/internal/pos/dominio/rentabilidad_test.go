package dominio

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/shared/dinero"
)

var t0 = time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)

func ptr[T any](v T) *T { return &v }

func ventaRent(items []ItemVenta, pagos ...PagoRentabilidad) VentaRentabilidad {
	return VentaRentabilidad{Venta: Venta{ID: 1, Estado: VentaConfirmada, FechaHora: t0, Items: items}, Pagos: pagos}
}

func itemRent(id, prod int64, importe, costoUnit dinero.Centavos, est bool) ItemVenta {
	return ItemVenta{ID: id, ProductoID: ptr(prod), RubroID: ptr(int64(1)), Tipo: ItemProducto, Descripcion: "P",
		CantidadMilesimas: 1000, UnidadesPorPack: 1, PrecioUnitarioCentavos: importe, ImporteCentavos: importe,
		CostoUnitarioCentavos: costoUnit, CostoEstimado: est}
}

func tarifa(id, cuenta int64, medio MedioPago, cuotas *int, pb dinero.PuntosBasicos, desde time.Time) TarifaComision {
	return TarifaComision{ID: id, CuentaCobroID: cuenta, Medio: medio, Cuotas: cuotas, PB: pb, VigenteDesde: desde}
}

func base(v ...VentaRentabilidad) DatosRentabilidad {
	return DatosRentabilidad{Zona: time.UTC, Ventas: v, Rubros: map[int64]string{1: "Almacén"}, Margenes: map[int64]dinero.PuntosBasicos{},
		Cuentas: map[int64]string{7: "Caja QR"},
		Tarifas: []TarifaComision{tarifa(1, 7, MedioQR, nil, 99, t0.AddDate(-1, 0, 0))}}
}

// RF-22, RN-26: yerba $10.000, costo $7.000, QR 0,99 % → ganancia 3.000, neta 2.901, estimada.
func TestRentabilidad_YerbaQR99(t *testing.T) {
	cta := ptr(int64(7))
	d := base(ventaRent([]ItemVenta{itemRent(1, 10, 1_000_000, 700_000, false)},
		PagoRentabilidad{Medio: MedioQR, CuentaCobroID: cta, MontoCentavos: 1_000_000, Fecha: t0}))
	r, err := ArmarRentabilidad(d)
	if err != nil {
		t.Fatal(err)
	}
	p := r.Productos[0]
	if p.GananciaCentavos != 300_000 || p.ComisionCentavos != 9_900 || p.NetaCentavos != 290_100 || !p.ComisionEstimada || p.GananciaEstimada {
		t.Fatalf("fila inesperada: %+v", p)
	}
	if r.Totales.NetaCentavos != 290_100 || r.Rubros[0].NetaCentavos != 290_100 {
		t.Fatalf("totales: %+v", r.Totales)
	}
}

// CP-66: pago mixto; la comisión se reparte exacta y un pago con dato real queda «real».
func TestRentabilidad_CP66_Mixta(t *testing.T) {
	cta := ptr(int64(7))
	d := base(ventaRent([]ItemVenta{itemRent(1, 10, 100_001, 50_000, false), itemRent(2, 11, 200_003, 100_000, false)},
		PagoRentabilidad{Medio: MedioEfectivo, MontoCentavos: 100_000, Fecha: t0},
		PagoRentabilidad{Medio: MedioQR, CuentaCobroID: cta, MontoCentavos: 200_004, Fecha: t0}))
	r, err := ArmarRentabilidad(d)
	if err != nil {
		t.Fatal(err)
	}
	// 200.004 × 0,99 % = 1.980,04 → $19,80 de comisión, repartida 659 + 1.321 (resto a la línea de mayor importe).
	if r.Totales.ComisionCentavos != 1_980 {
		t.Fatalf("Σ partes = %d, quiero 1980", r.Totales.ComisionCentavos)
	}
	porNombre := map[int64]dinero.Centavos{}
	for _, p := range r.Productos {
		porNombre[*p.ProductoID] = p.ComisionCentavos
	}
	if porNombre[10] != 659 || porNombre[11] != 1_321 {
		t.Fatalf("reparto = %v, quiero 659 y 1321", porNombre)
	}
	d.Ventas[0].Pagos[1].ComisionReal = ptr(dinero.Centavos(1_500))
	r, _ = ArmarRentabilidad(d)
	if r.Totales.ComisionCentavos != 1_500 || r.Totales.ComisionEstimada {
		t.Fatalf("real: %+v", r.Totales)
	}
}

func TestRentabilidad_ExcluyeSenaEnvase(t *testing.T) {
	sena := ItemVenta{ID: 3, Tipo: ItemSena, CantidadMilesimas: 1000, ImporteCentavos: 50_000, Descripcion: "Seña"}
	r, err := ArmarRentabilidad(base(ventaRent([]ItemVenta{itemRent(1, 10, 1_000, 600, false), sena})))
	if err != nil || r.Totales.MontoCentavos != 1_000 {
		t.Fatalf("%v %+v", err, r.Totales)
	}
}

func TestRentabilidad_SinTarifaAvisaYCero(t *testing.T) {
	d := base(ventaRent([]ItemVenta{itemRent(1, 10, 1_000, 600, false)},
		PagoRentabilidad{Medio: MedioTransferencia, CuentaCobroID: ptr(int64(7)), MontoCentavos: 1_000, Fecha: t0}))
	r, _ := ArmarRentabilidad(d)
	if r.Totales.ComisionCentavos != 0 || len(r.Avisos) != 1 ||
		r.Avisos[0].Mensaje != "La cuenta «Caja QR» no tiene comisión de Transferencia cargada: se toma como cero." {
		t.Fatalf("%+v", r.Avisos)
	}
}

func TestRentabilidad_PagosAntesDePrimeraVigenciaAvisa(t *testing.T) {
	d := base(ventaRent([]ItemVenta{itemRent(1, 10, 1_000, 600, false)},
		PagoRentabilidad{Medio: MedioQR, CuentaCobroID: ptr(int64(7)), MontoCentavos: 1_000, Fecha: t0.AddDate(-2, 0, 0)}))
	r, _ := ArmarRentabilidad(d)
	if len(r.Avisos) != 1 || r.Avisos[0].Mensaje != "La cuenta «Caja QR» tiene pagos de QR anteriores a su primera comisión: se toman como cero." {
		t.Fatalf("%+v", r.Avisos)
	}
}

func TestRentabilidad_GenericoMargenEstimado(t *testing.T) {
	d := base(ventaRent([]ItemVenta{itemRent(1, 10, 130_000, 0, true)}))
	d.Margenes[10] = 3000
	r, _ := ArmarRentabilidad(d)
	if r.Productos[0].CostoCentavos != 100_000 || !r.Productos[0].GananciaEstimada || r.Productos[0].GananciaCentavos != 30_000 {
		t.Fatalf("%+v", r.Productos[0])
	}
}

func TestRentabilidad_DevolucionRestaCostoYComision(t *testing.T) {
	cta := ptr(int64(7))
	pago := PagoRentabilidad{Medio: MedioQR, CuentaCobroID: cta, MontoCentavos: 1_000_000, Fecha: t0}
	d := base(ventaRent([]ItemVenta{itemRent(1, 10, 1_000_000, 700_000, false)}, pago))
	d.Devoluciones = []DevolucionRentabilidad{{FechaHora: t0, MontoCentavos: 500_000, PagosVenta: []PagoRentabilidad{pago},
		Tramos: []TramoDevolucion{{Medio: MedioQR, MontoCentavos: 500_000}},
		Lineas: []LineaDevolucionRentabilidad{{LineaDevolucionInforme: LineaDevolucionInforme{Tipo: ItemProducto, ProductoID: ptr(int64(10)), RubroID: ptr(int64(1)),
			Descripcion: "P", CantidadMilesimas: 500, UnidadesPorPack: 1, MontoCentavos: 500_000}, CostoUnitarioCentavos: 700_000}}}}
	r, err := ArmarRentabilidad(d)
	if err != nil {
		t.Fatal(err)
	}
	p := r.Productos[0]
	if p.MontoCentavos != 500_000 || p.CostoCentavos != 350_000 || p.ComisionCentavos != 4_950 || p.NetaCentavos != 145_050 {
		t.Fatalf("%+v", p)
	}
	// devuelta entera: netea a cero
	d.Devoluciones[0].MontoCentavos = 1_000_000
	d.Devoluciones[0].Tramos[0].MontoCentavos = 1_000_000
	d.Devoluciones[0].Lineas[0].MontoCentavos, d.Devoluciones[0].Lineas[0].CantidadMilesimas = 1_000_000, 1000
	r, _ = ArmarRentabilidad(d)
	if r.Totales.MontoCentavos != 0 || r.Totales.NetaCentavos != 0 || r.Totales.ComisionCentavos != 0 {
		t.Fatalf("%+v", r.Totales)
	}
}

func TestRentabilidad_AparteCCyCobrosRecibidos(t *testing.T) {
	d := base()
	d.PagosCC = []PagoRentabilidad{{Medio: MedioQR, CuentaCobroID: ptr(int64(7)), MontoCentavos: 100_000, Fecha: t0}}
	d.CobrosRecibidos = []CobroRecibidoRentabilidad{
		{Tipo: "OTRO_INGRESO", CuentaCobroID: 7, MontoCentavos: 200_000, Fecha: t0},
		{Tipo: "TRANSFERENCIA_CVU", CuentaCobroID: 7, MontoCentavos: 200_000, ComisionReal: ptr(dinero.Centavos(77)), Fecha: t0}}
	r, _ := ArmarRentabilidad(d)
	if r.CuentaCorrienteCentavos != 990 || r.CobrosRecibidosCentavos != 1_980+77 {
		t.Fatalf("%+v", r)
	}
}

func TestTarifaVigente_PorFechaYCuotas(t *testing.T) {
	f := []TarifaComision{
		tarifa(1, 7, MedioTarjeta, nil, 500, t0.AddDate(0, -3, 0)),
		tarifa(2, 7, MedioTarjeta, nil, 600, t0.AddDate(0, -1, 0)),
		tarifa(3, 7, MedioTarjeta, ptr(3), 900, t0.AddDate(0, -3, 0)),
	}
	if v, _ := tarifaVigente(f, 7, MedioTarjeta, nil, t0); v.PB != 600 {
		t.Fatalf("1 pago hoy: %d", v.PB)
	}
	if v, _ := tarifaVigente(f, 7, MedioTarjeta, nil, t0.AddDate(0, -2, 0)); v.PB != 500 {
		t.Fatalf("1 pago antes del cambio: %d", v.PB)
	}
	if v, _ := tarifaVigente(f, 7, MedioTarjeta, ptr(3), t0); v.PB != 900 {
		t.Fatalf("3 cuotas: %d", v.PB)
	}
	if v, _ := tarifaVigente(f, 7, MedioTarjeta, ptr(6), t0); v.PB != 600 {
		t.Fatalf("6 cuotas sin fila usa 1 pago: %d", v.PB)
	}
}

func TestTarifaVigente_EmpateYBorde(t *testing.T) {
	f := []TarifaComision{tarifa(1, 7, MedioQR, nil, 100, t0), tarifa(2, 7, MedioQR, nil, 200, t0)}
	if v, _ := tarifaVigente(f, 7, MedioQR, nil, t0); v.PB != 200 {
		t.Fatalf("empate de vigencia: gana el id mayor, quedó %d", v.PB)
	}
	if _, ok := tarifaVigente(f, 7, MedioQR, nil, t0.Add(-time.Millisecond)); ok {
		t.Fatal("un pago anterior a la vigencia no la usa")
	}
}

func TestRepartir_SinPesoVaTodoALaPrimera(t *testing.T) {
	got, err := repartir(100, []dinero.Centavos{0, -5, 0})
	if err != nil || got[0] != 100 || got[1] != 0 || got[2] != 0 {
		t.Fatalf("%v %v", got, err)
	}
	got, _ = repartir(100, []dinero.Centavos{-50, 100})
	if got[0] != 0 || got[1] != 100 {
		t.Fatalf("un importe negativo pesa cero: %v", got)
	}
}

// RN-26: una devolución sin detalle de líneas revierte la comisión en «Devoluciones sin detalle».
func TestRentabilidad_DevolucionSinLineasRevierteComision(t *testing.T) {
	pago := PagoRentabilidad{Medio: MedioQR, CuentaCobroID: ptr(int64(7)), MontoCentavos: 1_000_000, Fecha: t0}
	d := base()
	d.Devoluciones = []DevolucionRentabilidad{{FechaHora: t0, MontoCentavos: 500_000, PagosVenta: []PagoRentabilidad{pago},
		Tramos: []TramoDevolucion{{Medio: MedioQR, MontoCentavos: 500_000}}}}
	r, err := ArmarRentabilidad(d)
	if err != nil || len(r.Productos) != 1 || r.Productos[0].Nombre != NombreDevolucionesSinDetalle {
		t.Fatalf("%+v %v", r.Productos, err)
	}
	if p := r.Productos[0]; p.MontoCentavos != -500_000 || p.ComisionCentavos != -4_950 {
		t.Fatalf("%+v", p)
	}
}

// ---- T-PC5-12, tanda 1: rentabilidad de una oferta (RF-85 b, RN-17, RN-25, RN-26) ----
//
// API que dev-backend tiene que crear en pos/dominio/rentabilidad.go (nombres definidos por qa-pruebas a partir del plan):
//
//	type FiltroOferta struct { OfertaID int64 (0 = sin filtro: Oferta == Totales); Disparadores []int64; MargenMinimoPB dinero.PuntosBasicos }
//	type ConjuntoOferta struct { ImportesRentabilidad; MargenRequeridoCentavos dinero.Centavos; CumplePiso bool }
//	type RentabilidadOferta struct { VentasAsociadas int; Oferta ImportesRentabilidad; Conjunto ConjuntoOferta; Avisos []AvisoComision }
//	func ArmarRentabilidadOferta(d DatosRentabilidad, f FiltroOferta) (RentabilidadOferta, error)
//	LineaDevolucionRentabilidad gana OfertaID *int64 (la oferta de la línea o la de su AJUSTE, vía COALESCE en SQL).

func conOferta(it ItemVenta, ofertaID int64) ItemVenta {
	it.OfertaID = ptr(ofertaID)
	return it
}

func ajusteOferta(id, ofertaID, linea int64, importe dinero.Centavos) ItemVenta {
	return ItemVenta{ID: id, Tipo: ItemAjuste, Descripcion: "Oferta", OfertaID: ptr(ofertaID), ItemAjustadoID: ptr(linea),
		CantidadMilesimas: 1000, UnidadesPorPack: 1, PrecioUnitarioCentavos: importe, ImporteCentavos: importe}
}

// RF-85 b: solo suman las líneas de la oferta; la comisión se reparte entre TODAS las líneas de la venta.
func TestArmarRentabilidadOferta_SoloLineasDeLaOferta(t *testing.T) {
	cta := ptr(int64(7))
	d := base(ventaRent([]ItemVenta{conOferta(itemRent(1, 10, 1_000_000, 700_000, false), 7), itemRent(2, 11, 500_000, 300_000, false)},
		PagoRentabilidad{Medio: MedioQR, CuentaCobroID: cta, MontoCentavos: 1_500_000, Fecha: t0}))
	r, err := ArmarRentabilidadOferta(d, FiltroOferta{OfertaID: 7, MargenMinimoPB: 1500})
	if err != nil {
		t.Fatal(err)
	}
	o := r.Oferta
	// 1.500.000 × 0,99 % = 14.850: 9.900 para la línea de la oferta y 4.950 para la otra.
	if r.VentasAsociadas != 1 || o.MontoCentavos != 1_000_000 || o.CostoCentavos != 700_000 || o.GananciaCentavos != 300_000 ||
		o.ComisionCentavos != 9_900 || o.NetaCentavos != 290_100 || o.GananciaEstimada || !o.ComisionEstimada {
		t.Fatalf("oferta = %+v, ventas %d", o, r.VentasAsociadas)
	}
	if r.Conjunto.MontoCentavos != o.MontoCentavos || r.Conjunto.NetaCentavos != o.NetaCentavos {
		t.Fatalf("sin disparadores el conjunto coincide con la oferta: %+v vs %+v", r.Conjunto, o)
	}
}

// RF-85 b: sin filtro (OfertaID 0), el resultado es el de ArmarRentabilidad.
func TestArmarRentabilidadOferta_SinFiltroEsArmarRentabilidad(t *testing.T) {
	d := base(ventaRent([]ItemVenta{itemRent(1, 10, 1_000_000, 700_000, false), itemRent(2, 11, 500_000, 300_000, false)},
		PagoRentabilidad{Medio: MedioQR, CuentaCobroID: ptr(int64(7)), MontoCentavos: 1_500_000, Fecha: t0}))
	esperado, err := ArmarRentabilidad(d)
	if err != nil {
		t.Fatal(err)
	}
	r, err := ArmarRentabilidadOferta(d, FiltroOferta{})
	if err != nil {
		t.Fatal(err)
	}
	if r.Oferta != esperado.Totales {
		t.Fatalf("sin filtro = %+v; quiero %+v", r.Oferta, esperado.Totales)
	}
}

// RF-85 b, RN-25 @PC-5 HU-11: el complemento de una CRUZADA entra por su AJUSTE (hamburguesa + pan → cheddar, $365 de descuento).
func TestArmarRentabilidadOferta_ComplementoCruzadaPorAjuste(t *testing.T) {
	d := base(ventaRent([]ItemVenta{itemRent(1, 10, 170_000, 120_000, false), itemRent(2, 12, 100_000, 60_000, false), ajusteOferta(3, 7, 2, -36_500)}))
	r, err := ArmarRentabilidadOferta(d, FiltroOferta{OfertaID: 7, Disparadores: []int64{10}, MargenMinimoPB: 1500})
	if err != nil {
		t.Fatal(err)
	}
	o := r.Oferta
	if r.VentasAsociadas != 1 || o.MontoCentavos != 63_500 || o.CostoCentavos != 60_000 || o.GananciaCentavos != 3_500 {
		t.Fatalf("oferta = %+v; quiero el cheddar con su descuento (63.500 / 60.000 / 3.500)", o)
	}
	c := r.Conjunto
	if c.MontoCentavos != 233_500 || c.CostoCentavos != 180_000 || c.GananciaCentavos != 53_500 || c.MargenRequeridoCentavos != 27_000 || !c.CumplePiso {
		t.Fatalf("conjunto = %+v; quiero 233.500 / 180.000 / 53.500, requerido 27.000, cumple", c)
	}
}

// RF-85 b, RN-25: el complemento solo da pérdida y el conjunto da ganancia (pero no llega al piso).
func TestArmarRentabilidadOferta_CruzadaConjuntoConDisparadores(t *testing.T) {
	d := base(ventaRent([]ItemVenta{itemRent(1, 10, 170_000, 120_000, false), itemRent(2, 12, 100_000, 60_000, false), ajusteOferta(3, 7, 2, -70_000)}))
	r, err := ArmarRentabilidadOferta(d, FiltroOferta{OfertaID: 7, Disparadores: []int64{10}, MargenMinimoPB: 1500})
	if err != nil {
		t.Fatal(err)
	}
	if r.Oferta.GananciaCentavos != -30_000 {
		t.Fatalf("oferta = %+v; quiero ganancia -30.000", r.Oferta)
	}
	if r.Conjunto.GananciaCentavos != 20_000 || r.Conjunto.CumplePiso { // requerido 27.000 sobre costo 180.000
		t.Fatalf("conjunto = %+v; quiero ganancia 20.000 y no cumple el piso (27.000)", r.Conjunto)
	}
	// Los disparadores de otra venta sin oferta no suman: una venta con solo la hamburguesa no cuenta.
	d.Ventas = append(d.Ventas, VentaRentabilidad{Venta: Venta{ID: 2, Estado: VentaConfirmada, FechaHora: t0, Items: []ItemVenta{itemRent(9, 10, 170_000, 120_000, false)}}})
	r2, _ := ArmarRentabilidadOferta(d, FiltroOferta{OfertaID: 7, Disparadores: []int64{10}, MargenMinimoPB: 1500})
	if r2.Conjunto != r.Conjunto || r2.VentasAsociadas != 1 {
		t.Fatalf("una venta ajena sumó al conjunto: %+v", r2)
	}
}

// RF-85 b: la devolución resta (con OfertaID en su línea) y una devuelta del todo no cuenta como venta asociada.
func TestArmarRentabilidadOferta_DevolucionRestaYAnuladaNoCuenta(t *testing.T) {
	d := base(ventaRent([]ItemVenta{conOferta(itemRent(1, 10, 1_000_000, 700_000, false), 7)}))
	d.Devoluciones = []DevolucionRentabilidad{{FechaHora: t0, MontoCentavos: 500_000, Tramos: []TramoDevolucion{{Medio: MedioEfectivo, MontoCentavos: 500_000}},
		Lineas: []LineaDevolucionRentabilidad{{LineaDevolucionInforme: LineaDevolucionInforme{Tipo: ItemProducto, ProductoID: ptr(int64(10)), RubroID: ptr(int64(1)),
			Descripcion: "P", CantidadMilesimas: 500, UnidadesPorPack: 1, MontoCentavos: 500_000}, CostoUnitarioCentavos: 700_000, OfertaID: ptr(int64(7))}}}}
	r, err := ArmarRentabilidadOferta(d, FiltroOferta{OfertaID: 7, MargenMinimoPB: 1500})
	if err != nil {
		t.Fatal(err)
	}
	if o := r.Oferta; r.VentasAsociadas != 1 || o.MontoCentavos != 500_000 || o.CostoCentavos != 350_000 || o.GananciaCentavos != 150_000 {
		t.Fatalf("oferta tras devolución = %+v (ventas %d)", o, r.VentasAsociadas)
	}
	// Una devolución de una línea ajena a la oferta no la toca.
	d.Devoluciones[0].Lineas[0].OfertaID = nil
	if r, _ = ArmarRentabilidadOferta(d, FiltroOferta{OfertaID: 7, MargenMinimoPB: 1500}); r.Oferta.MontoCentavos != 1_000_000 {
		t.Fatalf("la devolución ajena restó: %+v", r.Oferta)
	}
	// Devuelta del todo: no es venta asociada. Anulada: tampoco.
	d.Ventas[0].Venta.Items[0].DevueltoMilesimas = 1000
	if r, _ = ArmarRentabilidadOferta(d, FiltroOferta{OfertaID: 7, MargenMinimoPB: 1500}); r.VentasAsociadas != 0 {
		t.Fatalf("devuelta del todo cuenta como asociada: %d", r.VentasAsociadas)
	}
	d.Ventas[0].Venta.Items[0].DevueltoMilesimas = 0
	d.Ventas[0].Venta.Estado = VentaAnulada
	if r, _ = ArmarRentabilidadOferta(d, FiltroOferta{OfertaID: 7, MargenMinimoPB: 1500}); r.VentasAsociadas != 0 {
		t.Fatalf("anulada cuenta como asociada: %d", r.VentasAsociadas)
	}
}

// RF-85 b, RN-17: el costo estimado deja la ganancia marcada como estimada.
func TestArmarRentabilidadOferta_CostoEstimadoMarcado(t *testing.T) {
	d := base(ventaRent([]ItemVenta{conOferta(itemRent(1, 10, 1_000_000, 0, true), 7)}))
	d.Margenes[10] = 3000
	r, err := ArmarRentabilidadOferta(d, FiltroOferta{OfertaID: 7, MargenMinimoPB: 1500})
	if err != nil {
		t.Fatal(err)
	}
	if !r.Oferta.GananciaEstimada || !r.Conjunto.GananciaEstimada || r.Oferta.GananciaCentavos <= 0 {
		t.Fatalf("oferta = %+v; quiero ganancia estimada y positiva", r.Oferta)
	}
}

// RN-25: «cumple» es ganancia ≥ ⌈costo × margen / 10000⌉ (hacia arriba); sin ventas, requerido 0 y cumple.
func TestArmarRentabilidadOferta_CumplePiso(t *testing.T) {
	// costo 100.001 × 15 % = 15.000,15 → requerido 15.001.
	casos := []struct {
		nombre  string
		importe dinero.Centavos
		cumple  bool
	}{
		{"justo en el requerido", 115_002, true},
		{"un centavo menos", 115_001, false},
	}
	for _, c := range casos {
		d := base(ventaRent([]ItemVenta{conOferta(itemRent(1, 10, c.importe, 100_001, false), 7)}))
		r, err := ArmarRentabilidadOferta(d, FiltroOferta{OfertaID: 7, MargenMinimoPB: 1500})
		if err != nil {
			t.Fatal(err)
		}
		if r.Conjunto.MargenRequeridoCentavos != 15_001 || r.Conjunto.CumplePiso != c.cumple {
			t.Errorf("%s: conjunto = %+v; quiero requerido 15.001 y cumple=%v", c.nombre, r.Conjunto, c.cumple)
		}
	}
	r, err := ArmarRentabilidadOferta(base(), FiltroOferta{OfertaID: 7, MargenMinimoPB: 1500})
	if err != nil || r.VentasAsociadas != 0 || r.Conjunto.CostoCentavos != 0 || r.Conjunto.MargenRequeridoCentavos != 0 || !r.Conjunto.CumplePiso {
		t.Fatalf("sin ventas = %+v, %v; quiero costo 0, requerido 0 y cumple", r, err)
	}
}

// PC-5 H4, RN-25, RN-17: el simulador de ofertas y el resultado (cerrarConjunto)
// coinciden en costo estimado, requerido y cumple_piso con testdata/dinero/piso_costo.json.
func TestRentabilidadOferta_VectorCompartidoPiso_PC5H4(t *testing.T) {
	var v struct {
		Piso []struct {
			Nombre    string `json:"nombre"`
			Precio    int64  `json:"precio_centavos"`
			Margen    int64  `json:"margen_pb"`
			Minimo    int64  `json:"margen_minimo_pb"`
			Costo     int64  `json:"costo_esperado_centavos"`
			Requerido int64  `json:"requerido_esperado_centavos"`
			Cumple    bool   `json:"cumple"`
		} `json:"piso"`
	}
	datos, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "dinero", "piso_costo.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(datos, &v); err != nil || len(v.Piso) == 0 {
		t.Fatalf("vector inválido: %v", err)
	}
	for _, c := range v.Piso {
		d := base(ventaRent([]ItemVenta{conOferta(itemRent(1, 10, dinero.Centavos(c.Precio), 0, true), 7)}))
		d.Margenes[10] = dinero.PuntosBasicos(c.Margen)
		r, err := ArmarRentabilidadOferta(d, FiltroOferta{OfertaID: 7, MargenMinimoPB: dinero.PuntosBasicos(c.Minimo)})
		if err != nil {
			t.Fatalf("%s: %v", c.Nombre, err)
		}
		j := r.Conjunto
		if int64(j.CostoCentavos) != c.Costo || int64(j.MargenRequeridoCentavos) != c.Requerido || j.CumplePiso != c.Cumple {
			t.Errorf("%s: costo %d requerido %d cumple %v; quiero %d %d %v", c.Nombre,
				j.CostoCentavos, j.MargenRequeridoCentavos, j.CumplePiso, c.Costo, c.Requerido, c.Cumple)
		}
	}
}
