// Pendientes del rediseño de Productos (T-PC6-22, ADR 0086): juntar y sugerir grupos (RF-93), grupos con costo
// nuevo, «Para revisar» (RF-36, RF-45), ajustes y borrado de rubros (RF-54), stock inicial y «Avisar con»
// (RF-18, RF-19, RN-05) y el resumen de ventas de la ficha.
package http_test

import (
	"fmt"
	"testing"

	"pos/backend/internal/shared/operador"
)

func (a *api) alta(campos map[string]any) int64 {
	a.t.Helper()
	if _, ok := campos["categoria_id"]; !ok {
		campos["categoria_id"] = a.categoria("Almacén", "General")
	}
	controla, hay := campos["controla_stock"]
	delete(campos, "controla_stock")
	cuerpo := producto(campos)
	if hay {
		cuerpo["controla_stock"] = controla
	}
	return id(a.t, a.pedir("POST", "/api/productos", cuerpo).quiere(a.t, 201).objeto(a.t))
}

func (a *api) exec(consulta string, args ...any) {
	a.t.Helper()
	if _, err := a.base.Escritor().ExecContext(a.t.Context(), consulta, args...); err != nil {
		a.t.Fatal(err)
	}
}

// RF-93 CP-79: juntar toma el precio elegido y el costo más alto, con historial y etiqueta.
func TestHTTP_JuntarGrupo_RF93(t *testing.T) {
	a := nuevaAPI(t, true)
	p1 := a.alta(map[string]any{"nombre": "Oreo Original", "precio_venta_centavos": 120_000, "costo_centavos": 80_000})
	p2 := a.alta(map[string]any{"nombre": "Oreo Golden", "precio_venta_centavos": 125_000, "costo_centavos": 90_000})
	ruta := "/api/grupos-precio/juntar"
	cuerpo := func(nombre string, precio int64, ids ...int64) map[string]any {
		return map[string]any{"nombre": nombre, "producto_ids": ids, "precio_centavos": precio}
	}
	a.pedir("POST", ruta, cuerpo("Oreo", 99_000, p1, p2)).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", ruta, cuerpo("Oreo", 125_000, p1, p1)).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", ruta, cuerpo("Oreo", 125_000, p1, 9999)).quiereError(t, 404, "no_existe")

	g := a.pedir("POST", ruta, cuerpo("Oreo", 125_000, p1, p2)).quiere(t, 201).objeto(t)
	d := a.pedir("GET", rutaGrupo(id(t, g)), nil).quiere(t, 200).objeto(t)
	if num(t, d, "precio_venta_centavos") != 125_000 || num(t, d, "costo_centavos") != 90_000 || num(t, d, "cantidad_productos") != 2 {
		t.Errorf("grupo = %v", d)
	}
	var historial int
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM historial_precio WHERE producto_id = ?", p1).Scan(&historial); err != nil || historial != 2 {
		t.Errorf("historial de p1 = %d (%v); quiero precio y costo", historial, err)
	}
	p3 := a.alta(map[string]any{"nombre": "Oreo Chocolate", "precio_venta_centavos": 125_000})
	a.pedir("POST", ruta, cuerpo("Otro", 125_000, p1, p3)).quiereError(t, 409, "ya_en_grupo")
	a.pedir("POST", ruta, cuerpo("Oreo", 125_000, p3, a.alta(map[string]any{"nombre": "Libre", "tipo": "PESABLE", "precio_kg_centavos": 125_000, "plu": 101}))).
		quiereError(t, 409, "solo_normales")
}

// RF-93: sugiere productos de igual nombre y tamaño y distinto sabor, sin grupo.
func TestHTTP_GruposSugeridos_RF93(t *testing.T) {
	a := nuevaAPI(t, true)
	p1 := a.alta(map[string]any{"nombre": "Yogur Ser 190 g Frutilla", "precio_venta_centavos": 120_000})
	p2 := a.alta(map[string]any{"nombre": "Yogur Ser 190g Vainilla", "precio_venta_centavos": 125_000})
	a.alta(map[string]any{"nombre": "Yogur Ser 900 g Vainilla", "precio_venta_centavos": 400_000})
	a.alta(map[string]any{"nombre": "Coca 2,25 L", "precio_venta_centavos": 400_000})
	a.alta(map[string]any{"nombre": "Sprite 2,25 L", "precio_venta_centavos": 400_000})

	l := a.pedir("GET", "/api/grupos-precio/sugeridos", nil).quiere(t, 200).lista(t)
	if len(l) != 1 {
		t.Fatalf("sugeridos = %v", l)
	}
	if l[0]["nombre"] != "Yogur Ser 190 g" || l[0]["detalle"] != "Frutilla y Vainilla · de $1.200 a $1.250" {
		t.Errorf("sugerido = %v", l[0])
	}
	if got := fmt.Sprint(l[0]["producto_ids"]); got != fmt.Sprint([]int64{p1, p2}) {
		t.Errorf("ids = %s", got)
	}
}

