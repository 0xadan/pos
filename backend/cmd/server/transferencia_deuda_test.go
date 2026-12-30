// RN-03, RN-12, RF-21 (T-NUE-155): con el servidor entero, la transferencia de una venta cobrada a mano no paga también una
// deuda sin preguntar, ni a mano ni en la espera. Siempre con el Mercado Pago falso.
package main

import (
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

// Tarda unos 10 s: el Mercado Pago falso muestra la transferencia recién ahí.
func TestTransferenciaDeUnaVentaNoPagaUnaDeuda_TNUE155(t *testing.T) {
	p := nuevoVenderPC(t, true)
	cuenta := p.cuentaMP("transferencia", "TEST-transf-una-deuda-155")
	id := p.deudor("Marta Giménez")
	venta := p.duenoTel.escanear(1)
	p.duenoTel.cobrar(cobro(venta, map[string]any{"medio": "TRANSFERENCIA", "monto_centavos": precioVenta, "cuenta_cobro_id": cuenta}))
	ticket := numeroTicket(t, p.dir, venta.ID)
	const deudas = "SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL"

	deuda := map[string]any{"medio": "TRANSFERENCIA", "monto_centavos": precioVenta, "cuenta_cobro_id": cuenta, "clave_solicitud": clave1}
	s, b := p.post(rutaCliente(id, "/pagos"), deuda)
	quiereError(t, "a mano en la PC", s, b, http.StatusConflict, "transferencia_repetida", "Ya hay un cobro por transferencia igual. Fijate si es la misma.")
	vistas := parecidasDe(t, b, ticket)
	// El celular de Ana pregunta igual, y recién después pide el PIN.
	s, b = p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), deuda)
	quiereError(t, "a mano en el celular", s, b, http.StatusConflict, "transferencia_repetida", "")
	deuda["transferencias_vistas"] = vistas
	s, b = p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), deuda)
	quiereError(t, "a mano en el celular, es otra", s, b, http.StatusConflict, "pin_requerido", "")

	pedido := pedidoDeudaIntegrada("TRANSFERENCIA", cuenta, clave2)
	pedido["monto_centavos"] = precioVenta
	s, b = p.post(rutaCliente(id, "/transferencia"), pedido)
	if s != http.StatusCreated {
		t.Fatalf("esperar = %d %s", s, b)
	}
	ruta := rutaCliente(id, "/transferencia/"+itoa(leerEspera(t, b).Espera.ID)+"/confirmar")
	var candidata int64
	esperarConTope(t, 40*time.Second, "llega la transferencia", func() bool {
		_, b := p.anaTel.pedir("GET", rutaCliente(id, "/transferencia"), nil)
		if c := leerEspera(t, b).Espera.Candidatas; len(c) > 0 {
			candidata = c[0].ID
		}
		return candidata != 0
	})
	s, b = p.post(ruta, map[string]any{"pago_mp_id": candidata})
	quiereError(t, "confirmar la espera", s, b, http.StatusConflict, "transferencia_repetida", "")
	if n := consultar(t, p.dir, deudas); n != 0 {
		t.Fatalf("cobros de la deuda = %d; quiero 0 hasta que alguien elija", n)
	}
	if s, b := p.post(ruta, map[string]any{"pago_mp_id": candidata, "transferencias_vistas": parecidasDe(t, b, ticket)}); s != http.StatusCreated {
		t.Fatalf("es otra = %d %s", s, b)
	}
	if n := consultar(t, p.dir, deudas); n != 1 {
		t.Errorf("cobros de la deuda = %d; quiero 1", n)
	}
	if n := consultar(t, p.dir, `SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_OTRA_TRANSFERENCIA' AND entidad = 'pago'`); n != 1 {
		t.Errorf("auditorías = %d; quiero 1", n)
	}
}

// El tope de horas sale de la configuración: con 1 hora, un cobro igual de hace 2 ya no pregunta.
func TestTransferenciaDeUnaDeuda_TopeConfigurado_TNUE155(t *testing.T) {
	env, dir := envCelulares(t)
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{
		"transferencia_ventana": map[string]any{"antes_min": 3, "despues_min": 5, "ticket_max_horas": 1}})
	p := venderPC{catalogoPC: conCelulares(t, arrancarCelulares(t, env, dir))}
	p.abrirTurno()
	cuenta := p.cuentaManual("Banco", "transferencia")
	id := p.deudor("Marta Giménez")
	if s, b := p.post(rutaCliente(id, "/pagos"), enEfectivo(clave1)); s != http.StatusCreated {
		t.Fatalf("cobro previo = %d %s", s, b)
	}
	deuda := map[string]any{"medio": "TRANSFERENCIA", "monto_centavos": precioVenta, "cuenta_cobro_id": cuenta, "clave_solicitud": clave2}
	p.cobroViejo(cuenta, 2*time.Hour)
	if s, b := p.post(rutaCliente(id, "/pagos"), deuda); s != http.StatusCreated {
		t.Fatalf("con uno de hace 2 horas = %d %s; quiero que cobre sin preguntar", s, b)
	}
}

// cobroViejo anota otro pago de la deuda por transferencia, de $3.000 y hecho hace tanto.
func (v venderPC) cobroViejo(cuenta int64, hace time.Duration) {
	v.t.Helper()
	b, err := db.AbrirExistenteSinMigrar(v.t.Context(), v.dir+"/"+archivoBase)
	if err != nil {
		v.t.Fatal(err)
	}
	defer func() { _ = b.Cerrar() }()
	if _, err := b.Escritor().ExecContext(v.t.Context(), `INSERT INTO pago (movimiento_cc_id, turno_id, cuenta_cobro_id, medio, monto_centavos, aprobado_manual, created_at)
		SELECT movimiento_cc_id, turno_id, ?, 'TRANSFERENCIA', ?, 1, ? FROM pago WHERE movimiento_cc_id IS NOT NULL LIMIT 1`,
		cuenta, precioVenta, db.Fecha(time.Now().Add(-hace))); err != nil {
		v.t.Fatal(err)
	}
}
