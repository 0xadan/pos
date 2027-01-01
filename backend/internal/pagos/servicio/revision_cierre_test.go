// Revisión fiscal y de pagos sobre T-NUE-101..104 (ADR 0114): cada caso de doble factura, con el Cierre Z, el outbox y el
// manejador fiscal reales.
package servicio_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	contabilidad "pos/backend/internal/contabilidad/servicio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	fiscal "pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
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
			if err := e.svc.ElegirTransferencia(e.ctx, 900, &cobro, pin); err != nil {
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
		if err := e.svc.ElegirTransferencia(e.ctx, 900, nil, pin); err != nil {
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
	if e.cbtes(cobro) != 0 || e.estadoCobro(cobro) != "ARevisar" || e.motivo(cobro) != dominio.MotivoTicketEnEspera {
		t.Fatalf("comprobantes %d, estado %s, motivo %s", e.cbtes(cobro), e.estadoCobro(cobro), e.motivo(cobro))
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

// ejecutorEspia guarda la última consulta, para pedirle el plan a la misma que corre el repositorio.
type ejecutorEspia struct {
	db.Ejecutor
	consulta string
	args     []any
}

func (s *ejecutorEspia) QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	s.consulta, s.args = q, args
	return s.Ejecutor.QueryContext(ctx, q, args...)
}

// RNF-02: con muchos pagos, buscar los anotados a mano usa el índice de la migración 0109.
func TestPagosAnotadosPosibles_ConMuchosPagos(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.sinClavesAjenas()
	ahora := e.reloj.Ahora()
	e.sql(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 100000)
		INSERT INTO pago (id, venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, created_at)
		SELECT i + 1000, i + 1000, 1, ?, 'QR', 100 + i % 997, 'APROBADO', 1, strftime('%Y-%m-%dT%H:%M:%fZ', ?, '-' || i || ' minutes') FROM n`,
		e.cuentaMP, db.Fecha(ahora))
	espia := &ejecutorEspia{Ejecutor: e.base.Lector()}
	if _, err := e.repo.PagosAnotadosPosibles(e.ctx, espia, dominio.BusquedaDe(
		dominio.CobroRecibido{Monto: 500, FechaPago: ahora}, ahora, dominio.ConfigCobrosRecibidosPorDefecto())); err != nil {
		t.Fatal(err)
	}
	filas, err := e.base.Lector().QueryContext(e.ctx, "EXPLAIN QUERY PLAN "+espia.consulta, espia.args...)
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
		plan += d + "; "
	}
	if !strings.Contains(plan, "pago_anotado_a_mano") {
		t.Fatalf("plan = %s", plan)
	}
}

// Pruebas de los frenos que las mutaciones de la revisión dejaban pasar (T-NUE-104).

// RN-23 RF-20 RF-25: al cerrar después de recuperar una copia, un cobro anterior puede haberse facturado ya.
func TestCierreZ_DespuesDeRestaurar(t *testing.T) {
	for _, accion := range []string{"RESTAURAR_BACKUP", "VOLVER_ATRAS"} {
		t.Run(accion, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			cobro := e.cvu(101, 400_000)
			e.reloj.Avanzar(time.Hour)
			f := db.Fecha(e.reloj.Ahora())
			e.sql(`INSERT INTO log_auditoria (usuario_id, dispositivo_id, accion, entidad, fecha_hora, created_at)
				VALUES (1, 1, ?, 'backup', ?, ?)`, accion, f, f)
			if z := e.cerrar(); z.FacturasCobros != 0 || z.CobrosARevisar != 1 {
				t.Fatalf("cierre = %d facturas y %d a revisar; quiero 0 y 1", z.FacturasCobros, z.CobrosARevisar)
			}
			e.exigirRetenido(cobro, dominio.MotivoRestaurado)
		})
	}
}

// RN-23 RF-20 ADR 0031: con un 429 al comprobar la devolución se espera lo que pide Mercado Pago, también la caja.
func TestCierreZ_429AlComprobarEspera(t *testing.T) {
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, 400_000)
	ponerError := func(err error) int {
		e.mpPagos.mu.Lock()
		defer e.mpPagos.mu.Unlock()
		e.mpPagos.err = err
		return len(e.mpPagos.filtros)
	}
	antes := ponerError(&dominio.LimiteMP{Espera: 30 * time.Second})
	e.cerrar()
	e.procesar()
	if n := ponerError(&dominio.LimiteMP{Espera: 30 * time.Second}); n != antes+1 {
		t.Fatalf("llamadas = %d; quiero 1", n-antes)
	}
	if e.cbtes(cobro) != 0 || e.estadoCobro(cobro) != "Recibido" ||
		e.n(`SELECT count(*) FROM outbox WHERE evento = 'CobroRecibidoFacturacionPedida' AND estado = 'PENDIENTE'`) != 1 {
		t.Fatalf("comprobantes %d, estado %s; quiero el pedido esperando", e.cbtes(cobro), e.estadoCobro(cobro))
	}
	e.reloj.Avanzar(29 * time.Second)
	e.procesar()
	if err := e.svc.ConsultarCobrosCuenta(e.ctx, e.cuentaMP); err != nil {
		t.Fatal(err)
	}
	if n := ponerError(nil); n != antes+1 {
		t.Fatalf("llamadas antes de los 30 s = %d; quiero 1", n-antes)
	}
	e.reloj.Avanzar(2 * time.Second)
	e.procesar()
	if n := e.cbtes(cobro); n != 1 {
		t.Fatalf("comprobantes = %d; quiero 1", n)
	}
}

// RN-23 RF-20: un pago que Mercado Pago ya no da por acreditado (en mediación) no se factura, sin anotar devolución.
func TestCierreZ_PagoNoAcreditado(t *testing.T) {
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, 400_000)
	e.mpPagos.mu.Lock()
	e.mpPagos.pagos[0].Detalle, e.mpPagos.pagos[0].Devuelto = "in_mediation", 0
	e.mpPagos.mu.Unlock()
	e.cerrar()
	e.procesar()
	if e.cbtes(cobro) != 0 || e.estadoCobro(cobro) != "ARevisar" || e.motivo(cobro) != dominio.MotivoNoFigura {
		t.Fatalf("comprobantes %d, estado %s, motivo %s", e.cbtes(cobro), e.estadoCobro(cobro), e.motivo(cobro))
	}
	if n := e.n(`SELECT monto_devuelto_centavos FROM cobro_recibido WHERE id = ?`, cobro); n != 0 {
		t.Fatalf("devuelto = %d; quiero 0", n)
	}
}

// RN-23 RF-20 ADR 0094: un tramo cobrado y devuelto no achica lo que falta pagar del ticket.
func TestCierreZ_SaldoConTramoDevuelto(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.sinClavesAjenas()
	e.sinCancelar = true
	cobro := e.cvu(101, 400_000)
	e.ticket(800, 1_000_000, "Pausada")
	var devuelto int64
	for i, monto := range []dinero.Centavos{600_000, 300_000} {
		if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
			id, err := e.repo.InsertarIntento(e.ctx, tx, dominio.IntentoCobro{VentaID: 800, Numero: i + 1, Medio: "QR",
				CuentaCobroID: e.cuentaMP, Monto: monto, ClaveIdempotencia: fmt.Sprintf("k-tramo-%d", i),
				ReferenciaExterna: fmt.Sprintf("venta-800-%d", i+1), Estado: dominio.IntentoAprobado,
				VenceEn: e.reloj.Ahora(), CreadoEn: e.reloj.Ahora()})
			devuelto = id.ID
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	e.sql(`INSERT INTO devolucion_tramo (venta_id, intento_id, turno_id, dispositivo_id, usuario_id, autorizado_por, cuenta_cobro_id,
		medio, monto_centavos, modo, estado, clave_idempotencia, created_at)
		VALUES (800, ?, 1, 1, 1, 1, ?, 'QR', 300000, 'API', 'DEVUELTA', 'k-dev', ?)`, devuelto, e.cuentaMP, db.Fecha(e.reloj.Ahora()))
	if z := e.cerrar(); z.FacturasCobros != 0 || z.CobrosARevisar != 1 {
		t.Fatalf("cierre = %d facturas y %d a revisar; quiero 0 y 1", z.FacturasCobros, z.CobrosARevisar)
	}
	e.exigirRetenido(cobro, dominio.MotivoTicketEnEspera)
}

// RN-23.2 RF-20: pausar y reanudar no recoge lo anterior; el cierre no lo pide ni lo manda a revisar.
func TestCierreZ_AntesDeActivarNoSeToca(t *testing.T) {
	e := nuevoEntornoCierre(t)
	cobro := e.cvu(101, 400_000)
	if _, _, err := e.svc.ConfigurarFacturacionCobros(e.ctx, e.cuentaMP, false, 1, pin); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
	e.activarFacturacion()
	v, err := e.svc.VistaPreviaCierre(e.ctx)
	if err != nil || v.SinFacturar.Cantidad != 1 || v.SinFacturar.Cuentas[0].Motivo != dominio.MotivoAntesDeActivar ||
		v.SeFacturan.Cantidad != 0 || v.ARevisar.Cantidad != 0 {
		t.Fatalf("vista previa = %+v, %v", v, err)
	}
	if z := e.cerrar(); z.FacturasCobros != 0 || z.CobrosARevisar != 0 {
		t.Fatalf("cierre = %d facturas y %d a revisar; quiero 0 y 0", z.FacturasCobros, z.CobrosARevisar)
	}
	if s := e.estadoCobro(cobro); s != "Recibido" || e.eventos() != 0 {
		t.Fatalf("estado %s, eventos %d", s, e.eventos())
	}
}

// RN-09 RN-23 RF-20: con el tope ilegible o el rubro sin habilitar no se pide nada (falla cerrado).
func TestCierreZ_TopeIlegibleYRubro(t *testing.T) {
	for nombre, c := range map[string]struct {
		preparar func(*entornoCierre)
		motivo   dominio.MotivoARevisar
	}{
		"tope ilegible": {func(e *entornoCierre) {
			e.svc.ConFacturacionCobros(e.cola, func(context.Context, db.Ejecutor) (dinero.Centavos, error) {
				return 0, errors.New("no se pudo leer el tope")
			}, fiscaldominio.ExigeIdentificacion)
		}, dominio.MotivoTope},
		"rubro no habilitado": {func(e *entornoCierre) {
			f := db.Fecha(e.reloj.Ahora())
			e.sql(`INSERT INTO rubro (id, nombre, created_at, updated_at) VALUES (90, 'Otro', ?, ?)`, f, f)
			e.sql(`INSERT INTO cuit_rubro (cuit, rubro_id, created_at) VALUES (?, 90, ?)`, cuit1, f)
		}, dominio.MotivoRubroNoHabilitado},
	} {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			cobro := e.cvu(101, 400_000)
			c.preparar(e)
			if z := e.cerrar(); z.FacturasCobros != 0 || z.CobrosARevisar != 1 || e.eventos() != 0 {
				t.Fatalf("cierre = %d facturas, %d a revisar, %d eventos", z.FacturasCobros, z.CobrosARevisar, e.eventos())
			}
			e.exigirRetenido(cobro, c.motivo)
		})
	}
}

// RN-21 RF-20 RN-23: CIERRE_Z guarda qué cobros se pidieron y cuáles quedaron a revisar, y la lista sigue mostrando el
// ticket que frenó aunque el cierre lo haya cancelado.
func TestCierreZ_AuditaYConservaTickets(t *testing.T) {
	e := nuevoEntornoCierre(t)
	limpio := e.cvu(101, 110_000)
	frenado := e.cvu(102, 400_000)
	// El ticket aparece después de la plata: recién el cierre lo ve.
	e.ticket(800, 400_000, "Pausada")
	e.cerrar()
	var detalle string
	if err := e.base.Lector().QueryRowContext(e.ctx, `SELECT detalle_json FROM log_auditoria WHERE accion = ?`,
		contabilidad.AccionCierreZ).Scan(&detalle); err != nil {
		t.Fatal(err)
	}
	var d struct {
		AFacturar []int64 `json:"cobros_a_facturar"`
		ARevisar  []int64 `json:"cobros_a_revisar"`
	}
	if err := json.Unmarshal([]byte(detalle), &d); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(d.AFacturar, []int64{limpio}) || !slices.Equal(d.ARevisar, []int64{frenado}) {
		t.Fatalf("auditoría = %s; quiero pedidos [%d] y a revisar [%d]", detalle, limpio, frenado)
	}
	if n := e.n(`SELECT count(*) FROM venta WHERE id = 800 AND estado = 'Cancelada'`); n != 1 {
		t.Fatal("el cierre tenía que cancelar el ticket")
	}
	lista, _, err := e.svc.ListarCobrosRecibidos(e.ctx, 0, dominio.CobroRecibidoARevisar, 10)
	if err != nil || len(lista) != 1 {
		t.Fatalf("lista = %+v, %v", lista, err)
	}
	if c := lista[0]; c.MotivoARevisar != dominio.MotivoTicketEnEspera || len(c.Tickets) != 1 || c.Tickets[0].VentaID != 800 {
		t.Fatalf("cobro = %s con tickets %+v; quiero el ticket 800", c.MotivoARevisar, c.Tickets)
	}
}

// RN-02 ADR 0112: lo ya pedido y todavía sin emitir también cuenta para avisar del tope.
func TestVistaPreviaCierre_TopeSumaLoYaPedido_RN02(t *testing.T) {
	e := nuevoEntornoCierre(t)
	var pedido map[string]dinero.Centavos
	e.svc.ConProyeccionTope(func(_ context.Context, extra map[string]dinero.Centavos) ([]dominio.AvisoTope, error) {
		pedido = extra
		return nil, nil
	})
	e.cvu(101, 110_000)
	e.cerrar() // sin procesar el outbox: queda pedida
	e.abrirTurno()
	e.cvu(102, 220_000)
	v, err := e.svc.VistaPreviaCierre(e.ctx)
	if err != nil || v.YaPedidas.Cantidad != 1 || v.SeFacturan.Cantidad != 1 {
		t.Fatalf("vista previa = %+v, %v", v, err)
	}
	if pedido[cuit1] != 330_000 {
		t.Fatalf("sumado = %d; quiero 330000", pedido[cuit1])
	}
}

// RN-02 ADR 0114: de un cobro devuelto en parte con la factura ya pedida, el tope suma lo que va a salir en la factura.
func TestVistaPreviaCierre_TopeRestaLoDevuelto_RN02(t *testing.T) {
	e := nuevoEntornoCierre(t)
	var pedido map[string]dinero.Centavos
	e.svc.ConProyeccionTope(func(_ context.Context, extra map[string]dinero.Centavos) ([]dominio.AvisoTope, error) {
		pedido = extra
		return nil, nil
	})
	cobro := e.cvu(101, 110_000)
	e.cerrar() // sin procesar el outbox: queda pedida
	e.abrirTurno()
	e.sql(`UPDATE cobro_recibido SET monto_devuelto_centavos = 30000 WHERE id = ?`, cobro)
	e.cvu(102, 220_000)
	v, err := e.svc.VistaPreviaCierre(e.ctx)
	if err != nil || v.YaPedidas.Cantidad != 1 || v.SeFacturan.Cantidad != 1 {
		t.Fatalf("vista previa = %+v, %v", v, err)
	}
	if pedido[cuit1] != 300_000 {
		t.Fatalf("sumado = %d; quiero 300000 (80000 + 220000)", pedido[cuit1])
	}
}

// ADR 0109 RN-04: anulada entera la factura del cobro, ya no frena la venta anotada después por el mismo monto.
func TestAnotarDespues_CobroAnuladoConNCNoRetiene(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.svc.ConVentanaVinculo(ventanaRN03)
	cobro := e.cvu(101, 400_000)
	e.cerrar()
	e.procesar()
	e.sql(`DROP TRIGGER comprobante_fiscal_nc_asociado`)
	e.sql(`DROP TRIGGER comprobante_fiscal_transicion`)
	e.sql(`PRAGMA ignore_check_constraints = ON`)
	e.sql(`UPDATE comprobante_fiscal SET estado = 'AnuladaConNC' WHERE cobro_recibido_id = ?`, cobro)
	e.reloj.Avanzar(time.Hour)
	e.ventaAMano(900, "QR", e.manualID, 400_000)
	e.vincular(900)
	if l := e.aElegir(); len(l) != 0 {
		t.Fatalf("a elegir = %+v; quiero ninguna", l)
	}
	e.facturarVenta(900)
	if n := e.n(`SELECT count(*) FROM comprobante_fiscal WHERE pago_id = 900`); n != 1 {
		t.Fatalf("facturas de la venta = %d; quiero 1", n)
	}
}

// notaCreditoParcial autoriza la factura del cobro, emite por el servicio fiscal una NC parcial y le pone CAE.
func (e *entornoCierre) notaCreditoParcial(cobro, monto int64) {
	e.t.Helper()
	cae := func(id, numero int64) {
		f := e.reloj.Ahora().Format("2006-01-02")
		e.sql(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = ? WHERE id = ?`, numero, f, id)
		e.sql(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = ?, cae_vto = '2026-12-21' WHERE id = ?`,
			fmt.Sprintf("7012345678%04d", numero), id)
	}
	factura := int64(e.n(`SELECT id FROM comprobante_fiscal WHERE cobro_recibido_id = ? AND tipo_cbte = 11`, cobro))
	cae(factura, 1)
	nc, err := e.fiscal().NotaCreditoCobro(e.ctx, cobro, fiscal.PedidoNCCobro{PIN: pin, MontoCentavos: dinero.Centavos(monto)})
	if err != nil {
		e.t.Fatal(err)
	}
	cae(nc.NCID, 1)
	e.sql(`UPDATE comprobante_fiscal SET estado = 'ConNCParcial' WHERE id = ?`, factura)
}

// ADR 0109 y 0114 RN-04: con NC parcial la factura del cobro sigue vigente y la venta unida a él no factura ese pago; lo
// anulado se rehace a mano.
func TestVentaUnidaACobroConNCParcial(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.svc.ConVentanaVinculo(ventanaRN03)
	cobro := e.cvu(101, 400_000)
	e.cerrar()
	e.procesar()
	e.notaCreditoParcial(cobro, 100_000)
	e.reloj.Avanzar(2 * time.Minute)
	e.ventaAMano(900, "TRANSFERENCIA", e.cuentaMP, 400_000)
	e.vincular(900)
	if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE id = ? AND pago_id = 900`, cobro); n != 1 {
		t.Fatal("la venta tenía que quedar unida al cobro")
	}
	e.facturarVenta(900)
	if n := e.n(`SELECT count(*) FROM comprobante_fiscal WHERE pago_id = 900`); n != 0 {
		t.Fatalf("facturas del pago = %d; quiero 0", n)
	}
}

// intentoTransferencia deja un intento de transferencia sin terminar en la cuenta de Mercado Pago.
func (e *entornoCobros) intentoTransferencia(ventaID, monto int64, estado dominio.EstadoIntento) {
	e.t.Helper()
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		_, err := e.repo.InsertarIntento(e.ctx, tx, dominio.IntentoCobro{VentaID: ventaID, Numero: 1, Medio: "TRANSFERENCIA",
			CuentaCobroID: e.cuentaMP, Monto: dinero.Centavos(monto), ClaveIdempotencia: fmt.Sprintf("k-%d", ventaID),
			ReferenciaExterna: fmt.Sprintf("venta-%d-1", ventaID), Estado: estado,
			VenceEn: e.reloj.Ahora().Add(time.Hour), CreadoEn: e.reloj.Ahora()})
		return err
	}); err != nil {
		e.t.Fatal(err)
	}
}

