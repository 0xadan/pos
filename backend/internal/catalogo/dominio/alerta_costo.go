package dominio

import (
	"math/big"

	"pos/backend/internal/shared/dinero"
)

// RevisionCosto es la cuenta del costo nuevo contra el costo vigente (RF-72, RF-41, T-PC5-09).
// Todo entero: centavos y puntos básicos. No toca la base.
type RevisionCosto struct {
	// ProductoID lo completa el servicio; RevisarCosto lo deja en 0.
	ProductoID    int64
	CostoAnterior dinero.Centavos
	CostoNuevo    dinero.Centavos
	// SubaPB es la suba truncada en puntos básicos; nil si no hay base (anterior 0) o no subió.
	SubaPB *dinero.PuntosBasicos
	// VariacionPB es la variación con signo, truncada hacia cero; 0 si no cambia y
	// nil si el anterior o el nuevo es 0 (o hay desborde).
	VariacionPB *dinero.PuntosBasicos
	// VariacionGrande: |nuevo−anterior| supera el umbral en cualquier sentido.
	VariacionGrande bool
	// FactorSospechoso: el costo se multiplicó o dividió por 10 o más (miles o unidad mal leídos).
	FactorSospechoso bool
	// AlertaCosto: la suba es estrictamente mayor al umbral (RF-72).
	AlertaCosto bool
	// MargenActualPB es el recargo del precio vigente sobre el costo nuevo; nil sin precio o con costo 0.
	MargenActualPB   *dinero.PuntosBasicos
	MargenObjetivoPB dinero.PuntosBasicos
	MargenBajo       bool
	// PrecioVigente es el precio de venta (precio_kg en un pesable); nil si no tiene.
	PrecioVigente *dinero.Centavos
	// PrecioSugerido es PrecioDesdeCosto del costo nuevo (RF-40); nil si no hay (desborde, costo 0).
	PrecioSugerido *dinero.Centavos
}

const diezMilPB = 10_000

// RevisarCosto compara el costo nuevo con el anterior (RF-72). Un umbral <= 0 apaga la alerta y
// la variación grande. Con costo nuevo 0 no hay suba, margen ni sugerido.
func RevisarCosto(anterior, nuevo dinero.Centavos, umbralPB dinero.PuntosBasicos, precioRef *dinero.Centavos,
	margenObjPB dinero.PuntosBasicos, multiplo dinero.Centavos) RevisionCosto {
	r := RevisionCosto{
		CostoAnterior: anterior, CostoNuevo: nuevo,
		MargenObjetivoPB: margenObjPB, PrecioVigente: precioRef,
	}
	if anterior > 0 && nuevo > 0 {
		dif := new(big.Int).Sub(big.NewInt(int64(nuevo)), big.NewInt(int64(anterior)))
		if v, err := dinero.MultiplicarDividirHaciaCero(int64(nuevo-anterior), diezMilPB, int64(anterior)); err == nil {
			pb := dinero.PuntosBasicos(v)
			r.VariacionPB = &pb
		}
		if dif.Sign() > 0 {
			if v, err := dinero.MultiplicarDividirHaciaCero(int64(nuevo-anterior), diezMilPB, int64(anterior)); err == nil {
				pb := dinero.PuntosBasicos(v)
				r.SubaPB = &pb
			}
		}
		if umbralPB > 0 {
			izq := new(big.Int).Mul(new(big.Int).Abs(dif), big.NewInt(diezMilPB))
			der := new(big.Int).Mul(big.NewInt(int64(umbralPB)), big.NewInt(int64(anterior)))
			r.VariacionGrande = izq.Cmp(der) > 0
			r.AlertaCosto = dif.Sign() > 0 && r.VariacionGrande
		}
		r.FactorSospechoso = nuevo/anterior >= 10 || anterior/nuevo >= 10
	}
	if nuevo <= 0 {
		return r
	}
	if sug, err := PrecioDesdeCosto(nuevo, margenObjPB, multiplo); err == nil && sug <= dinero.MaxImporteCentavos {
		r.PrecioSugerido = &sug
	}
	if precioRef != nil {
		if v, err := dinero.MultiplicarDividirHaciaCero(int64(*precioRef-nuevo), diezMilPB, int64(nuevo)); err == nil {
			pb := dinero.PuntosBasicos(v)
			r.MargenActualPB = &pb
		}
		izq := new(big.Int).Mul(big.NewInt(int64(*precioRef)), big.NewInt(diezMilPB))
		der := new(big.Int).Mul(big.NewInt(int64(nuevo)), new(big.Int).Add(big.NewInt(diezMilPB), big.NewInt(int64(margenObjPB))))
		r.MargenBajo = izq.Cmp(der) < 0
	}
	return r
}
