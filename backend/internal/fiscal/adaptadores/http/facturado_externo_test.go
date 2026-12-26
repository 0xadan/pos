// RF-11 RN-02 RN-21 (T-NUE-102): API de lo facturado fuera del sistema y su suma al tope.
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
)

func TestFacturadoExterno_HTTP(t *testing.T) {
	a := nuevaAPI(t)
	a.ConCertificado(fiscaltest.CuitA)
	a.SQL(`UPDATE cuit_monotributo SET categoria = 'C' WHERE cuit = ?`, fiscaltest.CuitA)
	pin := string(fiscaltest.PIN)
	a.post("/api/fiscal/topes", cuerpoTope("C", 1_000_000_000, "2000-01-01", pin)).quiere(t, http.StatusCreated)
	var lista struct {
		Ventana struct {
			Desde string `json:"desde_mes"`
			Hasta string `json:"hasta_mes"`
		} `json:"ventana"`
		Meses []struct {
			Mes    string `json:"mes"`
			Monto  int64  `json:"monto_centavos"`
			Cuenta bool   `json:"cuenta"`
		} `json:"meses"`
		Total int64 `json:"total_en_ventana_centavos"`
	}
	var tope struct {
		Cuits []struct {
			CUIT      string `json:"cuit"`
			Facturado int64  `json:"facturado_centavos"`
			Sistema   int64  `json:"facturado_sistema_centavos"`
			Afuera    int64  `json:"facturado_afuera_centavos"`
		} `json:"cuits"`
		Aclaracion string `json:"aclaracion"`
	}
	leerTope := func() {
		if err := json.Unmarshal(a.get("/api/fiscal/tope").quiere(t, http.StatusOK).cuerpo, &tope); err != nil || len(tope.Cuits) == 0 {
			t.Fatalf("tope: %v", err)
		}
	}
	leerTope()
	cuit := tope.Cuits[0].CUIT
	base := tope.Cuits[0].Facturado
	ruta := "/api/fiscal/cuits/" + cuit + "/facturado-externo"
	leer := func() {
		if err := json.Unmarshal(a.get(ruta).quiere(t, http.StatusOK).cuerpo, &lista); err != nil {
			t.Fatal(err)
		}
	}
	cambios := func() int {
		return a.Contar(`SELECT count(*) FROM log_auditoria WHERE entidad = 'facturado_externo' AND autorizado_por IS NOT NULL`)
	}
	leer()
	mes, viejo := lista.Ventana.Hasta, "2001-01"
	cuerpo := func(monto int64, p string) string { return fmt.Sprintf(`{"monto_centavos":%d,"pin":%q}`, monto, p) }

	for nombre, c := range map[string]struct {
		mes, cuerpo string
		estado      int
	}{
		"sin PIN":      {mes, cuerpo(100, ""), http.StatusConflict},
		"PIN malo":     {mes, cuerpo(100, "0000"), http.StatusForbidden},
		"mes futuro":   {"2999-01", cuerpo(100, pin), http.StatusBadRequest},
		"mes raro":     {"2026-13", cuerpo(100, pin), http.StatusBadRequest},
		"monto cero":   {mes, cuerpo(0, pin), http.StatusBadRequest},
		"monto enorme": {mes, cuerpo(100_000_000_001, pin), http.StatusBadRequest},
	} {
		if r := a.put(ruta+"/"+c.mes, c.cuerpo); r.codigo != c.estado {
			t.Errorf("%s: %d %s; quiero %d", nombre, r.codigo, r.cuerpo, c.estado)
		}
	}
	a.put("/api/fiscal/cuits/20999999999/facturado-externo/"+mes, cuerpo(100, pin)).quiere(t, http.StatusNotFound)
	if cambios() != 0 {
		t.Fatal("un rechazo no escribe ni audita")
	}

	a.put(ruta+"/"+mes, cuerpo(5_000_000, pin)).quiere(t, http.StatusOK)
	a.put(ruta+"/"+mes, cuerpo(7_000_000, pin)).quiere(t, http.StatusOK)
	a.put(ruta+"/"+mes, cuerpo(7_000_000, pin)).quiere(t, http.StatusOK)
	a.put(ruta+"/"+viejo, cuerpo(9_000_000, pin)).quiere(t, http.StatusOK)
	if n := cambios(); n != 3 { // alta, cambio y el viejo; repetir el mismo monto no audita
		t.Errorf("auditorías = %d; quiero 3", n)
	}
	leer()
	if len(lista.Meses) != 2 || lista.Total != 7_000_000 || !lista.Meses[0].Cuenta || lista.Meses[1].Cuenta {
		t.Errorf("lista = %+v", lista)
	}
	leerTope()
	if c := tope.Cuits[0]; c.Afuera != 7_000_000 || c.Sistema != base || c.Facturado != base+7_000_000 {
		t.Errorf("tope = %+v (base %d)", c, base)
	}

	a.post(ruta+"/"+mes+"/borrar", `{"pin":""}`).quiere(t, http.StatusConflict)
	a.post(ruta+"/"+mes+"/borrar", fmt.Sprintf(`{"pin":%q}`, pin)).quiere(t, http.StatusOK)
	a.post(ruta+"/"+mes+"/borrar", fmt.Sprintf(`{"pin":%q}`, pin)).quiere(t, http.StatusNotFound)
	leerTope()
	if c := tope.Cuits[0]; c.Afuera != 0 || c.Facturado != base {
		t.Errorf("tope tras borrar = %+v", c)
	}
}

// RN-02 RN-21 (D10): «No facturé nada afuera» pide PIN, queda guardado por CUIT y auditado una sola vez.
func TestSinFacturadoExterno_HTTP(t *testing.T) {
	a := nuevaAPI(t)
	a.ConCertificado(fiscaltest.CuitA)
	ruta := "/api/fiscal/cuits/" + fiscaltest.CuitA + "/facturado-externo/nada"
	marcados := func() int {
		return a.Contar(`SELECT count(*) FROM cuit_monotributo WHERE sin_facturado_externo = 1`)
	}
	auditados := func() int {
		return a.Contar(`SELECT count(*) FROM log_auditoria WHERE entidad = 'facturado_externo' AND autorizado_por IS NOT NULL
			AND json_extract(detalle_json, '$.accion') = 'facturado_externo_nada'`)
	}
	bien := fmt.Sprintf(`{"pin":%q}`, string(fiscaltest.PIN))
	a.post(ruta, `{"pin":""}`).quiere(t, http.StatusConflict)
	a.post(ruta, `{"pin":"0000"}`).quiere(t, http.StatusForbidden)
	a.post("/api/fiscal/cuits/20999999999/facturado-externo/nada", bien).quiere(t, http.StatusNotFound)
	if marcados() != 0 || auditados() != 0 {
		t.Fatal("un rechazo no escribe ni audita")
	}
	a.post(ruta, bien).quiere(t, http.StatusOK)
	a.post(ruta, bien).quiere(t, http.StatusOK)
	if marcados() != 1 || auditados() != 1 {
		t.Errorf("marcados = %d, auditados = %d; quiero 1 y 1", marcados(), auditados())
	}
}
