// T-AND1-04, tanda 2: pedidos al proveedor en borrador desde el celular (RF-99, RF-90, RN-30, RN-21, CP-124).
package main

import (
	"net/http"
	"sync"
	"testing"
)

const (
	txtNoPedido  = "Ese pedido no existe."
	cuentaPedido = "SELECT count(*) FROM pedido_proveedor"
	auditPedido  = "SELECT count(*) FROM log_auditoria WHERE accion = 'PEDIDO_BORRADOR'"
)

func rutaPedido(id int64) string { return "/api/celular/pedidos/" + itoa(id) }

func pedidoCel(proveedor, producto, cantidad int64) map[string]any {
	return map[string]any{"proveedor_id": proveedor, "items": []map[string]any{
		{"producto_id": producto, "cantidad_milesimas": cantidad, "unidades_por_pack": 1}}}
}

func (c *telefono) pedirAlProveedor(cuerpo map[string]any) int64 {
	c.t.Helper()
	r, _ := c.pide("POST", "/api/celular/pedidos", cuerpo, http.StatusCreated)
	return int64(objeto(c.t, r, "pedido")["id"].(float64))
}

func TestCelular_PedidoProveedores(t *testing.T) {
	p, tel, _ := conEncargado(t)
	sur := p.nuevoProveedor("Distribuidora Sur")
	andina := p.nuevoProveedor("Andina")
	baja := p.nuevoProveedor("Cerrada")
	if s, b := p.post("/api/proveedores/"+itoa(baja)+"/baja", map[string]any{}); s >= 300 {
		t.Fatalf("baja = %d %s", s, b)
	}
	r, crudo := tel.pide("GET", "/api/celular/proveedores", nil, http.StatusOK)
	sinDatosProhibidos(t, "proveedores", crudo)
	l := lista(t, r, "proveedores")
	if len(l) != 2 || l[0]["id"] != float64(andina) || l[1]["id"] != float64(sur) {
		t.Fatalf("proveedores = %s; quiero Andina y Distribuidora Sur", crudo)
	}
	clavesDe(t, "proveedor", l[0], "id", "nombre")
}

