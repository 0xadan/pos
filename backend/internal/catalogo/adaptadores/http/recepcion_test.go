// RF-90, RF-65, CP-71, HU-14 @PC-6 (T-PC6-03): compra con pedido, comparación pedido contra recibido y
// cierre del pedido, de punta a punta con SQLite y sin internet.
package http_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// quiereMsj exige status, código y el mensaje exacto del contrato.
func (r respuesta) quiereMsj(t *testing.T, status int, cod, msj string) {
	t.Helper()
	r.quiereError(t, status, cod)
	if !strings.Contains(string(r.cuerpo), `"mensaje":"`+msj+`"`) {
		t.Errorf("mensaje distinto de %q: %s", msj, r.cuerpo)
	}
}

// pedidoEnviado arma un pedido al proveedor y lo envía; devuelve su id.
func (a *api) pedidoEnviado(prov int64, items ...map[string]any) int64 {
	a.t.Helper()
	p := a.pedir("POST", "/api/pedidos", pedidoCuerpo(prov, false, items...)).quiere(a.t, http.StatusCreated).objeto(a.t)
	pid := id(a.t, p)
	a.pedir("POST", fmt.Sprintf("/api/pedidos/%d/enviar", pid), nil).quiere(a.t, 200)
	return pid
}

func (a *api) pedidoBorrador(prov int64, items ...map[string]any) int64 {
	a.t.Helper()
	return id(a.t, a.pedir("POST", "/api/pedidos", pedidoCuerpo(prov, false, items...)).quiere(a.t, http.StatusCreated).objeto(a.t))
}

// conPedido suma el campo pedido_id al cuerpo de una compra.
func conPedido(c map[string]any, pedido any) map[string]any {
	c["pedido_id"] = pedido
	return c
}

func rutaPedido(pid int64, sufijo string) string {
	return fmt.Sprintf("/api/pedidos/%d%s", pid, sufijo)
}

// volcar devuelve las filas de una consulta como texto, para comparar antes y después.
func (a *api) volcar(q string) string {
	a.t.Helper()
	filas, err := a.base.Lector().QueryContext(a.t.Context(), q)
	if err != nil {
		a.t.Fatalf("%s: %v", q, err)
	}
	defer func() { _ = filas.Close() }()
	cols, _ := filas.Columns()
	var sb strings.Builder
	for filas.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := filas.Scan(ptrs...); err != nil {
			a.t.Fatal(err)
		}
		fmt.Fprintln(&sb, vals...)
	}
	return sb.String()
}

func renglonDe(t *testing.T, cmp map[string]any, producto int64) map[string]any {
	t.Helper()
	for _, r := range cmp["renglones"].([]any) {
		if m := r.(map[string]any); num(t, m, "producto_id") == producto {
			return m
		}
	}
	t.Fatalf("la comparación no trae el producto %d: %v", producto, cmp["renglones"])
	return nil
}

func quiereRenglon(t *testing.T, cmp map[string]any, producto, pedido, recibido, faltante, sobrante int64, situacion string) {
	t.Helper()
	r := renglonDe(t, cmp, producto)
	if num(t, r, "pedido_milesimas") != pedido || num(t, r, "recibido_milesimas") != recibido ||
		num(t, r, "faltante_milesimas") != faltante || num(t, r, "sobrante_milesimas") != sobrante || r["situacion"] != situacion {
		t.Errorf("renglón del producto %d = %v; quiero pedido %d recibido %d faltante %d sobrante %d %s",
			producto, r, pedido, recibido, faltante, sobrante, situacion)
	}
}

