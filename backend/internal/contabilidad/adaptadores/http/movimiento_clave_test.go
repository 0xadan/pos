// RF-50 RF-69 RN-22 CP-15 (T-NUE-111, M6, ADR 0019): clave_solicitud en POST /api/caja/movimientos.
// 201 movimiento nuevo · 200 la clave ya estaba con los mismos datos · 409 clave_repetida · 400 datos_invalidos.
package http_test

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestHTTP_Movimiento_RespuestaPerdidaNoRegistraDosVeces(t *testing.T) {
	a := nuevaAPICaja(t)
	turno := a.abrir(20_000_000)
	sur := a.proveedor("Distribuidora Sur", false)
	oeste := a.proveedor("Lácteos del Oeste", false)
	huella := func() [3]int {
		return [3]int{a.contar("SELECT count(*) FROM movimiento_caja"), a.contar("SELECT count(*) FROM outbox"),
			a.contar("SELECT count(*) FROM log_auditoria WHERE entidad = 'movimiento_caja'")}
	}
	for nombre, c := range map[string]struct {
		cuerpo string
		otros  []string
	}{
		"retiro": {`{"tipo":"RETIRO","monto_centavos":5000000,"clave_solicitud":"m-r"}`, []string{
			`{"tipo":"RETIRO","monto_centavos":5000001,"clave_solicitud":"m-r"}`,
			`{"tipo":"RETIRO","monto_centavos":5000000,"concepto":"Cambio","clave_solicitud":"m-r"}`,
			`{"tipo":"INGRESO","monto_centavos":5000000,"concepto":"Cambio","clave_solicitud":"m-r"}`,
			`{"tipo":"RETIRO","monto_centavos":0,"clave_solicitud":"m-r"}`,
		}},
		"ingreso": {`{"tipo":"INGRESO","monto_centavos":100000,"concepto":" Cambio ","clave_solicitud":"m-i"}`, []string{
			`{"tipo":"INGRESO","monto_centavos":100000,"concepto":"Aporte","clave_solicitud":"m-i"}`,
		}},
		"pago a proveedor": {fmt.Sprintf(`{"tipo":"PAGO_PROVEEDOR","monto_centavos":3000000,"proveedor_id":%d,"clave_solicitud":"m-p"}`, sur), []string{
			fmt.Sprintf(`{"tipo":"PAGO_PROVEEDOR","monto_centavos":3000000,"proveedor_id":%d,"clave_solicitud":"m-p"}`, oeste),
		}},
	} {
		t.Run(nombre, func(t *testing.T) {
			antes := huella()
			primero := decodificarMapa(t, a.post("/api/caja/movimientos", c.cuerpo).quiere(t, http.StatusCreated).cuerpo)
			despues := huella()
			if despues != [3]int{antes[0] + 1, antes[1] + 2, antes[2] + 1} {
				t.Fatalf("primer envío = %v; antes %v", despues, antes)
			}
			segundo := decodificarMapa(t, a.post("/api/caja/movimientos", c.cuerpo).quiere(t, http.StatusOK).cuerpo)
			if !reflect.DeepEqual(primero, segundo) {
				t.Errorf("reintento = %v\nquiero %v", segundo, primero)
			}
			for _, otro := range c.otros {
				a.post("/api/caja/movimientos", otro).quiereError(t, http.StatusConflict, "clave_repetida",
					"El movimiento anterior ya se registró, con otros datos. Si este es otro, registralo de nuevo.")
			}
			if h := huella(); h != despues {
				t.Errorf("filas (movimientos, cajón e impreso, auditoría) = %v; quiero %v", h, despues)
			}
		})
	}

	// Con el turno ya cerrado, el reintento sigue diciendo que se registró; uno nuevo no entra.
	if _, err := a.base.Escritor().ExecContext(t.Context(), `UPDATE caja_turno SET estado = 'CERRADO', cierre = apertura,
		esperado_efectivo_centavos = 0, contado_efectivo_centavos = 0, diferencia_centavos = 0 WHERE id = ?`, turno); err != nil {
		t.Fatal(err)
	}
	a.post("/api/caja/movimientos", `{"tipo":"RETIRO","monto_centavos":5000000,"clave_solicitud":"m-r"}`).quiere(t, http.StatusOK)
	a.post("/api/caja/movimientos", `{"tipo":"RETIRO","monto_centavos":5000000,"clave_solicitud":"m-2"}`).quiereError(t, http.StatusConflict, "sin_turno", msjSinTurno)
}

func TestHTTP_Movimiento_ExigeClave(t *testing.T) {
	a := nuevaAPICaja(t)
	a.abrir(2_000_000)
	for cuerpo, mensaje := range map[string]string{
		`{"tipo":"RETIRO","monto_centavos":100}`:                                                      "Falta la clave de la solicitud.",
		`{"tipo":"RETIRO","monto_centavos":100,"clave_solicitud":null}`:                               "Falta la clave de la solicitud.",
		`{"tipo":"RETIRO","monto_centavos":100,"clave_solicitud":" "}`:                                "La clave de la solicitud no es válida.",
		`{"tipo":"RETIRO","monto_centavos":100,"clave_solicitud":"` + strings.Repeat("x", 101) + `"}`: "La clave de la solicitud no es válida.",
	} {
		a.post("/api/caja/movimientos", cuerpo).quiereError(t, http.StatusBadRequest, "datos_invalidos", mensaje)
	}
	if n := a.contar("SELECT count(*) FROM movimiento_caja"); n != 0 {
		t.Errorf("movimientos = %d; quiero 0", n)
	}
}
