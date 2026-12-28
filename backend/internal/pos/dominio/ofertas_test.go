// RF-14, RN-18 (oferta en la línea de venta), RN-08 (reparto exacto), RF-84
// (aviso de venta cruzada), CP-26, CP-59, AD-1, AD-3, @PC-5 HU-11, RNF-12:
// pruebas puras de tabla del dominio pos. T-PC5-01, tanda 1 (todas deben
// fallar hoy por símbolos inexistentes).
//
// Contrato que asumen estas pruebas (backend/internal/pos/dominio/ofertas.go):
//
//	type TipoOferta string // OfertaPrecio="PRECIO", OfertaCantidad="CANTIDAD", OfertaCombo="COMBO", OfertaCruzada="CRUZADA"
//	type RolOferta string  // RolItem="ITEM", RolDisparador="DISPARADOR", RolComplemento="COMPLEMENTO"
//	type ItemOfertaTicket struct {
//		ProductoID           int64
//		Rol                  RolOferta
//		CantidadMilesimas    dinero.Milesimas // unidades (1000 = 1) o gramos (pesable: 1 = 1 g)
//		PrecioNormalCentavos dinero.Centavos  // por unidad o por kg, al leer la oferta
//	}
//	type OfertaTicket struct { // lo que el puerto Ofertas le da a pos; ya filtrada por el servicio
//		ID                int64
//		Titulo            string
//		Tipo              TipoOferta
//		PrecioCentavos    dinero.Centavos        // PRECIO (unitario), CANTIDAD (por N unidades), COMBO (por conjunto)
//		CantidadMinima    int64                  // CANTIDAD: N unidades
//		DescuentoCentavos dinero.Centavos        // CRUZADA: por juego (excluyente con DescuentoPB)
//		DescuentoPB       dinero.PuntosBasicos   // CRUZADA: % sobre el complemento del juego, truncado
//		VigenciaDesde     time.Time              // para desempatar «la más reciente»
//		Items             []ItemOfertaTicket
//	}
//
//	// ProductoTicket gana OfertaID *int64 (la oferta que le toca a la línea que nace).
//	// Devuelve p con la oferta que le toca: de las ofertas PRECIO, CANTIDAD o COMBO
//	// que lo incluyen y CONVIENEN a nivel unidad (PRECIO: precio < normal; CANTIDAD:
//	// precio < N×normal; COMBO: precio < Σ cantidad×normal), la de VigenciaDesde mayor
//	// (empate: mayor ID). Pone OfertaID y, solo en PRECIO, PrecioVentaCentavos = precio
//	// de la oferta. Si ninguna conviene, p vuelve igual (OfertaID nil, AD-1).
//	func (p ProductoTicket) ConOferta(ofertas []OfertaTicket) ProductoTicket
//
//	// AplicarOfertas recalcula desde cero los AJUSTE de oferta de las ofertas pasadas
//	// (las de otras ofertas no se tocan) y devuelve los cambios: primero los ajustes
//	// anulados (CantidadMilesimas 0, ImporteCentavos 0) y después los nuevos (ID
//	// siguiente, Tipo AJUSTE, OfertaID, ItemAjustadoID, Descripcion "Oferta: <Titulo>",
//	// Cantidad 1000, UnidadesPorPack 1, PrecioUnitario = Importe < 0, CreatedAt = ahora
//	// UTC a ms). Un ajuste vigente con el mismo monto no es un cambio. Recalcula
//	// totales; no marca TieneAjuste (solo cuentan los ajustes propios del cajero).
//	// Idempotente. Si una línea quedara con neto <= 0 devuelve *Error datos_invalidos
//	// con el mensaje de MsgOfertaNetoCero y la venta no cambia.
//	//   CANTIDAD/COMBO/PRECIO: participan las líneas activas con OfertaID == oferta.ID
//	//   (cada línea tiene a lo sumo una oferta: la que ya trae). Solo si conviene (AD-1).
//	//   CRUZADA: participa el complemento por ProductoID, solo en líneas con OfertaID nil.
//	func (v *Venta) AplicarOfertas(ofertas []OfertaTicket, ahora time.Time) ([]ItemVenta, error)
//
//	const MsgOfertaNetoCero = "Ese producto tiene un descuento que, con la oferta, lo deja en $0 o menos: sacá el descuento primero."
//	const MsgAjusteOfertaSupr = "El descuento de la oferta se quita solo: sacá el producto que lo da."
//	// SuprimirItem sobre un AJUSTE con OfertaID != nil → *Error datos_invalidos con MsgAjusteOfertaSupr.
//
//	type AvisoCruzada struct {
//		OfertaID                     int64
//		Titulo                       string
//		DescuentoCentavos            dinero.Centavos
//		ComplementoProductoID        int64
//		ComplementoCantidadMilesimas dinero.Milesimas
//	}
//	// Como mucho un candidato: la CRUZADA (más reciente por VigenciaDesde, después ID)
//	// con todos los disparadores completos (cantidad >= la pedida) y sin complemento
//	// presente en el ticket. nil si la venta no está EnCurso (EsperandoPago, etc.).
//	func (v *Venta) AvisoCruzada(ofertas []OfertaTicket, pasa func(ofertaID int64) bool) *AvisoCruzada
package dominio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

var ofAhora = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

const (
	ofYogur = 50
	ofFideo = 51
	ofSalsa = 52
	ofPan   = 60
	ofQueso = 61
)

func ofLinea(id, prod int64, oferta *int64, unidades int64, precio int64) dominio.ItemVenta {
	cant := dinero.Milesimas(unidades * 1000)
	imp, _ := dinero.ImporteLinea(dinero.Centavos(precio), cant)
	return dominio.ItemVenta{ID: id, ProductoID: ptrID(prod), OfertaID: oferta, Tipo: dominio.ItemProducto,
		Descripcion: "P", CantidadMilesimas: cant, UnidadesPorPack: 1,
		PrecioUnitarioCentavos: dinero.Centavos(precio), ImporteCentavos: imp}
}

func ofPesable(id, prod int64, oferta *int64, gramos int64, precioKg int64) dominio.ItemVenta {
	cant := dinero.Milesimas(gramos)
	imp, _ := dinero.ImporteLinea(dinero.Centavos(precioKg), cant)
	return dominio.ItemVenta{ID: id, ProductoID: ptrID(prod), OfertaID: oferta, Tipo: dominio.ItemPesable,
		Descripcion: "Q", CantidadMilesimas: cant, UnidadesPorPack: 1,
		PrecioUnitarioCentavos: dinero.Centavos(precioKg), ImporteCentavos: imp}
}

