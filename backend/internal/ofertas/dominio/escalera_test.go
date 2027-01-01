// RF-14, RN-31, RN-25, CP-133 (T-NUE-158): la oferta por escalera: forma, piso por escalón y apagado bajo el costo.
//
// Contrato:
//
//	const TipoEscalera TipoOferta = "ESCALERA"
//	type Escalon struct{ CantidadDesde int64; PrecioCentavos dinero.Centavos }
//	Oferta.Escalones []Escalon
//	Error suma Escalon *int (índice desde 0; nil = no es de un escalón) y Campo string ("cantidad_desde" | "precio_centavos")
//	func (o Oferta) ValidarContraPrecioNormal() error // cada escalón menor al normal; en un grupo, al menor
//	Evaluacion.Escalones []EscalonEvaluado{CantidadDesde, PrecioCentavos, MargenCentavos, MargenPB *dinero.PuntosBasicos,
//		CumplePiso, PrecioMinimoCentavos, VecesDecimas *int64}
package dominio_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

func esc(desdeUnidades, precio int64) dominio.Escalon {
	return dominio.Escalon{CantidadDesde: desdeUnidades, PrecioCentavos: dinero.Centavos(precio)}
}

// mostrar escribe los escalones con sus punteros resueltos.
func mostrar(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	return string(b)
}

// escalera arma la del CP-133: costo $700, mínimo 10 %, normal $1.000.
func escalera(escalones ...dominio.Escalon) dominio.Oferta {
	o := baseOferta(dominio.TipoEscalera)
	o.MargenMinimoPB = 1000
	o.Escalones = escalones
	o.Items = []dominio.ItemOferta{conCosto(itemNormal(50, dominio.RolItem, 1000, 100_000), 70_000)}
	return o
}

// escaleraDeGrupo: dos sabores y uno dado de baja.
func escaleraDeGrupo(escalones ...dominio.Escalon) dominio.Oferta {
	o := escalera(escalones...)
	o.Grupo = dominio.GrupoOferta{ID: 3, Nombre: "Yogures"}
	o.Items = []dominio.ItemOferta{
		conCosto(itemNormal(50, dominio.RolItem, 1000, 100_000), 60_000),
		conCosto(itemNormal(53, dominio.RolItem, 1000, 95_000), 70_000),
		conCosto(itemNormal(54, dominio.RolItem, 1000, 0), 0),
	}
	return o
}

func controlarError(t *testing.T, err error, mensaje string, escalon int, campo string) {
	t.Helper()
	var e *dominio.Error
	if !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos || (mensaje != "" && e.Mensaje != mensaje) {
		t.Fatalf("err = %v; quiero datos_invalidos %q", err, mensaje)
	}
	got := -1
	if e.Escalon != nil {
		got = *e.Escalon
	}
	if got != escalon || e.Campo != campo {
		t.Fatalf("escalón %d campo %q; quiero %d %q", got, e.Campo, escalon, campo)
	}
}

