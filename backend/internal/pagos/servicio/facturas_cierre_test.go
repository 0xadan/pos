// Facturas de los cobros recibidos al Cierre Z (T-NUE-104, ADR 0114). Se arma con el poller, el Cierre Z, el outbox y el
// manejador fiscal reales; Mercado Pago es el espía y ARCA no existe (la emisión queda pendiente).
package servicio_test

import (
	"context"
	"log/slog"
	"strconv"
	"sync"
	"testing"
	"time"

	contabilidadsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	contabilidad "pos/backend/internal/contabilidad/servicio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscal "pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
)

type entornoCierre struct {
	*entornoCobros
	cola *outbox.Outbox
	cont *contabilidad.Servicio
	// sinCancelar deja los tickets en espera como estaban al cerrar.
	sinCancelar bool
}

func nuevoEntornoCierre(t *testing.T) *entornoCierre {
	t.Helper()
	e := &entornoCierre{entornoCobros: nuevoEntornoCobros(t)}
	e.sql(`UPDATE cuit_monotributo SET punto_venta = 4 WHERE cuit = ?`, cuit1)
	e.cola = outbox.Nuevo(e.base, e.reloj, slog.Default())
	pol, err := fiscaldominio.NuevaPolitica("digitales")
	if err != nil {
		t.Fatal(err)
	}
	e.svc.ConFacturacionCobros(e.cola, func(context.Context, db.Ejecutor) (dinero.Centavos, error) { return topeFx, nil },
		fiscaldominio.ExigeIdentificacion)
	fiscal.NuevoManejadorFacturacion(e.base, pol, e.cola, e.reloj).ConRevisorCobros(e.svc).Registrar(e.cola)
	aud := auditoria.NuevoServicio(e.reloj, e.base, contabilidad.Acciones()...)
	e.cont, err = contabilidad.NuevoConFlags(e.base, contabilidadsqlite.NuevoRepositorio(e.base), contabilidadsqlite.NuevoVentas(),
		e.reloj, aud, flags.MasUsados{Cantidad: 1, Dias: 1}, true)
	if err != nil {
		t.Fatal(err)
	}
	e.cont.ConOutbox(e.cola).
		ConCancelarEspera(func(ctx context.Context, tx db.Ejecutor, _ int64) (int, error) {
			if e.sinCancelar {
				return 0, nil
			}
			_, err := tx.ExecContext(ctx, `UPDATE venta SET estado = 'Cancelada', motivo_cancelacion = 'Cierre de caja' WHERE estado = 'Pausada'`)
			return 0, err
		}).
		ConFacturasCobros(func(ctx context.Context, tx db.Ejecutor, vistos []int64) (contabilidaddominio.FacturasCobros, error) {
			f, err := e.svc.PedirFacturasDelCierre(ctx, tx, vistos)
			return contabilidaddominio.FacturasCobros{Pedidas: f.Pedidas, Retenidas: f.Retenidas, MontoCentavos: f.Monto}, err
		})
	e.abrirTurno()
	e.activarFacturacion()
	e.reloj.Avanzar(time.Minute)
	return e
}

func (e *entornoCierre) abrirTurno() {
	e.t.Helper()
	if _, err := e.cont.AbrirTurno(e.ctx, 0); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entornoCierre) cerrar() contabilidaddominio.ResultadoCierreZ {
	e.t.Helper()
	p, err := e.cont.PreviaZ(e.ctx, 0)
	if err != nil {
		e.t.Fatal(err)
	}
	z, err := e.cont.CerrarZ(e.ctx, 0, p.EsperadoCentavos)
	if err != nil {
		e.t.Fatal(err)
	}
	return z
}

func (e *entornoCierre) cerrarViendo(vistos []int64) contabilidaddominio.ResultadoCierreZ {
	e.t.Helper()
	p, err := e.cont.PreviaZ(e.ctx, 0)
	if err != nil {
		e.t.Fatal(err)
	}
	z, err := e.cont.CerrarZViendo(e.ctx, 0, p.EsperadoCentavos, nil, nil, "", "", vistos)
	if err != nil {
		e.t.Fatal(err)
	}
	return z
}