func ofVenta(t *testing.T, items ...dominio.ItemVenta) *dominio.Venta {
	t.Helper()
	v := &dominio.Venta{Estado: dominio.VentaEnCurso, Items: items}
	if err := v.RecalcularTotales(); err != nil {
		t.Fatal(err)
	}
	return v
}

func ofItem(prod int64, rol dominio.RolOferta, cant int64, precio int64) dominio.ItemOfertaTicket {
	return dominio.ItemOfertaTicket{ProductoID: prod, Rol: rol, CantidadMilesimas: dinero.Milesimas(cant), PrecioNormalCentavos: dinero.Centavos(precio)}
}

func ofYogures(id int64, precio int64) dominio.OfertaTicket {
	return dominio.OfertaTicket{ID: id, Titulo: "2 Yogures", Tipo: dominio.OfertaCantidad, PrecioCentavos: dinero.Centavos(precio),
		CantidadMinima: 2, Items: []dominio.ItemOfertaTicket{ofItem(ofYogur, dominio.RolItem, 1000, 200_000)}}
}

func ofCombo() dominio.OfertaTicket {
	return dominio.OfertaTicket{ID: 8, Titulo: "Fideos con salsa", Tipo: dominio.OfertaCombo, PrecioCentavos: 300_001,
		Items: []dominio.ItemOfertaTicket{ofItem(ofFideo, dominio.RolItem, 1000, 180_000), ofItem(ofSalsa, dominio.RolItem, 1000, 150_000)}}
}

func ofCruzada(id int64, descCent int64, descPB int64) dominio.OfertaTicket {
	return dominio.OfertaTicket{ID: id, Titulo: "Pan con queso", Tipo: dominio.OfertaCruzada, Vigente: true,
		DescuentoCentavos: dinero.Centavos(descCent), DescuentoPB: dinero.PuntosBasicos(descPB),
		VigenciaDesde: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		Items:         []dominio.ItemOfertaTicket{ofItem(ofPan, dominio.RolDisparador, 1000, 100_000), ofItem(ofQueso, dominio.RolComplemento, 100, 1_200_000)}}
}

// ajustes de oferta activos (cantidad > 0) de una oferta, en orden.
func ofAjustes(v *dominio.Venta, ofertaID int64) []dominio.ItemVenta {
	var out []dominio.ItemVenta
	for _, it := range v.Items {
		if it.Tipo == dominio.ItemAjuste && it.CantidadMilesimas > 0 && it.OfertaID != nil && *it.OfertaID == ofertaID {
			out = append(out, it)
		}
	}
	return out
}

func ofSinCambios(t *testing.T, cambios []dominio.ItemVenta, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(cambios) != 0 {
		t.Fatalf("no tenía que haber cambios: %+v", cambios)
	}
}