func TestValidarEscalera_RF14(t *testing.T) {
	const (
		sinEscalones = "Agregá al menos un escalón."
		deMas        = "Hasta 3 escalones."
		desdeDos     = "Cada escalón va desde 2 unidades."
		creciente    = "Cada escalón tiene que pedir más unidades que el anterior."
		masBarato    = "Cada escalón tiene que ser más barato que el anterior."
		unProducto   = "Una escalera lleva un solo producto o un grupo."
		porPeso      = "Los productos por peso no van en una escalera."
		enCero       = "El precio de la oferta tiene que ser mayor a $0."
	)
	casos := []struct {
		nombre  string
		mutar   func(*dominio.Oferta)
		quiere  string // "" = válida
		escalon int    // -1 = sin escalón
		campo   string
	}{
		{"un escalón", func(o *dominio.Oferta) { o.Escalones = o.Escalones[:1] }, "", -1, ""},
		{"tres escalones", func(o *dominio.Oferta) { o.Escalones = append(o.Escalones, esc(6, 70_000)) }, "", -1, ""},
		{"desde 100.000", func(o *dominio.Oferta) { o.Escalones = []dominio.Escalon{esc(100_000, 90_000)} }, "", -1, ""},
		{"precio no menor al normal: no lo mira Validar", func(o *dominio.Oferta) { o.Escalones = []dominio.Escalon{esc(2, 100_000)} }, "", -1, ""},
		{"de un grupo", func(o *dominio.Oferta) { *o = escaleraDeGrupo(esc(2, 90_000)) }, "", -1, ""},

		{"sin escalones", func(o *dominio.Oferta) { o.Escalones = nil }, sinEscalones, -1, ""},
		{"cuatro", func(o *dominio.Oferta) { o.Escalones = append(o.Escalones, esc(6, 70_000), esc(12, 60_000)) }, deMas, -1, ""},
		{"desde 1", func(o *dominio.Oferta) { o.Escalones[0].CantidadDesde = 1 }, desdeDos, 0, "cantidad_desde"},
		{"desde 0", func(o *dominio.Oferta) { o.Escalones[0].CantidadDesde = 0 }, desdeDos, 0, "cantidad_desde"},
		{"desde negativo", func(o *dominio.Oferta) { o.Escalones[0].CantidadDesde = -2 }, desdeDos, 0, "cantidad_desde"},
		{"desde 100.001", func(o *dominio.Oferta) { o.Escalones[1].CantidadDesde = 100_001 }, "Esa cantidad es demasiado grande.", 1, "cantidad_desde"},
		{"cantidad repetida", func(o *dominio.Oferta) { o.Escalones[1].CantidadDesde = 2 }, creciente, 1, "cantidad_desde"},
		{"cantidad menor que la anterior", func(o *dominio.Oferta) { o.Escalones = []dominio.Escalon{esc(4, 90_000), esc(3, 80_000)} }, creciente, 1, "cantidad_desde"},
		{"mismo precio", func(o *dominio.Oferta) { o.Escalones[1].PrecioCentavos = 90_000 }, masBarato, 1, "precio_centavos"},
		{"más caro", func(o *dominio.Oferta) { o.Escalones[1].PrecioCentavos = 90_001 }, masBarato, 1, "precio_centavos"},
		{"precio $0", func(o *dominio.Oferta) { o.Escalones[1].PrecioCentavos = 0 }, enCero, 1, "precio_centavos"},
		{"precio negativo", func(o *dominio.Oferta) { o.Escalones[0].PrecioCentavos = -1 }, enCero, 0, "precio_centavos"},
		{"dos productos sin grupo", func(o *dominio.Oferta) { o.Items = append(o.Items, itemNormal(51, dominio.RolItem, 1000, 100_000)) }, unProducto, -1, ""},
		{"sin productos", func(o *dominio.Oferta) { o.Items = nil }, unProducto, -1, ""},
		{"pesable", func(o *dominio.Oferta) { o.Items[0].TipoProducto = dominio.TipoProductoPesable }, porPeso, -1, ""},
		{"precio libre", func(o *dominio.Oferta) { o.Items[0].TipoProducto = dominio.TipoProductoPrecioLibre }, "Un producto de precio libre no puede ir en una oferta.", -1, ""},
		{"con precio de oferta", func(o *dominio.Oferta) { o.PrecioCentavos = 90_000 }, "*", -1, ""},
		{"con cantidad mínima", func(o *dominio.Oferta) { o.CantidadMinima = 2 }, "*", -1, ""},
		{"con descuento en pesos", func(o *dominio.Oferta) { o.DescuentoCentavos = 100 }, "*", -1, ""},
		{"con descuento en porcentaje", func(o *dominio.Oferta) { o.DescuentoPB = 100 }, "*", -1, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			o := escalera(esc(2, 90_000), esc(3, 76_000))
			c.mutar(&o)
			err := o.Validar()
			switch c.quiere {
			case "":
				if err != nil {
					t.Fatalf("tenía que ser válida: %v", err)
				}
			case "*": // el contrato no fija el mensaje
				controlarError(t, err, "", c.escalon, c.campo)
			default:
				controlarError(t, err, c.quiere, c.escalon, c.campo)
			}
		})
	}
}

// RF-14: los demás tipos no aceptan escalones.
func TestValidar_EscalonesSoloEnEscalera(t *testing.T) {
	for _, tipo := range []dominio.TipoOferta{dominio.TipoPrecio, dominio.TipoCantidad, dominio.TipoCombo, dominio.TipoCruzada} {
		o := baseOferta(tipo)
		o.Escalones = []dominio.Escalon{esc(2, 90_000)}
		var e *dominio.Error
		if err := o.Validar(); !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("%s con escalones: err = %v; quiero datos_invalidos", tipo, err)
		}
	}
}