// RF-93 RF-40: grupo cuyo costo subió con una compra sin que se tocara el precio.
func TestHTTP_GruposCostoNuevo_RF40(t *testing.T) {
	a := nuevaAPI(t, true)
	a.svc.FijarRedondeoPrecio(1000)
	pid := a.alta(map[string]any{"nombre": "Aceite", "precio_venta_centavos": 135_000, "costo_centavos": 100_000})
	g := a.crearGrupo("Aceites", pid)
	ruta := "/api/grupos-precio/costo-nuevo"
	if m := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t); len(m) != 0 {
		t.Fatalf("sin compra = %v", m)
	}
	a.reloj.Avanzar(24 * 3600e9)
	a.exec(`INSERT INTO historial_precio (producto_id, usuario_id, campo, valor_anterior_centavos, valor_nuevo_centavos, origen, fecha_hora, created_at)
		VALUES (?, ?, 'COSTO', 100000, 105000, 'COMPRA', '2026-12-01T12:00:00.000Z', '2026-12-01T12:00:00.000Z')`, pid, a.dueno)
	a.exec("UPDATE producto SET costo_centavos = 105000 WHERE id = ?", pid)
	a.exec("UPDATE grupo_precio SET costo_centavos = 105000 WHERE id = ?", id(t, g))

	m := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t)
	x, ok := m[fmt.Sprint(id(t, g))].(map[string]any)
	if !ok {
		t.Fatalf("costo nuevo = %v", m)
	}
	// 135.000 × 105/100 = 141.750 → al múltiplo $10 más cercano.
	if num(t, x, "costo_anterior_centavos") != 100_000 || num(t, x, "costo_nuevo_centavos") != 105_000 ||
		x["fecha_compra"] != "2026-12-01" || num(t, x, "precio_sugerido_centavos") != 142_000 {
		t.Errorf("costo nuevo = %v", x)
	}
	// Con el precio ya actualizado no se sugiere.
	a.reloj.Avanzar(48 * 3600e9)
	a.pedir("PUT", rutaGrupo(id(t, g)), map[string]any{"nombre": "Aceites", "precio_venta_centavos": 142_000, "confirmar_grupo": true}).quiere(t, 200)
	if m := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t); len(m) != 0 {
		t.Errorf("con precio nuevo = %v", m)
	}
}

// RF-36 RF-45: contadores de «Para revisar» y el filtro que abre cada uno.
func TestHTTP_ParaRevisar(t *testing.T) {
	a := nuevaAPI(t, true)
	sinCosto := a.alta(map[string]any{"nombre": "Sin costo", "precio_venta_centavos": 100_000})
	viejo := a.alta(map[string]any{"nombre": "Viejo", "precio_venta_centavos": 100_000, "costo_centavos": 50_000})
	a.exec("UPDATE producto SET precio_actualizado_en = '2026-01-01T00:00:00.000Z', foto_path = 'p2-abcd.jpg' WHERE id = ?", viejo)
	a.pedir("PUT", fmt.Sprintf("/api/productos/%d/vencimiento", viejo), map[string]any{"vence_el": a.reloj.Ahora().Format("2006-01-02")}).quiere(t, 200)

	l := a.pedir("GET", "/api/productos/para-revisar", nil).quiere(t, 200).lista(t)
	quiero := map[string]int64{"por_vencer": 1, "sin_costo": 1, "precio_viejo": 1, "sin_foto": 1}
	if len(l) != len(quiero) {
		t.Fatalf("para revisar = %v", l)
	}
	for _, f := range l {
		filtro := f["filtro"].(string)
		if num(t, f, "cantidad") != quiero[filtro] || f["texto"] == "" {
			t.Errorf("%s = %v", filtro, f)
		}
		r := a.pedir("GET", "/api/productos?revisar="+filtro, nil).quiere(t, 200).lista(t)
		if int64(len(r)) != quiero[filtro] {
			t.Errorf("lista %s = %d filas", filtro, len(r))
		}
		if n := num(t, a.pedir("GET", "/api/productos/total?revisar="+filtro, nil).quiere(t, 200).objeto(t), "total"); n != quiero[filtro] {
			t.Errorf("total %s = %d", filtro, n)
		}
	}
	if r := a.pedir("GET", "/api/productos?revisar=sin_foto", nil).quiere(t, 200).lista(t); id(t, r[0]) != sinCosto {
		t.Errorf("sin foto = %v", r)
	}
	a.pedir("GET", "/api/productos?revisar=otro", nil).quiereError(t, 400, "datos_invalidos")
	a.como(operador.RolCajero, false)
	a.pedir("GET", "/api/productos?revisar=sin_costo", nil).quiereError(t, 403, "sin_permiso")
}

