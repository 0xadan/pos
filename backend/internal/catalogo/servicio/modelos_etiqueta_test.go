// RF-15 CP-76 @PC-6 (T-PC6-21, tanda 2, 02-plan.md «Contrato de la API», D1-D13,
// A1-A5): modelos de etiqueta del Dueño. Imprimir con modelo, prueba impresa,
// validar sin guardar, topes y baja/predeterminado.
//
// Contrato que asumen estas pruebas (catalogo/servicio; hoy son stubs):
//
//	ImpresoraEtiquetas suma ImprimirImagen(ctx, *raster.Mapa) error
//	(*Servicio) ValidarModelo(svg []byte) (dominio.Analisis, error)                      // no guarda
//	(*Servicio) SubirModelo(ctx, nombre string, svg []byte) (dominio.ModeloEtiqueta, avisos []string, error)
//	(*Servicio) ModelosEtiqueta(ctx) ([]dominio.ModeloEtiqueta, error)                  // activos, la clásica primero
//	(*Servicio) ModeloEtiqueta(ctx, id) (dominio.ModeloEtiqueta, error)                 // con SVG (nil en la clásica)
//	(*Servicio) BajaModelo / PredeterminarModelo(ctx, id) (dominio.ModeloEtiqueta, error) // idempotentes
//	(*Servicio) DatosEtiquetas(ctx, ids []int64) ([]DatosEtiquetaModelo, error)         // 1..20; sin las no pendientes
//	(*Servicio) DatosEtiquetaProducto(ctx, productoID) (DatosEtiquetaModelo, error)
//	(*Servicio) ImprimirConModelo(ctx, modeloID, []EtiquetaImagen{ID, Version, PNG}) (ResultadoImpresion, error)
//	(*Servicio) ImprimirPruebaModelo(ctx, modeloID, productoID, version, png) (ResultadoPrueba, error)
//	(*Servicio) ImprimirPruebaSVG(ctx, svg, productoID, version, png) (ResultadoPrueba, error)
//
// Errores (*dominio.Error.Codigo): no_existe, modelo_de_baja, modelo_clasico,
// modelo_no_sirve_pesable, etiqueta_desactualizada, imagen_invalida,
// imagen_muy_grande, modelo_repetido, modelos_tope, datos_invalidos, etiqueta_sin_precio, svg_*.
package servicio_test

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	hwdom "pos/backend/internal/hardware/dominio"
	"pos/backend/internal/shared/raster"
)

var actualizar = flag.Bool("actualizar", false, "regenera testdata/escpos/etiqueta-modelo.bin")

const dirEscposModelo = "../../../../testdata/escpos"

// impresoraImagenFalsa cumple servicio.ImpresoraEtiquetas con la ruta clásica y la de imagen.
type impresoraImagenFalsa struct {
	mu          sync.Mutex
	clasicas    int
	imagenes    []*raster.Mapa
	fallarImg   bool
	antesImagen func() // corre antes de registrar (para forzar carreras)
}

var _ servicio.ImpresoraEtiquetas = (*impresoraImagenFalsa)(nil)

func (f *impresoraImagenFalsa) ImprimirEtiqueta(context.Context, dominio.DatosEtiqueta) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clasicas++
	return nil
}

func (f *impresoraImagenFalsa) ImprimirImagen(_ context.Context, m *raster.Mapa) error {
	if f.antesImagen != nil {
		f.antesImagen()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fallarImg {
		return errSinPapel
	}
	f.imagenes = append(f.imagenes, m)
	return nil
}

func (f *impresoraImagenFalsa) total() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.clasicas + len(f.imagenes)
}

func (f *impresoraImagenFalsa) nImagenes() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.imagenes)
}

