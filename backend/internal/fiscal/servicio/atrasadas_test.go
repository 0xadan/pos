// RF-09 RN-21 @PC-3 (T-NUE-110, I41): cargar el punto de venta o el certificado que faltaba avisa las facturas atrasadas
// que saldrían solas y no guarda nada hasta que el Dueño las confirma.
package servicio_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

func exigirAtrasadas(t *testing.T, err error, montos ...int64) []servicio.FacturaAtrasada {
	t.Helper()
	var a *servicio.AtrasadasSinConfirmar
	if !errors.As(err, &a) || !errors.Is(err, dominio.ErrFacturasAtrasadas) {
		t.Fatalf("error = %v; quiero el aviso de facturas atrasadas", err)
	}
	var total int64
	for _, m := range montos {
		total += m
	}
	if len(a.Facturas) != len(montos) || int64(a.Total()) != total {
		t.Fatalf("aviso = %+v; quiero %d por %d", a.Facturas, len(montos), total)
	}
	for i, m := range montos {
		if int64(a.Facturas[i].MontoCentavos) != m {
			t.Errorf("factura %d = %+v; quiero %d", i, a.Facturas[i], m)
		}
	}
	return a.Facturas
}

func auditoriasConfig(e *fiscaltest.Entorno) int {
	return e.Contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'`)
}

func TestPuntoDeVentaAvisaFacturasAtrasadas_RF09(t *testing.T) {
	c := nuevoCt(t)
	c.SinPuntoVenta(cuitB)
	cobrado := c.Reloj.Ahora()
	mixta := c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "EFECTIVO", Monto: 50_000}, fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 140_000, Cuit: cuitB},
		fiscaltest.PagoFx{Medio: "QR", Monto: 30_000, Cuit: cuitA})
	c.pedirVenta(mixta.ID, nil)
	c.procesar() // espera el punto de venta de B; la de A ya se creó
	pago := c.NuevoPagoCC(cuitB, 20_000)
	c.imputarCC(pago, 20_000, 1)
	c.pedirCC(pago, nil) // todavía no lo miró el worker: también cuenta
	falla := c.pedirVenta(c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "QR", Monto: 70_000, Cuit: cuitB}).ID, nil)
	c.SQL(`UPDATE outbox SET estado = 'ERROR', ultimo_error = 'x' WHERE id = ?`, falla) // no se reintenta: no sale
	c.Reloj.Avanzar(5 * 24 * time.Hour)

	pv := 3
	d := dominio.DatosFiscalesCuit{PuntoVenta: &pv}
	// Sin PIN no se cuenta nada.
	_, err := c.svc.GuardarDatos(c.Ctx, cuitB, d, "0000", false)
	esperarError(t, err, dominio.ErrPINIncorrecto)
	// Los demás datos se guardan sin preguntar.
	if _, err := c.svc.GuardarDatos(c.Ctx, cuitB, dominio.DatosFiscalesCuit{Domicilio: "Mitre 1"}, fiscaltest.PIN, false); err != nil {
		t.Fatal(err)
	}
	antes := auditoriasConfig(c.Entorno)
	_, err = c.svc.GuardarDatos(c.Ctx, cuitB, d, fiscaltest.PIN, false)
	fs := exigirAtrasadas(t, err, 140_000, 20_000)
	if fs[0].VentaID != mixta.ID || fs[0].PagoID != mixta.Pagos[1] || !fs[0].Cobrado.Equal(cobrado) || fs[1].VentaID != 0 || fs[1].PagoID != pago {
		t.Errorf("facturas = %+v", fs)
	}
	if n := c.Contar(`SELECT count(*) FROM cuit_monotributo WHERE cuit = ? AND punto_venta IS NOT NULL`, cuitB); n != 0 || auditoriasConfig(c.Entorno) != antes {
		t.Fatal("sin confirmar guardó el punto de venta o auditó")
	}

	r, err := c.svc.GuardarDatos(c.Ctx, cuitB, d, fiscaltest.PIN, true)
	if err != nil || r.PuntoVenta == nil || *r.PuntoVenta != 3 {
		t.Fatalf("confirmado = %+v, %v", r, err)
	}
	if _, crudo, _, _ := ultimaAuditoria(t, c.Entorno); !strings.Contains(crudo, `"facturas_atrasadas":2`) || !strings.Contains(crudo, `"facturas_atrasadas_centavos":160000`) {
		t.Errorf("auditoría = %s; quiero cuántas y cuánto", crudo)
	}
	// Cambiar un punto de venta que ya estaba no pregunta.
	pv = 4
	if _, err := c.svc.GuardarDatos(c.Ctx, cuitB, d, fiscaltest.PIN, false); err != nil {
		t.Fatal(err)
	}
}