// RF-14 RN-18 CP-26 @PC-5 HU-11 "La oferta se aplica en caja": 2x$3.500.
func TestAplicarOfertas_PrecioCantidadCombo(t *testing.T) {
	yog := ofYogures(7, 350_000)

	t.Run("CANTIDAD: 2 yogures a $3.500 suman $3.500 con un AJUSTE de -$500", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofYogur, ptrID(7), 2, 200_000))
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{yog}, ofAhora)
		if err != nil || len(cambios) != 1 {
			t.Fatalf("cambios=%+v err=%v; quiero 1 ajuste", cambios, err)
		}
		aj := cambios[0]
		if aj.Tipo != dominio.ItemAjuste || aj.ImporteCentavos != -50_000 || aj.PrecioUnitarioCentavos != -50_000 ||
			aj.CantidadMilesimas != 1000 || aj.UnidadesPorPack != 1 || aj.Descripcion != "Oferta: 2 Yogures" {
			t.Errorf("ajuste mal formado: %+v", aj)
		}
		if aj.OfertaID == nil || *aj.OfertaID != 7 || aj.ItemAjustadoID == nil || *aj.ItemAjustadoID != 1 || aj.ID != 2 {
			t.Errorf("ajuste debe llevar oferta 7, item ajustado 1 e ID 2: %+v", aj)
		}
		if !aj.CreatedAt.Equal(ofAhora) {
			t.Errorf("CreatedAt = %v", aj.CreatedAt)
		}
		if v.TotalBrutoCentavos != 400_000 || v.AjustesCentavos != -50_000 || v.TotalFinalCentavos != 350_000 {
			t.Errorf("totales bruto/ajustes/final = %d/%d/%d; quiero 400000/-50000/350000", v.TotalBrutoCentavos, v.AjustesCentavos, v.TotalFinalCentavos)
		}
		if v.Items[0].TieneAjuste {
			t.Errorf("el ajuste de oferta no marca TieneAjuste (solo los propios del cajero)")
		}
	})

	t.Run("CANTIDAD: 1, 3 y 4 unidades", func(t *testing.T) {
		for _, c := range []struct {
			unidades int64
			total    dinero.Centavos
			ajuste   dinero.Centavos
		}{{1, 200_000, 0}, {3, 550_000, -50_000}, {4, 700_000, -100_000}} {
			v := ofVenta(t, ofLinea(1, ofYogur, ptrID(7), c.unidades, 200_000))
			if _, err := v.AplicarOfertas([]dominio.OfertaTicket{yog}, ofAhora); err != nil {
				t.Fatal(err)
			}
			if v.TotalFinalCentavos != c.total || v.AjustesCentavos != c.ajuste {
				t.Errorf("%d u: total=%d ajustes=%d; quiero %d/%d", c.unidades, v.TotalFinalCentavos, v.AjustesCentavos, c.total, c.ajuste)
			}
		}
	})

	t.Run("de 2 a 4 unidades anula el ajuste viejo y agrega uno nuevo; reaplicar no cambia nada", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofYogur, ptrID(7), 2, 200_000))
		if _, err := v.AplicarOfertas([]dominio.OfertaTicket{yog}, ofAhora); err != nil {
			t.Fatal(err)
		}
		v.Items[0] = ofLinea(1, ofYogur, ptrID(7), 4, 200_000)
		if err := v.RecalcularTotales(); err != nil {
			t.Fatal(err)
		}
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{yog}, ofAhora)
		if err != nil || len(cambios) != 2 {
			t.Fatalf("cambios=%+v err=%v; quiero anulado + nuevo", cambios, err)
		}
		if cambios[0].ID != 2 || cambios[0].CantidadMilesimas != 0 || cambios[0].ImporteCentavos != 0 {
			t.Errorf("primero va el ajuste viejo anulado: %+v", cambios[0])
		}
		if cambios[1].ID != 3 || cambios[1].ImporteCentavos != -100_000 {
			t.Errorf("después el nuevo de -$1.000: %+v", cambios[1])
		}
		if v.TotalFinalCentavos != 700_000 {
			t.Errorf("total = %d; quiero 700000", v.TotalFinalCentavos)
		}
		cambios, err = v.AplicarOfertas([]dominio.OfertaTicket{yog}, ofAhora)
		ofSinCambios(t, cambios, err)
	})

	t.Run("PRECIO: la línea nace con el precio de la oferta y no lleva ajuste", func(t *testing.T) {
		of := dominio.OfertaTicket{ID: 3, Titulo: "Yogur a $1.800", Tipo: dominio.OfertaPrecio, PrecioCentavos: 180_000,
			Items: []dominio.ItemOfertaTicket{ofItem(ofYogur, dominio.RolItem, 1000, 200_000)}}
		p := dominio.ProductoTicket{ProductoID: ofYogur, RubroID: 1, Nombre: "Yogur", Tipo: "NORMAL",
			PrecioVentaCentavos: ptrCentavos(200_000), CostoCentavos: 120_000, CostoReal: true, UnidadesPorPack: 1}
		po := p.ConOferta([]dominio.OfertaTicket{of})
		if po.OfertaID == nil || *po.OfertaID != 3 || po.PrecioVentaCentavos == nil || *po.PrecioVentaCentavos != 180_000 {
			t.Fatalf("ConOferta = %+v; quiero oferta 3 a 180000", po)
		}
		v := &dominio.Venta{Estado: dominio.VentaEnCurso}
		it, _, err := v.AgregarProducto(po, 1, true, ofAhora)
		if err != nil || it.OfertaID == nil || *it.OfertaID != 3 || it.PrecioUnitarioCentavos != 180_000 {
			t.Fatalf("línea = %+v err=%v", it, err)
		}
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{of}, ofAhora)
		ofSinCambios(t, cambios, err)
		if v.TotalFinalCentavos != 180_000 {
			t.Errorf("total = %d; quiero 180000", v.TotalFinalCentavos)
		}
	})

	t.Run("COMBO con reparto exacto: $3.300 de normal a $3.000,01", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofFideo, ptrID(8), 1, 180_000), ofLinea(2, ofSalsa, ptrID(8), 1, 150_000))
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{ofCombo()}, ofAhora)
		if err != nil || len(cambios) != 2 {
			t.Fatalf("cambios=%+v err=%v", cambios, err)
		}
		// D = 29.999; Fideos 16.363 + 1 de resto (mayor importe), Salsa 13.635.
		if cambios[0].ImporteCentavos != -16_364 || *cambios[0].ItemAjustadoID != 1 ||
			cambios[1].ImporteCentavos != -13_635 || *cambios[1].ItemAjustadoID != 2 {
			t.Errorf("reparto = %d y %d; quiero -16364 y -13635", cambios[0].ImporteCentavos, cambios[1].ImporteCentavos)
		}
		if v.TotalFinalCentavos != 300_001 {
			t.Errorf("total = %d; quiero 300001", v.TotalFinalCentavos)
		}
	})

	t.Run("COMBO con 2 fideos y 3 salsas: 2 juegos, la suma del descuento es exacta", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofFideo, ptrID(8), 2, 180_000), ofLinea(2, ofSalsa, ptrID(8), 3, 150_000))
		if _, err := v.AplicarOfertas([]dominio.OfertaTicket{ofCombo()}, ofAhora); err != nil {
			t.Fatal(err)
		}
		if v.AjustesCentavos != -59_998 || v.TotalFinalCentavos != 750_002 {
			t.Errorf("ajustes=%d total=%d; quiero -59998 y 750002", v.AjustesCentavos, v.TotalFinalCentavos)
		}
	})

	t.Run("COMBO incompleto (sin salsa) no descuenta", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofFideo, ptrID(8), 2, 180_000))
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{ofCombo()}, ofAhora)
		ofSinCambios(t, cambios, err)
	})
}

// RN-18 RF-84 escenario «Venta cruzada con piso de margen» (pan dispara, queso
// por peso es el complemento: 100 g con -$300).
func TestAplicarOfertas_Cruzada(t *testing.T) {
	cruz := ofCruzada(9, 30_000, 0)
	queso := func(id int64, gramos int64) dominio.ItemVenta { return ofPesable(id, ofQueso, nil, gramos, 1_200_000) }

	t.Run("1 pan + 100 g: ajuste -$300 sobre el queso", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000), queso(2, 100))
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{cruz}, ofAhora)
		if err != nil || len(cambios) != 1 || cambios[0].ImporteCentavos != -30_000 || *cambios[0].ItemAjustadoID != 2 ||
			cambios[0].OfertaID == nil || *cambios[0].OfertaID != 9 {
			t.Fatalf("cambios=%+v err=%v", cambios, err)
		}
		if v.TotalFinalCentavos != 190_000 {
			t.Errorf("total = %d; quiero 190000", v.TotalFinalCentavos)
		}
	})

	t.Run("sin el disparador no hay descuento", func(t *testing.T) {
		v := ofVenta(t, queso(1, 100))
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{cruz}, ofAhora)
		ofSinCambios(t, cambios, err)
	})

	t.Run("veces = mín(disparador/mínimo): 2 panes y 100 g cubren media tanda, 2 panes y 250 g cubren todo", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofPan, nil, 2, 100_000), queso(2, 100))
		if _, err := v.AplicarOfertas([]dominio.OfertaTicket{cruz}, ofAhora); err != nil {
			t.Fatal(err)
		}
		if v.AjustesCentavos != -30_000 { // 60.000 × 100 / 200
			t.Errorf("2 panes + 100 g: ajustes=%d; quiero -30000", v.AjustesCentavos)
		}
		v = ofVenta(t, ofLinea(1, ofPan, nil, 2, 100_000), queso(2, 250))
		if _, err := v.AplicarOfertas([]dominio.OfertaTicket{cruz}, ofAhora); err != nil {
			t.Fatal(err)
		}
		if v.AjustesCentavos != -60_000 {
			t.Errorf("2 panes + 250 g: ajustes=%d; quiero -60000", v.AjustesCentavos)
		}
	})

	t.Run("varias pesadas: 60 g y 70 g reparten acumulados truncados (-$180 y -$120)", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000), queso(2, 60), queso(3, 70))
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{cruz}, ofAhora)
		if err != nil || len(cambios) != 2 || cambios[0].ImporteCentavos != -18_000 || cambios[1].ImporteCentavos != -12_000 {
			t.Fatalf("cambios=%+v err=%v; quiero -18000 y -12000", cambios, err)
		}
		if v.AjustesCentavos != -30_000 {
			t.Errorf("suma = %d; quiero -30000 exacta", v.AjustesCentavos)
		}
	})

	t.Run("porcentaje: 10 % del complemento del juego, truncado al centavo", func(t *testing.T) {
		pct := ofCruzada(9, 0, 1000)
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000), ofPesable(2, ofQueso, nil, 100, 1_233_333))
		// 100 g × $12.333,33/kg = 123.333; × 10 % = 12.333,3 → 12.333.
		if _, err := v.AplicarOfertas([]dominio.OfertaTicket{pct}, ofAhora); err != nil {
			t.Fatal(err)
		}
		if v.AjustesCentavos != -12_333 {
			t.Errorf("ajustes = %d; quiero -12333", v.AjustesCentavos)
		}
	})

	t.Run("tope: la línea nunca queda en $0", func(t *testing.T) {
		grande := ofCruzada(9, 300_000, 0) // más que los $1.200 del complemento
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000), queso(2, 100))
		if _, err := v.AplicarOfertas([]dominio.OfertaTicket{grande}, ofAhora); err != nil {
			t.Fatal(err)
		}
		if v.AjustesCentavos != -119_999 { // importe 120.000 menos 1 centavo
			t.Errorf("ajustes = %d; quiero -119999", v.AjustesCentavos)
		}
	})

	t.Run("sin acumular: reaplicar es idempotente", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000), queso(2, 100))
		if _, err := v.AplicarOfertas([]dominio.OfertaTicket{cruz}, ofAhora); err != nil {
			t.Fatal(err)
		}
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{cruz}, ofAhora)
		ofSinCambios(t, cambios, err)
		if len(ofAjustes(v, 9)) != 1 || v.TotalFinalCentavos != 190_000 {
			t.Errorf("ajustes activos=%d total=%d", len(ofAjustes(v, 9)), v.TotalFinalCentavos)
		}
	})
}

