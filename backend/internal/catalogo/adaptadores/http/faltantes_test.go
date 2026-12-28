// RF-18, RF-30, HU-14 @PC-6, CP-87 (T-NUE-136, propuesta 0129): «Se acabó», de punta a punta con SQLite.
package http_test

import (
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

func rutaFaltante(producto int64) string { return fmt.Sprintf("/api/productos/%d/faltante", producto) }

// cajera crea a Marta, la Cajera con el id que usa como(operador.RolCajero, …).
func (a *api) cajera() int64 {
	a.t.Helper()
	uid := a.dueno + 1
	a.exec(`INSERT INTO usuario (id, nombre, rol, intentos_fallidos, activo, created_at, updated_at) VALUES (?, 'Marta', 'CAJERO', 0, 1, ?, ?)`,
		uid, db.Fecha(inicio), db.Fecha(inicio))
	return uid
}

// anotados son los productos anotados, en el orden de la API.
func (a *api) anotados() []int64 {
	a.t.Helper()
	out := []int64{}
	for _, f := range a.pedir("GET", "/api/faltantes", nil).quiere(a.t, 200).lista(a.t) {
		out = append(out, num(a.t, f, "producto_id"))
	}
	return out
}

func productosDe(t *testing.T, items any) []int64 {
	t.Helper()
	out := []int64{}
	for _, it := range items.([]any) {
		out = append(out, num(t, it.(map[string]any), "producto_id"))
	}
	return out
}

// CP-87: qué queda en la lista, en qué orden y con qué cantidad; el genérico no se anota y nada más cambia.
func TestHTTP_Faltante_EnReposicion_CP87(t *testing.T) {
	a := nuevaAPI(t, true)
	marta := a.cajera()
	ayer := inicio.Add(-24 * time.Hour)
	norte := a.altaProveedor("Mayorista Norte", nil)
	sur := a.altaProveedor("Distribuidora Sur", nil)
	fideos := a.altaProducto("Fideos", norte, 100)
	azucar := a.altaProducto("Azúcar 1kg", sur, 80000)
	arroz := a.altaProducto("Arroz 1kg", sur, 90000)
	yerba := a.altaProducto("Yerba 1kg", sur, 350000)
	suelto := a.altaProducto("Velas", nil, 0)
	otroSuelto := a.altaProducto("Fósforos", nil, 0)
	a.exec("INSERT INTO codigo_barra (codigo, producto_id, unidades_por_pack, created_at, updated_at) VALUES ('7790387000013', ?, 6, ?, ?)",
		yerba, db.Fecha(ayer), db.Fecha(ayer))
	a.vender(fideos, 9000, 1, ayer)
	a.vender(azucar, 12000, 1, ayer)
	a.vender(arroz, 5000, 1, ayer)
	a.vender(otroSuelto, 3000, 1, ayer)
	stock := "SELECT group_concat(id || ':' || stock_milesimas || ':' || coalesce(precio_venta_centavos, 0) || ':' || costo_centavos || ':' || updated_at) FROM producto"
	antes := a.volcar(stock)

	// La anota la Cajera, sin turno abierto por ella ni PIN. Dos toques, una marca.
	a.como(operador.RolCajero, false)
	m := a.pedir("POST", rutaFaltante(yerba), nil).quiere(t, http.StatusCreated).objeto(t)
	if num(t, m, "producto_id") != yerba || num(t, m, "usuario_id") != marta || m["usuario_nombre"] != "Marta" || m["anotado_en"] != "2026-11-30T12:00:00.000Z" {
		t.Errorf("anotado = %v", m)
	}
	a.reloj.Avanzar(time.Hour)
	if r := a.pedir("POST", rutaFaltante(yerba), nil).quiere(t, http.StatusOK).objeto(t); r["anotado_en"] != m["anotado_en"] {
		t.Errorf("segundo toque = %v", r)
	}
	a.pedir("POST", rutaFaltante(arroz), nil).quiere(t, http.StatusCreated)
	a.pedir("POST", rutaFaltante(suelto), nil).quiere(t, http.StatusCreated)
	if n := a.contar("SELECT count(*) FROM faltante_anotado"); n != 3 {
		t.Errorf("marcas = %d; quiero 3", n)
	}
	var pan int64
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT min(id) FROM producto WHERE tipo = 'PRECIO_LIBRE'").Scan(&pan); err != nil {
		t.Fatal(err)
	}
	a.pedir("POST", rutaFaltante(pan), nil).quiereError(t, http.StatusConflict, "faltante_precio_libre")
	a.pedir("POST", rutaFaltante(99999), nil).quiereError(t, http.StatusNotFound, "no_existe")
	a.pedir("POST", rutaFaltante(0), nil).quiereError(t, http.StatusBadRequest, "datos_invalidos")
	a.pedir("DELETE", rutaFaltante(99999), nil).quiereError(t, http.StatusNotFound, "no_existe")
	a.pedir("GET", "/api/reposicion", nil).quiereError(t, http.StatusForbidden, "sin_permiso")
	if got := a.anotados(); !slices.Equal(got, []int64{suelto, arroz, yerba}) {
		t.Errorf("GET /api/faltantes = %v", got)
	}

	// HU-14 «Anotar que un producto se acabó»: Sur pasa adelante; en cada uno, lo anotado arriba.
	a.como(operador.RolDueno, true)
	rep := a.pedir("GET", "/api/reposicion", nil).quiere(t, 200).objeto(t)
	grupos := rep["grupos"].([]any)
	if len(grupos) != 2 {
		t.Fatalf("grupos = %v", grupos)
	}
	g := grupos[0].(map[string]any)
	if num(t, g, "proveedor_id") != sur || num(t, g, "anotados") != 2 || num(t, g, "anotados_fuera_del_borrador") != 0 ||
		!slices.Equal(productosDe(t, g["items"]), []int64{arroz, yerba, azucar}) {
		t.Errorf("grupo de Sur = %v", g)
	}
	if n := grupos[1].(map[string]any); num(t, n, "proveedor_id") != norte || num(t, n, "anotados") != 0 {
		t.Errorf("grupo de Norte = %v", n)
	}
	y, z := g["items"].([]any)[1].(map[string]any), g["items"].([]any)[2].(map[string]any)
	if num(t, y, "cantidad_sugerida_milesimas") != 6000 || num(t, y, "vendido_milesimas") != 0 || y["stock_milesimas"] != nil {
		t.Errorf("yerba = %v; quiero un pack de 6", y)
	}
	if q, _ := y["anotado"].(map[string]any); q == nil || q["usuario_nombre"] != "Marta" || q["anotado_en"] != "2026-11-30T12:00:00.000Z" || num(t, q, "usuario_id") != marta {
		t.Errorf("anotado = %v", y["anotado"])
	}
	if v, hay := z["anotado"]; !hay || v != nil {
		t.Errorf("azúcar anotado = %v %v; quiero null", v, hay)
	}
	if got := productosDe(t, rep["sin_proveedor"]); !slices.Equal(got, []int64{suelto, otroSuelto}) {
		t.Errorf("sin_proveedor = %v", got)
	}
	if r := a.pedir("GET", fmt.Sprintf("/api/reposicion?proveedor_id=%d", norte), nil).quiere(t, 200).objeto(t); len(r["grupos"].([]any)) != 1 {
		t.Errorf("filtro por proveedor = %v", r)
	}

	// Con un borrador que ya tiene el arroz, falta uno; el pedido no cambia solo.
	ped := a.pedidoBorrador(sur, renglon(arroz, 5000, 1, nil))
	g = a.pedir("GET", "/api/reposicion", nil).quiere(t, 200).objeto(t)["grupos"].([]any)[0].(map[string]any)
	if num(t, g, "anotados_fuera_del_borrador") != 1 || num(t, g, "anotados") != 2 {
		t.Errorf("con borrador = %v", g)
	}
	if p := a.pedir("GET", rutaPedido(ped, ""), nil).quiere(t, 200).objeto(t); len(p["items"].([]any)) != 1 {
		t.Errorf("el borrador cambió: %v", p)
	}

	if ahora := a.volcar(stock); ahora != antes {
		t.Errorf("cambió stock, precio o costo:\n%s\n%s", antes, ahora)
	}
	if n := a.contar("SELECT count(*) FROM movimiento_stock"); n != 0 {
		t.Errorf("movimientos de stock = %d", n)
	}
	// Dado de baja no se anota ni se lista.
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/baja", suelto), nil)
	a.pedir("POST", rutaFaltante(suelto), nil).quiereError(t, http.StatusConflict, "padre_inactivo")
	if slices.Contains(a.anotados(), suelto) {
		t.Error("un producto dado de baja sigue en la lista de anotados")
	}
}

