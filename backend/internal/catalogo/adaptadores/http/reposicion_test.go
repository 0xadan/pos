// RF-18, RF-90, RN-05, RN-21, RNF-03, CP-70, HU-14 @PC-6 (T-PC6-02): API de la lista de
// reposición y de los pedidos al proveedor, de punta a punta con SQLite y sin internet.
package http_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	catalogohttp "pos/backend/internal/catalogo/adaptadores/http"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/permisos"
	"pos/backend/internal/shared/servidor"
)

// vender inserta una venta Confirmada con una línea (sin pasar por la caja: acá solo importa la rotación).
func (a *api) vender(productoID, cantidad, pack int64, cuando time.Time) {
	a.t.Helper()
	ctx, q := a.t.Context(), a.base.Escritor()
	var turno int64
	if err := q.QueryRowContext(ctx, "SELECT id FROM caja_turno ORDER BY id LIMIT 1").Scan(&turno); err != nil {
		r, err := q.ExecContext(ctx, `INSERT INTO caja_turno (usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
			VALUES (?, 1, 'ABIERTO', 0, ?, ?)`, a.dueno, db.Fecha(cuando), db.Fecha(cuando))
		if err != nil {
			a.t.Fatal(err)
		}
		turno, _ = r.LastInsertId()
	}
	var n int64
	_ = q.QueryRowContext(ctx, "SELECT count(*) FROM venta").Scan(&n)
	r, err := q.ExecContext(ctx, `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, total_bruto_centavos,
		ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at) VALUES (?, ?, ?, 1, ?, 0, 0, 0, 'Confirmada', 0, ?)`,
		n+1, turno, a.dueno, db.Fecha(cuando), db.Fecha(cuando))
	if err != nil {
		a.t.Fatal(err)
	}
	venta, _ := r.LastInsertId()
	if _, err := q.ExecContext(ctx, `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion, cantidad_milesimas,
		unidades_por_pack, precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
		SELECT ?, p.id, c.rubro_id, 'PRODUCTO', p.nombre, ?, ?, 100, 100, 0, 0, 0, ? FROM producto p JOIN categoria c ON c.id = p.categoria_id
		WHERE p.id = ?`, venta, cantidad, pack, db.Fecha(cuando), productoID); err != nil {
		a.t.Fatal(err)
	}
}

func (a *api) altaProveedor(nombre string, tel any) int64 {
	a.t.Helper()
	return id(a.t, a.pedir("POST", "/api/proveedores", proveedor(map[string]any{"nombre": nombre, "telefono": tel})).quiere(a.t, http.StatusCreated).objeto(a.t))
}

func (a *api) altaProducto(nombre string, prov any, costo int64) int64 {
	a.t.Helper()
	p := producto(map[string]any{"nombre": nombre, "categoria_id": a.categoria("Almacén", "General"), "proveedor_id": prov,
		"costo_centavos": costo, "precio_venta_centavos": 500000})
	return id(a.t, a.pedir("POST", "/api/productos", p).quiere(a.t, http.StatusCreated).objeto(a.t))
}

func renglon(producto, cantidad, pack int64, sugerida any) map[string]any {
	return map[string]any{"producto_id": producto, "cantidad_milesimas": cantidad, "unidades_por_pack": pack, "cantidad_sugerida_milesimas": sugerida}
}

func pedidoCuerpo(prov int64, costos bool, items ...map[string]any) map[string]any {
	return map[string]any{"proveedor_id": prov, "incluye_costos": costos, "items": items}
}

