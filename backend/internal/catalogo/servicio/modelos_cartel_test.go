// RF-16 (T-DIS-14, propuesta 0060, ADR 0078): modelos de cartel de oferta del Dueño. Mismo validador que las
// etiquetas (CP-76) con {{precio}} obligatoria, baja lógica y final, tope de 20, nombre único entre activos y
// prueba impresa por el mismo camino de imagen (GS v 0), comparada con el golden de la etiqueta con modelo.
package servicio_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

const svgCartelValido = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 200" width="576" height="200">` +
	`<rect x="0" y="0" width="576" height="200" fill="white"/>` +
	`<text x="10" y="40" font-family="Liberation Sans" font-size="28" fill="black">{{nombre}}</text>` +
	`<text x="10" y="130" font-family="Liberation Sans" font-size="80" fill="black">{{precio}}</text>` +
	`<text x="10" y="170" font-size="20" fill="black">Antes {{precio_antes}} · {{vigencia}}</text>` +
	`<rect id="codigo_barras" x="380" y="140" width="180" height="50" fill="white"/></svg>`

func svgCartelCon(cuerpo string) []byte {
	return []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 200">` + cuerpo + `</svg>`)
}

// RF-16: subir un modelo válido, listarlo y verlo con su SVG re-serializado.
func TestModelosCartel_Subir(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	m, avisos, err := s.svc.SubirModeloCartel(conCaja(t), "  Oferta grande  ", []byte(svgCartelValido))
	if err != nil {
		t.Fatal(err)
	}
	if m.ID <= 0 || m.Nombre != "Oferta grande" || m.AltoPx != 200 || !m.Activo || !m.TieneCodigoBarras || len(avisos) != 0 {
		t.Errorf("modelo = %+v, avisos %v", m, avisos)
	}
	if !slices.Equal(m.Marcas, []string{"nombre", "precio", "precio_antes", "vigencia"}) {
		t.Errorf("marcas = %v", m.Marcas)
	}
	ls, err := s.svc.ModelosCartel(conCaja(t))
	if err != nil || len(ls) != 1 || ls[0].ID != m.ID {
		t.Fatalf("lista = %+v, %v", ls, err)
	}
	v, err := s.svc.ModeloCartel(conCaja(t), m.ID)
	if err != nil || !strings.HasPrefix(v.SVG, `<?xml`) || !strings.Contains(v.SVG, "{{precio}}") {
		t.Errorf("ver = %q, %v; quiero el SVG re-serializado", v.SVG, err)
	}
	// Los modelos de etiqueta no se mezclan con los de cartel.
	et, err := s.svc.ModelosEtiqueta(conCaja(t))
	if err != nil || len(et) != 5 || !et[0].Clasica {
		t.Errorf("modelos de etiqueta = %+v, %v; quiero la clásica y los del sistema", et, err)
	}
}

// RF-16: lo que el validador rechaza no se guarda (sin {{precio}}, enlace externo, imagen) y el nombre se revisa.
func TestModelosCartel_Rechazos(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	precio := `<text x="10" y="130" font-size="80" fill="black">{{precio}}</text>`
	for _, c := range []struct {
		nombre, modelo string
		svg            []byte
		codigo         string
	}{
		{"sin precio", "A", svgCartelCon(`<text x="10" y="40" font-size="28" fill="black">{{nombre}}</text>`), "svg_sin_precio"},
		{"enlace externo", "A", svgCartelCon(precio + `<rect x="0" y="0" width="5" height="5" href="https://x.com/a.png"/>`), "svg_enlace"},
		{"imagen", "A", svgCartelCon(precio + `<image x="0" y="0" width="5" height="5"/>`), "svg_enlace"},
		{"no es SVG", "A", []byte("hola"), "svg_invalido"},
		{"sin nombre de modelo", "   ", svgCartelCon(precio), "datos_invalidos"},
		{"nombre de 61", strings.Repeat("n", 61), svgCartelCon(precio), "datos_invalidos"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			_, _, err := s.svc.SubirModeloCartel(conCaja(t), c.modelo, c.svg)
			quiereCodModelo(t, err, c.codigo)
		})
	}
	if ls, _ := s.svc.ModelosCartel(conCaja(t)); len(ls) != 0 {
		t.Errorf("se guardaron %d modelos; quiero 0", len(ls))
	}
	if _, err := s.svc.ValidarModeloCartel(svgCartelCon(`<text x="10" y="40" font-size="28" fill="black">{{nombre}}</text>`)); err == nil {
		t.Error("validar sin precio: lo aceptó")
	}
}

// RF-16: nombre único entre activos (sin distinguir mayúsculas) y tope de 20 activos.
func TestModelosCartel_NombreYTope(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	if _, _, err := s.svc.SubirModeloCartel(conCaja(t), "Estrella", []byte(svgCartelValido)); err != nil {
		t.Fatal(err)
	}
	_, _, err := s.svc.SubirModeloCartel(conCaja(t), "ESTRELLA", []byte(svgCartelValido))
	quiereCodModelo(t, err, "modelo_repetido")
	for i := 1; i < 20; i++ {
		if _, _, err := s.svc.SubirModeloCartel(conCaja(t), fmt.Sprintf("M%d", i), []byte(svgCartelValido)); err != nil {
			t.Fatalf("modelo %d: %v", i, err)
		}
	}
	_, _, err = s.svc.SubirModeloCartel(conCaja(t), "M20", []byte(svgCartelValido))
	quiereCodModelo(t, err, "modelos_tope")
}

