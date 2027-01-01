package dominio

import (
	"math"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Oferta que se apaga sola bajo el costo (RN-25, CP-150).

// Apagada son los datos de una oferta apagada: lo que se comparó para apagarla.
type Apagada struct {
	Motivo         string // SUBIO_COSTO o BAJO_COSTO; lo pone quien apaga
	Desde          time.Time
	ProductoID     int64  // 0 = costo del conjunto (combo, cruzada)
	ProductoNombre string // "" = conjunto
	CostoCentavos  dinero.Centavos
	PrecioCentavos dinero.Centavos // por cantidad, el de las N unidades
	PorKilo        bool
}

// BajoCosto dice si el precio de la oferta quedó por debajo del costo sobre su conjunto mínimo, sin comisión (igual no
// apaga). Solo suma costos reales: uno estimado cuenta $0. Precio, por cantidad y escalera (con su escalón más barato) se miran producto por producto (en un
// grupo alcanza con uno; se informa el de mayor costo); combo y cruzada, por el conjunto. Motivo y Desde quedan vacíos.
func BajoCosto(o Oferta) (Apagada, bool, error) {
	if o.Tipo == TipoCategoria { // nunca se apaga entera: el producto que no cumple sale solo (RN-31)
		return Apagada{}, false, nil
	}
	costoDe := func(it ItemOferta, cant dinero.Milesimas) (dinero.Centavos, error) {
		if !it.CostoReal {
			return 0, nil
		}
		return dinero.ImporteLinea(it.CostoCentavos, cant)
	}

	if o.Tipo == TipoPrecio || o.Tipo == TipoCantidad || o.Tipo == TipoEscalera {
		if o.Tipo == TipoEscalera { // una unidad al escalón más barato; bajo el costo se apaga entera
			o.PrecioCentavos = o.precioMasBarato()
		}
		cant := dinero.Milesimas(1000)
		if o.Tipo == TipoCantidad {
			cant = dinero.Milesimas(o.CantidadMinima * 1000)
		}
		a := Apagada{PrecioCentavos: o.PrecioCentavos, PorKilo: o.PorKilo()}
		bajo := false
		for _, it := range o.Items {
			if o.DeGrupo() && it.PrecioNormalCentavos <= 0 { // dado de baja: no se vende
				continue
			}
			costo, err := costoDe(it, cant)
			if err != nil {
				return Apagada{}, false, err
			}
			if costo > o.PrecioCentavos && costo > a.CostoCentavos {
				a.ProductoID, a.ProductoNombre, a.CostoCentavos, bajo = it.ProductoID, it.Nombre, costo, true
			}
		}
		if !bajo {
			return Apagada{}, false, nil
		}
		return a, true, nil
	}

	var total dinero.Centavos
	for _, it := range o.Items {
		// Cruzada con un producto dado de baja: su precio normal es $0 y daría un falso bajo costo.
		if o.Tipo == TipoCruzada && it.PrecioNormalCentavos <= 0 {
			return Apagada{}, false, nil
		}
		costo, err := costoDe(it, it.CantidadMilesimas)
		if err != nil {
			return Apagada{}, false, err
		}
		if costo > math.MaxInt64-total {
			return Apagada{}, false, dinero.ErrDesborde
		}
		total += costo
	}
	precio := o.PrecioCentavos
	if o.Tipo == TipoCruzada {
		ev, err := Evaluar(o)
		if err != nil {
			return Apagada{}, false, err
		}
		precio = ev.PrecioOfertaCentavos
	}
	if total <= precio {
		return Apagada{}, false, nil
	}
	return Apagada{CostoCentavos: total, PrecioCentavos: precio}, true, nil
}