// RN-18 CP-59: quitar un disparador quita el ajuste y el total vuelve al normal.
func TestCP59_QuitarDisparadorQuitaAjuste(t *testing.T) {
	cruz := ofCruzada(9, 30_000, 0)
	v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000), ofPesable(2, ofQueso, nil, 100, 1_200_000))
	if _, err := v.AplicarOfertas([]dominio.OfertaTicket{cruz}, ofAhora); err != nil {
		t.Fatal(err)
	}
	if v.TotalFinalCentavos != 190_000 {
		t.Fatalf("con el pan, total = %d; quiero 190000", v.TotalFinalCentavos)
	}
	if _, err := v.SuprimirItem(1); err != nil {
		t.Fatal(err)
	}
	cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{cruz}, ofAhora)
	if err != nil || len(cambios) != 1 || cambios[0].CantidadMilesimas != 0 || cambios[0].ImporteCentavos != 0 {
		t.Fatalf("cambios=%+v err=%v; quiero el ajuste anulado", cambios, err)
	}
	if len(ofAjustes(v, 9)) != 0 || v.TotalFinalCentavos != 120_000 || v.AjustesCentavos != 0 {
		t.Errorf("ajustes activos=%d ajustes=%d total=%d; quiero 0, 0 y 120000", len(ofAjustes(v, 9)), v.AjustesCentavos, v.TotalFinalCentavos)
	}
}

// RN-18: el descuento de oferta no se suprime a mano; se quita sacando el producto.
func TestSuprimirItem_AjusteDeOferta(t *testing.T) {
	v := ofVenta(t, ofLinea(1, ofYogur, ptrID(7), 2, 200_000))
	if _, err := v.AplicarOfertas([]dominio.OfertaTicket{ofYogures(7, 350_000)}, ofAhora); err != nil {
		t.Fatal(err)
	}
	_, err := v.SuprimirItem(2)
	var e *dominio.Error
	if !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos ||
		e.Mensaje != "El descuento de la oferta se quita solo: sacá el producto que lo da." {
		t.Fatalf("err = %v", err)
	}
	if v.TotalFinalCentavos != 350_000 {
		t.Errorf("el ticket no debía cambiar: total = %d", v.TotalFinalCentavos)
	}
}

// ofTodas: todas las ofertas se pueden avisar.
func ofTodas(int64) bool { return true }

