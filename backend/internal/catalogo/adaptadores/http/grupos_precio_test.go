// RF-93 RN-21 CP-77 CP-79 (T-DIS-23, tanda 2, ADR 0081): rutas de los grupos de precio con el mux del catálogo
// (02-plan.md «Contrato de la API»). Los roles (el Cajero recibe 403 en las 7 rutas) están además en
// shared/permisos/grupos_precio_test.go.
//
//	GET    /api/grupos-precio?buscar=               → {grupos:[G + productos_muestra]}
//	POST   /api/grupos-precio {nombre, producto_id?} → 201 G
//	GET    /api/grupos-precio/{id}                  → G + productos:[{id,nombre,codigo_principal,precio_venta_centavos,costo_centavos,stock_milesimas}]
//	PUT    /api/grupos-precio/{id} {nombre, precio_venta_centavos?, costo_centavos?, confirmar_grupo} → G
//	DELETE /api/grupos-precio/{id}                  → 204
//	POST   /api/grupos-precio/{id}/productos {producto_id, confirmar_diferencia}
//	DELETE /api/grupos-precio/{id}/productos/{producto_id} → G
//	GET/POST/PUT /api/productos[/{id}] suman grupo_precio {id,nombre,cantidad_productos}|null; PUT acepta confirmar_grupo.
package http_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"pos/backend/internal/shared/operador"
)

const rutaGrupos = "/api/grupos-precio"

func rutaGrupo(id int64) string { return fmt.Sprintf("%s/%d", rutaGrupos, id) }

// normalGrupo da de alta un NORMAL de Almacén/General y devuelve su cuerpo.
func (a *api) normalGrupo(nombre string, precio, costo int64) map[string]any {
	a.t.Helper()
	return a.pedir("POST", "/api/productos", producto(map[string]any{
		"nombre": nombre, "categoria_id": a.categoria("Almacén", "General"),
		"precio_venta_centavos": precio, "costo_centavos": costo,
	})).quiere(a.t, http.StatusCreated).objeto(a.t)
}

func (a *api) crearGrupo(nombre string, productoID any) map[string]any {
	a.t.Helper()
	cuerpo := map[string]any{"nombre": nombre}
	if productoID != nil {
		cuerpo["producto_id"] = productoID
	}
	return a.pedir("POST", rutaGrupos, cuerpo).quiere(a.t, http.StatusCreated).objeto(a.t)
}

func (a *api) mensaje(r respuesta, quiere string) {
	a.t.Helper()
	if !strings.Contains(string(r.cuerpo), quiere) {
		a.t.Errorf("cuerpo %s; quiero el mensaje %q", r.cuerpo, quiere)
	}
}

