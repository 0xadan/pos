// RF-21 RN-21 CP-81 (T-NUE-122, ADR 0120): POST /api/clientes/{id}/deuda-inicial. 201 corrección nueva · 200 la clave ya
// estaba con los mismos datos · 409 clave_repetida, deuda_inicial_cambio · 400 datos_invalidos. Y cómo la informan
// GET /api/clientes/{id} y /movimientos.
package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/usuarios"
)

type pinFijoHTTP struct{ dueno int64 }

func (p pinFijoHTTP) RequierePIN(_ context.Context, s usuarios.Solicitud) (usuarios.Autorizacion, error) {
	if string(s.PIN) != "1234" {
		return usuarios.Autorizacion{}, usuarios.ErrPINIncorrecto
	}
	return usuarios.Autorizacion{AutorizadoPor: p.dueno}, nil
}

func TestHTTP_DeudaInicial(t *testing.T) {
	a := nuevaAPIDigital(t) // el cliente ya debe una compra de $8.000
	a.svc.ConPIN(pinFijoHTTP{a.dueno})
	ruta := fmt.Sprintf("/api/clientes/%d", a.cliente)
	cuerpo := func(anterior, nueva int64, clave, pin string) string {
		return fmt.Sprintf(`{"anterior_centavos":%d,"nueva_centavos":%d,"motivo":"Error al pasar el cuaderno","clave_solicitud":%q,"pin":%q}`,
			anterior, nueva, clave, pin)
	}
	a.post(ruta+"/deuda-inicial", cuerpo(0, 5_000_000, "k1", "")).quiereError(t, http.StatusConflict, "pin_requerido",
		"Ingresá el PIN del Dueño para corregir la deuda inicial.")
	if c := a.post(ruta+"/deuda-inicial", cuerpo(0, 5_000_000, "k1", "9999")).quiere(t, http.StatusForbidden).codigoError(t); c != "pin_incorrecto" {
		t.Errorf("PIN malo = %s", c)
	}
	a.post(ruta+"/deuda-inicial", `{"anterior_centavos":0,"nueva_centavos":100,"motivo":"x","pin":"1234"}`).
		quiereError(t, http.StatusBadRequest, "datos_invalidos", "Falta la clave de la solicitud.")
	for _, malo := range []string{`{`, `{"nueva_centavos":1,"motivo":"x","clave_solicitud":"z","pin":"1234"}`,
		`{"anterior_centavos":0,"motivo":"x","clave_solicitud":"z","pin":"1234"}`} {
		a.post(ruta+"/deuda-inicial", malo).quiere(t, http.StatusBadRequest)
	}
	a.post("/api/clientes/99999/deuda-inicial", cuerpo(0, 100, "k9", "1234")).quiere(t, http.StatusNotFound)

	type salida struct {
		Cliente struct {
			Saldo   int64 `json:"saldo_centavos"`
			Inicial int64 `json:"deuda_inicial_centavos"`
		} `json:"cliente"`
		Movimiento struct {
			ID    int64  `json:"id"`
			Tipo  string `json:"tipo"`
			Monto int64  `json:"monto_centavos"`
			Turno *int64 `json:"turno_id"`
			Nota  string `json:"nota"`
		} `json:"movimiento"`
		Antes   int64 `json:"saldo_anterior_centavos"`
		Despues int64 `json:"saldo_actual_centavos"`
	}
	leer := func(r respuesta) (s salida) {
		t.Helper()
		if err := json.Unmarshal(r.cuerpo, &s); err != nil {
			t.Fatalf("%s: %v", r.cuerpo, err)
		}
		return s
	}
	una := leer(a.post(ruta+"/deuda-inicial", cuerpo(0, 5_000_000, "k1", "1234")).quiere(t, http.StatusCreated))
	if una.Cliente.Saldo != 5_800_000 || una.Cliente.Inicial != 5_000_000 || una.Movimiento.Tipo != "AJUSTE" || una.Movimiento.Monto != 5_000_000 ||
		una.Movimiento.Turno != nil || una.Movimiento.Nota != "Error al pasar el cuaderno" || una.Antes != 800_000 || una.Despues != 5_800_000 {
		t.Errorf("201 = %+v", una)
	}
	if otra := leer(a.post(ruta+"/deuda-inicial", cuerpo(0, 5_000_000, "k1", "1234")).quiere(t, http.StatusOK)); otra != una {
		t.Errorf("repetida = %+v; quiero %+v", otra, una)
	}
	if c := a.post(ruta+"/deuda-inicial", cuerpo(0, 4_000_000, "k1", "1234")).quiere(t, http.StatusConflict).codigoError(t); c != "clave_repetida" {
		t.Errorf("clave con otro monto = %s", c)
	}
	if c := a.post(ruta+"/deuda-inicial", cuerpo(0, 4_000_000, "k2", "1234")).quiere(t, http.StatusConflict).codigoError(t); c != "deuda_inicial_cambio" {
		t.Errorf("anterior viejo = %s", c)
	}
	a.post(a.pagos(), `{"monto_centavos":1800000,"clave_solicitud":"p1"}`).quiere(t, http.StatusCreated) // $8.000 de la compra y $10.000 de la inicial

	if c := leer(a.get(ruta).quiere(t, http.StatusOK)); c.Cliente.Inicial != 5_000_000 {
		t.Errorf("GET cliente = %+v", c)
	}
	var movs struct {
		Pagada int64 `json:"deuda_inicial_pagada_centavos"`
		Movs   []struct {
			Tipo       string `json:"tipo"`
			Correccion *struct {
				Anterior int64 `json:"anterior_centavos"`
				Nueva    int64 `json:"nueva_centavos"`
			} `json:"correccion_deuda_inicial"`
		} `json:"movimientos"`
	}
	if err := json.Unmarshal(a.get(ruta+"/movimientos").quiere(t, http.StatusOK).cuerpo, &movs); err != nil {
		t.Fatal(err)
	}
	if movs.Pagada != 1_000_000 {
		t.Errorf("pagada = %d; quiero 1000000", movs.Pagada)
	}
	for _, m := range movs.Movs {
		if (m.Tipo == "AJUSTE") != (m.Correccion != nil) || (m.Correccion != nil && (m.Correccion.Anterior != 0 || m.Correccion.Nueva != 5_000_000)) {
			t.Errorf("movimiento = %+v", m)
		}
	}
}

