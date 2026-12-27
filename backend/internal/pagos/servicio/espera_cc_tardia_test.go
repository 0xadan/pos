// RF-81 RN-23 RN-04 @PC-3 (auditoría 2026-12-26, N-02; decisión D15 del Dueño): la transferencia de una deuda que llega
// tarde. La ventana de RN-03 dura minutos, pero la espera del cobro de cuenta sigue abierta para «Buscar de nuevo» hasta
// 12 h: mientras siga abierta, un cobro por ese monto en esa cuenta no se factura solo a Consumidor Final.
package servicio_test

import (
	"testing"
	"time"

	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
)

// esperaDeDeuda abre ahora una espera de transferencia de $4.000 con la ventana de RN-03 (3 min antes, 5 después).
func (e *entornoCierre) esperaDeDeuda(monto int64, estado string) {
	e.t.Helper()
	e.sinClavesAjenas()
	ahora := e.reloj.Ahora()
	e.sql(`INSERT INTO espera_transferencia_cc (cliente_id, cuenta_cobro_id, monto_centavos, estado, clave_solicitud, desde, vence_en,
		usuario_id, created_at) VALUES (1, ?, ?, ?, 'k-espera-tarde', ?, ?, 1, ?)`,
		e.cuentaMP, monto, estado, db.Fecha(ahora.Add(-3*time.Minute)), db.Fecha(ahora.Add(5*time.Minute)), db.Fecha(ahora))
}

func TestCierreZ_TransferenciaDeDeudaQueLlegaTarde_N02(t *testing.T) {
	const monto = 400_000
	for nombre, c := range map[string]struct {
		estado   string
		tarde    time.Duration
		otro     int64 // monto del cobro que llega; 0 = el de la espera
		retenido bool
	}{
		"llega a las 2 h con la espera abierta: queda a revisar":        {"EsperandoPago", 2 * time.Hour, 0, true},
		"llega a los 6 min, apenas vencida la ventana: queda a revisar": {"EsperandoPago", 6 * time.Minute, 0, true},
		"llega justo a las 12 h: queda a revisar":                       {"EsperandoPago", 12 * time.Hour, 0, true},
		"llega pasadas las 12 h: se factura sola":                       {"EsperandoPago", 12*time.Hour + time.Minute, 0, false},
		"la espera se canceló: se factura sola":                         {"Cancelado", 2 * time.Hour, 0, false},
		"otro monto: se factura sola":                                   {"EsperandoPago", 2 * time.Hour, monto + 100, false},
	} {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			e.esperaDeDeuda(monto, c.estado)
			e.reloj.Avanzar(c.tarde)
			llega := int64(monto)
			if c.otro != 0 {
				llega = c.otro
			}
			cobro := e.cvu(101, llega)
			z := e.cerrar()
			if c.retenido {
				if z.FacturasCobros != 0 || e.eventos() != 0 {
					t.Fatalf("se pidió la factura (%d, eventos %d): saldría a Consumidor Final", z.FacturasCobros, e.eventos())
				}
				e.exigirRetenido(cobro, dominio.MotivoCobroAbierto)
				return
			}
			if z.FacturasCobros != 1 {
				t.Fatalf("facturas pedidas = %d; quiero 1", z.FacturasCobros)
			}
		})
	}
}

// El tope de pagos es el de «Buscar de nuevo»: si uno cambia sin el otro, el control deja de cubrir la espera.
func TestTopeEsperaTransferenciaCC_IgualAlDeBuscarDeNuevo_N02(t *testing.T) {
	if dominio.TopeEsperaTransferenciaCC != contabilidaddominio.TopeBuscarDeNuevo {
		t.Fatalf("tope de pagos = %v; quiero %v, el de «Buscar de nuevo»", dominio.TopeEsperaTransferenciaCC, contabilidaddominio.TopeBuscarDeNuevo)
	}
}

// Revisión de pagos, H4: la espera abierta de una deuda no le saca al cobro la retención por un ticket sin cobrar. Fuera
// de la ventana de RN-03 el cobro queda con sus tickets, para el aviso en la caja y la unión con esa venta.
func TestEsperaDeDeudaAbierta_NoApagaLaRetencionPorTicket_N02(t *testing.T) {
	const monto = 400_000
	e := nuevoEntornoCierre(t)
	e.esperaDeDeuda(monto, "EsperandoPago")
	e.ticket(800, monto, "Pausada")
	e.reloj.Avanzar(2 * time.Hour)
	cobro := e.cvu(101, monto)
	if n := e.n(`SELECT count(*) FROM cobro_ticket_espera WHERE cobro_recibido_id = ? AND venta_id = 800`, cobro); n != 1 {
		t.Fatalf("tickets por los que se retuvo = %d; quiero 1", n)
	}
	if s := e.estadoCobro(cobro); s != "ARevisar" {
		t.Fatalf("estado = %s; quiero ARevisar", s)
	}
}
