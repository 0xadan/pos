// API de códigos de barras (plan T-PC1-05 b, "API": POST
// productos/{id}/codigos, PUT y DELETE codigos/{codigo}; RF-34). Cuerpo
// completo con los opcionales en null (resolución 7), importes enteros,
// 409 codigo_barra_repetido, 404 no_existe, 400 datos_invalidos (solo NORMAL,
// criterio 13; cambio de tipo con códigos, resolución 3), DELETE real (ADR
// 0007), precio de pack auditado sin historial (RN-21, resolución 11,
// decisión del Dueño parte b) y falta_dueno (resolución 1). T-PC1-05 (b).
package http_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/shared/operador"
)

// codigo es el cuerpo de POST productos/{id}/codigos.
func codigo(cod string, unidades int, precio any) map[string]any {
	return map[string]any{"codigo": cod, "unidades_por_pack": unidades, "precio_pack_centavos": precio}
}

// cambioCodigo es el cuerpo de PUT codigos/{codigo}.
func cambioCodigo(producto int64, unidades int, precio any) map[string]any {
	return map[string]any{"producto_id": producto, "unidades_por_pack": unidades, "precio_pack_centavos": precio}
}

func (a *api) contar(q string, args ...any) int {
	a.t.Helper()
	var n int
	if err := a.base.Lector().QueryRowContext(a.t.Context(), q, args...).Scan(&n); err != nil {
		a.t.Fatalf("%s: %v", q, err)
	}
	return n
}

// RF-34: alta, cambio de pack, movida y quita de códigos por la API.
func TestAPI_Codigos_RF34(t *testing.T) {
	a := nuevaAPI(t, true)
	y := id(t, a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201).objeto(t))
	otra := a.yerba("7790040000015")
	otra["nombre"] = "Tostadas Riera"
	o := id(t, a.pedir("POST", "/api/productos", otra).quiere(t, 201).objeto(t))
	rutaY := fmt.Sprintf("/api/productos/%d/codigos", y)

	c := a.pedir("POST", rutaY, codigo("7790387000013", 1, nil)).quiere(t, http.StatusCreated).objeto(t)
	if c["codigo"] != "7790387000013" || num(t, c, "producto_id") != y || num(t, c, "unidades_por_pack") != 1 ||
		c["precio_pack_centavos"] != nil {
		t.Errorf("alta de código = %v", c)
	}
	for _, f := range []string{"created_at", "updated_at"} {
		if c[f] != "2026-11-30T12:00:00.000Z" && c[f] != "2026-11-30T12:00:00Z" {
			t.Errorf("%s = %v; quiero la hora del alta en UTC", f, c[f])
		}
	}
	p := a.pedir("POST", rutaY, codigo("17790387000010", 6, 2_500_000)).quiere(t, 201).objeto(t)
	if num(t, p, "unidades_por_pack") != 6 || num(t, p, "precio_pack_centavos") != 2_500_000 {
		t.Errorf("alta del pack = %v", p)
	}

	a.reloj.Avanzar(time.Minute)
	m := a.pedir("PUT", "/api/codigos/17790387000010", cambioCodigo(y, 6, 2_600_000)).quiere(t, 200).objeto(t)
	if num(t, m, "precio_pack_centavos") != 2_600_000 || m["codigo"] != "17790387000010" {
		t.Errorf("PUT del pack = %v", m)
	}
	mv := a.pedir("PUT", "/api/codigos/7790387000013", cambioCodigo(o, 1, nil)).quiere(t, 200).objeto(t)
	if num(t, mv, "producto_id") != o {
		t.Errorf("mover = %v; quiero producto %d", mv, o)
	}
	if n := a.contar("SELECT count(*) FROM codigo_barra WHERE codigo = '7790387000013' AND producto_id = ?", o); n != 1 {
		t.Errorf("el código no quedó en el producto %d", o)
	}

	if r := a.pedir("DELETE", "/api/codigos/7790387000013", nil); r.codigo != http.StatusNoContent {
		t.Fatalf("DELETE = %d %s; quiero 204", r.codigo, r.cuerpo)
	}
	if n := a.contar("SELECT count(*) FROM codigo_barra WHERE codigo = '7790387000013'"); n != 0 {
		t.Error("el código sigue en la base; quiero DELETE real (ADR 0007)")
	}
	a.pedir("DELETE", "/api/codigos/7790387000013", nil).quiereError(t, 404, "no_existe")

	// RN-21: dos auditorías de pack (alta con precio y cambio), nada en el historial.
	if n := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PRECIO_PACK_CAMBIADO' AND entidad_id = ?", y); n != 2 {
		t.Errorf("auditorías PRECIO_PACK_CAMBIADO = %d; quiero 2", n)
	}
	if h := a.pedir("GET", fmt.Sprintf("/api/productos/%d/historial", y), nil).quiere(t, 200).lista(t); len(h) != 0 {
		t.Errorf("historial = %v; el precio de pack no va al historial", h)
	}
}

