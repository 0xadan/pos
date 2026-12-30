// T-AND1-02, tanda 2: cambiar un precio desde el celular (RF-23, RF-93, RF-15, RN-21, CP-105). Plan «Diseño › Precio» y
// ajustes 6 y 10.
package main

import (
	"net/http"
	"strings"
	"sync"
	"testing"
)

// RF-23: el precio visto ya no es el actual; no se escribe nada y se dice quién lo cambió.
func TestCelular_PrecioVistoViejo_RF23(t *testing.T) {
	p := nuevoCatalogoPC(t)
	id := p.producto("Yerba 500g", "NORMAL", 250_000, 200_000)
	p.cambiarPrecioPC(id, "Yerba 500g", 270_000, 200_000)
	antes := p.escrito()

	r := p.anaTel.precio(id, pedidoPrecio(290_000, 250_000, "v-1")).error(t, http.StatusConflict, "precio_cambio")
	dueno := texto(t, p.dir, "SELECT nombre FROM usuario WHERE rol = 'DUENO'")
	if r.Error.PrecioActualCentavos != 270_000 || r.Error.Usuario != dueno || r.Error.CambiadoEn == "" {
		t.Errorf("error = %+v; quiero actual 270000, usuario %q y cambiado_en", r.Error, dueno)
	}
	if got := p.escrito(); got != antes || p.precioDe(id) != 270_000 {
		t.Errorf("escribió algo: %v → %v, precio %d", antes, got, p.precioDe(id))
	}
}

// RF-23 RF-15: un cambio bueno deja historial a nombre del Cajero, auditoría y etiqueta; repetir la clave no repite nada.
func TestCelular_PrecioClaveRepetida_RF23(t *testing.T) {
	p := nuevoCatalogoPC(t)
	id := p.producto("Yerba 500g", "NORMAL", 250_000, 200_000)
	antes := p.escrito()

	uno := p.anaTel.precio(id, pedidoPrecio(290_000, 250_000, "c-1")).ok(t)
	if uno.Producto.ID != id || uno.Producto.PrecioVentaCentavos == nil || *uno.Producto.PrecioVentaCentavos != 290_000 ||
		uno.PrecioAntesCentavos != 250_000 || uno.ProductosCambiados != 1 || uno.EtiquetaID == nil {
		t.Fatalf("respuesta = %s", uno.cuerpo)
	}
	if strings.Contains(uno.cuerpo, "costo") || strings.Contains(uno.cuerpo, "margen") {
		t.Errorf("el Cajero ve costos: %s", uno.cuerpo)
	}
	despues := p.escrito()
	if want := [4]int{antes[0] + 1, antes[1], antes[2] + 1, antes[3] + 1}; despues[0] != want[0] || despues[2] != want[2] || despues[3] != want[3] {
		t.Errorf("escrito = %v; quiero %v", despues, want)
	}
	if n := consultar(t, p.dir, `SELECT count(*) FROM log_auditoria l JOIN dispositivo d ON d.id = l.dispositivo_id
		WHERE l.accion = 'PRECIO_CAMBIADO' AND l.usuario_id = ? AND d.tipo = 'PWA'`, p.anaID); n != 1 {
		t.Errorf("auditoría a nombre de Ana y del celular = %d", n)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM cola_etiqueta WHERE id = ? AND producto_id = ? AND estado = 'PENDIENTE'", *uno.EtiquetaID, id); n != 1 {
		t.Errorf("etiqueta pendiente = %d", n)
	}

	dos := p.anaTel.precio(id, pedidoPrecio(290_000, 250_000, "c-1")).ok(t)
	if dos.Producto.ID != id || dos.PrecioAntesCentavos != 250_000 || dos.EtiquetaID == nil || *dos.EtiquetaID != *uno.EtiquetaID {
		t.Errorf("la repetida no devuelve lo guardado: %s / %s", uno.cuerpo, dos.cuerpo)
	}
	p.anaTel.precio(id, pedidoPrecio(300_000, 250_000, "c-1")).error(t, http.StatusConflict, "clave_repetida")
	if got := p.escrito(); got != despues || p.precioDe(id) != 290_000 {
		t.Errorf("la clave repetida escribió: %v → %v, precio %d", despues, got, p.precioDe(id))
	}
}

