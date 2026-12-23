package dominio

import (
	"strconv"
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
// una venta cruzada.
func OfertaDelProducto(ofertas []OfertaTicket, productoID int64) (OfertaTicket, bool) {
	var cruzada *OfertaTicket
	for i, o := range ofertas {
		for _, it := range o.Items {
			if it.ProductoID != productoID {
				continue
			}
			if o.Tipo != OfertaCruzada {
				return o, true
			}
			if cruzada == nil {
				cruzada = &ofertas[i]
			}
		}
	}
	if cruzada == nil {
		return OfertaTicket{}, false
	}
	return *cruzada, true
}

// TextoOfertaConsultor escribe «2 × $5.800 hasta el 31/12». El último día es el de hasta − 1 ms, como en el
// cartel (ADR 0054).
func TextoOfertaConsultor(o OfertaTicket, loc *time.Location) string {
	var t string
	switch o.Tipo {
	case OfertaCantidad:
		t = strconv.FormatInt(o.CantidadMinima, 10) + " × " + dinero.FormatearPantalla(o.PrecioCentavos)
	case OfertaCombo:
		t = "Combo a " + dinero.FormatearPantalla(o.PrecioCentavos)
	case OfertaCruzada:
		descuento := dinero.FormatearPantalla(o.DescuentoCentavos)
		if o.DescuentoCentavos == 0 {
			// 1 punto básico = 0,01 %: en milésimas es ×10.
			descuento = dinero.FormatearCantidadCSV(dinero.Milesimas(o.DescuentoPB*10)) + " %"
		}
		t = "Combinada: " + descuento + " menos"
	default:
		t = dinero.FormatearPantalla(o.PrecioCentavos)
	}
	return t + " hasta el " + o.VigenciaHasta.Add(-time.Millisecond).In(loc).Format("02/01")
}
