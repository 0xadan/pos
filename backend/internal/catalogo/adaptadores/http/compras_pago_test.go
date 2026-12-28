// RF-43, RF-65, RF-72, RF-66, RF-18 (compras: pago ligado, aplicar precios, lo que se le compra al proveedor,
// pedido mínimo y stock en la reposición), de punta a punta con SQLite temporal y reloj falso.
package http_test

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"pos/backend/internal/shared/operador"
)

func (a *api) compraConPago(clave string, prov int64, numero any, pago any, lineas ...map[string]any) respuesta {
	c := compra(clave, prov, numero, lineas...)
	if pago != nil {
		c["pago"] = pago
	}
	return a.pedir("POST", "/api/compras", c)
}

func pagoDe(t *testing.T, m map[string]any) map[string]any {
	t.Helper()
	p, _ := m["pago"].(map[string]any)
	return p
}

// RF-43 RF-65: «Queda a pagar» crea el pago de la agenda en la misma transacción, una sola vez.
func TestHTTP_Compra_PagoPendiente_RF43_RF65(t *testing.T) {
	a := nuevaAPI(t, true)
	prov, yerba := a.paraComprar()

	// Sin el campo, todo sigue igual: pago null y nada en la agenda.
	sin := a.compraConPago("c-0", prov, "A-0", nil, lineaUnidad(yerba, 1000, 1000)).quiere(t, 201).objeto(t)
	if v, ok := sin["pago"]; !ok || v != nil || a.contar("SELECT count(*) FROM pago_pendiente_proveedor") != 0 {
		t.Fatalf("sin pago = %v", sin)
	}

	// Con número: concepto «Compra del 30/11 · factura 0001-123», por el total (2 × $12,50 = 2500).
	pago := map[string]any{"estado": "PENDIENTE", "vence": "2026-12-30"}
	c := a.compraConPago("c-1", prov, "0001-123", pago, lineaUnidad(yerba, 2000, 1250)).quiere(t, 201).objeto(t)
	p := pagoDe(t, c)
	if p["estado"] != "PENDIENTE" || p["vence"] != "2026-12-30" {
		t.Errorf("pago de la compra = %v", c["pago"])
	}
	var concepto, vence string
	var monto, compraID int64
	if err := a.base.Lector().QueryRowContext(t.Context(),
		"SELECT concepto, monto_centavos, vence, compra_id FROM pago_pendiente_proveedor").Scan(&concepto, &monto, &vence, &compraID); err != nil {
		t.Fatal(err)
	}
	if concepto != "Compra del 30/11 · factura 0001-123" || monto != 2500 || vence != "2026-12-30" || compraID != id(t, c) {
		t.Errorf("pago = %q %d %s compra %d", concepto, monto, vence, compraID)
	}
	// Reintento con la misma clave: 200, la misma compra y ningún pago nuevo.
	rep := a.compraConPago("c-1", prov, "0001-123", pago, lineaUnidad(yerba, 2000, 1250)).quiere(t, 200).objeto(t)
	if id(t, rep) != id(t, c) || pagoDe(t, rep)["estado"] != "PENDIENTE" || a.contar("SELECT count(*) FROM pago_pendiente_proveedor") != 1 {
		t.Errorf("el reintento duplicó el pago: %v", rep)
	}
	// El pago está en la agenda.
	if lista := a.pedir("GET", "/api/pagos-pendientes", nil).quiere(t, 200).lista(t); len(lista) != 1 || lista[0]["concepto"] != concepto {
		t.Errorf("agenda = %v", lista)
	}

	// Sin número: «Compra del 30/11».
	a.compraConPago("c-2", prov, nil, map[string]any{"estado": "PENDIENTE", "vence": "2026-12-05"}, lineaUnidad(yerba, 1000, 700)).quiere(t, 201)
	var c2 string
	_ = a.base.Lector().QueryRowContext(t.Context(), "SELECT concepto FROM pago_pendiente_proveedor ORDER BY id DESC LIMIT 1").Scan(&c2)
	if c2 != "Compra del 30/11" {
		t.Errorf("concepto sin número = %q", c2)
	}

	// El detalle y la lista traen el pago.
	d := a.pedir("GET", fmt.Sprintf("/api/compras/%d", id(t, c)), nil).quiere(t, 200).objeto(t)
	if pagoDe(t, d)["vence"] != "2026-12-30" {
		t.Errorf("detalle = %v", d["pago"])
	}
	encontrada := false
	for _, it := range a.pedir("GET", "/api/compras", nil).quiere(t, 200).lista(t) {
		if id(t, it) == id(t, c) && pagoDe(t, it)["estado"] == "PENDIENTE" {
			encontrada = true
		}
	}
	if !encontrada {
		t.Error("la lista no trae el pago de la compra")
	}

	// Marcar Pagado en la agenda: la compra pasa a PAGADA (sin vence). Anular: sin dato.
	var pid int64
	_ = a.base.Lector().QueryRowContext(t.Context(), "SELECT id FROM pago_pendiente_proveedor WHERE compra_id = ?", id(t, c)).Scan(&pid)
	a.pedir("POST", fmt.Sprintf("/api/pagos-pendientes/%d/pagado", pid), nil).quiere(t, 200)
	d = a.pedir("GET", fmt.Sprintf("/api/compras/%d", id(t, c)), nil).quiere(t, 200).objeto(t)
	if p := pagoDe(t, d); p["estado"] != "PAGADA" || p["vence"] != nil {
		t.Errorf("compra con el pago pagado = %v", d["pago"])
	}
	var pid2 int64
	_ = a.base.Lector().QueryRowContext(t.Context(), "SELECT id FROM pago_pendiente_proveedor WHERE concepto = 'Compra del 30/11'").Scan(&pid2)
	a.pedir("POST", fmt.Sprintf("/api/pagos-pendientes/%d/anular", pid2), nil).quiere(t, 200)
	for _, it := range a.pedir("GET", "/api/compras", nil).quiere(t, 200).lista(t) {
		if id(t, it) != id(t, c) && id(t, it) != id(t, sin) {
			if it["pago"] != nil {
				t.Errorf("compra con el pago anulado = %v; quiero null", it["pago"])
			}
		}
	}
}

