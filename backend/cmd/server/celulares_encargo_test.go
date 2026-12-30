// T-AND2-03, RF-78, RF-94, RN-27, CP-106 a CP-108 con el servidor entero: el Dueño manda un pedido, quien compra lo
// responde desde su celular y al terminar nada de eso movió la caja, los costos ni los precios.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

const rutaCompras = "/api/celular/copia/compras"

type encargoPC struct {
	catalogoPC
	id          int64
	fideos, sal int64 // renglones: 24 fideos en packs de 12 ($1.000 c/u) y 6 sales sueltas ($500 c/u)
	itF, itS    int64
}

func (p catalogoPC) hacerCompras(t *testing.T, id int64, si bool) {
	t.Helper()
	if s, b := p.put(fmt.Sprintf("/api/usuarios/%d/permisos", id), map[string]any{"descuentos": false, "abrir_cajon": false,
		"devoluciones": false, "compras": si, "pin": pinBueno}); s != http.StatusNoContent {
		t.Fatalf("permiso de compras = %d %s", s, b)
	}
}

func (p catalogoPC) borradorDe(t *testing.T, items ...map[string]any) int64 {
	t.Helper()
	prov := p.nuevoProveedor(fmt.Sprintf("Makro %d", time.Now().UnixNano()))
	s, b := p.post("/api/pedidos", map[string]any{"proveedor_id": prov, "incluye_costos": false, "items": items})
	if s != http.StatusCreated {
		t.Fatalf("pedido = %d %s", s, b)
	}
	return idDe(t, b, "")
}

func (p catalogoPC) encargo(comprador int64, clave string) map[string]any {
	return map[string]any{"comprador_id": comprador, "tope_centavos": 5_000_000, "efectivo_centavos": 3_000_000,
		"consultar_desde_pb": 1000, "incluye_costos": true, "clave_solicitud": clave}
}

// conEncargo deja un pedido mandado al celular de Ana, que ya tiene «Hace las compras».
func conEncargo(t *testing.T) encargoPC {
	t.Helper()
	p := encargoPC{catalogoPC: nuevoCatalogoPC(t)}
	p.fideos, p.sal = p.producto("Fideos Matarazzo 500 g", "NORMAL", 150_000, 100_000), p.producto("Sal fina", "NORMAL", 80_000, 50_000)
	p.id = p.borradorDe(t, map[string]any{"producto_id": p.fideos, "cantidad_milesimas": 24_000, "unidades_por_pack": 12, "motivo": "SE_VENDE"},
		map[string]any{"producto_id": p.sal, "cantidad_milesimas": 6_000, "unidades_por_pack": 1})
	if s, b := p.post("/api/productos/"+itoa(p.sal)+"/faltante", map[string]any{"nivel": "POCO"}); s != http.StatusCreated {
		t.Fatalf("queda poco = %d %s", s, b)
	}
	p.hacerCompras(t, p.anaID, true)
	r, _ := p.duenoTel.pide("POST", p.ruta("encargar"), p.encargo(p.anaID, "enc-1"), http.StatusCreated)
	for _, x := range lista(t, r, "renglones") {
		if int64(x["producto_id"].(float64)) == p.fideos {
			p.itF = int64(x["id"].(float64))
		} else {
			p.itS = int64(x["id"].(float64))
		}
	}
	return p
}

func (p encargoPC) ruta(que string) string { return fmt.Sprintf("/api/pedidos/%d/%s", p.id, que) }

func (p encargoPC) responde(clave string, item int64, resultado string, cantidad, bulto, precio int64, mas ...any) map[string]any {
	m := map[string]any{"clave": clave, "tipo": "COMPRA_RESPUESTA", "hora": time.Now().UTC().Format(time.RFC3339Nano), "pedido_id": p.id,
		"item_id": item, "resultado": resultado, "cantidad_milesimas": cantidad, "unidades_por_bulto": bulto, "precio_bulto_centavos": precio}
	for i := 0; i < len(mas); i += 2 {
		m[mas[i].(string)] = mas[i+1]
	}
	return m
}

