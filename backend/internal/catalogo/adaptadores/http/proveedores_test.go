// API de proveedores (plan T-PC1-05 b, "API": proveedores; RF-66). Alta,
// modificación con PUT completo (resolución 7), baja y reactivar por POST,
// CUIT con guiones que se devuelve sin ellos (resolución 6), 409
// nombre_repetido, 404 no_existe, 400 datos_invalidos. PRODUCTO.proveedor_id
// por la API (resolución 2). Precondición de HU-20 ('Distribuidora Sur').
// T-PC1-05 (b).
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// proveedor es el cuerpo completo de POST/PUT (los opcionales como null).
func proveedor(campos map[string]any) map[string]any {
	m := map[string]any{
		"nombre": "", "cuit": nil, "telefono": nil, "contacto": nil, "dias_visita": nil, "notas": nil,
	}
	for k, v := range campos {
		if _, ok := m[k]; !ok {
			panic("campo de proveedor desconocido en la prueba: " + k)
		}
		m[k] = v
	}
	return m
}

// sur es 'Distribuidora Sur' de HU-20.
func sur() map[string]any {
	return proveedor(map[string]any{
		"nombre": "Distribuidora Sur", "cuit": "30-71234567-1", "telefono": "011 4567-8900",
		"contacto": "Marcelo", "dias_visita": "martes y viernes",
	})
}

// HU-20 (precondición) RF-66: alta de 'Distribuidora Sur', lectura, lista,
// PUT completo, baja y reactivar.
func TestAPI_Proveedores_HU20(t *testing.T) {
	a := nuevaAPI(t, true)
	antes := a.contar("SELECT count(*) FROM log_auditoria")
	if l := a.pedir("GET", "/api/proveedores", nil).quiere(t, 200).lista(t); len(l) != 0 {
		t.Errorf("proveedores iniciales = %v; quiero ninguno", l)
	}
	p := a.pedir("POST", "/api/proveedores", sur()).quiere(t, http.StatusCreated).objeto(t)
	if p["nombre"] != "Distribuidora Sur" || p["cuit"] != "30712345671" || p["telefono"] != "011 4567-8900" ||
		p["contacto"] != "Marcelo" || p["dias_visita"] != "martes y viernes" || p["notas"] != nil ||
		p["activo"] != true || p["deleted_at"] != nil {
		t.Errorf("alta = %v", p)
	}
	for _, f := range []string{"created_at", "updated_at"} {
		if p[f] != "2026-11-30T12:00:00.000Z" && p[f] != "2026-11-30T12:00:00Z" {
			t.Errorf("%s = %v; quiero la hora del alta en UTC", f, p[f])
		}
	}
	ruta := fmt.Sprintf("/api/proveedores/%d", id(t, p))
	if g := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t); g["cuit"] != "30712345671" {
		t.Errorf("GET = %v", g)
	}

	a.reloj.Avanzar(time.Hour)
	c := sur()
	c["cuit"] = nil
	c["notas"] = "Pedidos hasta el lunes."
	m := a.pedir("PUT", ruta, c).quiere(t, 200).objeto(t)
	if m["cuit"] != nil || m["notas"] != "Pedidos hasta el lunes." || m["updated_at"] == p["updated_at"] {
		t.Errorf("PUT = %v", m)
	}

	if r := a.pedir("POST", ruta+"/baja", nil); r.codigo != http.StatusNoContent {
		t.Fatalf("baja = %d %s", r.codigo, r.cuerpo)
	}
	if g := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t); g["activo"] != false || g["deleted_at"] == nil {
		t.Errorf("después de la baja: %v", g)
	}
	if l := a.pedir("GET", "/api/proveedores", nil).quiere(t, 200).lista(t); len(l) != 0 {
		t.Errorf("activos = %v; quiero ninguno", l)
	}
	if l := a.pedir("GET", "/api/proveedores?incluir_bajas=true", nil).quiere(t, 200).lista(t); len(l) != 1 {
		t.Errorf("con bajas = %v; quiero 1", l)
	}
	if r := a.pedir("POST", ruta+"/reactivar", nil); r.codigo != http.StatusNoContent {
		t.Fatalf("reactivar = %d %s", r.codigo, r.cuerpo)
	}
	if g := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t); g["activo"] != true || g["deleted_at"] != nil {
		t.Errorf("después de reactivar: %v", g)
	}
	if r := a.pedir("DELETE", ruta, nil); r.codigo != http.StatusMethodNotAllowed {
		t.Errorf("DELETE de un proveedor = %d; quiero 405 (la baja es lógica)", r.codigo)
	}
	if n := a.contar("SELECT count(*) FROM log_auditoria"); n != antes {
		t.Errorf("auditorías %d → %d; el ABM de proveedores no se audita (criterio 19)", antes, n)
	}
}

