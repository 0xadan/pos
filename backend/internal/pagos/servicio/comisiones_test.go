// RN-26, RN-21: carga de comisiones de cobro (T-PC5-06). Mismo entorno que cobros_recibidos_test.go.
package servicio_test

import (
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

func (e *entornoCobros) filasComision() int {
	return e.n(`SELECT count(*) FROM comision_cobro`)
}

func (e *entornoCobros) auditoriasComision() int {
	return e.n(`SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' AND detalle_json LIKE '%comision_pb_nueva%'`)
}

func TestCargarComision_SinPINNoInserta(t *testing.T) {
	e := nuevoEntornoCobros(t)
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 99}, ""); err == nil {
		t.Fatal("sin PIN debía fallar")
	}
	if e.filasComision() != 0 || e.auditoriasComision() != 0 {
		t.Error("no debía insertar ni auditar")
	}
}

func TestCargarComision_PINMaloNoInserta(t *testing.T) {
	e := nuevoEntornoCobros(t)
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 99}, "0000"); err == nil {
		t.Fatal("PIN incorrecto debía fallar")
	}
	if e.filasComision() != 0 || e.auditoriasComision() != 0 {
		t.Error("no debía insertar ni auditar")
	}
}

func TestCargarComision_AltaAuditaUnaFila(t *testing.T) {
	e := nuevoEntornoCobros(t)
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 99}, pin); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Hour)
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 120}, pin); err != nil {
		t.Fatal(err)
	}
	if e.filasComision() != 2 || e.auditoriasComision() != 2 {
		t.Fatalf("filas=%d auditorías=%d; quiero 2 y 2", e.filasComision(), e.auditoriasComision())
	}
	if n := e.n(`SELECT count(*) FROM log_auditoria WHERE detalle_json LIKE '%"comision_pb_anterior":99%' AND detalle_json LIKE '%"comision_pb_nueva":120%'`); n != 1 {
		t.Errorf("la segunda auditoría no trae pb anterior y nuevo (%d)", n)
	}
	if n := e.n(`SELECT count(*) FROM log_auditoria WHERE detalle_json LIKE '%"comision_pb_anterior":null%'`); n != 1 {
		t.Errorf("la primera auditoría debía traer anterior null (%d)", n)
	}
}

func TestCargarComision_RetroactivaSoloPrimera(t *testing.T) {
	e := nuevoEntornoCobros(t)
	pasada := e.reloj.Ahora().AddDate(0, 0, -30)
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 99, VigenteDesde: &pasada}, pin); err != nil {
		t.Fatalf("la primera puede ser retroactiva: %v", err)
	}
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 80, VigenteDesde: &pasada}, pin); err == nil {
		t.Fatal("la segunda retroactiva debía fallar")
	}
	// Otra clave (Transferencia) tiene su propia primera fila.
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "TRANSFERENCIA", ComisionPB: 0, VigenteDesde: &pasada}, pin); err != nil {
		t.Fatalf("otra clave: %v", err)
	}
	// Tarjeta nil y 1 cuota son la misma clave.
	uno := 1
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "TARJETA", ComisionPB: 250, VigenteDesde: &pasada}, pin); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "TARJETA", Cuotas: &uno, ComisionPB: 260, VigenteDesde: &pasada}, pin); err == nil {
		t.Fatal("Tarjeta con 1 cuota es la misma clave que sin cuotas")
	}
	// Una futura vale y no cambia lo vigente hoy.
	futura := e.reloj.Ahora().AddDate(0, 0, 10)
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 70, VigenteDesde: &futura}, pin); err != nil {
		t.Fatal(err)
	}
	h, err := e.svc.ListarComisiones(e.ctx, e.cuentaMP)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range h.Vigentes {
		if v.Medio == "QR" && v.ComisionPB != 99 {
			t.Errorf("QR vigente = %d; quiero 99", v.ComisionPB)
		}
	}
	if n := len(h.Historial); n != 4 {
		t.Errorf("historial = %d; quiero 4", n)
	}
	if todas, err := e.svc.TodasLasComisiones(e.ctx); err != nil || len(todas) != 4 {
		t.Errorf("TodasLasComisiones = %d, %v", len(todas), err)
	}
}