// HU-14 «Reposición por rotación» y «Pedido al proveedor desde la reposición», CP-70.
func TestHTTP_ReposicionYPedidos_HU14_CP70(t *testing.T) {
	a := nuevaAPI(t, true)
	a.svc.FijarComercio("Almacén Don Pepe")
	sur := a.altaProveedor("Distribuidora Sur", "011 15-1234-5678")
	yerba := a.altaProducto("Yerba 1kg", sur, 350000)
	azucar := a.altaProducto("Azúcar 1kg", sur, 80000)
	sinProv := a.altaProducto("Fideos", nil, 0)
	// inicio = 30/11 09:00 en Buenos Aires; la ventana de 7 días va del 24/11 al 30/11.
	a.vender(yerba, 2000, 12, inicio.Add(-24*time.Hour)) // 2 packs de 12 = 24
	a.vender(azucar, 12000, 1, inicio.Add(-48*time.Hour))
	a.vender(sinProv, 3000, 1, inicio.Add(-time.Hour))
	a.vender(yerba, 50000, 1, time.Date(2026, 11, 24, 2, 59, 0, 0, time.UTC)) // 23/11 en AR: fuera

	// 1. La lista: Yerba 24 y Azúcar 12 por más vendidos, con teléfono para WhatsApp.
	rep := a.pedir("GET", "/api/reposicion", nil).quiere(t, 200).objeto(t)
	if num(t, rep, "dias") != 7 || rep["desde_fecha"] != "2026-11-24" || rep["hasta_fecha"] != "2026-11-30" {
		t.Errorf("ventana = %v %v %v", rep["dias"], rep["desde_fecha"], rep["hasta_fecha"])
	}
	grupos := rep["grupos"].([]any)
	if len(grupos) != 1 {
		t.Fatalf("grupos = %v", grupos)
	}
	g := grupos[0].(map[string]any)
	if g["proveedor_nombre"] != "Distribuidora Sur" || g["telefono_normalizado"] != "5491112345678" || g["telefono_valido"] != true {
		t.Errorf("grupo = %v", g)
	}
	its := g["items"].([]any)
	if len(its) != 2 {
		t.Fatalf("items = %v", its)
	}
	y, z := its[0].(map[string]any), its[1].(map[string]any)
	if num(t, y, "producto_id") != yerba || num(t, y, "cantidad_sugerida_milesimas") != 24000 || num(t, y, "unidades_por_pack") != 1 ||
		num(t, z, "producto_id") != azucar || num(t, z, "cantidad_sugerida_milesimas") != 12000 || num(t, y, "ultimo_costo_centavos") != 350000 {
		t.Errorf("items = %v", its)
	}
	sp := rep["sin_proveedor"].([]any)
	if len(sp) != 1 || num(t, sp[0].(map[string]any), "producto_id") != sinProv {
		t.Errorf("sin_proveedor = %v", sp)
	}
	if r := a.pedir("GET", fmt.Sprintf("/api/reposicion?dias=1&proveedor_id=%d", sur), nil).quiere(t, 200).objeto(t); len(r["sin_proveedor"].([]any)) != 0 || len(r["grupos"].([]any)) != 0 {
		t.Errorf("dias=1 con proveedor = %v", r)
	}
	for _, q := range []string{"dias=0", "dias=91", "dias=abc", "proveedor_id=-1"} {
		a.pedir("GET", "/api/reposicion?"+q, nil).quiereError(t, 400, "datos_invalidos")
	}
	a.pedir("GET", "/api/reposicion?proveedor_id=9999", nil).quiereError(t, 404, "no_existe")

	// 2. El borrador: yerba editada a 36 (se conserva la sugerida 24), sin costos.
	cuerpo := pedidoCuerpo(sur, false, renglon(yerba, 36000, 1, 24000), renglon(azucar, 12000, 1, 12000))
	p := a.pedir("POST", "/api/pedidos", cuerpo).quiere(t, http.StatusCreated).objeto(t)
	ruta := fmt.Sprintf("/api/pedidos/%d", id(t, p))
	texto := p["texto_vista_previa"].(string)
	if p["estado"] != "BORRADOR" || !strings.HasPrefix(fmt.Sprint(p["url_whatsapp"]), "https://wa.me/5491112345678?text=") || p["texto_enviado"] != nil || num(t, p, "total_costo_estimado_centavos") != 13560000 ||
		!strings.HasPrefix(texto, "Hola, te paso el pedido de Almacén Don Pepe:") || !strings.Contains(texto, "• 36 u. Yerba 1kg\n") ||
		!strings.HasSuffix(texto, "• 12 u. Azúcar 1kg\nGracias.") || strings.Contains(texto, "$") || num(t, p, "usuario_id") != a.dueno {
		t.Errorf("borrador = %v", p)
	}
	pi := p["items"].([]any)[0].(map[string]any)
	if num(t, pi, "cantidad_milesimas") != 36000 || num(t, pi, "cantidad_sugerida_milesimas") != 24000 || num(t, pi, "ultimo_costo_centavos") != 350000 {
		t.Errorf("renglón = %v", pi)
	}

	// 3. Con costos: último costo y total estimado (36 × $3.500 + 12 × $800 = $135.600).
	cuerpo["incluye_costos"] = true
	p = a.pedir("PUT", ruta, cuerpo).quiere(t, 200).objeto(t)
	if num(t, p, "total_costo_estimado_centavos") != 13560000 || !strings.Contains(p["texto_vista_previa"].(string), "Total estimado: $135.600") {
		t.Errorf("con costos = %v", p)
	}
	cuerpo["incluye_costos"] = false
	a.pedir("PUT", ruta, cuerpo).quiere(t, 200)

	// Errores del cuerpo.
	a.pedir("PUT", ruta, pedidoCuerpo(sur+1000, false, renglon(yerba, 1000, 1, nil))).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/pedidos", pedidoCuerpo(sur, false)).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/pedidos", pedidoCuerpo(sur, false, renglon(yerba, 1500, 1, nil))).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/pedidos", pedidoCuerpo(sur, false, renglon(yerba, 1000, 1, nil), renglon(yerba, 2000, 1, nil))).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/pedidos", pedidoCuerpo(sur, false, renglon(yerba, 1000, 0, nil))).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/pedidos", `{"proveedor_id":1,"incluye_costos":false,"items":[],"otro":1}`).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/pedidos", pedidoCuerpo(9999, false, renglon(yerba, 1000, 1, nil))).quiereError(t, 404, "no_existe")
	a.pedir("GET", "/api/pedidos/9999", nil).quiereError(t, 404, "no_existe")
	a.pedir("GET", "/api/pedidos/abc", nil).quiereError(t, 400, "datos_invalidos")

	// 4. Enviar: queda ENVIADO con texto, fecha y usuario, y el enlace wa.me con el texto.
	a.reloj.Avanzar(time.Minute)
	e := a.pedir("POST", ruta+"/enviar", nil).quiere(t, 200).objeto(t)
	enviado, _ := e["texto_enviado"].(string)
	if e["estado"] != "ENVIADO" || enviado == "" || enviado != e["texto_vista_previa"] || e["enviado_en"] == nil ||
		num(t, e, "total_costo_estimado_centavos") != 13560000 || e["medio_envio"] != "WHATSAPP" || e["incluye_costos"] != false || num(t, e, "usuario_id") != a.dueno {
		t.Fatalf("enviado = %v", e)
	}
	wa, _ := e["url_whatsapp"].(string)
	if !strings.HasPrefix(wa, "https://wa.me/5491112345678?text=") || strings.Contains(wa, "+") {
		t.Errorf("url = %q", wa)
	}
	if dec, err := url.QueryUnescape(strings.TrimPrefix(wa, "https://wa.me/5491112345678?text=")); err != nil || dec != enviado {
		t.Errorf("el enlace no lleva el texto enviado: %q %v", dec, err)
	}
	if num(t, e["items"].([]any)[0].(map[string]any), "ultimo_costo_centavos") != 350000 {
		t.Errorf("el enviado guarda el último costo: %v", e["items"])
	}
	// Inmutable: cambiar el producto después no cambia el pedido.
	if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE producto SET nombre = 'Yerba nueva', costo_centavos = 1 WHERE id = ?", yerba); err != nil {
		t.Fatal(err)
	}
	if g := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t); g["texto_vista_previa"] != enviado || g["url_whatsapp"] != wa ||
		num(t, g, "total_costo_estimado_centavos") != 13560000 || num(t, g["items"].([]any)[0].(map[string]any), "ultimo_costo_centavos") != 350000 {
		t.Errorf("el enviado cambió: %v", g)
	}
	a.pedir("POST", ruta+"/enviar", nil).quiereError(t, 409, "pedido_ya_enviado")
	a.pedir("PUT", ruta, cuerpo).quiereError(t, 409, "pedido_no_editable")
	a.pedir("POST", ruta+"/descartar", nil).quiereError(t, 409, "pedido_no_editable")

	// 5. CP-70: proveedor sin teléfono válido. Se envía igual, sin enlace y con el texto para copiar.
	mudo := a.altaProveedor("Sin celular", "123")
	queso := a.altaProducto("Queso", mudo, 0)
	m := a.pedir("POST", "/api/pedidos", pedidoCuerpo(mudo, true, renglon(queso, 2000, 1, nil))).quiere(t, http.StatusCreated).objeto(t)
	if m["telefono_valido"] != false || m["telefono_normalizado"] != nil || m["url_whatsapp"] != nil {
		t.Errorf("sin teléfono = %v", m)
	}
	m = a.pedir("POST", fmt.Sprintf("/api/pedidos/%d/enviar", id(t, m)), `{"incluye_costos": false}`).quiere(t, 200).objeto(t)
	if m["estado"] != "ENVIADO" || m["url_whatsapp"] != nil || m["texto_enviado"] == nil || m["incluye_costos"] != false ||
		strings.Contains(m["texto_enviado"].(string), "$") {
		t.Errorf("enviado sin teléfono = %v", m)
	}

	// 6. Proveedor dado de baja: no se envía ni se arma.
	baja := a.altaProveedor("Se va", "1112345678")
	fideos := a.altaProducto("Fideos largos", baja, 0)
	b := a.pedir("POST", "/api/pedidos", pedidoCuerpo(baja, false, renglon(fideos, 1000, 1, nil))).quiere(t, http.StatusCreated).objeto(t)
	if r := a.pedir("POST", fmt.Sprintf("/api/proveedores/%d/baja", baja), nil); r.codigo != http.StatusNoContent {
		t.Fatalf("baja = %d %s", r.codigo, r.cuerpo)
	}
	a.pedir("POST", fmt.Sprintf("/api/pedidos/%d/enviar", id(t, b)), nil).quiereError(t, 409, "padre_inactivo")
	a.pedir("POST", "/api/pedidos", pedidoCuerpo(baja, false, renglon(fideos, 1000, 1, nil))).quiereError(t, 409, "padre_inactivo")

	// 7. Descartar un borrador: desaparece.
	if r := a.pedir("POST", fmt.Sprintf("/api/pedidos/%d/descartar", id(t, b)), nil); r.codigo != http.StatusNoContent {
		t.Fatalf("descartar = %d %s", r.codigo, r.cuerpo)
	}
	a.pedir("GET", fmt.Sprintf("/api/pedidos/%d", id(t, b)), nil).quiereError(t, 404, "no_existe")

	// 8. Historial: id DESC, filtros y errores.
	l := a.pedir("GET", "/api/pedidos?estado=ENVIADO", nil).quiere(t, 200).lista(t)
	if len(l) != 2 || id(t, l[0]) <= id(t, l[1]) || l[1]["proveedor_nombre"] != "Distribuidora Sur" || num(t, l[1], "cantidad_items") != 2 || l[1]["telefono_valido"] != true {
		t.Errorf("historial = %v", l)
	}
	if l := a.pedir("GET", "/api/pedidos?estado=BORRADOR", nil).quiere(t, 200).lista(t); len(l) != 0 {
		t.Errorf("borradores = %v", l)
	}
	for _, q := range []string{"estado=XX", "limite=0", "limite=501", "desde_id=-1"} {
		a.pedir("GET", "/api/pedidos?"+q, nil).quiereError(t, 400, "datos_invalidos")
	}
}

