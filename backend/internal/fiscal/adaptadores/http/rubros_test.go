// RF-54 RN-11 RN-21 CP-28 @PC-3 (T-PC3-05, tanda 2b): rubros que puede facturar cada CUIT y condiciones IVA del receptor.
//
// Contrato fijado (JSON; errores {"error":{"codigo","mensaje"}}, como /api/fiscal/cuits):
//
//	GET /api/fiscal/cuits/{cuit}/rubros            -> 200 {"rubro_ids":[1,2]}  (ordenados; [] = sin configurar: factura todos, dec. 2)
//	PUT /api/fiscal/cuits/{cuit}/rubros {rubro_ids,pin} -> 200 {"rubro_ids":[...]}  (reemplaza la lista; con PIN y auditoría
//	       CONFIGURACION_CAMBIADA con detalle {"cuit","accion":"rubros_cuit","rubro_ids":[...]}, sin el PIN; un PUT sin cambios no audita)
//	       Errores: 409 pin_requerido, 403 pin_incorrecto, 400 rubros_vacios (lista vacía), 400 datos_invalidos (rubro que no existe
//	       o de baja), 404 no_existe (CUIT).
//	GET /api/fiscal/condiciones-iva                -> 200 {"condiciones":[{"id":5,"descripcion":"Consumidor Final"}]}
//	       persistidas o, si no hay, el respaldo {1,4,5,6}; nunca consulta a ARCA.
package http_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
)

const rutaRubros = "/api/fiscal/cuits/" + fiscaltest.CuitA + "/rubros"

func cuerpoRubros(pin string, ids ...int) string {
	b, _ := json.Marshal(map[string]any{"rubro_ids": ids, "pin": pin})
	return string(b)
}

func rubrosDe(t *testing.T, a *api) []int {
	t.Helper()
	var r struct {
		Ids *[]int `json:"rubro_ids"`
	}
	if err := json.Unmarshal(a.get(rutaRubros).quiere(t, http.StatusOK).cuerpo, &r); err != nil || r.Ids == nil {
		t.Fatalf("GET rubros: %v (rubro_ids debe venir, aunque sea [])", err)
	}
	return *r.Ids
}

