// RF-81 RN-09 RN-23 RN-21 ADR 0041 @PC-3 (T-PC3-11, revisión ronda 1): motivo de rubro, facturar a mano sobre el tope, auditoría
// del pedido, reanudar sin rubro nuevo y baja de la cuenta.
package servicio_test

import (
	"context"
	"errors"
	"testing"
	"time"

	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// M2: un ARevisar cuyo rubro dejó de estar habilitado en CUIT_RUBRO dice «rubro_no_habilitado».
func TestMotivoRubroNoHabilitado(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.conFacturacion()
	e.activarFacturacion()
	c := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6001", 80_000, e.reloj.Ahora())
	e.sql(`INSERT INTO cuit_rubro (cuit, rubro_id, created_at) VALUES (?, 2, ?)`, cuit1, db.Fecha(e.reloj.Ahora()))
	cobros, _, err := e.svc.ListarCobrosRecibidos(e.ctx, 0, "", 50)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range cobros {
		if x.ID == c {
			if x.MotivoARevisar != dominio.MotivoRubroNoHabilitado {
				t.Fatalf("motivo = %q; quiero rubro_no_habilitado", x.MotivoARevisar)
			}
			return
		}
	}
	t.Fatal("el cobro no figura en la lista")
}

// F2/M3/P4: facturar a mano rechaza al pedir si el monto llega al tope (>=) o si el tope es ilegible (ADR 0041).
func TestFacturarAManoRechazaTopeEIlegible(t *testing.T) {
	e := nuevoEntornoCobros(t)
	pub := e.conFacturacion()
	e.activarFacturacion()
	en := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6101", topeFx, e.reloj.Ahora())
	if err := e.svc.FacturarCobroAMano(e.ctx, en, false, pin); !esError(err, dominio.ErrCobroSobreTope) {
		t.Fatalf("monto == tope = %v; quiero ErrCobroSobreTope", err)
	}
	debajo := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6102", topeFx-1, e.reloj.Ahora())
	if err := e.svc.FacturarCobroAMano(e.ctx, debajo, false, pin); err != nil {
		t.Fatalf("monto < tope: %v", err)
	}
	e.svc.ConFacturacionCobros(pub, func(context.Context, db.Ejecutor) (dinero.Centavos, error) { return 0, errors.New("ilegible") }, fiscaldominio.ExigeIdentificacion)
	otro := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6103", 1_000, e.reloj.Ahora())
	if err := e.svc.FacturarCobroAMano(e.ctx, otro, false, pin); !esError(err, dominio.ErrCobroSobreTope) {
		t.Fatalf("tope ilegible = %v; quiero rechazo (falla cerrado)", err)
	}
	if n := len(pub.lista()); n != 1 {
		t.Errorf("eventos = %d; quiero 1 (solo el de debajo del tope)", n)
	}
	// tope 0 = sin tope
	e.svc.ConFacturacionCobros(pub, func(context.Context, db.Ejecutor) (dinero.Centavos, error) { return 0, nil }, fiscaldominio.ExigeIdentificacion)
	if err := e.svc.FacturarCobroAMano(e.ctx, en, false, pin); err != nil {
		t.Errorf("tope 0 = sin tope: %v", err)
	}
}

// S1: la auditoría del pedido a mano no afirma que haya factura: detalle pedido=true.
func TestFacturarAManoAuditaPedido(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.conFacturacion()
	e.activarFacturacion()
	c := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6201", 80_000, e.reloj.Ahora())
	if err := e.svc.FacturarCobroAMano(e.ctx, c, false, pin); err != nil {
		t.Fatal(err)
	}
	if n := e.n(`SELECT count(*) FROM log_auditoria WHERE accion = ? AND json_extract(detalle_json, '$.pedido') = 1`,
		servicio.AccionCobroFacturadoManual); n != 1 {
		t.Errorf("auditorías con pedido=true = %d; quiero 1", n)
	}
}

// D2: reanudar sin mandar rubro conserva el de la cuenta; sin rubro previo sigue exigiéndolo.
func TestReanudarSinRubroNuevo(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.conFacturacion()
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 0, pin); err == nil {
		t.Fatal("activar sin rubro previo ni nuevo debía fallar")
	}
	e.activarFacturacion()
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, false, 0, pin); err != nil {
		t.Fatal(err)
	}
	cta, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 0, pin)
	if err != nil || !cta.FacturarAutomatico || cta.RubroID == nil || *cta.RubroID != 1 {
		t.Fatalf("reanudar sin rubro = (%+v, %v); quiero activa con el rubro 1", cta, err)
	}
}