// llega mete los pagos en Mercado Pago y deja que el poller los lea.
func (e *entornoCierre) llega(pagos ...dominio.PagoMP) {
	e.t.Helper()
	e.mpPagos.mu.Lock()
	e.mpPagos.pagos = append(e.mpPagos.pagos, pagos...)
	e.mpPagos.mu.Unlock()
	e.consultar()
}

func (e *entornoCierre) cvu(id, monto int64) int64 {
	e.t.Helper()
	e.llega(ingresoCVU(id, monto, e.reloj.Ahora()))
	return e.cobroDe(id)
}

func (e *entornoCierre) cobroDe(id int64) int64 {
	e.t.Helper()
	return int64(e.n(`SELECT id FROM cobro_recibido WHERE id_externo = ?`, "mp:"+strconv.FormatInt(id, 10)))
}

func (e *entornoCierre) procesar() {
	e.t.Helper()
	for range 500 {
		hubo, err := e.cola.ProcesarUno(e.ctx)
		if err != nil {
			e.t.Fatal(err)
		}
		if !hubo {
			return
		}
	}
	e.t.Fatal("el outbox no termina")
}

func (e *entornoCierre) eventos() int {
	return e.n(`SELECT count(*) FROM outbox WHERE evento = 'CobroRecibidoFacturacionPedida'`)
}

func (e *entornoCierre) cbtes(cobro int64) int {
	return e.n(`SELECT count(*) FROM comprobante_fiscal WHERE cobro_recibido_id = ?`, cobro)
}

// ticket siembra una venta sin cobrar creada ahora.
func (e *entornoCierre) ticket(id, total int64, estado string) {
	e.t.Helper()
	f := db.Fecha(e.reloj.Ahora())
	e.sql(`INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, total_bruto_centavos, total_final_centavos, created_at)
		VALUES (?, ?, 1, 1, 1, ?, ?, ?, ?, ?)`, id, id, f, estado, total, total, f)
}

// exigirRetenido: sin evento ni comprobante, ARevisar y con ese motivo en la lista.
func (e *entornoCierre) exigirRetenido(cobro int64, motivo dominio.MotivoARevisar) {
	e.t.Helper()
	e.procesar()
	if n, m := e.eventos(), e.cbtes(cobro); n != 0 || m != 0 {
		e.t.Fatalf("eventos = %d, comprobantes = %d; quiero 0 y 0", n, m)
	}
	if s := e.estadoCobro(cobro); s != "ARevisar" {
		e.t.Fatalf("estado = %s; quiero ARevisar", s)
	}
	if got := e.motivo(cobro); got != motivo {
		e.t.Fatalf("motivo = %q; quiero %q", got, motivo)
	}
}

func (e *entornoCierre) motivo(cobro int64) dominio.MotivoARevisar {
	e.t.Helper()
	lista, _, err := e.svc.ListarCobrosRecibidos(e.ctx, 0, "", 100)
	if err != nil {
		e.t.Fatal(err)
	}
	for _, c := range lista {
		if c.ID == cobro {
			return c.MotivoARevisar
		}
	}
	e.t.Fatalf("no está el cobro %d", cobro)
	return ""
}

