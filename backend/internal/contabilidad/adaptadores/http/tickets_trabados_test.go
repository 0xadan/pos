// RF-20, RF-33, RN-21 (T-AND1-02): lo que traba el Cierre Z dice quién vende, desde cuándo y qué cobro se espera, y la
// PC lee los de los celulares sin cerrar, sin escribir ni auditar.
package http_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

type ticketTrabadoJSON struct {
	VentaID       int64   `json:"venta_id"`
	UsuarioNombre string  `json:"usuario_nombre"`
	Desde         string  `json:"desde"`
	Medio         *string `json:"medio"`
	MontoCentavos *int64  `json:"monto_centavos"`
}

func TestHTTP_TicketsTrabados(t *testing.T) {
	a := nuevaAPICaja(t)
	turno := a.abrir(2_000_000)
	celulares := func() []ticketTrabadoJSON {
		t.Helper()
		r := a.get("/api/caja/tickets-celular").quiere(t, http.StatusOK)
		var s struct {
			Tickets []ticketTrabadoJSON `json:"tickets"`
		}
		if err := json.Unmarshal(r.cuerpo, &s); err != nil || s.Tickets == nil {
			t.Fatalf("tickets no es una lista: %s", r.cuerpo)
		}
		return s.Tickets
	}
	if r := a.get("/api/caja/tickets-celular").quiere(t, http.StatusOK); !mismoJSON(r.cuerpo, []byte(`{"tickets":[]}`)) {
		t.Fatalf("sin tickets = %s", r.cuerpo)
	}

	desde := db.Fecha(a.reloj.Ahora())
	// Un dispositivo por ticket: cada uno tiene una sola venta abierta.
	venta := func(numero int, estado string) int64 {
		celu := a.exec("INSERT INTO dispositivo (nombre, tipo, created_at, updated_at) VALUES ('Celu ' || ?, 'PWA', ?, ?)",
			numero, desde, desde)
		v := a.exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, total_bruto_centavos,
			ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (?, ?, ?, ?, ?, 0, 0, 0, ?, 0, ?)`, numero, turno, a.dueno, celu, desde, estado, desde)
		a.exec(`INSERT INTO item_venta (venta_id, producto_id, tipo, descripcion, cantidad_milesimas, unidades_por_pack,
			precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			SELECT ?, id, 'GENERICO', 'Almacén', 1000, 1, 100000, 100000, 0, 1, 0, ? FROM producto WHERE codigo_generico = '01'`, v, desde)
		return v
	}
	sinCobro := venta(1, "EnCurso")
	qr := venta(2, "EsperandoPago")
	transf := venta(3, "EsperandoPago")
	aMano := venta(4, "EnCurso")
	a.venta(turno, "EnCurso", 0) // el de la caja no es de un celular
	a.reloj.Avanzar(5 * time.Minute)
	a.exec(`INSERT INTO cuit_monotributo (cuit, razon_social, activo, created_at, updated_at)
		VALUES ('20123456786', 'Almacén', 1, ?, ?)`, desde, desde)
	// Cada cuenta admite un solo cobro abierto.
	cuenta := func(venta int64) int64 {
		return a.exec(`INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, admite_qr, admite_tarjeta, activo,
			created_at, updated_at) VALUES ('20123456786', 'MANUAL', 'MP ' || ?, 1, 1, 0, 1, ?, ?)`, venta, desde, desde)
	}
	cuentas := map[int64]int64{}
	// Los intentos nacen Creado y avanzan como en la caja.
	intento := func(venta int64, numero int, medio, estado, respuesta string, monto int64) {
		c, hay := cuentas[venta]
		if !hay {
			c = cuenta(venta)
			cuentas[venta] = c
		}
		id := a.exec(`INSERT INTO intento_cobro (venta_id, numero, medio, cuenta_cobro_id, monto_centavos, idempotency_key,
			external_reference, estado, vence_en, imprimir, created_at)
			VALUES (?1, ?2, ?3, ?4, ?5, ?1 || '-' || ?2, ?1 || '-' || ?2, 'Creado', ?6, 0, ?6)`,
			venta, numero, medio, c, monto, desde)
		a.exec("UPDATE intento_cobro SET estado = 'EsperandoPago' WHERE id = ?", id)
		if estado != "EsperandoPago" {
			a.exec("UPDATE intento_cobro SET estado = ?, respuesta_json = NULLIF(?, '') WHERE id = ?", estado, respuesta, id)
		}
	}
	intento(qr, 1, "QR", "Cancelado", "", 11_000) // uno anterior no cuenta
	intento(qr, 2, "QR", "EsperandoPago", "", 100_000)
	intento(transf, 1, "TRANSFERENCIA", "Timeout", "", 90_000) // con un pago que no coincide, sigue esperando
	intento(aMano, 1, "QR", "Timeout", `{"pasado_manual":true}`, 100_000)

	medios := map[int64]string{qr: "QR", transf: "TRANSFERENCIA"}
	montos := map[int64]int64{qr: 100_000, transf: 90_000}
	quiero := func(de string, n int, l []ticketTrabadoJSON) {
		t.Helper()
		if len(l) != n || l[0].VentaID != sinCobro {
			t.Fatalf("%s = %+v; quiero %d", de, l, n)
		}
		for _, k := range l[:4] {
			if k.UsuarioNombre != "Dueño" || k.Desde != desde {
				t.Errorf("%s: venta %d = %q desde %q; quiero Dueño desde %q", de, k.VentaID, k.UsuarioNombre, k.Desde, desde)
			}
			medio, hay := medios[k.VentaID]
			switch {
			case !hay && (k.Medio != nil || k.MontoCentavos != nil):
				t.Errorf("%s: venta %d sin cobro en espera trae medio o monto", de, k.VentaID)
			case hay && (k.Medio == nil || k.MontoCentavos == nil || *k.Medio != medio || *k.MontoCentavos != montos[k.VentaID]):
				t.Errorf("%s: venta %d sin el cobro %s de %d", de, k.VentaID, medio, montos[k.VentaID])
			}
		}
	}
	escrito := func() [3]int {
		return [3]int{a.contar("SELECT count(*) FROM log_auditoria"), a.contar("SELECT count(*) FROM outbox"),
			a.contar("SELECT total_changes()")}
	}
	antes := escrito()
	quiero("celulares", 4, celulares())
	if despues := escrito(); despues != antes {
		t.Errorf("leer escribió: auditoría, outbox, cambios = %v; antes %v", despues, antes)
	}

	r := a.post("/api/caja/turno/cierre-z", `{"contado_efectivo_centavos":2000000,"esperado_visto_centavos":2000000}`).
		quiere(t, http.StatusConflict)
	var s struct {
		Error struct {
			Tickets []ticketTrabadoJSON `json:"tickets"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.cuerpo, &s); err != nil {
		t.Fatal(err)
	}
	quiero("409", 5, s.Error.Tickets)
}
