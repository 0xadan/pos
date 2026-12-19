// RF-93 RN-21 CP-77 (T-DIS-23, revisión F4 ronda 1, P1 P3 P4 P9): costo del grupo por HTTP, sacar por la ruta de
// otro grupo, PUT con nombre y precio de un agrupado, 403 del Cajero en el PUT de precio, muestra de la lista y
// búsqueda con «%». Contra el comportamiento corregido de 04-revision.md.
package http_test

import (
	"fmt"
	"net/url"
	"testing"

	"pos/backend/internal/shared/operador"
)

// cocaGrupoHTTP deja un grupo «Coca-Cola 1,5 L» de dos productos a $2.500 con costo $1.800.
func (a *api) cocaGrupoHTTP() (p1, p2 map[string]any, gid int64) {
	a.t.Helper()
	p1 = a.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	p2 = a.normalGrupo("Coca-Cola 1,5 L Zero", 250_000, 180_000)
	gid = id(a.t, a.crearGrupo("Coca-Cola 1,5 L", id(a.t, p1)))
	a.pedir("POST", rutaGrupo(gid)+"/productos", map[string]any{"producto_id": id(a.t, p2), "confirmar_diferencia": false}).quiere(a.t, 200)
	return p1, p2, gid
}

func (a *api) productoPor(id int64) map[string]any {
	a.t.Helper()
	return a.pedir("GET", fmt.Sprintf("/api/productos/%d", id), nil).quiere(a.t, 200).objeto(a.t)
}

// RF-93 CP-77 P1: PUT del grupo con costo_centavos solo (409 sin confirmar; con confirmar cambia el costo de los
// dos y el margen del grupo: 60000 × 10000 / 190000 = 3157,89 → 3158), y con costo + precio (margen 4737).
func TestHTTP_GruposPrecio_Costo_P1(t *testing.T) {
	a := nuevaAPI(t, true)
	p1, p2, gid := a.cocaGrupoHTTP()

	a.pedir("PUT", rutaGrupo(gid), map[string]any{"nombre": "Coca-Cola 1,5 L", "costo_centavos": 190_000, "confirmar_grupo": false}).
		quiereError(t, 409, "confirmar_grupo")
	if num(t, a.productoPor(id(t, p1)), "costo_centavos") != 180_000 {
		t.Error("el 409 cambió el costo")
	}
	g := a.pedir("PUT", rutaGrupo(gid), map[string]any{"nombre": "Coca-Cola 1,5 L", "costo_centavos": 190_000, "confirmar_grupo": true}).
		quiere(t, 200).objeto(t)
	if num(t, g, "costo_centavos") != 190_000 || num(t, g, "precio_venta_centavos") != 250_000 || num(t, g, "margen_pb") != 3158 || g["costo_real"] != true {
		t.Errorf("grupo tras el costo = %v; quiero costo 190000, precio 250000, margen 3158", g)
	}
	for _, p := range []map[string]any{p1, p2} {
		if got := a.productoPor(id(t, p)); num(t, got, "costo_centavos") != 190_000 || num(t, got, "precio_venta_centavos") != 250_000 {
			t.Errorf("%v = costo %v precio %v; quiero 190000 y 250000", p["nombre"], got["costo_centavos"], got["precio_venta_centavos"])
		}
	}

	cuerpo := map[string]any{"nombre": "Coca-Cola 1,5 L", "precio_venta_centavos": 280_000, "costo_centavos": 200_000}
	a.pedir("PUT", rutaGrupo(gid), cuerpo).quiereError(t, 409, "confirmar_grupo")
	cuerpo["confirmar_grupo"] = true
	g = a.pedir("PUT", rutaGrupo(gid), cuerpo).quiere(t, 200).objeto(t)
	if num(t, g, "costo_centavos") != 200_000 || num(t, g, "precio_venta_centavos") != 280_000 || num(t, g, "margen_pb") != 4000 {
		t.Errorf("grupo con costo y precio = %v; quiero 200000, 280000 y margen 4000", g)
	}
	for _, p := range []map[string]any{p1, p2} {
		if got := a.productoPor(id(t, p)); num(t, got, "costo_centavos") != 200_000 || num(t, got, "precio_venta_centavos") != 280_000 {
			t.Errorf("%v = costo %v precio %v; quiero 200000 y 280000", p["nombre"], got["costo_centavos"], got["precio_venta_centavos"])
		}
	}
}

