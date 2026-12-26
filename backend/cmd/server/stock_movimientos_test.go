// RF-19, RN-21, HU-14, CP-94 @PC-6 (T-NUE-137, propuesta 0133): los movimientos de stock de un producto con el
// servidor completo. GET /api/productos/{id}/stock/movimientos?sin_ventas=&antes_de_id=&limite=
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

type movimientoHTTP struct {
	ID           int64   `json:"id"`
	FechaHora    string  `json:"fecha_hora"`
	Tipo         string  `json:"tipo"`
	Delta        int64   `json:"delta_milesimas"`
	Anterior     int64   `json:"stock_anterior_milesimas"`
	Nuevo        int64   `json:"stock_nuevo_milesimas"`
	Usuario      string  `json:"usuario"`
	VentaID      *int64  `json:"venta_id"`
	NumeroTicket *int64  `json:"numero_ticket"`
	CompraID     *int64  `json:"compra_id"`
	CompraNumero *string `json:"compra_numero"`
	Proveedor    *string `json:"proveedor"`
	MermaID      *int64  `json:"merma_id"`
	Motivo       *string `json:"motivo"`
}

type movimientosHTTP struct {
	ProductoID  int64            `json:"producto_id"`
	Nombre      string           `json:"nombre"`
	Tipo        string           `json:"tipo"`
	Stock       *int64           `json:"stock_milesimas"`
	Movimientos []movimientoHTTP `json:"movimientos"`
	Siguiente   *int64           `json:"siguiente_antes_de_id"`
}

func (c cajaStock) movimientosDe(id int64, query string) movimientosHTTP {
	c.t.Helper()
	s, b := c.get(fmt.Sprintf("/api/productos/%d/stock/movimientos%s", id, query))
	var m movimientosHTTP
	if s != http.StatusOK || json.Unmarshal(b, &m) != nil {
		c.t.Fatalf("movimientos = %d %s", s, b)
	}
	return m
}