// RF-34 RN-21: el precio de un pack es un precio; el Cajero no lo pone, ni lo cambia, ni lo saca. Los códigos sin
// precio de pack sí los maneja.
func TestAPI_Codigos_PrecioPackSoloDueno(t *testing.T) {
	a := nuevaAPI(t, true)
	y := id(t, a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201).objeto(t))
	otra := a.yerba("7790040000015")
	otra["nombre"] = "Tostadas Riera"
	o := id(t, a.pedir("POST", "/api/productos", otra).quiere(t, 201).objeto(t))
	rutaY := fmt.Sprintf("/api/productos/%d/codigos", y)
	const pack = "/api/codigos/17790387000010"
	a.pedir("POST", rutaY, codigo("17790387000010", 6, 2_500_000)).quiere(t, 201)

	a.cajera()
	a.como(operador.RolCajero, false)
	a.pedir("POST", rutaY, codigo("7796666000021", 2, 100)).quiereError(t, 403, "sin_permiso")
	for nombre, cuerpo := range map[string]map[string]any{
		"otro precio":     cambioCodigo(y, 6, 100),
		"sin precio":      cambioCodigo(y, 6, nil),
		"más unidades":    cambioCodigo(y, 12, 2_500_000),
		"a otro artículo": cambioCodigo(o, 6, 2_500_000),
	} {
		t.Run(nombre, func(t *testing.T) {
			a.pedir("PUT", pack, cuerpo).quiereError(t, 403, "sin_permiso")
		})
	}
	a.pedir("DELETE", pack, nil).quiereError(t, 403, "sin_permiso")

	// Nada cambió: ni el pack, ni el código rechazado, ni la auditoría (queda solo la del alta del Dueño).
	if n := a.contar(`SELECT count(*) FROM codigo_barra WHERE codigo = '17790387000010' AND producto_id = ?
		AND unidades_por_pack = 6 AND precio_pack_centavos = 2500000`, y); n != 1 {
		t.Error("el pack cambió")
	}
	if n := a.contar("SELECT count(*) FROM codigo_barra WHERE codigo = '7796666000021'"); n != 0 {
		t.Error("se guardó el código rechazado")
	}
	if n := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PRECIO_PACK_CAMBIADO'"); n != 1 {
		t.Errorf("auditorías PRECIO_PACK_CAMBIADO = %d; quiero 1", n)
	}

	// Sin precio de pack, el Cajero sigue pudiendo agregar, cambiar y quitar códigos.
	a.pedir("POST", rutaY, codigo("7796666000021", 2, nil)).quiere(t, 201)
	a.pedir("PUT", "/api/codigos/7796666000021", cambioCodigo(o, 3, nil)).quiere(t, 200)
	if r := a.pedir("DELETE", "/api/codigos/7796666000021", nil); r.codigo != http.StatusNoContent {
		t.Errorf("DELETE sin precio = %d %s; quiero 204", r.codigo, r.cuerpo)
	}
}

