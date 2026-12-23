// RF-16 (T-DIS-14, ADR 0078): rutas de modelos de cartel del Dueño con el mux del catálogo. Los roles (Cajero 403
// antes de leer el cuerpo) están en shared/permisos/modelos_cartel_test.go.
//
//	GET  /api/carteles/modelos                 → {modelos:[{id,nombre,alto_px,activo,marcas,tiene_codigo_barras}]}
//	GET  /api/carteles/modelos/{id}            → lo mismo + svg
//	POST /api/carteles/modelos/validar {svg}   → {alto_px,marcas,tiene_codigo_barras,avisos}
//	POST /api/carteles/modelos {nombre,svg}    → 201 {modelo, avisos}
//	POST /api/carteles/modelos/{id}/baja       → modelo (activo false)
//	POST /api/carteles/modelos/{id}/prueba {png}, POST /api/carteles/modelos/prueba {svg,png} → {impresa,repetida}
package http_test

import (
	"strconv"
	"strings"
	"testing"
)

const rutaModelosCartel = "/api/carteles/modelos"

const svgCartelHTTP = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 200">` +
	`<text x="10" y="120" font-family="Liberation Sans" font-size="80" fill="black">{{precio}}</text>` +
	`<text x="10" y="180" font-size="20" fill="black">{{nombre}}</text></svg>`

// RF-16: validar → subir → listar → ver → prueba → baja.
func TestHTTP_ModelosCartel_Flujo(t *testing.T) {
	a, imp := apiModelos(t)

	v := a.pedir("POST", rutaModelosCartel+"/validar", map[string]any{"svg": svgCartelHTTP}).quiere(t, 200).objeto(t)
	if num(t, v, "alto_px") != 200 || v["tiene_codigo_barras"] != false || v["avisos"] == nil {
		t.Errorf("validar = %v", v)
	}
	if got := strings.Join(marcasModelo(t, v), ","); got != "nombre,precio" {
		t.Errorf("marcas = %s", got)
	}

	r := a.pedir("POST", rutaModelosCartel, map[string]any{"nombre": "Cartel grande", "svg": svgCartelHTTP}).quiere(t, 201).objeto(t)
	m, _ := r["modelo"].(map[string]any)
	if m == nil || m["nombre"] != "Cartel grande" || num(t, m, "alto_px") != 200 || m["activo"] != true || r["avisos"] == nil {
		t.Fatalf("subir = %v", r)
	}
	if _, hay := m["svg"]; hay {
		t.Error("subir no devuelve el svg")
	}
	mid := id(t, m)

	l := a.pedir("GET", rutaModelosCartel, nil).quiere(t, 200).objeto(t)["modelos"].([]any)
	if len(l) != 1 {
		t.Fatalf("lista = %v; quiero 1", l)
	}
	ver := a.pedir("GET", rutaModelosCartel+"/"+strconv.FormatInt(mid, 10), nil).quiere(t, 200).objeto(t)
	if s, _ := ver["svg"].(string); !strings.Contains(s, "{{precio}}") {
		t.Errorf("ver = %v; quiero el svg", ver)
	}
	// Los de etiqueta no cambian: la clásica y los cuatro del sistema.
	if et := a.pedir("GET", rutaModelos, nil).quiere(t, 200).objeto(t)["modelos"].([]any); len(et) != 5 {
		t.Errorf("modelos de etiqueta = %v", et)
	}

	p := a.pedir("POST", rutaModelosCartel+"/"+strconv.FormatInt(mid, 10)+"/prueba", map[string]any{"png": pngB64(t, 200)}).quiere(t, 200).objeto(t)
	if p["impresa"] != true || imp.imagenes != 1 {
		t.Errorf("prueba = %v, imágenes %d", p, imp.imagenes)
	}
	a.pedir("POST", rutaModelosCartel+"/"+strconv.FormatInt(mid, 10)+"/prueba", map[string]any{"png": pngB64(t, 300)}).quiereError(t, 400, "imagen_invalida")
	p = a.pedir("POST", rutaModelosCartel+"/prueba", map[string]any{"svg": strings.Replace(svgCartelHTTP, "80", "90", 1), "png": pngB64(t, 200)}).quiere(t, 200).objeto(t)
	if p["impresa"] != true || imp.imagenes != 2 {
		t.Errorf("prueba sin guardar = %v, imágenes %d", p, imp.imagenes)
	}

	b := a.pedir("POST", rutaModelosCartel+"/"+strconv.FormatInt(mid, 10)+"/baja", nil).quiere(t, 200).objeto(t)
	if b["activo"] != false {
		t.Errorf("baja = %v", b)
	}
	if l := a.pedir("GET", rutaModelosCartel, nil).quiere(t, 200).objeto(t)["modelos"].([]any); len(l) != 0 {
		t.Errorf("tras la baja = %v", l)
	}
	a.pedir("POST", rutaModelosCartel+"/999/baja", nil).quiereError(t, 404, "no_existe")
}

// RF-16: lo que no pasa el validador (sin {{precio}}, enlace externo, imagen) no se guarda.
func TestHTTP_ModelosCartel_Rechazos(t *testing.T) {
	a, _ := apiModelos(t)
	precio := `<text x="10" y="120" font-size="80" fill="black">{{precio}}</text>`
	cab := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 200">`
	for _, c := range []struct {
		nombre, svg, codigo string
	}{
		{"sin precio", cab + `<text x="10" y="40" font-size="20" fill="black">{{nombre}}</text></svg>`, "svg_sin_precio"},
		{"enlace externo", cab + precio + `<rect x="0" y="0" width="5" height="5" href="https://x.com/a.png"/></svg>`, "svg_enlace"},
		{"imagen", cab + precio + `<image x="0" y="0" width="5" height="5"/></svg>`, "svg_enlace"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			r := a.pedir("POST", rutaModelosCartel, map[string]any{"nombre": "X", "svg": c.svg})
			if r.codigo < 400 || r.codigo >= 500 || !strings.Contains(string(r.cuerpo), c.codigo) {
				t.Errorf("subir = %d %s; quiero 4xx %s", r.codigo, r.cuerpo, c.codigo)
			}
		})
	}
	if l := a.pedir("GET", rutaModelosCartel, nil).quiere(t, 200).objeto(t)["modelos"].([]any); len(l) != 0 {
		t.Errorf("se guardó algo: %v", l)
	}
}
