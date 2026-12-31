package dominio

import (
	"fmt"

	"pos/backend/internal/shared/dinero"
)

// mediosDigitales son los rótulos de NombreMedioTicket que se facturan solos (RN-04).
var mediosDigitales = map[string]bool{"Transferencia": true, "QR": true, "Tarjeta": true}

// PapelUnico indica si la Factura C puede salir con los renglones de la venta en lugar del ticket (RF-55): un solo
// pago digital por todo el total, la factura con CAE por ese mismo total y renglones que lo suman. Que sea la única
// factura de la venta lo mira quien llama.
func PapelUnico(t DatosTicket, f DatosFactura) bool {
	if f.CAE == "" || f.TipoCbte == tipoCbteNotaCredito || f.MontoCentavos != t.TotalCentavos {
		return false
	}
	if len(t.Pagos) != 1 || !mediosDigitales[t.Pagos[0].Medio] || t.Pagos[0].MontoCentavos != t.TotalCentavos ||
		t.VueltoCentavos != 0 {
		return false
	}
	var suma dinero.Centavos
	for _, it := range t.Items {
		suma += it.ImporteCentavos
		for _, o := range it.Ofertas {
			suma += o.ImporteCentavos
		}
	}
	for _, a := range t.Ajustes {
		suma += a.ImporteCentavos
	}
	return suma == t.TotalCentavos
}

// ImpresoFacturaConDetalle compone y codifica la Factura C con los renglones de la venta.
func ImpresoFacturaConDetalle(t DatosTicket, f DatosFactura, columnas int) ([]byte, error) {
	lineas, err := ComponerFacturaConDetalle(t, f, columnas)
	if err != nil {
		return nil, err
	}
	return CodificarLineas(lineas), nil
}

// ComponerFacturaConDetalle arma el papel único: lo de la factura y lo útil del ticket, sin «Documento no válido como
// factura». El comercio sale de f; la nota, el pie y la marca de reimpresión, de t.
func ComponerFacturaConDetalle(t DatosTicket, f DatosFactura, columnas int) ([]Linea, error) {
	if err := validarColumnas(columnas); err != nil {
		return nil, fmt.Errorf("componer factura: %w", err)
	}
	if f.CAE == "" {
		return nil, ErrFacturaSinCAE
	}
	n := columnas
	l := encabezadoFactura(f, n, t.Reimpresion)
	l = append(l, datosVenta(t, n)...)
	l = append(l, separadorLinea(n))
	l = append(l, renglonesVenta(t, n)...)
	l = append(l, separadorLinea(n), lineaTotal(f.MontoCentavos, n))
	l = append(l, pagosVenta(t, n)...)
	l = append(l, separadorLinea(n))
	l = append(l, autorizacionFactura(f)...)
	return append(l, pieVenta(t, n)...), nil
}