// Plan "API", resoluciones 6, 7 y 9: errores de proveedores.
func TestAPI_Proveedores_Errores(t *testing.T) {
	a := nuevaAPI(t, true)
	p := a.pedir("POST", "/api/proveedores", sur()).quiere(t, 201).objeto(t)
	ruta := fmt.Sprintf("/api/proveedores/%d", id(t, p))

	a.pedir("POST", "/api/proveedores", proveedor(map[string]any{"nombre": "DISTRIBUIDORA SUR"})).
		quiereError(t, 409, "nombre_repetido")
	a.pedir("POST", "/api/proveedores", proveedor(map[string]any{"nombre": "Otra", "cuit": "30-71234567-2"})).
		quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/proveedores", proveedor(map[string]any{"nombre": ""})).quiereError(t, 400, "datos_invalidos")
	// Decisión del orquestador (parte b): el CUIT puede repetirse.
	a.pedir("POST", "/api/proveedores", proveedor(map[string]any{"nombre": "Sur sucursal Oeste", "cuit": "30712345671"})).
		quiere(t, 201)
	for campo := range proveedor(nil) {
		t.Run("sin "+campo, func(t *testing.T) {
			c := sur()
			c["nombre"] = "Lácteos del Oeste"
			delete(c, campo)
			a.pedir("POST", "/api/proveedores", c).quiereError(t, 400, "datos_invalidos")
			c = sur()
			delete(c, campo)
			a.pedir("PUT", ruta, c).quiereError(t, 400, "datos_invalidos")
		})
	}
	extra := sur()
	extra["activo"] = false
	a.pedir("PUT", ruta, extra).quiereError(t, 400, "datos_invalidos")

	otro := a.pedir("POST", "/api/proveedores", proveedor(map[string]any{"nombre": "Ñandú Lácteos"})).quiere(t, 201).objeto(t)
	a.pedir("PUT", fmt.Sprintf("/api/proveedores/%d", id(t, otro)), proveedor(map[string]any{"nombre": "distribuidora sur"})).
		quiereError(t, 409, "nombre_repetido")

	a.pedir("GET", "/api/proveedores/99999", nil).quiereError(t, 404, "no_existe")
	a.pedir("PUT", "/api/proveedores/99999", sur()).quiereError(t, 404, "no_existe")
	a.pedir("POST", "/api/proveedores/99999/baja", nil).quiereError(t, 404, "no_existe")
	a.pedir("POST", "/api/proveedores/99999/reactivar", nil).quiereError(t, 404, "no_existe")
	a.pedir("GET", "/api/proveedores?incluir_bajas=quizas", nil).quiereError(t, 400, "datos_invalidos")

	if g := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t); g["cuit"] != "30712345671" || g["nombre"] != "Distribuidora Sur" {
		t.Errorf("un pedido rechazado cambió el proveedor: %v", g)
	}
}

// 7.2 PRODUCTO.proveedor_id y resolución 2 por la API.
func TestAPI_ProductoConProveedor_Resolucion2(t *testing.T) {
	a := nuevaAPI(t, true)
	prov := id(t, a.pedir("POST", "/api/proveedores", sur()).quiere(t, 201).objeto(t))

	y := a.yerba("7790387000013")
	y["proveedor_id"] = prov
	p := a.pedir("POST", "/api/productos", y).quiere(t, 201).objeto(t)
	if num(t, p, "proveedor_id") != prov {
		t.Errorf("alta = %v; quiero proveedor_id %d", p, prov)
	}
	ruta := fmt.Sprintf("/api/productos/%d", id(t, p))
	if g := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t); num(t, g, "proveedor_id") != prov {
		t.Errorf("GET = %v", g)
	}
	// El PUT completo exige proveedor_id (resolución 7).
	c := cuerpoDe(p)
	delete(c, "proveedor_id")
	a.pedir("PUT", ruta, c).quiereError(t, 400, "datos_invalidos")

	if r := a.pedir("POST", fmt.Sprintf("/api/proveedores/%d/baja", prov), nil); r.codigo != http.StatusNoContent {
		t.Fatalf("baja del proveedor con productos = %d %s; quiero 204", r.codigo, r.cuerpo)
	}
	c = cuerpoDe(p)
	c["nombre"] = "Yerba Playadito suave 1 kg"
	a.pedir("PUT", ruta, c).quiere(t, 200) // mismo proveedor: anda

	otra := a.yerba("7790040000015")
	otra["nombre"] = "Tostadas Riera"
	otra["proveedor_id"] = prov
	r := a.pedir("POST", "/api/productos", otra)
	r.quiereError(t, 409, "padre_inactivo")
	if m := r.objeto(t)["error"].(map[string]any)["mensaje"]; m != "El proveedor está dado de baja." {
		t.Errorf("mensaje = %v; quiero «El proveedor está dado de baja.»", m)
	}
	otra["proveedor_id"] = 99999
	a.pedir("POST", "/api/productos", otra).quiereError(t, 400, "datos_invalidos")
	otra["proveedor_id"] = nil
	if g := a.pedir("POST", "/api/productos", otra).quiere(t, 201).objeto(t); g["proveedor_id"] != nil {
		t.Errorf("sin proveedor = %v", g)
	}
}