// RN-23 RF-20: un intento de transferencia en Timeout todavía puede ser esa plata.
func TestCierreZ_IntentoEnTimeout(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.sinClavesAjenas()
	cobro := e.cvu(101, 400_000)
	e.ticket(800, 900_000, "Pausada")
	e.intentoTransferencia(800, 400_000, dominio.IntentoTimeout)
	if z := e.cerrar(); z.FacturasCobros != 0 || z.CobrosARevisar != 1 {
		t.Fatalf("cierre = %d facturas y %d a revisar; quiero 0 y 1", z.FacturasCobros, z.CobrosARevisar)
	}
	e.exigirRetenido(cobro, dominio.MotivoCobroAbierto)
}

// RN-23 ADR 0113: con la caja esperando esa transferencia el poller no aparta el cobro por un ticket en espera: lo
// confirma ese cobro.
func TestPoller_CajaEsperandoNoRetienePorTicket(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.sinClavesAjenas()
	f := db.Fecha(e.reloj.Ahora())
	e.sql(`INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, total_bruto_centavos,
		total_final_centavos, created_at) VALUES (800, 800, 1, 1, 1, ?, 'Pausada', 400000, 400000, ?)`, f, f)
	e.intentoTransferencia(801, 400_000, dominio.IntentoEsperandoPago)
	e.reloj.Avanzar(time.Minute)
	e.mpPagos.pagos = []dominio.PagoMP{ingresoCVU(101, 400_000, e.reloj.Ahora())}
	if c := e.consultar()["101"]; c.Estado != dominio.CobroRecibidoRecibido {
		t.Fatalf("estado = %q; quiero Recibido", c.Estado)
	}
	if n := e.n(`SELECT count(*) FROM cobro_ticket_espera`); n != 0 {
		t.Fatalf("retenidos por ticket = %d; quiero 0", n)
	}
}