// RF-65: «Ya la pagué» no crea nada en la agenda; los datos inválidos no dejan rastro.
func TestHTTP_Compra_PagoPagadaEInvalido_RF65(t *testing.T) {
	a := nuevaAPI(t, true)
	prov, yerba := a.paraComprar()
	l := lineaUnidad(yerba, 1000, 1000)

	c := a.compraConPago("p-1", prov, nil, map[string]any{"estado": "PAGADA"}, l).quiere(t, 201).objeto(t)
	if p := pagoDe(t, c); p["estado"] != "PAGADA" || p["vence"] != nil || a.contar("SELECT count(*) FROM pago_pendiente_proveedor") != 0 {
		t.Errorf("PAGADA = %v", c["pago"])
	}
	d := a.pedir("GET", fmt.Sprintf("/api/compras/%d", id(t, c)), nil).quiere(t, 200).objeto(t)
	if pagoDe(t, d)["estado"] != "PAGADA" {
		t.Errorf("detalle PAGADA = %v", d["pago"])
	}

	for i, caso := range []struct {
		nombre string
		pago   any
		msj    string
	}{
		{"sin vence", map[string]any{"estado": "PENDIENTE"}, "Elegí cuándo vence el pago."},
		{"vence mal escrito", map[string]any{"estado": "PENDIENTE", "vence": "30/12/2026"}, "Elegí cuándo vence el pago."},
		{"vence imposible", map[string]any{"estado": "PENDIENTE", "vence": "2026-02-30"}, "Elegí cuándo vence el pago."},
		{"vence lejísimos", map[string]any{"estado": "PENDIENTE", "vence": "2030-01-01"}, "La fecha de vencimiento no es válida."},
		{"estado raro", map[string]any{"estado": "FIADA"}, "Elegí si ya la pagaste o si queda a pagar."},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			r := a.compraConPago("i-"+strconv.Itoa(i), prov, nil, caso.pago, l)
			r.quiereError(t, 400, "datos_invalidos")
			r.contiene(t, caso.msj)
		})
	}
	if a.contar("SELECT count(*) FROM compra") != 1 || a.contar("SELECT count(*) FROM pago_pendiente_proveedor") != 0 {
		t.Error("una compra inválida dejó rastro")
	}
}