// RF-92 CP-75 (T-PC6-20): preferencia de impuestos en la API de proveedores.
func TestAPIProveedorImpuestos(t *testing.T) {
	a := nuevaAPI(t, true)

	// Alta sin campos: valores por defecto en la salida (clientes de hoy).
	p := a.pedir("POST", "/api/proveedores", sur()).quiere(t, http.StatusCreated).objeto(t)
	if p["costo_sin_impuestos"] != false || num(t, p, "iva_pb") != 2100 || num(t, p, "otros_impuestos_pb") != 0 {
		t.Errorf("alta sin campos = %v; quiero (false, 2100, 0)", p)
	}
	ruta := fmt.Sprintf("/api/proveedores/%d", id(t, p))
	imp := ruta + "/impuestos"

	// PUT .../impuestos y después GET precarga.
	r := a.pedir("PUT", imp, map[string]any{"costo_sin_impuestos": true, "iva_pb": 1050, "otros_impuestos_pb": 300}).
		quiere(t, 200).objeto(t)
	if r["costo_sin_impuestos"] != true || num(t, r, "iva_pb") != 1050 || num(t, r, "otros_impuestos_pb") != 300 || r["nombre"] != "Distribuidora Sur" {
		t.Errorf("PUT impuestos = %v; quiero el proveedor completo con (true, 1050, 300)", r)
	}
	quieroPref := func(m map[string]any) {
		t.Helper()
		if m["costo_sin_impuestos"] != true || num(t, m, "iva_pb") != 1050 || num(t, m, "otros_impuestos_pb") != 300 {
			t.Errorf("preferencia = %v; quiero (true, 1050, 300)", m)
		}
	}
	quieroPref(a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t))
	l := a.pedir("GET", "/api/proveedores", nil).quiere(t, 200).lista(t)
	if len(l) != 1 {
		t.Fatalf("lista = %v", l)
	}
	quieroPref(l[0])

	// El PUT de hoy (sin los campos) sigue andando y conserva la preferencia.
	c := sur()
	c["notas"] = "Pedidos hasta el lunes."
	m := a.pedir("PUT", ruta, c).quiere(t, 200).objeto(t)
	if m["notas"] != "Pedidos hasta el lunes." {
		t.Errorf("PUT de hoy = %v", m)
	}
	quieroPref(m)

	// PUT /api/proveedores/{id} con los tres campos los cambia; POST también los acepta.
	c["costo_sin_impuestos"], c["iva_pb"], c["otros_impuestos_pb"] = false, 0, 0
	m = a.pedir("PUT", ruta, c).quiere(t, 200).objeto(t)
	if m["costo_sin_impuestos"] != false || num(t, m, "iva_pb") != 0 {
		t.Errorf("PUT con campos = %v", m)
	}
	n := proveedor(map[string]any{"nombre": "Mayorista Norte"})
	n["costo_sin_impuestos"], n["iva_pb"], n["otros_impuestos_pb"] = true, 2100, 300
	alta := a.pedir("POST", "/api/proveedores", n).quiere(t, http.StatusCreated).objeto(t)
	if alta["costo_sin_impuestos"] != true || num(t, alta, "otros_impuestos_pb") != 300 {
		t.Errorf("POST con campos = %v", alta)
	}

	// Solo uno o dos de los tres → 400.
	for nombre, extra := range map[string]map[string]any{
		"solo iva_pb": {"iva_pb": 2100},
		"solo costo":  {"costo_sin_impuestos": true},
		"dos de tres": {"costo_sin_impuestos": true, "iva_pb": 2100},
	} {
		t.Run("PUT "+nombre, func(t *testing.T) {
			cuerpo := sur()
			for k, v := range extra {
				cuerpo[k] = v
			}
			a.pedir("PUT", ruta, cuerpo).quiereMensaje(t, "Mandá los tres datos de impuestos juntos.")
			a.pedir("POST", "/api/proveedores", cuerpo).quiereError(t, http.StatusBadRequest, "datos_invalidos")
		})
	}
	// Valores inválidos en PUT/POST y en .../impuestos.
	malo := sur()
	malo["nombre"] = "Otro"
	malo["costo_sin_impuestos"], malo["iva_pb"], malo["otros_impuestos_pb"] = true, 2700, 0
	a.pedir("POST", "/api/proveedores", malo).quiereMensaje(t, "El IVA tiene que ser 21 %, 10,5 % o sin IVA.")
	malo["iva_pb"], malo["otros_impuestos_pb"] = 2100, 10001
	a.pedir("PUT", ruta, malo).quiereMensaje(t, "Los otros impuestos van de 0 a 100 %.")
	a.pedir("PUT", imp, map[string]any{"costo_sin_impuestos": true, "iva_pb": 2700, "otros_impuestos_pb": 0}).
		quiereMensaje(t, "El IVA tiene que ser 21 %, 10,5 % o sin IVA.")
	a.pedir("PUT", imp, map[string]any{"costo_sin_impuestos": true, "iva_pb": 2100, "otros_impuestos_pb": 10001}).
		quiereMensaje(t, "Los otros impuestos van de 0 a 100 %.")
	// Los tres son obligatorios en .../impuestos; ni de más ni nulos.
	for nombre, cuerpo := range map[string]any{
		"falta uno":    map[string]any{"iva_pb": 2100, "otros_impuestos_pb": 0},
		"campo de más": map[string]any{"costo_sin_impuestos": true, "iva_pb": 2100, "otros_impuestos_pb": 0, "x": 1},
		"nulo":         map[string]any{"costo_sin_impuestos": nil, "iva_pb": 2100, "otros_impuestos_pb": 0},
		"decimal":      map[string]any{"costo_sin_impuestos": true, "iva_pb": 10.5, "otros_impuestos_pb": 0},
	} {
		t.Run("impuestos "+nombre, func(t *testing.T) {
			a.pedir("PUT", imp, cuerpo).quiereError(t, http.StatusBadRequest, "datos_invalidos")
		})
	}
	// Proveedor inexistente.
	a.pedir("PUT", "/api/proveedores/99999/impuestos", map[string]any{"costo_sin_impuestos": true, "iva_pb": 2100, "otros_impuestos_pb": 0}).
		quiereError(t, http.StatusNotFound, "no_existe")
	a.pedir("PUT", "/api/proveedores/cero/impuestos", map[string]any{"costo_sin_impuestos": true, "iva_pb": 2100, "otros_impuestos_pb": 0}).
		quiereError(t, http.StatusBadRequest, "datos_invalidos")
	// Sin auditoría, igual que el PUT de proveedor.
	if n := a.contar("SELECT count(*) FROM log_auditoria"); n != 0 {
		t.Errorf("auditoría = %d; quiero 0 (igual que PUT /api/proveedores/{id})", n)
	}
}

