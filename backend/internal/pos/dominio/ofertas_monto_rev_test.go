// T-NUE-160 (F4): huecos que encontró la prueba de mutación en el descuento por monto. RF-14, RN-18, RN-31, CP-136.
package dominio_test

import (
	"errors"
	"slices"
	"testing"

	"pos/backend/internal/pos/dominio"
)

// RN-31: el pesable se trunca sobre el importe: el 5 % de $3.333,10 es $166,65 (no $166,66 ni $83,32 × 2).
func TestMontoRev_PesableTruncaSobreElImporte_RN31(t *testing.T) {
	v := ofVenta(t, marcado(ofPesable(1, mtA, nil, 2000, 166_655)))
	if v.TotalFinalCentavos != 333_310 {
		t.Fatalf("importe %d", v.TotalFinalCentavos)
	}
	aplicar(t, v, mtLista(mtOferta(1, 500, 300_000)))
	mtQuiero(t, v, 1, -16_665, 316_645)
}

// RN-31: el renglón con precio de oferta por categoría cuenta para llegar pero no recibe el descuento por monto.
func TestMontoRev_PrecioDeCategoriaNoRecibe_RN31(t *testing.T) {
	of := int64(9)
	v := ofVenta(t,
		conPrecioOferta(marcado(ofLinea(1, mtA, &of, 1, 2_000_000)), dominio.OfertaCategoria),
		marcado(ofLinea(2, mtB, nil, 1, 1_500_000)))
	if _, err := v.AplicarMonto(mtLista(mt5()), ofAhora); err != nil {
		t.Fatal(err)
	}
	controlarAjustes(t, v, 1, map[int64]int64{2: -75_000})
	total(t, v, 3_425_000)
}

// RN-18: el recargo de un renglón no suma para llegar: $29.900 + $200 de recargo no da descuento.
func TestMontoRev_ElRecargoDeRenglonNoLlegaAlMonto_RN18(t *testing.T) {
	v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 1, 2_990_000)))
	aplicar(t, v, mtLista(mt5()))
	linea := int64(1)
	mtAjustar(t, v, dominio.AjusteRecargo, dominio.ModoImporte, 20_000, &linea)
	if v.DescuentoMonto() != nil {
		t.Errorf("descuento %+v", v.DescuentoMonto())
	}
	mtQuiero(t, v, 1, 0, 3_010_000)
}

// RN-18, CP-136: con $500 en pausa, el 10 % siguiente se calcula sobre $31.500 = $3.150; ganan los de mano.
func TestMontoRev_ElPorcentajeCuentaLoQueEstaEnPausa_CP136(t *testing.T) {
	v := ticketCP136(t)
	aplicar(t, v, mtLista(mt5()))
	pausado := mtAjustar(t, v, dominio.AjusteDescuento, dominio.ModoImporte, 50_000, nil)
	mtPausado(t, v, pausado.ID, 50_000)
	diez := mtAjustar(t, v, dominio.AjusteDescuento, dominio.ModoPorcentaje, 1000, nil)
	mtActivo(t, v, diez.ID, 315_000)
	mtActivo(t, v, pausado.ID, 50_000)
	mtQuiero(t, v, 1, 0, 2_835_000)
}

// RN-18: si al salir de pausa el total queda exactamente en $0, se rechaza y nada cambia.
func TestMontoRev_AlVolverDejaExactamenteCero_RN18(t *testing.T) {
	v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 1, 3_000_000)), ofLinea(2, mtC, nil, 1, 50_000))
	aplicar(t, v, mtLista(mt5()))
	id := mtAjustar(t, v, dominio.AjusteDescuento, dominio.ModoImporte, 50_000, nil).ID
	mtPausado(t, v, id, 50_000)
	if _, err := v.QuitarItem(1); err != nil {
		t.Fatal(err)
	}
	antes, totalAntes := slices.Clone(v.Items), v.TotalFinalCentavos
	_, err := v.AplicarOfertas(mtLista(mt5()), ofAhora)
	var e *dominio.Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v, total %d; quiero datos inválidos", err, v.TotalFinalCentavos)
	}
	if v.TotalFinalCentavos != totalAntes || !slices.EqualFunc(v.Items, antes, func(a, b dominio.ItemVenta) bool {
		return a.ID == b.ID && a.EnPausa == b.EnPausa && a.ImporteCentavos == b.ImporteCentavos &&
			a.CantidadMilesimas == b.CantidadMilesimas
	}) {
		t.Errorf("la venta cambió: %d %+v", v.TotalFinalCentavos, v.Items)
	}
}