// RN-23.3 RF-20: el cierre suelta el pago que esperaba elección y se quedó sin opciones.
func TestCierreZ_SueltaLosPagosSinOpciones(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.ventaAMano(900, "QR", e.manualID, 400_000)
	e.sql(`INSERT INTO transferencia_a_elegir (pago_id, created_at) VALUES (900, ?)`, db.Fecha(e.reloj.Ahora()))
	e.cerrar()
	if n := e.n(`SELECT count(*) FROM transferencia_a_elegir WHERE pago_id = 900 AND ninguna_en IS NOT NULL`); n != 1 {
		t.Fatal("el pago tenía que soltarse para facturarse")
	}
}

// RN-23 RN-12: un cobro ya unido a una venta integrada sigue Recibido; el cierre no lo pide ni lo manda a revisar.
func TestCierreZ_UnidoAUnCobroIntegradoNoSeToca(t *testing.T) {
	e := nuevoEntornoCierre(t)
	e.sinClavesAjenas()
	cobro := e.cvu(101, 400_000)
	e.pagoAnotado(900, "TRANSFERENCIA", e.cuentaMP, 400_000, 0, "mp:101", e.reloj.Ahora())
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		ok, err := e.repo.AnotarCobroRecibidoIntegrado(e.ctx, tx, 900)
		if err == nil && !ok {
			err = errors.New("no se unió")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	v, err := e.svc.VistaPreviaCierre(e.ctx)
	if err != nil || v.SeFacturan.Cantidad != 0 || v.ARevisar.Cantidad != 0 || v.SinFacturar.Cantidad != 0 {
		t.Fatalf("vista previa = %+v, %v", v, err)
	}
	if z := e.cerrar(); z.FacturasCobros != 0 || z.CobrosARevisar != 0 {
		t.Fatalf("cierre = %d facturas y %d a revisar; quiero 0 y 0", z.FacturasCobros, z.CobrosARevisar)
	}
	if s := e.estadoCobro(cobro); s != "Recibido" || e.eventos() != 0 {
		t.Fatalf("estado %s, eventos %d", s, e.eventos())
	}
}