// RF-16, RN-21 (baja lógica): la baja es idempotente y final; un modelo dado de baja no se imprime ni se prueba,
// y su nombre queda libre.
func TestModelosCartel_Baja(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	m, _, err := s.svc.SubirModeloCartel(conCaja(t), "Verano", []byte(svgCartelValido))
	if err != nil {
		t.Fatal(err)
	}
	if alto, err := s.svc.ModeloCartelParaImprimir(conCaja(t), m.ID); err != nil || alto != 200 {
		t.Fatalf("para imprimir = %d, %v", alto, err)
	}
	for range 2 {
		b, err := s.svc.BajaModeloCartel(conCaja(t), m.ID)
		if err != nil || b.Activo {
			t.Fatalf("baja = %+v, %v", b, err)
		}
	}
	_, err = s.svc.ModeloCartelParaImprimir(conCaja(t), m.ID)
	quiereCodModelo(t, err, "modelo_de_baja")
	_, err = s.svc.ImprimirPruebaCartel(conCaja(t), m.ID, pngEtiqueta(t, 200, true))
	quiereCodModelo(t, err, "modelo_de_baja")
	_, err = s.svc.BajaModeloCartel(conCaja(t), 999)
	quiereCodModelo(t, err, "no_existe")
	_, err = s.svc.ModeloCartelParaImprimir(conCaja(t), 999)
	quiereCodModelo(t, err, "no_existe")
	if ls, _ := s.svc.ModelosCartel(conCaja(t)); len(ls) != 0 {
		t.Errorf("lista = %+v; quiero vacía", ls)
	}
	if _, _, err := s.svc.SubirModeloCartel(conCaja(t), "Verano", []byte(svgCartelValido)); err != nil {
		t.Errorf("el nombre de un modelo dado de baja tiene que quedar libre: %v", err)
	}
}

// RF-16: prueba impresa de un modelo guardado y de un SVG sin guardar, por la impresora falsa (GS v 0). Mismo
// PNG que la etiqueta con modelo => mismos bytes que el golden etiqueta-modelo.bin. Un doble clic no imprime dos
// veces; una imagen de otro alto o sin negros no sale.
func TestModelosCartel_Prueba(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	m, _, err := s.svc.SubirModeloCartel(conCaja(t), "Prueba", []byte(svgCartelValido))
	if err != nil {
		t.Fatal(err)
	}
	png := pngEtiqueta(t, 200, true)
	r, err := s.svc.ImprimirPruebaCartel(conCaja(t), m.ID, png)
	if err != nil || !r.Impresa || r.Repetida {
		t.Fatalf("prueba = %+v, %v", r, err)
	}
	if s.imp.nImagenes() != 1 {
		t.Fatalf("imágenes = %d; quiero 1", s.imp.nImagenes())
	}
	golden(t, s.imp.imagenes[0])
	r, err = s.svc.ImprimirPruebaCartel(conCaja(t), m.ID, png)
	if err != nil || !r.Repetida || s.imp.nImagenes() != 1 {
		t.Errorf("doble clic = %+v, %v, %d imágenes; quiero repetida sin imprimir", r, err, s.imp.nImagenes())
	}
	_, err = s.svc.ImprimirPruebaCartel(conCaja(t), m.ID, pngEtiqueta(t, 300, true))
	quiereCodModelo(t, err, "imagen_invalida")
	_, err = s.svc.ImprimirPruebaCartel(conCaja(t), m.ID, pngEtiqueta(t, 200, false))
	quiereCodModelo(t, err, "imagen_invalida")

	// Sin guardar: se valida igual que al subir.
	r, err = s.svc.ImprimirPruebaCartelSVG(conCaja(t), []byte(strings.Replace(svgCartelValido, "Antes", "Era", 1)), png)
	if err != nil || !r.Impresa || s.imp.nImagenes() != 2 {
		t.Errorf("prueba sin guardar = %+v, %v, %d imágenes", r, err, s.imp.nImagenes())
	}
	_, err = s.svc.ImprimirPruebaCartelSVG(conCaja(t), svgCartelCon(`<text x="1" y="20" font-size="9" fill="black">{{nombre}}</text>`), png)
	quiereCodModelo(t, err, "svg_sin_precio")

	// Con la impresora caída la prueba no sale y lo dice.
	s.imp.fallarImg = true
	r, err = s.svc.ImprimirPruebaCartelSVG(conCaja(t), []byte(strings.Replace(svgCartelValido, "Antes", "Fue", 1)), png)
	if err != nil || r.Impresa || r.Mensaje == "" {
		t.Errorf("impresora caída = %+v, %v; quiero no impresa con mensaje", r, err)
	}
}