func (p encargoPC) termina(clave string, gastado int64) map[string]any {
	return map[string]any{"clave": clave, "tipo": "COMPRA_TERMINADA", "hora": time.Now().UTC().Format(time.RFC3339Nano),
		"pedido_id": p.id, "gastado_centavos": gastado}
}

// sube manda una anotación y exige su estado y su motivo (vacío si no se rechaza).
func (p encargoPC) sube(tel *telefono, a map[string]any, estado, motivo string) {
	p.t.Helper()
	r, crudo := tel.pide("POST", rutaAnotaciones, map[string]any{"anotaciones": []map[string]any{a}}, http.StatusOK)
	x := lista(p.t, r, "resultados")[0]
	if x["estado"] != estado || (motivo != "" && x["motivo"] != motivo) {
		p.t.Errorf("%v = %s; quiero %s %q", a["clave"], crudo, estado, motivo)
	}
}

// CP-107: la recibe solo quien la va a hacer, con el motivo de cada renglón y sin el precio de venta.
func TestEncargo_LaRecibeQuienCompra_CP107(t *testing.T) {
	p := conEncargo(t)
	r, crudo := p.anaTel.pide("GET", rutaCompras, nil, http.StatusOK)
	cs := lista(t, r, "compras")
	if len(cs) != 1 {
		t.Fatalf("compras = %s", crudo)
	}
	campos(t, "compra", cs[0], map[string]any{"pedido_id": p.id, "comprador_id": p.anaID, "tope_centavos": 5_000_000,
		"efectivo_centavos": 3_000_000, "consultar_desde_pb": 1000, "incluye_costos": true})
	for _, x := range lista(t, cs[0], "renglones") {
		quiero := map[string]any{"motivo": "SE_VENDE", "cantidad_milesimas": 24_000, "unidades_por_bulto": 12, "ultimo_costo_centavos": 100_000, "respuesta": nil}
		if int64(x["id"].(float64)) == p.itS { // agregada a mano: toma el motivo de lo anotado
			quiero = map[string]any{"motivo": "QUEDA_POCO", "cantidad_milesimas": 6_000, "unidades_por_bulto": 1, "ultimo_costo_centavos": 50_000, "respuesta": nil}
		}
		campos(t, "renglón", x, quiero)
	}
	sinDatosProhibidos(t, "compras", crudo)
	if strings.Contains(crudo, "precio_venta") || strings.Contains(crudo, "150000") {
		t.Errorf("trae el precio de venta: %s", crudo)
	}

	// La app sabe quién hace las compras sin probar: RF-94.
	if ana, dueno := p.anaTel.operador()["compras"], p.duenoTel.operador()["compras"]; ana != true || dueno != true {
		t.Errorf("compras de la sesión: Ana %v, Dueño %v", ana, dueno)
	}
	p.hacerCompras(t, p.anaID, false)
	if v := p.anaTel.operador()["compras"]; v != false {
		t.Errorf("sin el permiso, compras = %v", v)
	}
	p.hacerCompras(t, p.anaID, true)

	// El Dueño no es quien compra: su lista está vacía y no puede responder por Ana.
	r, _ = p.duenoTel.pide("GET", rutaCompras, nil, http.StatusOK)
	if len(lista(t, r, "compras")) != 0 {
		t.Errorf("el Dueño recibe la compra de Ana: %v", r)
	}
	p.sube(p.duenoTel, p.responde("d-1", p.itS, "NO_HABIA", 0, 1, 0), "RECHAZADA", "Esta compra se la mandaron a otra persona.")
	p.duenoTel.rechazo("POST", fmt.Sprintf("/api/celular/compras/%d/fotos", p.id), nil, http.StatusForbidden, "sin_permiso", "Esta compra se la mandaron a otra persona.")

	// Sin el permiso no baja nada ni responde.
	p.hacerCompras(t, p.anaID, false)
	const sin = "No tenés permiso para hacer las compras. Pedíselo al Dueño."
	p.anaTel.rechazo("GET", rutaCompras, nil, http.StatusForbidden, "sin_permiso", sin)
	p.sube(p.anaTel, p.responde("s-1", p.itS, "NO_HABIA", 0, 1, 0), "RECHAZADA", sin)
	if s, b := p.anaTel.subir(fmt.Sprintf("/api/celular/compras/%d/fotos", p.id), pngDeCartel(t)); s != http.StatusForbidden {
		t.Errorf("foto sin permiso = %d %s", s, b)
	}
	if n := consultar(t, p.dir, "SELECT (SELECT count(*) FROM pedido_encargo_respuesta) + (SELECT count(*) FROM pedido_encargo_foto)"); n != 0 {
		t.Errorf("guardó %d filas sin permiso", n)
	}
}

