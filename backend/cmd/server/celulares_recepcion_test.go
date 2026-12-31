package main

import (
	"bytes"
	"net/http"
	"testing"
)

// RF-98 CP-117 con el servidor entero: el Dueño recibe con su celular y la PC ve cuánto llegó, cuánto faltó y el remito.
func TestRecepcion_DesdeElCelular_CP117(t *testing.T) {
	p := nuevoCatalogoPC(t)
	marta, _ := otroEncargado(t, p, "Marta", pinMarta)
	fideos := p.producto("Fideos Matarazzo 500 g", "NORMAL", 150_000, 100_000)
	id := p.borradorDe(t, map[string]any{"producto_id": fideos, "cantidad_milesimas": 24_000, "unidades_por_pack": 12})
	if s, b := p.post("/api/pedidos/"+itoa(id)+"/enviar", map[string]any{"incluye_costos": false, "medio": "COPIADO"}); s != http.StatusOK {
		t.Fatalf("enviar = %d %s", s, b)
	}
	const lista1 = "/api/celular/pedidos/enviados"
	cel, pc := "/api/celular/pedidos/"+itoa(id)+"/recepcion", "/api/pedidos/"+itoa(id)+"/recepcion"

	r, _ := p.duenoTel.pide("GET", lista1, nil, http.StatusOK)
	campos(t, "para recibir", lista(t, r, "pedidos")[0], map[string]any{"id": float64(id), "cantidad_items": float64(1), "recepcion": nil})
	r, _ = p.duenoTel.pide("GET", cel, nil, http.StatusOK)
	campos(t, "pedido", r, map[string]any{"estado": "ENVIADO", "fotos": float64(0)})
	x := lista(t, r, "renglones")[0]
	campos(t, "renglón", x, map[string]any{"descripcion": "Fideos Matarazzo 500 g", "tipo": "NORMAL", "unidades_por_pack": float64(12),
		"esperada_milesimas": float64(24_000), "recibida_milesimas": nil})

	cuerpo := map[string]any{"clave_solicitud": "r-1", "renglones": []map[string]any{{"item_id": x["item_id"], "esperada_milesimas": 24_000, "recibida_milesimas": 12_000}}}
	marta.rechazo("POST", cel, cuerpo, http.StatusForbidden, "sin_permiso", "")
	marta.rechazo("GET", lista1, nil, http.StatusForbidden, "sin_permiso", "")
	p.anaTel.rechazo("POST", cel, cuerpo, http.StatusForbidden, "sin_permiso", "")
	p.duenoTel.pide("POST", cel, cuerpo, http.StatusCreated)
	p.duenoTel.pide("POST", cel, cuerpo, http.StatusOK)

	r, _ = p.duenoTel.pide("GET", cel, nil, http.StatusOK)
	campos(t, "para corregir", lista(t, r, "renglones")[0], map[string]any{"recibida_milesimas": float64(12_000)})
	r, _ = p.duenoTel.pide("GET", lista1, nil, http.StatusOK)
	campos(t, "ya recibido", objeto(t, lista(t, r, "pedidos")[0], "recepcion"), map[string]any{"faltaron": float64(1)})

	s, b := p.pedir("GET", pc, nil, nil)
	if s != http.StatusOK {
		t.Fatalf("en la PC = %d %s", s, b)
	}
	for _, parte := range []string{`"faltaron":1`, `"producto_id":` + itoa(fideos), `"esperada_milesimas":24000`, `"recibida_milesimas":12000`, `"fotos":[]`} {
		if !bytes.Contains(b, []byte(parte)) {
			t.Errorf("en la PC falta %s: %s", parte, b)
		}
	}
	p.duenoTel.rechazo("GET", pc, nil, http.StatusForbidden, "no_desde_celular", "")
	if s, b := p.pedir("GET", pc+"/fotos/1", nil, nil); s != http.StatusNotFound {
		t.Errorf("foto que no está = %d %s", s, b)
	}
	if s, b := p.pedir("GET", cel, nil, nil); s != http.StatusNotFound {
		t.Errorf("la ruta del celular, en la PC = %d %s", s, b)
	}
}