// RF-81: el cobro recibido sin venta que espera el punto de venta también sale solo.
func TestPuntoDeVentaAvisaCobroRecibidoAtrasado_RF81(t *testing.T) {
	f := nuevoFzc(t)
	f.SinPuntoVenta(cuitB)
	pol, err := dominio.NuevaPolitica("digitales")
	if err != nil {
		t.Fatal(err)
	}
	svc := f.Svc.ConContingencia(nil, servicio.NuevoManejadorFacturacion(f.Base, pol, f.o, f.Reloj), f.o)
	f.pedirCobro(f.cvu(100_000), false, topeCobroFx)
	f.procesar()
	pv := 3
	_, err = svc.GuardarDatos(f.Ctx, cuitB, dominio.DatosFiscalesCuit{PuntoVenta: &pv}, fiscaltest.PIN, false)
	if fs := exigirAtrasadas(t, err, 100_000); fs[0].VentaID != 0 || fs[0].PagoID != 0 {
		t.Errorf("factura = %+v; quiero sin venta ni pago", fs[0])
	}
}

func TestCertificadoAvisaFacturasAtrasadas_RF09(t *testing.T) {
	c := nuevoCt(t)
	vender := func(monto int64) {
		c.pedirVenta(c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: dinero.Centavos(monto), Cuit: cuitA}).ID, nil)
	}
	par := fiscaltest.Par(t, cuitA, 200)
	cargar := func(confirmar bool) error {
		_, err := c.svc.CargarCertificado(c.Ctx, cuitA, par.CertPEM, registro.Secreto(par.ClavePEM), fiscaltest.PIN, confirmar)
		return err
	}
	vender(140_000)
	c.procesar() // creada: espera el certificado
	// Con un certificado vigente las facturas ya salían solas: renovarlo no pregunta.
	if err := cargar(false); err != nil {
		t.Fatal(err)
	}
	c.SQL(`UPDATE cuit_monotributo SET cert_vence = ? WHERE cuit = ?`, db.Fecha(c.Reloj.Ahora().Add(-time.Hour)), cuitA)
	vender(20_000) // el pedido todavía no corrió
	exigirAtrasadas(t, cargar(false), 20_000, 140_000)
	// Sin punto de venta no sale nada: pregunta quien lo cargue.
	c.SinPuntoVenta(cuitA)
	if err := cargar(false); err != nil {
		t.Fatal(err)
	}
	c.PuntoVenta(cuitA, 1)
	c.SQL(`UPDATE cuit_monotributo SET cert_vence = ? WHERE cuit = ?`, db.Fecha(c.Reloj.Ahora().Add(-time.Hour)), cuitA)
	// Una emisión detenida al restaurar (ADR 0083) no sale sola: no cuenta.
	c.SQL(`UPDATE outbox SET proximo_intento = ? WHERE evento = ?`, db.Fecha(servicio.EmisionDetenida), servicio.EventoComprobanteEmisionPedida)
	exigirAtrasadas(t, cargar(false), 20_000)
	if err := cargar(true); err != nil {
		t.Fatal(err)
	}
	if _, crudo, _, _ := ultimaAuditoria(t, c.Entorno); !strings.Contains(crudo, `"facturas_atrasadas":1`) {
		t.Errorf("auditoría = %s", crudo)
	}
}