type usuariosFijos struct{ op operador.Operador }

func (u usuariosFijos) OperadorDe(_ context.Context, disp int64) (operador.Operador, error) {
	op := u.op
	op.DispositivoID = disp
	return op, nil
}

// RN-21 (RF-26): las 7 rutas son solo del Dueño; el Cajero recibe 403 sin_permiso.
func TestHTTP_Cajero403_ReposicionYPedidos(t *testing.T) {
	a := nuevaAPI(t, true)
	rutas := []struct{ metodo, ruta string }{
		{"GET", "/api/reposicion"}, {"GET", "/api/pedidos"}, {"POST", "/api/pedidos"}, {"GET", "/api/pedidos/1"},
		{"PUT", "/api/pedidos/1"}, {"POST", "/api/pedidos/1/descartar"}, {"POST", "/api/pedidos/1/enviar"},
	}
	mux := servidor.NuevoMux("v-prueba", catalogohttp.Rutas(a.svc))
	for _, rol := range []string{"CAJERO", "DUENO"} {
		a.mux = conCaja(permisos.Aplicar(usuariosFijos{operador.Operador{UsuarioID: a.dueno, Rol: rol}}, mux))
		for _, c := range rutas {
			r := a.pedir(c.metodo, c.ruta, "{}")
			if rol == "CAJERO" {
				r.quiereError(t, http.StatusForbidden, "sin_permiso")
			} else if r.codigo == http.StatusForbidden {
				t.Errorf("Dueño %s %s: 403 %s", c.metodo, c.ruta, r.cuerpo)
			}
		}
	}
}

