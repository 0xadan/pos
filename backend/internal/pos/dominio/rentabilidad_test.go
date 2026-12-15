package dominio

import (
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
	want, _ := dinero.AplicarPorcentaje(200_004, 99)
	if r.Totales.ComisionCentavos != want {
		t.Fatalf("Σ partes = %d, quiero %d", r.Totales.ComisionCentavos, want)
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
