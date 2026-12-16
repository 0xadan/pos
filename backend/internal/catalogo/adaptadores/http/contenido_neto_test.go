// RF-16, 7.2 PRODUCTO (T-PC6-18, tanda 1): contenido neto en GET/POST/PUT /api/productos. Opcional:
// un PUT sin los campos conserva el contenido; null y null lo saca; pasar a pesable con contenido da 400.
package http_test

import (
	"fmt"
	"strings"
	"testing"

	"pos/backend/internal/shared/operador"
)

func (r respuesta) quiereMensaje(t *testing.T, mensaje string) {
	t.Helper()
	r.quiereError(t, 400, "datos_invalidos")
	if !strings.Contains(string(r.cuerpo), mensaje) {
		t.Fatalf("mensaje: %s; quiero %q", r.cuerpo, mensaje)
	}
}

// RF-16: contenido neto en la API de productos.
func TestContenidoNeto_API(t *testing.T) {
	a := nuevaAPI(t, true)
	a.como(operador.RolDueno, true)
	nuevo := a.yerba("2001")
	nuevo["contenido_milesimas"], nuevo["unidad_contenido"] = 500, "G"
	p := a.pedir("POST", "/api/productos", nuevo).quiere(t, 201).objeto(t)
	if num(t, p, "contenido_milesimas") != 500 || p["unidad_contenido"] != "G" {
		t.Fatalf("alta = %v; quiero 500 G", p)
	}
	ruta := fmt.Sprintf("/api/productos/%d", id(t, p))
	if g := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t); num(t, g, "contenido_milesimas") != 500 || g["unidad_contenido"] != "G" {
		t.Errorf("GET = %v", g)
	}

	// Sin el campo, un PUT conserva (un cliente viejo no lo pisa).
	c := cuerpoDe(p)
	c["nombre"] = "Yerba Playadito 500 g"
	m := a.pedir("PUT", ruta, c).quiere(t, 200).objeto(t)
	if num(t, m, "contenido_milesimas") != 500 || m["unidad_contenido"] != "G" || m["nombre"] != "Yerba Playadito 500 g" {
		t.Errorf("PUT sin los campos = %v; quiero que conserve 500 G", m)
	}
	// Cambiar a litros.
	c["contenido_milesimas"], c["unidad_contenido"] = 1500, "ML"
	if m := a.pedir("PUT", ruta, c).quiere(t, 200).objeto(t); num(t, m, "contenido_milesimas") != 1500 || m["unidad_contenido"] != "ML" {
		t.Errorf("PUT con ML = %v", m)
	}
	// Errores del contrato.
	malo := func(cont, unidad any) respuesta {
		x := cuerpoDe(p)
		x["contenido_milesimas"], x["unidad_contenido"] = cont, unidad
		return a.pedir("PUT", ruta, x)
	}
	malo(500, nil).quiereMensaje(t, "Cargá el contenido y su unidad, o ninguno.")
	malo(nil, "G").quiereMensaje(t, "Cargá el contenido y su unidad, o ninguno.")
	malo(0, "G").quiereMensaje(t, "El contenido neto no es válido.")
	malo(500, "KG").quiereMensaje(t, "El contenido neto no es válido.")
	malo(1_000_001, "G").quiereMensaje(t, "El contenido neto no es válido.")
	ped := a.jamon()
	ped["contenido_milesimas"], ped["unidad_contenido"] = 500, "G"
	a.pedir("POST", "/api/productos", ped).quiereMensaje(t, "El contenido neto va solo en productos por unidad.")

	// Pasar a pesable conservando el contenido: hay que sacarlo antes.
	aPesable := cuerpoDe(a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t))
	aPesable["tipo"], aPesable["plu"], aPesable["precio_venta_centavos"], aPesable["precio_kg_centavos"] = "PESABLE", 150, nil, 400000
	a.pedir("PUT", ruta, aPesable).quiereMensaje(t, "Sacá el contenido neto antes de pasarlo a pesable.")
	// null y null saca el contenido; después sí.
	aPesable["contenido_milesimas"], aPesable["unidad_contenido"] = nil, nil
	m = a.pedir("PUT", ruta, aPesable).quiere(t, 200).objeto(t)
	if m["contenido_milesimas"] != nil || m["unidad_contenido"] != nil || m["tipo"] != "PESABLE" {
		t.Errorf("tras sacarlo y pasar a pesable = %v", m)
	}
	// Sin contenido el alta lo devuelve null.
	s := a.pedir("POST", "/api/productos", a.yerba("2002")).quiere(t, 201).objeto(t)
	if s["contenido_milesimas"] != nil || s["unidad_contenido"] != nil {
		t.Errorf("alta sin contenido = %v; quiero null y null", s)
	}
	// El listado también lo trae.
	for _, f := range a.pedir("GET", "/api/productos", nil).quiere(t, 200).lista(t) {
		if _, ok := f["contenido_milesimas"]; !ok {
			t.Fatalf("el listado no trae contenido_milesimas: %v", f)
		}
	}
}