// Plan "API" y criterios 12 y 13: errores de los códigos.
func TestAPI_Codigos_Errores(t *testing.T) {
	a := nuevaAPI(t, true)
	y := id(t, a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201).objeto(t))
	j := id(t, a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201).objeto(t))
	rutaY := fmt.Sprintf("/api/productos/%d/codigos", y)
	a.pedir("POST", rutaY, codigo("7790387000013", 1, nil)).quiere(t, 201)

	a.pedir("POST", rutaY, codigo("7790387000013", 1, nil)).quiereError(t, 409, "codigo_barra_repetido")
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", j), codigo("7790387000020", 1, nil)).
		quiereError(t, 400, "datos_invalidos") // criterio 13
	a.pedir("POST", "/api/productos/99999/codigos", codigo("7790387000020", 1, nil)).quiereError(t, 404, "no_existe")
	a.pedir("POST", "/api/productos/abc/codigos", codigo("7790387000020", 1, nil)).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", rutaY, codigo("05", 1, nil)).quiereError(t, 400, "datos_invalidos")              // resolución 5
	a.pedir("POST", rutaY, codigo("7790387000020", 1, 45000)).quiereError(t, 400, "datos_invalidos") // criterio 13
	a.pedir("POST", rutaY, codigo("7790387000020", 0, nil)).quiereError(t, 400, "datos_invalidos")

	// Cuerpo completo (resolución 7), sin campos de más ni decimales.
	for _, falta := range []string{"codigo", "unidades_por_pack", "precio_pack_centavos"} {
		c := codigo("7790387000020", 1, nil)
		delete(c, falta)
		a.pedir("POST", rutaY, c).quiereError(t, 400, "datos_invalidos")
	}
	extra := codigo("7790387000020", 1, nil)
	extra["producto_id"] = y
	a.pedir("POST", rutaY, extra).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", rutaY, `{"codigo":"17790387000010","unidades_por_pack":6,"precio_pack_centavos":25000.5}`).
		quiereError(t, 400, "datos_invalidos")

	a.pedir("PUT", "/api/codigos/7799999999994", cambioCodigo(y, 1, nil)).quiereError(t, 404, "no_existe")
	a.pedir("PUT", "/api/codigos/7790387000013", cambioCodigo(j, 1, nil)).quiereError(t, 400, "datos_invalidos")
	a.pedir("PUT", "/api/codigos/7790387000013", cambioCodigo(99999, 1, nil)).quiereError(t, 400, "datos_invalidos")
	sinPrecio := cambioCodigo(y, 1, nil)
	delete(sinPrecio, "precio_pack_centavos")
	a.pedir("PUT", "/api/codigos/7790387000013", sinPrecio).quiereError(t, 400, "datos_invalidos")
	if r := a.pedir("PUT", "/api/codigos/abc", cambioCodigo(y, 1, nil)); r.codigo != 400 && r.codigo != 404 {
		t.Errorf("PUT /api/codigos/abc = %d; quiero 400 o 404", r.codigo)
	}

	if n := a.contar("SELECT count(*) FROM codigo_barra"); n != 1 {
		t.Errorf("codigo_barra = %d filas; quiero solo la primera", n)
	}
	if n := a.contar("SELECT count(*) FROM codigo_barra WHERE codigo = '7790387000013' AND producto_id = ? AND unidades_por_pack = 1", y); n != 1 {
		t.Error("un pedido rechazado cambió el código")
	}
}

