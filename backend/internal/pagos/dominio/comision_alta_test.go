// RN-31, RN-26 (T-NUE-159): la comisión más alta cargada, para el piso de la oferta por categoría.
//
// Contrato:
//
//	type ComisionAlta struct{ PB dinero.PuntosBasicos; Medio string; CuotasPB dinero.PuntosBasicos }
//	func ComisionMasAlta(cuentas []CuentaCobro, filas []ComisionCobro, ahora time.Time) ComisionAlta
//	// PB y Medio: máximo de la tarifa vigente (tarjeta en 1 pago) entre cuentas activas; sin filas, cero y "".
//	// CuotasPB: máximo vigente de las tarjetas en 2 o más cuotas, aparte; no entra en PB.
package dominio_test

import (
	"testing"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/dinero"
)

func TestComisionMasAlta_RN31(t *testing.T) {
	activa := func(id int64) dominio.CuentaCobro {
		c := dominio.CuentaCobro{ID: id, Activo: true}
		c.AdmiteTransferencia, c.AdmiteQR, c.AdmiteTarjeta = true, true, true
		return c
	}
	baja := activa(3)
	baja.Activo = false
	cuentas := []dominio.CuentaCobro{activa(1), activa(2), baja}
	f := func(id, cuenta int64, medio string, cuotas *int, pb dinero.PuntosBasicos, d int) dominio.ComisionCobro {
		return dominio.ComisionCobro{ID: id, CuentaCobroID: cuenta, Medio: medio, Cuotas: cuotas, ComisionPB: pb, VigenteDesde: dia(d)}
	}
	casos := []struct {
		nombre     string
		filas      []dominio.ComisionCobro
		pb, cuotas dinero.PuntosBasicos
		medio      string
	}{
		{"sin filas", nil, 0, 0, ""},
		{"transferencia, QR y tarjeta: la mayor", []dominio.ComisionCobro{
			f(1, 1, "TRANSFERENCIA", nil, 80, 1), f(2, 1, "QR", nil, 99, 1), f(3, 2, "TARJETA", nil, 630, 1), f(4, 2, "QR", nil, 200, 1)}, 630, 0, "TARJETA"},
		{"la de transferencia puede ser la mayor", []dominio.ComisionCobro{f(1, 2, "TRANSFERENCIA", nil, 900, 1), f(2, 1, "TARJETA", nil, 630, 1)}, 900, 0, "TRANSFERENCIA"},
		{"cuenta dada de baja no cuenta", []dominio.ComisionCobro{f(1, 3, "QR", nil, 900, 1), f(2, 1, "QR", nil, 99, 1)}, 99, 0, "QR"},
		{"solo cuentas dadas de baja", []dominio.ComisionCobro{f(1, 3, "QR", nil, 900, 1)}, 0, 0, ""},
		{"vale la vigente, no la más alta de la historia", []dominio.ComisionCobro{f(1, 1, "QR", nil, 900, 1), f(2, 1, "QR", nil, 99, 10)}, 99, 0, "QR"},
		{"con fecha futura todavía no", []dominio.ComisionCobro{f(1, 1, "QR", nil, 99, 1), f(2, 1, "QR", nil, 900, 20)}, 99, 0, "QR"},
		{"desde hoy ya cuenta", []dominio.ComisionCobro{f(1, 1, "QR", nil, 99, 1), f(2, 1, "QR", nil, 900, 15)}, 900, 0, "QR"},
		{"las cuotas van aparte", []dominio.ComisionCobro{
			f(1, 1, "TARJETA", cuotasPtr(1), 350, 1), f(2, 1, "TARJETA", cuotasPtr(3), 1200, 1), f(3, 2, "TARJETA", cuotasPtr(6), 1800, 1),
			f(4, 3, "TARJETA", cuotasPtr(12), 3000, 1), f(5, 2, "TARJETA", cuotasPtr(12), 2500, 20)}, 350, 1800, "TARJETA"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := dominio.ComisionMasAlta(cuentas, c.filas, dia(15))
			if got.PB != c.pb || got.Medio != c.medio || got.CuotasPB != c.cuotas {
				t.Errorf("%+v; quiero %d %q cuotas %d", got, c.pb, c.medio, c.cuotas)
			}
		})
	}
}