// RF-94: un PUT sin «compras» lo deja como estaba, y un Encargado no llega a estas rutas ni aparece para elegir.
func TestEncargo_PermisoYEncargado_RF94(t *testing.T) {
	p, marta, martaID := conEncargado(t)
	p.hacerCompras(t, p.anaID, true)
	if s, b := p.put(fmt.Sprintf("/api/usuarios/%d/permisos", p.anaID), map[string]any{"descuentos": true, "abrir_cajon": false,
		"devoluciones": false, "pin": pinBueno}); s != http.StatusNoContent {
		t.Fatalf("permisos = %d %s", s, b)
	}
	if n := consultar(t, p.dir, "SELECT puede_comprar + puede_descuentos FROM usuario WHERE id = ?", p.anaID); n != 2 {
		t.Errorf("permisos encendidos = %d; quiero 2", n)
	}
	r, _ := p.duenoTel.pide("GET", "/api/pedidos/encargo/opciones", nil, http.StatusOK)
	var ids []int64
	for _, c := range lista(t, r, "compradores") {
		ids = append(ids, int64(c["id"].(float64)))
	}
	slices.Sort(ids)
	quiero := []int64{p.dueno(), p.anaID}
	slices.Sort(quiero)
	if !slices.Equal(ids, quiero) || r["ultimo"] != nil || r["consultar_desde_pb"] != 1000.0 {
		t.Errorf("opciones = %v; quiero compradores %v, sin último y 1000", r, quiero)
	}
	id := p.borradorDe(t, map[string]any{"producto_id": p.producto("Sal", "NORMAL", 80_000, 50_000), "cantidad_milesimas": 1000, "unidades_por_pack": 1})
	ruta := fmt.Sprintf("/api/pedidos/%d/encargar", id)
	p.duenoTel.rechazo("POST", ruta, p.encargo(martaID, "m-1"), http.StatusConflict, "no_puede_comprar", "")
	for _, x := range [][2]string{{"GET", rutaCompras}, {"POST", "/api/celular/compras/1/fotos"}, {"POST", ruta},
		{"GET", "/api/pedidos/encargo/opciones"}, {"GET", fmt.Sprintf("/api/pedidos/%d/encargo", id)}, {"GET", "/api/reposicion"}} {
		marta.rechazo(x[0], x[1], nil, http.StatusForbidden, "sin_permiso", "")
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM pedido_proveedor WHERE id = ? AND estado = 'BORRADOR'", id); n != 1 {
		t.Error("el pedido dejó de ser un borrador")
	}
}

// RF-90: el Dueño también le manda el pedido al proveedor desde su celular; nadie más llega a esas rutas.
func TestPedidoAlProveedor_DesdeElCelularDelDueno_RF90(t *testing.T) {
	p, marta, _ := conEncargado(t)
	id := p.borradorDe(t, map[string]any{"producto_id": p.producto("Sal", "NORMAL", 80_000, 50_000), "cantidad_milesimas": 6000, "unidades_por_pack": 1})
	ver, enviar := fmt.Sprintf("/api/pedidos/%d", id), fmt.Sprintf("/api/pedidos/%d/enviar", id)
	cuerpo := map[string]any{"incluye_costos": false, "medio": "WHATSAPP"}
	for _, x := range [][2]string{{"GET", ver}, {"POST", enviar}} {
		marta.rechazo(x[0], x[1], cuerpo, http.StatusForbidden, "sin_permiso", "")
		p.anaTel.rechazo(x[0], x[1], cuerpo, http.StatusForbidden, "sin_permiso", "")
	}
	if r, _ := p.duenoTel.pide("GET", ver, nil, http.StatusOK); r["telefono_valido"] != true || r["estado"] != "BORRADOR" {
		t.Fatalf("pedido = %v", r)
	}
	r, _ := p.duenoTel.pide("POST", enviar, cuerpo, http.StatusOK)
	url, _ := r["url_whatsapp"].(string)
	if r["estado"] != "ENVIADO" || !strings.HasPrefix(url, "https://wa.me/549") || strings.Contains(url, "500") {
		t.Errorf("enviado = %v; quiero ENVIADO, con enlace y sin costos", r)
	}
	p.duenoTel.rechazo("POST", enviar, cuerpo, http.StatusConflict, "pedido_ya_enviado", "")
}