// RF-14: el alta, la simulación y el activar piden cada escalón menor al precio normal de hoy.
func TestValidarContraPrecioNormal_Escalera(t *testing.T) {
	const mensaje = "El precio de cada escalón tiene que ser menor al normal ($1.850)."
	una := func(escalones ...dominio.Escalon) dominio.Oferta {
		o := escalera(escalones...)
		o.Items[0].PrecioNormalCentavos = 185_000
		return o
	}
	grupo := escaleraDeGrupo(esc(2, 190_000)) // el menor precio del grupo es $1.850; el dado de baja no cuenta
	grupo.Items[0].PrecioNormalCentavos, grupo.Items[1].PrecioNormalCentavos = 200_000, 185_000

	if err := una(esc(2, 184_999)).ValidarContraPrecioNormal(); err != nil {
		t.Fatalf("un centavo menos: %v", err)
	}
	controlarError(t, una(esc(2, 185_000)).ValidarContraPrecioNormal(), mensaje, 0, "precio_centavos")
	controlarError(t, una(esc(2, 190_000), esc(3, 149_000)).ValidarContraPrecioNormal(), mensaje, 0, "precio_centavos")
	controlarError(t, grupo.ValidarContraPrecioNormal(), mensaje, 0, "precio_centavos")
}

func escalonEvaluado(unidades, precio, margen int64, pb int64, cumple bool, minimo, veces int64) dominio.EscalonEvaluado {
	m := dinero.PuntosBasicos(pb)
	e := dominio.EscalonEvaluado{CantidadDesde: unidades, PrecioCentavos: dinero.Centavos(precio), MargenCentavos: dinero.Centavos(margen),
		MargenPB: &m, CumplePiso: cumple, PrecioMinimoCentavos: dinero.Centavos(minimo)}
	if veces > 0 {
		e.VecesDecimas = &veces
	}
	return e
}

func controlarEscalones(t *testing.T, o dominio.Oferta, quiero ...dominio.EscalonEvaluado) dominio.Evaluacion {
	t.Helper()
	ev, err := dominio.Evaluar(o)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ev.Escalones, quiero) {
		t.Fatalf("escalones %s\nquiero %s", mostrar(ev.Escalones), mostrar(quiero))
	}
	return ev
}

// RN-31 CP-133: $900 cumple; $760 no: el segundo escalón pide al menos $770. La evaluación general es la del más barato.
func TestEvaluarEscalera_CP133(t *testing.T) {
	ev := controlarEscalones(t, escalera(esc(2, 90_000), esc(3, 76_000)),
		escalonEvaluado(2, 90_000, 20_000, 2857, true, 77_000, 15),
		escalonEvaluado(3, 76_000, 6_000, 857, false, 77_000, 50))
	pb, extra := dinero.PuntosBasicos(857), int64(400)
	quiero := dominio.Evaluacion{PrecioNormalCentavos: 100_000, PrecioOfertaCentavos: 76_000, DescuentoCentavos: 24_000,
		CostoTotalCentavos: 70_000, MargenCentavos: 6_000, MargenPB: &pb, MargenSinOfertaCentavos: 30_000,
		MargenRequeridoCentavos: 7_000, CumplePiso: false, DescuentoMaximoSeguroCentavos: 23_000, VentasExtraCada100: &extra,
		Escalones: ev.Escalones}
	if !reflect.DeepEqual(ev, quiero) {
		t.Fatalf("general %+v; quiero %+v", ev, quiero)
	}

	// En el piso justo, se guarda.
	ev = controlarEscalones(t, escalera(esc(2, 90_000), esc(3, 77_000)),
		escalonEvaluado(2, 90_000, 20_000, 2857, true, 77_000, 15),
		escalonEvaluado(3, 77_000, 7_000, 1000, true, 77_000, 43))
	if !ev.CumplePiso {
		t.Fatal("en el mínimo cumple")
	}
}

// RN-31: CumplePiso pide todos los escalones, no solo el que se informa como general.
func TestEvaluarEscalera_CumplePisoExigeTodos(t *testing.T) {
	ev, err := dominio.Evaluar(escalera(esc(2, 76_999), esc(3, 60_000)))
	if err != nil {
		t.Fatal(err)
	}
	if ev.CumplePiso || ev.PrecioOfertaCentavos != 60_000 || !ev.NoAlcanza || ev.VentasExtraCada100 != nil {
		t.Fatalf("general %+v", ev)
	}
}