// RF-54 RN-21: resumen, ajustes y borrado de rubros.
func TestHTTP_Rubros_ResumenAjustesBorrar_RF54(t *testing.T) {
	a := nuevaAPI(t, true)
	nuevo := id(t, a.pedir("POST", "/api/rubros", map[string]any{"nombre": "Kiosco"}).quiere(t, 201).objeto(t))
	cat := id(t, a.pedir("POST", "/api/categorias", map[string]any{"rubro_id": nuevo, "nombre": "Golosinas", "margen_objetivo_pb": 0}).quiere(t, 201).objeto(t))
	pid := a.alta(map[string]any{"nombre": "Alfajor", "categoria_id": cat, "precio_venta_centavos": 100_000})
	fila := func() map[string]any {
		for _, f := range a.pedir("GET", "/api/rubros/resumen", nil).quiere(t, 200).lista(t) {
			if id(t, f) == nuevo {
				return f
			}
		}
		return nil
	}
	if f := fila(); f == nil || f["color"] != nil || f["boton_en_caja"] != true || num(t, f, "productos") != 1 {
		t.Fatalf("resumen = %v", f)
	}
	ajustes := fmt.Sprintf("/api/rubros/%d/ajustes", nuevo)
	a.pedir("PUT", ajustes, map[string]any{"color": "#123456", "boton_en_caja": true}).quiereError(t, 400, "datos_invalidos")
	a.pedir("PUT", ajustes, map[string]any{"color": "#4A6FA5"}).quiereError(t, 400, "datos_invalidos")
	a.pedir("PUT", ajustes, map[string]any{"color": "#4A6FA5", "boton_en_caja": false}).quiere(t, 204)
	if f := fila(); f["color"] != "#4A6FA5" || f["boton_en_caja"] != false {
		t.Errorf("tras ajustes = %v", f)
	}
	ruta := fmt.Sprintf("/api/rubros/%d", nuevo)
	a.pedir("DELETE", ruta, nil).quiereError(t, 409, "tiene_activos")
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/baja", pid), nil).quiere(t, 204)
	a.exec("INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at) VALUES ('20123456786', 'x', '2026-11-30T12:00:00.000Z', '2026-11-30T12:00:00.000Z')")
	a.exec("INSERT INTO cuit_rubro (cuit, rubro_id, created_at) VALUES ('20123456786', ?, '2026-11-30T12:00:00.000Z')", nuevo)
	a.pedir("DELETE", ruta, nil).quiereError(t, 409, "rubro_en_cuit")
	a.exec("DELETE FROM cuit_rubro")
	a.pedir("DELETE", ruta, nil).quiere(t, 204)
	a.pedir("DELETE", ruta, nil).quiere(t, 204)
	if f := fila(); f != nil {
		t.Errorf("borrado sigue en el resumen: %v", f)
	}
	if c := a.pedir("GET", fmt.Sprintf("/api/categorias/%d", cat), nil).quiere(t, 200).objeto(t); c["activo"] != false {
		t.Errorf("categoría = %v; quiero de baja", c)
	}
	var n int
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM log_auditoria WHERE accion = 'RUBRO_BORRADO'").Scan(&n); err != nil || n != 1 {
		t.Errorf("auditoría = %d (%v)", n, err)
	}
}

