// RF-19, RN-05 @PC-6 (T-PC6-04, tanda 3): API del stock opcional del catálogo. Mux real con el permiso del
// Cajero (shared/permisos) y un operador fijo; SQLite en t.TempDir().
//
// Contrato que asumen estas pruebas (02-plan.md, «Contrato de la API»):
//
//	POST /api/productos/{id}/stock/ajuste  {clave_solicitud, stock_anterior_milesimas, stock_nuevo_milesimas, motivo}
//	  201 (nuevo) o 200 (clave repetida, mismo cuerpo): {movimiento_id, producto_id, stock_anterior_milesimas,
//	  stock_nuevo_milesimas, delta_milesimas, motivo, created_at}
//	  400 datos_invalidos | 403 sin_permiso (Cajero, por permisos) | 403 dueno_sin_verificar | 404 no_existe |
//	  409 padre_inactivo / stock_no_controlado / stock_cambio / solicitud_repetida
//	GET/POST/PUT /api/productos[/{id}]: suman controla_stock, controla_stock_efectivo, stock_milesimas (null si no es efectivo);
//	POST/PUT aceptan controla_stock opcional (boolean). GET/POST/PUT /api/categorias[/{id}]: controla_stock.
//	El global se toma de servicio.ConStockGlobal.
package http_test

import (
	"fmt"
	"strings"
	"testing"

	catalogohttp "pos/backend/internal/catalogo/adaptadores/http"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/permisos"
	"pos/backend/internal/shared/servidor"
)

// como arma el mux con ese operador (Dueño verificado, Dueño sin verificar o Cajero).
func (a *api) como(rol string, verificado bool) {
	a.t.Helper()
	mux := servidor.NuevoMux("v-prueba", catalogohttp.Rutas(a.svc))
	uid := a.dueno
	if rol == operador.RolCajero {
		uid = a.dueno + 1
	}
	a.mux = conCaja(permisos.Aplicar(usuariosFijos{operador.Operador{UsuarioID: uid, Rol: rol, DuenoVerificado: verificado}}, mux))
}

func (a *api) conGlobal(v bool) {
	a.svc.ConStockGlobal(func() bool { return v })
}

func ajuste(clave string, anterior, nuevo int64, motivo string) map[string]any {
	return map[string]any{"clave_solicitud": clave, "stock_anterior_milesimas": anterior, "stock_nuevo_milesimas": nuevo, "motivo": motivo}
}

func (r respuesta) contiene(t *testing.T, texto string) {
	t.Helper()
	if !strings.Contains(string(r.cuerpo), texto) {
		t.Errorf("cuerpo %s; quiero el mensaje %q", r.cuerpo, texto)
	}
}

