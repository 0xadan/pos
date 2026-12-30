// RN-03, RN-12, RN-21, RN-23, RF-21 (T-NUE-155, ADR 0146): cobrar una deuda por transferencia, a mano o en la espera, no usa
// la transferencia de otro cobro sin que alguien lo decida.
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

const (
	pagosAnotados  = `SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL`
	auditoriasOtra = `SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_OTRA_TRANSFERENCIA'`
)

type parecidaJSON struct {
	Clave        string `json:"clave"`
	NumeroTicket *int64 `json:"numero_ticket"`
	Creado       string `json:"creado"`
	AMano        bool   `json:"a_mano"`
}

// repetida exige el 409 y devuelve los cobros que muestra.
func (r respuesta) repetida(t *testing.T) []parecidaJSON {
	t.Helper()
	r.quiere(t, http.StatusConflict)
	var c struct {
		Error struct {
			Codigo    string         `json:"codigo"`
			Mensaje   string         `json:"mensaje"`
			Parecidas []parecidaJSON `json:"parecidas"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.cuerpo, &c); err != nil || c.Error.Codigo != "transferencia_repetida" ||
		c.Error.Mensaje != "Ya hay un cobro por transferencia igual. Fijate si es la misma." || len(c.Error.Parecidas) == 0 {
		t.Fatalf("respuesta = %s; quiero transferencia_repetida con los cobros", r.cuerpo)
	}
	return c.Error.Parecidas
}

func claves(ps []parecidaJSON) string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Clave)
	}
	b, _ := json.Marshal(out)
	return string(b)
}

// venta anota una venta confirmada por transferencia en la cuenta, cobrada a mano si idExterno es nil. Devuelve el pago.
func (a *apiDigital) venta(ticket, monto int64, medio string, cuenta int64, idExterno any) int64 {
	a.t.Helper()
	f := db.Fecha(a.rel.Ahora())
	exec := func(q string, args ...any) int64 {
		a.t.Helper()
		r, err := a.base.Escritor().ExecContext(a.t.Context(), q, args...)
		if err != nil {
			a.t.Fatalf("%s: %v", q, err)
		}
		id, _ := r.LastInsertId()
		return id
	}
	turno := a.contar(`SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`)
	v := exec(`INSERT INTO venta (turno_id, usuario_id, dispositivo_id, numero_ticket, estado, total_bruto_centavos, total_final_centavos, fecha_hora, created_at)
		VALUES (?, ?, 1, ?, 'Confirmada', ?, ?, ?, ?)`, turno, a.dueno, ticket, monto, monto, f, f)
	return exec(`INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, id_externo, aprobado_manual, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, v, turno, cuenta, medio, monto, idExterno, idExterno == nil, f)
}

func (a *apiDigital) aMano(clave string, monto int64, resto string) respuesta {
	return a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":%q,"monto_centavos":%d,"medio":"TRANSFERENCIA","cuenta_cobro_id":%d%s}`, clave, monto, a.cuenta, resto))
}

func vistas(ps []parecidaJSON) string { return `,"transferencias_vistas":` + claves(ps) }

// Una venta cobrada a mano y la deuda cargada a mano con la misma transferencia.
func TestTransferenciaRepetida_VentaYDeudaAMano_TNUE155(t *testing.T) {
	a, _ := conTransferencias(t, true)
	pago := a.venta(1234, 300_000, "TRANSFERENCIA", a.cuenta, nil)
	a.rel.Avanzar(time.Minute)

	ps := a.aMano("d-1", 300_000, "").repetida(t)
	if len(ps) != 1 || ps[0].Clave != fmt.Sprintf("pago-%d", pago) || ps[0].NumeroTicket == nil || *ps[0].NumeroTicket != 1234 ||
		ps[0].Creado != db.Fecha(apertura) || !ps[0].AMano {
		t.Fatalf("parecidas = %+v", ps)
	}
	if n := a.contar(pagosAnotados) + a.contar(`SELECT count(*) FROM movimiento_cc WHERE tipo = 'PAGO'`) + a.contar(auditoriasOtra) +
		a.contar(`SELECT count(*) FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`); n != 0 {
		t.Fatalf("preguntar escribió %d cosas; quiero 0", n)
	}

	a.aMano("d-1", 300_000, vistas(ps)).quiere(t, http.StatusCreated)
	if n := a.contar(auditoriasOtra+` AND usuario_id = ? AND autorizado_por IS NULL AND entidad = 'pago'
		AND entidad_id = (SELECT id FROM pago WHERE clave_solicitud = 'd-1') AND json_extract(detalle_json, '$.cliente_id') = ?
		AND json_extract(detalle_json, '$.parecidas[0]') = ? AND json_extract(detalle_json, '$.esperaba_elegir') IS NULL`,
		a.dueno, a.cliente, ps[0].Clave); n != 1 {
		t.Errorf("auditorías = %d; quiero 1 sobre el pago de la deuda", n)
	}
	// Repetir la clave tras un corte devuelve el cobro: no vuelve a preguntar ni a cobrar.
	a.aMano("d-1", 300_000, "").quiere(t, http.StatusOK)
	if n := a.contar(pagosAnotados); n != 1 {
		t.Errorf("cobros de la deuda = %d; quiero 1", n)
	}
}

// Dos deudas, y uno que aparece después de preguntar.
func TestTransferenciaRepetida_DosDeudas_YVistasViejas_TNUE155(t *testing.T) {
	a, _ := conTransferencias(t, true)
	a.aMano("d-1", 200_000, "").quiere(t, http.StatusCreated)
	a.rel.Avanzar(time.Minute)
	ps := a.aMano("d-2", 200_000, "").repetida(t)
	if len(ps) != 1 || ps[0].NumeroTicket != nil {
		t.Fatalf("parecidas = %+v; quiero el cobro de la deuda, sin ticket", ps)
	}
	a.venta(77, 200_000, "TRANSFERENCIA", a.cuenta, "mp:55")
	otras := a.aMano("d-2", 200_000, vistas(ps)).repetida(t)
	if len(otras) != 2 || otras[0].AMano || !otras[1].AMano {
		t.Fatalf("parecidas = %+v; quiero las dos, la nueva primero y sin marcar a mano", otras)
	}
	a.aMano("d-2", 200_000, vistas(otras)).quiere(t, http.StatusCreated)
}

// Lo que no es la misma plata no pregunta.
func TestTransferenciaRepetida_NoPreguntaDeMas_TNUE155(t *testing.T) {
	for nombre, preparar := range map[string]func(a *apiDigital){
		"otro monto":  func(a *apiDigital) { a.venta(1, 300_100, "TRANSFERENCIA", a.cuenta, nil) },
		"otra cuenta": func(a *apiDigital) { a.venta(1, 300_000, "TRANSFERENCIA", a.cuenta+1, nil) },
		"un QR":       func(a *apiDigital) { a.venta(1, 300_000, "QR", a.cuenta, nil) },
		"hace más de 6 h": func(a *apiDigital) {
			a.venta(1, 300_000, "TRANSFERENCIA", a.cuenta, nil)
			a.rel.Avanzar(6*time.Hour + time.Second)
		},
		"la deuda es en QR": func(a *apiDigital) { a.venta(1, 300_000, "TRANSFERENCIA", a.cuenta, nil) },
	} {
		t.Run(nombre, func(t *testing.T) {
			a, f := conTransferencias(t, true)
			f.ticketMax = 6 * time.Hour
			if _, err := a.base.Escritor().ExecContext(t.Context(), `INSERT INTO cuenta_cobro (id, cuit, tipo, nombre, admite_transferencia, created_at, updated_at)
				SELECT ?, cuit, tipo, 'Otra', 1, created_at, updated_at FROM cuenta_cobro WHERE id = ?`, a.cuenta+1, a.cuenta); err != nil {
				t.Fatal(err)
			}
			preparar(a)
			if nombre == "la deuda es en QR" {
				a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":"d-1","monto_centavos":300000,"medio":"QR","cuenta_cobro_id":%d}`, a.cuenta)).quiere(t, http.StatusCreated)
			} else {
				a.aMano("d-1", 300_000, "").quiere(t, http.StatusCreated)
			}
			if n := a.contar(auditoriasOtra); n != 0 {
				t.Errorf("auditorías = %d; quiero 0", n)
			}
		})
	}
}

// Sin tope configurado son 12 horas, con el borde adentro.
func TestTransferenciaRepetida_DoceHoras_TNUE155(t *testing.T) {
	a, _ := conTransferencias(t, true)
	a.venta(1, 300_000, "TRANSFERENCIA", a.cuenta, nil)
	a.rel.Avanzar(12 * time.Hour)
	a.aMano("d-1", 300_000, "").repetida(t)
	a.rel.Avanzar(time.Second)
	a.aMano("d-1", 300_000, "").quiere(t, http.StatusCreated)
}

// Con un Cajero, primero la pregunta y después el PIN. Un cobro ya hecho no pregunta.
func TestTransferenciaRepetida_CajeroPreguntaAntesDelPIN_TNUE155(t *testing.T) {
	a, _ := conTransferencias(t, true)
	a.svc.ConPIN(pinFijoHTTP{a.dueno})
	a.h = comoCajero(a.h, a.dueno)
	a.venta(9, 300_000, "TRANSFERENCIA", a.cuenta, nil)
	ps := a.aMano("d-1", 300_000, "").repetida(t)
	if c := a.aMano("d-1", 300_000, vistas(ps)).quiere(t, http.StatusConflict).codigoError(t); c != "pin_requerido" {
		t.Fatalf("es otra, sin PIN = %s; quiero pin_requerido", c)
	}
	a.aMano("d-1", 300_000, vistas(ps)+`,"pin":"1234"`).quiere(t, http.StatusCreated)
	if c := a.aMano("d-1", 300_000, "").quiere(t, http.StatusConflict).codigoError(t); c != "pin_requerido" {
		t.Errorf("repetir la clave sin PIN = %s; quiero pin_requerido, sin preguntar", c)
	}
	a.aMano("d-1", 300_000, `,"pin":"1234"`).quiere(t, http.StatusOK)
}

// enEspera deja una espera abierta con la transferencia 777 a la vista. Devuelve la ruta de confirmar.
func enEspera(t *testing.T, a *apiDigital, f *transfFalsas, monto int64) string {
	t.Helper()
	e := leerEsperaJSON(t, a.esperar("e-1", monto).quiere(t, http.StatusCreated))
	f.pagos = []contabilidaddominio.TransferenciaCC{{ID: 777, MontoCentavos: dinero.Centavos(monto), Creado: a.rel.Ahora()}}
	a.vuelta()
	return a.transferencia(fmt.Sprintf("/%d/confirmar", e.Espera.ID))
}

// La venta se cargó a mano y la misma transferencia aparece en la espera de la deuda.
func TestTransferenciaRepetida_VentaAManoYEspera_TNUE155(t *testing.T) {
	a, f := conTransferencias(t, true)
	a.venta(1234, 300_000, "TRANSFERENCIA", a.cuenta, nil)
	a.venta(1235, 300_000, "TRANSFERENCIA", a.cuenta, "mp:55") // tiene otro ID: es otra plata
	a.rel.Avanzar(time.Minute)
	confirmar := enEspera(t, a, f, 300_000)

	ps := a.post(confirmar, `{"pago_mp_id":777}`).repetida(t)
	if len(ps) != 1 || *ps[0].NumeroTicket != 1234 {
		t.Fatalf("parecidas = %+v; quiero solo la cargada a mano", ps)
	}
	if v := leerEsperaJSON(t, a.get(a.transferencia(""))); v.Espera.Estado != "EsperandoPago" || len(v.Espera.Candidatas) != 1 || a.contar(pagosAnotados) != 0 {
		t.Fatalf("preguntar no toca la espera: %+v", v.Espera)
	}
	a.post(confirmar, `{"pago_mp_id":777`+vistas(ps)+`}`).quiere(t, http.StatusCreated)
	a.post(confirmar, `{"pago_mp_id":777}`).quiere(t, http.StatusOK)
	if p, n := a.contar(pagosAnotados), a.contar(auditoriasOtra+` AND entidad = 'pago' AND entidad_id = (SELECT id FROM pago WHERE id_externo = 'mp:777')`); p != 1 || n != 1 {
		t.Errorf("cobros %d y auditorías %d; quiero 1 y 1", p, n)
	}
}

// Las 12 horas se cuentan desde que se hizo la transferencia, no desde que alguien la confirma.
func TestTransferenciaRepetida_DoceHorasDesdeLaTransferencia_TNUE155(t *testing.T) {
	a, f := conTransferencias(t, true)
	a.venta(1, 300_000, "TRANSFERENCIA", a.cuenta, nil)
	a.rel.Avanzar(12 * time.Hour)
	confirmar := enEspera(t, a, f, 300_000)
	a.rel.Avanzar(2 * time.Minute)
	a.post(confirmar, `{"pago_mp_id":777}`).repetida(t)
}

// RN-23: si es candidata de otro pago que espera al Dueño, usarla en una deuda pide su PIN aunque no haya uno parecido.
func TestTransferenciaRepetida_LaQueEsperaAlDuenoPidePIN_TNUE155(t *testing.T) {
	a, f := conTransferencias(t, true)
	a.svc.ConPIN(pinFijoHTTP{a.dueno})
	f.esperanElegir = []string{"mp:777"}
	confirmar := enEspera(t, a, f, 300_000)
	a.post(confirmar, `{"pago_mp_id":777}`).quiereError(t, http.StatusConflict, "pin_requerido",
		"Esta transferencia puede ser de otro pago cargado a mano. Para usarla acá, ingresá el PIN del Dueño.")
	a.post(confirmar, `{"pago_mp_id":777,"pin":"9999"}`).quiere(t, http.StatusForbidden)
	if n := a.contar(pagosAnotados); n != 0 {
		t.Fatalf("sin el PIN del Dueño se cobró: %d", n)
	}
	a.post(confirmar, `{"pago_mp_id":777,"pin":"1234"}`).quiere(t, http.StatusCreated)
	if n := a.contar(auditoriasOtra+` AND autorizado_por = ? AND json_extract(detalle_json, '$.esperaba_elegir') = 1`, a.dueno); n != 1 {
		t.Errorf("auditorías = %d; quiero 1 con el Dueño que autorizó", n)
	}
	// Repetirlo tras un corte no pide nada: ya está cobrado.
	a.post(confirmar, `{"pago_mp_id":777}`).quiere(t, http.StatusOK)
}

// Lo que aparece entre el PIN y la transacción también frena: el control se repite al escribir.
func TestTransferenciaRepetida_SeRepiteAlEscribir_TNUE155(t *testing.T) {
	t.Run("la espera", func(t *testing.T) {
		a, f := conTransferencias(t, true)
		a.svc.ConPIN(pinFijoHTTP{a.dueno})
		confirmar := enEspera(t, a, f, 300_000)
		f.alMirarEleccion = func() { f.esperanElegir = []string{"mp:777"} } // recién después de la primera mirada
		if c := a.post(confirmar, `{"pago_mp_id":777,"pin":"1234"}`).quiere(t, http.StatusConflict).codigoError(t); c != "pin_requerido" {
			t.Errorf("código = %s; quiero pin_requerido", c)
		}
		if n := a.contar(pagosAnotados); n != 0 {
			t.Errorf("cobros = %d; quiero 0", n)
		}
	})
	t.Run("la espera, con un cobro igual", func(t *testing.T) {
		a, f := conTransferencias(t, true)
		confirmar := enEspera(t, a, f, 300_000)
		f.alMirarParecidas = func() { a.venta(5, 300_000, "TRANSFERENCIA", a.cuenta, nil) }
		a.post(confirmar, `{"pago_mp_id":777}`).repetida(t)
		if n := a.contar(pagosAnotados); n != 0 {
			t.Errorf("cobros = %d; quiero 0", n)
		}
	})
	t.Run("a mano", func(t *testing.T) {
		a, f := conTransferencias(t, true)
		a.svc.ConPIN(pinFijoHTTP{a.dueno})
		a.h = comoCajero(a.h, a.dueno)
		f.alMirarParecidas = func() { a.venta(5, 300_000, "TRANSFERENCIA", a.cuenta, nil) }
		a.aMano("d-1", 300_000, `,"pin":"1234"`).repetida(t)
		if n := a.contar(pagosAnotados); n != 0 {
			t.Errorf("cobros = %d; quiero 0", n)
		}
	})
}

// El aviso no lleva el nombre de nadie.
func TestTransferenciaRepetida_SinNombres_TNUE155(t *testing.T) {
	a, _ := conTransferencias(t, true)
	a.aMano("d-1", 200_000, "").quiere(t, http.StatusCreated)
	r := a.aMano("d-2", 200_000, "")
	r.repetida(t)
	if s := string(r.cuerpo); strings.Contains(s, "Juan") || strings.Contains(s, "cliente") {
		t.Errorf("respuesta con datos del cliente: %s", s)
	}
}