// RF-90 CP-71 @PC-6 HU-14 «Faltantes al recibir la compra»: pedí yerba 36 y azúcar 12; llegan 20 y después 10
// de yerba (suma 30) y 5 fideos que no se pidieron. La comparación informa y no cierra nada.
func TestHTTP_FaltantesAlRecibirLaCompra_HU14_CP71(t *testing.T) {
	a := nuevaAPI(t, true)
	sur := a.altaProveedor("Distribuidora Sur", "011 15-1234-5678")
	yerba := a.altaProducto("Yerba 1kg", sur, 350000)
	azucar := a.altaProducto("Azúcar 1kg", sur, 80000)
	fideos := a.altaProducto("Fideos 500g", sur, 60000)
	pid := a.pedidoEnviado(sur, renglon(yerba, 36000, 1, nil), renglon(azucar, 12000, 1, nil))

	// Primera entrega: 20 de yerba.
	c1 := a.pedir("POST", "/api/compras", conPedido(compra("c-1", sur, "R-1", lineaUnidad(yerba, 20000, 360000)), pid)).
		quiere(t, http.StatusCreated).objeto(t)
	if num(t, c1, "pedido_id") != pid {
		t.Errorf("pedido_id de la compra = %v; quiero %d", c1["pedido_id"], pid)
	}
	cmp := a.pedir("GET", rutaPedido(pid, "/comparacion"), nil).quiere(t, 200).objeto(t)
	if num(t, cmp, "pedido_id") != pid || num(t, cmp, "proveedor_id") != sur || cmp["proveedor_nombre"] != "Distribuidora Sur" ||
		cmp["estado"] != "ENVIADO" || cmp["enviado_en"] == nil || cmp["cerrado_en"] != nil {
		t.Errorf("cabecera = %v", cmp)
	}
	cs := cmp["compras"].([]any)
	if len(cs) != 1 || num(t, cs[0].(map[string]any), "id") != id(t, c1) || cs[0].(map[string]any)["origen"] != "MANUAL" ||
		cs[0].(map[string]any)["numero_comprobante"] != "R-1" || num(t, cs[0].(map[string]any), "total_centavos") != 7200000 {
		t.Errorf("compras = %v", cs)
	}
	quiereRenglon(t, cmp, yerba, 36000, 20000, 16000, 0, "DE_MENOS")
	quiereRenglon(t, cmp, azucar, 12000, 0, 12000, 0, "FALTA")
	if rs := cmp["renglones"].([]any); num(t, rs[0].(map[string]any), "producto_id") != yerba || rs[0].(map[string]any)["descripcion"] != "Yerba 1kg" {
		t.Errorf("los renglones van en el orden del pedido: %v", rs)
	}

	// Segunda entrega: 10 de yerba más 5 fideos no pedidos. Suman las dos compras.
	c2 := a.pedir("POST", "/api/compras", conPedido(compra("c-2", sur, "R-2", lineaUnidad(yerba, 10000, 360000), lineaUnidad(fideos, 5000, 60000)), pid)).
		quiere(t, http.StatusCreated).objeto(t)
	cmp = a.pedir("GET", rutaPedido(pid, "/comparacion"), nil).quiere(t, 200).objeto(t)
	if len(cmp["compras"].([]any)) != 2 {
		t.Errorf("compras = %v; quiero las dos", cmp["compras"])
	}
	quiereRenglon(t, cmp, yerba, 36000, 30000, 6000, 0, "DE_MENOS")
	quiereRenglon(t, cmp, azucar, 12000, 0, 12000, 0, "FALTA")
	quiereRenglon(t, cmp, fideos, 0, 5000, 0, 5000, "NO_PEDIDO")
	rs := cmp["renglones"].([]any)
	if len(rs) != 3 || num(t, rs[2].(map[string]any), "producto_id") != fideos {
		t.Errorf("los no pedidos van al final: %v", rs)
	}
	res := cmp["resumen"].(map[string]any)
	if num(t, res, "completos") != 0 || num(t, res, "faltan") != 1 || num(t, res, "de_menos") != 1 || num(t, res, "de_mas") != 0 || num(t, res, "no_pedidos") != 1 {
		t.Errorf("resumen = %v", res)
	}
	// La comparación no cierra el pedido (CP-71): sigue ENVIADO con sus faltantes.
	if p := a.pedir("GET", rutaPedido(pid, ""), nil).quiere(t, 200).objeto(t); p["estado"] != "ENVIADO" || p["cerrado_en"] != nil {
		t.Errorf("pedido = %v; quiero ENVIADO", p)
	}

	// pedido_id sale en el detalle y en el listado; las compras sin pedido lo traen null.
	suelta := a.pedir("POST", "/api/compras", compra("c-3", sur, nil, lineaUnidad(yerba, 1000, 360000))).quiere(t, http.StatusCreated).objeto(t)
	if v, hay := suelta["pedido_id"]; !hay || v != nil {
		t.Errorf("compra sin pedido: pedido_id = %v (hay=%v); quiero null", v, hay)
	}
	if g := a.pedir("GET", fmt.Sprintf("/api/compras/%d", id(t, c2)), nil).quiere(t, 200).objeto(t); num(t, g, "pedido_id") != pid {
		t.Errorf("GET compra pedido_id = %v", g["pedido_id"])
	}
	vistas := 0
	for _, c := range a.pedir("GET", "/api/compras", nil).quiere(t, 200).lista(t) {
		if c["pedido_id"] != nil && num(t, c, "pedido_id") == pid {
			vistas++
		}
	}
	if vistas != 2 {
		t.Errorf("el listado trae %d compras del pedido; quiero 2", vistas)
	}
}