// comprarStock registra una compra de ese producto y devuelve su id.
func (c cajaStock) comprarStock(clave string, prov, producto, cantidad int64, numero any) int64 {
	c.t.Helper()
	s, b := c.post("/api/compras", map[string]any{"clave_solicitud": clave, "proveedor_id": prov, "fecha": time.Now().AddDate(0, 0, -1).Format(time.DateOnly),
		"numero_comprobante": numero, "aceptar_numero_repetido": false, "pedido_id": nil, "pago": nil, "iva_centavos": nil,
		"percepciones_centavos": nil, "descuento_centavos": nil, "lineas": []map[string]any{{"producto_id": producto,
			"cantidad_milesimas": cantidad, "costo_unitario_centavos": 260_000, "modo": "UNIDAD", "packs": 0, "unidades_por_pack": 0}}})
	var r struct {
		ID int64 `json:"id"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &r) != nil || r.ID == 0 {
		c.t.Fatalf("compra = %d %s", s, b)
	}
	return r.ID
}

// CP-94 HU-14 «Ver por qué cambió el stock de un producto»: cada cosa que movió el stock, con quién fue y con los
// saldos encadenados; el ajuste queda además en Auditoría, una sola vez.
func TestServidor_MovimientosDeStock_CP94(t *testing.T) {
	c := arrancarStock(t)
	yerba := c.producto("Yerba 1kg", "NORMAL", 450_000, 260_000, "7790387000013", 0)
	jamon := c.producto("Jamón", "PESABLE", 1_200_000, 800_000, "", 107)
	c.verificarDueno()
	c.controlar(yerba)
	c.controlar(jamon)
	c.global(true)
	exigir := func(ruta string, cuerpo any) []byte {
		t.Helper()
		s, b := c.post(ruta, cuerpo)
		if s < 200 || s > 299 {
			t.Fatalf("%s = %d %s", ruta, s, b)
		}
		return b
	}
	if m := c.movimientosDe(yerba, ""); m.Movimientos == nil || len(m.Movimientos) != 0 || m.Siguiente != nil || m.Stock == nil || *m.Stock != 0 {
		t.Errorf("sin movimientos = %+v; quiero la lista vacía", m)
	}

	exigir(fmt.Sprintf("/api/productos/%d/stock/inicial", yerba), map[string]any{"cantidad_milesimas": 20_000})
	exigir(fmt.Sprintf("/api/productos/%d/stock/inicial", jamon), map[string]any{"cantidad_milesimas": 5_350})
	var prov struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(exigir("/api/proveedores", map[string]any{"nombre": "Distribuidora Sur", "cuit": nil, "telefono": nil,
		"contacto": nil, "dias_visita": nil, "notas": nil}), &prov); err != nil {
		t.Fatal(err)
	}
	compra := c.comprarStock("c-1", prov.ID, yerba, 12_000, "A-48")
	mal := c.comprarStock("c-2", prov.ID, yerba, 6_000, nil)
	exigir(fmt.Sprintf("/api/compras/%d/anular", mal), nil)
	exigir("/api/mermas", map[string]any{"producto_id": yerba, "tipo": "MERMA", "cantidad_milesimas": 1000, "motivo": "Paquete roto"})
	exigir("/api/mermas", map[string]any{"producto_id": jamon, "tipo": "CONSUMO_INTERNO", "cantidad_milesimas": 350, "motivo": "Picada"})

	// La venta la hace Ana; la devolución, con el PIN del Dueño.
	_, b := c.pedir("GET", "/api/operador", nil, nil)
	var o struct {
		Operador struct {
			ID     int64  `json:"usuario_id"`
			Nombre string `json:"nombre"`
		} `json:"operador"`
	}
	if err := json.Unmarshal(b, &o); err != nil {
		t.Fatal(err)
	}
	c.cajeroEnCaja()
	v := c.escanear("7790387000013", 3)
	c.cobrarEfectivo(1_350_000)

	// Los movimientos son del Dueño, como el historial de costos.
	if s, b := c.get(fmt.Sprintf("/api/productos/%d/stock/movimientos", yerba)); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
		t.Errorf("Ana ve los movimientos = %d %s; quiero 403 sin_permiso", s, b)
	}
	exigir("/api/operador", map[string]any{"usuario_id": o.Operador.ID, "pin": pinBueno})
	exigir(fmt.Sprintf("/api/ventas/%d/devoluciones", v.ID), map[string]any{"clave_solicitud": "d-1", "motivo": "Se arrepintió",
		"total": false, "items": []map[string]any{{"item_id": v.Items[0].ID, "cantidad_milesimas": 1000}}, "pin": pinBueno})

	ajuste := map[string]any{"clave_solicitud": "k-1", "stock_anterior_milesimas": 29_000, "stock_nuevo_milesimas": 28_000, "motivo": "Conté el estante"}
	exigir(fmt.Sprintf("/api/productos/%d/stock/ajuste", yerba), ajuste)
	exigir(fmt.Sprintf("/api/productos/%d/stock/ajuste", yerba), ajuste) // repetido: ni otro renglón ni otra auditoría

	m := c.movimientosDe(yerba, "")
	dueno := o.Operador.Nombre
	quiero := []struct {
		tipo         string
		delta, queda int64
		usuario      string
	}{
		{"AJUSTE", -1000, 28_000, dueno}, {"DEVOLUCION", 1000, 29_000, dueno}, {"VENTA", -3000, 28_000, "Ana"},
		{"MERMA", -1000, 31_000, dueno}, {"COMPRA_ANULADA", -6000, 32_000, dueno}, {"COMPRA", 6000, 38_000, dueno},
		{"COMPRA", 12_000, 32_000, dueno}, {"STOCK_INICIAL", 20_000, 20_000, dueno},
	}
	if len(m.Movimientos) != len(quiero) || m.Nombre != "Yerba 1kg" || m.Tipo != "NORMAL" || m.ProductoID != yerba || m.Siguiente != nil {
		t.Fatalf("movimientos = %+v", m)
	}
	for i, q := range quiero {
		g := m.Movimientos[i]
		if g.Tipo != q.tipo || g.Delta != q.delta || g.Nuevo != q.queda || g.Usuario != q.usuario || g.Anterior+g.Delta != g.Nuevo || !strings.Contains(g.FechaHora, "T") {
			t.Errorf("renglón %d = %+v; quiero %+v", i, g, q)
		}
		if i > 0 && m.Movimientos[i-1].Anterior != g.Nuevo {
			t.Errorf("renglón %d quedó en %d y el siguiente arrancó en %d", i, g.Nuevo, m.Movimientos[i-1].Anterior)
		}
	}
	if n, _ := c.stockDe(yerba); m.Stock == nil || *m.Stock != n || m.Movimientos[0].Nuevo != n {
		t.Errorf("stock de la ficha %d; lista %v", n, m.Stock)
	}
	mv := m.Movimientos
	es := func(p *string, v string) bool { return p != nil && *p == v }
	if !es(mv[0].Motivo, "Conté el estante") || !es(mv[3].Motivo, "Paquete roto") || mv[3].MermaID == nil || mv[7].Motivo != nil {
		t.Errorf("motivos = %+v / %+v / %+v", mv[0], mv[3], mv[7])
	}
	for _, i := range []int{1, 2} {
		if mv[i].VentaID == nil || *mv[i].VentaID != v.ID || mv[i].NumeroTicket == nil || *mv[i].NumeroTicket <= 0 {
			t.Errorf("%s sin su ticket: %+v", mv[i].Tipo, mv[i])
		}
	}
	if mv[6].CompraID == nil || *mv[6].CompraID != compra || !es(mv[6].CompraNumero, "A-48") || !es(mv[6].Proveedor, "Distribuidora Sur") {
		t.Errorf("compra = %+v", mv[6])
	}
	if mv[4].CompraID == nil || *mv[4].CompraID != mal || mv[4].CompraNumero != nil || !es(mv[4].Proveedor, "Distribuidora Sur") || mv[4].Motivo != nil {
		t.Errorf("compra anulada = %+v", mv[4])
	}

	// «Sin las ventas» saca los renglones de venta y no cambia los números de los demás.
	sin := c.movimientosDe(yerba, "?sin_ventas=true")
	var resto []int64
	for _, x := range mv {
		if x.Tipo != "VENTA" {
			resto = append(resto, x.ID)
		}
	}
	var ids []int64
	for _, x := range sin.Movimientos {
		ids = append(ids, x.ID)
		if i := slices.IndexFunc(mv, func(y movimientoHTTP) bool { return y.ID == x.ID }); i < 0 || mv[i].Nuevo != x.Nuevo || mv[i].Delta != x.Delta {
			t.Errorf("sin las ventas cambió %+v", x)
		}
	}
	if !slices.Equal(ids, resto) {
		t.Errorf("sin las ventas = %v; quiero %v", ids, resto)
	}

	// «Ver más»: sin huecos ni repetidos, también con el filtro.
	for query, todos := range map[string][]movimientoHTTP{"": mv, "&sin_ventas=true": sin.Movimientos} {
		var vistos []int64
		antes := ""
		for range 10 {
			p := c.movimientosDe(yerba, "?limite=3"+query+antes)
			if len(p.Movimientos) > 3 {
				t.Fatalf("página de %d; quiero hasta 3", len(p.Movimientos))
			}
			for _, x := range p.Movimientos {
				vistos = append(vistos, x.ID)
			}
			if p.Siguiente == nil {
				break
			}
			antes = fmt.Sprintf("&antes_de_id=%d", *p.Siguiente)
		}
		if len(vistos) != len(todos) || !slices.IsSortedFunc(vistos, func(a, b int64) int { return int(b - a) }) {
			t.Errorf("de a 3 (%q) = %v; quiero los %d, del más nuevo al más viejo", query, vistos, len(todos))
		}
	}

	// El pesable, en milésimas de kilo.
	j := c.movimientosDe(jamon, "")
	if j.Tipo != "PESABLE" || len(j.Movimientos) != 2 || j.Movimientos[0].Tipo != "CONSUMO_INTERNO" || j.Movimientos[0].Delta != -350 ||
		j.Movimientos[0].Nuevo != 5000 || !es(j.Movimientos[0].Motivo, "Picada") {
		t.Errorf("jamón = %+v", j)
	}
	exigir(fmt.Sprintf("/api/productos/%d/stock/ajuste", jamon), map[string]any{"clave_solicitud": "k-2", "stock_anterior_milesimas": 5000,
		"stock_nuevo_milesimas": 4850, "motivo": "Pesé la pieza"})

	// RN-21: el ajuste en Auditoría, una sola vez, con el antes, el después y el motivo. El stock inicial, la baja y
	// la compra anulada no suman esa fila.
	s, b := c.get("/api/auditoria?desde=" + time.Now().AddDate(0, 0, -1).Format(time.DateOnly) + "&hasta=" + time.Now().Format(time.DateOnly) + "&accion=AJUSTE_STOCK")
	var aud struct {
		Entradas []struct {
			Resumen   string `json:"resumen"`
			EntidadID int64  `json:"entidad_id"`
			Usuario   struct {
				Nombre string `json:"nombre"`
			} `json:"usuario"`
		} `json:"entradas"`
	}
	if err := json.Unmarshal(b, &aud); err != nil || s != http.StatusOK || len(aud.Entradas) != 2 {
		t.Fatalf("auditoría = %d %s", s, b)
	}
	if e := aud.Entradas[0]; e.Resumen != "Jamón · 5,000 kg → 4,850 kg · «Pesé la pieza»" || e.EntidadID != jamon {
		t.Errorf("auditoría del jamón = %+v", e)
	}
	if e := aud.Entradas[1]; e.Resumen != "Yerba 1kg · 29 u. → 28 u. · «Conté el estante»" || e.EntidadID != yerba || e.Usuario.Nombre != dueno {
		t.Errorf("auditoría de la yerba = %+v", e)
	}

	// Con el control apagado los movimientos se siguen viendo; el stock va null, como en la ficha.
	c.global(false)
	if m := c.movimientosDe(yerba, ""); m.Stock != nil || len(m.Movimientos) != len(quiero) {
		t.Errorf("con el control apagado = %+v", m)
	}

	for ruta, codigo := range map[string]int{
		"/api/productos/99999/stock/movimientos":                                 http.StatusNotFound,
		fmt.Sprintf("/api/productos/%d/stock/movimientos?limite=0", yerba):       http.StatusBadRequest,
		fmt.Sprintf("/api/productos/%d/stock/movimientos?limite=201", yerba):     http.StatusBadRequest,
		fmt.Sprintf("/api/productos/%d/stock/movimientos?antes_de_id=x", yerba):  http.StatusBadRequest,
		fmt.Sprintf("/api/productos/%d/stock/movimientos?sin_ventas=tal", yerba): http.StatusBadRequest,
	} {
		if s, b := c.get(ruta); s != codigo {
			t.Errorf("%s = %d %s; quiero %d", ruta, s, b, codigo)
		}
	}
}
