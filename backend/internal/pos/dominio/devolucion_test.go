// RF-33 (devoluciones y anulaciones totales o parciales con motivo, efectivo o
// ajuste CC), RN-08 (prorrateo de ajustes por ítem y globales), CP-41, HU-17,
// @PC-1, 7.4 (máquina de estados de venta), RNF-12 (enteros sin float):
// pruebas puras de tabla del dominio pos. Plan T-PC1-19 (Tanda 1).
//
// Contrato que asumen estas pruebas (backend/internal/pos/dominio):
//
//	type ItemProrrateado struct {
//		ItemID               int64
//		Tipo                 TipoItem
//		Descripcion          string
//		CantidadMilesimas    dinero.Milesimas
//		DevueltoMilesimas    dinero.Milesimas
//		DisponibleMilesimas  dinero.Milesimas
//		NetoPropioCentavos   dinero.Centavos
//		AjusteGlobalCentavos dinero.Centavos
//		ValorTotalCentavos   dinero.Centavos
//	}
//	func ProrratearItemsVenta(v *Venta) ([]ItemProrrateado, error)
//
//	type ItemDevolucionSolicitado struct {
//		ItemID            int64
//		CantidadMilesimas dinero.Milesimas
//	}
//	type TramoDevolucion struct {
//		Medio         MedioPago
//		MontoCentavos dinero.Centavos
//	}
//	type PedidoDevolucion struct {
//		Motivo string
//		Total  bool
//		Items  []ItemDevolucionSolicitado
//		Tramos []TramoDevolucion // nil/vacío autocompleta si hay un único medio disponible (o en Total)
//	}
//	type ItemADevolver struct {
//		ItemID                 int64
//		CantidadMilesimas      dinero.Milesimas
//		NuevoDevueltoMilesimas dinero.Milesimas
//		MontoCentavos          dinero.Centavos
//	}
//	type ResumenDevolucion struct {
//		Motivo           string
//		Total            bool
//		MontoCentavos    dinero.Centavos
//		NuevoEstado      EstadoVenta
//		Items            []ItemADevolver
//		Tramos           []TramoDevolucion
//		EfectivoCentavos dinero.Centavos
//		FiadoCentavos    dinero.Centavos
//		IncluyeEfectivo  bool
//		IncluyeFiado     bool
//	}
//	func ValidarDevolucion(
//		v *Venta,
//		yaDevueltoCentavos dinero.Centavos,
//		disponiblePorMedio map[MedioPago]dinero.Centavos,
//		req PedidoDevolucion,
//	) (ResumenDevolucion, error)
package dominio_test