// RF-93: alta del grupo vacío (G con nulos) y con un primer producto (toma su precio, costo y margen).
func TestHTTP_GruposPrecio_Crear(t *testing.T) {
	a := nuevaAPI(t, true)

	g := a.crearGrupo("Yogur Ser 190 g", nil)
	if g["nombre"] != "Yogur Ser 190 g" || id(t, g) <= 0 || num(t, g, "cantidad_productos") != 0 ||
		g["costo_centavos"] != nil || g["precio_venta_centavos"] != nil || g["margen_pb"] != nil || g["costo_real"] != false {
		t.Errorf("grupo vacío = %v", g)
	}
	for _, f := range []string{"created_at", "updated_at"} {
		if g[f] != "2026-11-30T12:00:00.000Z" && g[f] != "2026-11-30T12:00:00Z" {
			t.Errorf("%s = %v; quiero la hora del alta", f, g[f])
		}
	}

	coca := a.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	g2 := a.crearGrupo("Coca-Cola 1,5 L", id(t, coca))
	if num(t, g2, "cantidad_productos") != 1 || num(t, g2, "precio_venta_centavos") != 250_000 ||
		num(t, g2, "costo_centavos") != 180_000 || num(t, g2, "margen_pb") != 3889 || g2["costo_real"] != true {
		t.Errorf("grupo con producto = %v", g2)
	}

	// Errores.
	for _, mal := range []string{"", "   ", strings.Repeat("a", 61)} {
		r := a.pedir("POST", rutaGrupos, map[string]any{"nombre": mal})
		r.quiereError(t, 400, "datos_invalidos")
		a.mensaje(r, "Escribí el nombre del grupo (hasta 60 letras).")
	}
	for _, repetido := range []string{"Yogur Ser 190 g", "yogur ser 190 g", "YOGUR SER 190 G"} {
		r := a.pedir("POST", rutaGrupos, map[string]any{"nombre": repetido})
		r.quiereError(t, 409, "grupo_repetido")
		a.mensaje(r, "Ya hay un grupo con ese nombre.")
	}
	a.pedir("POST", rutaGrupos, `{"nombre":`).quiereError(t, 400, "datos_invalidos")
	// Los de «sumar» también valen al crear con un producto.
	jamon := a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201).objeto(t)
	a.pedir("POST", rutaGrupos, map[string]any{"nombre": "Fiambres", "producto_id": id(t, jamon)}).quiereError(t, 409, "solo_normales")
	a.pedir("POST", rutaGrupos, map[string]any{"nombre": "Fantasma", "producto_id": 99999}).quiereError(t, 404, "no_existe")
	if l := a.pedir("GET", rutaGrupos, nil).quiere(t, 200).objeto(t)["grupos"].([]any); len(l) != 2 {
		t.Errorf("grupos tras los rechazos = %v; quiero 2", l)
	}
}

// RF-93: lista por nombre con la muestra de productos (hasta 4) y búsqueda; buscar muy largo es 400.
func TestHTTP_GruposPrecio_ListaYFicha(t *testing.T) {
	a := nuevaAPI(t, true)
	var primero int64
	for i, sabor := range []string{"Frutilla", "Vainilla", "Durazno", "Natural", "Banana"} {
		p := a.normalGrupo("Yogur Ser 190 g "+sabor, 120_000, 0)
		if i == 0 {
			primero = id(t, a.crearGrupo("Yogur Ser 190 g", id(t, p)))
			continue
		}
		a.pedir("POST", rutaGrupo(primero)+"/productos", map[string]any{"producto_id": id(t, p), "confirmar_diferencia": false}).quiere(t, 200)
	}
	a.crearGrupo("Coca-Cola 1,5 L", nil)

	l := a.pedir("GET", rutaGrupos, nil).quiere(t, 200).objeto(t)["grupos"].([]any)
	if len(l) != 2 {
		t.Fatalf("grupos = %v; quiero 2", l)
	}
	if n := l[0].(map[string]any)["nombre"]; n != "Coca-Cola 1,5 L" {
		t.Errorf("primero = %v; quiero la lista por nombre (Coca-Cola antes que Yogur)", n)
	}
	yogur := l[1].(map[string]any)
	if num(t, yogur, "cantidad_productos") != 5 {
		t.Errorf("cantidad_productos = %v; quiero 5", yogur["cantidad_productos"])
	}
	if m, _ := yogur["productos_muestra"].([]any); len(m) != 4 {
		t.Errorf("productos_muestra = %v; quiero 4 nombres", yogur["productos_muestra"])
	}
	if vacio := l[0].(map[string]any); vacio["productos_muestra"] == nil {
		t.Error("el grupo vacío trae productos_muestra null; quiero []")
	}

	if b := a.pedir("GET", rutaGrupos+"?buscar=yog", nil).quiere(t, 200).objeto(t)["grupos"].([]any); len(b) != 1 {
		t.Errorf("buscar=yog = %v; quiero 1", b)
	}
	r := a.pedir("GET", rutaGrupos+"?buscar="+strings.Repeat("a", 101), nil)
	r.quiereError(t, 400, "datos_invalidos")
	a.mensaje(r, "El texto a buscar es muy largo (hasta 100 letras).")

	// Ficha: G + productos.
	f := a.pedir("GET", rutaGrupo(primero), nil).quiere(t, 200).objeto(t)
	ps, _ := f["productos"].([]any)
	if f["nombre"] != "Yogur Ser 190 g" || len(ps) != 5 || num(t, f, "precio_venta_centavos") != 120_000 {
		t.Fatalf("ficha = %v", f)
	}
	p0, _ := ps[0].(map[string]any)
	for _, k := range []string{"id", "nombre", "codigo_principal", "precio_venta_centavos", "costo_centavos", "stock_milesimas"} {
		if _, hay := p0[k]; !hay {
			t.Errorf("el producto de la ficha no trae %q: %v", k, p0)
		}
	}
	r = a.pedir("GET", rutaGrupo(99999), nil)
	r.quiereError(t, 404, "no_existe")
	a.mensaje(r, "Ese grupo no existe.")
}

