// RF-21 RN-21 RN-22 CP-80 (T-NUE-123, ADR 0126): POST /api/clientes/{id}/pagos/{pago_id}/anular. 201 anulación nueva · 200 la
// clave ya estaba con los mismos datos · 409 clave_repetida, cobro_anulado o el motivo por el que no se puede · 400
// datos_invalidos. Y cómo lo informan la ficha, el detalle del cobro y la caja.
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

type anulacionJSON struct {
	ID         int64  `json:"id"`
	Pago       int64  `json:"pago_id"`
	Movimiento int64  `json:"movimiento_id"`
	Monto      int64  `json:"monto_centavos"`
	Motivo     string `json:"motivo"`
	Usuario    string `json:"usuario_nombre"`
	Autorizo   string `json:"autorizo_nombre"`
	Fecha      string `json:"fecha_hora"`
	Cobro      string `json:"cobro_fecha_hora"`
}

type movsAnulados struct {
	UltimoPago  *struct{} `json:"ultimo_pago"`
	Movimientos []struct {
		Tipo         string         `json:"tipo"`
		PagoID       *int64         `json:"pago_id"`
		Anulacion    *anulacionJSON `json:"anulacion"`
		Bloqueo      *string        `json:"bloqueo_anulacion"`
		TurnoCerrado *bool          `json:"turno_cerrado"`
	} `json:"movimientos"`
}

func TestHTTP_AnularCobroDeCuenta(t *testing.T) {
	a := nuevaAPIDigital(t) // el cliente debe una compra de $8.000
	a.svc.ConPIN(pinFijoHTTP{a.dueno})
	leer := func(r respuesta, en any) {
		t.Helper()
		if err := json.Unmarshal(r.cuerpo, en); err != nil {
			t.Fatalf("%s: %v", r.cuerpo, err)
		}
	}
	var cobro struct {
		Pago struct {
			ID int64 `json:"id"`
		} `json:"pago"`
	}
	leer(a.post(a.pagos(), `{"monto_centavos":800000,"clave_solicitud":"p1"}`).quiere(t, http.StatusCreated), &cobro)
	detalle := fmt.Sprintf("%s/%d", a.pagos(), cobro.Pago.ID)
	ruta := detalle + "/anular"
	ficha := fmt.Sprintf("/api/clientes/%d/movimientos", a.cliente)
	var antes movsAnulados
	leer(a.get(ficha).quiere(t, http.StatusOK), &antes)
	for _, m := range antes.Movimientos {
		if m.Anulacion != nil || m.Bloqueo != nil || m.TurnoCerrado == nil || *m.TurnoCerrado {
			t.Errorf("antes de anular = %+v", m)
		}
	}
	if antes.UltimoPago == nil {
		t.Error("falta el último pago")
	}

	cuerpo := func(motivo, clave, pin string) string {
		return fmt.Sprintf(`{"motivo":%q,"clave_solicitud":%q,"pin":%q}`, motivo, clave, pin)
	}
	a.post(ruta, cuerpo("Cliente equivocado", "k1", "")).quiereError(t, http.StatusConflict, "pin_requerido", "Ingresá el PIN del Dueño para anular el cobro.")
	if c := a.post(ruta, cuerpo("Cliente equivocado", "k1", "9999")).quiere(t, http.StatusForbidden).codigoError(t); c != "pin_incorrecto" {
		t.Errorf("PIN malo = %s", c)
	}
	a.post(ruta, `{"motivo":"x","pin":"1234"}`).quiereError(t, http.StatusBadRequest, "datos_invalidos", "Falta la clave de la solicitud.")
	for _, malo := range []string{`{`, cuerpo(" ", "k1", "1234")} {
		a.post(ruta, malo).quiere(t, http.StatusBadRequest)
	}
	a.post(a.pagos()+"/99999/anular", cuerpo("x", "k9", "1234")).quiere(t, http.StatusNotFound)
	a.post(a.pagos()+"/abc/anular", cuerpo("x", "k9", "1234")).quiere(t, http.StatusNotFound)

	type salida struct {
		Cliente struct {
			Saldo int64 `json:"saldo_centavos"`
		} `json:"cliente"`
		Movimiento struct {
			Tipo  string `json:"tipo"`
			Monto int64  `json:"monto_centavos"`
		} `json:"movimiento"`
		Anulacion anulacionJSON `json:"anulacion"`
		Antes     int64         `json:"saldo_anterior_centavos"`
		Despues   int64         `json:"saldo_actual_centavos"`
		OtroTurno *bool         `json:"otro_turno"`
	}
	var una, otra salida
	leer(a.post(ruta, cuerpo("Cliente equivocado", "k1", "1234")).quiere(t, http.StatusCreated), &una)
	if una.Cliente.Saldo != 800_000 || una.Movimiento.Tipo != "AJUSTE" || una.Movimiento.Monto != 800_000 || una.Antes != 0 || una.Despues != 800_000 ||
		una.OtroTurno == nil || *una.OtroTurno || una.Anulacion.Pago != cobro.Pago.ID || una.Anulacion.Motivo != "Cliente equivocado" ||
		una.Anulacion.Usuario == "" || una.Anulacion.Autorizo == "" || una.Anulacion.Fecha == "" || una.Anulacion.Cobro == "" {
		t.Errorf("201 = %+v", una)
	}
	leer(a.post(ruta, cuerpo("Cliente equivocado", "k1", "1234")).quiere(t, http.StatusOK), &otra)
	if otra.Anulacion != una.Anulacion || otra.Cliente != una.Cliente || otra.Movimiento != una.Movimiento || otra.Antes != una.Antes || otra.Despues != una.Despues {
		t.Errorf("repetida = %+v; quiero %+v", otra, una)
	}
	if c := a.post(ruta, cuerpo("Otro motivo", "k1", "1234")).quiere(t, http.StatusConflict).codigoError(t); c != "clave_repetida" {
		t.Errorf("clave con otro motivo = %s", c)
	}
	if c := a.post(ruta, cuerpo("x", "k2", "1234")).quiere(t, http.StatusConflict).codigoError(t); c != "cobro_anulado" {
		t.Errorf("segunda anulación = %s", c)
	}

	var despues movsAnulados
	leer(a.get(ficha).quiere(t, http.StatusOK), &despues)
	marcados := 0
	for _, m := range despues.Movimientos {
		if m.Anulacion != nil {
			marcados++
			if *m.Anulacion != una.Anulacion {
				t.Errorf("anulación de la ficha = %+v", m)
			}
		}
	}
	if marcados != 2 || despues.UltimoPago != nil {
		t.Errorf("marcados %d, último pago %v; quiero el PAGO y su AJUSTE, y ningún último pago", marcados, despues.UltimoPago)
	}
	var det struct {
		Anulacion *anulacionJSON `json:"anulacion"`
	}
	leer(a.get(detalle).quiere(t, http.StatusOK), &det)
	if det.Anulacion == nil || *det.Anulacion != una.Anulacion {
		t.Errorf("detalle del cobro = %+v", det)
	}
	if c := a.post(detalle+"/imprimir", "").quiere(t, http.StatusConflict).codigoError(t); c != "cobro_anulado" {
		t.Errorf("reimprimir = %s", c)
	}
}