// RF-81 RF-20 RN-23 RN-16 CP-48: con la llave prendida nada se factura al llegar; el Cierre Z pide una Factura C a
// Consumidor Final por cada cobro limpio, con el CUIT de su cuenta.
func TestCierreZ_FacturaLosCobrosLimpios_RN23(t *testing.T) {
	e := nuevoEntornoCierre(t)
	a, b, c := e.cvu(101, 110_000), e.cvu(102, 220_000), e.cvu(103, 330_000)
	e.procesar()
	if n := e.eventos(); n != 0 {
		t.Fatalf("eventos antes del cierre = %d; quiero 0 (no se factura al instante)", n)
	}
	v, err := e.svc.VistaPreviaCierre(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if v.SeFacturan.Cantidad != 3 || v.SeFacturan.Monto != 660_000 || v.ARevisar.Cantidad != 0 || v.SinFacturar.Cantidad != 0 {
		t.Fatalf("vista previa = %+v", v)
	}
	if e.eventos() != 0 || e.estadoCobro(a) != "Recibido" {
		t.Fatal("la vista previa no puede escribir")
	}
	z := e.cerrar()
	if z.FacturasCobros != 3 || z.MontoFacturasCobros != 660_000 || z.CobrosARevisar != 0 {
		t.Fatalf("cierre = %d facturas, %d, %d a revisar", z.FacturasCobros, z.MontoFacturasCobros, z.CobrosARevisar)
	}
	if n := e.eventos(); n != 3 {
		t.Fatalf("eventos = %d; quiero 3", n)
	}
	e.procesar()
	for id, monto := range map[int64]int{a: 110_000, b: 220_000, c: 330_000} {
		n := e.n(`SELECT count(*) FROM comprobante_fiscal WHERE cobro_recibido_id = ? AND tipo_cbte = 11 AND cuit = ? AND monto_centavos = ?
			AND doc_tipo = 99 AND doc_nro = '0' AND condicion_iva_receptor = 5`, id, cuit1, monto)
		if n != 1 || e.estadoCobro(id) != "AFacturar" {
			t.Errorf("cobro %d: %d facturas, estado %s", id, n, e.estadoCobro(id))
		}
	}
}

// RN-23.3 (T-NUE-104): cada caso de doble factura deja el cobro a revisar, sin evento ni comprobante. El pago se anota
// después de que llegó el cobro: es el cierre el que tiene que verlo.
func TestCierreZ_NoFacturaLoDudoso_RN23(t *testing.T) {
	const monto = 400_000
	anotado := func(medio string, cuentaManual bool, delta int64, antes time.Duration) func(*entornoCierre, int64) {
		return func(e *entornoCierre, _ int64) {
			e.sinClavesAjenas()
			cuenta := e.cuentaMP
			if cuentaManual {
				cuenta = e.manualID
			}
			e.pagoAnotado(900, medio, cuenta, monto+delta, 1, nil, e.reloj.Ahora().Add(-antes))
		}
	}
	casos := map[string]struct {
		preparar func(*entornoCierre, int64)
		motivo   dominio.MotivoARevisar
	}{
		"ticket en espera con ese total": {func(e *entornoCierre, _ int64) { e.ticket(800, monto, "Pausada") }, dominio.MotivoTicketEnEspera},
		"ticket que pasa al turno siguiente": {func(e *entornoCierre, _ int64) {
			e.sinCancelar = true
			e.ticket(800, monto, "Pausada")
		}, dominio.MotivoTicketEnEspera},
		"ticket con una parte cobrada: falta ese monto": {func(e *entornoCierre, _ int64) {
			e.sinCancelar = true
			e.ticket(800, monto+300_000, "Pausada")
			if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
				_, err := e.repo.InsertarIntento(e.ctx, tx, dominio.IntentoCobro{VentaID: 800, Numero: 1, Medio: "QR",
					CuentaCobroID: e.cuentaMP, Monto: 300_000, ClaveIdempotencia: "k-parcial", ReferenciaExterna: "venta-800-1",
					Estado: dominio.IntentoAprobado, VenceEn: e.reloj.Ahora(), CreadoEn: e.reloj.Ahora()})
				return err
			}); err != nil {
				e.t.Fatal(err)
			}
		}, dominio.MotivoTicketEnEspera},
		"venta anotada 2 días antes":                {anotado("TRANSFERENCIA", false, 0, 48*time.Hour), dominio.MotivoPagoAnotado},
		"monto cercano el mismo día":                {anotado("TRANSFERENCIA", false, 30_000, 2*time.Hour), dominio.MotivoPagoAnotado},
		"otro monto en la misma cuenta, a esa hora": {anotado("TRANSFERENCIA", false, 30_000, 0), dominio.MotivoMontoDistintoVenta},
		"QR manual en otra cuenta":                  {anotado("QR", true, 0, 0), dominio.MotivoPagoAnotado},
		"tarjeta manual en otra cuenta":             {anotado("TARJETA", true, 0, 0), dominio.MotivoPagoAnotado},
		"cobro de cuenta del mismo monto": {func(e *entornoCierre, _ int64) {
			e.sinClavesAjenas()
			f := db.Fecha(e.reloj.Ahora())
			e.sql(`INSERT INTO pago (id, movimiento_cc_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, created_at)
				VALUES (901, 55, 1, ?, 'TRANSFERENCIA', ?, 'APROBADO', 1, ?)`, e.cuentaMP, monto, f)
		}, dominio.MotivoPagoAnotado},
		"la caja está esperando esa transferencia": {func(e *entornoCierre, _ int64) {
			e.sinClavesAjenas()
			f := db.Fecha(e.reloj.Ahora())
			e.sql(`INSERT INTO espera_transferencia_cc (cliente_id, cuenta_cobro_id, monto_centavos, estado, clave_solicitud, desde, vence_en,
				usuario_id, created_at) VALUES (1, ?, ?, 'EsperandoPago', 'k-espera', ?, ?, 1, ?)`,
				e.cuentaMP, monto, db.Fecha(e.reloj.Ahora().Add(-time.Hour)), db.Fecha(e.reloj.Ahora().Add(time.Hour)), f)
		}, dominio.MotivoCobroAbierto},
		"más de 5 días sin cierre": {func(e *entornoCierre, _ int64) { e.reloj.Avanzar(6 * 24 * time.Hour) }, dominio.MotivoVencido},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			cobro := e.cvu(101, monto)
			c.preparar(e, cobro)
			v, err := e.svc.VistaPreviaCierre(e.ctx)
			if err != nil {
				t.Fatal(err)
			}
			if v.SeFacturan.Cantidad != 0 || v.ARevisar.Cantidad != 1 || v.ARevisar.Cuentas[0].Cobros[0].Cobro.MotivoARevisar != c.motivo {
				t.Fatalf("vista previa = %+v", v)
			}
			if z := e.cerrar(); z.FacturasCobros != 0 || z.CobrosARevisar != 1 {
				t.Fatalf("cierre = %d facturas y %d a revisar; quiero 0 y 1", z.FacturasCobros, z.CobrosARevisar)
			}
			e.exigirRetenido(cobro, c.motivo)
			// Los que quedan a revisar pasan al día siguiente y el próximo cierre no los factura.
			e.abrirTurno()
			e.cerrar()
			e.procesar()
			if e.eventos() != 0 || e.cbtes(cobro) != 0 {
				t.Fatal("el segundo cierre lo facturó")
			}
			if v, err = e.svc.VistaPreviaCierre(e.ctx); err != nil || v.ARevisar.Cantidad != 1 {
				t.Fatalf("vista previa después = %+v, %v", v, err)
			}
		})
	}
}

