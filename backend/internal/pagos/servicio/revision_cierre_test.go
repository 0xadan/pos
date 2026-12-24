// Revisión fiscal y de pagos sobre T-NUE-101..104 (ADR 0114): cada caso de doble factura, con el Cierre Z, el outbox y el
// manejador fiscal reales.
package servicio_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	fiscal "pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

// ventaAMano siembra una venta ya confirmada con un pago anotado a mano, ahora.
func (e *entornoCierre) ventaAMano(id int64, medio string, cuenta, monto int64) {
	e.t.Helper()
	e.sinClavesAjenas()
	e.pagoAnotado(id, medio, cuenta, monto, 1, nil, e.reloj.Ahora())
}

// facturarVenta publica el pedido de factura de la venta, como hace el cobro, y corre el outbox.
func (e *entornoCierre) facturarVenta(ventaID int64) {
	e.t.Helper()
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		_, err := e.cola.Publicar(e.ctx, tx, fiscal.EventoVentaFacturacionPedida,
			map[string]any{"venta_id": ventaID, "politica": "digitales"})
		return err
	}); err != nil {
		e.t.Fatal(err)
	}
	e.procesar()
}

func (e *entornoCierre) totalCbtes() int {
	return e.n(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 11`)
}

// RN-23.3: dos ventas anotadas a mano por otros montos en esa cuenta a esa hora pueden ser la transferencia.
func TestCierreZ_DosVentasConOtroMontoALaHora(t *testing.T) {
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, 400_000)
	e.ventaAMano(900, "TRANSFERENCIA", e.cuentaMP, 150_000)
	e.ventaAMano(901, "TRANSFERENCIA", e.cuentaMP, 250_000)
	if z := e.cerrar(); z.FacturasCobros != 0 {
		t.Fatal("se pidió la factura")
	}
	e.exigirRetenido(cobro, dominio.MotivoMontoDistintoVenta)
}

// RN-23 RN-04: «Facturar» avisa lo mismo que mira el cierre y solo sigue confirmado.
func TestFacturarAMano_AvisaLoQueElCierre(t *testing.T) {
	const monto = 400_000
	devolver := func(cuanto int) func(*entornoCierre, int64) {
		return func(e *entornoCierre, c int64) {
			e.sql(`UPDATE cobro_recibido SET monto_devuelto_centavos = ? WHERE id = ?`, cuanto, c)
		}
	}
	for nombre, c := range map[string]struct {
		preparar func(*entornoCierre, int64)
		motivo   dominio.MotivoARevisar
	}{
		"devolución parcial": {devolver(100), dominio.MotivoDevuelto},
		"ticket sin cobrar":  {func(e *entornoCierre, _ int64) { e.ticket(800, monto, "Pausada") }, dominio.MotivoTicketEnEspera},
		"cobro abierto en la caja": {func(e *entornoCierre, _ int64) {
			e.sinClavesAjenas()
			f := db.Fecha(e.reloj.Ahora())
			e.sql(`INSERT INTO espera_transferencia_cc (cliente_id, cuenta_cobro_id, monto_centavos, estado, clave_solicitud, desde, vence_en,
				usuario_id, created_at) VALUES (1, ?, ?, 'EsperandoPago', 'k-espera', ?, ?, 1, ?)`,
				e.cuentaMP, monto, db.Fecha(e.reloj.Ahora().Add(-time.Hour)), db.Fecha(e.reloj.Ahora().Add(time.Hour)), f)
		}, dominio.MotivoCobroAbierto},
		"venta por otro monto a esa hora": {func(e *entornoCierre, _ int64) {
			e.ventaAMano(900, "TRANSFERENCIA", e.cuentaMP, 150_000)
		}, dominio.MotivoMontoDistintoVenta},
	} {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			cobro := e.cvu(101, monto)
			c.preparar(e, cobro)
			err := e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin)
			dudas, ok := errors.AsType[*dominio.PagoAnotadoError](err)
			if !ok || len(dudas.Dudas) == 0 || dudas.Dudas[0].Motivo != c.motivo {
				t.Fatalf("err = %v (%+v); quiero el aviso %s", err, dudas, c.motivo)
			}
			if e.eventos() != 0 {
				t.Fatal("sin confirmar no se pide")
			}
			if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); err != nil || e.eventos() != 1 {
				t.Fatalf("confirmado: %v, eventos %d", err, e.eventos())
			}
		})
	}
	t.Run("devolución total no se confirma", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, monto)
		devolver(monto)(e, cobro)
		if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); !errors.Is(err, dominio.ErrCobroDevuelto) || e.eventos() != 0 {
			t.Fatalf("err = %v, eventos %d", err, e.eventos())
		}
	})
	t.Run("usado por un intento aprobado", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		cobro := e.cvu(101, monto)
		e.sinClavesAjenas()
		if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
			_, err := e.repo.InsertarIntento(e.ctx, tx, dominio.IntentoCobro{VentaID: 800, Numero: 1, Medio: "QR",
				CuentaCobroID: e.cuentaMP, Monto: monto, ClaveIdempotencia: "k-usado", ReferenciaExterna: "venta-800-1",
				Estado: dominio.IntentoEsperandoPago, VenceEn: e.reloj.Ahora(), CreadoEn: e.reloj.Ahora()})
			return err
		}); err != nil {
			t.Fatal(err)
		}
		e.sql(`UPDATE intento_cobro SET estado = 'Aprobado', respuesta_json = '{"id_externo":"mp:101"}' WHERE venta_id = 800`)
		if err := e.svc.FacturarCobroAMano(e.ctx, cobro, true, pin); !errors.Is(err, dominio.ErrCobroVinculado) || e.eventos() != 0 {
			t.Fatalf("err = %v, eventos %d", err, e.eventos())
		}
	})
}

// RN-23.3 RN-04: si el cobro ya se facturó (o tiene la factura pedida) y después se anota un pago que puede ser él, la
// factura del pago espera a que se elija.
func TestAnotarDespues_CobroYaFacturado(t *testing.T) {
	const monto = 400_000
	casos := map[string]struct {
		medio        string
		cuentaManual bool
		despues      time.Duration
		sinProcesar  bool
		seUneSolo    bool
	}{
		"misma cuenta a los 2 minutos":  {medio: "TRANSFERENCIA", despues: 2 * time.Minute, seUneSolo: true},
		"misma cuenta a los 10 minutos": {medio: "TRANSFERENCIA", despues: 10 * time.Minute},
		"otra cuenta":                   {medio: "TRANSFERENCIA", cuentaManual: true, despues: 10 * time.Minute},
		"QR a mano":                     {medio: "QR", despues: 2 * time.Minute},
		"tarjeta a mano":                {medio: "TARJETA", cuentaManual: true, despues: time.Hour},
		"con la factura pedida":         {medio: "QR", despues: time.Minute, sinProcesar: true},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			e.svc.ConVentanaVinculo(ventanaRN03)
			cobro := e.cvu(101, monto)
			e.cerrar()
			if !c.sinProcesar {
				e.procesar()
			}
			e.reloj.Avanzar(c.despues)
			cuenta := e.cuentaMP
			if c.cuentaManual {
				cuenta = e.manualID
			}
			e.ventaAMano(900, c.medio, cuenta, monto)
			e.vincular(900)
			l := e.aElegir()
			if !c.seUneSolo && (len(l) != 1 || len(l[0].Candidatos) != 1 || l[0].Candidatos[0].ID != cobro) {
				t.Fatalf("a elegir = %+v", l)
			}
			e.facturarVenta(900)
			if n := e.totalCbtes(); n != 1 {
				t.Fatalf("facturas = %d; quiero 1", n)
			}
			if c.sinProcesar { // el worker frena el cobro (ya está anotado) y sale solo la factura de la venta
				return
			}
			if c.seUneSolo {
				if len(l) != 0 {
					t.Fatalf("a elegir = %+v", l)
				}
				return
			}
			if err := e.svc.ElegirTransferencia(e.ctx, 900, &cobro); err != nil {
				t.Fatal(err)
			}
			e.reloj.Avanzar(2 * time.Minute)
			e.procesar()
			if n := e.totalCbtes(); n != 1 {
				t.Fatalf("facturas tras elegir = %d; quiero 1", n)
			}
		})
	}
	t.Run("es otra plata: se factura", func(t *testing.T) {
		e := nuevoEntornoCierre(t)
		e.cvu(101, monto)
		e.cerrar()
		e.procesar()
		e.reloj.Avanzar(time.Hour)
		e.ventaAMano(900, "QR", e.manualID, monto)
		e.vincular(900)
		e.facturarVenta(900)
		if err := e.svc.ElegirTransferencia(e.ctx, 900, nil); err != nil {
			t.Fatal(err)
		}
		e.reloj.Avanzar(2 * time.Minute)
		e.procesar()
		if n := e.totalCbtes(); n != 2 {
			t.Fatalf("facturas = %d; quiero 2", n)
		}
	})
}

// ADR 0109 RN-04: anulada por completo la factura del cobro, la venta unida a él se factura.
func TestVentaUnidaACobroAnuladoConNC(t *testing.T) {
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, 400_000)
	e.cerrar()
	e.procesar()
	// Sin armar la NC entera: interesa solo cómo lee la venta una factura ya anulada.
	e.sql(`DROP TRIGGER comprobante_fiscal_nc_asociado`)
	e.sql(`DROP TRIGGER comprobante_fiscal_transicion`)
	e.sql(`PRAGMA ignore_check_constraints = ON`)
	e.sql(`UPDATE comprobante_fiscal SET estado = 'AnuladaConNC' WHERE cobro_recibido_id = ?`, cobro)
	e.reloj.Avanzar(time.Hour)
	e.ventaAMano(900, "TRANSFERENCIA", e.cuentaMP, 400_000)
	e.sql(`UPDATE cobro_recibido SET pago_id = 900 WHERE id = ?`, cobro)
	e.facturarVenta(900)
	if n := e.n(`SELECT count(*) FROM comprobante_fiscal WHERE pago_id = 900`); n != 1 {
		t.Fatalf("facturas de la venta = %d; quiero 1", n)
	}
}

// RN-23 ADR 0114: un ticket con «Transferencia» abierta después del cierre frena la emisión automática.
func TestCierreZ_WorkerVeElTicketConTransferenciaAbierta(t *testing.T) {
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, 400_000)
	e.cerrar()
	e.sinClavesAjenas()
	e.ticket(800, 400_000, "EsperandoPago")
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		_, err := e.repo.InsertarIntento(e.ctx, tx, dominio.IntentoCobro{VentaID: 800, Numero: 1, Medio: "TRANSFERENCIA",
			CuentaCobroID: e.manualID, Monto: 400_000, ClaveIdempotencia: "k-abierta", ReferenciaExterna: "venta-800-1",
			Estado: dominio.IntentoEsperandoPago, VenceEn: e.reloj.Ahora().Add(time.Hour), CreadoEn: e.reloj.Ahora()})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	e.procesar()
	if e.cbtes(cobro) != 0 || e.estadoCobro(cobro) != "ARevisar" {
		t.Fatalf("comprobantes %d, estado %s", e.cbtes(cobro), e.estadoCobro(cobro))
	}
}

type manejadorEspia struct{ n int }

func (m *manejadorEspia) Manejar(context.Context, outbox.Evento) (outbox.Resultado, error) {
	m.n++
	return outbox.Resultado{}, nil
}

// RNF-03 ADR 0074: con Mercado Pago colgado se pregunta una vez por cuenta y lo que viene detrás en el carril fiscal no
// espera a los quince.
func TestCierreZ_MercadoPagoColgadoNoTrabaElCarrilFiscal(t *testing.T) {
	e := nuevoEntornoCierre(t)
	espia := &manejadorEspia{}
	e.cola.Registrar("PruebaFiscal", espia, outbox.Politica{MaxIntentos: outbox.SinTope, Carril: outbox.CarrilFiscal})
	for i := range int64(15) {
		e.llega(ingresoCVU(101+i, 100_000+i*1_000, e.reloj.Ahora()))
	}
	e.cerrar()
	if e.eventos() != 15 {
		t.Fatalf("eventos = %d", e.eventos())
	}
	e.mpPagos.mu.Lock()
	e.mpPagos.err = context.DeadlineExceeded
	antes := len(e.mpPagos.filtros)
	e.mpPagos.mu.Unlock()
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		_, err := e.cola.Publicar(e.ctx, tx, "PruebaFiscal", map[string]any{})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	e.procesar()
	llamadas := func() int {
		e.mpPagos.mu.Lock()
		defer e.mpPagos.mu.Unlock()
		return len(e.mpPagos.filtros) - antes
	}
	if llamadas() != 1 || espia.n != 1 {
		t.Fatalf("llamadas a MP = %d, evento nuevo atendido %d", llamadas(), espia.n)
	}
	// Cada vez que vence la espera pregunta uno solo, y la espera crece.
	for i, pasa := range []time.Duration{5 * time.Second, 5 * time.Second, 5 * time.Second} {
		e.reloj.Avanzar(pasa)
		e.procesar()
		if quiero := []int{2, 2, 3}[i]; llamadas() != quiero {
			t.Fatalf("paso %d: llamadas = %d; quiero %d", i, llamadas(), quiero)
		}
	}
}

// RN-23 (ADR 0114): que la búsqueda no traiga el cobro no prueba que se devolvió.
func TestCierreZ_MercadoPagoNoLoMuestra(t *testing.T) {
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, 400_000)
	e.mpPagos.mu.Lock()
	e.mpPagos.pagos = nil
	e.mpPagos.mu.Unlock()
	e.cerrar()
	e.procesar()
	if e.cbtes(cobro) != 0 || e.estadoCobro(cobro) != "ARevisar" || e.motivo(cobro) != dominio.MotivoNoFigura {
		t.Fatalf("comprobantes %d, estado %s, motivo %s", e.cbtes(cobro), e.estadoCobro(cobro), e.motivo(cobro))
	}
	if n := e.n(`SELECT monto_devuelto_centavos FROM cobro_recibido WHERE id = ?`, cobro); n != 0 {
		t.Fatalf("devuelto = %d; quiero 0", n)
	}
	err := e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin)
	if d, ok := errors.AsType[*dominio.PagoAnotadoError](err); !ok || d.Dudas[0].Motivo != dominio.MotivoNoFigura {
		t.Fatalf("err = %v", err)
	}
}

// RN-23 RF-25: después de recuperar una copia, un cobro anterior puede haberse facturado ya.
func TestFacturarAMano_DespuesDeRestaurar(t *testing.T) {
	for _, accion := range []string{"RESTAURAR_BACKUP", "VOLVER_ATRAS"} {
		e := nuevoEntornoCierre(t)
		viejo := e.cvu(101, 400_000)
		e.reloj.Avanzar(time.Hour)
		f := db.Fecha(e.reloj.Ahora())
		e.sql(`INSERT INTO log_auditoria (usuario_id, dispositivo_id, accion, entidad, fecha_hora, created_at) VALUES (1, 1, ?, 'backup', ?, ?)`, accion, f, f)
		e.reloj.Avanzar(time.Hour)
		nuevo := e.cvu(102, 450_000)
		err := e.svc.FacturarCobroAMano(e.ctx, viejo, false, pin)
		if d, ok := errors.AsType[*dominio.PagoAnotadoError](err); !ok || d.Dudas[0].Motivo != dominio.MotivoRestaurado {
			t.Fatalf("%s: viejo = %v", accion, err)
		}
		if err := e.svc.FacturarCobroAMano(e.ctx, viejo, true, pin); err != nil {
			t.Fatal(err)
		}
		if err := e.svc.FacturarCobroAMano(e.ctx, nuevo, false, pin); err != nil {
			t.Fatalf("%s: uno posterior no pide confirmar: %v", accion, err)
		}
	}
}

// ventanaRN03 es la de producción (RN-03).
var ventanaRN03 = dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute}

// RF-20 RN-23: el cierre factura solo lo que se mostró; lo que llegó después queda para el próximo.
func TestCierreZ_SoloLoQueSeVio(t *testing.T) {
	e := nuevoEntornoCierre(t)
	a := e.cvu(101, 110_000)
	v, err := e.svc.VistaPreviaCierre(e.ctx)
	if err != nil || len(v.SeFacturan.IDs) != 1 || v.SeFacturan.IDs[0] != a {
		t.Fatalf("vista previa = %+v, %v", v.SeFacturan, err)
	}
	b := e.cvu(102, 220_000)
	if z := e.cerrarViendo(v.SeFacturan.IDs); z.FacturasCobros != 1 {
		t.Fatalf("pedidas = %d; quiero 1", z.FacturasCobros)
	}
	e.procesar()
	if e.cbtes(a) != 1 || e.cbtes(b) != 0 || e.estadoCobro(b) != "Recibido" {
		t.Fatalf("a %d, b %d (%s)", e.cbtes(a), e.cbtes(b), e.estadoCobro(b))
	}
	e.abrirTurno()
	if z := e.cerrarViendo([]int64{}); z.FacturasCobros != 0 {
		t.Fatal("con la lista vacía no se pide nada")
	}
	e.abrirTurno()
	e.cerrar()
	e.procesar()
	if e.cbtes(b) != 1 {
		t.Fatal("sin la lista sale todo lo limpio")
	}
}

// RN-23 (ADR 0114): mientras la factura está pedida el cobro ya cuenta como facturado.
func TestCobroPorIDExterno_FacturaPedida(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.cvu(101, 400_000)
	e.cerrar()
	c, ok, err := e.svc.CobroPorIDExterno(e.ctx, "mp:101")
	if err != nil || !ok || !c.FacturaEnCola {
		t.Fatalf("cobro = %+v, %v, %v", c, ok, err)
	}
}

// RNF-02: con muchos pagos, buscar los anotados a mano usa su índice.
func TestPagosAnotadosPosibles_ConMuchosPagos(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.sinClavesAjenas()
	ahora := e.reloj.Ahora()
	e.sql(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 100000)
		INSERT INTO pago (id, venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, created_at)
		SELECT i + 1000, i + 1000, 1, ?, 'QR', 100 + i % 997, 'APROBADO', 1, strftime('%Y-%m-%dT%H:%M:%fZ', ?, '-' || i || ' minutes') FROM n`,
		e.cuentaMP, db.Fecha(ahora))
	filas, err := e.base.Lector().QueryContext(e.ctx, `EXPLAIN QUERY PLAN SELECT id FROM pago p
		WHERE p.aprobado_manual = 1 AND p.id_externo IS NULL AND p.created_at BETWEEN ? AND ?`, db.Fecha(ahora), db.Fecha(ahora))
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	plan := ""
	for filas.Next() {
		var a, b, c int
		var d string
		if err := filas.Scan(&a, &b, &c, &d); err != nil {
			t.Fatal(err)
		}
		plan += d
	}
	if !strings.Contains(plan, "pago_anotado_a_mano") {
		t.Fatalf("plan = %s", plan)
	}
	inicio := time.Now()
	for range 20 {
		if _, err := e.repo.PagosAnotadosPosibles(e.ctx, e.base.Lector(), dominio.BusquedaDe(
			dominio.CobroRecibido{Monto: 500, FechaPago: ahora}, ahora, dominio.ConfigCobrosRecibidosPorDefecto())); err != nil {
			t.Fatal(err)
		}
	}
	if d := time.Since(inicio); d > 5*time.Second {
		t.Fatalf("20 búsquedas = %s", d)
	}
}