// RF-90 CP-71 HU-14 «costos solo por lo cargado»: la compra cambia el costo de la yerba y no el del azúcar;
// la comparación no escribe nada (producto, precios, historial iguales antes y después).
func TestComparacion_NoCambiaCostosPreciosNiStock_CP71(t *testing.T) {
	a := nuevaAPI(t, true)
	sur := a.altaProveedor("Distribuidora Sur", nil)
	yerba := a.altaProducto("Yerba 1kg", sur, 350000)
	azucar := a.altaProducto("Azúcar 1kg", sur, 80000)
	pid := a.pedidoEnviado(sur, renglon(yerba, 36000, 1, nil), renglon(azucar, 12000, 1, nil))
	a.reloj.Avanzar(1)
	a.pedir("POST", "/api/compras", conPedido(compra("c-1", sur, nil, lineaUnidad(yerba, 30000, 360000)), pid)).quiere(t, http.StatusCreated)

	costo := func(p int64) int64 {
		return num(t, a.pedir("GET", fmt.Sprintf("/api/productos/%d", p), nil).quiere(t, 200).objeto(t), "costo_centavos")
	}
	if costo(yerba) != 360000 || costo(azucar) != 80000 {
		t.Fatalf("costos = yerba %d azúcar %d; quiero 360000 y 80000 (solo cambia lo cargado)", costo(yerba), costo(azucar))
	}
	const q = "SELECT * FROM %s ORDER BY id"
	antes := map[string]string{}
	tablas := []string{"producto", "historial_precio", "compra", "compra_item", "pedido_proveedor", "pedido_proveedor_item"}
	for _, tb := range tablas {
		antes[tb] = a.volcar(fmt.Sprintf(q, tb))
	}
	for range 3 {
		a.pedir("GET", rutaPedido(pid, "/comparacion"), nil).quiere(t, 200)
	}
	for _, tb := range tablas {
		if despues := a.volcar(fmt.Sprintf(q, tb)); despues != antes[tb] {
			t.Errorf("la comparación cambió la tabla %s:\nantes:\n%s\ndespués:\n%s", tb, antes[tb], despues)
		}
	}
}