// RF-72 RF-93: aplicar precios en una transacción, por cambiarPreciosTx (con grupo), con historial y etiqueta.
func TestHTTP_Compra_AplicarPrecios_RF72(t *testing.T) {
	a := nuevaAPI(t, true)
	prov := a.altaProveedor("Distribuidora Sur", nil)
	aceite := a.altaProducto("Aceite 900 ml", prov, 80000)
	arroz := a.altaProducto("Arroz 1 kg", prov, 50000)
	fuera := a.altaProducto("Yerba 1 kg", prov, 70000)
	c := a.compraConPago("ap-1", prov, nil, nil, lineaUnidad(aceite, 1000, 90000), lineaUnidad(arroz, 1000, 55000)).quiere(t, 201).objeto(t)
	ruta := fmt.Sprintf("/api/compras/%d/aplicar-precios", id(t, c))
	precios := func(ps ...[2]int64) map[string]any {
		l := []map[string]any{}
		for _, p := range ps {
			l = append(l, map[string]any{"producto_id": p[0], "precio_centavos": p[1]})
		}
		return map[string]any{"precios": l}
	}

	// Un producto que no es de la compra: 409 y no cambia nada.
	a.pedir("POST", ruta, precios([2]int64{aceite, 600000}, [2]int64{fuera, 600000})).quiereError(t, 409, "producto_fuera_de_compra")
	if num(t, a.productoPor(aceite), "precio_venta_centavos") != 500000 {
		t.Fatal("el 409 cambió un precio")
	}
	// Datos inválidos.
	a.pedir("POST", ruta, map[string]any{"precios": []any{}}).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", ruta, precios([2]int64{aceite, 600000}, [2]int64{aceite, 610000})).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", ruta, precios([2]int64{aceite, -5})).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/compras/99999/aplicar-precios", precios([2]int64{aceite, 600000})).quiereError(t, 404, "no_existe")

	// Los dos cambian: 200 {"cambiados": 2}, historial PRECIO y etiquetas pendientes.
	r := a.pedir("POST", ruta, precios([2]int64{aceite, 600000}, [2]int64{arroz, 520000})).quiere(t, 200).objeto(t)
	if num(t, r, "cambiados") != 2 {
		t.Errorf("respuesta = %v", r)
	}
	if num(t, a.productoPor(aceite), "precio_venta_centavos") != 600000 || num(t, a.productoPor(arroz), "precio_venta_centavos") != 520000 {
		t.Error("los precios no cambiaron")
	}
	if n := a.contar("SELECT count(*) FROM historial_precio WHERE campo = 'PRECIO' AND origen = 'MANUAL'"); n != 2 {
		t.Errorf("historial de precio = %d; quiero 2", n)
	}
	if n := a.contar("SELECT count(*) FROM cola_etiqueta WHERE estado = 'PENDIENTE' AND producto_id IN (?, ?)", aceite, arroz); n != 2 {
		t.Errorf("etiquetas pendientes = %d; quiero 2", n)
	}
	// Repetir: nada cambia, 409.
	a.pedir("POST", ruta, precios([2]int64{aceite, 600000}, [2]int64{arroz, 520000})).quiereError(t, 409, "precios_sin_cambio")
	// Uno igual y otro distinto: cuenta solo el que cambió.
	r = a.pedir("POST", ruta, precios([2]int64{aceite, 600000}, [2]int64{arroz, 530000})).quiere(t, 200).objeto(t)
	if num(t, r, "cambiados") != 1 {
		t.Errorf("respuesta con uno igual = %v", r)
	}
}