// RF-19 RN-05: el stock inicial entra una sola vez.
func TestHTTP_StockInicial_RF19(t *testing.T) {
	a := nuevaAPI(t, true)
	a.conGlobal(true)
	a.como(operador.RolDueno, true)
	pid := a.alta(map[string]any{"nombre": "Yerba", "precio_venta_centavos": 100_000, "controla_stock": true})
	ruta := fmt.Sprintf("/api/productos/%d/stock/inicial", pid)
	cant := func(n int64) map[string]any { return map[string]any{"cantidad_milesimas": n} }
	a.pedir("POST", ruta, cant(0)).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", ruta, cant(12_000)).quiere(t, 204)
	a.pedir("POST", ruta, cant(12_000)).quiere(t, 204)
	a.pedir("POST", ruta, cant(5_000)).quiereError(t, 409, "stock_con_movimientos")
	g := a.pedir("GET", fmt.Sprintf("/api/productos/%d", pid), nil).quiere(t, 200).objeto(t)
	if num(t, g, "stock_milesimas") != 12_000 {
		t.Errorf("stock = %v", g["stock_milesimas"])
	}
	sin := a.alta(map[string]any{"nombre": "Sin control", "precio_venta_centavos": 100_000})
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/stock/inicial", sin), cant(1000)).quiereError(t, 409, "stock_no_controlado")
}

// RF-18 RF-19: «Avisar con» suma filas a Reposición sin tocar las demás; con el control apagado, nada.
func TestHTTP_StockMinimo_Reposicion_RF18(t *testing.T) {
	a := nuevaAPI(t, true)
	a.conGlobal(true)
	a.como(operador.RolDueno, true)
	pid := a.alta(map[string]any{"nombre": "Fideos", "precio_venta_centavos": 100_000, "controla_stock": true})
	ficha := fmt.Sprintf("/api/productos/%d", pid)
	ruta := ficha + "/stock-minimo"
	a.pedir("PUT", ruta, map[string]any{}).quiereError(t, 400, "datos_invalidos")
	a.pedir("PUT", ruta, map[string]any{"unidades": -1}).quiereError(t, 400, "datos_invalidos")
	filas := func() []any {
		return a.pedir("GET", "/api/reposicion", nil).quiere(t, 200).objeto(t)["sin_proveedor"].([]any)
	}
	if len(filas()) != 0 {
		t.Fatalf("sin mínimo = %v", filas())
	}
	a.pedir("PUT", ruta, map[string]any{"unidades": 6}).quiere(t, 204)
	if g := a.pedir("GET", ficha, nil).quiere(t, 200).objeto(t); num(t, g, "stock_minimo") != 6 {
		t.Errorf("ficha = %v", g["stock_minimo"])
	}
	l := filas()
	if len(l) != 1 {
		t.Fatalf("con mínimo = %v", l)
	}
	f := l[0].(map[string]any)
	if num(t, f, "vendido_milesimas") != 0 || num(t, f, "cantidad_sugerida_milesimas") != 6000 ||
		num(t, f, "stock_milesimas") != 0 || num(t, f, "stock_aviso_milesimas") != 6000 || num(t, f, "stock_minimo_milesimas") != 6000 {
		t.Errorf("fila = %v", f)
	}
	a.conGlobal(false)
	if len(filas()) != 0 {
		t.Errorf("con el control apagado = %v", filas())
	}
	a.conGlobal(true)
	a.pedir("PUT", ruta, map[string]any{"unidades": nil}).quiere(t, 204)
	if g := a.pedir("GET", ficha, nil).quiere(t, 200).objeto(t); g["stock_minimo"] != nil || len(filas()) != 0 {
		t.Errorf("borrado = %v, filas %v", g["stock_minimo"], filas())
	}
}

// RF-19 RF-41: vendido en el mes calendario y última compra no anulada.
func TestHTTP_ResumenVentasProducto(t *testing.T) {
	a := nuevaAPI(t, true)
	pid := a.alta(map[string]any{"nombre": "Leche", "precio_venta_centavos": 100_000})
	ruta := fmt.Sprintf("/api/productos/%d/resumen-ventas", pid)
	r := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t)
	if num(t, r, "vendido_mes_milesimas") != 0 || r["ultima_compra"] != nil {
		t.Errorf("sin datos = %v", r)
	}
	a.pedir("GET", "/api/productos/9999/resumen-ventas", nil).quiereError(t, 404, "no_existe")
}