// RF-99 RF-90 RN-21: el borrador queda a nombre del Encargado, sin teléfono ni WhatsApp, y auditado.
func TestCelular_PedidoBorradorAlta(t *testing.T) {
	p, tel, marta := conEncargado(t)
	sur := p.nuevoProveedor("Distribuidora Sur")
	y := yogur(p)
	cuerpo := conClave(pedidoCel(sur, y, 3000), "p-1")
	r, crudo := tel.pide("POST", "/api/celular/pedidos", cuerpo, http.StatusCreated)
	sinDatosProhibidos(t, "alta de pedido", crudo)
	ped := objeto(t, r, "pedido")
	clavesDe(t, "pedido", ped, "id", "proveedor_id", "proveedor_nombre", "armado_por", "total_costo_estimado_centavos", "updated_at", "items")
	campos(t, "pedido", ped, map[string]any{"proveedor_id": sur, "proveedor_nombre": "Distribuidora Sur", "armado_por": "Marta",
		"total_costo_estimado_centavos": 330_000})
	items := lista(t, ped, "items")
	if len(items) != 1 {
		t.Fatalf("items = %s", crudo)
	}
	clavesDe(t, "renglón", items[0], "producto_id", "descripcion", "tipo", "cantidad_milesimas", "unidades_por_pack", "piezas",
		"ultimo_costo_centavos")
	campos(t, "renglón", items[0], map[string]any{"producto_id": y, "descripcion": "Yogur Tregar 900ml", "tipo": "NORMAL",
		"cantidad_milesimas": 3000, "unidades_por_pack": 1, "piezas": nil, "ultimo_costo_centavos": 110_000})
	id := int64(ped["id"].(float64))
	if n := consultar(t, p.dir, `SELECT count(*) FROM pedido_proveedor WHERE id = ? AND usuario_id = ? AND estado = 'BORRADOR'
		AND incluye_costos = 0`, id, marta); n != 1 {
		t.Errorf("el pedido no quedó en borrador a nombre de Marta sin costos")
	}
	porAccion := `SELECT count(*) FROM log_auditoria WHERE accion = 'PEDIDO_BORRADOR' AND usuario_id = ? AND entidad_id = ?
		AND json_extract(detalle_json, '$.accion') = ? AND json_extract(detalle_json, '$.proveedor_id') = ?
		AND json_extract(detalle_json, '$.renglones') = 1`
	if n := consultar(t, p.dir, porAccion, marta, id, "alta", sur); n != 1 {
		t.Errorf("auditoría del alta = %d", n)
	}

	r, _ = tel.pide("POST", "/api/celular/pedidos", cuerpo, http.StatusOK)
	campos(t, "repetido", objeto(t, r, "pedido"), map[string]any{"id": id})
	tel.rechazo("POST", "/api/celular/pedidos", conClave(pedidoCel(sur, y, 4000), "p-1"), http.StatusConflict, "clave_repetida", txtClaveRep)
	pedro, _ := otroEncargado(t, p, "Pedro", "6789")
	pedro.rechazo("POST", "/api/celular/pedidos", cuerpo, http.StatusConflict, "clave_repetida", txtClaveRep)
	if n, a := consultar(t, p.dir, cuentaPedido), consultar(t, p.dir, auditPedido); n != 1 || a != 1 {
		t.Errorf("pedidos = %d, auditorías = %d; quiero 1 y 1", n, a)
	}

	r, crudo = tel.pide("GET", "/api/celular/pedidos", nil, http.StatusOK)
	sinDatosProhibidos(t, "lista de pedidos", crudo)
	l := lista(t, r, "pedidos")
	if len(l) != 1 {
		t.Fatalf("lista = %s", crudo)
	}
	clavesDe(t, "resumen", l[0], "id", "proveedor_id", "proveedor_nombre", "armado_por", "cantidad_items",
		"total_costo_estimado_centavos", "updated_at")
	campos(t, "resumen", l[0], map[string]any{"id": id, "armado_por": "Marta", "cantidad_items": 1, "total_costo_estimado_centavos": 330_000})
	_, crudo = tel.pide("GET", rutaPedido(id), nil, http.StatusOK)
	sinDatosProhibidos(t, "detalle de pedido", crudo)

	// Editar: cambia los renglones y se audita.
	r, crudo = tel.pide("PUT", rutaPedido(id), pedidoCel(sur, y, 5000), http.StatusOK)
	sinDatosProhibidos(t, "edición de pedido", crudo)
	campos(t, "editado", objeto(t, r, "pedido"), map[string]any{"id": id, "total_costo_estimado_centavos": 550_000, "armado_por": "Marta"})
	if n := consultar(t, p.dir, porAccion, marta, id, "edicion", sur); n != 1 {
		t.Errorf("auditoría de la edición = %d", n)
	}
	tel.pide("POST", rutaPedido(id)+"/descartar", nil, http.StatusNoContent)
	tel.rechazo("POST", rutaPedido(id)+"/descartar", nil, http.StatusNotFound, "no_existe", txtNoPedido)
	if n := consultar(t, p.dir, cuentaPedido); n != 0 {
		t.Errorf("el descartado sigue: %d", n)
	}
	if n := consultar(t, p.dir, `SELECT count(*) FROM log_auditoria WHERE accion = 'PEDIDO_BORRADOR' AND usuario_id = ? AND entidad_id = ?
		AND json_extract(detalle_json, '$.accion') = 'descarte'`, marta, id); n != 1 {
		t.Errorf("auditoría del descarte = %d", n)
	}
}

func TestCelular_PedidoClaveDosALaVez(t *testing.T) {
	p, tel, _ := conEncargado(t)
	cuerpo := conClave(pedidoCel(p.nuevoProveedor("Sur"), yogur(p), 2000), "p-doble")
	var (
		wg      sync.WaitGroup
		estados [2]int
		cuerpos [2]string
	)
	for i := range estados {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, b := tel.pedir("POST", "/api/celular/pedidos", cuerpo)
			estados[i], cuerpos[i] = s, string(b)
		}()
	}
	wg.Wait()
	if estados[0]+estados[1] != http.StatusCreated+http.StatusOK {
		t.Errorf("a la vez = %v %v; quiero un 201 y un 200", estados, cuerpos)
	}
	if n := consultar(t, p.dir, cuentaPedido); n != 1 {
		t.Errorf("pedidos = %d", n)
	}
}

func TestCelular_PedidoRechazos(t *testing.T) {
	p, tel, _ := conEncargado(t)
	sur, otro := p.nuevoProveedor("Sur"), p.nuevoProveedor("Otro")
	y := yogur(p)
	for campo, valor := range map[string]any{"incluye_costos": true, "estado": "ENVIADO", "pin": pinBueno, "texto_vista_previa": "x"} {
		cuerpo := conClave(pedidoCel(sur, y, 1000), "x-"+campo)
		cuerpo[campo] = valor
		tel.rechazo("POST", "/api/celular/pedidos", cuerpo, http.StatusBadRequest, "datos_invalidos", "")
	}
	tel.rechazo("POST", "/api/celular/pedidos", pedidoCel(sur, y, 1000), http.StatusBadRequest, "datos_invalidos", "")
	tel.rechazo("POST", "/api/celular/pedidos", conClave(pedidoCel(sur, y, 1500), "medio"),
		http.StatusBadRequest, "datos_invalidos", "Ese producto se pide en unidades enteras.")
	if s, b := p.post("/api/proveedores/"+itoa(otro)+"/baja", map[string]any{}); s >= 300 {
		t.Fatalf("baja = %d %s", s, b)
	}
	tel.rechazo("POST", "/api/celular/pedidos", conClave(pedidoCel(otro, y, 1000), "baja"),
		http.StatusConflict, "padre_inactivo", "El proveedor está dado de baja.")
	if n, a := consultar(t, p.dir, cuentaPedido), consultar(t, p.dir, auditPedido); n != 0 || a != 0 {
		t.Errorf("pedidos = %d, auditorías = %d", n, a)
	}
}