// RF-93 P1 y P2: renombrar mandando el mismo precio y costo no pide confirmar; costo 0 deja margen null y precio
// menor al costo deja margen negativo exacto (150000 sobre 180000 = −1667).
func TestHTTP_GruposPrecio_RenombreYMargen_P1P2(t *testing.T) {
	a := nuevaAPI(t, true)
	_, _, gid := a.cocaGrupoHTTP()

	g := a.pedir("PUT", rutaGrupo(gid), map[string]any{"nombre": "Coca 1,5 L", "precio_venta_centavos": 250_000, "costo_centavos": 180_000, "confirmar_grupo": false}).
		quiere(t, 200).objeto(t)
	if g["nombre"] != "Coca 1,5 L" || num(t, g, "margen_pb") != 3889 {
		t.Errorf("renombrado = %v", g)
	}

	g = a.pedir("PUT", rutaGrupo(gid), map[string]any{"nombre": "Coca 1,5 L", "precio_venta_centavos": 150_000, "costo_centavos": 180_000, "confirmar_grupo": true}).
		quiere(t, 200).objeto(t)
	if num(t, g, "margen_pb") != -1667 {
		t.Errorf("margen con precio < costo = %v; quiero -1667", g["margen_pb"])
	}
	g = a.pedir("PUT", rutaGrupo(gid), map[string]any{"nombre": "Coca 1,5 L", "precio_venta_centavos": 150_000, "costo_centavos": 0, "confirmar_grupo": true}).
		quiere(t, 200).objeto(t)
	if g["margen_pb"] != nil || num(t, g, "costo_centavos") != 0 || g["costo_real"] != false {
		t.Errorf("grupo con costo 0 = %v; quiero margen null, costo 0 y costo_real false", g)
	}
}

// RF-93 P3: sacar por la ruta de otro grupo da 409 no_esta_en_grupo y no mueve nada; grupo inexistente 404.
func TestHTTP_GruposPrecio_SacarRutaCruzada_P3(t *testing.T) {
	a := nuevaAPI(t, true)
	p1, _, gid := a.cocaGrupoHTTP()
	otro := id(t, a.crearGrupo("Gaseosas", nil))

	r := a.pedir("DELETE", fmt.Sprintf("%s/productos/%d", rutaGrupo(otro), id(t, p1)), nil)
	r.quiereError(t, 409, "no_esta_en_grupo")
	a.mensaje(r, "Ese producto no está en este grupo.")
	if gp, _ := a.productoPor(id(t, p1))["grupo_precio"].(map[string]any); gp == nil || num(t, gp, "id") != gid {
		t.Errorf("el producto salió del grupo por la ruta de otro: %v", gp)
	}
	a.pedir("DELETE", fmt.Sprintf("%s/productos/%d", rutaGrupo(gid), 99999), nil).quiereError(t, 409, "no_esta_en_grupo")
	a.pedir("DELETE", fmt.Sprintf("%s/productos/%d", rutaGrupo(99999), id(t, p1)), nil).quiereError(t, 404, "no_existe")
}

