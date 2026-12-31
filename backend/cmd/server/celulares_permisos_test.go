// T-AND1-02, tanda 2 (CP-105, RN-24, riesgo R8): lo que un Cajero recibe por cada ruta abierta al celular no trae costos.
// Cada tanda que abra rutas las suma a recorridoCajero.
package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"pos/backend/internal/shared/permisos"
)

// clavesConPlata devuelve las claves de costo, margen o ganancia que haya a cualquier nivel.
func clavesConPlata(v any) []string {
	var out []string
	switch x := v.(type) {
	case map[string]any:
		for k, hijo := range x {
			for _, mal := range []string{"costo", "margen", "ganancia"} {
				if strings.Contains(strings.ToLower(k), mal) {
					out = append(out, k)
					break
				}
			}
			out = append(out, clavesConPlata(hijo)...)
		}
	case []any:
		for _, hijo := range x {
			out = append(out, clavesConPlata(hijo)...)
		}
	}
	return out
}

func TestCelular_CajeroSinPlata_CP105(t *testing.T) {
	env, dir := envCelulares(t)
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{"stock_control_global": true}) // para el conteo
	p := conCelulares(t, arrancarCelulares(t, env, dir))
	id := p.producto("Yerba 500g", "NORMAL", 250_000, 200_000)
	p.cambiarPrecioPC(id, "Yerba 500g", 260_000, 210_000) // historial de precio y de costo
	const codigo = "7799001000011"
	if s, b := p.post("/api/productos/"+itoa(id)+"/codigos", map[string]any{"codigo": codigo, "unidades_por_pack": 1, "precio_pack_centavos": nil}); s != http.StatusCreated {
		t.Fatalf("código = %d %s", s, b)
	}
	et := p.producto("Otro", "NORMAL", 100_000, 50_000)
	n := itoa(id)
	ejecutar(t, p.dir, "UPDATE producto SET controla_stock = 1 WHERE id = ?", id)
	// La venta se cobra: turno abierto; y hay un cliente para mirar (T-AND1-02, tanda 4).
	venderPC{catalogoPC: p}.abrirTurno()
	// Con documento y teléfono: ninguna respuesta los puede traer (S1).
	cli := itoa(venderPC{catalogoPC: p}.deudorConDatos("Marta Giménez"))
	var venta ventaHTTP
	escanear := map[string]any{"codigo": codigo, "origen": "lector", "multiplicador": 1}

	sinSistema := func(clave string, m map[string]any) map[string]any {
		m["ventas"] = []map[string]any{venderPC{catalogoPC: p, yerba: id}.ventaCel(clave, haceHoras(1), 250_000, map[string]any{"usuario_id": p.anaID})}
		return m
	}

	recorridoCajero := []struct {
		patron, ruta string
		cuerpo       any
	}{
		{"GET /api/productos", "/api/productos", nil},
		{"GET /api/productos/{id}", "/api/productos/" + n, nil},
		{"GET /api/productos/{id}/codigos", "/api/productos/" + n + "/codigos", nil},
		{"GET /api/productos/{id}/foto", "/api/productos/" + n + "/foto", nil},
		{"GET /api/productos/{id}/historial-precios", "/api/productos/" + n + "/historial-precios", nil},
		{"GET /api/rubros", "/api/rubros", nil},
		{"GET /api/catalogo/ean/{codigo}", "/api/catalogo/ean/7790000000010", nil},
		{"GET /api/categorias", "/api/categorias", nil},
		{"GET /api/caja/consultor/{codigo}", "/api/caja/consultor/" + codigo + "?origen=lector", nil},
		{"POST /api/etiquetas", "/api/etiquetas", map[string]any{"producto_id": et}},
		{"GET /api/etiquetas", "/api/etiquetas", nil},
		{"GET /api/etiquetas/datos", "/api/etiquetas/datos?ids=1", nil},
		{"GET /api/etiquetas/modelos", "/api/etiquetas/modelos", nil},
		{"GET /api/etiquetas/modelos/{id}", "/api/etiquetas/modelos/1", nil},
		{"POST /api/etiquetas/imprimir", "/api/etiquetas/imprimir", map[string]any{"ids": []int64{1}}},
		{"POST /api/etiquetas/imprimir-modelo", "/api/etiquetas/imprimir-modelo", map[string]any{"modelo_id": 1, "etiquetas": []any{}}},
		{"POST /api/etiquetas/{id}/descartar", "/api/etiquetas/1/descartar", nil},
		{"POST /api/productos/{id}/faltante", "/api/productos/" + n + "/faltante", nil},
		{"GET /api/faltantes", "/api/faltantes", nil},
		{"DELETE /api/productos/{id}/faltante", "/api/productos/" + n + "/faltante", nil},
		{"POST /api/celular/productos/{id}/precio", "/api/celular/productos/" + n + "/precio", pedidoPrecio(270_000, 260_000, "p-1")},
		{"POST /api/celular/productos/{id}/precio-subido", "/api/celular/productos/" + n + "/precio-subido",
			map[string]any{"porcentaje_pb": 500, "precio_desde_centavos": 270_000}},
		{"POST /api/celular/productos", "/api/celular/productos", map[string]any{"nombre": "Pan", "precio_centavos": 100_000,
			"categoria_id": p.categoria(), "clave_solicitud": "p-2"}},

		{"GET /api/celular/copia/catalogo", "/api/celular/copia/catalogo", nil},
		{"GET /api/celular/copia/ofertas", "/api/celular/copia/ofertas", nil},
		{"GET /api/celular/copia/cuentas", "/api/celular/copia/cuentas", nil},
		{"GET /api/celular/copia/clientes", "/api/celular/copia/clientes", nil},
		{"GET /api/celular/caja", "/api/celular/caja", nil},
		{"GET /api/celular/cuentas-cobro", "/api/celular/cuentas-cobro", nil},
		{"GET /api/clientes", "/api/clientes", nil},
		{"GET /api/clientes/{id}", "/api/clientes/" + cli, nil},
		{"GET /api/caja/busqueda", "/api/caja/busqueda?tipo=nombre&texto=Yerba", nil},
		{"POST /api/caja/ticket/escanear", "/api/caja/ticket/escanear", escanear},
		{"POST /api/caja/ticket/productos", "/api/caja/ticket/productos", map[string]any{"producto_id": et}},
		{"POST /api/caja/ticket/pesables", "/api/caja/ticket/pesables", map[string]any{"producto_id": et, "gramos_milesimas": 100}},
		{"POST /api/caja/ticket/items/{id}/sumar", "/api/caja/ticket/items/1/sumar", nil},
		{"POST /api/caja/ticket/items/{id}/quitar", "/api/caja/ticket/items/1/quitar", nil},
		{"POST /api/caja/ticket/items/{id}/supr", "/api/caja/ticket/items/2/supr", nil},
		{"POST /api/caja/ticket/cliente", "/api/caja/ticket/cliente", map[string]any{"cliente_id": nil}},
		{"GET /api/caja/ticket", "/api/caja/ticket", nil},
		{"POST /api/caja/ticket/cobro-qr", "/api/caja/ticket/cobro-qr", map[string]any{}},
		{"GET /api/caja/ticket/cobro-qr", "/api/caja/ticket/cobro-qr", nil},
		{"POST /api/caja/ticket/cobro-qr/verificar", "/api/caja/ticket/cobro-qr/verificar", map[string]any{}},
		{"POST /api/caja/ticket/cobro-qr/cancelar", "/api/caja/ticket/cobro-qr/cancelar", map[string]any{}},
		{"POST /api/caja/ticket/cobro-transferencia", "/api/caja/ticket/cobro-transferencia", map[string]any{}},
		{"POST /api/caja/ticket/cobro-transferencia/confirmar", "/api/caja/ticket/cobro-transferencia/confirmar", map[string]any{"pago_id": 1}},
		{"POST /api/caja/ticket/cobrar", "/api/caja/ticket/cobrar", func() any {
			return cobro(venta, efectivo(venta.TotalFinalCentavos, venta.TotalFinalCentavos))
		}},
		{"GET /api/celular/ventas/{id}", "/api/celular/ventas/1", nil},
		{"POST /api/celular/ventas/{id}/imprimir", "/api/celular/ventas/1/imprimir", nil},
		{"POST /api/caja/ticket/cancelar", "/api/caja/ticket/cancelar", map[string]any{"motivo": "Error de carga"}},

		// Con un precio que ya cambió, para que la respuesta traiga la diferencia. Pasarlas pide el PIN del Dueño.
		{"POST /api/celular/ventas-sin-sistema/revisar", "/api/celular/ventas-sin-sistema/revisar", sinSistema("recorrido-1", map[string]any{})},
		{"POST /api/celular/ventas-sin-sistema/pasar", "/api/celular/ventas-sin-sistema/pasar", sinSistema("recorrido-1", map[string]any{"pin": pinBueno})},

		{"GET /api/clientes/deudores", "/api/clientes/deudores", nil},
		{"GET /api/clientes/{id}/movimientos", "/api/clientes/" + cli + "/movimientos", nil},
		{"GET /api/clientes/{id}/cobro-previa", "/api/clientes/" + cli + "/cobro-previa?monto=100000", nil},
		{"POST /api/clientes/{id}/pagos", "/api/clientes/" + cli + "/pagos", enEfectivo(clave1)},
		{"POST /api/clientes/{id}/pagos/{pago_id}/imprimir", "/api/clientes/" + cli + "/pagos/1/imprimir", nil},
		{"GET /api/clientes/{id}/cobro-integrado", "/api/clientes/" + cli + "/cobro-integrado", nil},
		{"POST /api/clientes/{id}/cobro-integrado", "/api/clientes/" + cli + "/cobro-integrado", map[string]any{}},
		{"POST /api/clientes/{id}/cobro-integrado/{iid}/verificar", "/api/clientes/" + cli + "/cobro-integrado/1/verificar", map[string]any{}},
		{"POST /api/clientes/{id}/cobro-integrado/{iid}/cancelar", "/api/clientes/" + cli + "/cobro-integrado/1/cancelar", map[string]any{}},
		{"GET /api/clientes/{id}/transferencia", "/api/clientes/" + cli + "/transferencia", nil},
		{"POST /api/clientes/{id}/transferencia", "/api/clientes/" + cli + "/transferencia", map[string]any{}},
		{"POST /api/clientes/{id}/transferencia/{eid}/confirmar", "/api/clientes/" + cli + "/transferencia/1/confirmar", map[string]any{"pago_mp_id": 1}},
		{"POST /api/clientes/{id}/transferencia/{eid}/revisar", "/api/clientes/" + cli + "/transferencia/1/revisar", map[string]any{}},
		{"POST /api/clientes/{id}/transferencia/{eid}/cancelar", "/api/clientes/" + cli + "/transferencia/1/cancelar", map[string]any{}},
		{"GET /api/cobros-recibidos", "/api/cobros-recibidos", nil},
		{"POST /api/cobros-recibidos/actualizar", "/api/cobros-recibidos/actualizar", map[string]any{}},
		{"GET /api/notas-turno", "/api/notas-turno", nil},
		{"POST /api/notas-turno", "/api/notas-turno", map[string]any{"texto": "Nota"}},
		{"POST /api/notas-turno/{id}/hecha", "/api/notas-turno/1/hecha", nil},
		{"GET /api/celular/control-gondola", "/api/celular/control-gondola", nil},
		{"POST /api/celular/anotaciones", "/api/celular/anotaciones", map[string]any{"anotaciones": []any{
			map[string]any{"clave": "9a1b7c1e-1111-4c1e-8c1e-111111111111", "tipo": "ETIQUETA", "hora": "2026-12-30T12:00:00.000Z", "producto_id": et}}}},
		// El conteo entero, en TestConteo_DesdeElCelular_CP116.
		{"GET /api/celular/conteo", "/api/celular/conteo", nil},
		{"GET /api/celular/conteo/productos/{id}", "/api/celular/conteo/productos/" + n, nil},
		{"POST /api/celular/conteo/renglones", "/api/celular/conteo/renglones", map[string]any{"clave_solicitud": "c-1",
			"conteo_id": 0, "producto_id": id, "modo": "CONTAR", "cantidad_milesimas": 3000}},
		{"POST /api/celular/conteo/{id}/descartar", "/api/celular/conteo/1/descartar", map[string]any{"hasta": 1}},
		{"POST /api/celular/conteo/{id}/aplicar", "/api/celular/conteo/1/aplicar", map[string]any{"hasta": 1, "pin": pinBueno}},
		// Después del POST de pagos, que usa clave1: así responde 200 y se revisan sus claves.
		{"GET /api/celular/pagos-cuenta/{clave_solicitud}", "/api/celular/pagos-cuenta/" + clave1, nil},
	}

	recorridas := map[string]bool{}
	for _, r := range recorridoCajero {
		recorridas[r.patron] = true
		if permisos.Celular[r.patron] != permisos.ConOperador {
			t.Errorf("%s no está abierta para el Cajero", r.patron)
			continue
		}
		metodo, _, _ := strings.Cut(r.patron, " ")
		cuerpo := r.cuerpo
		if armar, ok := cuerpo.(func() any); ok {
			// Justo antes de cobrar: el ticket con un solo ítem nuevo, para que la respuesta buena también se mire.
			venta = p.anaTel.ventaDelTicket(escanear)
			cuerpo = armar()
		}
		s, b := p.anaTel.pedir(metodo, r.ruta, cuerpo)
		if r.patron == "POST /api/caja/ticket/cobrar" && s != http.StatusOK {
			t.Errorf("cobrar = %d %s", s, b)
		}
		if s == http.StatusUnauthorized || s == http.StatusForbidden || s >= 500 || (metodo == "GET" && s != http.StatusOK && s != http.StatusNotFound) {
			t.Errorf("%s = %d %s", r.patron, s, b)
			continue
		}
		if datosPersonales(b) {
			t.Errorf("%s: trae el documento o el teléfono del cliente: %s", r.patron, b)
		}
		var v any
		if json.Unmarshal(b, &v) == nil {
			if mal := clavesConPlata(v); len(mal) != 0 {
				t.Errorf("%s: el Cajero recibe %v: %s", r.patron, mal, b)
			}
		}
	}
	// Solo el Dueño: el Cajero recibe sin_permiso.
	for _, r := range []struct{ patron, metodo, ruta string }{
		{"GET /api/productos/{id}/ventas-resumen", "GET", "/api/productos/" + n + "/ventas-resumen"},
		{"GET /api/salud/avisos", "GET", "/api/salud/avisos"},
		{"POST /api/catalogo/precio-sugerido", "POST", "/api/catalogo/precio-sugerido"},
		{"POST /api/celular/costos-vistos", "POST", "/api/celular/costos-vistos"},
		{"POST /api/celular/productos/{id}/foto", "POST", "/api/celular/productos/" + n + "/foto"},
		{"POST /api/productos/{id}/foto/quitar-fondo", "POST", "/api/productos/" + n + "/foto/quitar-fondo"},
		{"POST /api/productos/{id}/foto/volver", "POST", "/api/productos/" + n + "/foto/volver"},
		{"GET /api/ofertas/carteles", "GET", "/api/ofertas/carteles"},
		{"GET /api/ofertas/{id}/cartel", "GET", "/api/ofertas/1/cartel"},
		{"GET /api/carteles", "GET", "/api/carteles"},
		{"GET /api/carteles/modelos", "GET", "/api/carteles/modelos"},
		{"GET /api/carteles/modelos/{id}", "GET", "/api/carteles/modelos/1"},
		{"GET /api/carteles/modelos-fijos", "GET", "/api/carteles/modelos-fijos"},
		{"POST /api/carteles/imprimir", "POST", "/api/carteles/imprimir"},
		{"POST /api/carteles/{id}/imprimir", "POST", "/api/carteles/1/imprimir"},
		{"POST /api/carteles/{id}/descartar", "POST", "/api/carteles/1/descartar"},
		{"POST /api/ofertas/publicacion", "POST", "/api/ofertas/publicacion"},
		{"POST /api/ofertas/publicacion/texto-ia", "POST", "/api/ofertas/publicacion/texto-ia"},
		{"POST /api/ofertas/{id}/publicada", "POST", "/api/ofertas/1/publicada"},
		{"GET /api/celular/tablero", "GET", "/api/celular/tablero"},
		{"GET /api/informes/rentabilidad", "GET", "/api/informes/rentabilidad?desde=2026-12-30&hasta=2026-12-30"},
		{"GET /api/asistente/estado", "GET", "/api/asistente/estado"},
		{"POST /api/asistente/mensajes", "POST", "/api/asistente/mensajes"},
		{"POST /api/asistente/cancelar", "POST", "/api/asistente/cancelar"},
		{"GET /api/asistente/conversaciones", "GET", "/api/asistente/conversaciones"},
		{"GET /api/asistente/conversaciones/{id}", "GET", "/api/asistente/conversaciones/1"},
		{"GET /api/ia/estado", "GET", "/api/ia/estado"},
		{"GET /api/reposicion", "GET", "/api/reposicion"},
		{"GET /api/pedidos/encargo/opciones", "GET", "/api/pedidos/encargo/opciones"},
		{"POST /api/pedidos/{id}/encargar", "POST", "/api/pedidos/1/encargar"},
		{"GET /api/pedidos/{id}/encargo", "GET", "/api/pedidos/1/encargo"},
		{"GET /api/pedidos/{id}", "GET", "/api/pedidos/1"},
		{"POST /api/pedidos/{id}/enviar", "POST", "/api/pedidos/1/enviar"},
		{"GET /api/celular/pedidos/enviados", "GET", "/api/celular/pedidos/enviados"},
		{"GET /api/celular/pedidos/{id}/recepcion", "GET", "/api/celular/pedidos/1/recepcion"},
		{"POST /api/celular/pedidos/{id}/recepcion", "POST", "/api/celular/pedidos/1/recepcion"},
		{"POST /api/celular/pedidos/{id}/recepcion/fotos", "POST", "/api/celular/pedidos/1/recepcion/fotos"},
		// Solo quien tiene «Hace las compras» (RF-94); con el permiso, TestEncargo_*.
		{"GET /api/celular/copia/compras", "GET", "/api/celular/copia/compras"},
		{"POST /api/celular/compras/{id}/fotos", "POST", "/api/celular/compras/1/fotos"},
	} {
		recorridas[r.patron] = true
		s, b := p.anaTel.pedir(r.metodo, r.ruta, nil)
		quiereError(t, r.patron, s, b, http.StatusForbidden, "sin_permiso", "")
	}
	for patron, acceso := range permisos.Celular {
		if (acceso == permisos.ConOperador || acceso == permisos.SoloDueno) && !recorridas[patron] {
			t.Errorf("%s está abierta y no está en el recorrido", patron)
		}
	}

	for _, r := range [][2]string{
		{"GET", "/api/productos/" + n + "/resumen-ventas"}, {"GET", "/api/proveedores"},
		{"GET", "/api/productos/" + n + "/historial"}, {"PUT", "/api/productos/" + n}, {"GET", "/api/productos/total"},
		{"GET", "/api/ventas"}, {"GET", "/api/cuentas-cobro"},
		{"GET", "/api/catalogo/ean/7790000000010/foto-sugerida"},
	} {
		s, b := p.anaTel.pedir(r[0], r[1], nil)
		quiereError(t, r[0]+" "+r[1], s, b, http.StatusForbidden, "no_desde_celular", "")
	}
	if p.precioDe(et) != 100_000 {
		t.Errorf("cambió el precio de otro producto")
	}
}

