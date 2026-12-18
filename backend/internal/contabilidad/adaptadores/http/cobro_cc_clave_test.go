// RF-21 CP-29 CP-47 (T-PC6-15, ADR 0062): clave_solicitud en POST /api/clientes/{id}/pagos.
// 201 cobro nuevo · 200 la clave ya estaba con los mismos datos · 409 clave_repetida · 400 datos_invalidos.
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestHTTP_CobroCC_ClaveSolicitud(t *testing.T) {
	for nombre, armar := range map[string]func(a *apiDigital, monto int) string{
		"efectivo": func(_ *apiDigital, monto int) string {
			return fmt.Sprintf(`{"monto_centavos":%d,"efectivo_recibido_centavos":500000,"clave_solicitud":"clave-1"}`, monto)
		},
		"QR": func(a *apiDigital, monto int) string {
			return fmt.Sprintf(`{"monto_centavos":%d,"medio":"QR","cuenta_cobro_id":%d,"clave_solicitud":"clave-1"}`, monto, a.cuenta)
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			a := nuevaAPIDigital(t)
			var primero, segundo map[string]any
			if err := json.Unmarshal(a.post(a.pagos(), armar(a, 300_000)).quiere(t, http.StatusCreated).cuerpo, &primero); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(a.post(a.pagos(), armar(a, 300_000)).quiere(t, http.StatusOK).cuerpo, &segundo); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(primero, segundo) {
				t.Errorf("reintento = %v\nquiero %v", segundo, primero)
			}
			if cod := a.post(a.pagos(), armar(a, 300_001)).quiere(t, http.StatusConflict).codigoError(t); cod != "clave_repetida" {
				t.Errorf("otro monto = %s; quiero clave_repetida", cod)
			}
			if n := a.contar(`SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL`); n != 1 {
				t.Errorf("pagos = %d; quiero 1", n)
			}
		})
	}
}

func TestHTTP_CobroCC_ClaveVacia(t *testing.T) {
	a := nuevaAPIDigital(t)
	if cod := a.post(a.pagos(), `{"monto_centavos":300000,"clave_solicitud":" "}`).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
		t.Errorf("clave vacía = %s; quiero datos_invalidos", cod)
	}
	if n := a.contar(`SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL`); n != 0 {
		t.Errorf("pagos = %d; quiero 0", n)
	}
}

// H11 de la auditoría de PC-6 (ADR 0062 punto 7): la pantalla ya manda la clave, así que la API la exige.
func TestHTTP_CobroCC_SinClaveEs400(t *testing.T) {
	a := nuevaAPIDigital(t)
	for nombre, cuerpo := range map[string]string{
		"sin el campo": `{"monto_centavos":300000}`,
		"nula":         `{"monto_centavos":300000,"clave_solicitud":null}`,
	} {
		r := a.post(a.pagos(), cuerpo).quiere(t, http.StatusBadRequest)
		if cod := r.codigoError(t); cod != "datos_invalidos" {
			t.Errorf("%s: código = %s; quiero datos_invalidos", nombre, cod)
		}
		if !strings.Contains(string(r.cuerpo), "Falta la clave de la solicitud.") {
			t.Errorf("%s: mensaje = %s", nombre, r.cuerpo)
		}
	}
	if n := a.contar(`SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL`); n != 0 {
		t.Errorf("pagos = %d; quiero 0 (no se cobró nada)", n)
	}
	a.post(a.pagos(), `{"monto_centavos":300000,"clave_solicitud":"k-1"}`).quiere(t, http.StatusCreated)
}