// RF-93 CP-79: sumar con otro precio avisa (precio_distinto); confirmado toma el del grupo; pesable (solo_normales),
// ya en otro grupo (ya_en_grupo) y de baja (padre_inactivo); sacar del grupo y no_esta_en_grupo.
func TestHTTP_GruposPrecio_SumarYSacar(t *testing.T) {
	a := nuevaAPI(t, true)
	coca := a.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	gid := id(t, a.crearGrupo("Coca-Cola 1,5 L", id(t, coca)))
	zero := a.normalGrupo("Coca-Cola 1,5 L Zero", 240_000, 180_000)
	ruta := rutaGrupo(gid) + "/productos"

	r := a.pedir("POST", ruta, map[string]any{"producto_id": id(t, zero), "confirmar_diferencia": false})
	r.quiereError(t, 409, "precio_distinto")
	a.mensaje(r, "Este producto tiene otro precio o costo que el grupo: confirmá para que tome el del grupo.")
	r = a.pedir("POST", ruta, map[string]any{"producto_id": id(t, zero), "confirmar_diferencia": true}).quiere(t, 200)
	// Contrato: los campos del grupo en la raíz y el producto ya actualizado en «producto».
	if o := r.objeto(t); id(t, o) != gid || num(t, o, "cantidad_productos") != 2 || num(t, o["producto"].(map[string]any), "precio_venta_centavos") != 250_000 {
		t.Errorf("respuesta de sumar = %v; quiero el grupo en la raíz y producto con $2.500", o)
	}
	if g := a.pedir("GET", rutaGrupo(gid), nil).quiere(t, 200).objeto(t); num(t, g, "cantidad_productos") != 2 {
		t.Errorf("grupo = %v; quiero 2 productos", g)
	}
	if p := a.pedir("GET", fmt.Sprintf("/api/productos/%d", id(t, zero)), nil).quiere(t, 200).objeto(t); num(t, p, "precio_venta_centavos") != 250_000 {
		t.Errorf("precio del sumado = %v; quiero 250000", p["precio_venta_centavos"])
	}

	jamon := a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201).objeto(t)
	r = a.pedir("POST", ruta, map[string]any{"producto_id": id(t, jamon), "confirmar_diferencia": true})
	r.quiereError(t, 409, "solo_normales")
	a.mensaje(r, "Los pesables y los de precio libre no van en grupos.")

	otro := id(t, a.crearGrupo("Gaseosas", nil))
	r = a.pedir("POST", rutaGrupo(otro)+"/productos", map[string]any{"producto_id": id(t, zero), "confirmar_diferencia": true})
	r.quiereError(t, 409, "ya_en_grupo")
	a.mensaje(r, "Este producto ya está en el grupo «Coca-Cola 1,5 L». Sacalo primero.")

	baja := a.normalGrupo("Coca-Cola 1,5 L Vieja", 250_000, 180_000)
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/baja", id(t, baja)), nil).quiere(t, 204)
	a.pedir("POST", ruta, map[string]any{"producto_id": id(t, baja), "confirmar_diferencia": true}).quiereError(t, 409, "padre_inactivo")
	a.pedir("POST", ruta, map[string]any{"producto_id": 99999, "confirmar_diferencia": true}).quiereError(t, 404, "no_existe")
	a.pedir("POST", rutaGrupo(99999)+"/productos", map[string]any{"producto_id": id(t, baja), "confirmar_diferencia": true}).quiereError(t, 404, "no_existe")

	// Sacar.
	g := a.pedir("DELETE", fmt.Sprintf("%s/%d", ruta, id(t, zero)), nil).quiere(t, 200).objeto(t)
	if id(t, g) != gid || num(t, g, "cantidad_productos") != 1 {
		t.Errorf("tras sacar = %v; quiero el grupo con 1 producto", g)
	}
	r = a.pedir("DELETE", fmt.Sprintf("%s/%d", ruta, id(t, zero)), nil)
	r.quiereError(t, 409, "no_esta_en_grupo")
	a.mensaje(r, "Ese producto no está en este grupo.")
}

