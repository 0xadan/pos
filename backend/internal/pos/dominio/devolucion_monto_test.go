// RF-33, RN-08, RN-18, CP-144 (T-NUE-160, tanda 1b): devolución parcial de una venta con descuento por monto.
//
// Contrato para el programador:
//
//	ValidarDevolucion: misma firma. Solo cambia si la venta tiene un AJUSTE activo con la regla (MontoMinimoCentavos y
//		MontoDescuentoPB).
//	ResumenDevolucion.PagadoCentavos            // lo pagado por lo que devuelve
//	ResumenDevolucion.DescuentoPerdidoCentavos  // PagadoCentavos − MontoCentavos (0 si conserva)
//	var ErrSinPlataParaDevolver *Error          // código sin_plata_para_devolver
package dominio_test

import (
	"errors"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

const mtSinPlata = "Con esto no queda plata para devolver: devolvé más o hacé la devolución total."

// ajusteMonto es el AJUSTE guardado en la venta, con su regla.
func ajusteMonto(id, linea, monto, min, pb int64) dominio.ItemVenta {
	of, l := int64(1), linea
	return dominio.ItemVenta{ID: id, Tipo: dominio.ItemAjuste, OfertaID: &of, OfertaTipo: dominio.OfertaMonto, ItemAjustadoID: &l,
		Descripcion: "Descuento", CantidadMilesimas: 1000, UnidadesPorPack: 1,
		PrecioUnitarioCentavos: dinero.Centavos(-monto), ImporteCentavos: dinero.Centavos(-monto),
		MontoMinimoCentavos: dinero.Centavos(min), MontoDescuentoPB: dinero.PuntosBasicos(pb)}
}

func confirmada(t *testing.T, items ...dominio.ItemVenta) *dominio.Venta {
	t.Helper()
	v := ofVenta(t, items...)
	v.ID, v.Estado = 1, dominio.VentaConfirmada
	return v
}

func pedirDev(v *dominio.Venta, ya dinero.Centavos, pedido dominio.PedidoDevolucion) (dominio.ResumenDevolucion, error) {
	pedido.Motivo = "Devuelve"
	return dominio.ValidarDevolucion(v, ya, map[dominio.MedioPago]dinero.Centavos{dominio.MedioEfectivo: v.TotalFinalCentavos - ya}, pedido)
}

func parcial(pares ...int64) dominio.PedidoDevolucion {
	var p dominio.PedidoDevolucion
	for i := 0; i < len(pares); i += 2 {
		p.Items = append(p.Items, dominio.ItemDevolucionSolicitado{ItemID: pares[i], CantidadMilesimas: dinero.Milesimas(pares[i+1])})
	}
	return p
}

// devMonto valida, controla que los renglones sumen el total y lo registra en la venta.
func devMonto(t *testing.T, v *dominio.Venta, ya *dinero.Centavos, pedido dominio.PedidoDevolucion) dominio.ResumenDevolucion {
	t.Helper()
	res, err := pedirDev(v, *ya, pedido)
	if err != nil {
		t.Fatal(err)
	}
	registrar(t, v, ya, res)
	return res
}

func registrar(t *testing.T, v *dominio.Venta, ya *dinero.Centavos, res dominio.ResumenDevolucion) {
	t.Helper()
	var suma dinero.Centavos
	for _, it := range res.Items {
		if it.MontoCentavos < 0 {
			t.Fatalf("renglón negativo: %+v", res.Items)
		}
		suma += it.MontoCentavos
		i := slices.IndexFunc(v.Items, func(x dominio.ItemVenta) bool { return x.ID == it.ItemID })
		v.Items[i].DevueltoMilesimas = it.NuevoDevueltoMilesimas
	}
	if suma != res.MontoCentavos || res.MontoCentavos <= 0 {
		t.Fatalf("renglones %d, total %d", suma, res.MontoCentavos)
	}
	var tramos dinero.Centavos
	for _, tr := range res.Tramos {
		tramos += tr.MontoCentavos
	}
	if tramos != res.MontoCentavos {
		t.Fatalf("tramos %d, total %d", tramos, res.MontoCentavos)
	}
	*ya += res.MontoCentavos
	v.Estado = res.NuevoEstado
}

func quieroDev(t *testing.T, res dominio.ResumenDevolucion, monto, pagado int64) {
	t.Helper()
	if int64(res.MontoCentavos) != monto || int64(res.PagadoCentavos) != pagado || int64(res.DescuentoPerdidoCentavos) != pagado-monto {
		t.Fatalf("devuelve %d, pagó %d, pierde %d; quiero %d, %d, %d", res.MontoCentavos, res.PagadoCentavos,
			res.DescuentoPerdidoCentavos, monto, pagado, pagado-monto)
	}
}

// ventaCP136 es la de CP-136 ya pagada: total $31.250.
func ventaCP136(t *testing.T) *dominio.Venta {
	of := int64(9)
	return confirmada(t,
		conPrecioOferta(ofLinea(1, mtA, &of, 1, 1_200_000), dominio.OfertaPrecio),
		ofLinea(2, mtC, nil, 1, 500_000),
		ofLinea(3, mtB, nil, 1, 1_500_000),
		ajusteMonto(4, 3, 75_000, 3_000_000, 500))
}

// RN-18, CP-144: devuelve los $12.000, conserva $20.000 y no llega: se le devuelven $11.250.
func TestDevolucionMonto_CP144(t *testing.T) {
	v := ventaCP136(t)
	antes := slices.Clone(v.Items)
	res, err := pedirDev(v, 0, parcial(1, 1000))
	if err != nil {
		t.Fatal(err)
	}
	quieroDev(t, res, 1_125_000, 1_200_000)
	otra, err := pedirDev(v, 0, parcial(1, 1000))
	if err != nil || !reflect.DeepEqual(res, otra) || !reflect.DeepEqual(antes, v.Items) {
		t.Fatalf("validar no cambia la venta y repite igual: %+v, %v", otra, err)
	}
	var ya dinero.Centavos
	registrar(t, v, &ya, res)

	// El descuento ya se perdió: lo siguiente va a precio lleno, sin descontarlo de nuevo.
	quieroDev(t, devMonto(t, v, &ya, parcial(2, 1000)), 500_000, 500_000)
	res = devMonto(t, v, &ya, dominio.PedidoDevolucion{Total: true})
	if res.MontoCentavos != 1_500_000 || ya != 3_125_000 || res.NuevoEstado != dominio.VentaAnulada {
		t.Fatalf("total %d, devuelto %d, %s", res.MontoCentavos, ya, res.NuevoEstado)
	}
}

// RN-18: si lo que se queda todavía llega, se devuelve lo pagado por cada renglón, sin redistribuir.
func TestDevolucionMonto_ConservaElDescuento_RN18(t *testing.T) {
	v := confirmada(t, ofLinea(1, mtA, nil, 1, 3_000_000), ofLinea(2, mtB, nil, 2, 500_000),
		ajusteMonto(3, 1, 150_000, 3_000_000, 500), ajusteMonto(4, 2, 50_000, 3_000_000, 500))
	var ya dinero.Centavos
	quieroDev(t, devMonto(t, v, &ya, parcial(2, 1000)), 475_000, 475_000)
	// Queda $35.000: sacar la otra unidad deja la base justa en $30.000.
	quieroDev(t, devMonto(t, v, &ya, parcial(2, 1000)), 475_000, 475_000)
}

// RN-18: base conservada justa conserva; un centavo menos, no.
func TestDevolucionMonto_LimiteDeLaBase_RN18(t *testing.T) {
	for conservado, quiero := range map[int64]int64{3_000_000: 475_000, 2_999_999: 475_000 - 149_999} {
		d := conservado * 5 / 100
		v := confirmada(t, ofLinea(1, mtA, nil, 1, conservado), ofLinea(2, mtB, nil, 1, 500_000),
			ajusteMonto(3, 1, d, 3_000_000, 500), ajusteMonto(4, 2, 25_000, 3_000_000, 500))
		res, err := pedirDev(v, 0, parcial(2, 1000))
		if err != nil {
			t.Fatal(err)
		}
		quieroDev(t, res, quiero, 475_000)
	}
}

// RN-18: la regla y la base son las de la venta, sin envases ni recargos y después de las otras rebajas.
func TestDevolucionMonto_QueCuentaParaLaBase_RN18(t *testing.T) {
	envase := dominio.ItemVenta{ID: 5, Tipo: dominio.ItemEnvase, Descripcion: "Envase", CantidadMilesimas: 1000,
		PrecioUnitarioCentavos: 1_000_000, ImporteCentavos: 1_000_000}
	recargo := dominio.ItemVenta{ID: 6, Tipo: dominio.ItemAjuste, Descripcion: "Recargo", CantidadMilesimas: 1000,
		PrecioUnitarioCentavos: 100_000, ImporteCentavos: 100_000}
	t.Run("envase y recargo no hacen llegar", func(t *testing.T) {
		v := confirmada(t, ofLinea(1, mtA, nil, 1, 2_500_000), ofLinea(2, mtB, nil, 1, 600_000), envase, recargo,
			ajusteMonto(3, 1, 125_000, 3_000_000, 500), ajusteMonto(4, 2, 30_000, 3_000_000, 500))
		res, err := pedirDev(v, 0, parcial(2, 1000))
		if err != nil {
			t.Fatal(err)
		}
		if res.DescuentoPerdidoCentavos != 125_000 {
			t.Fatalf("%+v", res)
		}
	})
	t.Run("un descuento de renglón baja lo conservado", func(t *testing.T) {
		uno := int64(1)
		mano := dominio.ItemVenta{ID: 5, Tipo: dominio.ItemAjuste, ItemAjustadoID: &uno, Descripcion: "Descuento",
			CantidadMilesimas: 1000, PrecioUnitarioCentavos: -100_000, ImporteCentavos: -100_000}
		v := confirmada(t, ofLinea(1, mtA, nil, 1, 3_050_000), ofLinea(2, mtB, nil, 1, 500_000), ofLinea(3, 703, nil, 1, 10_000),
			mano, ajusteMonto(4, 2, 25_000, 3_000_000, 500), ajusteMonto(6, 3, 500, 3_000_000, 500))
		res, err := pedirDev(v, 0, parcial(2, 1000))
		if err != nil {
			t.Fatal(err)
		}
		// Conserva $29.600 ($30.600 sin el descuento a mano): pierde también los $5 del renglón que se queda.
		quieroDev(t, res, 474_500, 475_000)
	})
}

// RN-18: nunca se devuelve $0 ni negativo; la devolución total siempre se puede.
func TestDevolucionMonto_SinPlata_RN18(t *testing.T) {
	// Se queda con $29.000 (5 % = $1.450) y devuelve algo que no tenía descuento.
	for nombre, precio := range map[string]int64{"quedaría en $0": 145_000, "quedaría negativa": 100_000} {
		t.Run(nombre, func(t *testing.T) {
			v := confirmada(t, ofLinea(1, mtA, nil, 1, 2_900_000), ofLinea(2, mtC, nil, 1, precio),
				ajusteMonto(3, 1, 145_000, 3_000_000, 500))
			_, err := pedirDev(v, 0, parcial(2, 1000))
			var e *dominio.Error
			if !errors.Is(err, dominio.ErrSinPlataParaDevolver) || !errors.As(err, &e) ||
				e.Codigo != "sin_plata_para_devolver" || e.Mensaje != mtSinPlata {
				t.Fatalf("err = %v", err)
			}
			res, err := pedirDev(v, 0, dominio.PedidoDevolucion{Total: true})
			if err != nil || res.MontoCentavos != v.TotalFinalCentavos {
				t.Fatalf("total %+v, %v", res, err)
			}
		})
	}
}

// RF-33: pago mixto: los medios suman el importe recalculado y no el pagado por el renglón.
func TestDevolucionMonto_PagoMixto(t *testing.T) {
	v := ventaCP136(t)
	disp := map[dominio.MedioPago]dinero.Centavos{dominio.MedioEfectivo: 1_000_000, dominio.MedioFiado: 2_125_000}
	pedido := parcial(1, 1000)
	pedido.Motivo = "Devuelve"
	pedido.Tramos = []dominio.TramoDevolucion{{Medio: dominio.MedioEfectivo, MontoCentavos: 125_000}, {Medio: dominio.MedioFiado, MontoCentavos: 1_000_000}}
	res, err := dominio.ValidarDevolucion(v, 0, disp, pedido)
	if err != nil || res.MontoCentavos != 1_125_000 || res.EfectivoCentavos != 125_000 || res.FiadoCentavos != 1_000_000 {
		t.Fatalf("%+v, %v", res, err)
	}
	pedido.Tramos[0].MontoCentavos = 200_000 // suma los $12.000 sin descontar
	if _, err := dominio.ValidarDevolucion(v, 0, disp, pedido); err == nil {
		t.Error("aceptó devolver el descuento")
	}
}

// RN-18: una venta cuyo descuento por monto quedó anulado (ganó el de mano) se devuelve como siempre.
func TestDevolucionMonto_SinReglaActivaNoCambia(t *testing.T) {
	mano := dominio.ItemVenta{ID: 5, Tipo: dominio.ItemAjuste, Descripcion: "Descuento", CantidadMilesimas: 1000,
		PrecioUnitarioCentavos: -100_000, ImporteCentavos: -100_000}
	anulado := ajusteMonto(4, 3, 75_000, 3_000_000, 500)
	anulado.CantidadMilesimas, anulado.ImporteCentavos = 0, 0
	lineas := []dominio.ItemVenta{ofLinea(1, mtA, nil, 1, 1_200_000), ofLinea(2, mtC, nil, 1, 500_000),
		ofLinea(3, mtB, nil, 1, 1_500_000), mano}
	con := confirmada(t, append(slices.Clone(lineas), anulado)...)
	sin := confirmada(t, lineas...)
	a, errA := pedirDev(con, 0, parcial(1, 1000))
	b, errB := pedirDev(sin, 0, parcial(1, 1000))
	if errA != nil || errB != nil || !reflect.DeepEqual(a, b) {
		t.Fatalf("%+v %v\n%+v %v", a, errA, b, errB)
	}
}

// RN-18 (decisión 32): en cualquier secuencia de parciales, lo devuelto = lo pagado − el precio de lo que se queda, con
// el descuento perdido una sola vez; nunca $0 ni negativo; y la total cierra exacto.
func TestDevolucionMonto_Propiedad_RN18(t *testing.T) {
	azar := rand.New(rand.NewPCG(20270101, 160))
	acum := func(valor dinero.Centavos, dev, cant dinero.Milesimas) dinero.Centavos {
		x, err := dinero.MultiplicarDividir(int64(valor), int64(dev), int64(cant))
		if err != nil {
			t.Fatal(err)
		}
		return dinero.Centavos(x)
	}
	var rechazos, perdidas int
	for caso := range 3000 {
		pb := 100 + azar.Int64N(2901)
		var lineas []dominio.ItemVenta
		descuento := map[int64]dinero.Centavos{}
		var base int64
		for i := range 2 + azar.IntN(4) {
			id := int64(i + 1)
			var l dominio.ItemVenta
			var d dinero.Centavos
			if azar.IntN(3) == 0 { // por gramos, con precio por kg en múltiplos de $10: cada gramo vale centavos enteros
				l = ofPesable(id, 700+id, nil, 50+azar.Int64N(2000), (100+azar.Int64N(2000))*1000)
				d = dinero.DescuentoTruncado(l.ImporteCentavos, dinero.PuntosBasicos(pb))
			} else {
				n, precio := 1+azar.Int64N(5), 1000+azar.Int64N(900_000)
				l = ofLinea(id, 700+id, nil, n, precio)
				d = dinero.DescuentoTruncado(dinero.Centavos(precio), dinero.PuntosBasicos(pb)) * dinero.Centavos(n)
			}
			base += int64(l.ImporteCentavos)
			lineas = append(lineas, l)
			if azar.IntN(4) != 0 {
				descuento[id] = d
			}
		}
		if len(descuento) == 0 {
			continue
		}
		min := base - azar.Int64N(base/2+1)
		items := slices.Clone(lineas)
		proximo := int64(len(lineas) + 1)
		for _, l := range lineas {
			if d := descuento[l.ID]; d > 0 {
				items = append(items, ajusteMonto(proximo, l.ID, int64(d), min, pb))
				proximo++
			}
		}
		if azar.IntN(2) == 0 {
			items = append(items, dominio.ItemVenta{ID: proximo, Tipo: dominio.ItemSena, Descripcion: "Seña", CantidadMilesimas: 1000,
				PrecioUnitarioCentavos: 20_000, ImporteCentavos: 20_000})
			proximo++
		}
		if azar.IntN(2) == 0 {
			r := dinero.Centavos(1 + azar.Int64N(100_000))
			items = append(items, dominio.ItemVenta{ID: proximo, Tipo: dominio.ItemAjuste, Descripcion: "Recargo", CantidadMilesimas: 1000,
				PrecioUnitarioCentavos: r, ImporteCentavos: r})
		}
		v := confirmada(t, items...)
		prorrateo, err := dominio.ProrratearItemsVenta(v)
		if err != nil {
			t.Fatal(err)
		}
		importe := map[int64]dinero.Centavos{}
		for _, l := range lineas {
			importe[l.ID] = l.ImporteCentavos
		}
		totalVenta := v.TotalFinalCentavos
		var ya dinero.Centavos
		perdido := false
		for v.Estado != dominio.VentaAnulada {
			var pedido dominio.PedidoDevolucion
			var disponibles []dominio.ItemProrrateado
			ahora, err := dominio.ProrratearItemsVenta(v)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range ahora {
				if p.DisponibleMilesimas > 0 {
					disponibles = append(disponibles, p)
				}
			}
			nuevo := map[int64]dinero.Milesimas{}
			for _, p := range prorrateo {
				nuevo[p.ItemID] = ahora[slices.IndexFunc(ahora, func(x dominio.ItemProrrateado) bool { return x.ItemID == p.ItemID })].DevueltoMilesimas
			}
			if azar.IntN(8) == 0 {
				pedido.Total = true
				for _, p := range disponibles {
					nuevo[p.ItemID] = p.CantidadMilesimas
				}
			} else {
				p := disponibles[azar.IntN(len(disponibles))]
				q := p.DisponibleMilesimas
				if p.Tipo == dominio.ItemPesable {
					q = dinero.Milesimas(1 + azar.Int64N(int64(q)))
				} else {
					q = dinero.Milesimas((1 + azar.Int64N(int64(q)/1000)) * 1000)
				}
				pedido = parcial(p.ItemID, int64(q))
				nuevo[p.ItemID] += q
			}
			var baseQueda, lleno, pagado dinero.Centavos
			completa := true
			for _, p := range prorrateo {
				d := nuevo[p.ItemID]
				completa = completa && d == p.CantidadMilesimas
				previo := ahora[slices.IndexFunc(ahora, func(x dominio.ItemProrrateado) bool { return x.ItemID == p.ItemID })].DevueltoMilesimas
				pagado += acum(p.ValorTotalCentavos, d, p.CantidadMilesimas) - acum(p.ValorTotalCentavos, previo, p.CantidadMilesimas)
				w := p.ValorTotalCentavos + descuento[p.ItemID]
				lleno += w - acum(w, d, p.CantidadMilesimas)
				if imp, ok := importe[p.ItemID]; ok {
					baseQueda += imp - acum(imp, d, p.CantidadMilesimas)
				}
			}
			pierde := perdido || int64(baseQueda) < min
			quiero := pagado
			switch {
			case pedido.Total || completa:
				quiero = totalVenta - ya
			case pierde:
				quiero = totalVenta - lleno - ya
			}
			res, err := pedirDev(v, ya, pedido)
			if quiero <= 0 {
				rechazos++
				if !errors.Is(err, dominio.ErrSinPlataParaDevolver) {
					t.Fatalf("caso %d: quiero sin plata (%d): %+v, %v", caso, quiero, res, err)
				}
				continue
			}
			if err != nil {
				// Igual que hoy: una parcial que se lleva todo el remanente pide la total.
				if !completa && quiero == totalVenta-ya {
					continue
				}
				t.Fatalf("caso %d: %v\npedido %+v\nventa %+v", caso, err, pedido, v.Items)
			}
			if res.MontoCentavos != quiero {
				t.Fatalf("caso %d: devuelve %d; quiero %d (queda %d, mínimo %d, ya %d)\npedido %+v\nventa %+v",
					caso, res.MontoCentavos, quiero, baseQueda, min, ya, pedido, v.Items)
			}
			if pierde && !perdido {
				perdidas++
			}
			perdido = pierde
			registrar(t, v, &ya, res)
		}
		if ya != totalVenta {
			t.Fatalf("caso %d: devuelto %d de %d", caso, ya, totalVenta)
		}
	}
	if rechazos == 0 || perdidas < 100 {
		t.Errorf("la prueba no recorre los casos: %d rechazos, %d pérdidas", rechazos, perdidas)
	}
}