// RF-93: un producto de un grupo de precio cambia el precio de todo el grupo y el conteo lo dice.
func TestHTTP_Compra_AplicarPrecios_Grupo_RF93(t *testing.T) {
	a := nuevaAPI(t, true)
	prov := a.altaProveedor("Distribuidora Sur", nil)
	p1, p2, _ := a.cocaGrupoHTTP()
	c := a.compraConPago("g-1", prov, nil, nil, lineaUnidad(id(t, p1), 1000, 190000)).quiere(t, 201).objeto(t)
	r := a.pedir("POST", fmt.Sprintf("/api/compras/%d/aplicar-precios", id(t, c)),
		map[string]any{"precios": []map[string]any{{"producto_id": id(t, p1), "precio_centavos": 280000}}}).quiere(t, 200).objeto(t)
	if num(t, r, "cambiados") != 2 {
		t.Errorf("respuesta = %v; quiero 2 (el grupo)", r)
	}
	if num(t, a.productoPor(id(t, p2)), "precio_venta_centavos") != 280000 {
		t.Error("el hermano del grupo no cambió de precio")
	}
}

// RF-93 RF-72 (auditoría 2026-12-26, B-012): dos productos del mismo grupo de precio en una compra. Con precios
// distintos se rechaza nombrándolos y no cambia nada (antes ganaba el último, sin aviso, y contaba 4 cambios); con el
// mismo precio pasa y el grupo se cuenta una vez.
func TestHTTP_Compra_AplicarPrecios_MismoGrupo_B012(t *testing.T) {
	a := nuevaAPI(t, true)
	prov := a.altaProveedor("Distribuidora Sur", nil)
	p1, p2, _ := a.cocaGrupoHTTP()
	c := a.compraConPago("g-2", prov, nil, nil, lineaUnidad(id(t, p1), 1000, 190000), lineaUnidad(id(t, p2), 1000, 190000)).quiere(t, 201).objeto(t)
	ruta := fmt.Sprintf("/api/compras/%d/aplicar-precios", id(t, c))
	precios := func(a1, a2 int64) map[string]any {
		return map[string]any{"precios": []map[string]any{{"producto_id": id(t, p1), "precio_centavos": a1}, {"producto_id": id(t, p2), "precio_centavos": a2}}}
	}

	r := a.pedir("POST", ruta, precios(300000, 280000)).quiere(t, 409)
	r.contiene(t, `"codigo":"precios_de_grupo_distintos"`)
	r.contiene(t, "Coca-Cola 1,5 L Original")
	r.contiene(t, "Coca-Cola 1,5 L Zero")
	if num(t, a.productoPor(id(t, p1)), "precio_venta_centavos") != 250000 || num(t, a.productoPor(id(t, p2)), "precio_venta_centavos") != 250000 {
		t.Fatal("el rechazo cambió un precio")
	}
	if n := a.contar("SELECT count(*) FROM historial_precio WHERE origen = 'MANUAL' AND compra_id IS NULL AND producto_id IN (?, ?)", id(t, p1), id(t, p2)); n != 0 {
		t.Errorf("historial de la compra = %d; el rechazo no deja rastro", n)
	}

	// Con el mismo precio pasa: cambian los dos productos del grupo, contados una vez.
	res := a.pedir("POST", ruta, precios(280000, 280000)).quiere(t, 200).objeto(t)
	if num(t, res, "cambiados") != 2 {
		t.Errorf("respuesta = %v; quiero 2", res)
	}
	if num(t, a.productoPor(id(t, p1)), "precio_venta_centavos") != 280000 || num(t, a.productoPor(id(t, p2)), "precio_venta_centavos") != 280000 {
		t.Error("el grupo no quedó a $2.800")
	}
}

