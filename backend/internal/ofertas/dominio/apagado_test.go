// RN-25, CP-150 (T-NUE-157): cuándo una oferta queda bajo el costo y con qué datos avisa «Sacá el cartel».
//
// Contrato:
//
//	type Apagada struct {
//		Motivo                         string // SUBIO_COSTO | BAJO_COSTO (lo pone quien apaga)
//		Desde                          time.Time
//		ProductoID                     int64  // 0 = costo del conjunto (combo, cruzada)
//		ProductoNombre                 string // "" = conjunto
//		CostoCentavos, PrecioCentavos  dinero.Centavos // lo comparado (CANTIDAD: N × costo)
//		PorKilo                        bool
//	}
//	func BajoCosto(o Oferta) (Apagada, bool, error)
//	CartelColgado.Apagada *Apagada; AvisoCartel.Tipo (TERMINADA | APAGADA) y AvisoCartel.Apagada
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

// galletitas es la oferta de CP-150: $1.650,00 (precio normal $2.000,00).
func galletitas(costo int64) dominio.Oferta {
	o := baseOferta(dominio.TipoPrecio)
	o.PrecioCentavos = 165_000
	o.Items[0] = conCosto(o.Items[0], costo)
	return o
}

func comboCon(a, b dominio.ItemOferta) dominio.Oferta {
	o := baseOferta(dominio.TipoCombo) // $3.000,01
	o.Items = []dominio.ItemOferta{a, b}
	return o
}

// deGrupo arma una oferta de grupo con dos sabores de distinto costo; el barato va primero.
func deGrupo(tipo dominio.TipoOferta, costo1, costo2 int64) dominio.Oferta {
	o := baseOferta(tipo) // PRECIO $1.800; CANTIDAD 2 x $3.500
	o.Grupo = dominio.GrupoOferta{ID: 3, Nombre: "Yogures"}
	uno, dos := conCosto(itemNormal(50, dominio.RolItem, 1000, 200_000), costo1), conCosto(itemNormal(53, dominio.RolItem, 1000, 200_000), costo2)
	uno.Nombre, dos.Nombre = "Yogur frutilla", "Yogur vainilla"
	o.Items = []dominio.ItemOferta{uno, dos}
	return o
}

func TestBajoCosto_RN25(t *testing.T) {
	item := func(id, precio, costo int64) dominio.ItemOferta {
		return conCosto(itemNormal(id, dominio.RolItem, 1000, precio), costo)
	}
	estimado := func(it dominio.ItemOferta) dominio.ItemOferta {
		it.CostoCentavos, it.CostoReal, it.MargenEstimadoPB = 0, false, 0 // estimado = precio normal
		return it
	}
	kilo := func(costoKg int64, real bool) dominio.Oferta {
		o := baseOferta(dominio.TipoPrecio)
		o.PrecioCentavos = 1_000_000 // por kilo
		o.Items = []dominio.ItemOferta{pesable(61, dominio.RolItem, 1000, 1_200_000, costoKg, real, 0)}
		return o
	}
	deBaja := panManteca(200_000, 150_000, 30_000)
	deBaja.Items[0].PrecioNormalCentavos = 0

	casos := []struct {
		nombre         string
		o              dominio.Oferta
		bajo           bool
		costo, precio  int64
		porKilo        bool
		productoID     int64 // -1: no se controla
		productoNombre string
	}{
		{"CP-150 antes de subir", galletitas(138_000), false, 0, 0, false, 0, ""},
		{"CP-150 sube a $1.700", galletitas(170_000), true, 170_000, 165_000, false, -1, ""},
		{"igual al costo no apaga", galletitas(165_000), false, 0, 0, false, 0, ""},
		{"un centavo sobre el precio", galletitas(165_001), true, 165_001, 165_000, false, -1, ""},
		{"bajo el piso pero sobre el costo no apaga", galletitas(160_000), false, 0, 0, false, 0, ""},
		{"costo estimado nunca apaga", func() dominio.Oferta {
			o := galletitas(0)
			o.Items[0] = estimado(o.Items[0])
			return o
		}(), false, 0, 0, false, 0, ""},
		{"cantidad: 2 x costo igual al precio", yogures(350_000, 175_000), false, 0, 0, false, 0, ""},
		{"cantidad: 2 x costo pasa el precio", yogures(350_000, 175_001), true, 350_002, 350_000, false, -1, ""},
		{"combo por conjunto: uno solo no, la suma sí", comboCon(item(51, 180_000, 200_000), item(52, 150_000, 110_000)), true, 310_000, 300_001, false, 0, ""},
		{"combo: un producto bajo costo pero el conjunto no", comboCon(item(51, 180_000, 190_000), item(52, 150_000, 100_000)), false, 0, 0, false, 0, ""},
		{"combo: el estimado cuenta $0", comboCon(item(51, 180_000, 200_000), estimado(item(52, 150_000, 0))), false, 0, 0, false, 0, ""},
		{"combo: el costo real solo ya pasa el precio", comboCon(item(51, 180_000, 310_000), estimado(item(52, 150_000, 0))), true, 310_000, 300_001, false, 0, ""},
		// cruzada: precio = normal $3.000 − $300 = $2.700
		{"cruzada por conjunto: igual no apaga", panManteca(120_000, 150_000, 30_000), false, 0, 0, false, 0, ""},
		{"cruzada por conjunto bajo el costo", panManteca(120_001, 150_000, 30_000), true, 270_001, 270_000, false, 0, ""},
		{"cruzada con un producto dado de baja no se evalúa", deBaja, false, 0, 0, false, 0, ""},
		{"por kilo: se compara el kilo", kilo(1_100_000, true), true, 1_100_000, 1_000_000, true, -1, ""},
		{"por kilo: costo igual al precio", kilo(1_000_000, true), false, 0, 0, false, 0, ""},
		{"por kilo estimado", kilo(0, false), false, 0, 0, false, 0, ""},
		{"grupo: ninguno bajo el costo", deGrupo(dominio.TipoPrecio, 150_000, 180_000), false, 0, 0, false, 0, ""},
		{"grupo: alcanza con uno y no es el primero", deGrupo(dominio.TipoPrecio, 150_000, 190_000), true, 190_000, 180_000, false, 53, "Yogur vainilla"},
		{"grupo por cantidad: N x el costo de ese producto", deGrupo(dominio.TipoCantidad, 150_000, 180_000), true, 360_000, 350_000, false, 53, "Yogur vainilla"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a, bajo, err := dominio.BajoCosto(c.o)
			if err != nil || bajo != c.bajo {
				t.Fatalf("bajo = %v, %v; quiero %v", bajo, err, c.bajo)
			}
			if !c.bajo {
				return
			}
			if a.CostoCentavos != dinero.Centavos(c.costo) || a.PrecioCentavos != dinero.Centavos(c.precio) || a.PorKilo != c.porKilo {
				t.Errorf("costo %d, precio %d, por kilo %v; quiero %d, %d, %v", a.CostoCentavos, a.PrecioCentavos, a.PorKilo, c.costo, c.precio, c.porKilo)
			}
			if c.productoID >= 0 && (a.ProductoID != c.productoID || a.ProductoNombre != c.productoNombre) {
				t.Errorf("producto %d %q; quiero %d %q", a.ProductoID, a.ProductoNombre, c.productoID, c.productoNombre)
			}
		})
	}
}

