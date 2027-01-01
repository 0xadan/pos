package dominio

import (
	"slices"

	"pos/backend/internal/shared/dinero"
)

// CostosVigentes son los costos de una unidad (o 1 kg) de cada producto de la oferta, reales o estimados: lo que el Dueño
// aprueba cuando la guarda con su PIN (RN-25).
func CostosVigentes(o Oferta) (map[int64]dinero.Centavos, error) {
	out := make(map[int64]dinero.Centavos, len(o.Items))
	for _, it := range o.Items {
		costo, _, err := CostoUnitario(it)
		if err != nil {
			return nil, err
		}
		out[it.ProductoID] = costo
	}
	return out, nil
}

// BajoCostoSinAutorizar es BajoCosto para una oferta que pudo guardarse con PIN: solo cuenta un costo más alto que el
// aprobado ese día (autorizados, por producto; vacío = sin autorización). Combo y cruzada se comparan por el conjunto, con
// los mismos productos de los dos lados: uno con costo estimado hoy no suma en ninguno.
func BajoCostoSinAutorizar(o Oferta, autorizados map[int64]dinero.Centavos) (Apagada, bool, error) {
	hoy, bajo, err := BajoCosto(o)
	if err != nil || !bajo || len(autorizados) == 0 {
		return hoy, bajo, err
	}
	aprobada := o
	aprobada.Items = slices.Clone(o.Items)
	if o.Tipo == TipoCombo || o.Tipo == TipoCruzada {
		for i, it := range aprobada.Items {
			aprobada.Items[i].CostoCentavos = autorizados[it.ProductoID]
		}
		ese, bajoEse, err := BajoCosto(aprobada)
		if err != nil {
			return Apagada{}, false, err
		}
		if bajoEse && hoy.CostoCentavos <= ese.CostoCentavos {
			return Apagada{}, false, nil
		}
		return hoy, true, nil
	}
	// Un producto que entró después al grupo trae el costo del grupo: se compara con el más alto aprobado.
	var tope dinero.Centavos
	if o.DeGrupo() {
		for _, c := range autorizados {
			tope = max(tope, c)
		}
	}
	for i, it := range aprobada.Items {
		costo, ok := autorizados[it.ProductoID]
		if !ok {
			costo = tope
		}
		if it.CostoCentavos <= costo {
			aprobada.Items[i].CostoReal = false // aprobado: no cuenta
		}
	}
	return BajoCosto(aprobada)
}