// RN-21: aplicar precios, lo que se le compra y el pedido mínimo son solo del Dueño.
func TestHTTP_Compras_Nuevas_SoloDueno(t *testing.T) {
	a := nuevaAPI(t, true)
	prov := a.altaProveedor("Distribuidora Sur", nil)
	a.como(operador.RolCajero, false)
	a.pedir("POST", "/api/compras/1/aplicar-precios", map[string]any{"precios": []any{}}).quiere(t, http.StatusForbidden)
	a.pedir("GET", fmt.Sprintf("/api/proveedores/%d/productos", prov), nil).quiere(t, http.StatusForbidden)
	a.pedir("PUT", fmt.Sprintf("/api/proveedores/%d/pedido-minimo", prov), map[string]any{"pedido_minimo_centavos": 1}).quiere(t, http.StatusForbidden)
}

// RF-66 RF-31 RF-19: lo que se le compra al proveedor, cada cuánto, la última compra y el stock.
func TestHTTP_ProveedorProductos_RF66(t *testing.T) {
	a := nuevaAPI(t, true)
	a.conGlobal(true)
	prov := a.altaProveedor("Distribuidora Sur", nil)
	otro := a.altaProveedor("Distribuidora Norte", nil)
	a.pedir("GET", fmt.Sprintf("/api/proveedores/%d/productos", prov), nil).quiere(t, 200).contiene(t, `{"productos":[]}`)
	a.pedir("GET", "/api/proveedores/999/productos", nil).quiereError(t, 404, "no_existe")

	cuerpo := producto(map[string]any{"nombre": "Aceite Cocinero 900 ml", "categoria_id": a.categoria("Almacén", "General"),
		"proveedor_id": prov, "costo_centavos": 80000, "precio_venta_centavos": 100000})
	cuerpo["controla_stock"] = true
	aceite := id(t, a.pedir("POST", "/api/productos", cuerpo).quiere(t, 201).objeto(t))
	arroz := a.altaProducto("Arroz 1 kg", prov, 50000)
	ajeno := a.altaProducto("Fideos", otro, 30000)

	// Aceite comprado el 1/11, el 21/11 y el 10/11 (fechas distintas: 1/11 a 21/11 son 20 días en 2 intervalos = 10).
	fechas := []struct {
		clave, fecha string
		costo        int64
	}{{"a1", "2026-11-01", 85000}, {"a2", "2026-11-21", 89000}, {"a3", "2026-11-11", 87000}}
	for _, f := range fechas {
		c := compra(f.clave, prov, nil, lineaUnidad(aceite, 1000, f.costo))
		c["fecha"] = f.fecha
		a.pedir("POST", "/api/compras", c).quiere(t, 201)
	}
	// Arroz una sola vez; el producto de otro proveedor no aparece.
	a.pedir("POST", "/api/compras", compra("r1", prov, nil, lineaUnidad(arroz, 5000, 50000))).quiere(t, 201)
	a.pedir("POST", "/api/compras", compra("f1", otro, nil, lineaUnidad(ajeno, 1000, 30000))).quiere(t, 201)

	// Stock del aceite: lo que se compró suma (3 unidades); se venden 5 en la semana: queda poco → por terminar.
	a.vender(aceite, 5000, 1, inicio)
	res := a.pedir("GET", fmt.Sprintf("/api/proveedores/%d/productos", prov), nil).quiere(t, 200).objeto(t)
	ps, _ := res["productos"].([]any)
	if len(ps) != 2 {
		t.Fatalf("productos = %v; quiero 2", res)
	}
	ac := ps[0].(map[string]any) // por nombre: Aceite antes que Arroz
	if num(t, ac, "id") != aceite || ac["nombre"] != "Aceite Cocinero 900 ml" || num(t, ac, "cada_dias") != 10 ||
		ac["ultima_compra"] != "2026-11-21" || num(t, ac, "costo_centavos") != 89000 || ac["stock_milesimas"] == nil || ac["por_terminar"] != true {
		t.Errorf("aceite = %v", ac)
	}
	ar := ps[1].(map[string]any)
	if num(t, ar, "id") != arroz || ar["cada_dias"] != nil || ar["ultima_compra"] != "2026-11-30" ||
		num(t, ar, "costo_centavos") != 50000 || ar["stock_milesimas"] != nil || ar["por_terminar"] != false {
		t.Errorf("arroz (sin control de stock, una compra) = %v", ar)
	}
}

