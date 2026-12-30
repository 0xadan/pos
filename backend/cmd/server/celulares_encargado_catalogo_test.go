// T-AND1-04, tanda 2: precios, alta con costo y comparación de costos del Encargado (RF-92, RF-99, RN-30, CP-124, CP-125).
package main

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// CP-125: cambia el precio nunca por debajo del costo ($1.900 con costo $1.500).
func TestCelular_EncargadoCambiaPrecio_CP125(t *testing.T) {
	p, tel, marta := conEncargado(t)
	id := p.producto("Yerba 500g", "NORMAL", 190_000, 150_000)
	tel.precio(id, pedidoPrecio(210_000, 190_000, "e-1")).ok(t)
	if n := consultar(t, p.dir, `SELECT count(*) FROM log_auditoria WHERE accion = 'PRECIO_CAMBIADO' AND usuario_id = ?`, marta); n != 1 || p.precioDe(id) != 210_000 {
		t.Errorf("PRECIO_CAMBIADO de Marta = %d, precio %d", n, p.precioDe(id))
	}
	tel.precio(id, pedidoPrecio(140_000, 210_000, "e-2")).error(t, http.StatusConflict, "precio_muy_bajo")
	if n := consultar(t, p.dir, `SELECT count(*) FROM log_auditoria WHERE accion = 'PRECIO_BAJO_RECHAZADO' AND usuario_id = ?`, marta); n != 1 || p.precioDe(id) != 210_000 {
		t.Errorf("rechazo anotado = %d, precio %d", n, p.precioDe(id))
	}
	tel.precio(id, pedidoPrecio(150_000, 210_000, "e-3")).ok(t)
	if p.precioDe(id) != 150_000 {
		t.Errorf("igual al costo: precio %d", p.precioDe(id))
	}
}

// CP-125 RF-93: el precio de un grupo es del Dueño.
func TestCelular_EncargadoNoCambiaGrupo_CP125(t *testing.T) {
	p, tel, _ := conEncargado(t)
	id := p.producto("Coca 2,25", "NORMAL", 365_000, 250_000)
	if s, b := p.post("/api/grupos-precio", map[string]any{"nombre": "Gaseosas", "producto_id": id}); s != http.StatusCreated {
		t.Fatalf("grupo = %d %s", s, b)
	}
	cuerpo := pedidoPrecio(399_000, 365_000, "g-1")
	cuerpo["confirmar_grupo"] = true
	tel.precio(id, cuerpo).error(t, http.StatusForbidden, "sin_permiso")
	if p.precioDe(id) != 365_000 {
		t.Errorf("cambió el grupo: %d", p.precioDe(id))
	}
}

// RN-30: el «+6 %» del Encargado respeta el costo como piso (ya lo ve).
func TestCelular_EncargadoPrecioSubidoConPiso(t *testing.T) {
	env, dir := envCelulares(t)
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{"redondeo_precio_multiplo_centavos": 5000})
	p := conCelulares(t, arrancarCelulares(t, env, dir))
	tel, _ := otroEncargado(t, p, "Marta", pinMarta)
	caro := p.producto("Aceite", "NORMAL", 100_000, 106_000)
	s, b := p.subir(tel, caro, 600, 100_000)
	if s != http.StatusOK || !contiene(b, `"precio_centavos":110000`) {
		t.Errorf("subido = %d %s; quiero 110000", s, b)
	}
}

func altaCon(p catalogoPC, nombre, clave string, precio, costo int64, iva int) map[string]any {
	m := map[string]any{"nombre": nombre, "precio_centavos": precio, "categoria_id": p.categoria(), "clave_solicitud": clave}
	if costo != 0 {
		m["costo_centavos"] = costo
	}
	if iva != 0 {
		m["costo_iva_pb"] = iva
	}
	return m
}

