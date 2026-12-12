// RF-81 RN-23 RN-23.1 RN-23.2 RN-23.3 RN-23.4 CP-48 CP-49 CP-50 @PC-3 HU-08 (T-PC3-11, tanda 1, dominio).
//
// Símbolos nuevos que fijan estas pruebas (pagos/dominio):
//
//	type ConfigFacturacionCuenta struct{ Activo bool; Desde time.Time; RubroID int64 }
//	type MotivoARevisar string  // MotivoNinguno ("") | MotivoTipo | MotivoCuentaApagada | MotivoAntesDeActivar | MotivoTope | MotivoVencido | MotivoVinculado
//	const LimiteDiasFacturacionCobro = 5
//	func ElegibleRN23(c CobroRecibido, cfg ConfigFacturacionCuenta, tope dinero.Centavos, ahora time.Time) (bool, MotivoARevisar)
//
// tope 0 = sin tope; el monto se compara con >= (RN-09); más de 5 días corridos desde fecha_pago = vencido (RN-19).
package dominio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/dinero"
)

var ahoraFx = time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)

func cobroFx(tipo dominio.TipoCobroRecibido, monto dinero.Centavos, pago time.Time) dominio.CobroRecibido {
	return dominio.CobroRecibido{ID: 1, CuentaCobroID: 1, IDExterno: "mp:1", Monto: monto, FechaPago: pago, Tipo: tipo, Estado: dominio.CobroRecibidoRecibido}
}

func TestElegibleRN23(t *testing.T) {
	const tope = 500_000 // $5.000
	activa := dominio.ConfigFacturacionCuenta{Activo: true, Desde: ahoraFx.Add(-24 * time.Hour), RubroID: 1}
	pagoID := int64(9)
	vinc := cobroFx(dominio.TipoCobroTransferenciaCVU, 100_000, ahoraFx.Add(-time.Hour))
	vinc.PagoID = &pagoID
	for _, c := range []struct {
		nombre string
		cobro  dominio.CobroRecibido
		cfg    dominio.ConfigFacturacionCuenta
		tope   dinero.Centavos
		ok     bool
		motivo dominio.MotivoARevisar
	}{
		{"CVU sí (RN-23.1)", cobroFx(dominio.TipoCobroTransferenciaCVU, 100_000, ahoraFx.Add(-time.Hour)), activa, tope, true, dominio.MotivoNinguno},
		{"envío MP sí (RN-23.1)", cobroFx(dominio.TipoCobroEnvioMP, 100_000, ahoraFx.Add(-time.Hour)), activa, tope, true, dominio.MotivoNinguno},
		{"CP-50 otro ingreso no", cobroFx(dominio.TipoCobroOtroIngreso, 100_000, ahoraFx.Add(-time.Hour)), activa, tope, false, dominio.MotivoTipo},
		{"CP-50 cuenta pausada no", cobroFx(dominio.TipoCobroTransferenciaCVU, 100_000, ahoraFx.Add(-time.Hour)),
			dominio.ConfigFacturacionCuenta{Activo: false, Desde: activa.Desde, RubroID: 1}, tope, false, dominio.MotivoCuentaApagada},
		{"RN-23.2 pago anterior a facturar_desde no", cobroFx(dominio.TipoCobroTransferenciaCVU, 100_000, activa.Desde.Add(-time.Second)), activa, tope, false, dominio.MotivoAntesDeActivar},
		{"RN-23.2 pago justo en facturar_desde sí", cobroFx(dominio.TipoCobroTransferenciaCVU, 100_000, activa.Desde), activa, tope, true, dominio.MotivoNinguno},
		{"CP-50 monto igual al tope va a revisar (>=)", cobroFx(dominio.TipoCobroTransferenciaCVU, tope, ahoraFx.Add(-time.Hour)), activa, tope, false, dominio.MotivoTope},
		{"un centavo menos que el tope sí", cobroFx(dominio.TipoCobroTransferenciaCVU, tope-1, ahoraFx.Add(-time.Hour)), activa, tope, true, dominio.MotivoNinguno},
		{"tope 0 = sin tope", cobroFx(dominio.TipoCobroTransferenciaCVU, 90_000_000, ahoraFx.Add(-time.Hour)), activa, 0, true, dominio.MotivoNinguno},
		{"RN-23.4 justo 5 días sí", cobroFx(dominio.TipoCobroTransferenciaCVU, 100_000, ahoraFx.Add(-5*24*time.Hour)),
			dominio.ConfigFacturacionCuenta{Activo: true, Desde: ahoraFx.Add(-30 * 24 * time.Hour), RubroID: 1}, tope, true, dominio.MotivoNinguno},
		{"RN-23.4 5 días y un segundo no", cobroFx(dominio.TipoCobroTransferenciaCVU, 100_000, ahoraFx.Add(-5*24*time.Hour-time.Second)),
			dominio.ConfigFacturacionCuenta{Activo: true, Desde: ahoraFx.Add(-30 * 24 * time.Hour), RubroID: 1}, tope, false, dominio.MotivoVencido},
		{"RN-23.3 vinculado a una venta no", vinc, activa, tope, false, dominio.MotivoVinculado},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			ok, motivo := dominio.ElegibleRN23(c.cobro, c.cfg, c.tope, ahoraFx)
			if ok != c.ok || motivo != c.motivo {
				t.Errorf("ElegibleRN23 = (%v, %q); quiero (%v, %q)", ok, motivo, c.ok, c.motivo)
			}
		})
	}
}

