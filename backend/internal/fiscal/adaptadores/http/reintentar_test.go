// T-DIS-06 («Reintentar ahora»), RN-10, RN-19, CP-10, ADR 0039, ADR 0045: contrato de POST /api/fiscal/pendientes/{id}/reintentar.
//
//	POST /api/fiscal/pendientes/{id}/reintentar (sin cuerpo, sin PIN) -> 200 {"resultado": "ADELANTADO" | "EN_CURSO"}
//	Errores: 404 no_existe; 409 serie_trabada, rechazado, vencido, no_pendiente.
//	GET /api/fiscal/pendientes suma "reintentable" (bool) en cada comprobante.
package http_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
)

func rutaReintentar(id any) string { return fmt.Sprintf("/api/fiscal/pendientes/%v/reintentar", id) }

func (a *apiC) reintentable(id int64) bool {
	a.T.Helper()
	var p struct {
		Comprobantes []map[string]json.RawMessage `json:"comprobantes"`
	}
	if err := json.Unmarshal(a.get("/api/fiscal/pendientes").quiere(a.T.(*testing.T), 200).cuerpo, &p); err != nil {
		a.T.Fatal(err)
	}
	for _, c := range p.Comprobantes {
		if string(c["id"]) == fmt.Sprint(id) {
			v, ok := c["reintentable"]
			if !ok {
				a.T.Fatalf("el comprobante %d no trae reintentable", id)
			}
			return string(v) == "true"
		}
	}
	a.T.Fatalf("el comprobante %d no está en el listado", id)
	return false
}

func TestRutasContingencia_Reintentar(t *testing.T) {
	a := nuevaAPIC(t)
	rech := a.rechazado(30123457) // antes: después la serie queda con un número en vuelo
	id := a.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{DocTipo: 96, DocNro: 30123456})
	a.w.PerderRespuestaVeces = 1
	_ = a.e.Emitir(a.Ctx, id) // ARCA lo emitió y se perdió la respuesta
	if a.reintentable(id) {
		t.Error("sin evento abierto (serie trabada) no es reintentable")
	}
	if got := a.post(rutaReintentar(id), "").quiere(t, 409).codigoError(t); got != "serie_trabada" {
		t.Errorf("trabado = %s; quiero serie_trabada", got)
	}

	ahora := db.Fecha(a.Reloj.Ahora())
	// Décima falla (espera de 10 min) hace 5 min: el último intento fue hace más de 30 s, se puede adelantar.
	a.SQL(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, ultimo_error, created_at)
		VALUES (?, ?, 'PENDIENTE', 10, ?, 'arca_incierto', ?)`,
		servicio.EventoComprobanteEmisionPedida, fmt.Sprintf(`{"comprobante_id":%d}`, id),
		db.Fecha(a.Reloj.Ahora().Add(5*time.Minute)), ahora)
	if !a.reintentable(id) {
		t.Error("con el evento esperando tiene que ser reintentable")
	}
	for i, quiero := range []string{`{"resultado":"ADELANTADO"}`, `{"resultado":"EN_CURSO"}`} {
		r := a.post(rutaReintentar(id), "").quiere(t, 200)
		var got map[string]any
		_ = json.Unmarshal(r.cuerpo, &got)
		var q map[string]any
		_ = json.Unmarshal([]byte(quiero), &q)
		if fmt.Sprint(got) != fmt.Sprint(q) {
			t.Errorf("pedido %d = %s; quiero %s", i+1, r.cuerpo, quiero)
		}
	}
	for _, malo := range []any{99_999, "abc", 0} {
		if got := a.post(rutaReintentar(malo), "").quiere(t, 404).codigoError(t); got != "no_existe" {
			t.Errorf("%v = %s; quiero no_existe", malo, got)
		}
	}
	if got := a.post(rutaReintentar(rech), "").quiere(t, 409).codigoError(t); got != "rechazado" {
		t.Errorf("rechazado = %s; quiero rechazado", got)
	}
}
