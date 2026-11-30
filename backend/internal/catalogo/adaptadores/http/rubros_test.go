// API de rubros y categorías (RF-54 parte PC-1: solo ABM). Criterio 20,
// resoluciones 9 y 13, plan "API" (409 nombre_repetido, tiene_activos,
// padre_inactivo). T-PC1-05 (a).
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestAPI_Rubros_RF54(t *testing.T) {
	a := nuevaAPI(t, true)
	rs := a.pedir("GET", "/api/rubros", nil).quiere(t, 200).lista(t)
	if len(rs) != 4 {
		t.Errorf("rubros = %v; quiero 4", rs)
	}
	r := a.pedir("POST", "/api/rubros", map[string]any{"nombre": "Bebidas"}).quiere(t, http.StatusCreated).objeto(t)
	if r["nombre"] != "Bebidas" || r["activo"] != true || r["deleted_at"] != nil {
		t.Errorf("alta de rubro = %v", r)
	}
	ruta := fmt.Sprintf("/api/rubros/%d", id(t, r))
	a.pedir("GET", ruta, nil).quiere(t, 200)
	a.pedir("POST", "/api/rubros", map[string]any{"nombre": "VERDULERÍA"}).quiereError(t, 409, "nombre_repetido")
	a.pedir("POST", "/api/rubros", map[string]any{"nombre": ""}).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/rubros", map[string]any{"nombre": "X", "activo": false}).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/rubros", map[string]any{}).quiereError(t, 400, "datos_invalidos")

	m := a.pedir("PUT", ruta, map[string]any{"nombre": "Bebidas y gaseosas"}).quiere(t, 200).objeto(t)
	if m["nombre"] != "Bebidas y gaseosas" {
		t.Errorf("PUT rubro = %v", m)
	}
	a.pedir("PUT", ruta, map[string]any{"nombre": "Almacén"}).quiereError(t, 409, "nombre_repetido")
	a.pedir("PUT", "/api/rubros/99999", map[string]any{"nombre": "X"}).quiereError(t, 404, "no_existe")
	a.pedir("GET", "/api/rubros/99999", nil).quiereError(t, 404, "no_existe")

	// Baja con hijos activos: 409; sin hijos: anda y sale de la lista.
	var almacen int64
	for _, x := range rs {
		if x["nombre"] == "Almacén" {
			almacen = id(t, x)
		}
	}
	a.pedir("POST", fmt.Sprintf("/api/rubros/%d/baja", almacen), nil).quiereError(t, 409, "tiene_activos")
	if r := a.pedir("POST", ruta+"/baja", nil); r.codigo != 200 && r.codigo != 204 {
		t.Fatalf("baja = %d %s", r.codigo, r.cuerpo)
	}
	if l := a.pedir("GET", "/api/rubros", nil).quiere(t, 200).lista(t); len(l) != 4 {
		t.Errorf("rubros sin bajas = %d; quiero 4", len(l))
	}
	if l := a.pedir("GET", "/api/rubros?incluir_bajas=true", nil).quiere(t, 200).lista(t); len(l) != 5 {
		t.Errorf("rubros con bajas = %d; quiero 5", len(l))
	}
	if r := a.pedir("POST", ruta+"/reactivar", nil); r.codigo != 200 && r.codigo != 204 {
		t.Fatalf("reactivar = %d %s", r.codigo, r.cuerpo)
	}
	a.pedir("POST", "/api/rubros/99999/baja", nil).quiereError(t, 404, "no_existe")
}