// RF-84 (auditoría 2026-12-26, B-013): el aviso anuncia lo que se ahorra de verdad. Pan a $1.000, 100 g de queso a
// $1.200 y una cruzada de $300 sobre el queso.
func TestAvisoCruzada_AhorroReal_B013(t *testing.T) {
	cruz := ofCruzada(9, 30_000, 0)
	t0 := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

	t.Run("el pan ya está en oferta a $800: la cruzada la pisa y ahorra $100, no $300", func(t *testing.T) {
		panBarato := dominio.OfertaTicket{ID: 20, Titulo: "Pan barato", Tipo: dominio.OfertaPrecio, Vigente: true, PrecioCentavos: 80_000,
			VigenciaDesde: cruz.VigenciaDesde, Items: []dominio.ItemOfertaTicket{ofItem(ofPan, dominio.RolItem, 1000, 100_000)}}
		ofertas := []dominio.OfertaTicket{panBarato, cruz}
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000))
		if _, err := v.AplicarOfertas(ofertas, t0); err != nil || v.TotalFinalCentavos != 80_000 {
			t.Fatalf("antes del queso: total %d, err %v; quiero el pan a $800", v.TotalFinalCentavos, err)
		}
		a := v.AvisoCruzada(ofertas, ofTodas)
		if a == nil || a.OfertaID != 9 || a.DescuentoCentavos != 10_000 {
			t.Fatalf("aviso = %+v; quiero la oferta 9 con $100 de ahorro", a)
		}
		// Lo que se cobra de verdad al sumar el queso: $1.000 + $1.200 − $300 = $1.900, $100 menos que $800 + $1.200.
		v.Items = append(v.Items, ofPesable(2, ofQueso, nil, 100, 1_200_000))
		if err := v.RecalcularTotales(); err != nil {
			t.Fatal(err)
		}
		if _, err := v.AplicarOfertas(ofertas, t0); err != nil || v.TotalFinalCentavos != 190_000 {
			t.Fatalf("con el queso: total %d, err %v; quiero $1.900", v.TotalFinalCentavos, err)
		}
	})
	t.Run("el queso tiene una oferta que ahorra $400: la cruzada no entraría y no se avisa", func(t *testing.T) {
		quesoBarato := dominio.OfertaTicket{ID: 21, Titulo: "Queso barato", Tipo: dominio.OfertaPrecio, Vigente: true, PrecioCentavos: 800_000,
			VigenciaDesde: cruz.VigenciaDesde, Items: []dominio.ItemOfertaTicket{{ProductoID: ofQueso, Rol: dominio.RolItem, CantidadMilesimas: 1000, PrecioNormalCentavos: 1_200_000, Pesable: true}}}
		ofertas := []dominio.OfertaTicket{quesoBarato, cruz}
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000))
		if a := v.AvisoCruzada(ofertas, ofTodas); a != nil {
			t.Fatalf("aviso = %+v; quiero ninguno", a)
		}
		// Y de verdad no entra: con el queso en el ticket gana la oferta del queso.
		v.Items = append(v.Items, ofPesable(2, ofQueso, nil, 100, 1_200_000))
		if err := v.RecalcularTotales(); err != nil {
			t.Fatal(err)
		}
		if _, err := v.AplicarOfertas(ofertas, t0); err != nil || v.TotalFinalCentavos != 180_000 || len(ofAjustes(v, 9)) != 0 {
			t.Fatalf("con el queso: total %d, ajustes de la cruzada %d, err %v; quiero $1.800 y ninguno", v.TotalFinalCentavos, len(ofAjustes(v, 9)), err)
		}
	})
	// Revisor de dinero: lo que se pagaría sin la cruzada también cuenta las ofertas por cantidad y los combos.
	t.Run("el complemento tiene una oferta por cantidad: se anuncia la diferencia con esa oferta", func(t *testing.T) {
		// Cruzada: con un pan, 2 quesos (por unidad, $1.200) con $700 menos. Además «2 quesos por $1.800».
		cruzada := dominio.OfertaTicket{ID: 9, Titulo: "Pan con 2 quesos", Tipo: dominio.OfertaCruzada, Vigente: true, DescuentoCentavos: 70_000,
			VigenciaDesde: cruz.VigenciaDesde,
			Items:         []dominio.ItemOfertaTicket{ofItem(ofPan, dominio.RolDisparador, 1000, 100_000), ofItem(ofQueso, dominio.RolComplemento, 2000, 120_000)}}
		dosQuesos := dominio.OfertaTicket{ID: 22, Titulo: "2 quesos", Tipo: dominio.OfertaCantidad, Vigente: true, PrecioCentavos: 180_000, CantidadMinima: 2,
			VigenciaDesde: cruz.VigenciaDesde, Items: []dominio.ItemOfertaTicket{ofItem(ofQueso, dominio.RolItem, 1000, 120_000)}}
		ofertas := []dominio.OfertaTicket{dosQuesos, cruzada}
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000))
		// Sin la cruzada: $1.000 + $1.800 = $2.800. Con ella: $1.000 + $2.400 − $700 = $2.700.
		if a := v.AvisoCruzada(ofertas, ofTodas); a == nil || a.DescuentoCentavos != 10_000 {
			t.Fatalf("aviso = %+v; quiero $100", a)
		}
		v.Items = append(v.Items, ofLinea(2, ofQueso, nil, 2, 120_000))
		if err := v.RecalcularTotales(); err != nil {
			t.Fatal(err)
		}
		if _, err := v.AplicarOfertas(ofertas, t0); err != nil || v.TotalFinalCentavos != 270_000 {
			t.Fatalf("con los quesos: total %d, err %v; quiero $2.700", v.TotalFinalCentavos, err)
		}
	})
	t.Run("hay un combo con los mismos productos: se anuncia la diferencia con el combo", func(t *testing.T) {
		// Pan $1.000 y un queso por unidad a $1.200. Combo pan + queso a $2.000 y cruzada de $300 sobre el queso.
		cruzada := dominio.OfertaTicket{ID: 9, Titulo: "Pan con queso", Tipo: dominio.OfertaCruzada, Vigente: true, DescuentoCentavos: 30_000,
			VigenciaDesde: cruz.VigenciaDesde,
			Items:         []dominio.ItemOfertaTicket{ofItem(ofPan, dominio.RolDisparador, 1000, 100_000), ofItem(ofQueso, dominio.RolComplemento, 1000, 120_000)}}
		combo := dominio.OfertaTicket{ID: 23, Titulo: "Combo pan y queso", Tipo: dominio.OfertaCombo, Vigente: true, PrecioCentavos: 200_000,
			VigenciaDesde: cruz.VigenciaDesde,
			Items:         []dominio.ItemOfertaTicket{ofItem(ofPan, dominio.RolItem, 1000, 100_000), ofItem(ofQueso, dominio.RolItem, 1000, 120_000)}}
		ofertas := []dominio.OfertaTicket{combo, cruzada}
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000))
		// Sin la cruzada entra el combo: $2.000. Con ella: $1.000 + $1.200 − $300 = $1.900.
		if a := v.AvisoCruzada(ofertas, ofTodas); a == nil || a.DescuentoCentavos != 10_000 {
			t.Fatalf("aviso = %+v; quiero $100", a)
		}
		v.Items = append(v.Items, ofLinea(2, ofQueso, nil, 1, 120_000))
		if err := v.RecalcularTotales(); err != nil {
			t.Fatal(err)
		}
		if _, err := v.AplicarOfertas(ofertas, t0); err != nil || v.TotalFinalCentavos != 190_000 {
			t.Fatalf("con el queso: total %d, err %v; quiero $1.900", v.TotalFinalCentavos, err)
		}
	})
	t.Run("dos cruzadas iguales no se tapan entre sí: se avisa una con su descuento", func(t *testing.T) {
		otra := ofCruzada(10, 30_000, 0)
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000))
		if a := v.AvisoCruzada([]dominio.OfertaTicket{cruz, otra}, ofTodas); a == nil || a.DescuentoCentavos != 30_000 {
			t.Fatalf("aviso = %+v; quiero un aviso de $300", a)
		}
	})
	t.Run("la que no se puede avisar cuenta igual para el ahorro", func(t *testing.T) {
		panBarato := dominio.OfertaTicket{ID: 20, Titulo: "Pan barato", Tipo: dominio.OfertaPrecio, Vigente: true, PrecioCentavos: 80_000,
			VigenciaDesde: cruz.VigenciaDesde, Items: []dominio.ItemOfertaTicket{ofItem(ofPan, dominio.RolItem, 1000, 100_000)}}
		ofertas := []dominio.OfertaTicket{panBarato, cruz}
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000))
		if _, err := v.AplicarOfertas(ofertas, t0); err != nil {
			t.Fatal(err)
		}
		soloLaCruzada := func(id int64) bool { return id == 9 }
		if a := v.AvisoCruzada(ofertas, soloLaCruzada); a == nil || a.DescuentoCentavos != 10_000 {
			t.Fatalf("aviso = %+v; quiero $100", a)
		}
		if a := v.AvisoCruzada(ofertas, func(int64) bool { return false }); a != nil {
			t.Fatalf("aviso = %+v; la cruzada no pasa el filtro", a)
		}
	})
}