// RN-21: se manda una sola vez, queda auditado y ya no se puede cambiar.
func TestEncargo_MandarUnaVez(t *testing.T) {
	p := conEncargo(t)
	p.duenoTel.pide("POST", p.ruta("encargar"), p.encargo(p.anaID, "enc-1"), http.StatusOK)
	otro := p.encargo(p.anaID, "enc-1")
	otro["tope_centavos"] = 1
	p.duenoTel.rechazo("POST", p.ruta("encargar"), otro, http.StatusConflict, "clave_repetida", "")
	p.duenoTel.rechazo("POST", p.ruta("encargar"), p.encargo(p.anaID, "enc-2"), http.StatusConflict, "pedido_ya_enviado", "")
	for que, m := range map[string]map[string]any{"sin tope": {"tope_centavos": 0}, "efectivo negativo": {"efectivo_centavos": -1},
		"sin porcentaje": {"consultar_desde_pb": 0}, "sin comprador": {"comprador_id": 0}} {
		mal := p.encargo(p.anaID, "enc-mal")
		for k, v := range m {
			mal[k] = v
		}
		if s, b := p.duenoTel.pedir("POST", p.ruta("encargar"), mal); s != http.StatusBadRequest {
			t.Errorf("%s = %d %s; quiero 400", que, s, b)
		}
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM log_auditoria WHERE accion = 'PEDIDO_ENCARGADO' AND entidad_id = ?", p.id); n != 1 {
		t.Errorf("auditoría = %d; quiero 1", n)
	}
	if n := consultar(t, p.dir, `SELECT count(*) FROM pedido_proveedor WHERE id = ? AND estado = 'ENVIADO' AND medio_envio IS NULL
		AND contacto_envio IS NULL AND llega IS NULL AND total_estimado_centavos = 2700000`, p.id); n != 1 {
		t.Error("el pedido no quedó enviado sin medio ni contacto, con total $27.000")
	}
	r, _ := p.duenoTel.pide("GET", "/api/pedidos/encargo/opciones", nil, http.StatusOK)
	campos(t, "último", objeto(t, r, "ultimo"), map[string]any{"comprador_id": p.anaID, "tope_centavos": 5_000_000, "efectivo_centavos": 3_000_000,
		"consultar_desde_pb": 1000, "incluye_costos": true})
}

// «Sin costos»: el último costo no baja al celular de quien compra; el Dueño lo sigue viendo.
func TestEncargo_SinCostos(t *testing.T) {
	p := nuevoCatalogoPC(t)
	p.hacerCompras(t, p.anaID, true)
	id := p.borradorDe(t, map[string]any{"producto_id": p.producto("Sal", "NORMAL", 80_000, 50_000), "cantidad_milesimas": 1000, "unidades_por_pack": 1})
	e := p.encargo(p.anaID, "sc-1")
	e["incluye_costos"] = false
	r, _ := p.duenoTel.pide("POST", fmt.Sprintf("/api/pedidos/%d/encargar", id), e, http.StatusCreated)
	campos(t, "para el Dueño", lista(t, r, "renglones")[0], map[string]any{"ultimo_costo_centavos": 50_000})
	r, crudo := p.anaTel.pide("GET", rutaCompras, nil, http.StatusOK)
	campos(t, "para Ana", lista(t, lista(t, r, "compras")[0], "renglones")[0], map[string]any{"ultimo_costo_centavos": nil})
	if strings.Contains(crudo, "50000,") {
		t.Errorf("baja el costo: %s", crudo)
	}
}