// Si se corrige mientras se espera una transferencia, la espera sigue: la plata que llega se anota, lo que sobra queda a
// favor y la compra se factura entera.
func TestHTTP_DeudaInicialMientrasSeEsperaTransferencia(t *testing.T) {
	a, f := conTransferencias(t, true)
	a.svc.ConPIN(pinFijoHTTP{a.dueno})
	ruta := fmt.Sprintf("/api/clientes/%d/deuda-inicial", a.cliente)
	a.post(ruta, `{"anterior_centavos":0,"nueva_centavos":500000,"motivo":"x","clave_solicitud":"k1","pin":"1234"}`).quiere(t, http.StatusCreated)
	e := leerEsperaJSON(t, a.esperar("e-1", 1_300_000).quiere(t, http.StatusCreated))
	a.post(ruta, `{"anterior_centavos":500000,"nueva_centavos":0,"motivo":"x","clave_solicitud":"k2","pin":"1234"}`).quiere(t, http.StatusCreated)
	f.pagos = []contabilidaddominio.TransferenciaCC{{ID: 777, MontoCentavos: 1_300_000, Creado: apertura}}
	a.vuelta()
	a.post(a.transferencia(fmt.Sprintf("/%d/confirmar", e.Espera.ID)), `{"pago_mp_id":777}`).quiere(t, http.StatusCreated)
	for q, quiero := range map[string]int{
		`SELECT SUM(monto_centavos) FROM movimiento_cc`:                             -500_000,
		`SELECT SUM(monto_centavos) FROM imputacion_cc WHERE facturable = 1`:        800_000,
		`SELECT SUM(excedente_centavos) FROM cobro_cc_excedente`:                    500_000,
		`SELECT count(*) FROM movimiento_cc WHERE tipo = 'CARGO' AND facturado = 1`: 1,
	} {
		if n := a.contar(q); n != quiero {
			t.Errorf("%s = %d; quiero %d", q, n, quiero)
		}
	}
}