func TestRubrosCUIT_PINyAuditoria(t *testing.T) {
	a := nuevaAPI(t)
	a.Sembrar(fiscaltest.CuitA, true)
	pin := string(fiscaltest.PIN)
	const almacen, fiambre = 1, 2

	a.hacer("GET", rutaRubros, "", true, nil).quiere(t, http.StatusUnauthorized)
	if r := rubrosDe(t, a); len(r) != 0 {
		t.Fatalf("rubros iniciales = %v; quiero [] (factura todos)", r)
	}
	audit := func() int {
		return a.Contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'`)
	}
	antes := audit()

	for nombre, c := range map[string]struct {
		cuerpo, codigo string
		estado         int
	}{
		"sin PIN":           {cuerpoRubros("", almacen), "pin_requerido", http.StatusConflict},
		"PIN malo":          {cuerpoRubros("0000", almacen), "pin_incorrecto", http.StatusForbidden},
		"lista vacía":       {cuerpoRubros(pin), "rubros_vacios", http.StatusBadRequest},
		"rubro inexistente": {cuerpoRubros(pin, almacen, 9999), "datos_invalidos", http.StatusBadRequest},
	} {
		if cod := a.put(rutaRubros, c.cuerpo).quiere(t, c.estado).codigoError(t); cod != c.codigo {
			t.Errorf("%s: código %s; quiero %s", nombre, cod, c.codigo)
		}
	}
	if r := rubrosDe(t, a); len(r) != 0 || audit() != antes {
		t.Fatalf("los rechazos guardaron %v o auditaron como cambio", r)
	}
	a.put("/api/fiscal/cuits/30711111116/rubros", cuerpoRubros(pin, almacen)).quiere(t, http.StatusNotFound)

	// Guarda (reemplaza) y audita una vez, sin el PIN.
	a.put(rutaRubros, cuerpoRubros(pin, fiambre, almacen)).quiere(t, http.StatusOK)
	if r := rubrosDe(t, a); !slices.Equal(r, []int{almacen, fiambre}) {
		t.Fatalf("rubros = %v; quiero [1 2]", r)
	}
	if n := audit(); n != antes+1 {
		t.Fatalf("auditorías de cambio = %d; quiero %d", n, antes+1)
	}
	var crudo string
	var autorizado bool
	if err := a.Base.Lector().QueryRowContext(a.Ctx, `SELECT detalle_json, autorizado_por IS NOT NULL FROM log_auditoria
		WHERE accion = 'CONFIGURACION_CAMBIADA' ORDER BY id DESC LIMIT 1`).Scan(&crudo, &autorizado); err != nil {
		t.Fatal(err)
	}
	if !autorizado || !strings.Contains(crudo, `"rubros_cuit"`) || !strings.Contains(crudo, fiscaltest.CuitA) || strings.Contains(crudo, pin) {
		t.Errorf("auditoría = %s (autorizado %v); quiero accion rubros_cuit, CUIT A, autorizada por el Dueño y sin PIN", crudo, autorizado)
	}

	// Sin cambios no audita; quitar uno sí (DELETE dentro del PUT).
	a.put(rutaRubros, cuerpoRubros(pin, almacen, fiambre)).quiere(t, http.StatusOK)
	if n := audit(); n != antes+1 {
		t.Errorf("un PUT sin cambios auditó: %d; quiero %d", n, antes+1)
	}
	a.put(rutaRubros, cuerpoRubros(pin, almacen)).quiere(t, http.StatusOK)
	if r := rubrosDe(t, a); !slices.Equal(r, []int{almacen}) || audit() != antes+2 {
		t.Errorf("tras quitar Fiambrería: rubros %v, auditorías %d; quiero [1] y %d", r, audit(), antes+2)
	}
	a.hacer("PUT", rutaRubros, cuerpoRubros(pin, almacen), false, map[string]string{"Origin": "http://evil.example"}).quiere(t, http.StatusForbidden)
}

// RN-11 dec. 8: la API de condiciones devuelve lo persistido o el respaldo, sin consultar a ARCA.
func TestCondicionesIVA_API(t *testing.T) {
	a := nuevaAPI(t)
	leer := func() []int {
		var r struct {
			Condiciones []struct {
				ID          int    `json:"id"`
				Descripcion string `json:"descripcion"`
			} `json:"condiciones"`
		}
		if err := json.Unmarshal(a.get("/api/fiscal/condiciones-iva").quiere(t, http.StatusOK).cuerpo, &r); err != nil {
			t.Fatal(err)
		}
		var ids []int
		for _, c := range r.Condiciones {
			if c.Descripcion == "" {
				t.Errorf("condición %d sin descripción", c.ID)
			}
			ids = append(ids, c.ID)
		}
		slices.Sort(ids)
		return ids
	}
	a.hacer("GET", "/api/fiscal/condiciones-iva", "", true, nil).quiere(t, http.StatusUnauthorized)
	if got := leer(); !slices.Equal(got, []int{1, 4, 5, 6}) {
		t.Fatalf("sin caché = %v; quiero el respaldo [1 4 5 6]", got)
	}
	a.SQL(`INSERT INTO arca_condicion_iva (id, descripcion, actualizado_at) VALUES
		(5, 'Consumidor Final', '2026-12-11T15:00:00.000Z'), (13, 'Monotributista Social', '2026-12-11T15:00:00.000Z')`)
	if got := leer(); !slices.Equal(got, []int{5, 13}) {
		t.Fatalf("con caché = %v; quiero [5 13]", got)
	}
	if a.WSAA.Llamadas() != 0 {
		t.Errorf("consultó a ARCA (%d llamadas WSAA)", a.WSAA.Llamadas())
	}
}
