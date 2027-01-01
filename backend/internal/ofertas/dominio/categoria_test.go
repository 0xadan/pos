// RF-14, RN-31, RN-18, CP-134 (T-NUE-159): la oferta por categoría: forma, piso producto por producto y situación.
//
// Contrato:
//
//	const TipoCategoria TipoOferta = "CATEGORIA"
//	Oferta.CategoriaID int64        // 0 = sin categoría; DescuentoPB es el porcentaje
//	Oferta.Participantes []ItemOferta // solo para Evaluar; Items va vacío (Validar no mira Participantes)
//	type Motivo string: MotivoSinCosto, MotivoNoLlegaAlMargen, MotivoNoCubreComision, MotivoNoAdmitido,
//		MotivoOtraCategoria, MotivoDadoDeBaja
//	type ComisionAlta struct{ PB dinero.PuntosBasicos; Medio string; CuotasPB dinero.PuntosBasicos }
//	type ProductoEvaluado struct{ ProductoID int64; Nombre string; PorKilo bool; PrecioCentavos, PrecioOfertaCentavos dinero.Centavos
//		CostoCentavos, MargenCentavos, ConComisionCentavos *dinero.Centavos; MargenPB *dinero.PuntosBasicos
//		CostoEstimado, Participa bool; Motivo Motivo }
//	func EvaluarProducto(it ItemOferta, descuentoPB, margenPB dinero.PuntosBasicos, c ComisionAlta) ProductoEvaluado
//	type FilaParticipante struct{ ID, ProductoID int64; Participa, Participo, SubioCosto bool; Motivo Motivo; CreadoEn time.Time }
//	type Situacion string: SituacionParticipa, SituacionNoCumple = "NO_CUMPLE", SituacionNuevo = "NUEVO",
//		SituacionVuelveACumplir = "VUELVE_A_CUMPLIR"
//	type Afuera struct{ ProductoEvaluado; Situacion Situacion; SalioEn *time.Time; SubioCosto bool } // Motivo: "" si cumple
//	type Resumen struct{ Total, Participan int; UltimaSalidaID int64; MenosDejan []ProductoEvaluado; MasDeja *ProductoEvaluado; Afuera []Afuera }
//	func Resumir(evaluados []ProductoEvaluado, vigentes map[int64]FilaParticipante) Resumen // vigentes por producto
package dominio_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

func categoria() dominio.Oferta {
	o := baseOferta(dominio.TipoCategoria)
	o.CategoriaID, o.DescuentoPB, o.MargenMinimoPB = 7, 1000, 1000
	return o
}

// deCategoria es un producto de la categoría con precio y costo real.
func deCategoria(id, precio, costo int64) dominio.ItemOferta {
	return conCosto(itemNormal(id, dominio.RolItem, 1000, precio), costo)
}

func evaluado(it dominio.ItemOferta, comisionPB dinero.PuntosBasicos) dominio.ProductoEvaluado {
	return dominio.EvaluarProducto(it, 1000, 1000, dominio.ComisionAlta{PB: comisionPB})
}

func valor(p *dinero.Centavos) int64 {
	if p == nil {
		return -999_999_999
	}
	return int64(*p)
}