// RF-14: «N veces más» con un decimal al más cercano, y sin él cuando el escalón no deja ganancia.
func TestEvaluarEscalera_VecesYMargenes(t *testing.T) {
	// Números de la lámina: costo $1.380, normal $1.850, 2 a $1.750 y 6 a $1.490.
	lamina := escalera(esc(2, 175_000), esc(6, 149_000))
	lamina.Items[0] = conCosto(itemNormal(50, dominio.RolItem, 1000, 185_000), 138_000)
	controlarEscalones(t, lamina,
		escalonEvaluado(2, 175_000, 37_000, 2681, true, 151_800, 13),
		escalonEvaluado(6, 149_000, 11_000, 797, false, 151_800, 43))

	controlarEscalones(t, escalera(esc(2, 94_000), esc(3, 70_000), esc(4, 69_000)),
		escalonEvaluado(2, 94_000, 24_000, 3428, true, 77_000, 13), // 1,25 va a 1,3
		escalonEvaluado(3, 70_000, 0, 0, false, 77_000, 0),
		escalonEvaluado(4, 69_000, -1_000, -142, false, 77_000, 0))

	sinCosto := escalera(esc(2, 90_000))
	sinCosto.Items[0] = conCosto(sinCosto.Items[0], 0)
	ev, err := dominio.Evaluar(sinCosto)
	if err != nil {
		t.Fatal(err)
	}
	if len(ev.Escalones) != 1 || ev.Escalones[0].MargenPB != nil || !ev.Escalones[0].CumplePiso {
		t.Fatalf("costo $0: %s", mostrar(ev.Escalones))
	}
}

// RN-31: en un grupo, el mayor costo y el menor precio normal. RN-17: el costo estimado va marcado.
func TestEvaluarEscalera_GrupoYCostoEstimado(t *testing.T) {
	ev := controlarEscalones(t, escaleraDeGrupo(esc(2, 80_000)), escalonEvaluado(2, 80_000, 10_000, 1428, true, 77_000, 25))
	if ev.PrecioNormalCentavos != 95_000 || ev.CostoTotalCentavos != 70_000 || ev.CostoEstimado {
		t.Fatalf("grupo %+v", ev)
	}

	o := escalera(esc(2, 90_000))
	o.Items[0].CostoCentavos, o.Items[0].CostoReal, o.Items[0].MargenEstimadoPB = 0, false, 3000
	ev = controlarEscalones(t, o, escalonEvaluado(2, 90_000, 13_076, 1699, true, 84_617, 18))
	if !ev.CostoEstimado || ev.CostoTotalCentavos != 76_924 {
		t.Fatalf("estimado %+v", ev)
	}
}

// RF-14: los demás tipos no traen escalones en la evaluación.
func TestEvaluar_SinEscalonesEnLosDemas(t *testing.T) {
	for _, tipo := range []dominio.TipoOferta{dominio.TipoPrecio, dominio.TipoCantidad, dominio.TipoCombo, dominio.TipoCruzada} {
		ev, err := dominio.Evaluar(baseOferta(tipo))
		if err != nil {
			t.Fatal(err)
		}
		if len(ev.Escalones) != 0 {
			t.Errorf("%s: %s", tipo, mostrar(ev.Escalones))
		}
	}
}

// RN-25: el escalón más barato contra el costo de una unidad apaga toda la escalera.
func TestBajoCosto_Escalera(t *testing.T) {
	conCostoDe := func(costo int64) dominio.Oferta {
		o := escalera(esc(2, 90_000), esc(3, 76_000))
		o.Items[0] = conCosto(o.Items[0], costo)
		return o
	}
	estimado := conCostoDe(0)
	estimado.Items[0].CostoReal, estimado.Items[0].MargenEstimadoPB = false, 0
	grupo := escaleraDeGrupo(esc(2, 90_000), esc(3, 65_000))
	grupo.Items[1] = conCosto(grupo.Items[1], 80_000)
	grupo.Items[0] = conCosto(grupo.Items[0], 66_000)
	grupo.Items[2] = conCosto(grupo.Items[2], 999_000) // dado de baja: no cuenta

	casos := []struct {
		nombre              string
		o                   dominio.Oferta
		bajo                bool
		costo, precio, prod int64
	}{
		{"sobre el costo", conCostoDe(70_000), false, 0, 0, 0},
		{"igual al escalón más barato no apaga", conCostoDe(76_000), false, 0, 0, 0},
		{"un centavo sobre el más barato", conCostoDe(76_001), true, 76_001, 76_000, 50},
		{"el primer escalón sigue sobre el costo: se apaga igual", conCostoDe(80_000), true, 80_000, 76_000, 50},
		{"estimado nunca apaga", estimado, false, 0, 0, 0},
		{"grupo: se informa el de mayor costo", grupo, true, 80_000, 65_000, 53},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a, bajo, err := dominio.BajoCosto(c.o)
			if err != nil || bajo != c.bajo {
				t.Fatalf("bajo = %v, %v; quiero %v", bajo, err, c.bajo)
			}
			if bajo && (int64(a.CostoCentavos) != c.costo || int64(a.PrecioCentavos) != c.precio || a.ProductoID != c.prod || a.PorKilo) {
				t.Fatalf("apagada %+v", a)
			}
		})
	}
}