// RN-09 RN-23: desde el tope no hay a quién pedirle el DNI.
func TestCierreZ_DesdeElTope_RN09(t *testing.T) {
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, topeFx)
	e.cerrar()
	e.exigirRetenido(cobro, dominio.MotivoTope)
}

// RN-23 (T-NUE-104): con devolución no se factura solo, ni si ya venía devuelto, ni si se devolvió después de leerlo, ni
// si Mercado Pago ya no lo muestra como acreditado.
func TestCierreZ_CobroConDevolucion_RN23(t *testing.T) {
	devuelto := func(e *entornoCierre, monto dinero.Centavos) {
		p := ingresoCVU(101, 400_000, e.reloj.Ahora())
		p.Detalle, p.Devuelto = "partially_refunded", monto
		e.mpPagos.mu.Lock()
		e.mpPagos.pagos = []dominio.PagoMP{p}
		e.mpPagos.mu.Unlock()
	}
	t.Run("ya venía devuelto en parte", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		devuelto(e, 100)
		e.consultar()
		cobro := e.cobroDe(101)
		if z := e.cerrar(); z.FacturasCobros != 0 {
			t.Fatal("se pidió la factura")
		}
		e.exigirRetenido(cobro, dominio.MotivoDevuelto)
	})
	t.Run("el poller lo vuelve a leer devuelto", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, 400_000)
		devuelto(e, 100)
		e.consultar()
		if n := e.n(`SELECT monto_devuelto_centavos FROM cobro_recibido WHERE id = ?`, cobro); n != 100 {
			t.Fatalf("devuelto = %d; quiero 100", n)
		}
		e.cerrar()
		e.exigirRetenido(cobro, dominio.MotivoDevuelto)
	})
	t.Run("con algo devuelto guardado, aunque siga Recibido", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, 400_000)
		e.sql(`UPDATE cobro_recibido SET monto_devuelto_centavos = 100 WHERE id = ?`, cobro)
		if z := e.cerrar(); z.FacturasCobros != 0 {
			t.Fatal("se pidió la factura")
		}
		e.exigirRetenido(cobro, dominio.MotivoDevuelto)
	})
	for nombre, despues := range map[string]func(*entornoCierre){
		"devuelto después de leerlo": func(e *entornoCierre) { devuelto(e, 100) },
	} {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			cobro := e.cvu(101, 400_000)
			despues(e)
			e.cerrar()
			e.procesar()
			if e.cbtes(cobro) != 0 || e.estadoCobro(cobro) != "ARevisar" || e.motivo(cobro) != dominio.MotivoDevuelto {
				t.Fatalf("comprobantes %d, estado %s, motivo %s", e.cbtes(cobro), e.estadoCobro(cobro), e.motivo(cobro))
			}
		})
	}
}