// La ficha del Dueño suma proveedor, «Vendido en 7 días» y «Sugerido $»; el Cajero no recibe proveedor ni costos.
func TestCelular_FichaDelDueno(t *testing.T) {
	p := nuevoCatalogoPC(t)
	s, b := p.post("/api/proveedores", map[string]any{"nombre": "Lácteos del Sur", "cuit": nil, "telefono": nil,
		"contacto": nil, "dias_visita": nil, "notas": nil})
	if s != http.StatusCreated {
		t.Fatalf("proveedor = %d %s", s, b)
	}
	ficha := p.fichaPC("Queso cremoso", "NORMAL", 250_000, 200_000)
	ficha["proveedor_id"] = idDe(t, b, "")
	s, b = p.post("/api/productos", ficha)
	if s != http.StatusCreated {
		t.Fatalf("producto = %d %s", s, b)
	}
	n := itoa(idDe(t, b, ""))

	_, b = p.duenoTel.pedir("GET", "/api/productos/"+n, nil)
	if !strings.Contains(string(b), `"proveedor_nombre":"Lácteos del Sur"`) {
		t.Errorf("ficha del Dueño = %s", b)
	}
	s, b = p.anaTel.pedir("GET", "/api/productos/"+n, nil)
	if s != http.StatusOK || strings.Contains(string(b), "Lácteos") || strings.Contains(string(b), "proveedor_nombre") ||
		strings.Contains(string(b), "costo") {
		t.Errorf("ficha del Cajero = %d %s", s, b)
	}

	s, b = p.duenoTel.pedir("GET", "/api/productos/"+n+"/ventas-resumen", nil)
	if s != http.StatusOK || !strings.Contains(string(b), `"vendido_7_dias_milesimas":0`) {
		t.Errorf("ventas-resumen = %d %s", s, b)
	}
	s, b = p.duenoTel.pedir("POST", "/api/catalogo/precio-sugerido",
		map[string]any{"costo_centavos": 200_000, "categoria_id": p.categoria()})
	if s != http.StatusOK || !strings.Contains(string(b), `"precio_centavos"`) {
		t.Errorf("precio sugerido = %d %s", s, b)
	}
	for _, tel := range []*telefono{p.duenoTel, p.anaTel} {
		s, b = tel.pedir("GET", "/api/catalogo/ean/7790000000010", nil)
		if s != http.StatusOK || !strings.Contains(string(b), `"nombre"`) || strings.Contains(string(b), "costo") {
			t.Errorf("ean = %d %s", s, b)
		}
	}
}

// ventaDelTicket escanea y devuelve el ticket como quedó.
func (c *telefono) ventaDelTicket(escanear map[string]any) ventaHTTP {
	c.t.Helper()
	s, b := c.pedir("POST", "/api/caja/ticket/escanear", escanear)
	if s != http.StatusOK {
		c.t.Fatalf("escanear = %d %s", s, b)
	}
	return ventaDe(c.t, b)
}