// RF-20: el resumen de la caja dice qué deudas se cobraron sin efectivo, por medio y cuenta.
func TestHTTP_ResumenDeCaja_DeudasCobradasPorCuenta(t *testing.T) {
	a := nuevaAPIDigital(t)
	leer := func() string {
		t.Helper()
		var x struct {
			Resumen struct {
				Digitales json.RawMessage `json:"cobros_cc_digitales"`
			} `json:"resumen"`
		}
		if err := json.Unmarshal(a.post("/api/caja/turno/cierre-x", `{"imprimir":false}`).quiere(t, http.StatusOK).cuerpo, &x); err != nil {
			t.Fatal(err)
		}
		return string(x.Resumen.Digitales)
	}
	if got := leer(); got != "[]" {
		t.Errorf("sin cobros = %s; quiero una lista vacía", got)
	}
	// El efectivo va con el cajón (cobros_cc_efectivo_centavos), no acá. Dos cobros de la misma cuenta van sumados.
	a.post(a.pagos(), `{"monto_centavos":300000,"clave_solicitud":"d1"}`).quiere(t, http.StatusCreated)
	for clave, monto := range map[string]int{"d2": 50_000, "d3": 20_000} {
		a.post(a.pagos(), fmt.Sprintf(`{"monto_centavos":%d,"medio":"TRANSFERENCIA","cuenta_cobro_id":%d,"clave_solicitud":%q}`,
			monto, a.cuenta, clave)).quiere(t, http.StatusCreated)
	}
	var nombre string
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT nombre FROM cuenta_cobro WHERE id = ?", a.cuenta).Scan(&nombre); err != nil {
		t.Fatal(err)
	}
	quiero := fmt.Sprintf(`[{"medio":"TRANSFERENCIA","cuenta_cobro_id":%d,"cuenta_nombre":%q,"monto_centavos":70000}]`, a.cuenta, nombre)
	if got := leer(); got != quiero {
		t.Errorf("deudas cobradas = %s; quiero %s", got, quiero)
	}
}

// RN-22: el resumen de la caja dice cuánto se descontó por cobros anulados, por medio y cuenta.
func TestHTTP_ResumenDeCaja_CobrosAnulados(t *testing.T) {
	a := nuevaAPIDigital(t)
	a.svc.ConPIN(pinFijoHTTP{a.dueno})
	type resumen struct {
		Efectivo *int64 `json:"cobros_cc_anulados_efectivo_centavos"`
		Anulados []struct {
			Medio    string `json:"medio"`
			Cuenta   string `json:"cuenta_nombre"`
			Cantidad int    `json:"cantidad"`
			Monto    int64  `json:"monto_centavos"`
		} `json:"cobros_cc_anulados"`
	}
	leer := func() (r resumen) {
		t.Helper()
		var x struct {
			Resumen resumen `json:"resumen"`
		}
		if err := json.Unmarshal(a.post("/api/caja/turno/cierre-x", `{"imprimir":false}`).quiere(t, http.StatusOK).cuerpo, &x); err != nil {
			t.Fatal(err)
		}
		return x.Resumen
	}
	if r := leer(); r.Efectivo == nil || *r.Efectivo != 0 || r.Anulados == nil || len(r.Anulados) != 0 {
		t.Errorf("sin anulaciones = %+v; quiero 0 y una lista vacía", r)
	}
	var cobro struct {
		Pago struct {
			ID int64 `json:"id"`
		} `json:"pago"`
	}
	if err := json.Unmarshal(a.post(a.pagos(), `{"monto_centavos":300000,"clave_solicitud":"p1"}`).quiere(t, http.StatusCreated).cuerpo, &cobro); err != nil {
		t.Fatal(err)
	}
	a.post(fmt.Sprintf("%s/%d/anular", a.pagos(), cobro.Pago.ID), `{"motivo":"x","clave_solicitud":"k1","pin":"1234"}`).quiere(t, http.StatusCreated)
	if r := leer(); r.Efectivo == nil || *r.Efectivo != 300_000 || len(r.Anulados) != 1 || r.Anulados[0].Medio != "EFECTIVO" || r.Anulados[0].Cantidad != 1 || r.Anulados[0].Monto != 300_000 {
		t.Errorf("con una = %+v", r)
	}
}