// RN-23 RNF-03: sin Mercado Pago para comprobar la devolución la factura espera; no se emite a ciegas.
func TestCierreZ_SinMercadoPagoEspera(t *testing.T) {
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, 400_000)
	e.mpPagos.mu.Lock()
	e.mpPagos.err = dominio.ErrMPSinConexion
	e.mpPagos.mu.Unlock()
	e.cerrar()
	e.procesar()
	if e.cbtes(cobro) != 0 || e.n(`SELECT count(*) FROM outbox WHERE evento = 'CobroRecibidoFacturacionPedida' AND estado = 'PENDIENTE'`) != 1 {
		t.Fatal("tiene que quedar esperando")
	}
	v, err := e.svc.VistaPreviaCierre(e.ctx)
	if err != nil || v.YaPedidas.Cantidad != 1 || v.SeFacturan.Cantidad != 0 {
		t.Fatalf("vista previa = %+v, %v", v, err)
	}
	// Otro cierre no la pide de nuevo.
	e.abrirTurno()
	if z := e.cerrar(); z.FacturasCobros != 0 || e.eventos() != 1 {
		t.Fatalf("pedidas %d, eventos %d", z.FacturasCobros, e.eventos())
	}
	e.mpPagos.mu.Lock()
	e.mpPagos.err = nil
	e.mpPagos.mu.Unlock()
	e.reloj.Avanzar(2 * time.Minute)
	e.procesar()
	if e.cbtes(cobro) != 1 {
		t.Fatal("con conexión tiene que facturar")
	}
}

// RN-23 (T-NUE-104): anotado a mano entre el cierre y la emisión, el worker lo frena.
func TestCierreZ_AnotadoDespuesDelCierre(t *testing.T) {
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, 400_000)
	e.cerrar()
	e.sinClavesAjenas()
	e.pagoAnotado(900, "QR", e.manualID, 400_000, 1, nil, e.reloj.Ahora())
	e.procesar()
	if e.cbtes(cobro) != 0 || e.estadoCobro(cobro) != "ARevisar" {
		t.Fatalf("comprobantes %d, estado %s", e.cbtes(cobro), e.estadoCobro(cobro))
	}
}

