// RF-95, RN-28 @AND-2 (T-AND2-04): lo que encontró la revisión de las ventas sin sistema. Servidor entero, adaptadores falsos.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	contabilidadsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

func con(m map[string]any, clave string, valor any) map[string]any {
	m[clave] = valor
	return m
}

func (c *telefono) pasarTodo(cuerpo map[string]any) (ventas []ventaPasada, anuladas []string) {
	c.t.Helper()
	s, b := c.pedir("POST", rutaPasar, cuerpo)
	var r struct {
		Ventas   []ventaPasada `json:"ventas"`
		Anuladas []string      `json:"anuladas_registradas"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
		c.t.Fatalf("pasar = %d %s", s, b)
	}
	return r.Ventas, r.Anuladas
}

type revisadaCompleta struct {
	Estado            string `json:"estado"`
	CobroSeguroID     *int64 `json:"cobro_seguro_id"`
	FaltaReceptor     bool   `json:"falta_receptor"`
	ReceptorMotivo    string `json:"receptor_motivo"`
	RubroNoHabilitado bool   `json:"rubro_no_habilitado"`
	Cobros            []struct {
		ID int64 `json:"id"`
	} `json:"cobros"`
}

func (c *telefono) mirar(ventas ...map[string]any) []revisadaCompleta {
	c.t.Helper()
	s, b := c.pedir("POST", rutaRevisar, lote(ventas...))
	var r struct {
		Ventas []revisadaCompleta `json:"ventas"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || len(r.Ventas) != len(ventas) {
		c.t.Fatalf("revisar = %d %s", s, b)
	}
	return r.Ventas
}

func (v venderPC) unidaA(venta int64, idExterno string) bool {
	v.t.Helper()
	return consultar(v.t, v.dir, "SELECT count(*) FROM pago WHERE venta_id = ? AND id_externo = ?", venta, idExterno) == 1
}

func (v venderPC) leer(f func(q db.Ejecutor) error) {
	v.t.Helper()
	b, err := db.AbrirExistenteSinMigrar(v.t.Context(), v.dir+"/"+archivoBase)
	if err != nil {
		v.t.Fatal(err)
	}
	defer func() { _ = b.Cerrar() }()
	if err := b.EnLectura(v.t.Context(), f); err != nil {
		v.t.Fatal(err)
	}
}

// frenaElCierre: los cobros de esa cuenta, monto y hora esperan por una venta sin sistema (RN-23.7).
func (v venderPC) frenaElCierre(cuenta, monto int64, fecha time.Time) (hay bool) {
	v.t.Helper()
	v.leer(func(q db.Ejecutor) (err error) {
		hay, err = (&pagossqlite.Repositorio{}).VentaSinSistemaPara(v.t.Context(), q, cuenta, dinero.Centavos(monto), fecha)
		return err
	})
	return hay
}

// RN-28.5: «Ninguno de estos» no se une después al cobro descartado, aunque quede como único posible. Sigue esperando al Dueño.
func TestSinSistema_NingunoDeEstos(t *testing.T) {
	v := nuevoVenderPC(t, true)
	cuenta := v.conCuentaMP("transferencia")
	hora := haceHoras(3)
	uno := v.cobroRecibido(cuenta, "mp-1", montoSinSistema, hora.Add(time.Minute), "TRANSFERENCIA_CVU", "Recibido")
	v.cobroRecibido(cuenta, "mp-2", montoSinSistema, hora.Add(2*time.Minute), "TRANSFERENCIA_CVU", "Recibido")
	r := v.duenoTel.pasar(lote(
		v.ventaCel("k-a", hora, montoSinSistema, con(digital("TRANSFERENCIA", cuenta), "ningun_cobro", true)),
		v.ventaCel("k-b", hora, montoSinSistema, con(digital("TRANSFERENCIA", cuenta), "cobro_recibido_id", uno))))
	quiereEstados(t, r, "pasada", "pasada")
	if r[0].Unida || !r[0].Esperando || !r[1].Unida || !v.unidaA(r[1].VentaID, "mp-1") {
		t.Fatalf("respuesta = %+v; quiero la primera esperando y la segunda unida a mp-1", r)
	}
	// Otro lote de la cuenta vuelve a buscar vínculos.
	quiereEstados(t, v.duenoTel.pasar(lote(v.ventaCel("k-c", haceHoras(1), 77_700, digital("TRANSFERENCIA", cuenta)))), "pasada")
	if v.unidaA(r[0].VentaID, "mp-2") {
		t.Error("se unió sola al cobro que descartó quien la pasó")
	}
	if n := consultar(t, v.dir, "SELECT count(*) FROM transferencia_a_elegir t JOIN pago p ON p.id = t.pago_id WHERE p.venta_id = ? AND t.ninguna_en IS NULL", r[0].VentaID); n != 1 {
		t.Error("dejó de esperar al Dueño")
	}
	// Las dos decisiones quedan auditadas, y la del cobro dice que otro pago también lo esperaba.
	for q, quiero := range map[string]int{
		"SELECT count(*) FROM log_auditoria WHERE accion = 'TRANSFERENCIA_ELEGIDA' AND autorizado_por IS NOT NULL":                                      2,
		"SELECT count(*) FROM log_auditoria WHERE accion = 'TRANSFERENCIA_ELEGIDA' AND json_type(detalle_json, '$.cobro_recibido_id') = 'null'":         1,
		"SELECT count(*) FROM log_auditoria WHERE accion = 'TRANSFERENCIA_ELEGIDA' AND json_array_length(detalle_json, '$.pagos_que_lo_esperaban') = 1": 1,
	} {
		if n := consultar(t, v.dir, q); n != quiero {
			t.Errorf("%s = %d; quiero %d", q, n, quiero)
		}
	}
}

// RN-28.5: con varios posibles y sin elegir, no se une sola cuando deja de haber más de uno. Y dos ventas no usan el mismo cobro.
func TestSinSistema_VariosSinElegir(t *testing.T) {
	v := nuevoVenderPC(t, true)
	cuenta := v.conCuentaMP("qr") // sus cobros llegan como «otro ingreso», ya a revisar: es el caso en que se uniría
	hora := haceHoras(3)
	uno := v.cobroRecibido(cuenta, "mp-1", montoSinSistema, hora.Add(time.Minute), "OTRO_INGRESO", "ARevisar")
	v.cobroRecibido(cuenta, "mp-2", montoSinSistema, hora.Add(2*time.Minute), "OTRO_INGRESO", "ARevisar")
	r := v.duenoTel.pasar(lote(v.ventaCel("k-a", hora, montoSinSistema, digital("QR", cuenta))))
	ejecutar(t, v.dir, "UPDATE cobro_recibido SET estado = 'NoEsVenta' WHERE id = ?", uno)
	quiereEstados(t, v.duenoTel.pasar(lote(v.ventaCel("k-c", haceHoras(1), 77_700, digital("QR", cuenta)))), "pasada")
	if v.unidaA(r[0].VentaID, "mp-2") {
		t.Error("se unió sola una venta que tenía dos cobros posibles y nadie eligió")
	}

	const otro = int64(888_800)
	c := v.cobroRecibido(cuenta, "mp-3", otro, hora.Add(time.Minute), "OTRO_INGRESO", "ARevisar")
	dos := v.duenoTel.pasar(lote(
		v.ventaCel("k-d", hora, otro, con(digital("QR", cuenta), "cobro_recibido_id", c)),
		v.ventaCel("k-e", hora, otro, con(digital("QR", cuenta), "cobro_recibido_id", c))))
	quiereEstados(t, dos, "pasada", "pasada")
	if !dos[0].Unida || dos[1].Unida || !dos[1].Esperando {
		t.Errorf("el mismo cobro elegido dos veces = %+v; quiero solo la primera unida", dos)
	}
	if n := consultar(t, v.dir, `SELECT count(*) FROM log_auditoria WHERE accion = 'TRANSFERENCIA_ELEGIDA' AND json_extract(detalle_json, '$.no_disponible') = 1
			AND json_extract(detalle_json, '$.cobro_recibido_id') = ?`, c); n != 1 {
		t.Errorf("elecciones no disponibles auditadas = %d; quiero 1", n)
	}
	// Después llega otro cobro igual, y es el único posible: la que no pudo usar el suyo tampoco se une sola.
	v.cobroRecibido(cuenta, "mp-4", otro, hora.Add(2*time.Minute), "OTRO_INGRESO", "ARevisar")
	quiereEstados(t, v.duenoTel.pasar(lote(v.ventaCel("k-f", haceHoras(1), 66_600, digital("QR", cuenta)))), "pasada")
	if v.unidaA(dos[1].VentaID, "mp-4") {
		t.Error("se unió sola una venta cuyo cobro elegido ya no estaba")
	}
}

// RN-28.5: un cobro que puede ser de otro no se une solo, ni se promete al revisar.
func TestSinSistema_CobroDisputado(t *testing.T) {
	v := nuevoVenderPC(t, true)
	cuenta := v.conCuentaMP("transferencia")
	cliente := v.deudor("Vecino")
	hora := haceHoras(2)
	quiereEstados(t, v.duenoTel.pasar(lote(v.ventaCel("k-base", hora, 1_000, nil))), "pasada")
	ahora := db.Fecha(time.Now())
	otraVenta := func(estado string, monto int64) int64 {
		return ejecutar(t, v.dir, `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, total_bruto_centavos,
				ajustes_centavos, total_final_centavos, estado, created_at)
			SELECT (SELECT max(numero_ticket) + 1 FROM venta), turno_id, usuario_id, dispositivo_id, ?2, ?3, 0, ?3, ?1, ?2 FROM venta WHERE clave_contingencia = 'k-base'`,
			estado, db.Fecha(hora), monto)
	}
	casos := []struct {
		nombre string
		otro   func(monto int64)
		une    bool
	}{
		{"nadie más", func(int64) {}, true},
		{"el celular ya la había avisado", func(m int64) {
			if s, b := v.duenoTel.pedir("PUT", rutaPendientes, map[string]any{"celular": "cel-dueno", "ventas": []map[string]any{
				{"clave": "k-1", "hora": db.Fecha(hora), "total_centavos": m, "cuenta_cobro_id": cuenta}}}); s != http.StatusOK {
				t.Fatalf("avisar = %d %s", s, b)
			}
		}, true},
		{"un ticket en espera", func(m int64) { otraVenta("Pausada", m) }, false},
		{"un pago anotado a mano en la caja", func(m int64) {
			id := otraVenta("Confirmada", m)
			ejecutar(t, v.dir, `INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, aprobado_manual, estado, created_at)
				SELECT id, turno_id, ?, 'TRANSFERENCIA', ?, 1, 'APROBADO', ? FROM venta WHERE id = ?`, cuenta, m, db.Fecha(hora.Add(5*time.Minute)), id)
		}, false},
		{"una deuda que espera su transferencia", func(m int64) {
			ejecutar(t, v.dir, `INSERT INTO espera_transferencia_cc (cliente_id, cuenta_cobro_id, monto_centavos, estado, clave_solicitud, desde, vence_en,
					usuario_id, created_at)
				SELECT ?, ?, ?, 'EsperandoPago', 'e-1', ?, ?, usuario_id, ? FROM venta WHERE clave_contingencia = 'k-base'`,
				cliente, cuenta, m, db.Fecha(hora), db.Fecha(hora.Add(time.Hour)), db.Fecha(hora))
		}, false},
		{"una deuda con un QR abierto", func(m int64) {
			ejecutar(t, v.dir, `INSERT INTO intento_cobro_cc (id, cliente_id, cuenta_cobro_id, medio, monto_centavos, clave_solicitud, idempotency_key,
					external_reference, estado, vence_en, tope_centavos, a_favor, imprimir, usuario_id, dispositivo_id, created_at)
				SELECT 1, ?, ?, 'QR', ?, 'i-1', 'i-1', 'cuenta-1', 'Timeout', ?, 0, 0, 0, usuario_id, dispositivo_id, ? FROM venta WHERE clave_contingencia = 'k-base'`,
				cliente, cuenta, m, ahora, db.Fecha(hora))
		}, false},
		{"una venta igual en otro celular", func(m int64) {
			if s, b := v.anaTel.pedir("PUT", rutaPendientes, map[string]any{"celular": "cel-ana", "ventas": []map[string]any{
				{"clave": "otra", "hora": db.Fecha(hora), "total_centavos": m, "cuenta_cobro_id": cuenta}}}); s != http.StatusOK {
				t.Fatalf("avisar = %d %s", s, b)
			}
		}, false},
	}
	for i, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			monto := int64(500_000 + 11_100*i)
			mp := fmt.Sprintf("mp-d%d", i)
			id := v.cobroRecibido(cuenta, mp, monto, hora.Add(time.Minute), "TRANSFERENCIA_CVU", "Recibido")
			c.otro(monto)
			venta := v.ventaCel(fmt.Sprintf("k-%d", i), hora, monto, digital("TRANSFERENCIA", cuenta))
			rev := v.duenoTel.mirar(venta)[0]
			if len(rev.Cobros) != 1 || rev.Cobros[0].ID != id || (rev.CobroSeguroID != nil) != c.une || (c.une && *rev.CobroSeguroID != id) {
				t.Errorf("revisar = %+v; quiero el cobro %d y seguro = %t", rev, id, c.une)
			}
			r := v.duenoTel.pasar(lote(venta))
			if r[0].Unida != c.une || r[0].Esperando == c.une {
				t.Errorf("pasar = %+v; quiero unida = %t", r[0], c.une)
			}
		})
	}
}