// F7: dar de baja la cuenta apaga la facturación automática (como quitar MP); reactivar no la enciende.
func TestBajaCuentaApagaFacturacion(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.conFacturacion()
	e.activarFacturacion()
	if _, err := e.svc.BajaCuenta(e.ctx, e.cuentaMP, pin); err != nil {
		t.Fatal(err)
	}
	if n := e.n(`SELECT facturar_automatico FROM cuenta_cobro WHERE id = ?`, e.cuentaMP); n != 0 {
		t.Fatalf("facturar_automatico tras la baja = %d; quiero 0", n)
	}
	if _, err := e.svc.ReactivarCuenta(e.ctx, e.cuentaMP, pin); err != nil {
		t.Fatal(err)
	}
	if n := e.n(`SELECT facturar_automatico FROM cuenta_cobro WHERE id = ?`, e.cuentaMP); n != 0 {
		t.Errorf("facturar_automatico tras reactivar = %d; quiero 0", n)
	}
}

// RF-80 RF-81 RN-23.2 (ADR 0047): «Facturarlos solos» exige «Ver los cobros»; apagar «Ver» apaga las dos, con su auditoría, y
// al volver a prender solo entra lo nuevo.
func TestFacturarSolosExigeVerCobros(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.conFacturacion()
	e.sql(`UPDATE cuenta_cobro SET ver_cobros = 0 WHERE id = ?`, e.cuentaMP)
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 1, pin); !esError(err, dominio.ErrFacturarSinVerCobros) {
		t.Fatalf("facturar sin ver los cobros = %v; quiero ErrFacturarSinVerCobros", err)
	}
	ver := func(prendida bool) dominio.CuentaCobro {
		t.Helper()
		cta, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, prendida, true, pin)
		if err != nil {
			t.Fatal(err)
		}
		return cta
	}
	ver(true)
	e.activarFacturacion()
	cobro := e.cobroEn(dominio.CobroRecibidoRecibido, dominio.TipoCobroTransferenciaCVU, "901", 100_000, e.reloj.Ahora())
	if cta := ver(false); cta.VerCobros || cta.FacturarAutomatico {
		t.Fatalf("apagar «Ver» dejó ver=%v facturar=%v; quiero las dos apagadas", cta.VerCobros, cta.FacturarAutomatico)
	}
	if n := e.auditorias(servicio.AccionFacturacionCobrosCambiada); n != 2 {
		t.Errorf("auditorías FACTURACION_COBROS_CAMBIADA = %d; quiero 2 (activar y apagar con «Ver»)", n)
	}
	e.reloj.Avanzar(time.Minute)
	if cta := ver(true); cta.FacturarAutomatico {
		t.Fatal("volver a prender «Ver» no prende la facturación")
	}
	e.activarFacturacion()
	e.cerrarCaja()
	if s := e.estadoCobro(cobro); s != "Recibido" {
		t.Errorf("cobro anterior = %s; quiero Recibido, sin tocar (RN-23.2)", s)
	}
}

// Una cuenta que ya había quedado facturando sin ver se corrige al volver a guardar «Ver» apagado.
func TestApagarVerCorrigeCuentaDesatada(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.conFacturacion()
	e.activarFacturacion()
	e.sql(`UPDATE cuenta_cobro SET ver_cobros = 0 WHERE id = ?`, e.cuentaMP)
	cta, sinCambios, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, false, true, pin)
	if err != nil || sinCambios || cta.FacturarAutomatico {
		t.Fatalf("guardar «Ver» apagado = (facturar=%v, %v, %v); quiero facturar apagada", cta.FacturarAutomatico, sinCambios, err)
	}
}

// pinConHook acepta cualquier PIN del Dueño y corre un gancho antes: simula otro dispositivo cambiando la cuenta entre la
// lectura previa y la transacción.
type pinConHook struct{ hook func() }

func (p pinConHook) VerificarDueno(context.Context, string, int64, int64, registro.Secreto) (int64, error) {
	p.hook()
	return 1, nil
}

// RN-23.2 RF-81 (T3): un cambio intercalado (otro dispositivo activó) no reinicia facturar_desde: se relee dentro de la tx.
func TestConfigurarFacturacion_RelecturaEnTxNoReiniciaDesde(t *testing.T) {
	e := nuevoEntornoCobros(t)
	aud := auditoria.NuevoServicio(e.reloj, e.base, append(servicio.Acciones(), usuarios.Acciones()...)...)
	e.sql(`UPDATE cuenta_cobro SET ver_cobros = 1 WHERE id = ?`, e.cuentaMP)
	original := e.reloj.Ahora().Add(-2 * time.Hour)
	pin := pinConHook{hook: func() {
		e.sql(`UPDATE cuenta_cobro SET facturar_automatico = 1, facturar_desde = ?, rubro_id = 1 WHERE id = ?`, db.Fecha(original), e.cuentaMP)
	}}
	svc := servicio.Nuevo(e.base, e.repo, pin, e.reloj, aud)
	svc.ConFacturacionCobros(&pubEspia{}, func(context.Context, db.Ejecutor) (dinero.Centavos, error) { return topeFx, nil }, fiscaldominio.ExigeIdentificacion)
	cta, _, err := svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, true, 1, "1234")
	if err != nil {
		t.Fatal(err)
	}
	if cta.FacturarDesde == nil || !cta.FacturarDesde.Equal(original) {
		t.Errorf("facturar_desde = %v; quiero %v (la otra activación manda)", cta.FacturarDesde, original)
	}
}

