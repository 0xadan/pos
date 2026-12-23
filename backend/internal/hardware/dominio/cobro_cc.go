package dominio

import (
	"fmt"
	"time"

	"pos/backend/internal/shared/dinero"
)

// DatosCobroCC es lo que lleva el comprobante interno de un cobro de cuenta (T-NUE-43, RF-21, RF-47). No es fiscal.
type DatosCobroCC struct {
	Comercio             Comercio
	Cliente              string
	FechaHora            time.Time // UTC; se imprime en Buenos Aires
	Medio                string    // EFECTIVO, TRANSFERENCIA, QR o TARJETA
	MontoCentavos        dinero.Centavos
	RecibidoCentavos     dinero.Centavos // solo en efectivo, con vuelto
	VueltoCentavos       dinero.Centavos
	SaldoAnterior        dinero.Centavos
	SaldoActual          dinero.Centavos // negativo = saldo a favor
	ComprobanteEnTramite bool            // falta el CAE de la factura
	Reimpresion          bool
}

var mediosCobro = map[string]string{"EFECTIVO": "Efectivo", "TRANSFERENCIA": "Transferencia", "QR": "QR", "TARJETA": "Tarjeta"}

// ImpresoCobroCC compone y codifica el comprobante del cobro.
func ImpresoCobroCC(d DatosCobroCC, columnas int) ([]byte, error) {
	lineas, err := ComponerCobroCC(d, columnas)
	if err != nil {
		return nil, err
	}
	return CodificarLineas(lineas), nil
}

// ComponerCobroCC arma las líneas a columnas (42 o 48).
func ComponerCobroCC(d DatosCobroCC, columnas int) ([]Linea, error) {
	if err := validarColumnas(columnas); err != nil {
		return nil, fmt.Errorf("componer cobro de cuenta: %w", err)
	}
	medio, ok := mediosCobro[d.Medio]
	if !ok {
		return nil, fmt.Errorf("componer cobro de cuenta: medio %q desconocido", d.Medio)
	}
	n := columnas
	l := encabezadoComercio(d.Comercio, n)
	l = append(l,
		separadorLinea(n),
		Linea{Texto: "COMPROBANTE DE PAGO", Alineacion: AlinearCentro, Negrita: true},
		Linea{Texto: "Documento no válido como factura", Alineacion: AlinearCentro},
	)
	if d.Reimpresion {
		l = append(l, Linea{Texto: "REIMPRESIÓN", Alineacion: AlinearCentro, Negrita: true})
	}
	l = append(l, izquierda(fechaImpresa(d.FechaHora)))
	l = append(l, textoLibre("Cliente: ", d.Cliente, n)...)
	l = append(l,
		separadorLinea(n),
		izquierda(dosColumnas("Pagó con", medio, n)),
		Linea{Texto: dosColumnas("Importe", dinero.FormatearImpreso(d.MontoCentavos), n), Negrita: true},
	)
	if d.VueltoCentavos > 0 {
		l = append(l,
			izquierda(dosColumnas("Recibido", dinero.FormatearImpreso(d.RecibidoCentavos), n)),
			izquierda(dosColumnas("Vuelto", dinero.FormatearImpreso(d.VueltoCentavos), n)),
		)
	}
	l = append(l, separadorLinea(n), izquierda(dosColumnas("Debía", dinero.FormatearImpreso(max(d.SaldoAnterior, 0)), n)))
	rotulo, saldo := "Queda debiendo", d.SaldoActual
	if saldo < 0 {
		rotulo, saldo = "Saldo a favor", -saldo
	}
	l = append(l, Linea{Texto: dosColumnas(rotulo, dinero.FormatearImpreso(saldo), n), Negrita: true})
	if d.ComprobanteEnTramite {
		l = append(l, separadorLinea(n), Linea{Texto: "Comprobante en trámite", Alineacion: AlinearCentro})
	}
	return append(l, separadorLinea(n)), nil
}