import (
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-33, RN-08, CP-41, HU-17 @PC-1: valida el prorrateo exacto de ítems con
// ajustes por ítem y globales, la devolución parcial acumulativa Acum(D+Δ)-Acum(D),
// la devolución total, los límites/estados 7.4 y el reparto por medios.
func TestDevolucion_ProrrateoYLimites(t *testing.T) {
	t.Run("prorrateo por ítem y global garantiza suma exacta igual a total_final_centavos (RN-08)", func(t *testing.T) {
		v := &dominio.Venta{
			ID:                 10,
			NumeroTicket:       10,
			Estado:             dominio.VentaConfirmada,
			TotalBrutoCentavos: 180_000, // $1.800
			AjustesCentavos:    -10_000, // +$200 - $200 - $100 = -$100
			TotalFinalCentavos: 170_000, // $1.700
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Ítem A", CantidadMilesimas: 1000, ImporteCentavos: 100_000, TieneAjuste: true},
				{ID: 2, Tipo: dominio.ItemProducto, Descripcion: "Ítem B", CantidadMilesimas: 1000, ImporteCentavos: 80_000, TieneAjuste: true},
				{ID: 3, Tipo: dominio.ItemAjuste, ItemAjustadoID: ptrID(1), Descripcion: "Recargo A", CantidadMilesimas: 1000, ImporteCentavos: 20_000},
				{ID: 4, Tipo: dominio.ItemAjuste, ItemAjustadoID: ptrID(2), Descripcion: "Descuento B", CantidadMilesimas: 1000, ImporteCentavos: -20_000},
				{ID: 5, Tipo: dominio.ItemAjuste, ItemAjustadoID: nil, Descripcion: "Descuento global", CantidadMilesimas: 1000, ImporteCentavos: -10_000},
				// Línea suprimida en 0 no debe entrar en el prorrateo:
				{ID: 6, Tipo: dominio.ItemProducto, Descripcion: "Suprimido", CantidadMilesimas: 0, ImporteCentavos: 0},
			},
		}

		items, err := dominio.ProrratearItemsVenta(v)
		if err != nil {
			t.Fatalf("ProrratearItemsVenta: %v", err)
		}
		if len(items) != 2 {
			t.Fatalf("len(items) = %d; quiero 2", len(items))
		}
		// Netos propios: A = 120_000, B = 60_000 (total 180_000).
		// Prorrateo de -10_000 sobre [120_000, 60_000]:
		//   A: -6_666 + (-1 resto al mayor) = -6_667 -> ValorTotal = 113_333
		//   B: -3_333 -> ValorTotal = 56_667
		if items[0].ItemID != 1 || items[0].NetoPropioCentavos != 120_000 ||
			items[0].AjusteGlobalCentavos != -6_667 || items[0].ValorTotalCentavos != 113_333 {
			t.Errorf("item[0] = %+v; quiero Neto=120000 AjGlobal=-6667 ValorTotal=113333", items[0])
		}
		if items[1].ItemID != 2 || items[1].NetoPropioCentavos != 60_000 ||
			items[1].AjusteGlobalCentavos != -3_333 || items[1].ValorTotalCentavos != 56_667 {
			t.Errorf("item[1] = %+v; quiero Neto=60000 AjGlobal=-3333 ValorTotal=56667", items[1])
		}

		var suma dinero.Centavos
		for _, it := range items {
			suma += it.ValorTotalCentavos
		}
		if suma != v.TotalFinalCentavos {
			t.Errorf("Σ ValorTotalCentavos = %d; quiero %d", suma, v.TotalFinalCentavos)
		}
	})

	t.Run("CP-41: devolución parcial de venta en efectivo ($10.000 -> devolver ítem $3.000)", func(t *testing.T) {
		v := &dominio.Venta{
			ID:                 20,
			NumeroTicket:       20,
			Estado:             dominio.VentaConfirmada,
			TotalBrutoCentavos: 1_000_000, // $10.000
			TotalFinalCentavos: 1_000_000,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Yerba 1kg", CantidadMilesimas: 1000, PrecioUnitarioCentavos: 300_000, ImporteCentavos: 300_000},
				{ID: 2, Tipo: dominio.ItemProducto, Descripcion: "Aceite 1.5L", CantidadMilesimas: 2000, PrecioUnitarioCentavos: 350_000, ImporteCentavos: 700_000},
			},
		}
		medios := map[dominio.MedioPago]dinero.Centavos{dominio.MedioEfectivo: 1_000_000}

		res, err := dominio.ValidarDevolucion(v, 0, medios, dominio.PedidoDevolucion{
			Motivo: "  Producto vencido  ",
			Total:  false,
			Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 1, CantidadMilesimas: 1000}},
		})
		if err != nil {
			t.Fatalf("ValidarDevolucion CP-41: %v", err)
		}
		if res.Motivo != "Producto vencido" {
			t.Errorf("Motivo = %q; quiero trimmed %q", res.Motivo, "Producto vencido")
		}
		if res.Total {
			t.Errorf("Total = true; quiero false")
		}
		if res.MontoCentavos != 300_000 {
			t.Errorf("MontoCentavos = %d; quiero 300000", res.MontoCentavos)
		}
		if res.NuevoEstado != dominio.VentaDevueltaParcial {
			t.Errorf("NuevoEstado = %s; quiero DevueltaParcial", res.NuevoEstado)
		}
		if !res.IncluyeEfectivo || res.IncluyeFiado || res.EfectivoCentavos != 300_000 {
			t.Errorf("medios = %+v; quiero solo efectivo 300000", res)
		}
		if len(res.Items) != 1 || res.Items[0].NuevoDevueltoMilesimas != 1000 || res.Items[0].MontoCentavos != 300_000 {
			t.Errorf("items = %+v; quiero [{ItemID:1 NuevoDevuelto:1000 Monto:300000}]", res.Items)
		}
	})

	t.Run("devolución parcial acumulativa Acum(D+Δ) - Acum(D) completa el remanente exacto del ítem", func(t *testing.T) {
		// Ítem de 3 unidades ($500 c/u = $1.500) con descuento -$500 -> ValorTotal = $1.000 (100_000 centavos)
		// Más otro ítem de $500 para que las 3 devoluciones parciales del ítem 1 mantengan el ticket abierto.
		v := &dominio.Venta{
			ID:                 30,
			NumeroTicket:       30,
			Estado:             dominio.VentaConfirmada,
			TotalBrutoCentavos: 200_000,
			AjustesCentavos:    -50_000,
			TotalFinalCentavos: 150_000,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Gaseosa", CantidadMilesimas: 3000, PrecioUnitarioCentavos: 50_000, ImporteCentavos: 150_000, TieneAjuste: true},
				{ID: 2, Tipo: dominio.ItemProducto, Descripcion: "Alfajor", CantidadMilesimas: 1000, PrecioUnitarioCentavos: 50_000, ImporteCentavos: 50_000},
				{ID: 3, Tipo: dominio.ItemAjuste, ItemAjustadoID: ptrID(1), Descripcion: "Promo gaseosa", CantidadMilesimas: 1000, ImporteCentavos: -50_000},
			},
		}

		// Paso 1: D=0, Δ=1000 -> Acum(1000) - Acum(0) = 33_333 - 0 = 33_333
		// Paso 2: D=1000, Δ=1000 -> Acum(2000) - Acum(1000) = 66_667 - 33_333 = 33_334
		// Paso 3: D=2000, Δ=1000 -> Acum(3000) - Acum(2000) = 100_000 - 66_667 = 33_333
		esperados := []dinero.Centavos{33_333, 33_334, 33_333}
		var yaDevuelto dinero.Centavos
		efectivoDisp := dinero.Centavos(150_000)

		for paso, quiero := range esperados {
			res, err := dominio.ValidarDevolucion(v, yaDevuelto, map[dominio.MedioPago]dinero.Centavos{
				dominio.MedioEfectivo: efectivoDisp,
			}, dominio.PedidoDevolucion{
				Motivo: "Devolución por unidad",
				Total:  false,
				Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 1, CantidadMilesimas: 1000}},
			})
			if err != nil {
				t.Fatalf("paso %d: %v", paso+1, err)
			}
			if res.MontoCentavos != quiero {
				t.Errorf("paso %d: MontoCentavos = %d; quiero %d", paso+1, res.MontoCentavos, quiero)
			}
			if res.NuevoEstado != dominio.VentaDevueltaParcial {
				t.Errorf("paso %d: NuevoEstado = %s; quiero DevueltaParcial", paso+1, res.NuevoEstado)
			}
			v.Items[0].DevueltoMilesimas = res.Items[0].NuevoDevueltoMilesimas
			v.Estado = res.NuevoEstado
			yaDevuelto += res.MontoCentavos
			efectivoDisp -= res.MontoCentavos
		}
		if yaDevuelto != 100_000 {
			t.Errorf("suma parcial del ítem = %d; quiero exactamente 100000", yaDevuelto)
		}

		// Paso 4: devolver el último ítem restante por parcial completa la venta -> Anulada
		resFinal, err := dominio.ValidarDevolucion(v, yaDevuelto, map[dominio.MedioPago]dinero.Centavos{
			dominio.MedioEfectivo: efectivoDisp,
		}, dominio.PedidoDevolucion{
			Motivo: "Último ítem",
			Total:  false,
			Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 2, CantidadMilesimas: 1000}},
		})
		if err != nil {
			t.Fatalf("paso final: %v", err)
		}
		if resFinal.MontoCentavos != 50_000 || resFinal.NuevoEstado != dominio.VentaAnulada {
			t.Errorf("paso final: monto=%d estado=%s; quiero 50000 y Anulada", resFinal.MontoCentavos, resFinal.NuevoEstado)
		}
	})

	t.Run("devolución parcial de pesable por gramos usa fórmula acumulativa", func(t *testing.T) {
		v := &dominio.Venta{
			ID:                 31,
			NumeroTicket:       31,
			Estado:             dominio.VentaConfirmada,
			TotalBrutoCentavos: 300_000, // 250g a $12.000/kg = $3.000
			TotalFinalCentavos: 300_000,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemPesable, Descripcion: "Jamón cocido", CantidadMilesimas: 250, PrecioUnitarioCentavos: 1_200_000, ImporteCentavos: 300_000},
			},
		}
		res1, err := dominio.ValidarDevolucion(v, 0, map[dominio.MedioPago]dinero.Centavos{dominio.MedioEfectivo: 300_000}, dominio.PedidoDevolucion{
			Motivo: "Sobraron 100g",
			Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 1, CantidadMilesimas: 100}},
		})
		if err != nil {
			t.Fatalf("parcial 100g: %v", err)
		}
		if res1.MontoCentavos != 120_000 || res1.NuevoEstado != dominio.VentaDevueltaParcial {
			t.Errorf("parcial 100g=(%d,%s); quiero (120000,DevueltaParcial)", res1.MontoCentavos, res1.NuevoEstado)
		}
	})

	t.Run("devolución total devuelve exactamente total_final - ya_devuelto y pasa a Anulada", func(t *testing.T) {
		v := &dominio.Venta{
			ID:                 40,
			NumeroTicket:       40,
			Estado:             dominio.VentaDevueltaParcial,
			TotalBrutoCentavos: 1_000_000,
			TotalFinalCentavos: 1_000_000,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Yerba 1kg", CantidadMilesimas: 1000, DevueltoMilesimas: 1000, ImporteCentavos: 300_000},
				{ID: 2, Tipo: dominio.ItemProducto, Descripcion: "Aceite 1.5L", CantidadMilesimas: 2000, DevueltoMilesimas: 0, ImporteCentavos: 700_000},
			},
		}
		res, err := dominio.ValidarDevolucion(v, 300_000, map[dominio.MedioPago]dinero.Centavos{
			dominio.MedioEfectivo: 700_000,
		}, dominio.PedidoDevolucion{
			Motivo: "Anulación del resto",
			Total:  true,
		})
		if err != nil {
			t.Fatalf("ValidarDevolucion total: %v", err)
		}
		if res.MontoCentavos != 700_000 {
			t.Errorf("MontoCentavos = %d; quiero 700000 (total_final - ya_devuelto)", res.MontoCentavos)
		}
		if res.NuevoEstado != dominio.VentaAnulada {
			t.Errorf("NuevoEstado = %s; quiero Anulada", res.NuevoEstado)
		}
		if len(res.Items) != 1 || res.Items[0].ItemID != 2 || res.Items[0].CantidadMilesimas != 2000 || res.Items[0].NuevoDevueltoMilesimas != 2000 {
			t.Errorf("Items = %+v; quiero completar remanente del item 2", res.Items)
		}
	})

	t.Run("rechaza parcial sobre ítem con neto prorrateado <= 0 y permite devolución total", func(t *testing.T) {
		// 3 ítems de $100 (10_000 c/u) con descuento global -$299 (-29_900) => TotalFinal = $1 (100).
		// Prorrateo de -29_900 sobre [10_000, 10_000, 10_000]:
		//   cada parte truncada = -9_966; resto = -2 al mayor (ítem 1) => -9_968
		//   ítem 1 queda con 10_000 - 9_968 = 32 > 0? No: usemos -$300 total? No, total debe ser > 0.
		//   Para lograr neto prorrateado <= 0: ítem 1 = 10_000, ítem 2 = 10_000, descuento = -19_999?
		//   -19_999 * 10_000 / 20_000 = -9_999, resto -1 al ítem 1 => -10_000 => ValorTotal(ítem 1) = 0!
		v := &dominio.Venta{
			ID:                 50,
			NumeroTicket:       50,
			Estado:             dominio.VentaConfirmada,
			TotalBrutoCentavos: 20_000,
			AjustesCentavos:    -19_999,
			TotalFinalCentavos: 1,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Ítem 1", CantidadMilesimas: 1000, ImporteCentavos: 10_000},
				{ID: 2, Tipo: dominio.ItemProducto, Descripcion: "Ítem 2", CantidadMilesimas: 1000, ImporteCentavos: 10_000},
				{ID: 3, Tipo: dominio.ItemAjuste, ItemAjustadoID: nil, Descripcion: "Descuento extremo", CantidadMilesimas: 1000, ImporteCentavos: -19_999},
			},
		}
		medios := map[dominio.MedioPago]dinero.Centavos{dominio.MedioEfectivo: 1}

		_, err := dominio.ValidarDevolucion(v, 0, medios, dominio.PedidoDevolucion{
			Motivo: "Parcial imposible",
			Total:  false,
			Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 1, CantidadMilesimas: 1000}},
		})
		if err == nil {
			t.Fatalf("esperaba rechazo por neto prorrateado <= 0 en devolución parcial")
		}
		var de *dominio.Error
		if !errors.As(err, &de) {
			t.Fatalf("esperaba *dominio.Error, obtuve %T: %v", err, err)
		}

		resTotal, err := dominio.ValidarDevolucion(v, 0, medios, dominio.PedidoDevolucion{
			Motivo: "Devolución total obligatoria",
			Total:  true,
		})
		if err != nil {
			t.Fatalf("devolución total debería permitirse: %v", err)
		}
		if resTotal.MontoCentavos != 1 || resTotal.NuevoEstado != dominio.VentaAnulada {
			t.Errorf("total=(%d,%s); quiero (1,Anulada)", resTotal.MontoCentavos, resTotal.NuevoEstado)
		}
	})

	t.Run("rechaza parcial del último centavo cuando quedan ítems en $0 (exige devolución total)", func(t *testing.T) {
		// Mismo escenario de prorrateo [0, 1]: pedir parcial solo el ítem 2 (valor 1)
		// agota el remanente de la venta (montoDevolver == remanenteVenta) sin
		// completar todos los ítems (!completaTodo), por lo que debe exigir total.
		v := &dominio.Venta{
			ID:                 51,
			NumeroTicket:       51,
			Estado:             dominio.VentaConfirmada,
			TotalBrutoCentavos: 20_000,
			AjustesCentavos:    -19_999,
			TotalFinalCentavos: 1,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Ítem 1", CantidadMilesimas: 1000, ImporteCentavos: 10_000},
				{ID: 2, Tipo: dominio.ItemProducto, Descripcion: "Ítem 2", CantidadMilesimas: 1000, ImporteCentavos: 10_000},
				{ID: 3, Tipo: dominio.ItemAjuste, ItemAjustadoID: nil, Descripcion: "Descuento extremo", CantidadMilesimas: 1000, ImporteCentavos: -19_999},
			},
		}
		medios := map[dominio.MedioPago]dinero.Centavos{dominio.MedioEfectivo: 1}

		_, err := dominio.ValidarDevolucion(v, 0, medios, dominio.PedidoDevolucion{
			Motivo: "Parcial que agota remanente",
			Total:  false,
			Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 2, CantidadMilesimas: 1000}},
		})
		if err == nil {
			t.Fatalf("esperaba rechazo cuando montoDevolver == remanenteVenta && !completaTodo")
		}
		var de *dominio.Error
		if !errors.As(err, &de) {
			t.Fatalf("esperaba *dominio.Error, obtuve %T: %v", err, err)
		}

		resTotal, err := dominio.ValidarDevolucion(v, 0, medios, dominio.PedidoDevolucion{
			Motivo: "Devolución total obligatoria",
			Total:  true,
		})
		if err != nil {
			t.Fatalf("devolución total debería permitirse: %v", err)
		}
		if resTotal.MontoCentavos != 1 || resTotal.NuevoEstado != dominio.VentaAnulada {
			t.Errorf("total=(%d,%s); quiero (1,Anulada)", resTotal.MontoCentavos, resTotal.NuevoEstado)
		}
	})

	t.Run("rechaza cantidad > disponible, motivo vacío/largo y estados inválidos (7.4)", func(t *testing.T) {
		baseConfirmada := func() *dominio.Venta {
			return &dominio.Venta{
				ID:                 60,
				NumeroTicket:       60,
				Estado:             dominio.VentaConfirmada,
				TotalBrutoCentavos: 300_000,
				TotalFinalCentavos: 300_000,
				Items: []dominio.ItemVenta{
					{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Yerba", CantidadMilesimas: 2000, DevueltoMilesimas: 1000, ImporteCentavos: 300_000},
					{ID: 2, Tipo: dominio.ItemAjuste, Descripcion: "Recargo", CantidadMilesimas: 1000, ImporteCentavos: 0},
				},
			}
		}
		medios := map[dominio.MedioPago]dinero.Centavos{dominio.MedioEfectivo: 150_000}

		casos := []struct {
			nombre   string
			estado   dominio.EstadoVenta
			req      dominio.PedidoDevolucion
			errExact error
		}{
			{
				nombre: "cantidad mayor a disponible",
				estado: dominio.VentaDevueltaParcial,
				req:    dominio.PedidoDevolucion{Motivo: "Error", Items: []dominio.ItemDevolucionSolicitado{{ItemID: 1, CantidadMilesimas: 2000}}},
			},
			{
				nombre: "cantidad cero",
				estado: dominio.VentaConfirmada,
				req:    dominio.PedidoDevolucion{Motivo: "Error", Items: []dominio.ItemDevolucionSolicitado{{ItemID: 1, CantidadMilesimas: 0}}},
			},
			{
				nombre: "parcial sin ítems",
				estado: dominio.VentaConfirmada,
				req:    dominio.PedidoDevolucion{Motivo: "Error"},
			},
			{
				nombre: "ítem AJUSTE no devolvible",
				estado: dominio.VentaConfirmada,
				req:    dominio.PedidoDevolucion{Motivo: "Error", Items: []dominio.ItemDevolucionSolicitado{{ItemID: 2, CantidadMilesimas: 1000}}},
			},
			{
				nombre: "ítem inexistente",
				estado: dominio.VentaConfirmada,
				req:    dominio.PedidoDevolucion{Motivo: "Error", Items: []dominio.ItemDevolucionSolicitado{{ItemID: 999, CantidadMilesimas: 1000}}},
			},
			{
				nombre: "motivo vacío",
				estado: dominio.VentaConfirmada,
				req:    dominio.PedidoDevolucion{Motivo: "", Total: true},
			},
			{
				nombre: "motivo solo espacios",
				estado: dominio.VentaConfirmada,
				req:    dominio.PedidoDevolucion{Motivo: "   \t\n ", Total: true},
			},
			{
				nombre: "motivo mayor a 500 runas",
				estado: dominio.VentaConfirmada,
				req:    dominio.PedidoDevolucion{Motivo: strings.Repeat("á", 501), Total: true},
			},
			{"estado EnCurso", dominio.VentaEnCurso, dominio.PedidoDevolucion{Motivo: "x", Total: true}, dominio.ErrTransicionInvalida},
			{"estado Pausada", dominio.VentaPausada, dominio.PedidoDevolucion{Motivo: "x", Total: true}, dominio.ErrTransicionInvalida},
			{"estado Cancelada", dominio.VentaCancelada, dominio.PedidoDevolucion{Motivo: "x", Total: true}, dominio.ErrTransicionInvalida},
			{"estado EsperandoPago", dominio.VentaEsperandoPago, dominio.PedidoDevolucion{Motivo: "x", Total: true}, dominio.ErrTransicionInvalida},
			{"estado Anulada", dominio.VentaAnulada, dominio.PedidoDevolucion{Motivo: "x", Total: true}, dominio.ErrTransicionInvalida},
		}

		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				v := baseConfirmada()
				v.Estado = c.estado
				_, err := dominio.ValidarDevolucion(v, 150_000, medios, c.req)
				if err == nil {
					t.Fatalf("esperaba error y obtuve nil")
				}
				var de *dominio.Error
				if !errors.As(err, &de) {
					t.Fatalf("esperaba *dominio.Error, obtuve %T: %v", err, err)
				}
				if c.errExact != nil && !errors.Is(err, c.errExact) {
					t.Errorf("err = %v; quiero %v", err, c.errExact)
				}
			})
		}
	})

	t.Run("reparto por medios: efectivo, fiado y mixto sin exceder lo cobrado por medio", func(t *testing.T) {
		v := &dominio.Venta{
			ID:                 70,
			NumeroTicket:       70,
			Estado:             dominio.VentaConfirmada,
			TotalBrutoCentavos: 1_000_000, // $10.000
			TotalFinalCentavos: 1_000_000,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Queso", CantidadMilesimas: 1000, ImporteCentavos: 400_000},
				{ID: 2, Tipo: dominio.ItemProducto, Descripcion: "Vino", CantidadMilesimas: 1000, ImporteCentavos: 600_000},
			},
		}

		// Fiado puro (HU-17): no abre cajón (IncluyeEfectivo=false, IncluyeFiado=true).
		resFiado, err := dominio.ValidarDevolucion(v, 0, map[dominio.MedioPago]dinero.Centavos{
			dominio.MedioFiado: 1_000_000,
		}, dominio.PedidoDevolucion{
			Motivo: "Anula fiado",
			Total:  true,
		})
		if err != nil {
			t.Fatalf("fiado puro: %v", err)
		}
		if resFiado.IncluyeEfectivo || !resFiado.IncluyeFiado || resFiado.FiadoCentavos != 1_000_000 || resFiado.EfectivoCentavos != 0 {
			t.Errorf("resFiado = %+v; quiero solo FIADO=1000000", resFiado)
		}

		// Mixto: $7.000 EFECTIVO + $3.000 FIADO. Devolvemos ítem 1 ($4.000):
		mixtoDisp := map[dominio.MedioPago]dinero.Centavos{
			dominio.MedioEfectivo: 700_000,
			dominio.MedioFiado:    300_000,
		}

		// Válido: $2.500 EFECTIVO + $1.500 FIADO
		resMixto, err := dominio.ValidarDevolucion(v, 0, mixtoDisp, dominio.PedidoDevolucion{
			Motivo: "Mixto equilibrado",
			Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 1, CantidadMilesimas: 1000}},
			Tramos: []dominio.TramoDevolucion{
				{Medio: dominio.MedioEfectivo, MontoCentavos: 250_000},
				{Medio: dominio.MedioFiado, MontoCentavos: 150_000},
			},
		})
		if err != nil {
			t.Fatalf("mixto válido: %v", err)
		}
		if !resMixto.IncluyeEfectivo || !resMixto.IncluyeFiado ||
			resMixto.EfectivoCentavos != 250_000 || resMixto.FiadoCentavos != 150_000 {
			t.Errorf("resMixto = %+v; quiero EFECTIVO=250000 FIADO=150000", resMixto)
		}

		// Rechazos de reparto por medios:
		invalidos := []struct {
			nombre string
			tramos []dominio.TramoDevolucion
		}{
			{
				nombre: "excede lo cobrado en fiado ($4.000 > $3.000)",
				tramos: []dominio.TramoDevolucion{{Medio: dominio.MedioFiado, MontoCentavos: 400_000}},
			},
			{
				nombre: "suma tramos distinta al monto a devolver",
				tramos: []dominio.TramoDevolucion{{Medio: dominio.MedioEfectivo, MontoCentavos: 300_000}},
			},
			{
				nombre: "medio repetido",
				tramos: []dominio.TramoDevolucion{
					{Medio: dominio.MedioEfectivo, MontoCentavos: 200_000},
					{Medio: dominio.MedioEfectivo, MontoCentavos: 200_000},
				},
			},
			{
				nombre: "tramo con monto <= 0",
				tramos: []dominio.TramoDevolucion{
					{Medio: dominio.MedioEfectivo, MontoCentavos: 400_000},
					{Medio: dominio.MedioFiado, MontoCentavos: 0},
				},
			},
		}
		for _, c := range invalidos {
			t.Run(c.nombre, func(t *testing.T) {
				_, err := dominio.ValidarDevolucion(v, 0, mixtoDisp, dominio.PedidoDevolucion{
					Motivo: "Prueba reparto inválido",
					Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 1, CantidadMilesimas: 1000}},
					Tramos: c.tramos,
				})
				if err == nil {
					t.Fatalf("esperaba error para %s", c.nombre)
				}
				var de *dominio.Error
				if !errors.As(err, &de) {
					t.Fatalf("esperaba *dominio.Error, obtuve %T: %v", err, err)
				}
			})
		}
	})
}