// CP-106 y CP-108: lo respondido suma solo lo que se llevó, el vuelto sale del efectivo y nada toca caja, costo ni precio.
func TestEncargo_CompraEntera_CP106_CP108(t *testing.T) {
	p := conEncargo(t)
	const quietas = `SELECT (SELECT count(*) FROM movimiento_caja) * 1000000 + (SELECT count(*) FROM historial_precio) * 10000
		+ (SELECT count(*) FROM movimiento_stock) * 100 + (SELECT count(*) FROM compra)`
	antes := consultar(t, p.dir, quietas)

	// Primero «Estaba caro» con el precio visto: no suma. Después lo lleva igual, un bulto menos y más caro.
	p.sube(p.anaTel, p.responde("r-1", p.itF, "CARO", 0, 12, 1_419_000), "APLICADA", "")
	r, _ := p.duenoTel.pide("GET", p.ruta("encargo"), nil, http.StatusOK)
	campos(t, "caro", r, map[string]any{"gastado_centavos": 0, "respondidos": 1, "cierre": nil})
	menos := p.responde("r-2", p.itF, "MENOS", 12_000, 12, 1_419_000)
	p.sube(p.anaTel, menos, "APLICADA", "")
	p.sube(p.anaTel, menos, "REPETIDA", "")
	p.sube(p.anaTel, p.responde("r-3", p.itS, "LLEVADO", 6_000, 1, 52_000), "APLICADA", "")

	// Los que no se pueden no dejan nada.
	malo := "La respuesta de ese producto no es válida."
	p.sube(p.anaTel, p.responde("m-1", p.itS, "LLEVADO", 6_000, 1, 0), "RECHAZADA", malo)
	p.sube(p.anaTel, p.responde("m-2", p.itF, "MENOS", 5_000, 12, 100), "RECHAZADA", malo)
	p.sube(p.anaTel, p.responde("m-3", p.itS, "OTRA", 0, 1, 0), "RECHAZADA", malo)
	p.sube(p.anaTel, p.responde("m-4", 99_999, "NO_HABIA", 0, 1, 0), "RECHAZADA", "Ese producto no está en la compra.")
	p.sube(p.anaTel, p.responde("m-5", p.itS, "REEMPLAZO", 1_000, 1, 100, "reemplazo_producto_id", 99_999), "RECHAZADA",
		"El producto que llevaste en su lugar no se puede cargar.")

	foto := pngDeCartel(t)
	rutaFotos := fmt.Sprintf("/api/celular/compras/%d/fotos", p.id)
	for i, quiero := range []int{http.StatusCreated, http.StatusOK} {
		if s, b := p.anaTel.subir(rutaFotos, foto); s != quiero {
			t.Errorf("foto, vez %d = %d %s; quiero %d", i, s, b, quiero)
		}
	}
	if s, b := p.anaTel.subir(rutaFotos, []byte("hola")); s != http.StatusBadRequest {
		t.Errorf("no es una foto = %d %s", s, b)
	}
	// El celular sabe cuántas llegaron.
	r, _ = p.anaTel.pide("GET", rutaCompras, nil, http.StatusOK)
	campos(t, "con la foto", lista(t, r, "compras")[0], map[string]any{"fotos_subidas": 1})

	// 1 × $14.190 + 6 × $520 = $17.310.
	p.sube(p.anaTel, p.termina("t-1", 1_731_000), "APLICADA", "")
	r, _ = p.duenoTel.pide("GET", p.ruta("encargo"), nil, http.StatusOK)
	campos(t, "terminada", r, map[string]any{"estado": "ENVIADO", "gastado_centavos": 1_731_000, "vuelto_centavos": 1_269_000, "respondidos": 2})
	campos(t, "cierre", objeto(t, r, "cierre"), map[string]any{"gastado_informado_centavos": 1_731_000})
	r, _ = p.anaTel.pide("GET", rutaCompras, nil, http.StatusOK)
	if len(lista(t, r, "compras")) != 0 {
		t.Error("la compra terminada sigue en la lista de Ana")
	}
	p.sube(p.anaTel, p.termina("t-2", 1), "RECHAZADA", "Esta compra ya está terminada.")
	p.sube(p.anaTel, p.responde("tarde", p.itS, "NO_HABIA", 0, 1, 0), "RECHAZADA", "Esta compra ya está terminada.")

	if despues := consultar(t, p.dir, quietas); despues != antes {
		t.Errorf("caja, historial, stock o compras cambiaron: %d → %d", antes, despues)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM producto WHERE id = ? AND costo_centavos = 100000 AND precio_venta_centavos = 150000", p.fideos); n != 1 {
		t.Error("cambió el costo o el precio de los fideos")
	}

	// La PC también tiene las rutas del Dueño.
	for _, ruta := range []string{p.ruta("encargo"), "/api/pedidos/encargo/opciones"} {
		if s, b := p.pedir("GET", ruta, nil, nil); s != http.StatusOK {
			t.Errorf("en la PC, %s = %d %s", ruta, s, b)
		}
	}
	// La foto se ve en la PC, igual a la que se sacó; desde un celular no.
	fid := consultar(t, p.dir, "SELECT id FROM pedido_encargo_foto")
	rutaFoto := p.ruta("encargo/fotos/" + itoa(int64(fid)))
	if s, b := p.pedir("GET", rutaFoto, nil, nil); s != http.StatusOK || !bytes.Equal(b, foto) {
		t.Errorf("foto en la PC = %d, %d bytes; quiero %d", s, len(b), len(foto))
	}
	if s, _ := p.pedir("GET", p.ruta("encargo/fotos/999"), nil, nil); s != http.StatusNotFound {
		t.Errorf("foto inexistente = %d", s)
	}
	p.duenoTel.rechazo("GET", rutaFoto, nil, http.StatusForbidden, "no_desde_celular", "")
}