// RF-14: categoría obligatoria, porcentaje de 0,01 a 99,99, sin productos, precios ni grupo.
func TestValidarCategoria_RF14(t *testing.T) {
	const (
		elegi = "Elegí una categoría."
		rango = "El descuento va de 0,01 % a 99,99 %."
	)
	casos := []struct {
		nombre string
		mutar  func(*dominio.Oferta)
		quiere string // "" = válida; "*" = datos_invalidos sin mensaje fijado
		campo  string
	}{
		{"10 %", func(*dominio.Oferta) {}, "", ""},
		{"0,01 %", func(o *dominio.Oferta) { o.DescuentoPB = 1 }, "", ""},
		{"99,99 %", func(o *dominio.Oferta) { o.DescuentoPB = 9999 }, "", ""},
		{"sin categoría", func(o *dominio.Oferta) { o.CategoriaID = 0 }, elegi, "categoria_id"},
		{"categoría negativa", func(o *dominio.Oferta) { o.CategoriaID = -1 }, elegi, "categoria_id"},
		{"0 %", func(o *dominio.Oferta) { o.DescuentoPB = 0 }, rango, "descuento_pb"},
		{"negativo", func(o *dominio.Oferta) { o.DescuentoPB = -1 }, rango, "descuento_pb"},
		{"100 %", func(o *dominio.Oferta) { o.DescuentoPB = 10_000 }, rango, "descuento_pb"},
		{"con productos", func(o *dominio.Oferta) { o.Items = []dominio.ItemOferta{deCategoria(50, 100_000, 70_000)} }, "*", ""},
		{"con precio", func(o *dominio.Oferta) { o.PrecioCentavos = 90_000 }, "*", ""},
		{"con cantidad mínima", func(o *dominio.Oferta) { o.CantidadMinima = 2 }, "*", ""},
		{"con descuento en pesos", func(o *dominio.Oferta) { o.DescuentoCentavos = 100 }, "*", ""},
		{"con grupo", func(o *dominio.Oferta) { o.Grupo = dominio.GrupoOferta{ID: 3, Nombre: "Yogures"} }, "*", ""},
		{"con escalones", func(o *dominio.Oferta) { o.Escalones = []dominio.Escalon{esc(2, 90_000)} }, "*", ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			o := categoria()
			c.mutar(&o)
			err := o.Validar()
			switch c.quiere {
			case "":
				if err != nil {
					t.Fatalf("tenía que ser válida: %v", err)
				}
			case "*":
				var e *dominio.Error
				if !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos {
					t.Fatalf("err = %v; quiero datos_invalidos", err)
				}
			default:
				controlarError(t, err, c.quiere, -1, c.campo)
			}
		})
	}
}

// RF-14: los demás tipos no llevan categoría.
func TestValidar_CategoriaSoloEnCategoria(t *testing.T) {
	for _, tipo := range []dominio.TipoOferta{dominio.TipoPrecio, dominio.TipoCantidad, dominio.TipoCombo, dominio.TipoCruzada} {
		o := baseOferta(tipo)
		o.CategoriaID = 7
		var e *dominio.Error
		if err := o.Validar(); !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("%s con categoría: err = %v; quiero datos_invalidos", tipo, err)
		}
	}
}

// RN-31, CP-134: participa solo con costo real, margen mínimo y sin quedar bajo el costo con la comisión más alta.
// Con varios motivos manda SIN_COSTO > NO_LLEGA_AL_MARGEN > NO_CUBRE_COMISION.
func TestEvaluarProducto_RN31_CP134(t *testing.T) {
	sinCosto := itemNormal(1, dominio.RolItem, 1000, 100_000)
	sinCosto.CostoReal, sinCosto.MargenEstimadoPB = false, 3000
	libre := deCategoria(1, 100_000, 50_000)
	libre.TipoProducto = dominio.TipoProductoPrecioLibre
	casos := []struct {
		nombre     string
		it         dominio.ItemOferta
		margenPB   dinero.PuntosBasicos
		comisionPB dinero.PuntosBasicos
		oferta     int64
		motivo     dominio.Motivo
	}{
		{"CP-134 A", deCategoria(1, 100_000, 70_000), 1000, 0, 90_000, ""},
		{"CP-134 B: necesita $990 y queda en $900", deCategoria(2, 100_000, 90_000), 1000, 0, 90_000, dominio.MotivoNoLlegaAlMargen},
		{"justo en el margen", deCategoria(2, 110_000, 90_000), 1000, 0, 99_000, ""},
		{"un centavo abajo del margen", deCategoria(2, 110_000, 90_001), 1000, 0, 99_000, dominio.MotivoNoLlegaAlMargen},
		{"margen requerido hacia arriba", deCategoria(2, 110_000, 90_005), 1000, 0, 99_000, dominio.MotivoNoLlegaAlMargen},
		{"el descuento se trunca", deCategoria(1, 10_009, 5_000), 1000, 0, 9_009, ""},
		{"la comisión come justo el margen", deCategoria(1, 100_000, 84_330), 0, 630, 90_000, ""},
		{"la comisión deja bajo el costo", deCategoria(1, 100_000, 84_331), 0, 630, 90_000, dominio.MotivoNoCubreComision},
		{"cumple margen, no cubre comisión", deCategoria(1, 100_000, 89_000), 0, 630, 90_000, dominio.MotivoNoCubreComision},
		{"ni margen ni comisión: dice el margen", deCategoria(1, 150_000, 130_000), 1000, 630, 135_000, dominio.MotivoNoLlegaAlMargen},
		{"sin costo real", sinCosto, 1000, 0, 90_000, dominio.MotivoSinCosto},
		{"sin costo real gana a todo", sinCosto, 9000, 9999, 90_000, dominio.MotivoSinCosto},
		{"precio libre", libre, 1000, 0, 0, dominio.MotivoNoAdmitido},
		{"sin precio", deCategoria(1, 0, 50_000), 1000, 0, 0, dominio.MotivoNoAdmitido},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := dominio.EvaluarProducto(c.it, 1000, c.margenPB, dominio.ComisionAlta{PB: c.comisionPB})
			if got.Motivo != c.motivo || got.Participa != (c.motivo == "") {
				t.Fatalf("participa %v motivo %q; quiero %q", got.Participa, got.Motivo, c.motivo)
			}
			if c.oferta != 0 && int64(got.PrecioOfertaCentavos) != c.oferta {
				t.Errorf("precio con oferta %d; quiero %d", got.PrecioOfertaCentavos, c.oferta)
			}
		})
	}
}