// RF-93: PUT del grupo (renombrar, precio y costo con confirmar_grupo), grupo_vacío, nombre repetido y DELETE.
func TestHTTP_GruposPrecio_ModificarYBorrar(t *testing.T) {
	a := nuevaAPI(t, true)
	vacio := id(t, a.crearGrupo("Vacío", nil))
	r := a.pedir("PUT", rutaGrupo(vacio), map[string]any{"nombre": "Vacío", "precio_venta_centavos": 100_000, "confirmar_grupo": true})
	r.quiereError(t, 409, "grupo_vacio")
	a.mensaje(r, "El grupo no tiene productos: toma el precio del primero que sumes.")
	g := a.pedir("PUT", rutaGrupo(vacio), map[string]any{"nombre": "Sin productos", "confirmar_grupo": false}).quiere(t, 200).objeto(t)
	if g["nombre"] != "Sin productos" {
		t.Errorf("renombrado = %v", g)
	}

	p1 := a.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	p2 := a.normalGrupo("Coca-Cola 1,5 L Zero", 250_000, 180_000)
	gid := id(t, a.crearGrupo("Coca-Cola 1,5 L", id(t, p1)))
	a.pedir("POST", rutaGrupo(gid)+"/productos", map[string]any{"producto_id": id(t, p2), "confirmar_diferencia": false}).quiere(t, 200)

	a.pedir("PUT", rutaGrupo(gid), map[string]any{"nombre": "Sin productos"}).quiereError(t, 409, "grupo_repetido")
	a.pedir("PUT", rutaGrupo(gid), map[string]any{"nombre": ""}).quiereError(t, 400, "datos_invalidos")
	a.pedir("PUT", rutaGrupo(99999), map[string]any{"nombre": "X"}).quiereError(t, 404, "no_existe")
	a.pedir("PUT", rutaGrupo(gid), map[string]any{"nombre": "Coca-Cola 1,5 L", "precio_venta_centavos": 280_000, "confirmar_grupo": false}).
		quiereError(t, 409, "confirmar_grupo")
	g = a.pedir("PUT", rutaGrupo(gid), map[string]any{"nombre": "Coca-Cola 1,5 L", "precio_venta_centavos": 280_000, "confirmar_grupo": true}).
		quiere(t, 200).objeto(t)
	if num(t, g, "precio_venta_centavos") != 280_000 || num(t, g, "margen_pb") != 5556 {
		t.Errorf("grupo = %v; quiero precio 280000 y margen 5556", g)
	}
	for _, p := range []map[string]any{p1, p2} {
		if got := a.pedir("GET", fmt.Sprintf("/api/productos/%d", id(t, p)), nil).quiere(t, 200).objeto(t); num(t, got, "precio_venta_centavos") != 280_000 {
			t.Errorf("producto %v = %v; quiero 280000", p["nombre"], got["precio_venta_centavos"])
		}
	}

	// Borrar: con productos 409; vacío 204.
	r = a.pedir("DELETE", rutaGrupo(gid), nil)
	r.quiereError(t, 409, "grupo_con_productos")
	a.mensaje(r, "Sacá los productos antes de borrar el grupo.")
	if r := a.pedir("DELETE", rutaGrupo(vacio), nil); r.codigo != http.StatusNoContent || len(r.cuerpo) != 0 {
		t.Errorf("DELETE vacío = %d %q; quiero 204 sin cuerpo", r.codigo, r.cuerpo)
	}
	a.pedir("GET", rutaGrupo(vacio), nil).quiereError(t, 404, "no_existe")
	a.pedir("DELETE", rutaGrupo(vacio), nil).quiereError(t, 404, "no_existe")
}

