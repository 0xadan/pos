package dinero

import (
	"errors"
	"math"
	"math/bits"
)

// Centavos es un importe: 1 = $0,01.
type Centavos int64

// Milesimas es una cantidad: 1 unidad = 1000; en pesables 1 g = 1.
type Milesimas int64

// PuntosBasicos es un porcentaje: 10000 = 100 %.
type PuntosBasicos int64

// MaxImporteCentavos es el tope máximo permitido para importes en el catálogo
// ($100.000.000,00 = 10_000_000_000 centavos, T-PC1-06).
const MaxImporteCentavos Centavos = 10_000_000_000

// Errores del paquete. Son técnicos: no se muestran al cajero.
var (
	ErrDesborde         = errors.New("dinero: el resultado no entra en int64")
	ErrDivisorInvalido  = errors.New("dinero: divisor no positivo")
	ErrPrecioInvalido   = errors.New("dinero: precio inválido")
	ErrPesosInvalidos   = errors.New("dinero: pesos de prorrateo inválidos")
	ErrMultiploInvalido = errors.New("dinero: múltiplo de redondeo negativo")
	ErrImporteNegativo  = errors.New("dinero: importe negativo")
	ErrImporteInvalido  = errors.New("dinero: importe inválido")
)

// MultiplicarDividir devuelve a×b/d redondeado mitad lejos de cero (RNF-12).
// El producto se calcula a 128 bits y se divide una sola vez; solo da
// ErrDesborde si el resultado no entra en int64. d tiene que ser positivo.
func MultiplicarDividir(a, b, d int64) (int64, error) {
	return multiplicarDividir(a, b, d, true)
}

// MultiplicarDividirHaciaCero devuelve a×b/d truncado hacia cero, con el mismo
// cálculo a 128 bits (RN-08, RN-25). d tiene que ser positivo.
func MultiplicarDividirHaciaCero(a, b, d int64) (int64, error) {
	return multiplicarDividir(a, b, d, false)
}

func multiplicarDividir(a, b, d int64, redondear bool) (int64, error) {
	if d <= 0 {
		return 0, ErrDivisorInvalido
	}
	negativo := (a < 0) != (b < 0)
	ua, ub, ud := abs(a), abs(b), uint64(d)

	hi, lo := bits.Mul64(ua, ub)
	if hi >= ud { // el cociente no entra en 64 bits
		return 0, ErrDesborde
	}
	q, r := bits.Div64(hi, lo, ud)
	if redondear && r >= ud-r { // 2·r >= d sin desbordar: mitad o más, lejos de cero
		q++
		if q == 0 {
			return 0, ErrDesborde
		}
	}

	if negativo {
		if q > 1<<63 {
			return 0, ErrDesborde
		}
		return int64(-q), nil // -2^63 da justo MinInt64
	}
	if q > math.MaxInt64 {
		return 0, ErrDesborde
	}
	return int64(q), nil
}

// abs devuelve |x| como uint64 (MinInt64 incluido).
func abs(x int64) uint64 {
	if x < 0 {
		return -uint64(x)
	}
	return uint64(x)
}

// ImporteLinea devuelve precio × cantidad (RN-06). Precio por unidad o por kg;
// la cantidad puede ser negativa (devolución).
func ImporteLinea(precio Centavos, cantidad Milesimas) (Centavos, error) {
	if precio < 0 {
		return 0, ErrPrecioInvalido
	}
	v, err := MultiplicarDividir(int64(precio), int64(cantidad), 1000)
	return Centavos(v), err
}

// GramosPorImporte devuelve los gramos informativos de un pesable vendido por
// importe (RN-06, CP-40). La línea queda con el importe pedido: no se recalcula.
func GramosPorImporte(importe, precioKg Centavos) (Milesimas, error) {
	if precioKg <= 0 {
		return 0, ErrPrecioInvalido
	}
	if importe < 0 {
		return 0, ErrImporteNegativo
	}
	v, err := MultiplicarDividir(int64(importe), 1000, int64(precioKg))
	return Milesimas(v), err
}

// AplicarPorcentaje devuelve base × pb / 10000 (RN-08). El signo lo decide
// quien llama (descuento con pb negativo, por ejemplo).
func AplicarPorcentaje(base Centavos, pb PuntosBasicos) (Centavos, error) {
	v, err := MultiplicarDividir(int64(base), int64(pb), 10_000)
	return Centavos(v), err
}