// RF-92 RN-30: el alta guarda el costo final; con IVA, el final es neto más IVA. Con y sin código de barras.
func TestCelular_EncargadoAltaConCosto_RF92(t *testing.T) {
	p, tel, _ := conEncargado(t)
	for i, c := range []struct {
		nombre, codigo string
		costo          int64
		iva            int
		final, neto    int64
	}{
		{"Final sin codigo", "", 150_000, 0, 150_000, 0},
		{"IVA 21 sin codigo", "", 100_000, 2100, 121_000, 100_000},
		{"IVA 10 sin codigo", "", 100_000, 1050, 110_500, 100_000},
		{"Final con codigo", "7790040000011", 150_000, 0, 150_000, 0},
		{"IVA 21 con codigo", "7790040000028", 100_000, 2100, 121_000, 100_000},
		{"IVA 10 con codigo", "7790040000035", 100_000, 1050, 110_500, 100_000},
	} {
		cuerpo := altaCon(p, c.nombre, "a-"+itoa(int64(i)), 210_000, c.costo, c.iva)
		if c.codigo != "" {
			cuerpo["codigo"] = c.codigo
		}
		r, crudo := tel.pide("POST", "/api/celular/productos", cuerpo, http.StatusCreated)
		sinDatosProhibidos(t, c.nombre, crudo)
		campos(t, c.nombre, objeto(t, r, "producto"), map[string]any{"costo_centavos": c.final})
		id := int64(objeto(t, r, "producto")["id"].(float64))
		if n := consultar(t, p.dir, `SELECT count(*) FROM producto WHERE id = ? AND costo_centavos = ? AND coalesce(costo_neto_centavos, 0) = ?`,
			id, c.final, c.neto); n != 1 {
			t.Errorf("%s: el costo guardado no es %d (neto %d)", c.nombre, c.final, c.neto)
		}
	}
	// Con otros impuestos, un solo redondeo y el desglose guardado: 1.200 + 21 % + 3 %. Con y sin código, y sin IVA.
	for i, c := range []struct {
		codigo     string
		iva, otros int
		final      int64
	}{{"", 2100, 300, 148_800}, {"7790040000059", 2100, 300, 148_800}, {"", 0, 300, 123_600}} {
		cuerpo := altaCon(p, "Con otros "+itoa(int64(i)), "o-"+itoa(int64(i)), 210_000, 120_000, c.iva)
		cuerpo["costo_otros_impuestos_pb"] = c.otros
		if c.codigo != "" {
			cuerpo["codigo"] = c.codigo
		}
		r, _ := tel.pide("POST", "/api/celular/productos", cuerpo, http.StatusCreated)
		id := int64(objeto(t, r, "producto")["id"].(float64))
		if n := consultar(t, p.dir, `SELECT count(*) FROM producto WHERE id = ? AND costo_centavos = ? AND costo_neto_centavos = 120000
			AND costo_iva_pb = ? AND costo_otros_pb = ?`, id, c.final, c.iva, c.otros); n != 1 {
			t.Errorf("otros impuestos %d: no quedó el costo %d con su desglose", i, c.final)
		}
	}
	// Precio igual al costo final: se crea.
	tel.pide("POST", "/api/celular/productos", altaCon(p, "Justo", "a-justo", 121_000, 100_000, 2100), http.StatusCreated)
}

// RF-92 RN-30: por debajo del costo final no se crea nada, tampoco para el Dueño.
func TestCelular_AltaBajoCosto(t *testing.T) {
	p, tel, _ := conEncargado(t)
	const foto = `SELECT (SELECT count(*) FROM producto) + 1000 * (SELECT count(*) FROM codigo_barra)
		+ 1000000 * (SELECT count(*) FROM solicitud_celular) + 1000000000 * (SELECT count(*) FROM cola_etiqueta)`
	antes := consultar(t, p.dir, foto)
	conCodigo := altaCon(p, "Con codigo", "b-3", 115_000, 100_000, 2100)
	conCodigo["codigo"] = "7790040000042"
	for _, c := range []struct {
		tel    *telefono
		cuerpo map[string]any
	}{
		{tel, altaCon(p, "Barato", "b-1", 140_000, 150_000, 0)},
		{tel, altaCon(p, "Barato con IVA", "b-2", 115_000, 100_000, 2100)},
		{tel, conCodigo},
		{p.duenoTel, altaCon(p, "Del dueño", "b-4", 140_000, 150_000, 0)},
	} {
		c.tel.rechazo("POST", "/api/celular/productos", c.cuerpo, http.StatusConflict, "precio_bajo_costo",
			"El precio queda por debajo del costo. No se creó.")
	}
	if despues := consultar(t, p.dir, foto); despues != antes {
		t.Errorf("quedó algo escrito: %d → %d", antes, despues)
	}
	tel.rechazo("POST", "/api/celular/productos", altaCon(p, "IVA raro", "b-5", 300_000, 100_000, 2700),
		http.StatusBadRequest, "datos_invalidos", "")
}

// RN-30 CP-105: el Cajero no manda costos en el alta.
func TestCelular_AltaConCostoDelCajero403(t *testing.T) {
	p := nuevoCatalogoPC(t)
	n := consultar(t, p.dir, "SELECT count(*) FROM producto")
	p.anaTel.rechazo("POST", "/api/celular/productos", altaCon(p, "Pan", "c-1", 210_000, 100_000, 0), http.StatusForbidden, "sin_permiso_costos", "")
	p.anaTel.rechazo("POST", "/api/celular/productos", altaCon(p, "Pan", "c-2", 210_000, 0, 2100), http.StatusForbidden, "sin_permiso_costos", "")
	if m := consultar(t, p.dir, "SELECT count(*) FROM producto"); m != n {
		t.Errorf("productos %d → %d", n, m)
	}
}

// RF-92: el costo entra en la huella de la clave.
func TestCelular_AltaClaveConOtroCosto(t *testing.T) {
	p, tel, _ := conEncargado(t)
	cuerpo := altaCon(p, "Pan", "d-1", 210_000, 100_000, 0)
	tel.pide("POST", "/api/celular/productos", cuerpo, http.StatusCreated)
	tel.pide("POST", "/api/celular/productos", cuerpo, http.StatusOK)
	cuerpo["costo_centavos"] = 120_000
	tel.rechazo("POST", "/api/celular/productos", cuerpo, http.StatusConflict, "clave_repetida", txtClaveRep)
}