// RF-93 CP-77: GET /api/productos/{id} y la lista traen grupo_precio {id,nombre,cantidad_productos} o null; el POST
// acepta grupo_precio_id; el PUT acepta confirmar_grupo y da 409 confirmar_grupo, 409 producto_en_grupo y 400 si
// manda grupo_precio_id.
func TestHTTP_GruposPrecio_Productos(t *testing.T) {
	a := nuevaAPI(t, true)
	p1 := a.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	suelto := a.normalGrupo("Yerba Playadito 1 kg", 450_000, 300_000)
	if p1["grupo_precio"] != nil || suelto["grupo_precio"] != nil {
		t.Errorf("productos nuevos con grupo_precio %v / %v; quiero null", p1["grupo_precio"], suelto["grupo_precio"])
	}
	gid := id(t, a.crearGrupo("Coca-Cola 1,5 L", id(t, p1)))

	// Alta con grupo_precio_id: toma los valores del grupo.
	cuerpo := producto(map[string]any{
		"nombre": "Coca-Cola 1,5 L Zero", "categoria_id": a.categoria("Almacén", "General"),
		"precio_venta_centavos": 100, "costo_centavos": 50,
	})
	cuerpo["grupo_precio_id"] = gid
	p2 := a.pedir("POST", "/api/productos", cuerpo).quiere(t, 201).objeto(t)
	if num(t, p2, "precio_venta_centavos") != 250_000 || num(t, p2, "costo_centavos") != 180_000 {
		t.Errorf("alta con grupo = %v; quiero precio 250000 y costo 180000 del grupo", p2)
	}
	gp, _ := p2["grupo_precio"].(map[string]any)
	if gp == nil || num(t, gp, "id") != gid || gp["nombre"] != "Coca-Cola 1,5 L" || num(t, gp, "cantidad_productos") != 2 {
		t.Errorf("grupo_precio del alta = %v", p2["grupo_precio"])
	}
	g := a.pedir("GET", fmt.Sprintf("/api/productos/%d", id(t, p1)), nil).quiere(t, 200).objeto(t)
	if gp, _ := g["grupo_precio"].(map[string]any); gp == nil || num(t, gp, "cantidad_productos") != 2 {
		t.Errorf("GET grupo_precio = %v", g["grupo_precio"])
	}
	if s := a.pedir("GET", fmt.Sprintf("/api/productos/%d", id(t, suelto)), nil).quiere(t, 200).objeto(t); s["grupo_precio"] != nil {
		t.Errorf("producto sin grupo = %v; quiero null", s["grupo_precio"])
	}
	enLista := 0
	for _, f := range a.pedir("GET", "/api/productos", nil).quiere(t, 200).lista(t) {
		if gp, _ := f["grupo_precio"].(map[string]any); gp != nil && num(t, gp, "id") == gid {
			enLista++
		}
	}
	if enLista != 2 {
		t.Errorf("la lista trae %d productos con el grupo; quiero 2", enLista)
	}

	// PUT: cambia el precio de uno → 409 sin confirmar; con confirmar_grupo cambia los dos.
	ruta := fmt.Sprintf("/api/productos/%d", id(t, p1))
	c := cuerpoDe(g)
	c["precio_venta_centavos"] = 280_000
	r := a.pedir("PUT", ruta, c)
	r.quiereError(t, 409, "confirmar_grupo")
	a.mensaje(r, "Este precio es del grupo «Coca-Cola 1,5 L»: confirmá el cambio de los 2 productos.")
	c["confirmar_grupo"] = true
	a.pedir("PUT", ruta, c).quiere(t, 200)
	for _, p := range []map[string]any{p1, p2} {
		if got := a.pedir("GET", fmt.Sprintf("/api/productos/%d", id(t, p)), nil).quiere(t, 200).objeto(t); num(t, got, "precio_venta_centavos") != 280_000 {
			t.Errorf("%v = %v; quiero 280000", p["nombre"], got["precio_venta_centavos"])
		}
	}
	if h := a.pedir("GET", fmt.Sprintf("/api/productos/%d/historial", id(t, p2)), nil).quiere(t, 200).lista(t); len(h) != 1 || h[0]["origen"] != "MANUAL" {
		t.Errorf("historial del hermano = %v; quiero una fila MANUAL", h)
	}

	// grupo_precio_id en el PUT: 400. Cambio de tipo: 409 producto_en_grupo.
	c = cuerpoDe(g)
	c["precio_venta_centavos"] = 280_000
	c["grupo_precio_id"] = gid
	a.pedir("PUT", ruta, c).quiereError(t, 400, "datos_invalidos")
	libre := cuerpoDe(g)
	libre["tipo"], libre["precio_venta_centavos"], libre["codigo_generico"], libre["margen_estimado_pb"] = "PRECIO_LIBRE", nil, "07", 3000
	r = a.pedir("PUT", ruta, libre)
	r.quiereError(t, 409, "producto_en_grupo")
	a.mensaje(r, "Sacalo del grupo de precio antes de cambiarle el tipo.")
	// Sin cambiar precios, el PUT no pide confirmación.
	n := cuerpoDe(a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t))
	n["nombre"] = "Coca-Cola 1,5 L Original retornable"
	a.pedir("PUT", ruta, n).quiere(t, 200)
}

