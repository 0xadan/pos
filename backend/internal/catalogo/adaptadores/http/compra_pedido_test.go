// RF-90, RN-21, CP-97, HU-14 «Cambiar el pedido de una compra ya guardada» @PC-6 (T-NUE-138, propuesta 0136).
package http_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// cambiarPedido manda POST /api/compras/{id}/pedido; pedido nil es «Sin pedido».
func (a *api) cambiarPedido(compraID int64, pedido any) respuesta {
	a.t.Helper()
	return a.pedir("POST", fmt.Sprintf("/api/compras/%d/pedido", compraID), map[string]any{"pedido_id": pedido})
}

func (a *api) quiereEstadoPedido(pid int64, estado string) {
	a.t.Helper()
	p := a.pedir("GET", rutaPedido(pid, ""), nil).quiere(a.t, 200).objeto(a.t)
	if p["estado"] != estado || (p["cerrado_en"] == nil) != (estado == "ENVIADO") {
		a.t.Errorf("pedido %d = %v (cerrado %v); quiero %s", pid, p["estado"], p["cerrado_en"], estado)
	}
}

// comprasDe son los ids de las compras que trae la comparación del pedido.
func (a *api) comprasDe(pid int64) string {
	a.t.Helper()
	cmp := a.pedir("GET", rutaPedido(pid, "/comparacion"), nil).quiere(a.t, 200).objeto(a.t)
	ids := []int64{}
	for _, c := range cmp["compras"].([]any) {
		ids = append(ids, num(a.t, c.(map[string]any), "id"))
	}
	return fmt.Sprint(ids)
}