// RF-23: dos a la vez sobre $2.500: uno gana y el otro recibe precio_cambio.
func TestCelular_PrecioCruzados_RF23(t *testing.T) {
	p := nuevoCatalogoPC(t)
	id := p.producto("Yerba 500g", "NORMAL", 250_000, 200_000)
	antes := p.escrito()

	var r [2]respuestaPrecio
	var wg sync.WaitGroup
	for i, tel := range []*telefono{p.anaTel, p.duenoTel} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r[i] = tel.precio(id, pedidoPrecio(260_000+int64(i)*10_000, 250_000, []string{"x-1", "x-2"}[i]))
		}()
	}
	wg.Wait()
	ganador := 0
	if r[1].estado == http.StatusOK {
		ganador = 1
	}
	r[ganador].ok(t)
	r[1-ganador].error(t, http.StatusConflict, "precio_cambio")
	if got := p.escrito(); got[0] != antes[0]+1 || p.precioDe(id) != 260_000+ganador*10_000 {
		t.Errorf("historial %d → %d, precio %d, ganó %d", antes[0], got[0], p.precioDe(id), ganador)
	}
}

// CP-105 RN-21: el Cajero no baja del costo, sin que el texto lo nombre; el intento queda anotado. El Dueño sí puede.
func TestCelular_PrecioBajoElCosto_CP105(t *testing.T) {
	p := nuevoCatalogoPC(t)
	id := p.producto("Yerba 500g", "NORMAL", 250_000, 200_000)
	antes := p.escrito()

	r := p.anaTel.precio(id, pedidoPrecio(199_999, 250_000, "b-1")).error(t, http.StatusConflict, "precio_muy_bajo")
	if r.Error.Mensaje != "Ese precio es muy bajo para este producto. No se cambió. Consultalo con el Dueño." {
		t.Errorf("mensaje = %q", r.Error.Mensaje)
	}
	for _, prohibido := range []string{"200000", "2000", "2.000", "costo"} {
		if strings.Contains(r.cuerpo, prohibido) {
			t.Errorf("la respuesta deja ver el costo (%q): %s", prohibido, r.cuerpo)
		}
	}
	if got := p.escrito(); got != antes || p.precioDe(id) != 250_000 {
		t.Errorf("escribió algo: %v → %v", antes, got)
	}
	if n := consultar(t, p.dir, `SELECT count(*) FROM log_auditoria l JOIN dispositivo d ON d.id = l.dispositivo_id
		WHERE l.accion = 'PRECIO_BAJO_RECHAZADO' AND l.usuario_id = ? AND d.tipo = 'PWA'`, p.anaID); n != 1 {
		t.Errorf("PRECIO_BAJO_RECHAZADO = %d; quiero 1 (sobrevive al rechazo)", n)
	}

	// Igual al costo pasa.
	p.anaTel.precio(id, pedidoPrecio(200_000, 250_000, "b-2")).ok(t)
	// Sin costo cargado no hay piso.
	sin := p.producto("Alfajor", "NORMAL", 80_000, 0)
	p.anaTel.precio(sin, pedidoPrecio(100, 80_000, "b-3")).ok(t)
	// El Dueño puede quedar por debajo.
	p.duenoTel.precio(id, pedidoPrecio(199_900, 200_000, "b-4")).ok(t)
	if n := consultar(t, p.dir, "SELECT count(*) FROM log_auditoria WHERE accion = 'PRECIO_BAJO_RECHAZADO'"); n != 1 {
		t.Errorf("rechazos anotados = %d", n)
	}
}

