// RF-14, RN-31, RN-18 (T-NUE-160, tanda 1c): la oferta por monto: forma, piso de sus participantes y «Ganás».
//
// Contrato para el programador:
//
//	const TipoMonto TipoOferta = "MONTO"
//	Oferta.MontoMinimoCentavos dinero.Centavos   // 0 en los demás tipos; DescuentoPB es el porcentaje
//	Oferta.Participantes                         // como en CATEGORIA: Evaluar es la del que menos deja
//	type LineaEjemplo struct{ Descripcion string; CantidadMilesimas dinero.Milesimas; Pesable bool
//		PrecioCentavos, ImporteCentavos, CostoCentavos dinero.Centavos // precio por unidad o kg; costo de todo el renglón
//		Motivo Motivo } // "" = recibe
//	type LineaConDescuento struct{ LineaEjemplo; DescuentoCentavos, GanaCentavos dinero.Centavos }
//	type EjemploMonto struct{ Lineas []LineaConDescuento; TotalCentavos, BaseCentavos, DescuentoCentavos, PagaCentavos,
//		GanaCentavos, SinDescuentoGanaCentavos, ConComisionGanaCentavos dinero.Centavos; GanaPB *dinero.PuntosBasicos }
//	func ArmarEjemplo(lineas []LineaEjemplo, descuentoPB, comisionPB dinero.PuntosBasicos) (EjemploMonto, error)
package dominio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

func porMonto() dominio.Oferta {
	o := baseOferta(dominio.TipoMonto)
	o.MontoMinimoCentavos, o.DescuentoPB, o.MargenMinimoPB = 3_000_000, 500, 1000
	return o
}