// RF-92, cambio 5: los clientes que leen el GET (pago a proveedor `Y`, asistente)
// siguen decodificando; un DTO con solo los campos de hoy ignora los tres nuevos.
func TestAPIProveedor_ClientesDeHoyAceptanCamposNuevos(t *testing.T) {
	a := nuevaAPI(t, true)
	a.pedir("POST", "/api/proveedores", sur()).quiere(t, http.StatusCreated)
	r := a.pedir("GET", "/api/proveedores", nil).quiere(t, 200)

	var deHoy []struct {
		ID         int64   `json:"id"`
		Nombre     string  `json:"nombre"`
		CUIT       *string `json:"cuit"`
		Telefono   *string `json:"telefono"`
		Contacto   *string `json:"contacto"`
		DiasVisita *string `json:"dias_visita"`
		Notas      *string `json:"notas"`
		Activo     bool    `json:"activo"`
	}
	if err := json.Unmarshal(r.cuerpo, &deHoy); err != nil || len(deHoy) != 1 || deHoy[0].Nombre != "Distribuidora Sur" || !deHoy[0].Activo {
		t.Fatalf("DTO de hoy = %+v, %v", deHoy, err)
	}
	// Los tres campos nuevos están y con su tipo.
	var crudo []map[string]json.RawMessage
	if err := json.Unmarshal(r.cuerpo, &crudo); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"costo_sin_impuestos", "iva_pb", "otros_impuestos_pb"} {
		if _, ok := crudo[0][k]; !ok {
			t.Errorf("falta %q en el GET", k)
		}
	}
}