// RN-31: los números que se muestran; «con comisión» es lo que queda del margen después de la comisión.
func TestEvaluarProducto_Numeros_RN31(t *testing.T) {
	p := evaluado(deCategoria(9, 320_000, 260_000), 630)
	if p.ProductoID != 9 || p.Nombre != "P" || p.PorKilo || p.CostoEstimado || p.PrecioCentavos != 320_000 || p.PrecioOfertaCentavos != 288_000 ||
		valor(p.CostoCentavos) != 260_000 || valor(p.MargenCentavos) != 28_000 || valor(p.ConComisionCentavos) != 9_856 ||
		p.MargenPB == nil || *p.MargenPB != 1076 || !p.Participa {
		t.Fatalf("%+v", p)
	}
	t.Run("pesable sobre 1 kg", func(t *testing.T) {
		it := deCategoria(61, 1_200_000, 800_000)
		it.TipoProducto, it.CantidadMilesimas = dominio.TipoProductoPesable, 100
		p := evaluado(it, 0)
		if !p.PorKilo || !p.Participa || p.PrecioCentavos != 1_200_000 || p.PrecioOfertaCentavos != 1_080_000 || valor(p.MargenCentavos) != 280_000 {
			t.Fatalf("%+v", p)
		}
	})
	t.Run("el costo estimado se muestra y no habilita", func(t *testing.T) {
		it := itemNormal(1, dominio.RolItem, 1000, 100_000)
		it.CostoReal, it.MargenEstimadoPB = false, 3000
		p := evaluado(it, 0)
		if p.Participa || p.Motivo != dominio.MotivoSinCosto || !p.CostoEstimado || valor(p.CostoCentavos) != 76_924 || valor(p.MargenCentavos) != 13_076 {
			t.Fatalf("%+v, costo %d", p, valor(p.CostoCentavos))
		}
	})
}

// RN-31: «Ganás» es el participante que menos deja, por porcentaje; no el primero ni el de menos pesos.
func TestEvaluarCategoria_ElQueMenosDeja_RN31(t *testing.T) {
	o := categoria()
	o.Participantes = []dominio.ItemOferta{
		deCategoria(1, 100_000, 60_000),  // 90.000: deja 30.000 (50 %)
		deCategoria(2, 500_000, 380_000), // 450.000: deja 70.000 (18,42 %)
		deCategoria(3, 50_000, 30_000),   // 45.000: deja 15.000 (50 %)
		deCategoria(4, 200_000, 120_000), // 180.000: deja 60.000 (50 %)
	}
	ev, err := dominio.Evaluar(o)
	if err != nil {
		t.Fatal(err)
	}
	if ev.PrecioNormalCentavos != 500_000 || ev.PrecioOfertaCentavos != 450_000 || ev.DescuentoCentavos != 50_000 ||
		ev.CostoTotalCentavos != 380_000 || ev.MargenCentavos != 70_000 || ev.MargenPB == nil || *ev.MargenPB != 1842 || !ev.CumplePiso || ev.CostoEstimado {
		t.Fatalf("%+v", ev)
	}
	o.Participantes = nil
	if ev, err = dominio.Evaluar(o); err != nil || ev.CumplePiso || ev.MargenPB != nil {
		t.Fatalf("sin participantes: %+v, %v", ev, err)
	}
}