// RN-25 CP-150 RF-16: la apagada avisa aunque siga vigente y sin cartel impreso, y le gana a la terminada.
func TestCartelColgado_Apagada_CP150(t *testing.T) {
	zona, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		t.Fatal(err)
	}
	hasta := time.Date(2026, 12, 20, 23, 59, 59, 999e6, zona)
	apagadaEn := time.Date(2026, 12, 18, 22, 30, 0, 0, zona) // en UTC ya es el 19
	impreso := time.Date(2026, 12, 17, 10, 0, 0, 0, zona)
	ap := dominio.Apagada{Motivo: "SUBIO_COSTO", Desde: apagadaEn.UTC(), CostoCentavos: 170_000, PrecioCentavos: 165_000}
	for _, c := range []struct {
		nombre, estado string
		impreso        time.Time
		ahora          time.Time
	}{
		{"vigente con cartel", "ACTIVA", impreso, apagadaEn},
		{"vigente sin cartel impreso", "ACTIVA", time.Time{}, apagadaEn},
		{"ya vencida: sigue el aviso del apagado", "ACTIVA", impreso, hasta.Add(48 * time.Hour)},
		{"terminada a mano: gana la apagada", "FINALIZADA", impreso, hasta},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			colgado := dominio.CartelColgado{OfertaID: 1, Titulo: "Oreo", Estado: c.estado, VigenciaHasta: hasta,
				ActualizadaEn: hasta, ImpresoEn: c.impreso, Apagada: &ap}
			a, ok := colgado.Aviso(c.ahora.UTC(), zona)
			if !ok || a.Tipo != "APAGADA" || a.OfertaID != 1 || a.Titulo != "Oreo" {
				t.Fatalf("aviso = %+v, %v", a, ok)
			}
			if !a.TerminoEn.Equal(apagadaEn) || a.TerminoDia != "2026-12-18" || !a.ImpresoEn.Equal(c.impreso) {
				t.Errorf("termino %v (%s), impreso %v", a.TerminoEn, a.TerminoDia, a.ImpresoEn)
			}
			if a.Apagada == nil || a.Apagada.Motivo != "SUBIO_COSTO" || a.Apagada.CostoCentavos != 170_000 || a.Apagada.PrecioCentavos != 165_000 {
				t.Errorf("datos del apagado = %+v", a.Apagada)
			}
		})
	}
	t.Run("sin apagar, la vencida es TERMINADA", func(t *testing.T) {
		colgado := dominio.CartelColgado{OfertaID: 1, Estado: "ACTIVA", VigenciaHasta: hasta, ActualizadaEn: impreso, ImpresoEn: impreso}
		a, ok := colgado.Aviso(hasta.Add(time.Hour).UTC(), zona)
		if !ok || a.Tipo != "TERMINADA" || a.Apagada != nil {
			t.Fatalf("aviso = %+v, %v", a, ok)
		}
	})
}
