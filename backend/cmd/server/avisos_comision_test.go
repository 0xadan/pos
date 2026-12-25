// RF-22 RF-75 RN-26 CP-92 (T-NUE-132): «Hoy» avisa que Mercado Pago cobra otra comisión; el Cierre Z no.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

func TestAvisosComision(t *testing.T) {
	c := arrancarOperador(t)
	debe := func(quiero int, metodo, ruta string, cuerpo any) []byte {
		t.Helper()
		s, b := c.pedir(metodo, ruta, cuerpo, c.origin)
		if s != quiero {
			t.Fatalf("%s %s = %d %s; quiero %d", metodo, ruta, s, b, quiero)
		}
		return b
	}
	debe(http.StatusCreated, "POST", "/api/cuits", map[string]any{"cuit": "20123456786", "razon_social": "Almacén", "pin": pinBueno})
	debe(http.StatusCreated, "POST", "/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL", "nombre": "Almacén MP", "admite_qr": true, "pin": pinBueno})
	b := abrirBase(t, c.dir)
	for i := range 10 {
		ahora := db.Fecha(time.Now().Add(-time.Hour))
		if _, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO comision_informada
			(cuenta_cobro_id, id_externo, medio, monto_centavos, comision_centavos, fecha_pago, created_at)
			SELECT id, ?, 'QR', 1000000, 12000, ?, ? FROM cuenta_cobro`, fmt.Sprintf("mp:%d", i+1), ahora, ahora); err != nil {
			t.Fatal(err)
		}
	}
	const texto = "En QR te cobran 1,2 % y no tenés cargada la comisión. Cuenta Almacén MP."
	if a := debe(http.StatusOK, "GET", "/api/salud/avisos", nil); !contiene(a, `"COMISION_DISTINTA"`) || !contiene(a, texto) {
		t.Errorf("falta el aviso: %s", a)
	}
	debe(http.StatusCreated, "POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo))
	if z := debe(http.StatusOK, "POST", "/api/caja/turno/cierre-z/previa", map[string]any{"contado_efectivo_centavos": 0}); contiene(z, `COMISION_DISTINTA`) {
		t.Errorf("el aviso no va en el Cierre Z: %s", z)
	}
	var cuentas struct {
		Cuentas []struct {
			ID int64 `json:"id"`
		} `json:"cuentas"`
	}
	if err := json.Unmarshal(debe(http.StatusOK, "GET", "/api/cuentas-cobro", nil), &cuentas); err != nil || len(cuentas.Cuentas) != 1 {
		t.Fatalf("cuentas = %+v, %v", cuentas, err)
	}
	// Es solo para el Dueño: con el Cajero operando no viaja, aunque la caja lea la misma ruta.
	c.cajeroEnCaja()
	if a := debe(http.StatusOK, "GET", "/api/salud/avisos", nil); contiene(a, `COMISION_DISTINTA`) || contiene(a, "te cobran") {
		t.Errorf("el Cajero no tiene que recibir el aviso: %s", a)
	}
	debe(http.StatusOK, "POST", "/api/operador", map[string]any{"usuario_id": 1, "pin": pinBueno}) // el Dueño
	if a := debe(http.StatusOK, "GET", "/api/salud/avisos", nil); !contiene(a, texto) {
		t.Errorf("al volver el Dueño, falta el aviso: %s", a)
	}
	debe(http.StatusCreated, "POST", fmt.Sprintf("/api/cuentas-cobro/%d/comisiones", cuentas.Cuentas[0].ID),
		map[string]any{"medio": "QR", "cuotas": nil, "comision_pb": 120, "pin": pinBueno})
	if a := debe(http.StatusOK, "GET", "/api/salud/avisos", nil); contiene(a, `"COMISION_DISTINTA"`) {
		t.Errorf("con la comisión cargada se va: %s", a)
	}
}