// RN-31, RN-25: esta oferta nunca se apaga entera, aunque un participante quede bajo el costo.
func TestBajoCosto_CategoriaNunca(t *testing.T) {
	o := categoria()
	o.Participantes = []dominio.ItemOferta{deCategoria(1, 100_000, 95_000)}
	o.Items = o.Participantes // aunque alguien los cargue como ítems
	if a, bajo, err := dominio.BajoCosto(o); err != nil || bajo {
		t.Fatalf("%+v %v %v", a, bajo, err)
	}
}

func fila(id, producto int64, participa, participo bool, motivo dominio.Motivo) dominio.FilaParticipante {
	return dominio.FilaParticipante{ID: id, ProductoID: producto, Participa: participa, Participo: participo, Motivo: motivo,
		CreadoEn: time.Date(2026, 12, int(id), 3, 0, 0, 0, time.UTC)}
}

func porProducto(filas ...dominio.FilaParticipante) map[int64]dominio.FilaParticipante {
	m := map[int64]dominio.FilaParticipante{}
	for _, f := range filas {
		m[f.ProductoID] = f
	}
	return m
}

func sana(id int64) dominio.ProductoEvaluado  { return evaluado(deCategoria(id, 100_000, 70_000), 0) }
func floja(id int64) dominio.ProductoEvaluado { return evaluado(deCategoria(id, 100_000, 90_000), 0) }
func comida(id int64) dominio.ProductoEvaluado {
	return evaluado(deCategoria(id, 100_000, 81_000), 1200)
} // solo la comisión

func sinCostoE(id int64) dominio.ProductoEvaluado {
	it := itemNormal(id, dominio.RolItem, 1000, 100_000)
	it.CostoReal = false
	return evaluado(it, 0)
}

// RN-31, CP-135: situación al leer. Nadie vuelve solo: pide «Sumarlo».
func TestResumir_Situacion_RN31_CP135(t *testing.T) {
	casos := []struct {
		nombre string
		e      dominio.ProductoEvaluado
		filas  map[int64]dominio.FilaParticipante
		quiero dominio.Situacion
		motivo dominio.Motivo
		salio  bool
	}{
		{"participa", sana(1), porProducto(fila(1, 1, true, true, "")), dominio.SituacionParticipa, "", false},
		{"salió", floja(1), porProducto(fila(2, 1, false, true, dominio.MotivoNoLlegaAlMargen)), dominio.SituacionNoCumple, dominio.MotivoNoLlegaAlMargen, true},
		{"falta la fila de salida (red de seguridad)", floja(1), porProducto(fila(1, 1, true, true, "")), dominio.SituacionNoCumple, dominio.MotivoNoLlegaAlMargen, false},
		{"nunca entró", floja(1), porProducto(fila(1, 1, false, false, dominio.MotivoNoLlegaAlMargen)), dominio.SituacionNoCumple, dominio.MotivoNoLlegaAlMargen, false},
		{"el motivo es el de hoy", sinCostoE(1), porProducto(fila(2, 1, false, true, dominio.MotivoNoLlegaAlMargen)), dominio.SituacionNoCumple, dominio.MotivoSinCosto, true},
		{"producto nuevo: sin fila", sana(1), nil, dominio.SituacionNuevo, "", false},
		{"volvió de otra categoría", sana(1), porProducto(fila(2, 1, false, true, dominio.MotivoOtraCategoria)), dominio.SituacionNuevo, "", false},
		{"reactivado", sana(1), porProducto(fila(2, 1, false, true, dominio.MotivoDadoDeBaja)), dominio.SituacionNuevo, "", false},
		{"vuelve a cumplir, con su fecha", sana(1), porProducto(fila(2, 1, false, true, dominio.MotivoNoLlegaAlMargen)), dominio.SituacionVuelveACumplir, "", true},
		{"quedó afuera al activar y ahora cumple", sana(1), porProducto(fila(2, 1, false, false, dominio.MotivoSinCosto)), dominio.SituacionVuelveACumplir, "", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r := dominio.Resumir([]dominio.ProductoEvaluado{c.e}, c.filas)
			if r.Total != 1 {
				t.Fatalf("total %d", r.Total)
			}
			if c.quiero == dominio.SituacionParticipa {
				if r.Participan != 1 || len(r.Afuera) != 0 {
					t.Fatalf("%+v", r)
				}
				return
			}
			if r.Participan != 0 || len(r.Afuera) != 1 {
				t.Fatalf("%+v", r)
			}
			a := r.Afuera[0]
			if a.Situacion != c.quiero || a.Motivo != c.motivo || (a.SalioEn != nil) != c.salio {
				t.Fatalf("situación %q motivo %q salió %v; quiero %q %q %v", a.Situacion, a.Motivo, a.SalioEn, c.quiero, c.motivo, c.salio)
			}
			if c.salio && !a.SalioEn.Equal(c.filas[1].CreadoEn) {
				t.Errorf("salió en %v", a.SalioEn)
			}
		})
	}
}