// RF-19 @PC-6: forma exacta del ajuste, idempotencia por clave y todos los errores con sus mensajes.
func TestHTTP_AjusteStock_Contrato_RF19(t *testing.T) {
	a := nuevaAPI(t, true)
	a.conGlobal(true)
	a.como(operador.RolDueno, true)
	cuerpo := a.yerba("7790387000013")
	cuerpo["controla_stock"] = true
	pid := id(t, a.pedir("POST", "/api/productos", cuerpo).quiere(t, 201).objeto(t))
	ruta := fmt.Sprintf("/api/productos/%d/stock/ajuste", pid)

	m := a.pedir("POST", ruta, ajuste("k-1", 0, 12000, "Conteo de góndola")).quiere(t, 201).objeto(t)
	if num(t, m, "movimiento_id") <= 0 || num(t, m, "producto_id") != pid || num(t, m, "stock_anterior_milesimas") != 0 ||
		num(t, m, "stock_nuevo_milesimas") != 12000 || num(t, m, "delta_milesimas") != 12000 ||
		m["motivo"] != "Conteo de góndola" || m["created_at"] == nil {
		t.Errorf("ajuste = %v", m)
	}
	// Clave repetida: 200 con el mismo movimiento; otros datos: 409.
	r := a.pedir("POST", ruta, ajuste("k-1", 0, 12000, "Conteo de góndola")).quiere(t, 200).objeto(t)
	if num(t, r, "movimiento_id") != num(t, m, "movimiento_id") {
		t.Errorf("repetido = %v; quiero el mismo movimiento", r)
	}
	a.pedir("POST", ruta, ajuste("k-1", 0, 9000, "Otro")).quiereError(t, 409, "solicitud_repetida")
	a.pedir("POST", ruta, ajuste("k-1", 0, 9000, "Otro")).contiene(t, "Esa carga ya se hizo con otros datos. Actualizá la pantalla.")

	// El producto trae el saldo.
	g := a.pedir("GET", fmt.Sprintf("/api/productos/%d", pid), nil).quiere(t, 200).objeto(t)
	if g["controla_stock"] != true || g["controla_stock_efectivo"] != true || num(t, g, "stock_milesimas") != 12000 {
		t.Errorf("producto = %v", g)
	}

	for _, c := range []struct {
		nombre, mensaje string
		cuerpo          map[string]any
	}{
		{"sin clave", "Falta la clave de la solicitud.", ajuste("", 12000, 5000, "x")},
		{"sin motivo", "Escribí el motivo del ajuste.", ajuste("k-2", 12000, 5000, "  ")},
		{"motivo largo", "El motivo puede tener hasta 200 letras.", ajuste("k-3", 12000, 5000, strings.Repeat("a", 201))},
		{"fuera de rango", "Ese stock no es válido.", ajuste("k-4", 12000, 1_000_000_001, "x")},
		{"igual al actual", "El stock nuevo es igual al actual.", ajuste("k-5", 12000, 12000, "x")},
	} {
		r := a.pedir("POST", ruta, c.cuerpo)
		r.quiereError(t, 400, "datos_invalidos")
		r.contiene(t, c.mensaje)
	}
	a.pedir("POST", ruta, "{no es json").quiereError(t, 400, "datos_invalidos")

	r409 := a.pedir("POST", ruta, ajuste("k-6", 3000, 5000, "Conteo"))
	r409.quiereError(t, 409, "stock_cambio")
	r409.contiene(t, "El stock cambió mientras lo editabas. Revisalo y probá de nuevo.")

	a.pedir("POST", "/api/productos/99999/stock/ajuste", ajuste("k-7", 0, 1000, "x")).quiereError(t, 404, "no_existe")

	sin := id(t, a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201).objeto(t))
	rs := a.pedir("POST", fmt.Sprintf("/api/productos/%d/stock/ajuste", sin), ajuste("k-8", 0, 1000, "x"))
	rs.quiereError(t, 409, "stock_no_controlado")
	rs.contiene(t, "Este producto no controla stock. Activá el control primero.")

	a.pedir("POST", fmt.Sprintf("/api/productos/%d/baja", pid), nil).quiere(t, 204)
	rb := a.pedir("POST", ruta, ajuste("k-9", 12000, 1000, "x"))
	rb.quiereError(t, 409, "padre_inactivo")
	rb.contiene(t, "El producto está dado de baja.")
}

// RF-19 RN-21 @PC-6: el ajuste es del Dueño verificado; el Cajero recibe 403 sin_permiso (la ruta es vedada)
// y el Dueño sin verificar, 403 dueno_sin_verificar. Ninguno mueve el saldo.
func TestHTTP_AjusteStock_Cajero403_RF19(t *testing.T) {
	a := nuevaAPI(t, true)
	a.conGlobal(true)
	a.como(operador.RolDueno, true)
	cuerpo := a.yerba("7790387000013")
	cuerpo["controla_stock"] = true
	pid := id(t, a.pedir("POST", "/api/productos", cuerpo).quiere(t, 201).objeto(t))
	ruta := fmt.Sprintf("/api/productos/%d/stock/ajuste", pid)

	a.como(operador.RolCajero, false)
	r := a.pedir("POST", ruta, ajuste("k-1", 0, 5000, "Conteo"))
	r.quiereError(t, 403, "sin_permiso")
	r.contiene(t, "Esto lo puede hacer solo el Dueño.")

	a.como(operador.RolDueno, false)
	r = a.pedir("POST", ruta, ajuste("k-1", 0, 5000, "Conteo"))
	r.quiereError(t, 403, "dueno_sin_verificar")
	r.contiene(t, "Entrá como Dueño con tu PIN para ajustar el stock.")

	var movs int
	_ = a.base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM movimiento_stock").Scan(&movs)
	if movs != 0 {
		t.Errorf("los rechazos dejaron %d movimientos", movs)
	}
}