// Decisión del Dueño (parte b): no se agrega ni se mueve un código hacia un
// producto dado de baja (409 padre_inactivo); quitar o mover un código con
// precio de pack deja PRECIO_PACK_CAMBIADO (origen: precio→null; destino:
// null→precio).
func TestAPI_Codigos_ProductoDeBajaYAuditoria(t *testing.T) {
	a := nuevaAPI(t, true)
	y := id(t, a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201).objeto(t))
	otra := a.yerba("7790040000015")
	otra["nombre"] = "Tostadas Riera"
	b := id(t, a.pedir("POST", "/api/productos", otra).quiere(t, 201).objeto(t))
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", y), codigo("17790387000010", 6, 2_500_000)).quiere(t, 201)
	if r := a.pedir("POST", fmt.Sprintf("/api/productos/%d/baja", b), nil); r.codigo != http.StatusNoContent {
		t.Fatalf("baja = %d", r.codigo)
	}
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", b), codigo("7790040000015", 1, nil)).quiereError(t, 409, "padre_inactivo")
	a.pedir("PUT", "/api/codigos/17790387000010", cambioCodigo(b, 6, 2_500_000)).quiereError(t, 409, "padre_inactivo")

	if r := a.pedir("POST", fmt.Sprintf("/api/productos/%d/reactivar", b), nil); r.codigo != http.StatusNoContent {
		t.Fatalf("reactivar = %d", r.codigo)
	}
	a.pedir("PUT", "/api/codigos/17790387000010", cambioCodigo(b, 6, 2_500_000)).quiere(t, 200)
	if r := a.pedir("DELETE", "/api/codigos/17790387000010", nil); r.codigo != http.StatusNoContent {
		t.Fatalf("DELETE = %d %s", r.codigo, r.cuerpo)
	}
	// Alta (y), mover (y→null, b null→precio) y quitar (b precio→null).
	if n := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PRECIO_PACK_CAMBIADO' AND entidad_id = ?", y); n != 2 {
		t.Errorf("auditorías de pack de la yerba = %d; quiero 2", n)
	}
	if n := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PRECIO_PACK_CAMBIADO' AND entidad_id = ?", b); n != 2 {
		t.Errorf("auditorías de pack de las tostadas = %d; quiero 2", n)
	}
}

// Resolución 1: sin PIN del Dueño, el precio de pack da 409 falta_dueno; un
// código sin precio se agrega igual.
func TestAPI_Codigos_FaltaDueno_Resolucion1(t *testing.T) {
	a := armarAPI(t, true) // Dueño sin PIN, como el primer arranque
	y := id(t, a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201).objeto(t))
	ruta := fmt.Sprintf("/api/productos/%d/codigos", y)
	a.pedir("POST", ruta, codigo("17790387000010", 6, 2_500_000)).quiereError(t, 409, "falta_dueno")
	a.pedir("POST", ruta, codigo("17790387000010", 6, nil)).quiere(t, 201)
	a.pedir("PUT", "/api/codigos/17790387000010", cambioCodigo(y, 6, 2_500_000)).quiereError(t, 409, "falta_dueno")
	// Quitar un código con precio también pide Dueño (decisión del Dueño, parte b).
	if _, err := a.base.Escritor().ExecContext(t.Context(),
		"UPDATE codigo_barra SET precio_pack_centavos = 2500000 WHERE codigo = '17790387000010'"); err != nil {
		t.Fatal(err)
	}
	a.pedir("DELETE", "/api/codigos/17790387000010", nil).quiereError(t, 409, "falta_dueno")
}

// Resolución 3: el PUT de un NORMAL con códigos a otro tipo da 400; sin
// códigos anda.
func TestAPI_CambioDeTipoConCodigos_Resolucion3(t *testing.T) {
	a := nuevaAPI(t, true)
	p := a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201).objeto(t)
	ruta := fmt.Sprintf("/api/productos/%d", id(t, p))
	a.pedir("POST", ruta+"/codigos", codigo("7790387000013", 1, nil)).quiere(t, 201)

	c := cuerpoDe(p)
	c["tipo"] = "PESABLE"
	c["plu"] = 102
	c["precio_venta_centavos"] = nil
	c["precio_kg_centavos"] = 900000
	a.pedir("PUT", ruta, c).quiereError(t, 400, "datos_invalidos")
	if g := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t); g["tipo"] != "NORMAL" {
		t.Errorf("el rechazo cambió el tipo: %v", g)
	}
	if r := a.pedir("DELETE", "/api/codigos/7790387000013", nil); r.codigo != http.StatusNoContent {
		t.Fatalf("DELETE = %d", r.codigo)
	}
	if g := a.pedir("PUT", ruta, c).quiere(t, 200).objeto(t); g["tipo"] != "PESABLE" {
		t.Errorf("sin códigos el cambio de tipo = %v", g)
	}
}