func TestAPI_Categorias_RF54(t *testing.T) {
	a := nuevaAPI(t, true)
	r := a.pedir("POST", "/api/rubros", map[string]any{"nombre": "Bebidas"}).quiere(t, 201).objeto(t)
	rid := id(t, r)
	c := a.pedir("POST", "/api/categorias", map[string]any{"rubro_id": rid, "nombre": "Gaseosas", "margen_objetivo_pb": 3500}).
		quiere(t, 201).objeto(t)
	if c["nombre"] != "Gaseosas" || num(t, c, "rubro_id") != rid || num(t, c, "margen_objetivo_pb") != 3500 || c["activo"] != true {
		t.Errorf("alta de categoría = %v", c)
	}
	cid := id(t, c)
	l := a.pedir("GET", fmt.Sprintf("/api/categorias?rubro_id=%d", rid), nil).quiere(t, 200).lista(t)
	if len(l) != 1 || id(t, l[0]) != cid {
		t.Errorf("categorias?rubro_id = %v", l)
	}
	if todas := a.pedir("GET", "/api/categorias", nil).quiere(t, 200).lista(t); len(todas) != 6 {
		t.Errorf("categorías = %d; quiero 5 iniciales + 1", len(todas))
	}
	a.pedir("GET", "/api/categorias?rubro_id=abc", nil).quiereError(t, 400, "datos_invalidos")

	a.pedir("POST", "/api/categorias", map[string]any{"rubro_id": rid, "nombre": "GASEOSAS", "margen_objetivo_pb": 0}).
		quiereError(t, 409, "nombre_repetido")
	a.pedir("POST", "/api/categorias", map[string]any{"rubro_id": rid, "nombre": "Aguas", "margen_objetivo_pb": 1_000_001}).
		quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/categorias", map[string]any{"rubro_id": rid, "nombre": "Aguas", "margen_objetivo_pb": 35.5}).
		quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/categorias", map[string]any{"rubro_id": rid, "nombre": "Aguas"}).
		quiereError(t, 400, "datos_invalidos") // resolución 7: falta un campo

	ruta := fmt.Sprintf("/api/categorias/%d", cid)
	m := a.pedir("PUT", ruta, map[string]any{"rubro_id": rid, "nombre": "Gaseosas", "margen_objetivo_pb": 4000}).quiere(t, 200).objeto(t)
	if num(t, m, "margen_objetivo_pb") != 4000 {
		t.Errorf("PUT categoría = %v", m)
	}
	a.pedir("GET", "/api/categorias/99999", nil).quiereError(t, 404, "no_existe")

	// Con un producto activo no se da de baja.
	y := a.yerba("7790895000997")
	y["nombre"] = "Agua mineral 2 l"
	y["categoria_id"] = cid
	p := a.pedir("POST", "/api/productos", y).quiere(t, 201).objeto(t)
	a.pedir("POST", ruta+"/baja", nil).quiereError(t, 409, "tiene_activos")
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/baja", id(t, p)), nil)
	if r := a.pedir("POST", ruta+"/baja", nil); r.codigo != 200 && r.codigo != 204 {
		t.Fatalf("baja de categoría = %d %s", r.codigo, r.cuerpo)
	}
	// Rubro de baja → reactivar la categoría da padre_inactivo.
	if r := a.pedir("POST", fmt.Sprintf("/api/rubros/%d/baja", rid), nil); r.codigo != 200 && r.codigo != 204 {
		t.Fatalf("baja de rubro = %d %s", r.codigo, r.cuerpo)
	}
	a.pedir("POST", ruta+"/reactivar", nil).quiereError(t, 409, "padre_inactivo")
}

// Revisión (a) hallazgo 7 (seguridad): el mensaje por un dato que sobra no
// devuelve la clave del cliente sin recortar.
func TestAPI_DatoQueSobraRecortado(t *testing.T) {
	a := nuevaAPI(t, true)
	clave := strings.Repeat("x", 5000)
	r := a.pedir("POST", "/api/rubros", `{"nombre":"Bebidas","`+clave+`":1}`)
	r.quiereError(t, 400, "datos_invalidos")
	var c struct {
		Error struct {
			Mensaje string `json:"mensaje"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.cuerpo, &c); err != nil {
		t.Fatal(err)
	}
	if n := utf8.RuneCountInString(c.Error.Mensaje); n > 80 {
		t.Errorf("mensaje de %d caracteres; quiero 80 o menos: %.100q…", n, c.Error.Mensaje)
	}
	// Una clave corta se sigue nombrando, para saber qué corregir.
	r = a.pedir("POST", "/api/rubros", map[string]any{"nombre": "X", "activo": false})
	if !strings.Contains(string(r.cuerpo), "activo") {
		t.Errorf("mensaje sin el nombre del dato corto: %s", r.cuerpo)
	}
}