// RF-19 RN-05 @PC-6: controla_stock_efectivo y stock_milesimas dependen del global, de la marca del producto y de la
// de su categoría; stock_milesimas es null si no es efectivo. Se ve en GET, POST y PUT de producto y en la categoría.
func TestHTTP_ProductoYCategoria_ControlaStock_RF19(t *testing.T) {
	a := nuevaAPI(t, true)
	a.como(operador.RolDueno, true)
	sin := a.pedir("POST", "/api/productos", a.yerba("1001")).quiere(t, 201).objeto(t)
	if sin["controla_stock"] != false || sin["controla_stock_efectivo"] != false || sin["stock_milesimas"] != nil {
		t.Errorf("alta sin el campo = %v; quiero controla_stock false y stock null", sin)
	}
	pid := id(t, sin)

	// PUT sin el campo conserva; con true prende.
	c := cuerpoDe(sin)
	c["controla_stock"] = true
	m := a.pedir("PUT", fmt.Sprintf("/api/productos/%d", pid), c).quiere(t, 200).objeto(t)
	if m["controla_stock"] != true {
		t.Errorf("PUT con true = %v", m)
	}
	// Global apagado: marca propia sin efecto, saldo oculto.
	if m["controla_stock_efectivo"] != false || m["stock_milesimas"] != nil {
		t.Errorf("global apagado = %v; quiero efectivo false y stock null", m)
	}
	a.conGlobal(true)
	g := a.pedir("GET", fmt.Sprintf("/api/productos/%d", pid), nil).quiere(t, 200).objeto(t)
	if g["controla_stock_efectivo"] != true || num(t, g, "stock_milesimas") != 0 {
		t.Errorf("global prendido = %v; quiero efectivo y stock 0", g)
	}
	sinCampo := cuerpoDe(g) // sin controla_stock: conserva
	if m := a.pedir("PUT", fmt.Sprintf("/api/productos/%d", pid), sinCampo).quiere(t, 200).objeto(t); m["controla_stock"] != true {
		t.Errorf("PUT sin el campo = %v; quiero que conserve true", m)
	}
	var enLista map[string]any
	for _, f := range a.pedir("GET", "/api/productos", nil).quiere(t, 200).lista(t) {
		if num(t, f, "id") == pid {
			enLista = f
		}
	}
	if enLista == nil || enLista["controla_stock_efectivo"] != true || num(t, enLista, "stock_milesimas") != 0 {
		t.Errorf("listado = %v", enLista)
	}
	a.pedir("PUT", fmt.Sprintf("/api/productos/%d", pid), map[string]any{"controla_stock": "si"}).quiereError(t, 400, "datos_invalidos")

	// Categoría: la marca propia y la del producto sin marca.
	rubro := a.rubroID("Almacén")
	cat := a.pedir("POST", "/api/categorias", map[string]any{"rubro_id": rubro, "nombre": "Granos", "margen_objetivo_pb": 3000, "controla_stock": true}).
		quiere(t, 201).objeto(t)
	if cat["controla_stock"] != true {
		t.Errorf("categoría = %v", cat)
	}
	otra := a.yerba("1002")
	otra["categoria_id"], otra["nombre"] = id(t, cat), "Lentejas"
	o := a.pedir("POST", "/api/productos", otra).quiere(t, 201).objeto(t)
	if o["controla_stock"] != false || o["controla_stock_efectivo"] != true {
		t.Errorf("producto de categoría controlada = %v; quiero marca propia false y efectivo true", o)
	}
	cg := a.pedir("GET", fmt.Sprintf("/api/categorias/%d", id(t, cat)), nil).quiere(t, 200).objeto(t)
	if cg["controla_stock"] != true {
		t.Errorf("GET categoría = %v", cg)
	}
}