// RF-66: el pedido mínimo viaja en las lecturas, en el alta y el PUT (ausente conserva, null borra) y en su PUT propio.
func TestHTTP_Proveedor_PedidoMinimo_RF66(t *testing.T) {
	a := nuevaAPI(t, true)
	cuerpo := sur()
	cuerpo["pedido_minimo_centavos"] = 8_000_000
	p := a.pedir("POST", "/api/proveedores", cuerpo).quiere(t, 201).objeto(t)
	pid := id(t, p)
	if num(t, p, "pedido_minimo_centavos") != 8_000_000 {
		t.Fatalf("alta = %v", p)
	}
	ruta := fmt.Sprintf("/api/proveedores/%d", pid)
	// PUT sin el campo: se conserva.
	if m := a.pedir("PUT", ruta, sur()).quiere(t, 200).objeto(t); num(t, m, "pedido_minimo_centavos") != 8_000_000 {
		t.Errorf("PUT sin el campo = %v", m)
	}
	// PUT con otro valor y con null.
	cuerpo["pedido_minimo_centavos"] = 9_000_000
	if m := a.pedir("PUT", ruta, cuerpo).quiere(t, 200).objeto(t); num(t, m, "pedido_minimo_centavos") != 9_000_000 {
		t.Errorf("PUT con valor = %v", m)
	}
	cuerpo["pedido_minimo_centavos"] = nil
	if m := a.pedir("PUT", ruta, cuerpo).quiere(t, 200).objeto(t); m["pedido_minimo_centavos"] != nil {
		t.Errorf("PUT con null = %v", m)
	}
	// PUT propio: 204; null borra; inválido 400.
	a.pedir("PUT", ruta+"/pedido-minimo", map[string]any{"pedido_minimo_centavos": 7_500_000}).quiere(t, 204)
	if m := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t); num(t, m, "pedido_minimo_centavos") != 7_500_000 {
		t.Errorf("GET = %v", m)
	}
	lista := a.pedir("GET", "/api/proveedores", nil).quiere(t, 200).lista(t)
	if len(lista) != 1 || num(t, lista[0], "pedido_minimo_centavos") != 7_500_000 {
		t.Errorf("lista = %v", lista)
	}
	for _, v := range []any{0, -5, 20_000_000_000, "ocho mil"} {
		a.pedir("PUT", ruta+"/pedido-minimo", map[string]any{"pedido_minimo_centavos": v}).quiereError(t, 400, "datos_invalidos")
		bad := sur()
		bad["pedido_minimo_centavos"] = v
		a.pedir("PUT", ruta, bad).quiereError(t, 400, "datos_invalidos")
	}
	a.pedir("PUT", ruta+"/pedido-minimo", map[string]any{"pedido_minimo_centavos": nil}).quiere(t, 204)
	if m := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t); m["pedido_minimo_centavos"] != nil {
		t.Errorf("GET tras borrar = %v", m)
	}
	a.pedir("PUT", ruta+"/pedido-minimo", map[string]any{}).quiereError(t, 400, "datos_invalidos")
	a.pedir("PUT", "/api/proveedores/999/pedido-minimo", map[string]any{"pedido_minimo_centavos": 5}).quiereError(t, 404, "no_existe")
	// Un proveedor nuevo sin el campo: null.
	if m := a.pedir("POST", "/api/proveedores", proveedor(map[string]any{"nombre": "Otro"})).quiere(t, 201).objeto(t); m["pedido_minimo_centavos"] != nil {
		t.Errorf("alta sin el campo = %v", m)
	}
}