// RF-93 ADR 0081: el precio de un grupo lo cambia solo el Dueño, confirmando.
func TestCelular_PrecioDeGrupo_RF93(t *testing.T) {
	p := nuevoCatalogoPC(t)
	ids := []int64{}
	for _, n := range []string{"Coca 2,25", "Fanta 2,25", "Sprite 2,25"} {
		ids = append(ids, p.producto(n, "NORMAL", 365_000, 250_000))
	}
	s, b := p.post("/api/grupos-precio", map[string]any{"nombre": "Gaseosas 2,25 L", "producto_id": ids[0]})
	if s != http.StatusCreated {
		t.Fatalf("grupo = %d %s", s, b)
	}
	grupo := idDe(t, b, "")
	for _, id := range ids[1:] {
		if s, b := p.post("/api/grupos-precio/"+itoa(grupo)+"/productos", map[string]any{"producto_id": id, "confirmar_diferencia": true}); s != http.StatusOK {
			t.Fatalf("sumar al grupo = %d %s", s, b)
		}
	}
	antes := p.escrito()

	cuerpo := pedidoPrecio(399_000, 365_000, "g-1")
	cuerpo["confirmar_grupo"] = true
	p.anaTel.precio(ids[0], cuerpo).error(t, http.StatusForbidden, "sin_permiso")
	p.duenoTel.precio(ids[0], pedidoPrecio(399_000, 365_000, "g-2")).error(t, http.StatusConflict, "confirmar_grupo")
	if got := p.escrito(); got != antes {
		t.Fatalf("escribió antes de confirmar: %v → %v", antes, got)
	}
	cuerpo = pedidoPrecio(399_000, 365_000, "g-3")
	cuerpo["confirmar_grupo"] = true
	if r := p.duenoTel.precio(ids[0], cuerpo).ok(t); r.ProductosCambiados != 3 {
		t.Errorf("productos_cambiados = %d; quiero 3", r.ProductosCambiados)
	}
	for _, id := range ids {
		if n := consultar(t, p.dir, "SELECT count(*) FROM historial_precio WHERE producto_id = ? AND valor_nuevo_centavos = 399000", id); n != 1 || p.precioDe(id) != 399_000 {
			t.Errorf("producto %d: historial %d, precio %d", id, n, p.precioDe(id))
		}
	}
}

// RF-15: en un pesable se compara y se cambia el precio del kilo.
func TestCelular_PrecioPesable_RF15(t *testing.T) {
	p := nuevoCatalogoPC(t)
	id := p.producto("Queso cremoso", "PESABLE", 1_200_000, 800_000)
	p.anaTel.precio(id, pedidoPrecio(790_000, 1_200_000, "k-1")).error(t, http.StatusConflict, "precio_muy_bajo")
	r := p.anaTel.precio(id, pedidoPrecio(1_250_000, 1_200_000, "k-2")).ok(t)
	if r.Producto.PrecioKgCentavos == nil || *r.Producto.PrecioKgCentavos != 1_250_000 || r.Producto.PrecioVentaCentavos != nil {
		t.Errorf("respuesta = %s", r.cuerpo)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM historial_precio WHERE producto_id = ? AND campo = 'PRECIO_KG' AND valor_nuevo_centavos = 1250000", id); n != 1 {
		t.Errorf("historial PRECIO_KG = %d", n)
	}
}

// RF-23, ajuste 10: precio libre, producto de baja, precio 0 o negativo y precio igual.
func TestCelular_PrecioQueNoSeCambia_RF23(t *testing.T) {
	p := nuevoCatalogoPC(t)
	libre := p.producto("Varios del kiosco", "PRECIO_LIBRE", 0, 0)
	normal := p.producto("Yerba 500g", "NORMAL", 250_000, 200_000)
	baja := p.producto("Galletitas viejas", "NORMAL", 100_000, 0)
	if s, b := p.post("/api/productos/"+itoa(baja)+"/baja", map[string]any{}); s >= 300 {
		t.Fatalf("baja = %d %s", s, b)
	}
	antes := p.escrito()

	p.duenoTel.precio(libre, pedidoPrecio(10_000, 0, "n-1")).error(t, http.StatusConflict, "sin_precio_fijo")
	for i, caso := range []struct {
		que           string
		id            int64
		precio, visto int64
	}{
		{"precio 0", normal, 0, 250_000},
		{"precio negativo", normal, -100, 250_000},
		{"producto de baja", baja, 120_000, 100_000},
	} {
		if r := p.duenoTel.precio(caso.id, pedidoPrecio(caso.precio, caso.visto, "n-2"+itoa(int64(i)))); r.estado != http.StatusBadRequest && r.estado != http.StatusConflict {
			t.Errorf("%s = %d %s; quiero 400 o 409", caso.que, r.estado, r.cuerpo)
		}
	}
	r := p.anaTel.precio(normal, pedidoPrecio(250_000, 250_000, "n-3")).ok(t)
	if r.ProductosCambiados != 0 || r.EtiquetaID != nil {
		t.Errorf("mismo precio = %s; quiero 0 cambiados y sin etiqueta", r.cuerpo)
	}
	got := p.escrito()
	if got[0] != antes[0] || got[1] != antes[1] || got[3] != antes[3] || p.precioDe(normal) != 250_000 || p.precioDe(baja) != 100_000 {
		t.Errorf("escribió algo: %v → %v", antes, got)
	}
}
