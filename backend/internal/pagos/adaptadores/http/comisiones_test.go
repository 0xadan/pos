// RN-26, RF-07, RN-21: API de comisiones de cobro por cuenta (T-PC5-06).
//
//	GET  /api/cuentas-cobro/{id}/comisiones -> 200 {"vigentes":[...],"historial":[...]}
//	POST /api/cuentas-cobro/{id}/comisiones {"medio","cuotas","comision_pb","vigente_desde","pin"} -> 201
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
)

type comisionJSON struct {
	ID           int64  `json:"id"`
	Medio        string `json:"medio"`
	Cuotas       *int   `json:"cuotas"`
	ComisionPB   int64  `json:"comision_pb"`
	VigenteDesde string `json:"vigente_desde"`
}

func mensajeError(t *testing.T, r respuesta) string {
	t.Helper()
	var e struct {
		Error struct {
			Mensaje string `json:"mensaje"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.cuerpo, &e); err != nil {
		t.Fatal(err)
	}
	return e.Error.Mensaje
}

func TestComisiones_HTTP(t *testing.T) {
	a := nuevaAPIPagos(t)
	ruta, _ := cuentaDePrueba(a)
	url := ruta + "/comisiones"

	// GET vacío, sin PIN.
	var vacio struct {
		Vigentes, Historial []comisionJSON
	}
	if err := json.Unmarshal(a.get(url).quiere(t, http.StatusOK).cuerpo, &vacio); err != nil || len(vacio.Vigentes) != 0 || len(vacio.Historial) != 0 {
		t.Fatalf("GET inicial: %+v %v", vacio, err)
	}
	if !strings.Contains(string(a.get(url).cuerpo), `"vigentes":[]`) {
		t.Error("vigentes tiene que ser [] y no null")
	}

	// Alta con PIN: 201 y auditoría.
	r := a.post(url, fmt.Sprintf(`{"medio":"QR","cuotas":null,"comision_pb":99,"pin":%q}`, pinPrueba)).quiere(t, http.StatusCreated)
	var c comisionJSON
	if err := json.Unmarshal(r.cuerpo, &c); err != nil || c.Medio != "QR" || c.ComisionPB != 99 || c.Cuotas != nil {
		t.Fatalf("alta = %+v %v", c, err)
	}
	if n := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' AND detalle_json LIKE '%comision_pb_nueva%'"); n != 1 {
		t.Errorf("auditorías de comisión = %d; quiero 1", n)
	}

	// Primera fila de Tarjeta 3 cuotas retroactiva: vale.
	a.post(url, fmt.Sprintf(`{"medio":"TARJETA","cuotas":3,"comision_pb":350,"vigente_desde":"2026-11-01","pin":%q}`, pinPrueba)).quiere(t, http.StatusCreated)
	// Segunda de la misma clave retroactiva: no.
	r = a.post(url, fmt.Sprintf(`{"medio":"TARJETA","cuotas":3,"comision_pb":400,"vigente_desde":"2026-11-15","pin":%q}`, pinPrueba)).quiere(t, http.StatusBadRequest)
	if got := mensajeError(t, r); got != "Ya hay una comisión cargada: la nueva rige desde hoy o más adelante." {
		t.Errorf("mensaje = %q", got)
	}
	// Segunda desde hoy (fechaRef = 2026-12-07): vale y cambia lo vigente.
	a.post(url, fmt.Sprintf(`{"medio":"TARJETA","cuotas":3,"comision_pb":400,"vigente_desde":"2026-12-07","pin":%q}`, pinPrueba)).quiere(t, http.StatusCreated)

	var lista struct {
		Vigentes  []comisionJSON `json:"vigentes"`
		Historial []comisionJSON `json:"historial"`
	}
	if err := json.Unmarshal(a.get(url).quiere(t, http.StatusOK).cuerpo, &lista); err != nil {
		t.Fatal(err)
	}
	if len(lista.Historial) != 3 || lista.Historial[0].ComisionPB != 400 {
		t.Errorf("historial (más nuevo primero) = %+v", lista.Historial)
	}
	if len(lista.Vigentes) != 2 {
		t.Fatalf("vigentes = %+v", lista.Vigentes)
	}
	for _, v := range lista.Vigentes {
		if v.Medio == "TARJETA" && v.ComisionPB != 400 {
			t.Errorf("Tarjeta vigente = %d; quiero 400", v.ComisionPB)
		}
	}

	// Validaciones.
	casos := []struct{ cuerpo, msg string }{
		{`{"medio":"EFECTIVO","comision_pb":1,"pin":"%s"}`, "Elegí Transferencia, QR o Tarjeta."},
		{`{"medio":"QR","cuotas":2,"comision_pb":1,"pin":"%s"}`, "Las cuotas solo van con Tarjeta."},
		{`{"medio":"TARJETA","cuotas":100,"comision_pb":1,"pin":"%s"}`, "Las cuotas van de 1 a 99."},
		{`{"medio":"QR","comision_pb":10001,"pin":"%s"}`, "La comisión va de 0 % a 100 %."},
		{`{"medio":"QR","comision_pb":10,"vigente_desde":"ayer","pin":"%s"}`, "Esa fecha no es válida."},
		{`{"medio":"QR","comision_pb":10,"vigente_desde":"2026-12-06","pin":"%s"}`, "Ya hay una comisión cargada: la nueva rige desde hoy o más adelante."},
	}
	for _, c := range casos {
		r := a.post(url, fmt.Sprintf(c.cuerpo, pinPrueba)).quiere(t, http.StatusBadRequest)
		if got := mensajeError(t, r); got != c.msg {
			t.Errorf("mensaje = %q; quiero %q", got, c.msg)
		}
	}

	// PIN: falta, mal formado, incorrecto. Nada se inserta.
	antes := a.contar("SELECT count(*) FROM comision_cobro")
	if got := a.post(url, `{"medio":"QR","comision_pb":10}`).quiere(t, http.StatusConflict).codigoError(t); got != "pin_requerido" {
		t.Errorf("sin PIN = %s", got)
	}
	a.post(url, `{"medio":"QR","comision_pb":10,"pin":"abc"}`).quiere(t, http.StatusBadRequest)
	a.post(url, `{"medio":"QR","comision_pb":10,"pin":"0000"}`).quiere(t, http.StatusForbidden)
	if n := a.contar("SELECT count(*) FROM comision_cobro"); n != antes {
		t.Errorf("filas = %d; quiero %d", n, antes)
	}

	// Cuenta inexistente y dada de baja.
	a.get("/api/cuentas-cobro/999/comisiones").quiere(t, http.StatusNotFound)
	a.post("/api/cuentas-cobro/999/comisiones", fmt.Sprintf(`{"medio":"QR","comision_pb":1,"pin":%q}`, pinPrueba)).quiere(t, http.StatusNotFound)
	a.post(ruta+"/baja", fmt.Sprintf(`{"pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	if got := a.post(url, fmt.Sprintf(`{"medio":"QR","comision_pb":1,"pin":%q}`, pinPrueba)).quiere(t, http.StatusConflict).codigoError(t); got != "cuenta_inactiva" {
		t.Errorf("cuenta de baja = %s", got)
	}
}

// CP-92, RN-26 (T-NUE-132): el GET trae lo que informa Mercado Pago por medio, y el POST de siempre lo apaga.
func TestComisiones_InformadasHTTP(t *testing.T) {
	a := nuevaAPIPagos(t)
	ruta, _ := cuentaDePrueba(a)
	url := ruta + "/comisiones"
	if !strings.Contains(string(a.get(url).quiere(t, http.StatusOK).cuerpo), `"informadas":[]`) {
		t.Error("informadas tiene que ser [] y no null")
	}
	a.post(url, fmt.Sprintf(`{"medio":"QR","comision_pb":80,"pin":%q}`, pinPrueba)).quiere(t, http.StatusCreated)
	for i := range 23 {
		if _, err := a.base.Escritor().ExecContext(t.Context(), `INSERT INTO comision_informada
			(cuenta_cobro_id, id_externo, medio, monto_centavos, comision_centavos, fecha_pago, created_at)
			SELECT id, ?, 'QR', 1000000, 12000, ?, ? FROM cuenta_cobro`,
			fmt.Sprintf("mp:%d", i+1), db.Fecha(fechaRef), db.Fecha(fechaRef)); err != nil {
			t.Fatal(err)
		}
	}
	var lista struct {
		Informadas []map[string]any `json:"informadas"`
	}
	if err := json.Unmarshal(a.get(url).quiere(t, http.StatusOK).cuerpo, &lista); err != nil || len(lista.Informadas) != 1 {
		t.Fatalf("informadas = %+v, %v", lista, err)
	}
	quiero := map[string]any{"medio": "QR", "cuotas": nil, "pagos": 23.0, "monto_centavos": 23_000_000.0, "comision_centavos": 276_000.0,
		"promedio_pb": 120.0, "cargada_pb": 80.0, "desde": db.Fecha(fechaRef), "avisar": true}
	if !reflect.DeepEqual(lista.Informadas[0], quiero) {
		t.Errorf("informada = %v; quiero %v", lista.Informadas[0], quiero)
	}
}