// RN-30: el Encargado ve y toca solo sus pedidos; el Dueño, todos los borradores. Lo enviado no se toca.
func TestCelular_PedidoAjenoYEnviado(t *testing.T) {
	p, tel, _ := conEncargado(t)
	sur := p.nuevoProveedor("Sur")
	y := yogur(p)
	id := tel.pedirAlProveedor(conClave(pedidoCel(sur, y, 2000), "p-1"))
	pedro, _ := otroEncargado(t, p, "Pedro", "6789")
	for _, c := range []struct {
		tel *telefono
		id  int64
	}{{pedro, id}, {tel, 9999}} {
		c.tel.rechazo("GET", rutaPedido(c.id), nil, http.StatusNotFound, "no_existe", txtNoPedido)
		c.tel.rechazo("PUT", rutaPedido(c.id), pedidoCel(sur, y, 9000), http.StatusNotFound, "no_existe", txtNoPedido)
		c.tel.rechazo("POST", rutaPedido(c.id)+"/descartar", nil, http.StatusNotFound, "no_existe", txtNoPedido)
	}
	r, crudo := pedro.pide("GET", "/api/celular/pedidos", nil, http.StatusOK)
	if l := lista(t, r, "pedidos"); len(l) != 0 {
		t.Errorf("Pedro ve pedidos ajenos: %s", crudo)
	}
	r, crudo = p.duenoTel.pide("GET", "/api/celular/pedidos", nil, http.StatusOK)
	if l := lista(t, r, "pedidos"); len(l) != 1 || l[0]["armado_por"] != "Marta" {
		t.Errorf("el Dueño = %s", crudo)
	}
	if s, b := p.post("/api/pedidos/"+itoa(id)+"/enviar", map[string]any{}); s != http.StatusOK {
		t.Fatalf("enviar en la PC = %d %s", s, b)
	}
	tel.rechazo("PUT", rutaPedido(id), pedidoCel(sur, y, 9000), http.StatusConflict, "pedido_no_editable", "")
	tel.rechazo("POST", rutaPedido(id)+"/descartar", nil, http.StatusConflict, "pedido_no_editable", "")
	r, _ = tel.pide("GET", "/api/celular/pedidos", nil, http.StatusOK)
	if l := lista(t, r, "pedidos"); len(l) != 0 {
		t.Errorf("el enviado sigue en la lista: %v", l)
	}
}

// RF-90: editar desde el celular conserva «incluye costos» y la cantidad sugerida guardada en la PC.
func TestCelular_PedidoEditarConservaLoDeLaPC(t *testing.T) {
	p := nuevoCatalogoPC(t)
	sur := p.nuevoProveedor("Sur")
	y := yogur(p)
	s, b := p.post("/api/pedidos", map[string]any{"proveedor_id": sur, "incluye_costos": true, "items": []map[string]any{
		{"producto_id": y, "cantidad_milesimas": 2000, "unidades_por_pack": 1, "cantidad_sugerida_milesimas": 7000}}})
	if s != http.StatusCreated {
		t.Fatalf("pedido en la PC = %d %s", s, b)
	}
	id := idDe(t, b, "")
	p.duenoTel.pide("PUT", rutaPedido(id), pedidoCel(sur, y, 4000), http.StatusOK)
	if n := consultar(t, p.dir, "SELECT count(*) FROM pedido_proveedor WHERE id = ? AND incluye_costos = 1", id); n != 1 {
		t.Errorf("se perdió incluye_costos")
	}
	if n := consultar(t, p.dir, `SELECT count(*) FROM pedido_proveedor_item WHERE pedido_id = ? AND cantidad_milesimas = 4000
		AND cantidad_sugerida_milesimas = 7000`, id); n != 1 {
		t.Errorf("se perdió la sugerida")
	}
	if n := consultar(t, p.dir, auditPedido); n != 0 {
		t.Errorf("auditoría del Dueño = %d; quiero 0", n)
	}
}