// RF-90 RF-65 ADR 0022: el vínculo compra-pedido y sus cuatro errores; la clave se busca antes de validar el pedido.
func TestHTTP_CompraConPedido_VinculoYErrores_RF90(t *testing.T) {
	a := nuevaAPI(t, true)
	sur := a.altaProveedor("Distribuidora Sur", nil)
	norte := a.altaProveedor("Distribuidora Norte", nil)
	yerba := a.altaProducto("Yerba 1kg", sur, 350000)
	linea := lineaUnidad(yerba, 12000, 360000)
	item := renglon(yerba, 12000, 1, nil)
	pEnv := a.pedidoEnviado(sur, item)
	pOtro := a.pedidoEnviado(sur, item)
	pNorte := a.pedidoEnviado(norte, renglon(a.altaProducto("Arroz", norte, 1000), 1000, 1, nil))
	pBorr := a.pedidoBorrador(sur, item)
	pAnul := a.pedidoEnviado(sur, item)
	a.pedir("POST", rutaPedido(pAnul, "/anular"), nil).quiere(t, 200)

	a.pedir("POST", "/api/compras", conPedido(compra("e-1", sur, nil, linea), 9999)).quiereMsj(t, 400, "datos_invalidos", "Ese pedido no existe.")
	a.pedir("POST", "/api/compras", conPedido(compra("e-2", sur, nil, linea), pBorr)).quiereMsj(t, 409, "pedido_no_enviado", "Ese pedido todavía no se envió.")
	a.pedir("POST", "/api/compras", conPedido(compra("e-3", sur, nil, linea), pNorte)).quiereMsj(t, 409, "pedido_otro_proveedor", "Ese pedido es de otro proveedor.")
	a.pedir("POST", "/api/compras", conPedido(compra("e-4", sur, nil, linea), pAnul)).quiereMsj(t, 409, "pedido_cerrado", "Ese pedido ya está cerrado.")
	if n := a.contar("SELECT count(*) FROM compra"); n != 0 || a.contar("SELECT count(*) FROM historial_precio WHERE origen = 'COMPRA'") != 0 {
		t.Fatalf("los rechazos dejaron %d compras o costos cambiados (todo o nada)", n)
	}

	// Alta con pedido; el pedido sigue ENVIADO (admite entregas parciales).
	primera := a.pedir("POST", "/api/compras", conPedido(compra("ok-1", sur, nil, linea), pEnv)).quiere(t, http.StatusCreated).objeto(t)
	if p := a.pedir("GET", rutaPedido(pEnv, ""), nil).quiere(t, 200).objeto(t); p["estado"] != "ENVIADO" {
		t.Errorf("tras la compra el pedido = %v; quiero ENVIADO", p["estado"])
	}

	// Idempotencia: con el pedido ya cerrado, la misma clave y el mismo pedido_id devuelven 200 con la primera.
	a.pedir("POST", rutaPedido(pEnv, "/recibido"), nil).quiere(t, 200)
	rep := a.pedir("POST", "/api/compras", conPedido(compra("ok-1", sur, nil, linea), pEnv)).quiere(t, http.StatusOK).objeto(t)
	if id(t, rep) != id(t, primera) || num(t, rep, "pedido_id") != pEnv || a.contar("SELECT count(*) FROM compra") != 1 {
		t.Errorf("la clave repetida = %v; quiero la primera compra (%d)", rep, id(t, primera))
	}
	// La misma clave con otro pedido (o sin pedido) es otra carga: 409 solicitud_repetida.
	a.pedir("POST", "/api/compras", conPedido(compra("ok-1", sur, nil, linea), pOtro)).
		quiereMsj(t, 409, "solicitud_repetida", "Esa carga ya se hizo con otros datos. Actualizá la pantalla.")
	a.pedir("POST", "/api/compras", conPedido(compra("ok-1", sur, nil, linea), nil)).quiereError(t, 409, "solicitud_repetida")
	if a.contar("SELECT count(*) FROM compra") != 1 {
		t.Errorf("la clave repetida con otros datos creó una compra")
	}
	// Un pedido ya cerrado no admite compras nuevas.
	a.pedir("POST", "/api/compras", conPedido(compra("ok-2", sur, nil, linea), pEnv)).quiereError(t, 409, "pedido_cerrado")
}