// RF-93 RF-40: la suba de un producto suelto no se avisa en el grupo si el costo del grupo es otro.
func TestHTTP_GruposCostoNuevo_CostoDeOtroNoAvisa_RF40(t *testing.T) {
	a := nuevaAPI(t, true)
	a.svc.FijarRedondeoPrecio(1000)
	pa := a.alta(map[string]any{"nombre": "Yerba A", "precio_venta_centavos": 150_000, "costo_centavos": 80_000})
	a.reloj.Avanzar(24 * 3600e9)
	a.exec(`INSERT INTO historial_precio (producto_id, usuario_id, campo, valor_anterior_centavos, valor_nuevo_centavos, origen, fecha_hora, created_at)
		VALUES (?, ?, 'COSTO', 80000, 100000, 'COMPRA', '2026-12-01T12:00:00.000Z', '2026-12-01T12:00:00.000Z')`, pa, a.dueno)
	a.exec("UPDATE producto SET costo_centavos = 100000 WHERE id = ?", pa)
	pb := a.alta(map[string]any{"nombre": "Yerba B", "precio_venta_centavos": 150_000, "costo_centavos": 120_000})
	a.reloj.Avanzar(72 * 3600e9)
	a.pedir("POST", "/api/grupos-precio/juntar", map[string]any{"nombre": "Yerbas", "producto_ids": []int64{pa, pb}, "precio_centavos": 150_000}).quiere(t, 201)
	if m := a.pedir("GET", "/api/grupos-precio/costo-nuevo", nil).quiere(t, 200).objeto(t); len(m) != 0 {
		t.Errorf("costo nuevo = %v; quiero vacío", m)
	}
}

// RF-54: un rubro que usa una cuenta de cobro activa no se borra.
func TestHTTP_Rubros_BorrarConCuentaDeCobro_RF54(t *testing.T) {
	a := nuevaAPI(t, true)
	nuevo := id(t, a.pedir("POST", "/api/rubros", map[string]any{"nombre": "Kiosco"}).quiere(t, 201).objeto(t))
	a.exec("INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at) VALUES ('20123456786', 'x', '2026-11-30T12:00:00.000Z', '2026-11-30T12:00:00.000Z')")
	a.exec(`INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, rubro_id, created_at, updated_at)
		VALUES ('20123456786', 'MANUAL', 'Banco', 1, ?, '2026-11-30T12:00:00.000Z', '2026-11-30T12:00:00.000Z')`, nuevo)
	ruta := fmt.Sprintf("/api/rubros/%d", nuevo)
	a.pedir("DELETE", ruta, nil).quiereError(t, 409, "rubro_en_cuenta")
	a.exec("UPDATE cuenta_cobro SET activo = 0, deleted_at = '2026-11-30T12:00:00.000Z'")
	a.pedir("DELETE", ruta, nil).quiere(t, 204)
}

// RF-18: en el mínimo o abajo se sugiere lo mayor entre lo vendido y lo que falta.
func TestHTTP_StockMinimo_ReposicionConVentas_RF18(t *testing.T) {
	a := nuevaAPI(t, true)
	a.conGlobal(true)
	a.como(operador.RolDueno, true)
	alta := func(nombre string, minimo int) int64 {
		pid := a.alta(map[string]any{"nombre": nombre, "precio_venta_centavos": 100_000, "controla_stock": true})
		a.pedir("PUT", fmt.Sprintf("/api/productos/%d/stock-minimo", pid), map[string]any{"unidades": minimo}).quiere(t, 204)
		a.vender(pid, 2000, 1, a.reloj.Ahora())
		return pid
	}
	falta := alta("Falta más", 10) // sin stock: faltan 10, vendió 2.
	venta := alta("Vende más", 1)  // sin stock: falta 1, vendió 2.
	quiero := map[int64]int64{falta: 10_000, venta: 2000}
	filas := a.pedir("GET", "/api/reposicion", nil).quiere(t, 200).objeto(t)["sin_proveedor"].([]any)
	if len(filas) != len(quiero) {
		t.Fatalf("filas = %v", filas)
	}
	for _, x := range filas {
		f := x.(map[string]any)
		pid := num(t, f, "producto_id")
		if num(t, f, "cantidad_sugerida_milesimas") != quiero[pid] {
			t.Errorf("producto %d sugerida = %v; quiero %d", pid, f["cantidad_sugerida_milesimas"], quiero[pid])
		}
	}
}