func (a *api) auditados() int64 {
	return int64(a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'COMPRA_PEDIDO_CAMBIADO'"))
}

// dosPedidos: Distribuidora Sur con dos pedidos de 12 yerbas, enviados en días distintos.
func dosPedidos(t *testing.T) (a *api, prov, yerba, p1, p2 int64) {
	a = nuevaAPI(t, true)
	prov = a.altaProveedor("Distribuidora Sur", nil)
	yerba = a.altaProducto("Yerba 1kg", prov, 350000)
	item := renglon(yerba, 12000, 1, nil)
	p1 = a.pedidoEnviado(prov, item)
	a.reloj.Avanzar(7 * 24 * time.Hour)
	p2 = a.pedidoEnviado(prov, item)
	return a, prov, yerba, p1, p2
}

func TestHTTP_CambiarElPedidoDeUnaCompra_HU14_CP97(t *testing.T) {
	a, prov, yerba, p1, p2 := dosPedidos(t)
	cuerpo := conPedido(compra("c-1", prov, "R-1", lineaUnidad(yerba, 12000, 360000)), p1)
	cuerpo["pago"] = map[string]any{"estado": "PENDIENTE", "vence": "2026-12-20"}
	c := id(t, a.pedir("POST", "/api/compras", cuerpo).quiere(t, http.StatusCreated).objeto(t))
	a.pedir("POST", rutaPedido(p1, "/recibido"), nil).quiere(t, 200)

	// Lo que no puede cambiar: costos, precios, stock, total y pago.
	fijas := []string{"producto", "historial_precio", "movimiento_stock", "compra", "compra_item", "pago_pendiente_proveedor",
		"pedido_proveedor_item"}
	antes := map[string]string{}
	for _, tb := range fijas {
		antes[tb] = a.volcar("SELECT * FROM " + tb + " ORDER BY id")
	}

	r := a.cambiarPedido(c, p2).quiere(t, 200).objeto(t)
	if r["cambiado"] != true || num(t, r["compra"].(map[string]any), "pedido_id") != p2 || len(r["compra"].(map[string]any)["items"].([]any)) != 1 {
		t.Errorf("respuesta = %v; quiero la compra con el pedido %d", r, p2)
	}
	ant, nue := r["pedido_anterior"].(map[string]any), r["pedido_nuevo"].(map[string]any)
	if num(t, ant, "id") != p1 || ant["estado"] != "ENVIADO" || ant["reabierto"] != true || ant["enviado_en"] == nil {
		t.Errorf("pedido_anterior = %v", ant)
	}
	if num(t, nue, "id") != p2 || nue["estado"] != "RECIBIDO" || nue["reabierto"] != false || nue["enviado_en"] == nil {
		t.Errorf("pedido_nuevo = %v", nue)
	}

	// Las dos comparaciones se rehacen, y la compra figura en un solo pedido.
	a.quiereEstadoPedido(p1, "ENVIADO")
	a.quiereEstadoPedido(p2, "RECIBIDO")
	if de1, de2 := a.comprasDe(p1), a.comprasDe(p2); de1 != "[]" || de2 != fmt.Sprintf("[%d]", c) {
		t.Errorf("compras de los pedidos = %s y %s", de1, de2)
	}
	quiereRenglon(t, a.pedir("GET", rutaPedido(p1, "/comparacion"), nil).objeto(t), yerba, 12000, 0, 12000, 0, "FALTA")
	quiereRenglon(t, a.pedir("GET", rutaPedido(p2, "/comparacion"), nil).objeto(t), yerba, 12000, 12000, 0, 0, "COMPLETO")
	if g := a.pedir("GET", fmt.Sprintf("/api/compras/%d", c), nil).quiere(t, 200).objeto(t); num(t, g, "pedido_id") != p2 {
		t.Errorf("detalle: pedido_id = %v", g["pedido_id"])
	}
	if l := a.pedir("GET", "/api/compras", nil).quiere(t, 200).lista(t); num(t, l[0], "pedido_id") != p2 {
		t.Errorf("listado: pedido_id = %v", l[0]["pedido_id"])
	}
	for _, tb := range fijas {
		if d := a.volcar("SELECT * FROM " + tb + " ORDER BY id"); d != antes[tb] {
			t.Errorf("cambió %s:\nantes:\n%s\ndespués:\n%s", tb, antes[tb], d)
		}
	}

	// Auditoría: la compra, el pedido anterior y el nuevo, con usuario.
	det := a.volcar("SELECT entidad, entidad_id, detalle_json FROM log_auditoria WHERE accion = 'COMPRA_PEDIDO_CAMBIADO'")
	for _, parte := range []string{fmt.Sprintf("compra %d ", c), fmt.Sprintf(`"pedido_anterior_id":%d`, p1), fmt.Sprintf(`"pedido_nuevo_id":%d`, p2),
		`"antes":"Pedido del 30/11"`, `"despues":"Pedido del 07/12"`, `"compra":"Compra del 30/11 · factura R-1"`} {
		if !strings.Contains(det, parte) {
			t.Errorf("auditoría sin %s: %s", parte, det)
		}
	}

	// Repetir el mismo cambio, con el pedido ya recibido, no anota nada.
	rep := a.cambiarPedido(c, p2).quiere(t, 200).objeto(t)
	if rep["cambiado"] != false || rep["pedido_anterior"] != nil || num(t, rep["pedido_nuevo"].(map[string]any), "id") != p2 ||
		a.auditados() != 1 || a.contar("SELECT count(*) FROM compra_pedido_cambio") != 1 {
		t.Errorf("repetido = %v, %d auditados", rep, a.auditados())
	}

	// El pedido que se quedó sin compras se puede anular, y el que la recibió no.
	a.pedir("POST", rutaPedido(p1, "/anular"), nil).quiere(t, 200)
}

// CP-97: «Sin pedido» y volver; una compra que nació sin pedido.
func TestHTTP_CambiarPedido_SinPedidoYVolver_CP97(t *testing.T) {
	a, prov, yerba, p1, p2 := dosPedidos(t)
	c := id(t, a.pedir("POST", "/api/compras", compra("c-1", prov, nil, lineaUnidad(yerba, 12000, 360000))).quiere(t, 201).objeto(t))

	if r := a.cambiarPedido(c, nil).quiere(t, 200).objeto(t); r["cambiado"] != false || r["pedido_nuevo"] != nil {
		t.Errorf("sin pedido → sin pedido = %v", r)
	}
	if r := a.cambiarPedido(c, p1).quiere(t, 200).objeto(t); r["cambiado"] != true || r["pedido_anterior"] != nil {
		t.Errorf("sin pedido → p1 = %v", r)
	}
	a.quiereEstadoPedido(p1, "RECIBIDO")
	r := a.cambiarPedido(c, nil).quiere(t, 200).objeto(t)
	if v, hay := r["compra"].(map[string]any)["pedido_id"]; !hay || v != nil || r["pedido_nuevo"] != nil ||
		r["pedido_anterior"].(map[string]any)["reabierto"] != true {
		t.Errorf("p1 → sin pedido = %v", r)
	}
	a.quiereEstadoPedido(p1, "ENVIADO")
	a.cambiarPedido(c, p1).quiere(t, 200) // el reabierto se puede volver a elegir
	a.quiereEstadoPedido(p1, "RECIBIDO")
	a.quiereEstadoPedido(p2, "ENVIADO")
	if a.auditados() != 3 {
		t.Errorf("auditados = %d; quiero 3", a.auditados())
	}
	if det := a.volcar("SELECT detalle_json FROM log_auditoria WHERE accion = 'COMPRA_PEDIDO_CAMBIADO' ORDER BY id"); !strings.Contains(det, `"antes":"Sin pedido"`) ||
		!strings.Contains(det, `"pedido_nuevo_id":null`) {
		t.Errorf("auditoría = %s", det)
	}
}

// RF-90: el que se deja vuelve a «Enviado» solo si le falta algo; el nuevo se cierra solo si no le falta nada.
func TestHTTP_CambiarPedido_EstadoDeCadaPedido_RF90(t *testing.T) {
	a, prov, yerba, p1, p2 := dosPedidos(t)
	cargar := func(clave string, cantidad int64, pedido any) int64 {
		return id(t, a.pedir("POST", "/api/compras", conPedido(compra(clave, prov, nil, lineaUnidad(yerba, cantidad, 360000)), pedido)).
			quiere(t, 201).objeto(t))
	}
	completa, parcial := cargar("c-1", 12000, p1), cargar("c-2", 5000, p1)
	a.pedir("POST", rutaPedido(p1, "/recibido"), nil).quiere(t, 200)

	// Sin la parcial, a p1 no le falta nada: queda recibido. A p2 le siguen faltando 7: sigue enviado.
	r := a.cambiarPedido(parcial, p2).quiere(t, 200).objeto(t)
	if ant := r["pedido_anterior"].(map[string]any); ant["estado"] != "RECIBIDO" || ant["reabierto"] != false {
		t.Errorf("pedido_anterior = %v", ant)
	}
	a.quiereEstadoPedido(p1, "RECIBIDO")
	a.quiereEstadoPedido(p2, "ENVIADO")
	a.pedir("POST", rutaPedido(p2, "/anular"), nil).quiereError(t, 409, "pedido_con_compras")

	// Con las otras compras que ya tenía, p2 se completa (de más también vale).
	otra := cargar("c-3", 8000, nil)
	a.cambiarPedido(otra, p2).quiere(t, 200)
	a.quiereEstadoPedido(p2, "RECIBIDO")

	// Una compra anulada no cuenta para completar ni para reabrir.
	a.pedir("POST", fmt.Sprintf("/api/compras/%d/anular", completa), nil).quiere(t, 200)
	a.quiereEstadoPedido(p1, "RECIBIDO")
}

// RF-90: cerrado a mano con faltantes, si se le saca la compra vuelve a «Enviado».
func TestHTTP_CambiarPedido_ReabreElCerradoAMano_RF90(t *testing.T) {
	a, prov, yerba, p1, p2 := dosPedidos(t)
	c := id(t, a.pedir("POST", "/api/compras", conPedido(compra("c-1", prov, nil, lineaUnidad(yerba, 5000, 360000)), p1)).quiere(t, 201).objeto(t))
	a.pedir("POST", rutaPedido(p1, "/recibido"), nil).quiere(t, 200)
	a.cambiarPedido(c, p2).quiere(t, 200)
	a.quiereEstadoPedido(p1, "ENVIADO")
	a.quiereEstadoPedido(p2, "ENVIADO")
	a.pedir("POST", rutaPedido(p1, "/recibido"), nil).quiere(t, 200)
}

func TestHTTP_CambiarPedido_Rechazos_CP97(t *testing.T) {
	a, prov, yerba, p1, p2 := dosPedidos(t)
	norte := a.altaProveedor("Distribuidora Norte", nil)
	pNorte := a.pedidoEnviado(norte, renglon(yerba, 12000, 1, nil))
	pBorr := a.pedidoBorrador(prov, renglon(yerba, 1000, 1, nil))
	pAnul := a.pedidoEnviado(prov, renglon(yerba, 1000, 1, nil))
	a.pedir("POST", rutaPedido(pAnul, "/anular"), nil).quiere(t, 200)
	pRec := a.pedidoEnviado(prov, renglon(yerba, 1000, 1, nil))
	a.pedir("POST", rutaPedido(pRec, "/recibido"), nil).quiere(t, 200)
	alta := func(clave string, pedido any) int64 {
		return id(t, a.pedir("POST", "/api/compras", conPedido(compra(clave, prov, nil, lineaUnidad(yerba, 12000, 360000)), pedido)).quiere(t, 201).objeto(t))
	}
	c, anulada := alta("c-1", p1), alta("c-2", nil)
	a.pedir("POST", fmt.Sprintf("/api/compras/%d/anular", anulada), nil).quiere(t, 200)

	const estados = "SELECT * FROM pedido_proveedor ORDER BY id"
	antes := a.volcar(estados)
	a.cambiarPedido(c, 9999).quiereMsj(t, 400, "datos_invalidos", "Ese pedido no existe.")
	a.cambiarPedido(c, pNorte).quiereMsj(t, 409, "pedido_otro_proveedor", "Ese pedido es de otro proveedor.")
	a.cambiarPedido(c, pBorr).quiereMsj(t, 409, "pedido_no_enviado", "Ese pedido todavía no se envió.")
	a.cambiarPedido(c, pAnul).quiereMsj(t, 409, "pedido_cerrado", "Ese pedido ya está cerrado.")
	a.cambiarPedido(c, pRec).quiereMsj(t, 409, "pedido_cerrado", "Ese pedido ya está cerrado.")
	a.cambiarPedido(anulada, p2).quiereMsj(t, 409, "compra_anulada", "Esa compra ya está anulada.")
	a.cambiarPedido(anulada, nil).quiereError(t, 409, "compra_anulada")
	a.cambiarPedido(9999, p2).quiereError(t, 404, "no_existe")
	ruta := fmt.Sprintf("/api/compras/%d/pedido", c)
	a.pedir("POST", ruta, map[string]any{}).quiereError(t, 400, "datos_invalidos") // sin el campo no es «Sin pedido»
	a.pedir("POST", ruta, map[string]any{"pedido_id": p2, "x": 1}).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", ruta, map[string]any{"pedido_id": "2"}).quiereError(t, 400, "datos_invalidos")
	if a.volcar(estados) != antes || a.contar("SELECT count(*) FROM compra_pedido_cambio") != 0 || a.auditados() != 0 {
		t.Error("un rechazo cambió algo")
	}
}

// ADR 0022: repetir el alta tras cambiar el pedido compara con el elegido al cargarla, no con el vigente.
func TestHTTP_RepetirElAlta_TrasCambiarElPedido_RF90(t *testing.T) {
	a, prov, yerba, p1, p2 := dosPedidos(t)
	alta := conPedido(compra("c-1", prov, nil, lineaUnidad(yerba, 12000, 360000)), p1)
	c := id(t, a.pedir("POST", "/api/compras", alta).quiere(t, 201).objeto(t))
	a.cambiarPedido(c, p2).quiere(t, 200)
	rep := a.pedir("POST", "/api/compras", alta).quiere(t, 200).objeto(t)
	if id(t, rep) != c || num(t, rep, "pedido_id") != p2 {
		t.Errorf("repetición = %v; quiero la compra %d, hoy del pedido %d", rep, c, p2)
	}
	a.pedir("POST", "/api/compras", conPedido(alta, p2)).quiereError(t, 409, "solicitud_repetida")
}