// RF-18 (T-AND2-03): con desde=ultima_compra, lo vendido de cada proveedor sale de su propia ventana; una compra
// anulada no cuenta.
func TestHTTP_ReposicionDesdeLaUltimaCompra_RF18(t *testing.T) {
	a := nuevaAPI(t, true)
	makro, vital := a.altaProveedor("Makro", nil), a.altaProveedor("Vital", nil)
	yerba, azucar := a.altaProducto("Yerba 1kg", makro, 350000), a.altaProducto("Azúcar 1kg", vital, 80000)
	dia := 24 * time.Hour
	// inicio = 30/11. Makro: comprado el 19/11 (12 días). Vital: sin compras (7 días).
	a.vender(yerba, 5000, 1, inicio.Add(-10*dia))
	a.vender(yerba, 9000, 1, inicio.Add(-13*dia))
	a.vender(azucar, 7000, 1, inicio.Add(-3*dia))
	a.vender(azucar, 11000, 1, inicio.Add(-10*dia))
	for clave, fecha := range map[string]string{"r-1": "2026-11-19", "r-2": "2026-11-29"} {
		c := compra(clave, makro, nil, lineaUnidad(yerba, 1000, 350000))
		c["fecha"] = fecha
		nueva := id(t, a.pedir("POST", "/api/compras", c).quiere(t, http.StatusCreated).objeto(t))
		if clave == "r-2" {
			a.pedir("POST", fmt.Sprintf("/api/compras/%d/anular", nueva), nil).quiere(t, 200)
		}
	}
	rep := a.pedir("GET", "/api/reposicion?desde=ultima_compra", nil).quiere(t, 200).objeto(t)
	quiero := map[int64][3]any{makro: {int64(12), true, int64(5000)}, vital: {int64(7), false, int64(7000)}}
	grupos := rep["grupos"].([]any)
	if len(grupos) != len(quiero) {
		t.Fatalf("grupos = %v", grupos)
	}
	for _, x := range grupos {
		g := x.(map[string]any)
		q := quiero[num(t, g, "proveedor_id")]
		its := g["items"].([]any)
		if len(its) != 1 {
			t.Fatalf("items = %v", its)
		}
		if got := [3]any{num(t, g, "dias"), g["desde_ultima_compra"], num(t, its[0].(map[string]any), "vendido_milesimas")}; got != q {
			t.Errorf("%v = %v; quiero %v", g["proveedor_nombre"], got, q)
		}
	}
}