// RF-13 RF-93: la vista previa del aumento trae grupo_precio_nombre (null sin grupo) y alcanza a los hermanos.
func TestHTTP_GruposPrecio_AumentoPrevisualizado(t *testing.T) {
	a := nuevaAPI(t, true)
	a.svc.FijarRedondeoPrecio(5000)
	cat := a.categoria("Almacén", "General")
	coca := a.pedir("POST", "/api/productos", producto(map[string]any{
		"nombre": "Coca-Cola 1,5 L Original", "marca": "Coca-Cola", "categoria_id": cat, "precio_venta_centavos": 250_000, "costo_centavos": 180_000,
	})).quiere(t, 201).objeto(t)
	pepsi := a.pedir("POST", "/api/productos", producto(map[string]any{
		"nombre": "Cola 1,5 L Pepsi", "marca": "Pepsi", "categoria_id": cat, "precio_venta_centavos": 250_000, "costo_centavos": 180_000,
	})).quiere(t, 201).objeto(t)
	fanta := a.pedir("POST", "/api/productos", producto(map[string]any{
		"nombre": "Fanta 1,5 L", "marca": "Coca-Cola", "categoria_id": cat, "precio_venta_centavos": 200_000,
	})).quiere(t, 201).objeto(t)
	gid := id(t, a.crearGrupo("Cola 1,5 L", id(t, coca)))
	a.pedir("POST", rutaGrupo(gid)+"/productos", map[string]any{"producto_id": id(t, pepsi), "confirmar_diferencia": false}).quiere(t, 200)

	pedido := map[string]any{
		"filtro": map[string]any{"categoria_id": 0, "rubro_id": 0, "marca": "Coca-Cola", "proveedor_id": 0},
		"tipo":   "PORCENTAJE", "valor_pb": 1000, "valor_centavos": 0,
	}
	v := a.pedir("POST", rutaVistaAumento, pedido).quiere(t, 200).objeto(t)
	filas, _ := v["filas"].([]any)
	if len(filas) != 3 {
		t.Fatalf("filas = %v; quiero 3 (Coca, su hermano Pepsi y Fanta)", v["filas"])
	}
	nombres := map[int64]any{}
	for _, f := range filas {
		fm, _ := f.(map[string]any)
		if _, hay := fm["grupo_precio_nombre"]; !hay {
			t.Errorf("la fila no trae grupo_precio_nombre: %v", fm)
		}
		nombres[num(t, fm, "producto_id")] = fm["grupo_precio_nombre"]
	}
	if nombres[id(t, coca)] != "Cola 1,5 L" || nombres[id(t, pepsi)] != "Cola 1,5 L" || nombres[id(t, fanta)] != nil {
		t.Errorf("grupo_precio_nombre por producto = %v", nombres)
	}
	r := a.pedir("POST", rutaAumento, conHuella(pedido, v["huella"])).quiere(t, 200).objeto(t)
	if num(t, r, "cambiados") != 3 {
		t.Errorf("cambiados = %v; quiero 3", r["cambiados"])
	}
	if p := a.pedir("GET", fmt.Sprintf("/api/productos/%d", id(t, pepsi)), nil).quiere(t, 200).objeto(t); num(t, p, "precio_venta_centavos") != 275_000 {
		t.Errorf("Pepsi = %v; quiero 275000 (un solo aumento)", p["precio_venta_centavos"])
	}
}