// RN-23.2 RN-23.3 CP-50: en pausa, anterior a la activación, unido a una venta o con la llave apagada no se factura.
func TestCierreZ_PausaVinculoYLlaveApagada(t *testing.T) {
	apagar := func(e *entornoCierre) {
		if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, false, 1, pin); err != nil {
			e.t.Fatal(err)
		}
	}
	for nombre, preparar := range map[string]func(*entornoCierre, int64){
		"pausado": func(e *entornoCierre, _ int64) { apagar(e) },
		"pausado y reanudado": func(e *entornoCierre, _ int64) {
			apagar(e)
			e.reloj.Avanzar(time.Minute)
			e.activarFacturacion()
		},
		"unido a una venta": func(e *entornoCierre, c int64) {
			e.sinClavesAjenas()
			e.pagoAnotado(900, "TRANSFERENCIA", e.cuentaMP, 400_000, 1, nil, e.reloj.Ahora())
			e.sql(`UPDATE cobro_recibido SET pago_id = 900, estado = 'ARevisar' WHERE id = ?`, c)
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			cobro := e.cvu(101, 400_000)
			preparar(e, cobro)
			if z := e.cerrar(); z.FacturasCobros != 0 {
				t.Fatal("se pidió la factura")
			}
			e.procesar()
			if e.eventos() != 0 || e.cbtes(cobro) != 0 {
				t.Fatalf("eventos %d, comprobantes %d", e.eventos(), e.cbtes(cobro))
			}
		})
	}
	t.Run("llave apagada se informa aparte", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		apagar(e)
		cobro := e.cvu(101, 400_000)
		v, err := e.svc.VistaPreviaCierre(e.ctx)
		if err != nil || v.SinFacturar.Cantidad != 1 || v.SinFacturar.Monto != 400_000 || v.SeFacturan.Cantidad != 0 ||
			v.SinFacturar.Cuentas[0].Motivo != dominio.MotivoCuentaApagada {
			t.Fatalf("vista previa = %+v, %v", v, err)
		}
		e.cerrar()
		if e.eventos() != 0 || e.estadoCobro(cobro) != "Recibido" {
			t.Fatal("con la llave apagada no se toca")
		}
	})
}

// RN-04 RN-23.3 RNF-08: cierre repetido y evento entregado dos veces dejan una sola factura.
func TestCierreZ_RepetidoYEventoDoble(t *testing.T) {
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, 400_000)
	e.cerrar()
	e.abrirTurno()
	e.cerrar() // antes de que el worker lo procese
	if e.eventos() != 1 {
		t.Fatalf("eventos = %d; quiero 1", e.eventos())
	}
	e.procesar()
	// El mismo pedido entregado otra vez (un corte antes de darlo por procesado).
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		_, err := e.cola.Publicar(e.ctx, tx, fiscal.EventoCobroRecibidoFacturacionPedida,
			map[string]any{"cobro_recibido_id": cobro, "manual": false, "tope_centavos": topeFx})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	e.procesar()
	e.abrirTurno()
	e.cerrar()
	e.procesar()
	if e.eventos() != 2 || e.cbtes(cobro) != 1 {
		t.Fatalf("eventos %d, comprobantes %d; quiero 2 (el repetido) y 1", e.eventos(), e.cbtes(cobro))
	}
}

// RN-04 RN-21: «Facturar» a mano al mismo tiempo que el Cierre Z: una sola factura.
func TestCierreZ_EnCarreraConFacturarAMano(t *testing.T) {
	e := nuevoEntornoCierre(t)
	for i := range 20 {
		cobro := e.cvu(int64(200+i), int64(100_000+i*1_000))
		var wg sync.WaitGroup
		errs := make(chan error, 2)
		wg.Add(2)
		p, err := e.cont.PreviaZ(e.ctx, 0)
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			defer wg.Done()
			errs <- e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin)
		}()
		go func() {
			defer wg.Done()
			_, err := e.cont.CerrarZ(e.ctx, 0, p.EsperadoCentavos)
			errs <- err
		}()
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatalf("vuelta %d: %v", i, err)
			}
		}
		e.procesar()
		if n := e.cbtes(cobro); n != 1 {
			t.Fatalf("vuelta %d: comprobantes = %d; quiero 1", i, n)
		}
		e.abrirTurno()
	}
}

// RN-02 (ADR 0112): la vista previa suma por CUIT lo que se va a facturar para avisar del tope.
func TestVistaPreviaCierre_Tope_RN02(t *testing.T) {
	e := nuevoEntornoCierre(t)
	var pedido map[string]dinero.Centavos
	e.svc.ConProyeccionTope(func(_ context.Context, extra map[string]dinero.Centavos) ([]dominio.AvisoTope, error) {
		pedido = extra
		return []dominio.AvisoTope{{CUIT: cuit1, NivelAhora: "amarilla", NivelDespues: "superado"}}, nil
	})
	e.cvu(101, 110_000)
	e.cvu(102, 220_000)
	v, err := e.svc.VistaPreviaCierre(e.ctx)
	if err != nil || len(v.Tope) != 1 || pedido[cuit1] != 330_000 {
		t.Fatalf("tope = %+v, pedido = %v, %v", v.Tope, pedido, err)
	}
}
