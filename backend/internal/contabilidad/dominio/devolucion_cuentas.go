package dominio

import "pos/backend/internal/shared/dinero"

// PagoDevolvible es un pago de la venta con la factura que tiene (0 = ninguna) y lo que le queda por devolver a su cuenta.
type PagoDevolvible struct {
	Medio         string
	CuentaCobroID int64
	ComprobanteID int64
	MontoCentavos dinero.Centavos
}

// ParteCuenta es lo que un tramo de devolución le descuenta a una cuenta.
type ParteCuenta struct {
	CuentaCobroID int64
	MontoCentavos dinero.Centavos
}

// RepartirDevolucion dice de qué cuentas sale un tramo digital (RF-33): la de la factura elegida o, sin factura elegida,
// las de los pagos con ese medio según lo que le queda a cada una y en el orden en que se cobraron. Un tramo «sin nota de
// crédito» empieza por los pagos sin factura. devuelto es lo ya devuelto por cuenta con ese medio. La suma siempre da el
// monto; vacío si la venta no tiene pagos con cuenta en ese medio.
func RepartirDevolucion(t TramoDevolucion, pagos []PagoDevolvible, devuelto map[int64]dinero.Centavos) []ParteCuenta {
	var orden []int64
	saldo := map[int64]dinero.Centavos{}
	agregar := func(p PagoDevolvible) {
		if _, esta := saldo[p.CuentaCobroID]; !esta {
			orden = append(orden, p.CuentaCobroID)
			saldo[p.CuentaCobroID] = -devuelto[p.CuentaCobroID]
		}
	}
	var delMedio []PagoDevolvible
	for _, p := range pagos {
		if p.Medio != t.Medio || p.CuentaCobroID == 0 {
			continue
		}
		if t.ComprobanteID != 0 && p.ComprobanteID == t.ComprobanteID {
			return []ParteCuenta{{p.CuentaCobroID, t.MontoCentavos}}
		}
		delMedio = append(delMedio, p)
	}
	if t.SinNotaCredito {
		for _, p := range delMedio {
			if p.ComprobanteID == 0 {
				agregar(p)
			}
		}
	}
	for _, p := range delMedio {
		agregar(p)
		saldo[p.CuentaCobroID] += p.MontoCentavos
	}
	if len(orden) == 0 {
		return nil
	}
	var partes []ParteCuenta
	resta := t.MontoCentavos
	for _, c := range orden {
		if parte := min(resta, saldo[c]); parte > 0 {
			partes = append(partes, ParteCuenta{c, parte})
			resta -= parte
		}
	}
	if resta > 0 { // no debería sobrar: el tope por medio ya se validó
		if len(partes) == 0 {
			return []ParteCuenta{{orden[0], resta}}
		}
		partes[len(partes)-1].MontoCentavos += resta
	}
	return partes
}