// RN-21 RF-93: el Cajero recibe grupo_precio (sin claves de costo) en el producto y 403 sin_permiso en las rutas
// de grupos; el Dueño sin verificar usa las rutas.
func TestHTTP_GruposPrecio_Cajero(t *testing.T) {
	a := nuevaAPI(t, true)
	p := a.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	gid := id(t, a.crearGrupo("Coca-Cola 1,5 L", id(t, p)))
	pid := id(t, p)

	a.como(operador.RolCajero, false)
	got := a.pedir("GET", fmt.Sprintf("/api/productos/%d", pid), nil).quiere(t, 200).objeto(t)
	gp, _ := got["grupo_precio"].(map[string]any)
	if gp == nil || gp["nombre"] != "Coca-Cola 1,5 L" || num(t, gp, "id") != gid || num(t, gp, "cantidad_productos") != 1 {
		t.Errorf("grupo_precio del Cajero = %v", got["grupo_precio"])
	}
	for _, k := range []string{"costo_centavos", "costo_real", "margen_estimado_pb"} {
		if _, hay := got[k]; hay {
			t.Errorf("el Cajero recibió %s", k)
		}
	}
	for k := range gp {
		if k != "id" && k != "nombre" && k != "cantidad_productos" {
			t.Errorf("grupo_precio del Cajero trae %q: solo id, nombre y cantidad", k)
		}
	}
	for _, c := range []struct{ metodo, ruta string }{
		{"GET", rutaGrupos}, {"POST", rutaGrupos}, {"GET", rutaGrupo(gid)}, {"PUT", rutaGrupo(gid)}, {"DELETE", rutaGrupo(gid)},
		{"POST", rutaGrupo(gid) + "/productos"}, {"DELETE", fmt.Sprintf("%s/productos/%d", rutaGrupo(gid), pid)},
	} {
		r := a.pedir(c.metodo, c.ruta, map[string]any{"nombre": "X"})
		r.quiereError(t, 403, "sin_permiso")
	}
	a.como(operador.RolDueno, true)
	if n := a.pedir("GET", rutaGrupo(gid), nil).quiere(t, 200).objeto(t); num(t, n, "cantidad_productos") != 1 {
		t.Errorf("el Cajero tocó el grupo: %v", n)
	}
}
