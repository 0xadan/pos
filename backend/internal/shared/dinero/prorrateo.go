package dinero

import "math"

// Prorratear reparte ajuste entre ítems según sus importes (RN-08). Cada parte
// es ajuste × peso / total truncada hacia cero; el resto va al ítem de mayor
// importe (empate: el primero). La suma de las partes siempre es exactamente
// ajuste, y cada parte es 0 o tiene el signo del ajuste, con |parte| <= |ajuste|.
// No modifica pesos.
func Prorratear(ajuste Centavos, pesos []Centavos) ([]Centavos, error) {
	if len(pesos) == 0 {
		return nil, ErrPesosInvalidos
	}
	var total int64
	mayor := 0
	for i, p := range pesos {
		if p < 0 {
			return nil, ErrPesosInvalidos
		}
		if int64(p) > math.MaxInt64-total {
			return nil, ErrDesborde
		}
		total += int64(p)
		if p > pesos[mayor] {
			mayor = i
		}
	}
	if total == 0 {
		return nil, ErrPesosInvalidos
	}

	partes := make([]Centavos, len(pesos))
	// Al truncar, cada parte tiene el signo del ajuste y Σ|partes| <= |ajuste|:
	// la suma no desborda y el resto tiene el signo del ajuste.
	var suma Centavos
	for i, p := range pesos {
		v, err := MultiplicarDividirHaciaCero(int64(ajuste), int64(p), total)
		if err != nil {
			return nil, err
		}
		partes[i] = Centavos(v)
		suma += partes[i]
	}
	partes[mayor] += ajuste - suma
	return partes, nil
}