// RF-84: como mucho un aviso, nada con el cobro abierto, nada si el complemento ya está.
func TestAvisoCruzada_UnoSinCobroAbierto(t *testing.T) {
	cruz := ofCruzada(9, 30_000, 0)

	t.Run("pan sin queso: propone 100 g de queso con -$300", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000))
		a := v.AvisoCruzada([]dominio.OfertaTicket{cruz}, ofTodas)
		if a == nil || a.OfertaID != 9 || a.Titulo != "Pan con queso" || a.DescuentoCentavos != 30_000 ||
			a.ComplementoProductoID != ofQueso || a.ComplementoCantidadMilesimas != 100 {
			t.Fatalf("aviso = %+v", a)
		}
	})
	t.Run("descuento en porcentaje: se informa en centavos sobre el complemento", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000))
		a := v.AvisoCruzada([]dominio.OfertaTicket{ofCruzada(9, 0, 1000)}, ofTodas)
		if a == nil || a.DescuentoCentavos != 12_000 { // 100 g × $12.000/kg = 120.000 × 10 %
			t.Fatalf("aviso = %+v; quiero descuento 12000", a)
		}
	})
	t.Run("nada con el cobro abierto (EsperandoPago)", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000))
		v.Estado = dominio.VentaEsperandoPago
		if a := v.AvisoCruzada([]dominio.OfertaTicket{cruz}, ofTodas); a != nil {
			t.Errorf("aviso con cobro abierto: %+v", a)
		}
	})
	t.Run("nada si el complemento ya está en el ticket", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000), ofPesable(2, ofQueso, nil, 100, 1_200_000))
		if a := v.AvisoCruzada([]dominio.OfertaTicket{cruz}, ofTodas); a != nil {
			t.Errorf("aviso con complemento presente: %+v", a)
		}
	})
	t.Run("nada sin disparador, con disparador incompleto o sin ofertas", func(t *testing.T) {
		if a := ofVenta(t, ofLinea(1, ofYogur, nil, 1, 200_000)).AvisoCruzada([]dominio.OfertaTicket{cruz}, ofTodas); a != nil {
			t.Errorf("sin disparador: %+v", a)
		}
		dos := ofCruzada(9, 30_000, 0)
		dos.Items[0].CantidadMilesimas = 2000
		if a := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000)).AvisoCruzada([]dominio.OfertaTicket{dos}, ofTodas); a != nil {
			t.Errorf("disparador incompleto (1 de 2): %+v", a)
		}
		if a := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000)).AvisoCruzada(nil, ofTodas); a != nil {
			t.Errorf("sin ofertas: %+v", a)
		}
	})
	t.Run("con dos candidatas que no se pisan gana la más reciente (después, el mayor ID)", func(t *testing.T) {
		vieja := ofCruzada(9, 30_000, 0)
		otra := func(id int64, desc int64) dominio.OfertaTicket {
			o := ofCruzada(id, desc, 0)
			o.Titulo = "Fideos con salsa"
			o.Items = []dominio.ItemOfertaTicket{ofItem(ofFideo, dominio.RolDisparador, 1000, 180_000), ofItem(ofSalsa, dominio.RolComplemento, 1000, 150_000)}
			return o
		}
		nueva := otra(10, 20_000)
		nueva.VigenciaDesde = vieja.VigenciaDesde.Add(24 * time.Hour)
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000), ofLinea(2, ofFideo, nil, 1, 180_000))
		if a := v.AvisoCruzada([]dominio.OfertaTicket{vieja, nueva}, ofTodas); a == nil || a.OfertaID != 10 || a.DescuentoCentavos != 20_000 {
			t.Errorf("aviso = %+v; quiero la oferta 10 con $200", a)
		}
		if a := v.AvisoCruzada([]dominio.OfertaTicket{vieja, otra(11, 10_000)}, ofTodas); a == nil || a.OfertaID != 11 {
			t.Errorf("aviso = %+v; quiero la oferta 11 (mismo desde, mayor ID)", a)
		}
	})
	// B-013: dos cruzadas sobre el mismo pan y el mismo queso no se acumulan; al sumar el queso entra la que más
	// descuenta. El aviso nombra esa y su importe, no la más reciente con un importe que no se va a aplicar.
	t.Run("con dos candidatas que se pisan avisa la que de verdad entra", func(t *testing.T) {
		vieja := ofCruzada(9, 30_000, 0)
		nueva := ofCruzada(10, 20_000, 0)
		nueva.VigenciaDesde = vieja.VigenciaDesde.Add(24 * time.Hour)
		ofertas := []dominio.OfertaTicket{vieja, nueva}
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000))
		if a := v.AvisoCruzada(ofertas, ofTodas); a == nil || a.OfertaID != 9 || a.DescuentoCentavos != 30_000 {
			t.Errorf("aviso = %+v; quiero la oferta 9 con $300", a)
		}
		v.Items = append(v.Items, ofPesable(2, ofQueso, nil, 100, 1_200_000))
		if err := v.RecalcularTotales(); err != nil {
			t.Fatal(err)
		}
		if _, err := v.AplicarOfertas(ofertas, time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)); err != nil || len(ofAjustes(v, 9)) != 1 || len(ofAjustes(v, 10)) != 0 {
			t.Fatalf("al sumar el queso: ajustes de la 9 = %d, de la 10 = %d, err %v; quiero que entre solo la 9", len(ofAjustes(v, 9)), len(ofAjustes(v, 10)), err)
		}
	})
}

