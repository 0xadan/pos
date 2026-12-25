package dominio

import (
	"slices"

	"pos/backend/internal/shared/dinero"
)

// FiadoFacturado es un fiado que ya tiene factura y no se terminó de pagar. Falta es lo que queda de ese fiado y Saldo todo
// lo que debe el cliente.
type FiadoFacturado struct {
	ClienteID    int64
	Cliente      string
	Falta, Saldo dinero.Centavos
}

// FiadoPosible es un cliente cuya deuda ya facturada puede ser el cobro (RN-23.3). SaldoCompleto: Monto es todo lo que debe
// y no un solo fiado.
type FiadoPosible struct {
	ClienteID     int64
	Cliente       string
	Monto         dinero.Centavos
	SaldoCompleto bool
}

// FiadosQueCoinciden son los clientes a los que les falta pagar justo ese monto de un fiado con factura, o que deben en
// total justo ese monto y tienen alguno. Uno por cliente, en el orden dado.
func FiadosQueCoinciden(monto dinero.Centavos, fiados []FiadoFacturado) []FiadoPosible {
	var out []FiadoPosible
	for _, f := range fiados {
		if f.Falta != monto && f.Saldo != monto {
			continue
		}
		p := FiadoPosible{ClienteID: f.ClienteID, Cliente: f.Cliente, Monto: monto, SaldoCompleto: f.Falta != monto}
		i := slices.IndexFunc(out, func(x FiadoPosible) bool { return x.ClienteID == f.ClienteID })
		if i < 0 {
			out = append(out, p)
		} else if !p.SaldoCompleto {
			out[i] = p
		}
	}
	return out
}