// Vale la última respuesta por hora anotada, aunque llegue antes; la de antes de terminar entra aunque llegue después.
func TestEncargo_LlegaDesordenado_RN29(t *testing.T) {
	p := conEncargo(t)
	hace := func(m int) string {
		return time.Now().UTC().Add(-time.Duration(m) * time.Minute).Format(time.RFC3339Nano)
	}
	p.sube(p.anaTel, p.responde("n-2", p.itS, "LLEVADO", 6_000, 1, 52_000, "hora", hace(20)), "APLICADA", "")
	p.sube(p.anaTel, p.responde("n-1", p.itS, "NO_HABIA", 0, 1, 0, "hora", hace(30)), "APLICADA", "")
	fin := p.termina("n-3", 312_000)
	fin["hora"] = hace(5)
	p.sube(p.anaTel, fin, "APLICADA", "")
	p.sube(p.anaTel, p.responde("n-4", p.itF, "NO_HABIA", 0, 12, 0, "hora", hace(10)), "APLICADA", "")
	r, _ := p.duenoTel.pide("GET", p.ruta("encargo"), nil, http.StatusOK)
	campos(t, "encargo", r, map[string]any{"gastado_centavos": 312_000, "respondidos": 2})
	for _, x := range lista(t, r, "renglones") {
		quiero := "LLEVADO"
		if int64(x["id"].(float64)) == p.itF {
			quiero = "NO_HABIA"
		}
		campos(t, "respuesta", objeto(t, x, "respuesta"), map[string]any{"resultado": quiero})
	}
}

// Anulado por el Dueño: sale de la lista y lo que llega después se rechaza con su motivo.
func TestEncargo_Anulado(t *testing.T) {
	p := conEncargo(t)
	if s, b := p.post(p.ruta("anular"), map[string]any{}); s != http.StatusOK {
		t.Fatalf("anular = %d %s", s, b)
	}
	r, _ := p.anaTel.pide("GET", rutaCompras, nil, http.StatusOK)
	if len(lista(t, r, "compras")) != 0 {
		t.Error("la anulada sigue en la lista")
	}
	p.sube(p.anaTel, p.responde("a-1", p.itS, "NO_HABIA", 0, 1, 0), "RECHAZADA", "El Dueño anuló esta compra.")
	p.duenoTel.rechazo("GET", "/api/pedidos/99999/encargo", nil, http.StatusNotFound, "no_existe", "")
}