// RF-93 CP-77 P4: el PUT del producto agrupado con nombre y precio nuevos conserva el nombre en ese producto y
// propaga el precio al hermano, que conserva su nombre.
func TestHTTP_GruposPrecio_PUTNombreYPrecio_P4(t *testing.T) {
	a := nuevaAPI(t, true)
	p1, p2, _ := a.cocaGrupoHTTP()
	c := cuerpoDe(a.productoPor(id(t, p1)))
	c["nombre"] = "Coca-Cola 1,5 L Original retornable"
	c["precio_venta_centavos"] = 280_000
	c["confirmar_grupo"] = true
	a.pedir("PUT", fmt.Sprintf("/api/productos/%d", id(t, p1)), c).quiere(t, 200)
	if got := a.productoPor(id(t, p1)); got["nombre"] != "Coca-Cola 1,5 L Original retornable" || num(t, got, "precio_venta_centavos") != 280_000 {
		t.Errorf("producto editado = %v %v; quiero el nombre nuevo y 280000", got["nombre"], got["precio_venta_centavos"])
	}
	if got := a.productoPor(id(t, p2)); got["nombre"] != "Coca-Cola 1,5 L Zero" || num(t, got, "precio_venta_centavos") != 280_000 {
		t.Errorf("hermano = %v %v; quiero su nombre y 280000", got["nombre"], got["precio_venta_centavos"])
	}
}

// RN-21 RF-93 P4: el Cajero que manda un precio nuevo de un agrupado por PUT recibe 403 sin_permiso (aunque
// mande confirmar_grupo) y nada cambia; sin cambiar el precio puede guardar otros datos. La regla es del servicio
// (PUT /api/productos/{id} está permitida al Cajero); el mensaje exacto no se fija acá.
func TestHTTP_GruposPrecio_PUTCajero403_P4(t *testing.T) {
	a := nuevaAPI(t, true)
	p1, p2, _ := a.cocaGrupoHTTP()
	ruta := fmt.Sprintf("/api/productos/%d", id(t, p1))
	c := cuerpoDe(a.productoPor(id(t, p1)))

	a.como(operador.RolCajero, false)
	c["precio_venta_centavos"] = 280_000
	c["confirmar_grupo"] = true
	a.pedir("PUT", ruta, c).quiereError(t, 403, "sin_permiso_costos")

	a.como(operador.RolDueno, true)
	for _, p := range []map[string]any{p1, p2} {
		if got := a.productoPor(id(t, p)); num(t, got, "precio_venta_centavos") != 250_000 || num(t, got, "costo_centavos") != 180_000 {
			t.Errorf("%v cambió tras el 403: %v", p["nombre"], got)
		}
	}
}

// RF-93 P9: la lista trae los nombres de la muestra en orden de id (4 de 5) y buscar trata «%» como letra.
func TestHTTP_GruposPrecio_MuestraYBuscarPorcentaje_P9(t *testing.T) {
	a := nuevaAPI(t, true)
	var gid int64
	for i := 1; i <= 5; i++ {
		p := a.normalGrupo(fmt.Sprintf("Yogur Ser %d", i), 120_000, 100_000)
		if i == 1 {
			gid = id(t, a.crearGrupo("Yogur 100% natural", id(t, p)))
			continue
		}
		a.pedir("POST", rutaGrupo(gid)+"/productos", map[string]any{"producto_id": id(t, p), "confirmar_diferencia": false}).quiere(t, 200)
	}
	a.crearGrupo("Leche entera", nil)

	l := a.pedir("GET", rutaGrupos+"?buscar="+url.QueryEscape("%"), nil).quiere(t, 200).objeto(t)["grupos"].([]any)
	if len(l) != 1 {
		t.Fatalf("buscar=%% = %v; quiero solo «Yogur 100%% natural»", l)
	}
	m, _ := l[0].(map[string]any)["productos_muestra"].([]any)
	quiero := []string{"Yogur Ser 1", "Yogur Ser 2", "Yogur Ser 3", "Yogur Ser 4"}
	if len(m) != 4 {
		t.Fatalf("productos_muestra = %v; quiero %v", m, quiero)
	}
	for i, n := range quiero {
		if m[i] != n {
			t.Errorf("productos_muestra[%d] = %v; quiero %q (orden por id; el 5.º queda afuera)", i, m[i], n)
		}
	}
}