// RF-99 CP-124: comparar costos entre proveedores, con la última compra y las listas viejas.
func TestCelular_EncargadoComparaCostos(t *testing.T) {
	p, tel, _ := conEncargado(t)
	id := p.producto("Yerba 500g", "NORMAL", 210_000, 150_000)
	ruta := "/api/celular/productos/" + itoa(id) + "/costos"

	r, crudo := tel.pide("GET", ruta, nil, http.StatusOK)
	sinDatosProhibidos(t, "costos sin listas", crudo)
	clavesDe(t, "costos", r, "producto_id", "costo_actual_centavos", "costo_actual_real", "cotizaciones", "ultima_compra")
	campos(t, "sin listas", r, map[string]any{"producto_id": id, "costo_actual_centavos": 150_000, "costo_actual_real": true, "ultima_compra": nil})
	if l := lista(t, r, "cotizaciones"); len(l) != 0 || !strings.Contains(crudo, `"cotizaciones":[]`) {
		t.Errorf("cotizaciones = %s; quiero []", crudo)
	}

	sur, andina := p.nuevoProveedor("Distribuidora Sur"), p.nuevoProveedor("Andina")
	if s, b := p.post("/api/compras", map[string]any{"clave_solicitud": "c-1", "proveedor_id": sur, "fecha": "2026-01-02",
		"numero_comprobante": nil, "aceptar_numero_repetido": false, "pedido_id": nil, "pago": nil, "iva_centavos": nil,
		"percepciones_centavos": nil, "descuento_centavos": nil, "lineas": []map[string]any{{"producto_id": id, "cantidad_milesimas": 2000,
			"costo_unitario_centavos": 145_000, "modo": "UNIDAD", "packs": 0, "unidades_por_pack": 0}}}); s >= 300 {
		t.Fatalf("compra = %d %s", s, b)
	}
	hoy := time.Now().AddDate(0, 0, -1).Format(time.DateOnly)
	vieja := time.Now().AddDate(0, 0, -45).Format(time.DateOnly)
	cargarLista(t, p, sur, id, "s", hoy, 140_000)
	cargarLista(t, p, andina, id, "a", vieja, 130_000)

	r, crudo = tel.pide("GET", ruta, nil, http.StatusOK)
	sinDatosProhibidos(t, "costos", crudo)
	ult := objeto(t, r, "ultima_compra")
	clavesDe(t, "ultima_compra", ult, "proveedor_nombre", "fecha", "costo_unitario_centavos")
	campos(t, "ultima_compra", ult, map[string]any{"proveedor_nombre": "Distribuidora Sur", "fecha": "2026-01-02", "costo_unitario_centavos": 145_000})
	l := lista(t, r, "cotizaciones")
	if len(l) != 2 {
		t.Fatalf("cotizaciones = %s", crudo)
	}
	por := map[any]map[string]any{}
	for _, c := range l {
		clavesDe(t, "cotización", c, "proveedor_id", "proveedor_nombre", "costo_unitario_centavos", "vigencia_desde", "es_mejor",
			"estimado", "precios_con_iva", "vieja", "costo_visto")
		por[c["proveedor_nombre"]] = c
	}
	campos(t, "Sur", por["Distribuidora Sur"], map[string]any{"proveedor_id": sur, "costo_unitario_centavos": 140_000,
		"vigencia_desde": hoy, "es_mejor": false, "vieja": false})
	campos(t, "Andina", por["Andina"], map[string]any{"proveedor_id": andina, "costo_unitario_centavos": 130_000,
		"vigencia_desde": vieja, "es_mejor": true, "vieja": true})

	tel.rechazo("GET", "/api/celular/productos/9999/costos", nil, http.StatusNotFound, "no_existe", "")
}

// cargarLista mete en la base una lista de proveedor de un solo renglón (la carga real pasa por la lectura con IA).
func cargarLista(t *testing.T, p catalogoPC, proveedor, producto int64, clave, vigencia string, costo int64) {
	t.Helper()
	const ahora = "2026-01-15T12:00:00.000Z"
	carga := ejecutar(t, p.dir, `INSERT INTO lista_proveedor_carga (lista_token, clave_solicitud, hash_solicitud, proveedor_id, usuario_id,
		dispositivo_id, vigencia_desde, items_guardados, created_at) VALUES (?, ?, ?, ?, ?, 1, ?, 1, ?)`,
		"t-"+clave, "k-"+clave, strings.Repeat("a", 64), proveedor, p.dueno(), vigencia, ahora)
	ejecutar(t, p.dir, `INSERT INTO lista_proveedor_item (carga_id, proveedor_id, producto_id, descripcion, unidades_por_pack,
		precio_costo_centavos, vigencia_desde, confianza_pb, created_at) VALUES (?, ?, ?, 'Yerba', 1, ?, ?, 10000, ?)`,
		carga, proveedor, producto, costo, vigencia, ahora)
}