// RN-28.5: un único cobro, de cinco minutos antes, se ofrece pero ni se promete ni se une solo.
func TestSinSistema_CobroDeAntesSeOfrece(t *testing.T) {
	v := nuevoVenderPC(t, true)
	cuenta := v.conCuentaMP("transferencia")
	hora := haceHoras(2)
	v.cobroRecibido(cuenta, "mp-1", montoSinSistema, hora.Add(-5*time.Minute), "TRANSFERENCIA_CVU", "Recibido")
	venta := v.ventaCel("k-1", hora, montoSinSistema, digital("TRANSFERENCIA", cuenta))
	if rev := v.duenoTel.mirar(venta)[0]; len(rev.Cobros) != 1 || rev.CobroSeguroID != nil {
		t.Errorf("revisar = %+v; quiero un cobro para elegir y ninguno seguro", rev)
	}
	if r := v.duenoTel.pasar(lote(venta)); r[0].Unida || !r[0].Esperando {
		t.Errorf("pasar = %+v; quiero esperando", r[0])
	}
}

// RN-28.7, RN-23.7: qué frena el Cierre Z. La cuenta pudo anotarse mal; una venta ya resuelta no frena más por acá.
func TestSinSistema_QueFrenaElCierre(t *testing.T) {
	v := nuevoVenderPC(t, true)
	mp := v.conCuentaMP("transferencia")
	banco := v.cuentaManual("Banco", "transferencia")
	payway := v.cuentaManual("Payway", "tarjeta")
	hora := haceHoras(2)
	r := v.duenoTel.pasar(lote(v.ventaCel("k-1", hora, montoSinSistema, digital("TRANSFERENCIA", banco))))
	for _, c := range []struct {
		nombre        string
		cuenta, monto int64
		cuando        time.Duration
		frena         bool
	}{
		{"mismo monto en otra cuenta", mp, montoSinSistema, time.Minute, true},
		{"mismo monto en otra cuenta, a los 7 días", mp, montoSinSistema, 7 * 24 * time.Hour, true},
		{"mismo monto en otra cuenta, pasados los 7 días", mp, montoSinSistema, 7*24*time.Hour + time.Second, false},
		{"otro monto en otra cuenta", mp, montoSinSistema + 1, time.Minute, false},
		{"otro monto en su cuenta", banco, montoSinSistema + 1, time.Minute, true},
		{"otro monto en su cuenta, a más de 12 horas", banco, montoSinSistema + 1, 12*time.Hour + time.Second, false},
	} {
		if got := v.frenaElCierre(c.cuenta, c.monto, hora.Add(c.cuando)); got != c.frena {
			t.Errorf("%s = %t; quiero %t", c.nombre, got, c.frena)
		}
	}
	pago := consultar(t, v.dir, "SELECT id FROM pago WHERE venta_id = ?", r[0].VentaID)
	if s, b := v.post(fmt.Sprintf("/api/transferencias-a-elegir/%d", pago), map[string]any{"ninguna": true, "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("«Ninguna de estas» = %d %s", s, b)
	}
	if v.frenaElCierre(mp, montoSinSistema, hora) {
		t.Error("una venta que el Dueño ya resolvió sigue frenando")
	}

	// Lo que avisó un celular vale mientras sea reciente respecto del cobro.
	aviso := func(ventas ...map[string]any) {
		if s, b := v.anaTel.pedir("PUT", rutaPendientes, map[string]any{"celular": "cel-ana", "ventas": ventas}); s != http.StatusOK {
			t.Fatalf("avisar = %d %s", s, b)
		}
	}
	aviso(map[string]any{"clave": "p-1", "hora": db.Fecha(hora), "total_centavos": 5_500, "cuenta_cobro_id": mp})
	if !v.frenaElCierre(mp, 1, hora) {
		t.Error("una venta que sigue en el celular no frena")
	}
	ejecutar(t, v.dir, "UPDATE ventas_en_celular SET avisado_en = ?", db.Fecha(hora.Add(-13*time.Hour)))
	if v.frenaElCierre(mp, 1, hora) {
		t.Error("un aviso de más de 12 horas antes del cobro sigue frenando")
	}

	// La tarjeta que se anotó en la terminal equivocada ya tiene su factura: el cobro del Point no sale solo, por pago_anotado.
	ejecutar(t, v.dir, "UPDATE cuit_monotributo SET punto_venta = 4")
	const tarjeta = int64(433_300)
	quiereEstados(t, v.duenoTel.pasar(lote(v.ventaCel("k-t", hora, tarjeta, digital("TARJETA", payway)))), "pasada")
	esperarQue(t, "sale la factura de la tarjeta", func() bool {
		return consultar(t, v.dir, "SELECT count(*) FROM comprobante_fiscal WHERE monto_centavos = ?", tarjeta) == 1
	})
	cobro := v.cobroRecibido(mp, "mp-point", tarjeta, hora.Add(time.Minute), "TRANSFERENCIA_CVU", "Recibido")
	s, b := v.pedir("GET", "/api/cobros-recibidos/cierre-z", nil, nil)
	var previa struct {
		SeFacturan struct {
			IDs []int64 `json:"ids"`
		} `json:"se_facturan"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &previa) != nil {
		t.Fatalf("previa = %d %s", s, b)
	}
	for _, id := range previa.SeFacturan.IDs {
		if id == cobro {
			t.Error("el Cierre Z facturaría dos veces la misma tarjeta")
		}
	}
	if !strings.Contains(string(b), string(pagosdominio.MotivoPagoAnotado)) {
		t.Errorf("previa = %s; quiero el motivo pago_anotado", b)
	}
}

// RN-28.5: una venta de hace 9 días todavía encuentra el cobro ya facturado de esos días, en otra cuenta.
func TestSinSistema_PasadaVariosDiasDespues(t *testing.T) {
	v := nuevoVenderPC(t, true)
	mp := v.conCuentaMP("transferencia")
	banco := v.cuentaManual("Banco", "transferencia")
	hora := haceHoras(9 * 24)
	cobro := v.cobroRecibido(mp, "mp-1", montoSinSistema, hora.Add(time.Minute), "TRANSFERENCIA_CVU", "AFacturar")
	ejecutar(t, v.dir, `INSERT INTO comprobante_fiscal (cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
		SELECT ?, cuit, 4, 11, 99, '0', 5, ?, 'PendienteCAE', 0, ?, ? FROM cuenta_cobro WHERE id = ?`,
		cobro, montoSinSistema, db.Fecha(hora), db.Fecha(hora), mp)
	quiereEstados(t, v.duenoTel.pasar(lote(v.ventaCel("k-1", hora, montoSinSistema, digital("TRANSFERENCIA", banco)))), "pasada")
	s, b := v.pedir("GET", "/api/transferencias-a-elegir", nil, nil)
	var r struct {
		Transferencias []struct {
			Candidatos []struct {
				ID int64 `json:"id"`
			} `json:"candidatos"`
		} `json:"transferencias"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || len(r.Transferencias) != 1 || len(r.Transferencias[0].Candidatos) != 1 || r.Transferencias[0].Candidatos[0].ID != cobro {
		t.Errorf("a elegir = %d %s; quiero el cobro %d, que ya tiene factura", s, b, cobro)
	}
}

// RF-95, RN-28.8: las marcadas por error se auditan una sola vez y la caja dice cuáles se pueden borrar del celular.
func TestSinSistema_MarcadasPorError(t *testing.T) {
	v := nuevoVenderPC(t, false)
	marcada := func(clave string, cent int64) map[string]any {
		return map[string]any{"clave": clave, "hora": db.Fecha(haceHoras(1)), "total_centavos": cent}
	}
	auditadas := func() string {
		return texto(t, v.dir, `SELECT count(*) || ' ' || COALESCE(SUM(json_extract(detalle_json, '$.marcadas_por_error.cantidad')), 0) || ' '
			|| COALESCE(SUM(json_extract(detalle_json, '$.marcadas_por_error.total_centavos')), 0)
			FROM log_auditoria WHERE accion = 'VENTAS_CONTINGENCIA_PASADAS'`)
	}
	yaEsta := lote(v.ventaCel("k-1", haceHoras(1), 190_000, nil))
	quiereEstados(t, v.duenoTel.pasar(yaEsta), "pasada")

	// Todo ya estaba: igual quedan auditadas.
	yaEsta["anuladas"] = []map[string]any{marcada("e-1", 50_000), marcada("e-2", 30_000)}
	ventas, reg := v.duenoTel.pasarTodo(yaEsta)
	if quiereEstados(t, ventas, "ya_pasada"); len(reg) != 2 || auditadas() != "2 2 80000" {
		t.Fatalf("registradas = %v, auditoría = %s; quiero las 2 por 80.000", reg, auditadas())
	}
	// Un reintento contesta lo mismo y no audita de nuevo.
	if _, reg = v.duenoTel.pasarTodo(yaEsta); len(reg) != 2 || auditadas() != "2 2 80000" {
		t.Errorf("reintento: registradas = %v, auditoría = %s", reg, auditadas())
	}
	// Solo marcadas por error, una nueva. Un Cajero necesita el PIN del Dueño.
	solo := map[string]any{"ventas": []any{}, "anuladas": []map[string]any{marcada("e-2", 30_000), marcada("e-3", 7_000)}}
	if s, b := v.anaTel.pedir("POST", rutaPasar, solo); s == http.StatusOK {
		t.Errorf("un Cajero sin PIN = %d %s", s, b)
	}
	if pide, rev := v.anaTel.revisar(solo); !pide || len(rev) != 0 {
		t.Errorf("revisar = %t %v; quiero que pida el PIN", pide, rev)
	}
	solo["pin"] = pinBueno
	if _, reg = v.anaTel.pasarTodo(solo); len(reg) != 2 || auditadas() != "3 3 87000" {
		t.Errorf("solo marcadas: registradas = %v, auditoría = %s; quiero una más por 7.000", reg, auditadas())
	}
	if n := consultar(t, v.dir, "SELECT count(*) FROM venta"); n != 1 {
		t.Errorf("ventas = %d; las marcadas por error no entran", n)
	}
}

// RN-09: desde el tope, un pago digital sin el cliente identificado no se podría facturar nunca. No entra hasta cargarlo.
func TestSinSistema_FaltaIdentificarAlCliente(t *testing.T) {
	env, dir := envCelulares(t)
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{"mp_integracion_enabled": true, "arca_tope_consumidor_final_centavos": 1_000_000})
	v := venderPC{catalogoPC: conCelulares(t, arrancarCelulares(t, env, dir))}
	v.yerba = v.producto("Yerba venta", "NORMAL", precioVenta, 200_000)
	v.abrirTurno()
	payway := v.cuentaManual("Payway", "tarjeta")
	ejecutar(t, v.dir, "UPDATE cuit_monotributo SET punto_venta = 4")
	hora := haceHoras(1)
	grande := func(receptor any) map[string]any {
		return v.ventaCel("k-1", hora, 1_000_000, con(digital("TARJETA", payway), "receptor", receptor))
	}
	chica := v.ventaCel("k-2", hora, 999_999, digital("TARJETA", payway))
	efectivo := v.ventaCel("k-3", hora, 5_000_000, nil)
	rev := v.duenoTel.mirar(grande(nil), chica, efectivo)
	if !rev[0].FaltaReceptor || rev[0].Estado != "lista" || rev[1].FaltaReceptor || rev[2].FaltaReceptor {
		t.Errorf("revisar = %+v; quiero que falte solo en la que llega al tope con tarjeta", rev)
	}
	mal := map[string]any{"doc_tipo": 80, "doc_nro": "20123456780", "condicion_iva": 1}
	if r := v.duenoTel.mirar(grande(mal))[0]; !r.FaltaReceptor || r.ReceptorMotivo == "" {
		t.Errorf("con un CUIT mal = %+v; quiero el motivo", r)
	}
	quiereEstados(t, v.duenoTel.pasar(lote(grande(nil), chica, efectivo)), "rechazada", "pasada", "pasada")
	quiereEstados(t, v.duenoTel.pasar(lote(grande(mal))), "rechazada")
	quiereEstados(t, v.duenoTel.pasar(lote(grande(map[string]any{"doc_tipo": 96, "doc_nro": "30111222", "condicion_iva": 5}))), "pasada")
	esperarQue(t, "sale la factura a su nombre", func() bool {
		return consultar(t, v.dir, "SELECT count(*) FROM comprobante_fiscal WHERE monto_centavos = 1000000 AND doc_tipo = 96 AND doc_nro = '30111222'") == 1
	})
}

// RF-54, RN-16: si el CUIT de la cuenta no factura el rubro, avisa, entra igual y queda auditado.
func TestSinSistema_RubroNoHabilitado(t *testing.T) {
	v := nuevoVenderPC(t, false)
	payway := v.cuentaManual("Payway", "tarjeta")
	ejecutar(t, v.dir, `INSERT INTO cuit_rubro (cuit, rubro_id, created_at) SELECT c.cuit, r.id, c.created_at FROM cuenta_cobro c, rubro r WHERE c.id = ?
		AND r.id <> (SELECT k.rubro_id FROM producto p JOIN categoria k ON k.id = p.categoria_id WHERE p.id = ?) LIMIT 1`, payway, v.yerba)
	hora := haceHoras(1)
	venta, efectivo := v.ventaCel("k-1", hora, 190_000, digital("TARJETA", payway)), v.ventaCel("k-2", hora, 190_000, nil)
	if rev := v.duenoTel.mirar(venta, efectivo); !rev[0].RubroNoHabilitado || rev[1].RubroNoHabilitado {
		t.Errorf("revisar = %+v; quiero el aviso solo en la tarjeta", rev)
	}
	r := v.duenoTel.pasar(lote(venta, efectivo))
	quiereEstados(t, r, "pasada", "pasada")
	if n := consultar(t, v.dir, "SELECT count(*) FROM log_auditoria WHERE accion = 'RUBRO_CONFIRMADO' AND entidad_id = ?", r[0].VentaID); n != 1 ||
		consultar(t, v.dir, "SELECT count(*) FROM log_auditoria WHERE accion = 'RUBRO_CONFIRMADO'") != 1 {
		t.Error("no quedó auditado una vez, en la venta con tarjeta")
	}
}

// RN-21: un descuento de una oferta que no existe sería un descuento a mano.
func TestSinSistema_OfertaQueNoExiste(t *testing.T) {
	v := nuevoVenderPC(t, false)
	venta := v.ventaCel("k-1", haceHoras(1), 190_000, nil)
	venta["renglones"] = append(venta["renglones"].([]map[string]any), map[string]any{"tipo": "AJUSTE", "oferta_id": 999, "ajusta_a": 0,
		"descripcion": "Oferta", "cantidad_milesimas": 1000, "unidades_por_pack": 1, "precio_unitario_centavos": -10_000, "importe_centavos": -10_000})
	venta["total_centavos"] = 180_000
	quiereEstados(t, v.duenoTel.pasar(lote(venta)), "rechazada")
	if n := consultar(t, v.dir, "SELECT count(*) FROM venta"); n != 0 {
		t.Errorf("ventas = %d; la rechazada no deja nada", n)
	}
}

// RN-28.1: releer un Z después de cerrar otro turno da el mismo «efectivo ya contado».
func TestSinSistema_ReleerUnZNoCambia(t *testing.T) {
	v := nuevoVenderPC(t, false)
	resumen := func(turno int64) (r contabilidaddominio.VentasSinSistema) {
		v.leer(func(q db.Ejecutor) error {
			x, err := (&contabilidadsqlite.Repositorio{}).ResumenTurno(t.Context(), q, turno, time.Now().Add(time.Hour))
			r = x.SinSistema
			return err
		})
		return r
	}
	turno := int64(consultar(t, v.dir, "SELECT id FROM caja_turno WHERE estado = 'ABIERTO'"))
	quiereEstados(t, v.duenoTel.pasar(lote(v.ventaCel("k-1", time.Now().UTC(), 190_000, nil))), "pasada")
	antes := resumen(turno)
	v.cerrarZ()
	v.abrirTurno()
	v.cerrarZ()
	if luego := resumen(turno); antes.EfectivoYaContado != 0 || luego.EfectivoYaContado != 0 || luego.Cantidad != 1 || luego.MontoCentavos != antes.MontoCentavos {
		t.Errorf("antes = %+v, después = %+v; quiero lo mismo, sin nada ya contado", antes, luego)
	}
}

// RN-28.9, CP-122: el aviso dice si el celular se dio de baja, y un dispositivo no llena la tabla con avisos.
func TestSinSistema_AvisosPorDispositivo(t *testing.T) {
	v := nuevoVenderPC(t, false)
	avisar := func(celular string, ventas ...map[string]any) int {
		if ventas == nil {
			ventas = []map[string]any{}
		}
		s, _ := v.anaTel.pedir("PUT", rutaPendientes, map[string]any{"celular": celular, "ventas": ventas})
		return s
	}
	una := map[string]any{"clave": "p-1", "hora": db.Fecha(haceHoras(1)), "total_centavos": 5_500}
	for i := range 12 { // sin ventas no ocupan lugar
		if s := avisar(fmt.Sprintf("vacio-%d", i)); s != http.StatusOK {
			t.Fatalf("aviso vacío %d = %d", i, s)
		}
	}
	for i := range 10 {
		if s := avisar(fmt.Sprintf("lleno-%d", i), una); s != http.StatusOK {
			t.Fatalf("aviso %d = %d", i, s)
		}
	}
	if s := avisar("lleno-10", una); s == http.StatusOK {
		t.Error("se aceptó un aviso de más")
	}
	if s := avisar("lleno-3", una); s != http.StatusOK {
		t.Errorf("volver a avisar desde uno que ya estaba = %d", s)
	}
	baja := func() (n int) {
		_, b := v.pedir("GET", "/api/caja/ventas-en-celulares", nil, nil)
		return strings.Count(string(b), `"dado_de_baja":true`)
	}
	if n := baja(); n != 0 {
		t.Errorf("dados de baja = %d; quiero 0", n)
	}
	ejecutar(t, v.dir, "UPDATE dispositivo SET activo = 0 WHERE nombre = 'Celu de Ana'")
	if n := baja(); n != 10 {
		t.Errorf("dados de baja = %d; quiero los 10 avisos de ese celular", n)
	}
	ejecutar(t, v.dir, "UPDATE dispositivo SET activo = 1 WHERE nombre = 'Celu de Ana'")
	// Una vez pasada, esa venta deja de ocupar lugar aunque la instalación vieja no haya vuelto a avisar.
	quiereEstados(t, v.duenoTel.pasar(lote(v.ventaCel("p-1", haceHoras(1), 5_500, nil))), "pasada")
	if s := avisar("lleno-10", map[string]any{"clave": "p-2", "hora": db.Fecha(haceHoras(1)), "total_centavos": 700}); s != http.StatusOK {
		t.Errorf("avisar con las viejas ya pasadas = %d", s)
	}
}