// AD-1 RN-18: la oferta solo se aplica si conviene; nunca un AJUSTE positivo.
func TestAplicarOfertas_NoCobraDeMas(t *testing.T) {
	yog := ofYogures(7, 350_000)

	t.Run("yogur baja a $1.700: 2 a $3.400, sin oferta ni AJUSTE", func(t *testing.T) {
		barato := yog
		barato.Items = []dominio.ItemOfertaTicket{ofItem(ofYogur, dominio.RolItem, 1000, 170_000)}
		p := dominio.ProductoTicket{ProductoID: ofYogur, Nombre: "Yogur", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(170_000), UnidadesPorPack: 1}
		if po := p.ConOferta([]dominio.OfertaTicket{barato}); po.OfertaID != nil || *po.PrecioVentaCentavos != 170_000 {
			t.Fatalf("ConOferta = %+v; no debía asignar oferta", po)
		}
		// línea vieja marcada con la oferta pero con el precio ya bajo
		v := ofVenta(t, ofLinea(1, ofYogur, ptrID(7), 2, 170_000))
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{barato}, ofAhora)
		ofSinCambios(t, cambios, err)
		if v.TotalFinalCentavos != 340_000 || v.AjustesCentavos != 0 {
			t.Errorf("total=%d ajustes=%d; quiero 340000 y 0", v.TotalFinalCentavos, v.AjustesCentavos)
		}
	})
	t.Run("un ajuste viejo que ya no conviene se anula", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofYogur, ptrID(7), 2, 200_000))
		if _, err := v.AplicarOfertas([]dominio.OfertaTicket{yog}, ofAhora); err != nil {
			t.Fatal(err)
		}
		v.Items[0] = ofLinea(1, ofYogur, ptrID(7), 2, 170_000)
		if err := v.RecalcularTotales(); err != nil {
			t.Fatal(err)
		}
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{yog}, ofAhora)
		if err != nil || len(cambios) != 1 || cambios[0].CantidadMilesimas != 0 {
			t.Fatalf("cambios=%+v err=%v; quiero solo la anulación", cambios, err)
		}
		if v.TotalFinalCentavos != 340_000 {
			t.Errorf("total = %d; quiero 340000", v.TotalFinalCentavos)
		}
	})
	t.Run("PRECIO mayor que el normal y combo más caro que sus partes no aplican", func(t *testing.T) {
		caro := dominio.OfertaTicket{ID: 3, Titulo: "Caro", Tipo: dominio.OfertaPrecio, PrecioCentavos: 250_000,
			Items: []dominio.ItemOfertaTicket{ofItem(ofYogur, dominio.RolItem, 1000, 200_000)}}
		p := dominio.ProductoTicket{ProductoID: ofYogur, Nombre: "Yogur", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(200_000), UnidadesPorPack: 1}
		if po := p.ConOferta([]dominio.OfertaTicket{caro}); po.OfertaID != nil || *po.PrecioVentaCentavos != 200_000 {
			t.Errorf("PRECIO mayor al normal: %+v", po)
		}
		combo := ofCombo()
		combo.PrecioCentavos = 330_000 // igual al normal: no conviene
		v := ofVenta(t, ofLinea(1, ofFideo, ptrID(8), 1, 180_000), ofLinea(2, ofSalsa, ptrID(8), 1, 150_000))
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{combo}, ofAhora)
		ofSinCambios(t, cambios, err)
	})
}

// AD-3 RN-08: el descuento total se reparte entre todas las líneas de la oferta
// por su importe; si una línea queda en $0 o menos, se rechaza sin mutar.
func TestAplicarOfertas_RepartoEntreLineas(t *testing.T) {
	yog := ofYogures(7, 350_000)
	armar := func(t *testing.T, cajero int64) *dominio.Venta {
		a := ofLinea(1, ofYogur, ptrID(7), 1, 200_000)
		a.TieneAjuste = true
		desc := dominio.ItemVenta{ID: 2, Tipo: dominio.ItemAjuste, Descripcion: "Descuento", ItemAjustadoID: ptrID(1),
			CantidadMilesimas: 1000, UnidadesPorPack: 1, PrecioUnitarioCentavos: dinero.Centavos(cajero), ImporteCentavos: dinero.Centavos(cajero)}
		return ofVenta(t, a, desc, ofLinea(3, ofYogur, ptrID(7), 3, 200_000))
	}

	t.Run("A (1 u con descuento del cajero) + B (3 u): D = $1.000 → $250 y $750", func(t *testing.T) {
		v := armar(t, -100_000)
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{yog}, ofAhora)
		if err != nil || len(cambios) != 2 {
			t.Fatalf("cambios=%+v err=%v", cambios, err)
		}
		if cambios[0].ImporteCentavos != -25_000 || *cambios[0].ItemAjustadoID != 1 ||
			cambios[1].ImporteCentavos != -75_000 || *cambios[1].ItemAjustadoID != 3 {
			t.Errorf("reparto = %d y %d; quiero -25000 (A) y -75000 (B)", cambios[0].ImporteCentavos, cambios[1].ImporteCentavos)
		}
		if v.TotalFinalCentavos != 600_000 { // 800.000 − 100.000 cajero − 100.000 oferta
			t.Errorf("total = %d; quiero 600000", v.TotalFinalCentavos)
		}
		if !v.Items[0].TieneAjuste {
			t.Errorf("A conserva TieneAjuste por el descuento del cajero")
		}
	})

	t.Run("neto <= 0 en una línea: rechazo sin mutar", func(t *testing.T) {
		v := armar(t, -190_000) // A queda en $100; la oferta le pide $250
		itemsAntes, totalAntes := len(v.Items), v.TotalFinalCentavos
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{yog}, ofAhora)
		var e *dominio.Error
		if !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos ||
			e.Mensaje != "Ese producto tiene un descuento que, con la oferta, lo deja en $0 o menos: sacá el descuento primero." {
			t.Fatalf("err = %v", err)
		}
		if len(cambios) != 0 || len(v.Items) != itemsAntes || v.TotalFinalCentavos != totalAntes {
			t.Errorf("la venta no debía cambiar: items=%d total=%d", len(v.Items), v.TotalFinalCentavos)
		}
	})
}