// RF-90: cerrar el pedido a mano. Anular con compras → pedido_con_compras; comparación 409 en BORRADOR y ANULADO.
func TestHTTP_CerrarPedido_RecibidoYAnulado_RF90(t *testing.T) {
	a := nuevaAPI(t, true)
	sur := a.altaProveedor("Distribuidora Sur", nil)
	yerba := a.altaProducto("Yerba 1kg", sur, 350000)
	item := renglon(yerba, 12000, 1, nil)

	// Anular sin compras.
	p1 := a.pedidoEnviado(sur, item)
	a.reloj.Avanzar(1)
	an := a.pedir("POST", rutaPedido(p1, "/anular"), "{}").quiere(t, 200).objeto(t)
	if an["estado"] != "ANULADO" || an["cerrado_en"] == nil || num(t, an, "id") != p1 {
		t.Errorf("anulado = %v", an)
	}
	a.pedir("POST", rutaPedido(p1, "/anular"), nil).quiereMsj(t, 409, "pedido_cerrado", "Ese pedido ya está cerrado.")
	a.pedir("POST", rutaPedido(p1, "/recibido"), nil).quiereError(t, 409, "pedido_cerrado")
	a.pedir("GET", rutaPedido(p1, "/comparacion"), nil).quiereMsj(t, 409, "pedido_anulado", "Ese pedido está anulado.")

	// Marcar recibido, con compras: la comparación sigue andando y anular ya no se puede.
	p2 := a.pedidoEnviado(sur, item)
	a.pedir("POST", "/api/compras", conPedido(compra("k-1", sur, nil, lineaUnidad(yerba, 12000, 360000)), p2)).quiere(t, http.StatusCreated)
	a.pedir("POST", rutaPedido(p2, "/anular"), nil).
		quiereMsj(t, 409, "pedido_con_compras", "Ese pedido ya tiene compras: marcalo como recibido.")
	if e := a.pedir("GET", rutaPedido(p2, ""), nil).quiere(t, 200).objeto(t); e["estado"] != "ENVIADO" {
		t.Errorf("tras el rechazo el pedido = %v; quiero ENVIADO", e["estado"])
	}
	rec := a.pedir("POST", rutaPedido(p2, "/recibido"), "{}").quiere(t, 200).objeto(t)
	if rec["estado"] != "RECIBIDO" || rec["cerrado_en"] == nil {
		t.Errorf("recibido = %v", rec)
	}
	a.pedir("POST", rutaPedido(p2, "/recibido"), nil).quiereError(t, 409, "pedido_cerrado")
	cmp := a.pedir("GET", rutaPedido(p2, "/comparacion"), nil).quiere(t, 200).objeto(t)
	if cmp["estado"] != "RECIBIDO" || cmp["cerrado_en"] == nil {
		t.Errorf("comparación de un recibido = %v", cmp)
	}
	quiereRenglon(t, cmp, yerba, 12000, 12000, 0, 0, "COMPLETO")

	// Un recibido sin compras también se puede cerrar (el Dueño lo recibió sin cargarlo).
	p3 := a.pedidoEnviado(sur, item)
	a.pedir("POST", rutaPedido(p3, "/recibido"), nil).quiere(t, 200)

	// Borrador: ni se cierra ni se compara.
	b := a.pedidoBorrador(sur, item)
	a.pedir("POST", rutaPedido(b, "/recibido"), nil).quiereError(t, 409, "pedido_no_enviado")
	a.pedir("POST", rutaPedido(b, "/anular"), nil).quiereError(t, 409, "pedido_no_enviado")
	a.pedir("GET", rutaPedido(b, "/comparacion"), nil).quiereMsj(t, 409, "pedido_no_enviado", "Ese pedido todavía no se envió.")

	// Inexistente o con id inválido.
	a.pedir("POST", rutaPedido(9999, "/recibido"), nil).quiereError(t, 404, "no_existe")
	a.pedir("POST", rutaPedido(9999, "/anular"), nil).quiereError(t, 404, "no_existe")
	a.pedir("GET", rutaPedido(9999, "/comparacion"), nil).quiereError(t, 404, "no_existe")
	a.pedir("GET", "/api/pedidos/abc/comparacion", nil).quiereError(t, 400, "datos_invalidos")
}