// RN-23 RN-19 ADR 0114: un cobro con fecha_pago de hace 6 días en cuenta activa no se factura: el cierre lo deja a
// revisar con motivo «vencido» (no queda Recibido en silencio).
func TestCierreCobroVencidoARevisar(t *testing.T) {
	e := nuevoEntornoCobros(t)
	pub := e.conFacturacion()
	if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
		t.Fatal(err)
	}
	e.activarFacturacion()
	e.sql(`UPDATE cuenta_cobro SET facturar_desde = ? WHERE id = ?`, db.Fecha(e.reloj.Ahora().Add(-240*time.Hour)), e.cuentaMP)
	e.mpPagos.pagos = []dominio.PagoMP{ingresoCVU(3101, 100_000, e.reloj.Ahora().Add(-144*time.Hour))}
	c := e.consultar()["3101"]
	e.cerrarCaja()
	if ev := pub.lista(); len(ev) != 0 || e.estadoCobro(c.ID) != "ARevisar" {
		t.Errorf("eventos = %+v, estado %s; quiero ninguno y ARevisar", ev, e.estadoCobro(c.ID))
	}
}

// RF-81 RN-23.3 (T8): facturar a mano un cobro AFacturar o NoEsVenta falla con ErrCobroEstado y no publica.
func TestFacturarAManoEstadoFinalRechazado(t *testing.T) {
	for _, est := range []dominio.EstadoCobroRecibido{dominio.CobroRecibidoAFacturar, dominio.CobroRecibidoNoEsVenta} {
		t.Run(string(est), func(t *testing.T) {
			e := nuevoEntornoCobros(t)
			pub := e.conFacturacion()
			e.activarFacturacion()
			c := e.cobroEn(est, dominio.TipoCobroTransferenciaCVU, "6301", 80_000, e.reloj.Ahora())
			if err := e.svc.FacturarCobroAMano(e.ctx, c, false, pin); !errors.Is(err, dominio.ErrCobroEstado) {
				t.Errorf("= %v; quiero ErrCobroEstado", err)
			}
			if n := len(pub.lista()); n != 0 {
				t.Errorf("eventos = %d; quiero 0", n)
			}
		})
	}
}

// RN-09 RN-23 CP-08 (corrección H3 de PC-3): facturar a mano usa la regla de tope inyectada; sin regla con tope > 0
// falla cerrado (ErrCobroSobreTope), sin pánico.
func TestFacturarAMano_ReglaRN09Inyectada(t *testing.T) {
	e := nuevoEntornoCobros(t)
	pub := e.conFacturacion()
	e.activarFacturacion()
	tope := func(context.Context, db.Ejecutor) (dinero.Centavos, error) { return topeFx, nil }
	e.svc.ConFacturacionCobros(pub, tope, func(dinero.Centavos, dinero.Centavos) bool { return true })
	bajo := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6201", topeFx-1, e.reloj.Ahora())
	if err := e.svc.FacturarCobroAMano(e.ctx, bajo, false, pin); !esError(err, dominio.ErrCobroSobreTope) {
		t.Fatalf("regla espía que exige bajo el tope = %v; quiero ErrCobroSobreTope", err)
	}
	e.svc.ConFacturacionCobros(pub, tope, nil)
	if err := e.svc.FacturarCobroAMano(e.ctx, bajo, false, pin); !esError(err, dominio.ErrCobroSobreTope) {
		t.Fatalf("sin regla con tope > 0 = %v; quiero ErrCobroSobreTope (falla cerrado)", err)
	}
	e.svc.ConFacturacionCobros(pub, tope, func(dinero.Centavos, dinero.Centavos) bool { return false })
	sobre := e.cobroEn(dominio.CobroRecibidoARevisar, dominio.TipoCobroTransferenciaCVU, "6202", topeFx, e.reloj.Ahora())
	if err := e.svc.FacturarCobroAMano(e.ctx, sobre, false, pin); err != nil {
		t.Fatalf("regla espía que no exige sobre el tope: %v", err)
	}
	if n := len(pub.lista()); n != 1 {
		t.Errorf("eventos = %d; quiero 1", n)
	}
}

func (p pinConHook) DuenoVerificado(context.Context) bool { return false }