// RF-33, RN-08 @PC-1: habilita devoluciones totales y parciales con medios
// 2/3/4 (TRANSFERENCIA, QR, TARJETA) sin abrir cajón y con recargo por cuotas
// (AJUSTE) prorrateado al centavo entre los ítems.
func TestValidarDevolucion_ManualesYProrrateo(t *testing.T) {
	t.Run("devolución total con Transferencia pura no abre cajón", func(t *testing.T) {
		v := &dominio.Venta{
			ID:                 80,
			NumeroTicket:       80,
			Estado:             dominio.VentaConfirmada,
			TotalBrutoCentavos: 1_300_000, // $13.000
			TotalFinalCentavos: 1_300_000,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Aceite", CantidadMilesimas: 2000, ImporteCentavos: 1_300_000},
			},
		}
		res, err := dominio.ValidarDevolucion(v, 0, map[dominio.MedioPago]dinero.Centavos{
			dominio.MedioTransferencia: 1_300_000,
		}, dominio.PedidoDevolucion{
			Motivo: "Compra equivocada",
			Total:  true,
		})
		if err != nil {
			t.Fatalf("ValidarDevolucion transferencia total: %v", err)
		}
		if res.IncluyeEfectivo || res.IncluyeFiado || res.NuevoEstado != dominio.VentaAnulada {
			t.Fatalf("res inesperado = %+v", res)
		}
		if len(res.Tramos) != 1 || res.Tramos[0].Medio != dominio.MedioTransferencia || res.Tramos[0].MontoCentavos != 1_300_000 {
			t.Fatalf("tramos = %+v; quiero [{TRANSFERENCIA 1300000}]", res.Tramos)
		}
	})

	t.Run("devolución parcial con QR puro autocompleta QR sin abrir cajón", func(t *testing.T) {
		v := &dominio.Venta{
			ID:                 81,
			NumeroTicket:       81,
			Estado:             dominio.VentaConfirmada,
			TotalBrutoCentavos: 850_000, // $8.500
			TotalFinalCentavos: 850_000,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Café", CantidadMilesimas: 1000, ImporteCentavos: 500_000},
				{ID: 2, Tipo: dominio.ItemProducto, Descripcion: "Leche", CantidadMilesimas: 1000, ImporteCentavos: 350_000},
			},
		}
		res, err := dominio.ValidarDevolucion(v, 0, map[dominio.MedioPago]dinero.Centavos{
			dominio.MedioQR: 850_000,
		}, dominio.PedidoDevolucion{
			Motivo: "Paquete abierto",
			Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 2, CantidadMilesimas: 1000}},
		})
		if err != nil {
			t.Fatalf("ValidarDevolucion QR parcial: %v", err)
		}
		if res.IncluyeEfectivo || res.NuevoEstado != dominio.VentaDevueltaParcial || res.MontoCentavos != 350_000 {
			t.Fatalf("res inesperado = %+v", res)
		}
		if len(res.Tramos) != 1 || res.Tramos[0].Medio != dominio.MedioQR || res.Tramos[0].MontoCentavos != 350_000 {
			t.Fatalf("tramos = %+v; quiero [{QR 350000}]", res.Tramos)
		}
	})

	t.Run("devolución parcial y total con Tarjeta y AJUSTE de recargo por cuotas prorrateado al centavo", func(t *testing.T) {
		// 3 ítems de $1.000 ($100.000) + AJUSTE recargo cuotas $100 ($10.000) = $3.100 ($310.000).
		// Prorrateo truncado RN-08 de +$100 entre [100.000, 100.000, 100.000]:
		//   cada ítem recibe +3.333 y el resto +1 va al primero -> [103.334, 103.333, 103.333] = 310.000 exacto.
		v := &dominio.Venta{
			ID:                 82,
			NumeroTicket:       82,
			Estado:             dominio.VentaConfirmada,
			TotalBrutoCentavos: 300_000,
			AjustesCentavos:    10_000,
			TotalFinalCentavos: 310_000,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Ítem 1", CantidadMilesimas: 1000, ImporteCentavos: 100_000},
				{ID: 2, Tipo: dominio.ItemProducto, Descripcion: "Ítem 2", CantidadMilesimas: 1000, ImporteCentavos: 100_000},
				{ID: 3, Tipo: dominio.ItemProducto, Descripcion: "Ítem 3", CantidadMilesimas: 1000, ImporteCentavos: 100_000},
				{ID: 4, Tipo: dominio.ItemAjuste, ItemAjustadoID: nil, Descripcion: "Recargo tarjeta (3 cuotas)", CantidadMilesimas: 1000, ImporteCentavos: 10_000},
			},
		}

		// Paso 1: devolver ítem 1 ($1.033,34) por TARJETA.
		disp1 := map[dominio.MedioPago]dinero.Centavos{dominio.MedioTarjeta: 310_000}
		res1, err := dominio.ValidarDevolucion(v, 0, disp1, dominio.PedidoDevolucion{
			Motivo: "Devolución parcial 1",
			Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 1, CantidadMilesimas: 1000}},
		})
		if err != nil {
			t.Fatalf("devolución parcial 1: %v", err)
		}
		if res1.MontoCentavos != 103_334 || res1.IncluyeEfectivo || res1.NuevoEstado != dominio.VentaDevueltaParcial {
			t.Fatalf("res1 = %+v; quiero monto=103334 DevueltaParcial sin efectivo", res1)
		}
		if len(res1.Tramos) != 1 || res1.Tramos[0].Medio != dominio.MedioTarjeta || res1.Tramos[0].MontoCentavos != 103_334 {
			t.Fatalf("res1.Tramos = %+v", res1.Tramos)
		}

		// Aplicar estado acumulado para paso 2: devolver ítem 2 ($1.033,33).
		v.Estado = res1.NuevoEstado
		v.Items[0].DevueltoMilesimas = 1000
		disp2 := map[dominio.MedioPago]dinero.Centavos{dominio.MedioTarjeta: 310_000 - 103_334}
		res2, err := dominio.ValidarDevolucion(v, 103_334, disp2, dominio.PedidoDevolucion{
			Motivo: "Devolución parcial 2",
			Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 2, CantidadMilesimas: 1000}},
		})
		if err != nil {
			t.Fatalf("devolución parcial 2: %v", err)
		}
		if res2.MontoCentavos != 103_333 || res2.NuevoEstado != dominio.VentaDevueltaParcial {
			t.Fatalf("res2 = %+v; quiero monto=103333 DevueltaParcial", res2)
		}

		// Paso 3: devolución total del remanente (ítem 3 = $1.033,33) -> suma exacta $3.100,00.
		v.Estado = res2.NuevoEstado
		v.Items[1].DevueltoMilesimas = 1000
		yaDev := res1.MontoCentavos + res2.MontoCentavos
		disp3 := map[dominio.MedioPago]dinero.Centavos{dominio.MedioTarjeta: 310_000 - yaDev}
		res3, err := dominio.ValidarDevolucion(v, yaDev, disp3, dominio.PedidoDevolucion{
			Motivo: "Devolución total remanente",
			Total:  true,
		})
		if err != nil {
			t.Fatalf("devolución total remanente: %v", err)
		}
		if res3.MontoCentavos != 103_333 || res3.NuevoEstado != dominio.VentaAnulada {
			t.Fatalf("res3 = %+v; quiero monto=103333 Anulada", res3)
		}
		if yaDev+res3.MontoCentavos != v.TotalFinalCentavos {
			t.Fatalf("suma devuelta = %d; quiero %d", yaDev+res3.MontoCentavos, v.TotalFinalCentavos)
		}
	})

	t.Run("mixto Efectivo + QR + Tarjeta con reparto explícito y rechazos", func(t *testing.T) {
		v := &dominio.Venta{
			ID:                 83,
			NumeroTicket:       83,
			Estado:             dominio.VentaConfirmada,
			TotalBrutoCentavos: 2_000_000, // $20.000
			TotalFinalCentavos: 2_000_000,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Combo A", CantidadMilesimas: 1000, ImporteCentavos: 800_000},
				{ID: 2, Tipo: dominio.ItemProducto, Descripcion: "Combo B", CantidadMilesimas: 1000, ImporteCentavos: 1_200_000},
			},
		}
		disp := map[dominio.MedioPago]dinero.Centavos{
			dominio.MedioEfectivo: 700_000,
			dominio.MedioQR:       1_300_000,
		}

		// Parcial $8.000 solo por QR (no abre cajón).
		resQR, err := dominio.ValidarDevolucion(v, 0, disp, dominio.PedidoDevolucion{
			Motivo: "Reintegro por QR",
			Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 1, CantidadMilesimas: 1000}},
			Tramos: []dominio.TramoDevolucion{{Medio: dominio.MedioQR, MontoCentavos: 800_000}},
		})
		if err != nil {
			t.Fatalf("parcial mixto por QR: %v", err)
		}
		if resQR.IncluyeEfectivo || resQR.EfectivoCentavos != 0 {
			t.Fatalf("no debería incluir efectivo: %+v", resQR)
		}

		// Total mixto autocompleta Efectivo + QR (abre cajón).
		resTotal, err := dominio.ValidarDevolucion(v, 0, disp, dominio.PedidoDevolucion{
			Motivo: "Anulación completa",
			Total:  true,
		})
		if err != nil {
			t.Fatalf("total mixto autocompletado: %v", err)
		}
		if !resTotal.IncluyeEfectivo || resTotal.EfectivoCentavos != 700_000 || len(resTotal.Tramos) != 2 {
			t.Fatalf("resTotal = %+v; quiero Efectivo=700000 y 2 tramos", resTotal)
		}

		// Excede lo cobrado en QR -> error.
		_, err = dominio.ValidarDevolucion(v, 0, disp, dominio.PedidoDevolucion{
			Motivo: "Excede QR",
			Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 2, CantidadMilesimas: 1000}},
			Tramos: []dominio.TramoDevolucion{{Medio: dominio.MedioQR, MontoCentavos: 1_400_000}},
		})
		var de *dominio.Error
		if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
			t.Fatalf("esperaba datos_invalidos al exceder QR; obtuve %v", err)
		}

		// Medio desconocido sigue rechazado.
		_, err = dominio.ValidarDevolucion(v, 0, disp, dominio.PedidoDevolucion{
			Motivo: "Medio inválido",
			Items:  []dominio.ItemDevolucionSolicitado{{ItemID: 1, CantidadMilesimas: 1000}},
			Tramos: []dominio.TramoDevolucion{{Medio: "MP", MontoCentavos: 800_000}},
		})
		if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
			t.Fatalf("esperaba datos_invalidos para medio MP; obtuve %v", err)
		}
	})
}