// RN-26, ADR 0055: el cobro recibido guarda la comisión real al insertarse (si llega).
func TestCobroRecibido_GuardaComisionReal(t *testing.T) {
	e := nuevoEntornoCobros(t)
	if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
		t.Fatal(err)
	}
	ahora := e.reloj.Ahora()
	fee := dinero.Centavos(3_465)
	e.mpPagos.pagos = []dominio.PagoMP{
		{ID: 2001, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer", MedioPago: "cvu", Operacion: "account_fund",
			Monto: 350_000, Creado: ahora.Add(-90 * time.Second), CollectorID: 100001, E2EID: "E999000111222", ComisionCentavos: &fee},
		{ID: 2002, Estado: "approved", Detalle: "accredited", TipoPago: "account_money", Operacion: "money_transfer",
			Monto: 120_000, Creado: ahora.Add(-60 * time.Second), CollectorID: 100001},
	}
	if err := e.svc.ConsultarCobrosCuenta(e.ctx, e.cuentaMP); err != nil {
		t.Fatal(err)
	}
	if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE id_externo = 'mp:2001' AND comision_real_centavos = 3465`); n != 1 {
		t.Errorf("cobro con comisión real = %d; quiero 1", n)
	}
	if n := e.n(`SELECT count(*) FROM cobro_recibido WHERE id_externo = 'mp:2002' AND comision_real_centavos IS NULL`); n != 1 {
		t.Errorf("cobro sin dato = %d; quiero 1 con NULL", n)
	}
}

// pagoCaja siembra una venta con su orden QR o Point aprobada en la caja y devuelve el pago que trae Mercado Pago. El PAGO
// lleva el id de la orden (PAY…), que no es el número del pago.
func (e *entornoCobros) pagoCaja(n int64, medioIntento string, monto, fee dinero.Centavos) dominio.PagoMP {
	e.t.Helper()
	ahora := e.reloj.Ahora()
	e.sql(`INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
		VALUES (?, ?, 1, 1, 1, ?, 'EsperandoPago', ?)`, n, n, db.Fecha(ahora), db.Fecha(ahora))
	ref := fmt.Sprintf("venta-%d-1", n)
	var i dominio.IntentoCobro
	if err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) (err error) {
		i, err = e.repo.InsertarIntento(e.ctx, tx, dominio.IntentoCobro{VentaID: n, Numero: 1, Medio: medioIntento, CuentaCobroID: e.cuentaMP,
			Monto: monto, ClaveIdempotencia: "k-" + ref, ReferenciaExterna: ref, Estado: dominio.IntentoAprobado, VenceEn: ahora, CreadoEn: ahora})
		return err
	}); err != nil {
		e.t.Fatal(err)
	}
	medio := map[string]string{dominio.MedioIntentoQR: "QR", dominio.MedioIntentoPoint: "TARJETA"}[medioIntento]
	e.sql(`INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, intento_cobro_id, medio, monto_centavos, estado, id_externo, created_at)
		VALUES (?, 1, ?, ?, ?, ?, 'APROBADO', ?, ?)`, n, e.cuentaMP, i.ID, medio, int64(monto), fmt.Sprintf("mp:PAY%d", n), db.Fecha(ahora))
	return dominio.PagoMP{ID: 5000 + n, Estado: "approved", Detalle: "accredited", TipoPago: "account_money", Operacion: "regular_payment",
		Monto: monto, Creado: ahora.Add(-time.Minute), CollectorID: 100001, ExternalReference: ref, ComisionCentavos: &fee}
}

func (e *entornoCobros) comparaciones() []dominio.ComparacionComision {
	e.t.Helper()
	h, err := e.svc.ListarComisiones(e.ctx, e.cuentaMP)
	if err != nil {
		e.t.Fatal(err)
	}
	return h.Informadas
}

func (e *entornoCobros) porRevisar() int {
	e.t.Helper()
	l, err := e.svc.ComisionesParaRevisar(e.ctx)
	if err != nil {
		e.t.Fatal(err)
	}
	return len(l)
}

// CP-92, RN-26 (T-NUE-132): la comisión de los pagos de QR con venta se anota al leerlos, sin que aparezcan en Cobros
// recibidos, y «Usar desde hoy» apaga el aviso.
func TestComisionInformada_CP92(t *testing.T) {
	e := nuevoEntornoCobros(t)
	if _, _, err := e.svc.ConfigurarCobrosCuenta(e.ctx, e.cuentaMP, true, true, pin); err != nil {
		t.Fatal(err)
	}
	e.sinClavesAjenas()
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, dominio.DatosComision{Medio: "QR", ComisionPB: 80}, pin); err != nil {
		t.Fatal(err)
	}
	vieja := e.pagoCaja(1, dominio.MedioIntentoQR, 1_000_000, 50_000) // de antes de la comisión vigente
	e.reloj.Avanzar(time.Hour)

	sinDato := e.pagoCaja(2, dominio.MedioIntentoQR, 1_000_000, 0)
	sinDato.ComisionCentavos = nil
	devuelto := e.pagoCaja(3, dominio.MedioIntentoQR, 1_000_000, 90_000)
	devuelto.Devuelto = 1_000_000
	e.mpPagos.pagos = []dominio.PagoMP{vieja, sinDato, devuelto}
	for n := int64(11); n <= 19; n++ {
		e.mpPagos.pagos = append(e.mpPagos.pagos, e.pagoCaja(n, dominio.MedioIntentoQR, 1_000_000, 12_000))
	}
	if n := len(e.consultar()); n != 0 {
		t.Errorf("cobros recibidos = %d; los de la caja no van", n)
	}
	e.consultar() // leer dos veces el mismo pago lo cuenta una vez
	if c := e.comparaciones(); len(c) != 1 || c[0].Pagos != 9 || c[0].Avisar || c[0].PromedioPB != 120 {
		t.Fatalf("con 9 pagos = %+v; quiero 9 sin aviso", c)
	}
	if n := e.n(`SELECT count(*) FROM comision_informada`); n != 10 {
		t.Errorf("filas = %d; quiero 10 (los 9 y el viejo)", n)
	}
	if e.porRevisar() != 0 {
		t.Error("con 9 pagos no avisa")
	}

	e.mpPagos.pagos = append(e.mpPagos.pagos, e.pagoCaja(20, dominio.MedioIntentoQR, 1_000_000, 12_000))
	e.consultar()
	c := e.comparaciones()
	if len(c) != 1 || c[0].Pagos != 10 || !c[0].Avisar || c[0].Monto != 10_000_000 || c[0].Comision != 120_000 || *c[0].CargadaPB != 80 {
		t.Fatalf("con 10 pagos = %+v; quiero aviso", c)
	}
	if l, err := e.svc.ComisionesParaRevisar(e.ctx); err != nil || len(l) != 1 || l[0].CuentaNombre != "MP Principal" {
		t.Fatalf("para revisar = %+v, %v", l, err)
	}

	// «Usar desde hoy» es el alta de siempre: con PIN, una fila y su auditoría.
	d := dominio.DatosComision{Medio: c[0].Medio, Cuotas: c[0].Cuotas, ComisionPB: int64(c[0].PromedioPB)}
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, d, ""); err == nil {
		t.Error("sin PIN debía fallar")
	}
	if e.porRevisar() != 1 {
		t.Error("sin PIN el aviso sigue")
	}
	if _, err := e.svc.CargarComision(e.ctx, e.cuentaMP, d, pin); err != nil {
		t.Fatal(err)
	}
	if e.porRevisar() != 0 || len(e.comparaciones()) != 0 || e.filasComision() != 2 {
		t.Errorf("después de usarla: %d avisos, %+v, %d filas", e.porRevisar(), e.comparaciones(), e.filasComision())
	}
}

// devolverVenta devuelve $1 de la venta 1 por ese medio y cuenta.
func (e *entornoCobros) devolverVenta(medio string, cuenta any) {
	e.t.Helper()
	ahora := db.Fecha(e.reloj.Ahora())
	e.sql(`INSERT INTO devolucion (id, venta_id, tipo, usuario_id, motivo, total, monto_centavos, fecha_hora, created_at)
		VALUES (1, 1, 'VENTA', 1, 'x', 0, 100, ?, ?)`, ahora, ahora)
	e.sql(`INSERT INTO pago (devolucion_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, created_at)
		VALUES (1, 1, ?, ?, -100, 'APROBADO', ?)`, cuenta, medio, ahora)
}

// RN-26 (T-NUE-132): un pago que se devolvió después de anotado sale del promedio, cualquiera sea el camino.
func TestComisionInformada_DevueltaDespues(t *testing.T) {
	for _, c := range []struct {
		nombre   string
		devolver func(e *entornoCobros)
	}{
		{"devolución de la venta", func(e *entornoCobros) { e.devolverVenta("QR", e.cuentaMP) }},
		{"parte devuelta de un cobro mixto", func(e *entornoCobros) {
			e.sql(`INSERT INTO devolucion_tramo (venta_id, intento_id, turno_id, dispositivo_id, usuario_id, autorizado_por, cuenta_cobro_id,
				medio, monto_centavos, modo, estado, clave_idempotencia, created_at)
				SELECT venta_id, id, 1, 1, 1, 1, cuenta_cobro_id, 'QR', monto_centavos, 'API', 'DEVUELTA', 'k', ? FROM intento_cobro WHERE venta_id = 1`,
				db.Fecha(e.reloj.Ahora()))
		}},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoCobros(t)
			e.sinClavesAjenas()
			e.mpPagos.pagos = []dominio.PagoMP{e.pagoCaja(1, dominio.MedioIntentoQR, 1_000_000, 50_000), e.pagoCaja(2, dominio.MedioIntentoQR, 1_000_000, 12_000)}
			e.consultar()
			if l := e.comparaciones(); len(l) != 1 || l[0].Pagos != 2 {
				t.Fatalf("antes = %+v", l)
			}
			c.devolver(e)
			if l := e.comparaciones(); len(l) != 1 || l[0].Pagos != 1 || l[0].PromedioPB != 120 {
				t.Fatalf("después = %+v; quiero solo el otro pago", l)
			}
		})
	}
	// Una transferencia de la caja no tiene orden: la fila queda sin intento y se junta por el id del pago.
	transferencia := func(t *testing.T) *entornoCobros {
		e := nuevoEntornoCobros(t)
		e.sinClavesAjenas()
		ahora := e.reloj.Ahora()
		p := ingresoCVU(9, 1_000_000, ahora.Add(-time.Minute))
		fee := dinero.Centavos(7_000)
		p.ComisionCentavos = &fee
		e.mpPagos.pagos = []dominio.PagoMP{p}
		if _, err := e.svc.BuscarTransferencias(e.ctx, dominio.IntentoCobro{CuentaCobroID: e.cuentaMP, Monto: 1_000_000}, ahora.Add(-time.Hour), ahora); err != nil {
			t.Fatal(err)
		}
		if n := e.n(`SELECT count(*) FROM comision_informada WHERE id_externo = 'mp:9' AND intento_cobro_id IS NULL`); n != 1 {
			t.Fatalf("anotadas sin orden = %d; quiero 1", n)
		}
		e.sql(`INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
			VALUES (1, 1, 1, 1, 1, ?, 'EsperandoPago', ?)`, db.Fecha(ahora), db.Fecha(ahora))
		return e
	}
	t.Run("venta con transferencia", func(t *testing.T) {
		e := transferencia(t)
		ahora := db.Fecha(e.reloj.Ahora())
		e.sql(`INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, id_externo, created_at)
			VALUES (1, 1, ?, 'TRANSFERENCIA', 1000000, 'APROBADO', 'mp:9', ?)`, e.cuentaMP, ahora)
		if l := e.comparaciones(); len(l) != 1 || l[0].Pagos != 1 {
			t.Fatalf("antes = %+v", l)
		}
		e.devolverVenta("TRANSFERENCIA", e.cuentaMP)
		if l := e.comparaciones(); len(l) != 0 {
			t.Fatalf("después = %+v", l)
		}
	})
	t.Run("transferencia de un cobro mixto", func(t *testing.T) {
		e := transferencia(t)
		ahora := db.Fecha(e.reloj.Ahora())
		e.sql(`INSERT INTO intento_cobro (id, venta_id, numero, medio, cuenta_cobro_id, monto_centavos, idempotency_key, external_reference,
			estado, respuesta_json, vence_en, imprimir, created_at)
			VALUES (7, 1, 1, 'TRANSFERENCIA', ?, 1000000, 'k-tr', 'venta-1-1', 'Aprobado', json_object('id_externo', 'mp:9'), ?, 0, ?)`, e.cuentaMP, ahora, ahora)
		if l := e.comparaciones(); len(l) != 1 || l[0].Pagos != 1 {
			t.Fatalf("antes = %+v", l)
		}
		e.sql(`INSERT INTO devolucion_tramo (venta_id, intento_id, turno_id, dispositivo_id, usuario_id, autorizado_por, cuenta_cobro_id,
			medio, monto_centavos, modo, estado, clave_idempotencia, created_at)
			VALUES (1, 7, 1, 1, 1, 1, ?, 'TRANSFERENCIA', 1000000, 'MANUAL', 'A_MANO', 'k-dev', ?)`, e.cuentaMP, ahora)
		if l := e.comparaciones(); len(l) != 0 {
			t.Fatalf("después = %+v; una parte devuelta no cuenta", l)
		}
	})
	// La plata de Mercado Pago no volvió: el pago sigue contando.
	for _, c := range []struct {
		nombre, medio string
		cuenta        func(e *entornoCobros) any
	}{
		{"venta devuelta en efectivo", "EFECTIVO", func(*entornoCobros) any { return nil }},
		{"venta devuelta por otra cuenta", "QR", func(e *entornoCobros) any { return e.manualID }},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoCobros(t)
			e.sinClavesAjenas()
			e.mpPagos.pagos = []dominio.PagoMP{e.pagoCaja(1, dominio.MedioIntentoQR, 1_000_000, 12_000)}
			e.consultar()
			e.devolverVenta(c.medio, c.cuenta(e))
			if l := e.comparaciones(); len(l) != 1 || l[0].Pagos != 1 {
				t.Fatalf("después = %+v; quiero que siga contando", l)
			}
		})
	}
	t.Run("cobro sin venta", func(t *testing.T) {
		e := nuevoEntornoCobros(t)
		p := ingresoCVU(9, 1_000_000, e.reloj.Ahora().Add(-time.Minute))
		fee := dinero.Centavos(7_000)
		p.ComisionCentavos = &fee
		e.mpPagos.pagos = []dominio.PagoMP{p}
		e.consultar()
		if l := e.comparaciones(); len(l) != 1 || l[0].Medio != "TRANSFERENCIA" {
			t.Fatalf("antes = %+v", l)
		}
		e.mpPagos.pagos[0].Devuelto = 100
		e.consultar()
		if l := e.comparaciones(); len(l) != 0 {
			t.Fatalf("después = %+v", l)
		}
	})
}

// RN-26 (T-NUE-132): Point va por cuotas, y la búsqueda de transferencias de la caja también anota lo que ve.
func TestComisionInformada_PointYBusquedaDeCaja(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.sinClavesAjenas()
	ahora := e.reloj.Ahora()
	point := e.pagoCaja(1, dominio.MedioIntentoPoint, 1_000_000, 90_000)
	point.Cuotas = 3
	cvu := ingresoCVU(9, 350_000, ahora.Add(-time.Minute))
	fee := dinero.Centavos(0)
	cvu.ComisionCentavos = &fee
	e.mpPagos.pagos = []dominio.PagoMP{point, cvu}
	for range 2 {
		pagos, err := e.svc.BuscarTransferencias(e.ctx, dominio.IntentoCobro{CuentaCobroID: e.cuentaMP, Monto: 350_000}, ahora.Add(-time.Hour), ahora)
		if err != nil || len(pagos) != 1 || pagos[0].ID != 9 {
			t.Fatalf("BuscarTransferencias = %+v, %v; no tiene que cambiar", pagos, err)
		}
	}
	l := e.comparaciones()
	if len(l) != 2 || l[0].Medio != "TRANSFERENCIA" || l[0].PromedioPB != 0 || l[1].Medio != "TARJETA" || *l[1].Cuotas != 3 || l[1].PromedioPB != 900 || l[1].Pagos != 1 {
		t.Fatalf("comparaciones = %+v", l)
	}
}

// RN-26 (T-NUE-132): los tres números son de configuración; una cuenta dada de baja no avisa.
func TestComisionInformada_ConfigYBaja(t *testing.T) {
	e := nuevoEntornoCobros(t)
	e.sinClavesAjenas()
	e.mpPagos.pagos = []dominio.PagoMP{e.pagoCaja(1, dominio.MedioIntentoQR, 1_000_000, 12_000)}
	e.consultar()
	if e.porRevisar() != 0 {
		t.Fatal("con un pago no avisa")
	}
	e.svc.ConComisionInformada(dominio.ConfigComisionInformada{Dias: 30, Pagos: 1, DiferenciaPB: 10})
	if e.porRevisar() != 1 {
		t.Fatal("con el mínimo en 1 avisa")
	}
	if _, err := e.svc.BajaCuenta(e.ctx, e.cuentaMP, pin); err != nil {
		t.Fatal(err)
	}
	if l := e.comparaciones(); e.porRevisar() != 0 || len(l) != 1 || l[0].Avisar {
		t.Errorf("de baja no avisa: %+v", l)
	}
}