// MultiplicarDividirHaciaArriba devuelve el techo (hacia +∞) de a×b/d, con el
// producto a 128 bits. d tiene que ser positivo; ErrDesborde si no entra.
func MultiplicarDividirHaciaArriba(a, b, d int64) (int64, error) {
	q, err := multiplicarDividir(a, b, d, false) // truncado hacia cero
	if err != nil {
		return 0, err
	}
	if (a < 0) != (b < 0) || a == 0 || b == 0 {
		return q, nil // negativo o cero: truncar ya es el techo
	}
	hi, lo := bits.Mul64(abs(a), abs(b))
	if _, r := bits.Div64(hi, lo, uint64(d)); r != 0 {
		if q == math.MaxInt64 {
			return 0, ErrDesborde
		}
		q++
	}
	return q, nil
}

// DescuentoTruncado es lo que baja un porcentaje sobre un importe, truncado hacia cero: nunca descuenta de más (RF-14,
// RN-31). Con un porcentaje fuera de rango que desborde, no descuenta.
func DescuentoTruncado(importe Centavos, pb PuntosBasicos) Centavos {
	v, err := MultiplicarDividirHaciaCero(int64(importe), int64(pb), 10_000)
	if err != nil {
		return 0
	}
	return Centavos(v)
}

// ProporcionPB devuelve parte/total en puntos básicos, truncado hacia cero
// (80 % exacto; 79,99 % no llega a 80). total tiene que ser positivo.
func ProporcionPB(parte, total Centavos) (PuntosBasicos, error) {
	q, err := MultiplicarDividirHaciaCero(int64(parte), 10_000, int64(total))
	if err != nil {
		return 0, err
	}
	return PuntosBasicos(q), nil
}

// TasaPromedioPB devuelve parte/total en puntos básicos, redondeado mitad lejos de cero (RN-26: Σ comisión / Σ monto).
func TasaPromedioPB(parte, total Centavos) (PuntosBasicos, error) {
	q, err := MultiplicarDividir(int64(parte), 10_000, int64(total))
	return PuntosBasicos(q), err
}

// CostoEstimado devuelve el costo estimado de un importe vendido con un
// margen de recargo sobre el costo (RF-40, RN-17): ⌈importe × 10000 /
// (10000 + margen)⌉. Margen 0 devuelve el importe; ErrDivisorInvalido si
// 10000 + margen no es positivo.
//
// Excepción al redondeo de shared/dinero: no es un precio de venta ni un
// cobro, y se redondea HACIA ARRIBA a propósito, para no aflojar el piso de
// margen de RN-25 ni sobrestimar la ganancia estimada (RN-17). Es la única
// función de costo estimado: la usan el piso de ofertas y la rentabilidad.
//
// Se redondea por magnitud: una devolución (importe negativo) da exactamente el
// costo de su venta con el signo cambiado, para que venta y devolución se
// cancelen sin dejar ganancia residual.
func CostoEstimado(importe Centavos, margen PuntosBasicos) (Centavos, error) {
	if importe < 0 {
		v, err := CostoEstimado(-importe, margen)
		return -v, err
	}
	v, err := MultiplicarDividirHaciaArriba(int64(importe), 10_000, 10_000+int64(margen))
	return Centavos(v), err
}

// MargenRequerido devuelve el margen mínimo exigido sobre un costo: ⌈costo ×
// pb / 10000⌉, siempre hacia arriba (piso de RN-25).
func MargenRequerido(costo Centavos, pb PuntosBasicos) (Centavos, error) {
	v, err := MultiplicarDividirHaciaArriba(int64(costo), int64(pb), 10_000)
	return Centavos(v), err
}

// MargenSobreCosto devuelve el margen implícito de un precio sobre su costo en
// puntos básicos: (precio − costo) × 10000 / costo, mitad lejos de cero (RF-93,
// RF-40). ok es false (sin margen) si el costo no es positivo o el resultado
// no entra. Un precio menor que el costo da un margen negativo.
func MargenSobreCosto(costo, precio Centavos) (PuntosBasicos, bool) {
	if costo <= 0 || precio < 0 {
		return 0, false
	}
	diff := int64(precio) - int64(costo) // ambos no negativos: no desborda
	q, err := MultiplicarDividir(diff, 10_000, int64(costo))
	if err != nil {
		return 0, false
	}
	return PuntosBasicos(q), true
}