// RF-18 RF-19: la reposición trae lo que queda y el aviso por renglón (null sin control de stock).
func TestHTTP_Reposicion_Stock_RF18(t *testing.T) {
	a := nuevaAPI(t, true)
	a.conGlobal(true)
	prov := a.altaProveedor("Distribuidora Sur", nil)
	cuerpo := producto(map[string]any{"nombre": "Aceite 900 ml", "categoria_id": a.categoria("Almacén", "General"),
		"proveedor_id": prov, "costo_centavos": 80000, "precio_venta_centavos": 100000})
	cuerpo["controla_stock"] = true
	aceite := id(t, a.pedir("POST", "/api/productos", cuerpo).quiere(t, 201).objeto(t))
	arroz := a.altaProducto("Arroz 1 kg", prov, 50000)
	c := compra("s-1", prov, nil, lineaUnidad(aceite, 10000, 80000))
	a.pedir("POST", "/api/compras", c).quiere(t, 201)
	a.vender(aceite, 4000, 1, inicio)
	a.vender(arroz, 2000, 1, inicio)

	rep := a.pedir("GET", "/api/reposicion", nil).quiere(t, 200).objeto(t)
	grupos, _ := rep["grupos"].([]any)
	if len(grupos) != 1 {
		t.Fatalf("reposición = %v", rep)
	}
	items, _ := grupos[0].(map[string]any)["items"].([]any)
	vistos := 0
	for _, x := range items {
		it := x.(map[string]any)
		switch num(t, it, "producto_id") {
		case aceite:
			vistos++
			// Sin «Avisar con» no hay límite de aviso (T-NUE-39).
			if num(t, it, "stock_milesimas") != 10000 || it["stock_aviso_milesimas"] != nil {
				t.Errorf("aceite = %v", it)
			}
		case arroz:
			vistos++
			if it["stock_milesimas"] != nil || it["stock_aviso_milesimas"] != nil {
				t.Errorf("arroz sin control de stock = %v", it)
			}
		}
	}
	if vistos != 2 {
		t.Errorf("renglones vistos = %d; quiero 2", vistos)
	}
	// Con el control global apagado, ninguno controla stock.
	a.conGlobal(false)
	rep = a.pedir("GET", "/api/reposicion", nil).quiere(t, 200).objeto(t)
	for _, x := range rep["grupos"].([]any)[0].(map[string]any)["items"].([]any) {
		if x.(map[string]any)["stock_milesimas"] != nil {
			t.Errorf("con el global apagado = %v", x)
		}
	}
}

// RF-18, RF-66 (T-NUE-39): lo sugerido va en packs enteros y el rubro del proveedor se guarda y se conserva.
func TestHTTP_Reposicion_PacksYRubro(t *testing.T) {
	a := nuevaAPI(t, true)
	prov := id(t, a.pedir("POST", "/api/proveedores", conRubro(proveedor(map[string]any{"nombre": "Sur"}), "Fiambres")).quiere(t, 201).objeto(t))
	ruta := fmt.Sprintf("/api/proveedores/%d", prov)
	if m := a.pedir("PUT", ruta, proveedor(map[string]any{"nombre": "Sur"})).quiere(t, 200).objeto(t); m["rubro"] != "Fiambres" {
		t.Errorf("sin el campo se conserva: %v", m)
	}
	if m := a.pedir("PUT", ruta, conRubro(proveedor(map[string]any{"nombre": "Sur"}), nil)).quiere(t, 200).objeto(t); m["rubro"] != nil {
		t.Errorf("null lo borra: %v", m)
	}
	coca := a.altaProducto("Coca", prov, 50000)
	a.pedir("POST", "/api/compras", compra("p-1", prov, nil, lineaPack(coca, 2, 6, 300000))).quiere(t, 201)
	a.vender(coca, 7000, 1, inicio)
	rep := a.pedir("GET", "/api/reposicion", nil).quiere(t, 200).objeto(t)
	it := rep["grupos"].([]any)[0].(map[string]any)["items"].([]any)[0].(map[string]any)
	pack := num(t, it, "unidades_por_pack")
	// 7 vendidas con pack de 6: 2 packs.
	if pack != 6 || num(t, it, "cantidad_sugerida_milesimas") != 12000 {
		t.Errorf("renglón = %v", it)
	}
}

func conRubro(m map[string]any, rubro any) map[string]any {
	m["rubro"] = rubro
	return m
}
