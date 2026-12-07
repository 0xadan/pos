// RN-08 (recargos E y descuentos D en % o $, por ítem o al total como líneas AJUSTE),
// RF-35 (señas y envases retornables), HU-17, @PC-1, RNF-12 (enteros sin float):
// pruebas puras de tabla del dominio pos. Plan T-PC1-19 (Tanda 1).
//
// Contrato que asumen estas pruebas (backend/internal/pos/dominio):
//
//	type TipoAjuste string
//	const (
//		AjusteRecargo   TipoAjuste = "RECARGO"
//		AjusteDescuento TipoAjuste = "DESCUENTO"
//	)
//	type ModoAjuste string
//	const (
//		ModoImporte    ModoAjuste = "IMPORTE"
//		ModoPorcentaje ModoAjuste = "PORCENTAJE"
//	)
//	type PedidoAjuste struct {
//		Tipo        TipoAjuste
//		Modo        ModoAjuste
//		ItemID      *int64 // nil = al total; != nil = por ítem (ItemAjustadoID)
//		Valor       int64  // centavos si ModoImporte; PuntosBasicos (1% = 100) si ModoPorcentaje
//		Descripcion string
//	}
//	type PedidoSenaEnvase struct {
//		Tipo              TipoItem         // ItemSena o ItemEnvase
//		MontoCentavos     dinero.Centavos  // > 0
//		CantidadMilesimas dinero.Milesimas // 0 => default 1000 (1 unidad)
//		Descripcion       string           // vacía => descripción por defecto no vacía
//	}
//	func (v *Venta) AgregarAjuste(req PedidoAjuste, ahora time.Time) (ItemVenta, error)
//	func (v *Venta) AgregarSenaOEnvase(req PedidoSenaEnvase, ahora time.Time) (ItemVenta, error)
package dominio_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// RN-08, RF-35, HU-17 @PC-1: valida recargos (E) y descuentos (D) en $ y % por
// ítem o al total, los rechazos por neto/total <= 0 o parámetros inválidos, y
// la carga de líneas SENA y ENVASE al ticket.
func TestAjuste_PorcentajeImporteYSenas(t *testing.T) {
	locBA := time.FixedZone("ART", -3*3600)
	ahoraBA := time.Date(2026, 12, 6, 15, 10, 20, 456_789_000, locBA)
	esperadaUTC := ahoraBA.UTC().Truncate(time.Millisecond)

	nuevaVentaBase := func() (*dominio.Venta, int64, int64) {
		v := &dominio.Venta{ID: 1, NumeroTicket: 1, Estado: dominio.VentaEnCurso}
		it1, _, err := v.AgregarProducto(cocaCola(), 1, true, tRef) // $1.500 = 150_000
		if err != nil {
			t.Fatal(err)
		}
		pan := panGenerico()
		it2, err := v.AgregarGenerico(pan, 50_000, 1, tRef) // $500 = 50_000
		if err != nil {
			t.Fatal(err)
		}
		return v, it1.ID, it2.ID
	}

	t.Run("recargo E y descuento D en importe y porcentaje por ítem y total", func(t *testing.T) {
		casos := []struct {
			nombre          string
			armarPedido     func(id1, id2 int64) dominio.PedidoAjuste
			quiereImporte   dinero.Centavos
			quiereBruto     dinero.Centavos
			quiereAjustes   dinero.Centavos
			quiereFinal     dinero.Centavos
			quierePorItemID *int64
			quiereDesc      string
		}{
			{
				nombre: "recargo E por importe al total con descripción propia",
				armarPedido: func(_, _ int64) dominio.PedidoAjuste {
					return dominio.PedidoAjuste{
						Tipo:        dominio.AjusteRecargo,
						Modo:        dominio.ModoImporte,
						Valor:       25_000, // $250
						Descripcion: "Recargo envío",
					}
				},
				quiereImporte: 25_000,
				quiereBruto:   200_000,
				quiereAjustes: 25_000,
				quiereFinal:   225_000,
				quiereDesc:    "Recargo envío",
			},
			{
				nombre: "descuento D por porcentaje al total (10% = 1000 pb) con descripción vacía",
				armarPedido: func(_, _ int64) dominio.PedidoAjuste {
					return dominio.PedidoAjuste{
						Tipo:  dominio.AjusteDescuento,
						Modo:  dominio.ModoPorcentaje,
						Valor: 1_000, // 10%
					}
				},
				quiereImporte: -20_000,
				quiereBruto:   200_000,
				quiereAjustes: -20_000,
				quiereFinal:   180_000,
			},
			{
				nombre: "recargo E por porcentaje sobre ítem (15% sobre $1.500 = $225)",
				armarPedido: func(id1, _ int64) dominio.PedidoAjuste {
					return dominio.PedidoAjuste{
						Tipo:   dominio.AjusteRecargo,
						Modo:   dominio.ModoPorcentaje,
						ItemID: ptrID(id1),
						Valor:  1_500, // 15%
					}
				},
				quiereImporte:   22_500,
				quiereBruto:     200_000,
				quiereAjustes:   22_500,
				quiereFinal:     222_500,
				quierePorItemID: ptrID(1),
			},
			{
				nombre: "descuento D por importe sobre ítem ($200 sobre Pan $500 = neto $300)",
				armarPedido: func(_, id2 int64) dominio.PedidoAjuste {
					return dominio.PedidoAjuste{
						Tipo:        dominio.AjusteDescuento,
						Modo:        dominio.ModoImporte,
						ItemID:      ptrID(id2),
						Valor:       20_000,
						Descripcion: "Pan del día anterior",
					}
				},
				quiereImporte:   -20_000,
				quiereBruto:     200_000,
				quiereAjustes:   -20_000,
				quiereFinal:     180_000,
				quierePorItemID: ptrID(2),
				quiereDesc:      "Pan del día anterior",
			},
		}

		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				v, id1, id2 := nuevaVentaBase()
				ped := c.armarPedido(id1, id2)

				aj, err := v.AgregarAjuste(ped, ahoraBA)
				if err != nil {
					t.Fatalf("AgregarAjuste: %v", err)
				}
				if aj.Tipo != dominio.ItemAjuste {
					t.Errorf("Tipo = %s; quiero AJUSTE", aj.Tipo)
				}
				if aj.CantidadMilesimas != 1000 || aj.UnidadesPorPack != 1 {
					t.Errorf("Cantidad=%d Pack=%d; quiero 1000 y 1", aj.CantidadMilesimas, aj.UnidadesPorPack)
				}
				if aj.ImporteCentavos != c.quiereImporte || aj.PrecioUnitarioCentavos != c.quiereImporte {
					t.Errorf("Importe=%d Precio=%d; quiero %d", aj.ImporteCentavos, aj.PrecioUnitarioCentavos, c.quiereImporte)
				}
				if aj.ProductoID != nil || aj.RubroID != nil || aj.OfertaID != nil {
					t.Errorf("ajuste no debe tener ProductoID/RubroID/OfertaID: %+v", aj)
				}
				if c.quierePorItemID == nil {
					if aj.ItemAjustadoID != nil {
						t.Errorf("ItemAjustadoID = %d; quiero nil", *aj.ItemAjustadoID)
					}
				} else {
					if aj.ItemAjustadoID == nil || *aj.ItemAjustadoID != *c.quierePorItemID {
						t.Fatalf("ItemAjustadoID = %v; quiero %d", aj.ItemAjustadoID, *c.quierePorItemID)
					}
					encontrado := false
					for _, it := range v.Items {
						if it.ID == *c.quierePorItemID {
							encontrado = true
							if !it.TieneAjuste {
								t.Errorf("ítem %d debe quedar con TieneAjuste=true", it.ID)
							}
						}
					}
					if !encontrado {
						t.Fatalf("no encontré ítem %d", *c.quierePorItemID)
					}
				}
				if c.quiereDesc != "" {
					if aj.Descripcion != c.quiereDesc {
						t.Errorf("Descripcion = %q; quiero %q", aj.Descripcion, c.quiereDesc)
					}
				} else if strings.TrimSpace(aj.Descripcion) == "" {
					t.Errorf("Descripcion vacía; esperaba descripción por defecto")
				}
				if aj.CreatedAt.Location() != time.UTC || !aj.CreatedAt.Equal(esperadaUTC) {
					t.Errorf("CreatedAt = %v (%s); quiero %v (UTC)", aj.CreatedAt, aj.CreatedAt.Location(), esperadaUTC)
				}
				if v.TotalBrutoCentavos != c.quiereBruto || v.AjustesCentavos != c.quiereAjustes || v.TotalFinalCentavos != c.quiereFinal {
					t.Errorf("totales=(%d,%d,%d); quiero (%d,%d,%d)",
						v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos,
						c.quiereBruto, c.quiereAjustes, c.quiereFinal)
				}
				if v.UltimoItemID == nil || *v.UltimoItemID != aj.ID {
					t.Errorf("UltimoItemID = %v; quiero %d", v.UltimoItemID, aj.ID)
				}
			})
		}
	})

	t.Run("redondeo de porcentaje al centavo mitad lejos de cero (RNF-12)", func(t *testing.T) {
		v := &dominio.Venta{ID: 2, NumeroTicket: 2, Estado: dominio.VentaEnCurso}
		prod := cocaCola()
		prod.PrecioVentaCentavos = ptrCentavos(105) // $1,05
		it, _, err := v.AgregarProducto(prod, 1, true, tRef)
		if err != nil {
			t.Fatal(err)
		}
		// 50% de 105 = 52,5 -> 53 centavos
		aj, err := v.AgregarAjuste(dominio.PedidoAjuste{
			Tipo:   dominio.AjusteDescuento,
			Modo:   dominio.ModoPorcentaje,
			ItemID: ptrID(it.ID),
			Valor:  5_000, // 50%
		}, ahoraBA)
		if err != nil {
			t.Fatalf("AgregarAjuste: %v", err)
		}
		if aj.ImporteCentavos != -53 {
			t.Errorf("ImporteCentavos = %d; quiero -53 (mitad lejos de cero)", aj.ImporteCentavos)
		}
		if v.TotalFinalCentavos != 52 {
			t.Errorf("TotalFinalCentavos = %d; quiero 52", v.TotalFinalCentavos)
		}
	})

	t.Run("rechaza neto de ítem <= 0, total <= 0, ajuste sobre AJUSTE y valores inválidos sin mutar", func(t *testing.T) {
		casos := []struct {
			nombre   string
			preparar func() (*dominio.Venta, dominio.PedidoAjuste)
			errExact error
		}{
			{
				nombre: "descuento en $ igual al importe del ítem deja neto = 0",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, _, id2 := nuevaVentaBase() // id2 = $500
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, ItemID: ptrID(id2), Valor: 50_000}
				},
			},
			{
				nombre: "segundo descuento en $ sobre el mismo ítem deja neto <= 0",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, _, id2 := nuevaVentaBase() // id2 = $500
					if _, err := v.AgregarAjuste(dominio.PedidoAjuste{
						Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, ItemID: ptrID(id2), Valor: 30_000,
					}, tRef); err != nil {
						t.Fatal(err)
					}
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, ItemID: ptrID(id2), Valor: 20_000}
				},
			},
			{
				nombre: "descuento en % de 100% sobre ítem deja neto = 0",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, id1, _ := nuevaVentaBase()
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteDescuento, Modo: dominio.ModoPorcentaje, ItemID: ptrID(id1), Valor: 10_000}
				},
			},
			{
				nombre: "descuento global en $ igual o mayor al total deja total_final_centavos <= 0",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, _, _ := nuevaVentaBase() // total $2.000
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, Valor: 200_000}
				},
			},
			{
				nombre: "descuento a ítem con neto positivo pero que lleva total_final_centavos a <= 0 por descuento global previo",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, id1, _ := nuevaVentaBase() // id1=$1.500, id2=$500, total=$2.000
					if _, err := v.AgregarAjuste(dominio.PedidoAjuste{
						Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, Valor: 100_000, // global -$1.000 -> total $1.000
					}, tRef); err != nil {
						t.Fatal(err)
					}
					// Descuento -$1.000 a id1: neto de id1 sería $500 > 0, pero total_final sería $0
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, ItemID: ptrID(id1), Valor: 100_000}
				},
			},
			{
				nombre: "intentar ajustar una línea AJUSTE",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, _, _ := nuevaVentaBase()
					aj, err := v.AgregarAjuste(dominio.PedidoAjuste{
						Tipo: dominio.AjusteRecargo, Modo: dominio.ModoImporte, Valor: 10_000,
					}, tRef)
					if err != nil {
						t.Fatal(err)
					}
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, ItemID: ptrID(aj.ID), Valor: 1_000}
				},
			},
			{
				nombre: "valor <= 0 en importe",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, _, _ := nuevaVentaBase()
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteRecargo, Modo: dominio.ModoImporte, Valor: 0}
				},
			},
			{
				nombre: "valor negativo en porcentaje",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, _, _ := nuevaVentaBase()
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteDescuento, Modo: dominio.ModoPorcentaje, Valor: -500}
				},
			},
			{
				nombre: "importe mayor al tope MaxImporteCentavos",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, _, _ := nuevaVentaBase()
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteRecargo, Modo: dominio.ModoImporte, Valor: int64(dinero.MaxImporteCentavos) + 1}
				},
			},
			{
				nombre: "tipo de ajuste inválido",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, _, _ := nuevaVentaBase()
					return v, dominio.PedidoAjuste{Tipo: "OTRO", Modo: dominio.ModoImporte, Valor: 1_000}
				},
			},
			{
				nombre: "modo de ajuste inválido",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, _, _ := nuevaVentaBase()
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteRecargo, Modo: "CUOTAS", Valor: 1_000}
				},
			},
			{
				nombre: "ítem inexistente",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, _, _ := nuevaVentaBase()
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteRecargo, Modo: dominio.ModoImporte, ItemID: ptrID(999), Valor: 1_000}
				},
				errExact: dominio.ErrNoExiste,
			},
			{
				nombre: "ítem ya suprimido en 0",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, _, id2 := nuevaVentaBase()
					if _, err := v.SuprimirItem(id2); err != nil {
						t.Fatal(err)
					}
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteRecargo, Modo: dominio.ModoImporte, ItemID: ptrID(id2), Valor: 1_000}
				},
				errExact: dominio.ErrNoExiste,
			},
			{
				nombre: "ticket vacío",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v := &dominio.Venta{ID: 3, Estado: dominio.VentaEnCurso}
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteRecargo, Modo: dominio.ModoImporte, Valor: 1_000}
				},
			},
			{
				nombre: "venta confirmada no admite ajustes",
				preparar: func() (*dominio.Venta, dominio.PedidoAjuste) {
					v, _, _ := nuevaVentaBase()
					v.Estado = dominio.VentaConfirmada
					return v, dominio.PedidoAjuste{Tipo: dominio.AjusteRecargo, Modo: dominio.ModoImporte, Valor: 1_000}
				},
				errExact: dominio.ErrTransicionInvalida,
			},
		}

		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				v, ped := c.preparar()
				prevLen := len(v.Items)
				prevBruto := v.TotalBrutoCentavos
				prevAj := v.AjustesCentavos
				prevFinal := v.TotalFinalCentavos

				_, err := v.AgregarAjuste(ped, ahoraBA)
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
				if len(v.Items) != prevLen || v.TotalBrutoCentavos != prevBruto ||
					v.AjustesCentavos != prevAj || v.TotalFinalCentavos != prevFinal {
					t.Errorf("venta mutada tras rechazo: items %d->%d totales (%d,%d,%d)->(%d,%d,%d)",
						prevLen, len(v.Items), prevBruto, prevAj, prevFinal,
						v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos)
				}
			})
		}
	})

	t.Run("RF-35 señas y envases retornables en el ticket", func(t *testing.T) {
		v := &dominio.Venta{ID: 5, NumeroTicket: 5, Estado: dominio.VentaEnCurso}

		// Seña de $5.000 sin cantidad ni descripción -> default 1000 milésimas y descripción no vacía.
		sena, err := v.AgregarSenaOEnvase(dominio.PedidoSenaEnvase{
			Tipo:          dominio.ItemSena,
			MontoCentavos: 500_000,
		}, ahoraBA)
		if err != nil {
			t.Fatalf("AgregarSenaOEnvase(SENA): %v", err)
		}
		if sena.Tipo != dominio.ItemSena || sena.CantidadMilesimas != 1000 || sena.UnidadesPorPack != 1 {
			t.Errorf("sena = %+v; quiero SENA x1000 pack=1", sena)
		}
		if sena.PrecioUnitarioCentavos != 500_000 || sena.ImporteCentavos != 500_000 {
			t.Errorf("importes sena=(%d,%d); quiero 500000", sena.PrecioUnitarioCentavos, sena.ImporteCentavos)
		}
		if strings.TrimSpace(sena.Descripcion) == "" {
			t.Errorf("sena con descripción vacía; esperaba default")
		}
		if sena.ProductoID != nil || sena.RubroID != nil {
			t.Errorf("sena no lleva ProductoID/RubroID: %+v", sena)
		}
		if sena.CreatedAt.Location() != time.UTC || !sena.CreatedAt.Equal(esperadaUTC) {
			t.Errorf("CreatedAt = %v; quiero %v", sena.CreatedAt, esperadaUTC)
		}

		// Envase de $1.000 x 2 con descripción explícita -> $2.000.
		env, err := v.AgregarSenaOEnvase(dominio.PedidoSenaEnvase{
			Tipo:              dominio.ItemEnvase,
			MontoCentavos:     100_000,
			CantidadMilesimas: 2000,
			Descripcion:       "Envase vidrio 1L",
		}, ahoraBA)
		if err != nil {
			t.Fatalf("AgregarSenaOEnvase(ENVASE): %v", err)
		}
		if env.Tipo != dominio.ItemEnvase || env.CantidadMilesimas != 2000 || env.ImporteCentavos != 200_000 {
			t.Errorf("env = %+v; quiero ENVASE x2000 $2.000", env)
		}
		if env.Descripcion != "Envase vidrio 1L" {
			t.Errorf("Descripcion = %q; quiero %q", env.Descripcion, "Envase vidrio 1L")
		}
		if v.TotalBrutoCentavos != 700_000 || v.AjustesCentavos != 0 || v.TotalFinalCentavos != 700_000 {
			t.Errorf("totales=(%d,%d,%d); quiero (700000,0,700000)",
				v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos)
		}
		if v.UltimoItemID == nil || *v.UltimoItemID != env.ID {
			t.Errorf("UltimoItemID = %v; quiero %d", v.UltimoItemID, env.ID)
		}
	})

	t.Run("RF-35 rechaza señas/envases con monto, cantidad, tipo o estado inválidos", func(t *testing.T) {
		casos := []struct {
			nombre   string
			estado   dominio.EstadoVenta
			req      dominio.PedidoSenaEnvase
			errExact error
		}{
			{"monto 0", dominio.VentaEnCurso, dominio.PedidoSenaEnvase{Tipo: dominio.ItemSena, MontoCentavos: 0}, nil},
			{"monto negativo", dominio.VentaEnCurso, dominio.PedidoSenaEnvase{Tipo: dominio.ItemEnvase, MontoCentavos: -100}, nil},
			{"monto mayor al tope", dominio.VentaEnCurso, dominio.PedidoSenaEnvase{Tipo: dominio.ItemSena, MontoCentavos: dinero.MaxImporteCentavos + 1}, nil},
			{"cantidad negativa", dominio.VentaEnCurso, dominio.PedidoSenaEnvase{Tipo: dominio.ItemSena, MontoCentavos: 100_000, CantidadMilesimas: -1000}, nil},
			{"cantidad fraccionaria", dominio.VentaEnCurso, dominio.PedidoSenaEnvase{Tipo: dominio.ItemEnvase, MontoCentavos: 100_000, CantidadMilesimas: 1500}, nil},
			{"cantidad mayor al máximo", dominio.VentaEnCurso, dominio.PedidoSenaEnvase{Tipo: dominio.ItemEnvase, MontoCentavos: 100_000, CantidadMilesimas: dinero.Milesimas((dominio.MaxMultiplicador + 1) * 1000)}, nil},
			{"tipo inválido", dominio.VentaEnCurso, dominio.PedidoSenaEnvase{Tipo: dominio.ItemProducto, MontoCentavos: 100_000}, nil},
			{"estado distinto a EnCurso", dominio.VentaConfirmada, dominio.PedidoSenaEnvase{Tipo: dominio.ItemSena, MontoCentavos: 100_000}, dominio.ErrTransicionInvalida},
		}

		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				v := &dominio.Venta{ID: 6, Estado: c.estado}
				_, err := v.AgregarSenaOEnvase(c.req, ahoraBA)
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
				if len(v.Items) != 0 || v.TotalFinalCentavos != 0 {
					t.Errorf("venta mutada tras rechazo: items=%d total=%d", len(v.Items), v.TotalFinalCentavos)
				}
			})
		}
	})
}