func svgPrueba(t *testing.T, nombre string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// pngEtiqueta hace un PNG de 576 x alto, blanco con una franja negra (negros=false: todo blanco).
func pngEtiqueta(t *testing.T, alto int, negros bool) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, 576, alto))
	for i := range img.Pix {
		img.Pix[i] = 0xFF
	}
	if negros {
		for y := 10; y < min(60, alto); y++ {
			for x := 10; x < 300; x++ {
				img.SetGray(x, y, color.Gray{0})
			}
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// pngEnorme es un PNG de 1 bit de 576 x alto: casi no pesa, pero decodificado ocuparía mucho (A5).
func pngEnorme(t *testing.T, alto int) []byte {
	t.Helper()
	img := image.NewPaletted(image.Rect(0, 0, 576, alto), color.Palette{color.White, color.Black})
	img.SetColorIndex(5, 5, 1)
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

type escenarioModelos struct {
	*entorno
	imp *impresoraImagenFalsa
}

func nuevoEscenarioModelos(t *testing.T) escenarioModelos {
	t.Helper()
	e := nuevoEntorno(t, true)
	imp := &impresoraImagenFalsa{}
	e.svc.FijarImpresoraEtiquetas(imp)
	return escenarioModelos{e, imp}
}

func (s escenarioModelos) subir(nombre, archivo string) dominio.ModeloEtiqueta {
	s.t.Helper()
	m, _, err := s.svc.SubirModelo(conCaja(s.t), nombre, svgPrueba(s.t, archivo))
	if err != nil {
		s.t.Fatalf("SubirModelo(%s): %v", nombre, err)
	}
	return m
}

func (s escenarioModelos) pendiente(productoID int64) int64 {
	s.t.Helper()
	for _, f := range s.cola(productoID) {
		if f.estado == "PENDIENTE" {
			return f.id
		}
	}
	s.t.Fatalf("el producto %d no tiene etiqueta pendiente", productoID)
	return 0
}

// datos devuelve los datos de pantalla de una etiqueta de la cola.
func (s escenarioModelos) datos(etiqueta int64) servicio.DatosEtiquetaModelo {
	s.t.Helper()
	d, err := s.svc.DatosEtiquetas(conCaja(s.t), []int64{etiqueta})
	if err != nil || len(d) != 1 {
		s.t.Fatalf("DatosEtiquetas(%d) = %v, %v; quiero 1", etiqueta, d, err)
	}
	return d[0]
}

func quiereCodModelo(t *testing.T, err error, codigo string) {
	t.Helper()
	var e *dominio.Error
	if !errors.As(err, &e) || e.Codigo != codigo {
		t.Fatalf("error = %v; quiero código %s", err, codigo)
	}
}

func (s escenarioModelos) estados(producto int64) []string {
	var out []string
	for _, f := range s.cola(producto) {
		out = append(out, f.estado)
	}
	return out
}

// RF-15 CP-76: subir un modelo válido, ver sus datos, imprimir con un producto real y comparar con el golden.
func TestModelos_SubirImprimirCP76(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	yerba := s.crear(s.yerba("1001"))
	et := s.pendiente(yerba.ID)

	m := s.subir("Góndola grande", "modelo-valido.svg")
	if m.ID <= 1 || m.Nombre != "Góndola grande" || m.Clasica || m.AltoPx == nil || *m.AltoPx != 200 || m.ParaPesables || m.Predeterminado {
		t.Errorf("modelo = %+v; quiero alto 200, no clásico, no pesables, no predeterminado", m)
	}
	if !m.TieneCodigoBarras || !slices.Contains(m.Marcas, "antes") || !slices.Contains(m.Marcas, "precio") {
		t.Errorf("modelo = %+v; quiero marcas con antes y precio, y código de barras", m)
	}

	d := s.datos(et)
	if d.EtiquetaID != et || d.ProductoID != yerba.ID || d.Pesable || d.PrecioCentavos != 450_000 ||
		d.Textos.Nombre != "Yerba Playadito 1 kg" || d.Textos.Precio != "$4.500" || d.Version == "" {
		t.Errorf("datos = %+v; quiero la yerba a $4.500 con versión", d)
	}

	res, err := s.svc.ImprimirConModelo(conCaja(t), m.ID, []servicio.EtiquetaImagen{{ID: et, Version: d.Version, PNG: pngEtiqueta(t, 200, true)}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Impresas, []int64{et}) || res.FallidaID != 0 {
		t.Errorf("resultado = %+v; quiero impresas [%d]", res, et)
	}
	if s.imp.nImagenes() != 1 || s.imp.clasicas != 0 {
		t.Fatalf("impresora: %d imágenes, %d clásicas; quiero 1 imagen y 0 clásicas", s.imp.nImagenes(), s.imp.clasicas)
	}
	if mapa := s.imp.imagenes[0]; mapa.Ancho != 576 || mapa.Alto != 200 {
		t.Errorf("mapa = %dx%d; quiero 576x200", mapa.Ancho, mapa.Alto)
	}
	if got := s.estados(yerba.ID); !slices.Contains(got, "IMPRESA") || slices.Contains(got, "PENDIENTE") {
		t.Errorf("cola = %v; quiero IMPRESA", got)
	}
	golden(t, s.imp.imagenes[0])
}

// golden compara los bytes ESC/POS del mapa con testdata/escpos/etiqueta-modelo.bin.
// Se regenera con: go test ./internal/catalogo/servicio -run TestModelos_SubirImprimirCP76 -args -actualizar
func golden(t *testing.T, m *raster.Mapa) {
	t.Helper()
	got, err := hwdom.ImpresoImagen(m)
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dirEscposModelo, "etiqueta-modelo.bin")
	if *actualizar {
		if err := os.WriteFile(ruta, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("falta %s; generalo con -args -actualizar", ruta)
	}
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("bytes distintos del golden %s (%d vs %d)", ruta, len(got), len(want))
	}
}

// RF-15 CP-76: los modelos sin precio o con enlace se rechazan con su motivo; la clásica no se elimina.
func TestModelos_RechazosCP76(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	_, _, err := s.svc.SubirModelo(conCaja(t), "Sin precio", svgPrueba(t, "modelo-sin-precio.svg"))
	quiereCodModelo(t, err, "svg_sin_precio")
	_, _, err = s.svc.SubirModelo(conCaja(t), "Con enlace", svgPrueba(t, "modelo-con-href.svg"))
	quiereCodModelo(t, err, "svg_enlace")
	l, err := s.svc.ModelosEtiqueta(conCaja(t))
	if err != nil || len(l) != 5 || !l[0].Clasica {
		t.Fatalf("modelos = %+v, %v; quiero la clásica y los del sistema", l, err)
	}
	_, err = s.svc.BajaModelo(conCaja(t), l[0].ID)
	quiereCodModelo(t, err, "modelo_clasico")
}

// RF-15 D13: validar no guarda y da los mismos errores que subir; el SVG guardado es el re-serializado (A1).
func TestModelos_ValidarNoGuarda(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	a, err := s.svc.ValidarModelo(svgPrueba(t, "modelo-valido.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if a.AltoPx != 200 || a.ParaPesables || !a.TieneCodigoBarras || !slices.Contains(a.Marcas, "nombre") {
		t.Errorf("análisis = %+v", a)
	}
	if l, _ := s.svc.ModelosEtiqueta(conCaja(t)); len(l) != 5 {
		t.Errorf("tras validar hay %d modelos; quiero 5 (no guarda)", len(l))
	}
	_, err = s.svc.ValidarModelo(svgPrueba(t, "modelo-sin-precio.svg"))
	quiereCodModelo(t, err, "svg_sin_precio")

	m := s.subir("Góndola grande", "modelo-valido.svg")
	guardado, err := s.svc.ModeloEtiqueta(conCaja(t), m.ID)
	if err != nil || guardado.SVG == nil {
		t.Fatalf("ModeloEtiqueta = %+v, %v; quiero el SVG", guardado, err)
	}
	if *guardado.SVG != string(a.SVG) {
		t.Errorf("el SVG guardado no es el re-serializado por el validador (A1)")
	}
	if bytes.Contains([]byte(*guardado.SVG), []byte("<!--")) {
		t.Errorf("el SVG guardado conserva el comentario del archivo subido")
	}
	_, err = s.svc.ModeloEtiqueta(conCaja(t), 9999)
	quiereCodModelo(t, err, "no_existe")
}

// RF-15 D13: la clásica informa todas las marcas salvo antes y con código de barras.
func TestModelos_ClasicaInformaMarcas(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	c, err := s.svc.ModeloEtiqueta(conCaja(t), 1)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Clasica || c.SVG != nil || c.AltoPx != nil || !c.ParaPesables || !c.Predeterminado || !c.TieneCodigoBarras {
		t.Errorf("clásica = %+v", c)
	}
	want := []string{"fecha", "nombre", "precio", "precio_100g", "precio_kilo"}
	if got := slices.Sorted(slices.Values(c.Marcas)); !slices.Equal(got, want) {
		t.Errorf("marcas de la clásica = %v; quiero %v", got, want)
	}
}

// RF-15 D6: nombre 1..60, único entre activos (sin mayúsculas), tope de 20 subidos.
func TestModelos_NombreYTope(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	svg := svgPrueba(t, "modelo-valido.svg")
	for _, n := range []string{"", "   ", string(bytes.Repeat([]byte("n"), 61))} {
		_, _, err := s.svc.SubirModelo(conCaja(t), n, svg)
		quiereCodModelo(t, err, "datos_invalidos")
	}
	s.subir("Góndola", "modelo-valido.svg")
	_, _, err := s.svc.SubirModelo(conCaja(t), "GÓNDOLA", svg)
	quiereCodModelo(t, err, "modelo_repetido")
	_, _, err = s.svc.SubirModelo(conCaja(t), "Etiqueta clásica", svg)
	quiereCodModelo(t, err, "modelo_repetido")

	for i := 2; i <= 20; i++ {
		if _, _, err := s.svc.SubirModelo(conCaja(t), fmt.Sprintf("Modelo %02d", i), svg); err != nil {
			t.Fatalf("modelo %d: %v", i, err)
		}
	}
	_, _, err = s.svc.SubirModelo(conCaja(t), "Modelo 21", svg)
	quiereCodModelo(t, err, "modelos_tope")
	l, _ := s.svc.ModelosEtiqueta(conCaja(t))
	if len(l) != 25 || !l[0].Clasica || l[4].Fabrica == "" || l[5].Fabrica != "" {
		t.Fatalf("hay %d modelos (clásica primero: %v); quiero 25, los del sistema antes que los subidos", len(l), len(l) > 0 && l[0].Clasica)
	}
	// Una baja libera un lugar y el nombre.
	if _, err := s.svc.BajaModelo(conCaja(t), l[5].ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.svc.SubirModelo(conCaja(t), "Modelo 21", svg); err != nil {
		t.Errorf("tras la baja, el 21 tiene que entrar: %v", err)
	}
	if _, _, err := s.svc.SubirModelo(conCaja(t), l[5].Nombre, svg); err == nil {
		t.Errorf("el tope vuelve a estar lleno; quiero modelos_tope")
	}
}

// RF-15 D5 D9: baja lógica idempotente; predeterminado único; baja del predeterminado vuelve a la clásica.
func TestModelos_BajaYPredeterminado(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	a := s.subir("A", "modelo-valido.svg")
	b := s.subir("B", "modelo-pesable.svg")

	p, err := s.svc.PredeterminarModelo(conCaja(t), a.ID)
	if err != nil || !p.Predeterminado {
		t.Fatalf("predeterminar A = %+v, %v", p, err)
	}
	if _, err := s.svc.PredeterminarModelo(conCaja(t), a.ID); err != nil {
		t.Errorf("predeterminar dos veces tiene que ser idempotente: %v", err)
	}
	l, _ := s.svc.ModelosEtiqueta(conCaja(t))
	n := 0
	for _, m := range l {
		if m.Predeterminado {
			n++
			if m.ID != a.ID {
				t.Errorf("predeterminado = %d; quiero %d", m.ID, a.ID)
			}
		}
	}
	if n != 1 {
		t.Errorf("predeterminados = %d; quiero 1", n)
	}

	if _, err := s.svc.BajaModelo(conCaja(t), a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.svc.BajaModelo(conCaja(t), a.ID); err != nil {
		t.Errorf("baja dos veces tiene que ser idempotente: %v", err)
	}
	l, _ = s.svc.ModelosEtiqueta(conCaja(t))
	if len(l) != 6 || !l[0].Clasica || !l[0].Predeterminado {
		t.Errorf("modelos = %+v; quiero la clásica predeterminada y B", l)
	}
	_, err = s.svc.PredeterminarModelo(conCaja(t), a.ID)
	quiereCodModelo(t, err, "modelo_de_baja")
	_, err = s.svc.PredeterminarModelo(conCaja(t), 9999)
	quiereCodModelo(t, err, "no_existe")
	_, err = s.svc.BajaModelo(conCaja(t), 9999)
	quiereCodModelo(t, err, "no_existe")
	if _, err := s.svc.PredeterminarModelo(conCaja(t), b.ID); err != nil {
		t.Errorf("predeterminar B: %v", err)
	}
}

// RF-15 D9: un pesable no sale con un modelo sin kilo y 100 g (409); con uno que sí, sale.
func TestModelos_PesableConModeloQueNoSirve(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	jamon := s.crear(s.jamon())
	et := s.pendiente(jamon.ID)
	d := s.datos(et)
	if !d.Pesable || d.PrecioCentavos != 1_200_000 || d.Textos.PrecioKilo != "$12.000" || d.Textos.Precio100g != "$1.200" {
		t.Errorf("datos = %+v; quiero el jamón a $12.000/kg y $1.200 cada 100 g", d)
	}
	sinKilo := s.subir("Sin kilo", "modelo-valido.svg")
	conKilo := s.subir("Con kilo", "modelo-pesable.svg")

	_, err := s.svc.ImprimirConModelo(conCaja(t), sinKilo.ID, []servicio.EtiquetaImagen{{ID: et, Version: d.Version, PNG: pngEtiqueta(t, 200, true)}})
	quiereCodModelo(t, err, "modelo_no_sirve_pesable")
	if s.imp.total() != 0 || !slices.Equal(s.estados(jamon.ID), []string{"PENDIENTE"}) {
		t.Errorf("imprimió %d y cola %v; quiero 0 y PENDIENTE", s.imp.total(), s.estados(jamon.ID))
	}
	res, err := s.svc.ImprimirConModelo(conCaja(t), conKilo.ID, []servicio.EtiquetaImagen{{ID: et, Version: d.Version, PNG: pngEtiqueta(t, 240, true)}})
	if err != nil || !slices.Equal(res.Impresas, []int64{et}) {
		t.Errorf("con kilo = %+v, %v; quiero impresas [%d]", res, err, et)
	}
}

// RF-15 A3: si cambió el precio, la versión vieja se rechaza (409) y nada sale.
func TestModelos_VersionVieja(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	yerba := s.crear(s.yerba("1001"))
	et := s.pendiente(yerba.ID)
	m := s.subir("Góndola", "modelo-valido.svg")
	vieja := s.datos(et).Version

	if _, err := s.svc.CambiarPrecios(conCaja(t), yerba.ID, dominio.PreciosACambiar{PrecioVentaCentavos: centavos(460_000)}, dominio.OrigenManual); err != nil {
		t.Fatal(err)
	}
	_, err := s.svc.ImprimirConModelo(conCaja(t), m.ID, []servicio.EtiquetaImagen{{ID: et, Version: vieja, PNG: pngEtiqueta(t, 200, true)}})
	quiereCodModelo(t, err, "etiqueta_desactualizada")
	if s.imp.total() != 0 {
		t.Errorf("imprimió %d; quiero 0", s.imp.total())
	}
	nueva := s.datos(et)
	if nueva.Version == vieja || nueva.Textos.Precio != "$4.600" {
		t.Errorf("datos nuevos = %+v; quiero otra versión y $4.600", nueva)
	}
	if _, err := s.svc.ImprimirConModelo(conCaja(t), m.ID, []servicio.EtiquetaImagen{{ID: et, Version: nueva.Version, PNG: pngEtiqueta(t, 200, true)}}); err != nil {
		t.Errorf("con la versión nueva tiene que salir: %v", err)
	}
}

// RF-15 A2 A5: el PNG tiene que medir 576 x alto_px, no estar en blanco, pesar ≤ 1 MiB; DecodeConfig antes de decodificar.
func TestModelos_ImagenInvalida(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	yerba := s.crear(s.yerba("1001"))
	et := s.pendiente(yerba.ID)
	m := s.subir("Góndola", "modelo-valido.svg") // alto 200
	v := s.datos(et).Version

	ancho := image.NewGray(image.Rect(0, 0, 500, 200))
	var otroAncho bytes.Buffer
	_ = png.Encode(&otroAncho, ancho)

	casos := []struct {
		nombre string
		png    []byte
		codigo string
	}{
		{"otro alto", pngEtiqueta(t, 150, true), "imagen_invalida"},
		{"otro ancho", otroAncho.Bytes(), "imagen_invalida"},
		{"en blanco (A2)", pngEtiqueta(t, 200, false), "imagen_invalida"},
		{"no es PNG", []byte("GIF89a no soy un png"), "imagen_invalida"},
		{"vacía", nil, "imagen_invalida"},
		{"alto declarado enorme (A5)", pngEnorme(t, 30_000), "imagen_invalida"},
		{"pesa más de 1 MiB", append(pngEtiqueta(t, 200, true), make([]byte, 1<<20)...), "imagen_muy_grande"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := s.svc.ImprimirConModelo(conCaja(t), m.ID, []servicio.EtiquetaImagen{{ID: et, Version: v, PNG: c.png}})
			quiereCodModelo(t, err, c.codigo)
			if s.imp.total() != 0 || !slices.Equal(s.estados(yerba.ID), []string{"PENDIENTE"}) {
				t.Errorf("imprimió %d y cola %v; quiero 0 y PENDIENTE", s.imp.total(), s.estados(yerba.ID))
			}
		})
	}
}

// RF-15: modelo inexistente, de baja o clásico (la clásica se imprime sin imagen).
func TestModelos_ImprimirModeloNoUsable(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	yerba := s.crear(s.yerba("1001"))
	et := s.pendiente(yerba.ID)
	v := s.datos(et).Version
	im := []servicio.EtiquetaImagen{{ID: et, Version: v, PNG: pngEtiqueta(t, 200, true)}}
	_, err := s.svc.ImprimirConModelo(conCaja(t), 9999, im)
	quiereCodModelo(t, err, "no_existe")
	_, err = s.svc.ImprimirConModelo(conCaja(t), 1, im)
	quiereCodModelo(t, err, "modelo_clasico")
	m := s.subir("Góndola", "modelo-valido.svg")
	if _, err := s.svc.BajaModelo(conCaja(t), m.ID); err != nil {
		t.Fatal(err)
	}
	_, err = s.svc.ImprimirConModelo(conCaja(t), m.ID, im)
	quiereCodModelo(t, err, "modelo_de_baja")
	_, err = s.svc.ImprimirConModelo(conCaja(t), m.ID, nil)
	quiereCodModelo(t, err, "datos_invalidos")
	if s.imp.total() != 0 {
		t.Errorf("imprimió %d; quiero 0", s.imp.total())
	}
}

// RF-15 hueco 13: un doble clic no reimprime; las descartadas se saltean.
func TestModelos_DobleClicNoReimprime(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	yerba := s.crear(s.yerba("1001"))
	et := s.pendiente(yerba.ID)
	m := s.subir("Góndola", "modelo-valido.svg")
	im := []servicio.EtiquetaImagen{{ID: et, Version: s.datos(et).Version, PNG: pngEtiqueta(t, 200, true)}}
	for i := range 2 {
		res, err := s.svc.ImprimirConModelo(conCaja(t), m.ID, im)
		if err != nil {
			t.Fatalf("intento %d: %v", i+1, err)
		}
		if (i == 0) != (len(res.Impresas) == 1) {
			t.Errorf("intento %d: impresas = %v", i+1, res.Impresas)
		}
	}
	if s.imp.nImagenes() != 1 {
		t.Errorf("imágenes = %d; quiero 1", s.imp.nImagenes())
	}
}

// RF-15 hueco 13: si la impresora falla, se corta la tanda y todo queda PENDIENTE.
func TestModelos_FallaCortaLaTanda(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	yerba := s.crear(s.yerba("1001"))
	otro := s.yerba("1002")
	otro.Nombre = "Azúcar Ledesma 1 kg"
	az := s.crear(otro)
	e1, e2 := s.pendiente(yerba.ID), s.pendiente(az.ID)
	m := s.subir("Góndola", "modelo-valido.svg")
	s.imp.fallarImg = true
	res, err := s.svc.ImprimirConModelo(conCaja(t), m.ID, []servicio.EtiquetaImagen{
		{ID: e1, Version: s.datos(e1).Version, PNG: pngEtiqueta(t, 200, true)},
		{ID: e2, Version: s.datos(e2).Version, PNG: pngEtiqueta(t, 200, true)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Impresas) != 0 || res.FallidaID != e1 || res.Mensaje == "" {
		t.Errorf("resultado = %+v; quiero fallida %d con mensaje", res, e1)
	}
	if !slices.Equal(s.estados(yerba.ID), []string{"PENDIENTE"}) || !slices.Equal(s.estados(az.ID), []string{"PENDIENTE"}) {
		t.Errorf("colas = %v %v; quiero PENDIENTE las dos", s.estados(yerba.ID), s.estados(az.ID))
	}
}

// RF-15 A3: pedidos concurrentes (con modelo y clásica) sobre la misma etiqueta imprimen una sola vez.
// Corre con -race (make test).
func TestModelos_ConcurrenciaMuEtiq_A3(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	yerba := s.crear(s.yerba("1001"))
	et := s.pendiente(yerba.ID)
	m := s.subir("Góndola", "modelo-valido.svg")
	im := []servicio.EtiquetaImagen{{ID: et, Version: s.datos(et).Version, PNG: pngEtiqueta(t, 200, true)}}

	const n = 8
	salida := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-salida
			if i%2 == 0 {
				_, _ = s.svc.ImprimirConModelo(conCaja(t), m.ID, im)
			} else {
				_, _ = s.svc.ImprimirEtiquetas(conCaja(t), []int64{et})
			}
		})
	}
	close(salida)
	wg.Wait()
	if s.imp.total() != 1 {
		t.Errorf("salieron %d etiquetas (%d clásicas, %d imagen); quiero exactamente 1", s.imp.total(), s.imp.clasicas, s.imp.nImagenes())
	}
	if got := s.estados(yerba.ID); !slices.Equal(got, []string{"IMPRESA"}) {
		t.Errorf("cola = %v; quiero [IMPRESA]", got)
	}
}

// RF-15 A3: si la etiqueta se descarta mientras espera el candado, no sale.
func TestModelos_DescartadaDuranteLaEspera_A3(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	yerba := s.crear(s.yerba("1001"))
	et := s.pendiente(yerba.ID)
	m := s.subir("Góndola", "modelo-valido.svg")
	im := []servicio.EtiquetaImagen{{ID: et, Version: s.datos(et).Version, PNG: pngEtiqueta(t, 200, true)}}
	if err := s.svc.DescartarEtiqueta(conCaja(t), et); err != nil {
		t.Fatal(err)
	}
	res, err := s.svc.ImprimirConModelo(conCaja(t), m.ID, im)
	if err != nil || len(res.Impresas) != 0 || s.imp.total() != 0 {
		t.Errorf("resultado = %+v, %v, impresas %d; quiero que no salga nada", res, err, s.imp.total())
	}
}

// RF-15: DatosEtiquetas pide 1..20 ids, saltea las no pendientes y falla con precio libre.
func TestModelos_DatosEtiquetas(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	yerba := s.crear(s.yerba("1001"))
	et := s.pendiente(yerba.ID)
	_, err := s.svc.DatosEtiquetas(conCaja(t), nil)
	quiereCodModelo(t, err, "datos_invalidos")
	_, err = s.svc.DatosEtiquetas(conCaja(t), make([]int64, 21))
	quiereCodModelo(t, err, "datos_invalidos")
	_, err = s.svc.DatosEtiquetaProducto(conCaja(t), 9999)
	quiereCodModelo(t, err, "no_existe")

	if err := s.svc.DescartarEtiqueta(conCaja(t), et); err != nil {
		t.Fatal(err)
	}
	d, err := s.svc.DatosEtiquetas(conCaja(t), []int64{et})
	if err != nil || len(d) != 0 {
		t.Errorf("datos de una descartada = %v, %v; quiero ninguno", d, err)
	}
	dp, err := s.svc.DatosEtiquetaProducto(conCaja(t), yerba.ID)
	if err != nil || dp.ProductoID != yerba.ID || dp.EtiquetaID != 0 || dp.Textos.Precio != "$4.500" || dp.Version == "" {
		t.Errorf("datos del producto = %+v, %v", dp, err)
	}
	var generico int64
	if err := s.base.Lector().QueryRowContext(t.Context(), "SELECT id FROM producto WHERE codigo_generico = '01'").Scan(&generico); err != nil {
		t.Fatal(err)
	}
	_, err = s.svc.DatosEtiquetaProducto(conCaja(t), generico)
	quiereCodModelo(t, err, "etiqueta_sin_precio")
}

// RF-15 CP-76 D13: la prueba de un modelo guardado imprime, no toca la cola y no repite en 10 s.
func TestModelos_PruebaModeloGuardado(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	yerba := s.crear(s.yerba("1001"))
	m := s.subir("Góndola", "modelo-valido.svg")
	dp, err := s.svc.DatosEtiquetaProducto(conCaja(t), yerba.ID)
	if err != nil {
		t.Fatal(err)
	}
	png := pngEtiqueta(t, 200, true)

	r, err := s.svc.ImprimirPruebaModelo(conCaja(t), m.ID, yerba.ID, dp.Version, png)
	if err != nil || !r.Impresa || r.Repetida {
		t.Fatalf("prueba = %+v, %v; quiero impresa y no repetida", r, err)
	}
	if got := s.estados(yerba.ID); !slices.Equal(got, []string{"PENDIENTE"}) {
		t.Errorf("la prueba tocó la cola: %v", got)
	}
	r, err = s.svc.ImprimirPruebaModelo(conCaja(t), m.ID, yerba.ID, dp.Version, png)
	if err != nil || !r.Impresa || !r.Repetida || s.imp.nImagenes() != 1 {
		t.Errorf("segunda prueba = %+v, %v, imágenes %d; quiero repetida sin reimprimir", r, err, s.imp.nImagenes())
	}
	s.reloj.Avanzar(11 * time.Second)
	if r, err = s.svc.ImprimirPruebaModelo(conCaja(t), m.ID, yerba.ID, dp.Version, png); err != nil || r.Repetida || s.imp.nImagenes() != 2 {
		t.Errorf("a los 11 s = %+v, %v, imágenes %d; quiero otra impresión", r, err, s.imp.nImagenes())
	}

	// Errores.
	_, err = s.svc.ImprimirPruebaModelo(conCaja(t), 9999, yerba.ID, dp.Version, png)
	quiereCodModelo(t, err, "no_existe")
	_, err = s.svc.ImprimirPruebaModelo(conCaja(t), 1, yerba.ID, dp.Version, png)
	quiereCodModelo(t, err, "modelo_clasico")
	_, err = s.svc.ImprimirPruebaModelo(conCaja(t), m.ID, yerba.ID, "0000000000000000", png)
	quiereCodModelo(t, err, "etiqueta_desactualizada")
	_, err = s.svc.ImprimirPruebaModelo(conCaja(t), m.ID, yerba.ID, dp.Version, pngEtiqueta(t, 100, true))
	quiereCodModelo(t, err, "imagen_invalida")
	_, err = s.svc.ImprimirPruebaModelo(conCaja(t), m.ID, yerba.ID, dp.Version, pngEtiqueta(t, 200, false))
	quiereCodModelo(t, err, "imagen_invalida")

	// Impresora caída: 200 con impresa=false y el mensaje; sin error.
	s.imp.fallarImg = true
	s.reloj.Avanzar(11 * time.Second)
	r, err = s.svc.ImprimirPruebaModelo(conCaja(t), m.ID, yerba.ID, dp.Version, png)
	if err != nil || r.Impresa || r.Mensaje != "La impresora no responde. La prueba no se imprimió." {
		t.Errorf("con la impresora caída = %+v, %v", r, err)
	}
	// La baja del modelo corta la prueba.
	s.imp.fallarImg = false
	if _, err := s.svc.BajaModelo(conCaja(t), m.ID); err != nil {
		t.Fatal(err)
	}
	_, err = s.svc.ImprimirPruebaModelo(conCaja(t), m.ID, yerba.ID, dp.Version, png)
	quiereCodModelo(t, err, "modelo_de_baja")
}

// RF-15 CP-76 D9: la prueba de un pesable con un modelo sin kilo y 100 g es 409.
func TestModelos_PruebaPesableNoSirve(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	jamon := s.crear(s.jamon())
	m := s.subir("Sin kilo", "modelo-valido.svg")
	dp, err := s.svc.DatosEtiquetaProducto(conCaja(t), jamon.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.svc.ImprimirPruebaModelo(conCaja(t), m.ID, jamon.ID, dp.Version, pngEtiqueta(t, 200, true))
	quiereCodModelo(t, err, "modelo_no_sirve_pesable")
	_, err = s.svc.ImprimirPruebaSVG(conCaja(t), svgPrueba(t, "modelo-valido.svg"), jamon.ID, dp.Version, pngEtiqueta(t, 200, true))
	quiereCodModelo(t, err, "modelo_no_sirve_pesable")
}

// RF-15 CP-76 D13: la prueba con un SVG sin guardar se valida igual que al subir; misma huella en 10 s no reimprime.
func TestModelos_PruebaSVGSinGuardar(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	yerba := s.crear(s.yerba("1001"))
	dp, err := s.svc.DatosEtiquetaProducto(conCaja(t), yerba.ID)
	if err != nil {
		t.Fatal(err)
	}
	svg := svgPrueba(t, "modelo-valido.svg")
	png := pngEtiqueta(t, 200, true)

	r, err := s.svc.ImprimirPruebaSVG(conCaja(t), svg, yerba.ID, dp.Version, png)
	if err != nil || !r.Impresa || r.Repetida || s.imp.nImagenes() != 1 {
		t.Fatalf("prueba = %+v, %v, imágenes %d; quiero impresa", r, err, s.imp.nImagenes())
	}
	if l, _ := s.svc.ModelosEtiqueta(conCaja(t)); len(l) != 5 {
		t.Errorf("la prueba guardó un modelo: %d", len(l))
	}
	// Mismo SVG con otro espaciado: re-serializado igual, misma huella.
	otro := bytes.ReplaceAll(svg, []byte("\n  "), []byte("\n\n\t"))
	r, err = s.svc.ImprimirPruebaSVG(conCaja(t), otro, yerba.ID, dp.Version, png)
	if err != nil || !r.Repetida || s.imp.nImagenes() != 1 {
		t.Errorf("misma huella = %+v, %v, imágenes %d; quiero repetida", r, err, s.imp.nImagenes())
	}
	// Otro producto/versión: otra huella.
	s.reloj.Avanzar(11 * time.Second)
	if r, err = s.svc.ImprimirPruebaSVG(conCaja(t), svg, yerba.ID, dp.Version, png); err != nil || r.Repetida || s.imp.nImagenes() != 2 {
		t.Errorf("pasados 10 s = %+v, %v; quiero otra impresión", r, err)
	}

	_, err = s.svc.ImprimirPruebaSVG(conCaja(t), svgPrueba(t, "modelo-sin-precio.svg"), yerba.ID, dp.Version, png)
	quiereCodModelo(t, err, "svg_sin_precio")
	_, err = s.svc.ImprimirPruebaSVG(conCaja(t), svgPrueba(t, "modelo-con-href.svg"), yerba.ID, dp.Version, png)
	quiereCodModelo(t, err, "svg_enlace")
	s.imp.fallarImg = true
	s.reloj.Avanzar(11 * time.Second)
	r, err = s.svc.ImprimirPruebaSVG(conCaja(t), svg, yerba.ID, dp.Version, png)
	if err != nil || r.Impresa || r.Mensaje != "La impresora no responde. La prueba no se imprimió." {
		t.Errorf("impresora caída = %+v, %v", r, err)
	}
}

// dosEtiquetas deja dos productos con etiqueta pendiente y devuelve sus datos de pantalla.
func (s escenarioModelos) dosEtiquetas() (p1, p2 dominio.Producto, e1, e2 int64, im []servicio.EtiquetaImagen) {
	s.t.Helper()
	p1 = s.crear(s.yerba("1001"))
	otro := s.yerba("1002")
	otro.Nombre = "Azúcar Ledesma 1 kg"
	p2 = s.crear(otro)
	e1, e2 = s.pendiente(p1.ID), s.pendiente(p2.ID)
	im = []servicio.EtiquetaImagen{
		{ID: e1, Version: s.datos(e1).Version, PNG: pngEtiqueta(s.t, 200, true)},
		{ID: e2, Version: s.datos(e2).Version, PNG: pngEtiqueta(s.t, 200, true)},
	}
	return
}

// RF-15 A3: el precio cambia después de validar y antes del envío de la segunda etiqueta
// (en la ventana de la primera impresión): la segunda no sale y queda PENDIENTE.
func TestModelos_PrecioCambiaEntreValidacionYEnvio_A3(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	m := s.subir("Góndola", "modelo-valido.svg")
	_, p2, e1, e2, im := s.dosEtiquetas()
	s.imp.antesImagen = func() {
		s.imp.antesImagen = nil
		if _, err := s.svc.CambiarPrecios(conCaja(t), p2.ID, dominio.PreciosACambiar{PrecioVentaCentavos: centavos(460_000)}, dominio.OrigenManual); err != nil {
			t.Error(err)
		}
	}
	res, err := s.svc.ImprimirConModelo(conCaja(t), m.ID, im)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Impresas, []int64{e1}) || res.FallidaID != e2 || res.Mensaje == "" {
		t.Errorf("resultado = %+v; quiero impresas [%d] y fallida %d", res, e1, e2)
	}
	if s.imp.nImagenes() != 1 {
		t.Errorf("salieron %d; quiero 1", s.imp.nImagenes())
	}
	if !slices.Contains(s.estados(p2.ID), "PENDIENTE") || slices.Contains(s.estados(p2.ID), "IMPRESA") {
		t.Errorf("cola de la segunda = %v; quiero PENDIENTE y ninguna IMPRESA", s.estados(p2.ID))
	}
}

// RF-15 A3: la segunda etiqueta se descarta después de validar y antes de su envío: no sale ningún byte.
func TestModelos_DescartadaEntreValidacionYEnvio_A3(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	m := s.subir("Góndola", "modelo-valido.svg")
	_, p2, e1, e2, im := s.dosEtiquetas()
	s.imp.antesImagen = func() {
		s.imp.antesImagen = nil
		if err := s.svc.DescartarEtiqueta(conCaja(t), e2); err != nil {
			t.Error(err)
		}
	}
	res, err := s.svc.ImprimirConModelo(conCaja(t), m.ID, im)
	if err != nil || !slices.Equal(res.Impresas, []int64{e1}) || res.FallidaID != 0 {
		t.Errorf("resultado = %+v, %v; quiero solo [%d]", res, err, e1)
	}
	if s.imp.nImagenes() != 1 {
		t.Errorf("salieron %d; quiero 1 (la descartada no sale)", s.imp.nImagenes())
	}
	if got := s.estados(p2.ID); !slices.Equal(got, []string{"DESCARTADA"}) {
		t.Errorf("cola de la segunda = %v; quiero [DESCARTADA]", got)
	}
}

// RF-15 A3: una etiqueta no pendiente se saltea en la validación previa aunque su versión o su
// imagen no sirvan; la pendiente de la misma tanda sale.
func TestModelos_NoPendienteNoSeValida_A3(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	m := s.subir("Góndola", "modelo-valido.svg")
	_, _, e1, e2, im := s.dosEtiquetas()
	if err := s.svc.DescartarEtiqueta(conCaja(t), e1); err != nil {
		t.Fatal(err)
	}
	im[0].Version, im[0].PNG = "version-vieja", []byte("no es un png")
	res, err := s.svc.ImprimirConModelo(conCaja(t), m.ID, im)
	if err != nil || !slices.Equal(res.Impresas, []int64{e2}) {
		t.Errorf("resultado = %+v, %v; quiero impresas [%d]", res, err, e2)
	}
	if s.imp.nImagenes() != 1 {
		t.Errorf("salieron %d; quiero 1", s.imp.nImagenes())
	}
}

// RF-15: tope de 1 a 20 etiquetas en ImprimirConModelo y en DatosEtiquetas (0 y 21 rechazan, 20 entra).
func TestModelos_TopeDeEtiquetas(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	m := s.subir("Góndola", "modelo-valido.svg")
	// Ids inexistentes: se saltean, pero el pedido de 20 pasa el tope.
	pedido := func(n int) []servicio.EtiquetaImagen {
		out := make([]servicio.EtiquetaImagen, n)
		for i := range out {
			out[i] = servicio.EtiquetaImagen{ID: int64(90000 + i)}
		}
		return out
	}
	_, err := s.svc.ImprimirConModelo(conCaja(t), m.ID, nil)
	quiereCodModelo(t, err, "datos_invalidos")
	_, err = s.svc.ImprimirConModelo(conCaja(t), m.ID, pedido(21))
	quiereCodModelo(t, err, "datos_invalidos")
	if res, err := s.svc.ImprimirConModelo(conCaja(t), m.ID, pedido(20)); err != nil || len(res.Impresas) != 0 {
		t.Errorf("20 etiquetas = %+v, %v; quiero que entre sin imprimir", res, err)
	}
	if d, err := s.svc.DatosEtiquetas(conCaja(t), make([]int64, 20)); err != nil || len(d) != 0 {
		t.Errorf("DatosEtiquetas con 20 = %v, %v; quiero que entre", d, err)
	}
	_, err = s.svc.DatosEtiquetas(conCaja(t), nil)
	quiereCodModelo(t, err, "datos_invalidos")
	_, err = s.svc.DatosEtiquetas(conCaja(t), make([]int64, 21))
	quiereCodModelo(t, err, "datos_invalidos")
}

// RF-15 (propuesta 0068, ADR 0082): un modelo del sistema se elimina y se vuelve a poner; si era el de siempre, vuelve la
// clásica. La baja de uno subido es final y no aparece entre los eliminados.
func TestModelos_SistemaEliminarYVolverAPoner(t *testing.T) {
	s := nuevoEscenarioModelos(t)
	l, err := s.svc.ModelosEtiqueta(conCaja(t))
	if err != nil {
		t.Fatal(err)
	}
	oferta := l[slices.IndexFunc(l, func(m dominio.ModeloEtiqueta) bool { return m.Fabrica == "oferta" })]
	if _, err := s.svc.PredeterminarModelo(conCaja(t), oferta.ID); err != nil {
		t.Fatal(err)
	}
	for range 2 { // idempotente
		if m, err := s.svc.BajaModelo(conCaja(t), oferta.ID); err != nil || m.Activo {
			t.Fatalf("baja = %+v, %v", m, err)
		}
	}
	mio := s.subir("Mío", "modelo-valido.svg")
	if _, err := s.svc.BajaModelo(conCaja(t), mio.ID); err != nil {
		t.Fatal(err)
	}
	el, err := s.svc.ModelosEtiquetaEliminados(conCaja(t))
	if err != nil || len(el) != 1 || el[0].ID != oferta.ID {
		t.Fatalf("eliminados = %+v, %v; quiero solo Oferta", el, err)
	}
	if l, _ = s.svc.ModelosEtiqueta(conCaja(t)); len(l) != 4 || !l[0].Predeterminado {
		t.Errorf("modelos = %+v; quiero 4, con la clásica de siempre", l)
	}
	_, err = s.svc.RestaurarModelo(conCaja(t), mio.ID)
	quiereCodModelo(t, err, "modelo_de_baja")

	// Con otro que se llama igual no se puede volver a poner.
	otro := s.subir("oferta", "modelo-valido.svg")
	_, err = s.svc.RestaurarModelo(conCaja(t), oferta.ID)
	quiereCodModelo(t, err, "modelo_repetido")
	if _, err := s.svc.BajaModelo(conCaja(t), otro.ID); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if m, err := s.svc.RestaurarModelo(conCaja(t), oferta.ID); err != nil || !m.Activo || m.Predeterminado {
			t.Fatalf("volver a poner = %+v, %v", m, err)
		}
	}
	_, err = s.svc.RestaurarModelo(conCaja(t), 9999)
	quiereCodModelo(t, err, "no_existe")
}