// Defensa de AD-4 (obs. 1): cada línea tiene a lo sumo una oferta.
func TestAplicarOfertas_UnaOfertaPorLinea(t *testing.T) {
	desde := func(dia int) time.Time { return time.Date(2026, 12, dia, 0, 0, 0, 0, time.UTC) }

	// T-NUE-33: con dos ofertas para el producto la línea no toma ninguna; decide AplicarOfertas.
	t.Run("con dos ofertas vigentes la línea entra sin oferta puesta", func(t *testing.T) {
		a := ofYogures(1, 350_000)
		a.VigenciaDesde = desde(1)
		b := ofYogures(2, 300_000)
		b.VigenciaDesde = desde(10)
		p := dominio.ProductoTicket{ProductoID: ofYogur, Nombre: "Yogur", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(200_000), UnidadesPorPack: 1}
		if po := p.ConOferta([]dominio.OfertaTicket{a, b}); po.OfertaID != nil {
			t.Errorf("OfertaID = %v; quiero ninguna", *po.OfertaID)
		}
		v := ofVenta(t, ofLinea(1, ofYogur, nil, 2, 200_000))
		if _, err := v.AplicarOfertas([]dominio.OfertaTicket{a, b}, ofAhora); err != nil || v.TotalFinalCentavos != 300_000 {
			t.Errorf("total = %d, %v; quiero la que más descuenta (300000)", v.TotalFinalCentavos, err)
		}
	})

	t.Run("gana la que ya está puesta aunque ya no esté vigente: B no se suma a A", func(t *testing.T) {
		a := ofYogures(1, 350_000) // finalizada, pero se pasa porque ya está en el ticket
		a.VigenciaDesde = desde(1)
		b := ofYogures(2, 300_000)
		b.VigenciaDesde = desde(10)
		v := ofVenta(t, ofLinea(1, ofYogur, ptrID(1), 2, 200_000))
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{b, a}, ofAhora)
		if err != nil || len(cambios) != 1 || cambios[0].ImporteCentavos != -50_000 ||
			cambios[0].OfertaID == nil || *cambios[0].OfertaID != 1 {
			t.Fatalf("cambios=%+v err=%v; quiero solo el ajuste de A (-50000)", cambios, err)
		}
		if len(ofAjustes(v, 2)) != 0 || v.TotalFinalCentavos != 350_000 {
			t.Errorf("B no debía aplicar: total=%d", v.TotalFinalCentavos)
		}
	})

	t.Run("la cruzada no cubre líneas que ya traen una oferta", func(t *testing.T) {
		cruz := ofCruzada(9, 30_000, 0)
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000), ofPesable(2, ofQueso, ptrID(5), 100, 1_200_000))
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{cruz}, ofAhora)
		ofSinCambios(t, cambios, err)
		if v.TotalFinalCentavos != 220_000 {
			t.Errorf("total = %d; quiero 220000", v.TotalFinalCentavos)
		}
	})
}

// Borde: precio de la oferta == precio normal del conjunto: no se aplica ni genera AJUSTE de $0.
func TestAplicarOfertas_PrecioIgualAlNormalNoAjusta(t *testing.T) {
	t.Run("CANTIDAD", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofYogur, ptrID(7), 2, 200_000))
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{ofYogures(7, 400_000)}, ofAhora)
		ofSinCambios(t, cambios, err)
		if len(ofAjustes(v, 7)) != 0 || v.TotalFinalCentavos != 400_000 {
			t.Errorf("ajustes=%d total=%d; quiero 0 y 400000", len(ofAjustes(v, 7)), v.TotalFinalCentavos)
		}
	})
	t.Run("COMBO", func(t *testing.T) {
		o := ofCombo()
		o.PrecioCentavos = 330_000
		v := ofVenta(t, ofLinea(1, ofFideo, ptrID(8), 1, 180_000), ofLinea(2, ofSalsa, ptrID(8), 1, 150_000))
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{o}, ofAhora)
		ofSinCambios(t, cambios, err)
		if len(ofAjustes(v, 8)) != 0 {
			t.Errorf("ajustes=%d; quiero 0", len(ofAjustes(v, 8)))
		}
	})
	t.Run("PRECIO no marca la oferta del producto", func(t *testing.T) {
		normal := dinero.Centavos(200_000)
		p := dominio.ProductoTicket{ProductoID: ofYogur, Tipo: "NORMAL", PrecioVentaCentavos: &normal, UnidadesPorPack: 1}
		o := dominio.OfertaTicket{ID: 7, Tipo: dominio.OfertaPrecio, PrecioCentavos: 200_000,
			Items: []dominio.ItemOfertaTicket{ofItem(ofYogur, dominio.RolItem, 1000, 200_000)}}
		if got := p.ConOferta([]dominio.OfertaTicket{o}); got.OfertaID != nil {
			t.Errorf("OfertaID = %v; quiero nil con precio igual al normal", *got.OfertaID)
		}
	})
}

// Una CRUZADA ya vencida no vuelve a dar descuento: solo conserva lo puesto.
func TestAplicarOfertas_CruzadaVencidaNoCreaNiAgranda(t *testing.T) {
	vigente := ofCruzada(9, 30_000, 0)
	vigente.Vigente = true
	vencida := vigente
	vencida.Vigente = false

	v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000), ofPesable(2, ofQueso, nil, 100, 1_200_000))
	if _, err := v.AplicarOfertas([]dominio.OfertaTicket{vigente}, ofAhora); err != nil {
		t.Fatal(err)
	}
	// vencida con el ajuste puesto: se mantiene.
	cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{vencida}, ofAhora)
	ofSinCambios(t, cambios, err)
	if v.TotalFinalCentavos != 190_000 {
		t.Fatalf("total = %d; quiero 190000", v.TotalFinalCentavos)
	}
	// quitar el disparador anula el ajuste...
	if _, err := v.SuprimirItem(1); err != nil {
		t.Fatal(err)
	}
	if _, err := v.AplicarOfertas([]dominio.OfertaTicket{vencida}, ofAhora); err != nil {
		t.Fatal(err)
	}
	if len(ofAjustes(v, 9)) != 0 || v.TotalFinalCentavos != 120_000 {
		t.Fatalf("ajustes=%d total=%d; quiero 0 y 120000", len(ofAjustes(v, 9)), v.TotalFinalCentavos)
	}
	// ...y re-escanear el disparador con la cruzada vencida no la revive.
	v.Items = append(v.Items, ofLinea(5, ofPan, nil, 1, 100_000))
	if err := v.RecalcularTotales(); err != nil {
		t.Fatal(err)
	}
	cambios, err = v.AplicarOfertas([]dominio.OfertaTicket{vencida}, ofAhora)
	ofSinCambios(t, cambios, err)
	if len(ofAjustes(v, 9)) != 0 || v.TotalFinalCentavos != 220_000 {
		t.Errorf("ajustes=%d total=%d; quiero 0 y 220000", len(ofAjustes(v, 9)), v.TotalFinalCentavos)
	}
}
