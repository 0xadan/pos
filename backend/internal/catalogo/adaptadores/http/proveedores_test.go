// API de proveedores (plan T-PC1-05 b, "API": proveedores; RF-66). Alta,
// modificación con PUT completo (resolución 7), baja y reactivar por POST,
// CUIT con guiones que se devuelve sin ellos (resolución 6), 409
// nombre_repetido, 404 no_existe, 400 datos_invalidos. PRODUCTO.proveedor_id
// por la API (resolución 2). Precondición de HU-20 ('Distribuidora Sur').
// T-PC1-05 (b).
package http_test

import (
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