// 7.4 RN-23 (hueco 4): AFacturar es final (el comprobante dice el resto); NoEsVenta solo vuelve a ARevisar.
func TestTransicionesFacturacionCobro(t *testing.T) {
	for _, ev := range []dominio.EventoCobroRecibido{dominio.EvCobroAFacturar, dominio.EvCobroNoCumpleRN23, dominio.EvCobroNoEsVenta, dominio.EvCobroVolverARevisar} {
		if _, err := dominio.CobroRecibidoAFacturar.Aplicar(ev); !errors.Is(err, dominio.ErrTransicionCobroRecibido) {
			t.Errorf("AFacturar + %s = %v; quiero ErrTransicionCobroRecibido (sin salida)", ev, err)
		}
	}
	if s, err := dominio.CobroRecibidoNoEsVenta.Aplicar(dominio.EvCobroVolverARevisar); err != nil || s != dominio.CobroRecibidoARevisar {
		t.Errorf("NoEsVenta + volver = (%s, %v); quiero ARevisar", s, err)
	}
	for _, ev := range []dominio.EventoCobroRecibido{dominio.EvCobroAFacturar, dominio.EvCobroNoEsVenta} {
		if _, err := dominio.CobroRecibidoNoEsVenta.Aplicar(ev); err == nil {
			t.Errorf("NoEsVenta + %s debería fallar", ev)
		}
	}
}

// CP-49 RN-23.3 (vuelta 2, 9′): un cobro AFacturar sin pago_id es candidato del vínculo 1:1 (no cambia de estado).
func TestEmparejar_CobroAFacturarEsCandidato(t *testing.T) {
	t0 := ahoraFx
	pagos := []dominio.PagoTransferenciaManual{{ID: 5, CuentaCobroID: 1, Monto: 100_000, InicioCobro: t0.Add(-time.Minute), CreadoEn: t0}}
	c := cobroFx(dominio.TipoCobroTransferenciaCVU, 100_000, t0.Add(-30*time.Second))
	c.Estado = dominio.CobroRecibidoAFacturar
	res := dominio.EmparejarTransferenciaManual(pagos, []dominio.CobroRecibido{c}, dominio.VentanaVinculo{Antes: time.Minute, Despues: time.Minute})
	if len(res.Pares) != 1 || res.Pares[0] != (dominio.ParVinculo{PagoID: 5, CobroID: 1}) || len(res.ARevisar) != 0 {
		t.Errorf("resultado = %+v; quiero el par (pago 5, cobro 1) y nada a revisar", res)
	}
}