// RF-14: importe desde el que vale y porcentaje; sin productos, precios, grupo ni categoría.
func TestValidarMonto_RF14(t *testing.T) {
	const (
		desdeQue = "Escribí desde qué importe vale."
		rango    = "El descuento va de 0,01 % a 99,99 %."
	)
	casos := []struct {
		nombre string
		mutar  func(*dominio.Oferta)
		quiere string // "" = válida; "*" = datos_invalidos sin mensaje fijado
		campo  string
	}{
		{"5 % desde $30.000", func(*dominio.Oferta) {}, "", ""},
		{"desde un centavo", func(o *dominio.Oferta) { o.MontoMinimoCentavos = 1 }, "", ""},
		{"0,01 %", func(o *dominio.Oferta) { o.DescuentoPB = 1 }, "", ""},
		{"99,99 %", func(o *dominio.Oferta) { o.DescuentoPB = 9999 }, "", ""},
		{"sin importe", func(o *dominio.Oferta) { o.MontoMinimoCentavos = 0 }, desdeQue, "monto_minimo_centavos"},
		{"importe negativo", func(o *dominio.Oferta) { o.MontoMinimoCentavos = -1 }, desdeQue, "monto_minimo_centavos"},
		{"0 %", func(o *dominio.Oferta) { o.DescuentoPB = 0 }, rango, "descuento_pb"},
		{"100 %", func(o *dominio.Oferta) { o.DescuentoPB = 10_000 }, rango, "descuento_pb"},
		{"con productos", func(o *dominio.Oferta) { o.Items = []dominio.ItemOferta{deCategoria(50, 100_000, 70_000)} }, "*", ""},
		{"con categoría", func(o *dominio.Oferta) { o.CategoriaID = 7 }, "*", ""},
		{"con precio", func(o *dominio.Oferta) { o.PrecioCentavos = 90_000 }, "*", ""},
		{"con cantidad mínima", func(o *dominio.Oferta) { o.CantidadMinima = 2 }, "*", ""},
		{"con descuento en pesos", func(o *dominio.Oferta) { o.DescuentoCentavos = 100 }, "*", ""},
		{"con grupo", func(o *dominio.Oferta) { o.Grupo = dominio.GrupoOferta{ID: 3, Nombre: "Yogures"} }, "*", ""},
		{"con escalones", func(o *dominio.Oferta) { o.Escalones = []dominio.Escalon{esc(2, 90_000)} }, "*", ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			o := porMonto()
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

// RF-14: los demás tipos no llevan importe mínimo.
func TestValidar_ImporteMinimoSoloEnMonto(t *testing.T) {
	for _, tipo := range []dominio.TipoOferta{dominio.TipoPrecio, dominio.TipoCantidad, dominio.TipoCombo, dominio.TipoCruzada, dominio.TipoCategoria} {
		o := baseOferta(tipo)
		if tipo == dominio.TipoCategoria {
			o = categoria()
		}
		o.MontoMinimoCentavos = 3_000_000
		var e *dominio.Error
		if err := o.Validar(); !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("%s con importe mínimo: err = %v; quiero datos_invalidos", tipo, err)
		}
	}
}

// RN-31: «Ganás» es el participante que menos deja; sin participantes no cumple el piso.
func TestEvaluarMonto_ElQueMenosDeja_RN31(t *testing.T) {
	o := porMonto()
	o.Participantes = []dominio.ItemOferta{
		deCategoria(1, 100_000, 60_000),  // 95.000: 58,33 %
		deCategoria(2, 500_000, 380_000), // 475.000: deja 95.000 (25 %)
	}
	ev, err := dominio.Evaluar(o)
	if err != nil {
		t.Fatal(err)
	}
	if ev.PrecioNormalCentavos != 500_000 || ev.PrecioOfertaCentavos != 475_000 || ev.DescuentoCentavos != 25_000 ||
		ev.CostoTotalCentavos != 380_000 || ev.MargenCentavos != 95_000 || ev.MargenPB == nil || *ev.MargenPB != 2500 || !ev.CumplePiso {
		t.Fatalf("%+v", ev)
	}
	o.Participantes = nil
	if ev, err = dominio.Evaluar(o); err != nil || ev.CumplePiso || ev.MargenPB != nil {
		t.Fatalf("sin participantes: %+v, %v", ev, err)
	}
}

// RN-25: nunca se apaga entera.
func TestBajoCosto_MontoNunca(t *testing.T) {
	o := porMonto()
	o.Participantes = []dominio.ItemOferta{deCategoria(1, 100_000, 99_000)}
	o.Items = o.Participantes
	if a, bajo, err := dominio.BajoCosto(o); err != nil || bajo {
		t.Fatalf("%+v %v %v", a, bajo, err)
	}
}

func linea(nombre string, milesimas, precio, importe, costo int64, motivo dominio.Motivo) dominio.LineaEjemplo {
	return dominio.LineaEjemplo{Descripcion: nombre, CantidadMilesimas: dinero.Milesimas(milesimas),
		PrecioCentavos: dinero.Centavos(precio), ImporteCentavos: dinero.Centavos(importe),
		CostoCentavos: dinero.Centavos(costo), Motivo: motivo}
}

// RN-18: el ticket de la lámina: $31.350, descuento $1.147,50 sobre $22.950, paga $30.202,50.
func TestArmarEjemplo_TicketDeLaLamina_RN18(t *testing.T) {
	queso := linea("Queso", 1500, 630_000, 945_000, 710_000, "")
	queso.Pesable = true
	lineas := []dominio.LineaEjemplo{
		linea("Yerba", 2000, 450_000, 900_000, 700_000, ""),
		queso,
		linea("Fideos", 3000, 150_000, 450_000, 330_000, ""),
		linea("Coca-Cola 2,25 L", 2000, 350_000, 700_000, 600_160, dominio.Motivo("YA_TIENE_OFERTA")),
		linea("Pan", 1000, 140_000, 140_000, 31_750, dominio.MotivoNoLlegaAlMargen),
	}
	e, err := dominio.ArmarEjemplo(lineas, 500, 630)
	if err != nil {
		t.Fatal(err)
	}
	if e.TotalCentavos != 3_135_000 || e.BaseCentavos != 2_295_000 || e.DescuentoCentavos != 114_750 || e.PagaCentavos != 3_020_250 {
		t.Fatalf("%+v", e)
	}
	// Costo $23.719,10: gana $6.483,40 (27,33 %); sin descuento $7.630,90; la comisión del 6,3 % son $1.902,76.
	if e.GanaCentavos != 648_340 || e.SinDescuentoGanaCentavos != 763_090 || e.ConComisionGanaCentavos != 458_064 ||
		e.GanaPB == nil || *e.GanaPB != 2733 {
		t.Fatalf("%+v", e)
	}
	for i, quiero := range []int64{45_000, 47_250, 22_500, 0, 0} {
		if int64(e.Lineas[i].DescuentoCentavos) != quiero {
			t.Errorf("renglón %d: descuento %d; quiero %d", i, e.Lineas[i].DescuentoCentavos, quiero)
		}
	}
	if e.Lineas[3].GanaCentavos != 99_840 || e.Lineas[3].Motivo != "YA_TIENE_OFERTA" {
		t.Errorf("%+v", e.Lineas[3])
	}
}

// RN-31: como en la caja, por unidad se trunca una y se multiplica; sin comisión cargada queda lo que gana.
func TestArmarEjemplo_TruncaPorUnidad_RN31(t *testing.T) {
	e, err := dominio.ArmarEjemplo([]dominio.LineaEjemplo{linea("P", 3000, 10_009, 30_027, 20_000, "")}, 500, 0)
	if err != nil {
		t.Fatal(err)
	}
	if e.DescuentoCentavos != 1_500 || e.PagaCentavos != 28_527 || e.ConComisionGanaCentavos != e.GanaCentavos || e.GanaCentavos != 8_527 {
		t.Fatalf("%+v", e)
	}
}
