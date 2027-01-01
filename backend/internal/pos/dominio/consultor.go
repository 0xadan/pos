package dominio

import (
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Datos extra del consultor de precios (RF-30, ADR 0086).

// ExtraConsultor son el stock, el grupo de precio y la oferta vigente del producto consultado; "" = no hay.
type ExtraConsultor struct {
	// Stock es el saldo ya escrito («18», «3,400 kg»); StockMilesimas, el número. Vacío sin control de stock.
	Stock          string
	StockMilesimas *dinero.Milesimas
	Grupo          string
	Oferta         string
}

// TextoStock escribe el saldo: unidades, o kilos con 3 decimales en un pesable.
func TextoStock(tipo string, saldo dinero.Milesimas) string {
	s := dinero.FormatearCantidadCSV(saldo)
	if tipo != "PESABLE" {
		return s
	}
	entero, signo := int64(saldo), ""
	if entero < 0 {
		entero, signo = -entero, "-"
	}
	dec := strconv.FormatInt(1000+entero%1000, 10)[1:]
	return signo + strconv.FormatInt(entero/1000, 10) + "," + dec + " kg"
}

// OfertaDelProducto elige la oferta a mostrar entre las vigentes: primero una de precio propio y, si no hay,
// una venta cruzada. Entre varias de precio, la más barata: es la que cobra la caja.
func OfertaDelProducto(ofertas []OfertaTicket, productoID int64) (OfertaTicket, bool) {
	var propia, cruzada *OfertaTicket
	for i, o := range ofertas {
		for _, it := range o.Items {
			if it.ProductoID != productoID {
				continue
			}
			switch {
			case o.Tipo == OfertaCruzada:
				if cruzada == nil {
					cruzada = &ofertas[i]
				}
			case propia == nil || (propia.Tipo == OfertaPrecio && o.Tipo == OfertaPrecio && o.PrecioCentavos < propia.PrecioCentavos):
				propia = &ofertas[i]
			}
		}
	}
	if propia != nil {
		return *propia, true
	}
	if cruzada == nil {
		return OfertaTicket{}, false
	}
	return *cruzada, true
}

// OtrosItemsCruzada son los productos que hay que llevar junto con el consultado para que valga la venta
// cruzada: el primer complemento si el consultado dispara la oferta; si es el complemento, los disparadores.
func OtrosItemsCruzada(o OfertaTicket, productoID int64) []ItemOfertaTicket {
	dispara := false
	for _, it := range o.Items {
		dispara = dispara || (it.ProductoID == productoID && it.Rol == RolDisparador)
	}
	var out []ItemOfertaTicket
	for _, it := range o.Items {
		if dispara && it.Rol == RolComplemento {
			return []ItemOfertaTicket{it}
		}
		if !dispara && it.Rol == RolDisparador {
			out = append(out, it)
		}
	}
	return out
}

// TextoOfertaConsultor escribe «2 × $5.800 hasta el 31/12». El último día es el de hasta − 1 ms, como en el
// cartel (ADR 0054). Una venta cruzada dice con qué se lleva: «Con 100 g de queso cremoso: $300 menos» (con
// es la lista ya escrita de los otros productos).
func TextoOfertaConsultor(o OfertaTicket, con string, loc *time.Location) string {
	var t string
	switch o.Tipo {
	case OfertaCantidad:
		t = strconv.FormatInt(o.CantidadMinima, 10) + " × " + dinero.FormatearPantalla(o.PrecioCentavos)
	case OfertaEscalera:
		partes := make([]string, len(o.Escalones))
		for i, e := range o.Escalones {
			partes[i] = strconv.FormatInt(e.CantidadDesde, 10) + " o más: " + dinero.FormatearPantalla(e.PrecioCentavos) + " c/u"
		}
		t = strings.Join(partes, " · ")
	case OfertaCombo:
		t = "Combo a " + dinero.FormatearPantalla(o.PrecioCentavos)
	case OfertaCruzada:
		descuento := dinero.FormatearPantalla(o.DescuentoCentavos)
		if o.DescuentoCentavos == 0 {
			// 1 punto básico = 0,01 %: en milésimas es ×10.
			descuento = dinero.FormatearCantidadCSV(dinero.Milesimas(o.DescuentoPB*10)) + " %"
		}
		if con != "" {
			return "Con " + con + ": " + descuento + " menos"
		}
		t = "Combinada: " + descuento + " menos"
	default:
		t = dinero.FormatearPantalla(o.PrecioCentavos)
		if len(o.Items) == 1 && o.Items[0].Pesable {
			t += " el kilo"
		}
	}
	return t + " hasta el " + o.VigenciaHasta.Add(-time.Millisecond).In(loc).Format("02/01")
}