// El reemplazo guarda qué se llevó y suma su importe.
func TestEncargo_Reemplazo(t *testing.T) {
	p := conEncargo(t)
	otra := p.producto("Sal gruesa", "NORMAL", 90_000, 60_000)
	p.sube(p.anaTel, p.responde("e-1", p.itS, "REEMPLAZO", 3_000, 1, 61_000, "reemplazo_producto_id", otra), "APLICADA", "")
	r, _ := p.duenoTel.pide("GET", p.ruta("encargo"), nil, http.StatusOK)
	campos(t, "encargo", r, map[string]any{"gastado_centavos": 183_000})
	for _, x := range lista(t, r, "renglones") {
		if int64(x["id"].(float64)) == p.itS {
			campos(t, "reemplazo", objeto(t, x, "respuesta"), map[string]any{"reemplazo_producto_id": otra, "reemplazo_nombre": "Sal gruesa", "cantidad_milesimas": 3_000})
		}
	}
}

// RF-78: en la PC, la lista de pedidos dice quién lo tiene, cuántos respondió, si terminó y si ya se cargó la compra.
func TestEncargo_EnLaListaDePedidosDeLaPC(t *testing.T) {
	p := conEncargo(t)
	comun := p.borradorDe(t, map[string]any{"producto_id": p.sal, "cantidad_milesimas": 1_000, "unidades_por_pack": 1})
	fila := func(id int64) map[string]any {
		t.Helper()
		_, b := p.pedir("GET", "/api/pedidos?limite=500", nil, nil)
		var filas []map[string]any
		if err := json.Unmarshal(b, &filas); err != nil {
			t.Fatalf("lista de pedidos: %v: %s", err, b)
		}
		for _, f := range filas {
			if int64(f["id"].(float64)) == id {
				return f
			}
		}
		t.Fatalf("no está el pedido %d", id)
		return nil
	}
	encargado := func(id int64) any {
		t.Helper()
		_, b := p.pedir("GET", "/api/pedidos/"+itoa(id), nil, nil)
		var v map[string]any
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatal(err)
		}
		return v["encargado"]
	}
	if e := fila(comun)["encargo"]; e != nil || encargado(comun) != false {
		t.Errorf("un pedido común: encargo %v, encargado %v", e, encargado(comun))
	}
	if encargado(p.id) != true {
		t.Error("el pedido mandado al celular no dice encargado")
	}
	campos(t, "recién mandado", objeto(t, fila(p.id), "encargo"), map[string]any{"comprador_nombre": "Ana", "respondidos": 0, "terminada": false, "con_compra": false})

	// Dos respuestas del mismo renglón cuentan una vez.
	p.sube(p.anaTel, p.responde("l-1", p.itS, "NO_HABIA", 0, 1, 0), "APLICADA", "")
	p.sube(p.anaTel, p.responde("l-2", p.itS, "LLEVADO", 6_000, 1, 52_000), "APLICADA", "")
	campos(t, "respondió uno", objeto(t, fila(p.id), "encargo"), map[string]any{"respondidos": 1, "terminada": false})
	p.sube(p.anaTel, p.termina("l-3", 312_000), "APLICADA", "")
	campos(t, "terminada", objeto(t, fila(p.id), "encargo"), map[string]any{"respondidos": 1, "terminada": true, "con_compra": false})

	prov := int64(fila(p.id)["proveedor_id"].(float64))
	s, b := p.post("/api/compras", map[string]any{"clave_solicitud": "c-enc", "proveedor_id": prov, "pedido_id": p.id, "fecha": "2026-01-02",
		"numero_comprobante": nil, "aceptar_numero_repetido": false, "pago": nil, "iva_centavos": nil, "percepciones_centavos": nil,
		"descuento_centavos": nil, "lineas": []map[string]any{{"producto_id": p.sal, "cantidad_milesimas": 6_000,
			"costo_unitario_centavos": 52_000, "modo": "UNIDAD", "packs": 0, "unidades_por_pack": 0}}})
	if s != http.StatusCreated {
		t.Fatalf("compra = %d %s", s, b)
	}
	campos(t, "con la compra cargada", objeto(t, fila(p.id), "encargo"), map[string]any{"terminada": true, "con_compra": true})
}
