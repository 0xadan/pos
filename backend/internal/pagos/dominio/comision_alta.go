package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// ComisionAlta es la comisión más alta cargada hoy, para el piso de la oferta por categoría (RN-31).
type ComisionAlta struct {
	PB    dinero.PuntosBasicos // la mayor de transferencia, QR y tarjeta en 1 pago
	Medio string               // de cuál es; "" sin comisiones
	// CuotasPB es la mayor de tarjeta en 2 o más cuotas: se muestra aparte y no entra en PB.
	CuotasPB dinero.PuntosBasicos
}

// ComisionMasAlta mira la tarifa vigente de cada cuenta activa (RN-26, RN-31).
func ComisionMasAlta(cuentas []CuentaCobro, filas []ComisionCobro, ahora time.Time) ComisionAlta {
	var alta ComisionAlta
	for _, c := range cuentas {
		if !c.Activo {
			continue
		}
		for _, medio := range []string{MedioComisionTransferencia, MedioComisionQR, MedioComisionTarjeta} {
			if f, ok := TarifaVigente(filas, c.ID, medio, nil, ahora); ok && f.ComisionPB > alta.PB {
				alta.PB, alta.Medio = f.ComisionPB, medio
			}
		}
		for _, f := range filas {
			cuotas := CuotasEfectivas(f.Medio, f.Cuotas)
			if f.CuentaCobroID != c.ID || cuotas < 2 {
				continue
			}
			if v, ok := vigenteExacta(filas, c.ID, MedioComisionTarjeta, cuotas, ahora); ok {
				alta.CuotasPB = max(alta.CuotasPB, v.ComisionPB)
			}
		}
	}
	return alta
}