// Con la compra cargada la recepción ya se usó: ni la PC ni el celular la ofrecen, y el pedido cerrado no la lista.
func TestRecepcion_ConLaCompraCargada_RF98(t *testing.T) {
	p := nuevoCatalogoPC(t)
	jamon := p.producto("Jamón cocido", "PESABLE", 1_200_000, 800_000)
	id := p.borradorDe(t, map[string]any{"producto_id": jamon, "cantidad_milesimas": 8_000, "unidades_por_pack": 1, "piezas": 2})
	if s, b := p.post("/api/pedidos/"+itoa(id)+"/enviar", map[string]any{"incluye_costos": false, "medio": "COPIADO"}); s != http.StatusOK {
		t.Fatalf("enviar = %d %s", s, b)
	}
	cel, pc := "/api/celular/pedidos/"+itoa(id)+"/recepcion", "/api/pedidos/"+itoa(id)+"/recepcion"
	recibir := func(clave string, esperada, recibida int) {
		t.Helper()
		r, _ := p.duenoTel.pide("GET", cel, nil, http.StatusOK)
		p.duenoTel.pide("POST", cel, map[string]any{"clave_solicitud": clave, "renglones": []map[string]any{
			{"item_id": lista(t, r, "renglones")[0]["item_id"], "esperada_milesimas": esperada, "recibida_milesimas": recibida}}}, http.StatusCreated)
	}
	enPC := func(ruta, parte string) {
		t.Helper()
		if s, b := p.pedir("GET", ruta, nil, nil); s != http.StatusOK || !bytes.Contains(b, []byte(parte)) {
			t.Errorf("%s = %d %s; quiero %s", ruta, s, b, parte)
		}
	}

	// La foto del remito: la misma dos veces queda una, y en la PC se ve igual.
	foto := pngDeCartel(t)
	for i, quiero := range []int{http.StatusCreated, http.StatusOK} {
		if s, b := p.duenoTel.subir(cel+"/fotos", foto); s != quiero {
			t.Errorf("foto, vez %d = %d %s; quiero %d", i, s, b, quiero)
		}
	}
	rutaFoto := pc + "/fotos/" + itoa(int64(consultar(t, p.dir, "SELECT id FROM pedido_recepcion_foto")))
	if s, b := p.pedir("GET", rutaFoto, nil, nil); s != http.StatusOK || !bytes.Equal(b, foto) {
		t.Errorf("foto en la PC = %d, %d bytes; quiero %d", s, len(b), len(foto))
	}
	p.duenoTel.rechazo("GET", rutaFoto, nil, http.StatusForbidden, "no_desde_celular", "")

	r, _ := p.duenoTel.pide("GET", cel, nil, http.StatusOK)
	campos(t, "entero", lista(t, r, "renglones")[0], map[string]any{"piezas": float64(2), "esperada_milesimas": float64(8_000)})
	recibir("r-1", 8_000, 3_900)
	enPC("/api/pedidos", `"faltaron":1`)
	compra := map[string]any{"clave_solicitud": "c-1", "proveedor_id": consultar(t, p.dir, "SELECT proveedor_id FROM pedido_proveedor"),
		"fecha": "2026-01-02", "numero_comprobante": nil, "aceptar_numero_repetido": false, "pedido_id": id,
		"pago": nil, "iva_centavos": nil, "percepciones_centavos": nil, "descuento_centavos": nil,
		"lineas": []map[string]any{{"producto_id": jamon, "cantidad_milesimas": 3_900, "costo_unitario_centavos": 800_000, "modo": "UNIDAD", "packs": 0, "unidades_por_pack": 0}}}
	if s, b := p.post("/api/compras", compra); s != http.StatusCreated {
		t.Fatalf("compra = %d %s", s, b)
	}
	enPC(pc, `"recepcion":null`)
	enPC("/api/pedidos", `"recepcion":null`)
	r, _ = p.duenoTel.pide("GET", cel, nil, http.StatusOK)
	// Las piezas eran de lo pedido entero.
	campos(t, "lo que falta", lista(t, r, "renglones")[0], map[string]any{"piezas": nil, "esperada_milesimas": float64(4_100), "recibida_milesimas": nil})

	// Marcado recibido sin cargar la segunda entrega: la lista no pide más la compra, y lo anotado se sigue viendo.
	recibir("r-2", 4_100, 4_000)
	enPC("/api/pedidos", `"faltaron":1`)
	if s, b := p.post("/api/pedidos/"+itoa(id)+"/recibido", nil); s != http.StatusOK {
		t.Fatalf("recibido = %d %s", s, b)
	}
	enPC("/api/pedidos", `"recepcion":null`)
	enPC(pc, `"recibida_milesimas":4000`)
}