// RF-90 (T-NUE-38): por pieza, con contacto y día de visita; la lista lleva el importe y la fecha de llegada.
func TestHTTP_Pedido_EnvioGuardado(t *testing.T) {
	a := nuevaAPI(t, true)
	prov := a.altaProveedor("Paladini", "011 15-1234-5678")
	if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE proveedor SET contacto = 'Laura Gómez' WHERE id = ?", prov); err != nil {
		t.Fatal(err)
	}
	yerba := a.altaProducto("Yerba", prov, 350000)
	p := a.pedir("POST", "/api/pedidos", pedidoCuerpo(prov, false, renglon(yerba, 12000, 12, nil))).quiere(t, http.StatusCreated).objeto(t)
	ruta := fmt.Sprintf("/api/pedidos/%d", id(t, p))
	if !strings.HasPrefix(p["texto_vista_previa"].(string), "Hola Laura, ") || !strings.Contains(p["texto_vista_previa"].(string), "• 1 pack Yerba\n") {
		t.Errorf("texto = %v", p["texto_vista_previa"])
	}
	a.pedir("POST", ruta+"/enviar", map[string]any{"llega": "2020-01-01"}).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", ruta+"/enviar", map[string]any{"medio": "PALOMA"}).quiereError(t, 400, "datos_invalidos")
	e := a.pedir("POST", ruta+"/enviar", map[string]any{"medio": "COPIADO", "llega": "2026-12-03"}).quiere(t, 200).objeto(t)
	if e["medio_envio"] != "COPIADO" || e["contacto_envio"] != "Laura Gómez" || e["llega"] != "2026-12-03" || num(t, e, "total_costo_estimado_centavos") != 4200000 {
		t.Errorf("enviado = %v", e)
	}
	lista := a.pedir("GET", "/api/pedidos?estado=ENVIADO", nil).quiere(t, 200).lista(t)
	if f := lista[0]; num(t, f, "total_costo_estimado_centavos") != 4200000 || f["llega"] != "2026-12-03" {
		t.Errorf("lista = %v", lista)
	}
	if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE pedido_proveedor SET llega = '2026-12-04' WHERE id = ?", id(t, p)); err == nil {
		t.Error("los datos del envío no tienen que cambiar")
	}
}