// RF-19 RN-05 @PC-6 (hueco 8): cambiar controla_stock es del Dueño verificado, sin PIN; el Cajero (403 sin_permiso)
// y el Dueño sin verificar (403 dueno_sin_verificar) con un valor distinto del actual; con el mismo valor o sin el
// campo pasan. Vale en producto y en categoría.
func TestHTTP_ControlaStock_SoloDueno_RF19(t *testing.T) {
	a := nuevaAPI(t, true)
	a.como(operador.RolDueno, true)
	p := a.pedir("POST", "/api/productos", a.yerba("1001")).quiere(t, 201).objeto(t)
	pid := id(t, p)
	ruta := fmt.Sprintf("/api/productos/%d", pid)
	rubro := a.rubroID("Almacén")
	cat := a.pedir("POST", "/api/categorias", map[string]any{"rubro_id": rubro, "nombre": "Granos", "margen_objetivo_pb": 3000}).quiere(t, 201).objeto(t)
	rutaCat := fmt.Sprintf("/api/categorias/%d", id(t, cat))

	cuerpoProducto := func(v any) map[string]any {
		c := cuerpoDe(p)
		if v != nil {
			c["controla_stock"] = v
		}
		return c
	}
	cuerpoCat := func(v any) map[string]any {
		c := map[string]any{"rubro_id": rubro, "nombre": "Granos", "margen_objetivo_pb": 3000}
		if v != nil {
			c["controla_stock"] = v
		}
		return c
	}

	// El Cajero no llega al servicio por estas rutas: los costos y márgenes del cuerpo los frena el filtro de
	// permisos (sin_permiso_costos) y sin ellos faltan datos. El 403 sin_permiso de controla_stock del Cajero lo cubre
	// TestStock_ApagarConservaYNoMueve_RF19 (servicio).
	a.como(operador.RolCajero, false)
	a.pedir("PUT", ruta, cuerpoProducto(true)).quiereError(t, 403, "sin_permiso_costos")
	a.pedir("PUT", rutaCat, cuerpoCat(true)).quiereError(t, 403, "sin_permiso_costos")

	// Dueño sin verificar.
	a.como(operador.RolDueno, false)
	r := a.pedir("PUT", ruta, cuerpoProducto(true))
	r.quiereError(t, 403, "dueno_sin_verificar")
	r.contiene(t, "Entrá como Dueño con tu PIN para cambiar el control de stock.")
	a.pedir("PUT", rutaCat, cuerpoCat(true)).quiereError(t, 403, "dueno_sin_verificar")
	a.pedir("PUT", ruta, cuerpoProducto(false)).quiere(t, 200)

	// Dueño verificado: prende y apaga, sin PIN.
	a.como(operador.RolDueno, true)
	if m := a.pedir("PUT", ruta, cuerpoProducto(true)).quiere(t, 200).objeto(t); m["controla_stock"] != true {
		t.Errorf("Dueño verificado prende = %v", m)
	}
	if m := a.pedir("PUT", rutaCat, cuerpoCat(true)).quiere(t, 200).objeto(t); m["controla_stock"] != true {
		t.Errorf("Dueño verificado prende la categoría = %v", m)
	}
	if m := a.pedir("PUT", ruta, cuerpoProducto(false)).quiere(t, 200).objeto(t); m["controla_stock"] != false {
		t.Errorf("Dueño verificado apaga = %v", m)
	}
}

// RF-19 (T-NUE-27): «No controlar» saca al producto aunque su categoría controle.
func TestHTTP_Stock_NoControlar_RF19(t *testing.T) {
	a := nuevaAPI(t, true)
	a.conGlobal(true)
	a.como(operador.RolDueno, true)
	cuerpo := a.yerba("7790387000020")
	cuerpo["control_stock"] = "siempre"
	p := a.pedir("POST", "/api/productos", cuerpo).quiere(t, 201).objeto(t)
	ruta := fmt.Sprintf("/api/productos/%d", id(t, p))
	if p["control_stock"] != "siempre" || p["controla_stock_efectivo"] != true {
		t.Fatalf("alta = %v", p)
	}
	if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE categoria SET controla_stock = 1"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		modo     string
		efectivo bool
	}{{"no_controlar", false}, {"categoria", true}, {"no_controlar", false}, {"siempre", true}} {
		m := cuerpoDe(a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t))
		delete(m, "controla_stock")
		m["control_stock"] = c.modo
		g := a.pedir("PUT", ruta, m).quiere(t, 200).objeto(t)
		if g["control_stock"] != c.modo || g["controla_stock_efectivo"] != c.efectivo || g["categoria_controla_stock"] != true {
			t.Errorf("%s: %v", c.modo, g)
		}
	}
	m := cuerpoDe(a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t))
	m["control_stock"] = "a veces"
	a.pedir("PUT", ruta, m).quiereError(t, 400, "datos_invalidos")
}