// RN-31: salidos del último al primero, después por motivo, y al final los que se pueden sumar.
func TestResumir_OrdenYExtremos_RN31(t *testing.T) {
	subio := fila(9, 2, false, true, dominio.MotivoNoLlegaAlMargen)
	subio.SubioCosto = true
	evaluados := []dominio.ProductoEvaluado{
		sana(10),  // nuevo
		comida(4), // nunca entró: comisión
		floja(3),  // nunca entró: margen
		sinCostoE(5),
		floja(1), // salió primero
		floja(2), // salió último
		sana(11), // vuelve a cumplir
		evaluado(deCategoria(20, 100_000, 60_000), 0), // 50 %
		evaluado(deCategoria(21, 100_000, 80_000), 0), // 12,5 %
		evaluado(deCategoria(22, 100_000, 50_000), 0), // 80 %
	}
	r := dominio.Resumir(evaluados, porProducto(
		fila(5, 1, false, true, dominio.MotivoNoLlegaAlMargen), subio,
		fila(7, 11, false, true, dominio.MotivoNoLlegaAlMargen),
		fila(1, 20, true, true, ""), fila(2, 21, true, true, ""), fila(3, 22, true, true, "")))
	if r.Total != 10 || r.Participan != 3 || r.UltimaSalidaID != 9 {
		t.Fatalf("total %d participan %d última salida %d", r.Total, r.Participan, r.UltimaSalidaID)
	}
	var orden []int64
	for _, a := range r.Afuera {
		orden = append(orden, a.ProductoID)
	}
	if len(orden) != 7 || !slices.Equal(orden[:5], []int64{2, 1, 4, 3, 5}) {
		t.Fatalf("afuera %v; quiero 2 1 4 3 5 (comisión, margen, sin costo) y después 10 y 11", orden)
	}
	fin := slices.Sorted(slices.Values(orden[5:]))
	if !slices.Equal(fin, []int64{10, 11}) || !r.Afuera[0].SubioCosto || r.Afuera[1].SubioCosto {
		t.Fatalf("afuera %v, %+v", orden, r.Afuera[:2])
	}
	var menos []int64
	for _, p := range r.MenosDejan {
		menos = append(menos, p.ProductoID)
	}
	if !slices.Equal(menos, []int64{21, 20, 22}) || r.MasDeja == nil || r.MasDeja.ProductoID != 22 {
		t.Errorf("menos dejan %v, más deja %+v", menos, r.MasDeja)
	}

	// Por monto: los mismos, con los que se pueden sumar arriba y el resto en su orden.
	dominio.SumarPrimero(r.Afuera)
	orden = orden[:0]
	for _, a := range r.Afuera {
		orden = append(orden, a.ProductoID)
	}
	if !slices.Equal(slices.Sorted(slices.Values(orden[:2])), []int64{10, 11}) || !slices.Equal(orden[2:], []int64{2, 1, 4, 3, 5}) {
		t.Errorf("por monto: afuera %v; quiero 10 y 11, y después 2 1 4 3 5", orden)
	}
}

// RN-31: «menos dejan» muestra hasta 5.
func TestResumir_MenosDejanHastaCinco(t *testing.T) {
	var evaluados []dominio.ProductoEvaluado
	var filas []dominio.FilaParticipante
	for i := range int64(8) {
		evaluados = append(evaluados, evaluado(deCategoria(i+1, 100_000, 50_000+i*1_000), 0))
		filas = append(filas, fila(i+1, i+1, true, true, ""))
	}
	r := dominio.Resumir(evaluados, porProducto(filas...))
	if len(r.MenosDejan) != 5 || r.MenosDejan[0].ProductoID != 8 || r.MenosDejan[4].ProductoID != 4 || r.MasDeja.ProductoID != 1 || len(r.Afuera) != 0 || r.Participan != 8 {
		t.Fatalf("%+v", r)
	}
}