// CP-87, HU-14 «La marca se va al cargar la compra»: compra, compra anulada, quitar y 30 días.
func TestHTTP_Faltante_Vigencia_CP87(t *testing.T) {
	a := nuevaAPI(t, true)
	a.cajera()
	prov, yerba := a.paraComprar()
	quiero := func(paso string, vigente bool) {
		t.Helper()
		if got := slices.Contains(a.anotados(), yerba); got != vigente {
			t.Errorf("%s: anotado = %v; quiero %v", paso, got, vigente)
		}
		rep := a.pedir("GET", "/api/reposicion", nil).quiere(t, 200).objeto(t)
		if got := len(rep["grupos"].([]any)) + len(rep["sin_proveedor"].([]any)); (got == 1) != vigente {
			t.Errorf("%s: grupos en Reposición = %d; vigente %v", paso, got, vigente)
		}
	}
	comprar := func(clave string) int64 {
		t.Helper()
		a.reloj.Avanzar(time.Minute)
		return id(t, a.pedir("POST", "/api/compras", compra(clave, prov, nil, lineaPack(yerba, 1, 12, 1000))).quiere(t, http.StatusCreated).objeto(t))
	}
	anular := func(c int64) {
		t.Helper()
		a.reloj.Avanzar(time.Minute)
		if r := a.pedir("POST", fmt.Sprintf("/api/compras/%d/anular", c), nil); r.codigo >= 300 {
			t.Fatalf("anular = %d %s", r.codigo, r.cuerpo)
		}
	}
	anotar := func(estado int) {
		t.Helper()
		a.reloj.Avanzar(time.Minute)
		a.pedir("POST", rutaFaltante(yerba), nil).quiere(t, estado)
	}
	quitar := func() {
		t.Helper()
		a.reloj.Avanzar(time.Minute)
		if r := a.pedir("DELETE", rutaFaltante(yerba), nil); r.codigo != http.StatusNoContent {
			t.Fatalf("quitar = %d %s", r.codigo, r.cuerpo)
		}
	}

	comprar("c-0")
	quiero("sin anotar", false)
	anotar(http.StatusCreated)
	quiero("anotado después de una compra", true)
	c1 := comprar("c-1")
	quiero("con la compra cargada", false)
	anular(c1)
	quiero("con la compra anulada", true)
	anotar(http.StatusOK)

	// Se acabó otra vez después de la compra; al anularla siguen siendo una sola marca y se quitan juntas.
	c2 := comprar("c-2")
	anotar(http.StatusCreated)
	quiero("anotado de nuevo", true)
	anular(c2)
	if got := a.anotados(); len(got) != 1 {
		t.Errorf("marcas a la vista = %v; quiero una", got)
	}
	quitar()
	quiero("quitado", false)
	quitar() // repetir no falla

	// Lo que se quita después de la compra no vuelve al anularla.
	anotar(http.StatusCreated)
	c3 := comprar("c-3")
	quiero("otra compra", false)
	quitar()
	anular(c3)
	quiero("quitado antes de anular la compra", false)

	// Vence a los 30 días.
	anotar(http.StatusCreated)
	a.reloj.Avanzar(30*24*time.Hour - time.Millisecond)
	quiero("a los 30 días menos un instante", true)
	a.reloj.Avanzar(time.Millisecond)
	quiero("a los 30 días", false)
	anotar(http.StatusCreated)
	quiero("anotado otra vez", true)

	// Lo puede quitar un Cajero, y queda quién fue.
	a.como(operador.RolCajero, false)
	quitar()
	if n := a.contar("SELECT count(*) FROM faltante_anotado WHERE quitado_por = ? AND quitado_en IS NOT NULL", a.dueno+1); n != 1 {
		t.Errorf("quitados por la Cajera = %d; quiero 1", n)
	}
}
