// RF-15 CP-76 @PC-6 (T-PC6-21, tanda 2, 02-plan.md «Contrato de la API»): rutas
// de modelos de etiqueta del Dueño. Esta suite prueba el contrato con el mux del
// catálogo; los roles (Cajero 403 antes de leer el cuerpo) están en
// shared/permisos/modelos_etiqueta_test.go.
//
//	GET  /api/etiquetas/modelos                         → {modelos:[M]}
//	GET  /api/etiquetas/modelos/{id}                    → M + svg
//	POST /api/etiquetas/modelos/validar {svg}           → {alto_px,para_pesables,marcas,tiene_codigo_barras,avisos}
//	POST /api/etiquetas/modelos {nombre,svg}            → 201 {modelo, avisos}
//	POST /api/etiquetas/modelos/{id}/predeterminado     → M
//	POST /api/etiquetas/modelos/{id}/baja               → M
//	GET  /api/etiquetas/datos?ids=1,2                   → {etiquetas:[…]}
//	GET  /api/productos/{id}/etiqueta                   → lo mismo sin etiqueta_id
//	POST /api/etiquetas/imprimir-modelo {modelo_id, etiquetas:[{id,version,png}]} → {impresas,fallida_id,mensaje}
//	POST /api/etiquetas/modelos/{id}/prueba {producto_id,version,png} → {impresa,repetida}
//	POST /api/etiquetas/modelos/prueba {svg,producto_id,version,png}
package http_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/raster"
)

const rutaModelos = "/api/etiquetas/modelos"

type impresoraModelosFalsa struct {
	mu       sync.Mutex
	imagenes int
	caida    bool
}

func (f *impresoraModelosFalsa) ImprimirEtiqueta(context.Context, dominio.DatosEtiqueta) error {
	return nil
}

func (f *impresoraModelosFalsa) ImprimirImagen(context.Context, *raster.Mapa) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.caida {
		return fmt.Errorf("impresora sin papel")
	}
	f.imagenes++
	return nil
}

func apiModelos(t *testing.T) (*api, *impresoraModelosFalsa) {
	t.Helper()
	a := nuevaAPI(t, true)
	imp := &impresoraModelosFalsa{}
	a.svc.FijarImpresoraEtiquetas(imp)
	return a, imp
}

func svgTestdata(t *testing.T, nombre string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// pngB64 hace un PNG de 576 x alto (con una franja negra) en base64.
func pngB64(t *testing.T, alto int) string {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, 576, alto))
	for i := range img.Pix {
		img.Pix[i] = 0xFF
	}
	for y := 10; y < min(60, alto); y++ {
		for x := 10; x < 300; x++ {
			img.SetGray(x, y, color.Gray{0})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(b.Bytes())
}

func mensajeModelo(t *testing.T, r respuesta) string {
	t.Helper()
	var c struct {
		Error struct{ Mensaje string } `json:"error"`
	}
	if err := json.Unmarshal(r.cuerpo, &c); err != nil {
		t.Fatalf("error no es JSON: %q", r.cuerpo)
	}
	return c.Error.Mensaje
}

func marcasModelo(t *testing.T, m map[string]any) []string {
	t.Helper()
	l, ok := m["marcas"].([]any)
	if !ok {
		t.Fatalf("marcas = %#v; quiero un arreglo", m["marcas"])
	}
	var out []string
	for _, x := range l {
		out = append(out, fmt.Sprint(x))
	}
	return out
}

// RF-15 CP-76: validar → subir → ver → listar → datos → imprimir con modelo → prueba → predeterminar → baja.
func TestHTTP_Modelos_FlujoCP76(t *testing.T) {
	a, imp := apiModelos(t)
	yerba := id(t, a.pedir("POST", "/api/productos", a.yerba("1001")).quiere(t, 201).objeto(t))
	svg := svgTestdata(t, "modelo-valido.svg")

	v := a.pedir("POST", rutaModelos+"/validar", map[string]any{"svg": svg}).quiere(t, 200).objeto(t)
	if num(t, v, "alto_px") != 200 || v["para_pesables"] != false || v["tiene_codigo_barras"] != true || v["avisos"] == nil {
		t.Errorf("validar = %v; quiero alto 200, no pesables, con código de barras y avisos []", v)
	}
	if got := a.pedir("GET", rutaModelos, nil).quiere(t, 200).objeto(t)["modelos"].([]any); len(got) != 5 {
		t.Errorf("tras validar hay %d modelos; quiero la clásica y los cuatro del sistema", len(got))
	}

	r := a.pedir("POST", rutaModelos, map[string]any{"nombre": "Góndola grande", "svg": svg}).quiere(t, 201).objeto(t)
	m, _ := r["modelo"].(map[string]any)
	if m == nil || r["avisos"] == nil || m["nombre"] != "Góndola grande" || m["clasica"] != false || num(t, m, "alto_px") != 200 ||
		m["para_pesables"] != false || m["predeterminado"] != false || m["tiene_codigo_barras"] != true {
		t.Fatalf("subir = %v; quiero {modelo:{…}, avisos:[]}", r)
	}
	if _, hay := m["svg"]; hay {
		t.Errorf("subir devolvió el svg en M; el contrato solo lo da GET {id}")
	}
	mid := id(t, m)

	l := a.pedir("GET", rutaModelos, nil).quiere(t, 200).objeto(t)["modelos"].([]any)
	if len(l) != 6 {
		t.Fatalf("modelos = %v; quiero 6", l)
	}
	cl := l[0].(map[string]any)
	if cl["clasica"] != true || cl["alto_px"] != nil || cl["predeterminado"] != true || cl["para_pesables"] != true || cl["tiene_codigo_barras"] != true {
		t.Errorf("la clásica = %v; quiero la primera, predeterminada, sin alto, con código de barras", cl)
	}
	if ms := marcasModelo(t, cl); strings.Contains(strings.Join(ms, ","), "antes") || len(ms) != 5 {
		t.Errorf("marcas de la clásica = %v; quiero todas menos antes", ms)
	}

	ver := a.pedir("GET", fmt.Sprintf("%s/%d", rutaModelos, mid), nil).quiere(t, 200).objeto(t)
	if s, _ := ver["svg"].(string); !strings.Contains(s, "{{precio}}") || strings.Contains(s, "Góndola grande del Dueño") {
		t.Errorf("GET {id}: svg = %q; quiero el SVG con las marcas", ver["svg"])
	}
	if c := a.pedir("GET", rutaModelos+"/1", nil).quiere(t, 200).objeto(t); c["svg"] != nil {
		t.Errorf("la clásica trae svg = %v; quiero null", c["svg"])
	}
	a.pedir("GET", rutaModelos+"/9999", nil).quiereError(t, http.StatusNotFound, "no_existe")

	et := id(t, a.pedir("GET", "/api/etiquetas?estado=PENDIENTE", nil).quiere(t, 200).lista(t)[0])
	ds := a.pedir("GET", fmt.Sprintf("/api/etiquetas/datos?ids=%d", et), nil).quiere(t, 200).objeto(t)["etiquetas"].([]any)
	if len(ds) != 1 {
		t.Fatalf("datos = %v; quiero 1", ds)
	}
	d := ds[0].(map[string]any)
	tx, _ := d["textos"].(map[string]any)
	if num(t, d, "etiqueta_id") != et || num(t, d, "producto_id") != yerba || d["pesable"] != false || num(t, d, "precio_centavos") != 450_000 ||
		d["version"] == "" || tx["precio"] != "$4.500" || tx["nombre"] != "Yerba Playadito 1 kg" {
		t.Errorf("datos = %v; quiero la yerba a $4.500", d)
	}
	version := d["version"].(string)
	dp := a.pedir("GET", fmt.Sprintf("/api/productos/%d/etiqueta", yerba), nil).quiere(t, 200).objeto(t)
	if _, hay := dp["etiqueta_id"]; hay || dp["version"] != version {
		t.Errorf("datos del producto = %v; quiero lo mismo sin etiqueta_id", dp)
	}

	// Prueba con el modelo guardado, con uno sin guardar, y repetida.
	cuerpo := map[string]any{"producto_id": yerba, "version": version, "png": pngB64(t, 200)}
	p := a.pedir("POST", fmt.Sprintf("%s/%d/prueba", rutaModelos, mid), cuerpo).quiere(t, 200).objeto(t)
	if p["impresa"] != true || p["repetida"] != false {
		t.Errorf("prueba = %v; quiero impresa y no repetida", p)
	}
	p = a.pedir("POST", fmt.Sprintf("%s/%d/prueba", rutaModelos, mid), cuerpo).quiere(t, 200).objeto(t)
	if p["repetida"] != true || imp.imagenes != 1 {
		t.Errorf("segunda prueba = %v, imágenes %d; quiero repetida sin reimprimir", p, imp.imagenes)
	}
	sin := map[string]any{"svg": svg, "producto_id": yerba, "version": version, "png": pngB64(t, 200)}
	if p = a.pedir("POST", rutaModelos+"/prueba", sin).quiere(t, 200).objeto(t); p["impresa"] != true {
		t.Errorf("prueba sin guardar = %v", p)
	}
	imp.caida = true
	a.reloj.Avanzar(11e9)
	p = a.pedir("POST", fmt.Sprintf("%s/%d/prueba", rutaModelos, mid), cuerpo).quiere(t, 200).objeto(t)
	if p["impresa"] != false || p["mensaje"] != "La impresora no responde. La prueba no se imprimió." {
		t.Errorf("con la impresora caída = %v", p)
	}
	imp.caida = false

	// Imprimir con modelo vacía la cola.
	im := a.pedir("POST", "/api/etiquetas/imprimir-modelo", map[string]any{
		"modelo_id": mid, "etiquetas": []map[string]any{{"id": et, "version": version, "png": pngB64(t, 200)}},
	}).quiere(t, 200).objeto(t)
	impresas, _ := im["impresas"].([]any)
	if len(impresas) != 1 || im["fallida_id"] != nil {
		t.Errorf("imprimir-modelo = %v; quiero impresas [%d] y fallida_id null", im, et)
	}
	if l := a.pedir("GET", "/api/etiquetas?estado=PENDIENTE", nil).quiere(t, 200).lista(t); len(l) != 0 {
		t.Errorf("pendientes = %v; quiero ninguna", l)
	}

	// Predeterminar y dar de baja.
	pr := a.pedir("POST", fmt.Sprintf("%s/%d/predeterminado", rutaModelos, mid), nil).quiere(t, 200).objeto(t)
	if pr["predeterminado"] != true {
		t.Errorf("predeterminar = %v", pr)
	}
	a.pedir("POST", fmt.Sprintf("%s/%d/baja", rutaModelos, mid), nil).quiere(t, 200)
	a.pedir("POST", fmt.Sprintf("%s/%d/baja", rutaModelos, mid), nil).quiere(t, 200) // idempotente
	a.pedir("POST", fmt.Sprintf("%s/%d/predeterminado", rutaModelos, mid), nil).quiereError(t, http.StatusConflict, "modelo_de_baja")
	l2 := a.pedir("GET", rutaModelos, nil).quiere(t, 200).objeto(t)["modelos"].([]any)
	if len(l2) != 5 || l2[0].(map[string]any)["predeterminado"] != true {
		t.Errorf("tras la baja = %v; quiero la clásica, predeterminada, y las del sistema", l2)
	}
}

// RF-15 CP-76: un texto por código de error del SVG, con el status del contrato.
func TestHTTP_Modelos_ErroresDelSVG(t *testing.T) {
	a, _ := apiModelos(t)
	casos := []struct {
		nombre, svg, codigo, mensaje string
		status                       int
	}{
		{"sin precio", svgTestdata(t, "modelo-sin-precio.svg"), "svg_sin_precio", "A este modelo le falta el precio. Tiene que decir {{precio}} donde va el precio.", 400},
		{"con enlace", svgTestdata(t, "modelo-con-href.svg"), "svg_enlace", "El modelo trae un enlace o una imagen de afuera. Tiene que estar todo dentro del archivo: sacá el enlace y volvé a subirlo.", 400},
		{"no es un svg", "hola", "svg_invalido", "Este archivo no es un modelo. Tiene que ser un archivo SVG.", 400},
		{"ancho 500", `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 500 200"><text x="1" y="40" font-size="20" fill="black">{{nombre}}</text><text x="1" y="90" font-size="40" fill="black">{{precio}}</text></svg>`,
			"svg_ancho", "El modelo mide 500 de ancho. Tiene que medir 576, que es el ancho del papel.", 400},
		{"script", `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 200"><script>x()</script><text x="1" y="40" font-size="20" fill="black">{{nombre}}</text><text x="1" y="90" font-size="40" fill="black">{{precio}}</text></svg>`,
			"svg_no_permitido", "El modelo trae ", 400},
		{"más de 256 KiB", strings.Repeat(" ", 257*1024) + svgTestdata(t, "modelo-valido.svg"), "modelo_muy_grande", "El archivo es muy pesado. Puede pesar hasta 256 KB.", 413},
	}
	for _, ruta := range []string{rutaModelos + "/validar", rutaModelos} {
		for _, c := range casos {
			t.Run(strings.TrimPrefix(ruta, "/api/etiquetas/")+"/"+c.nombre, func(t *testing.T) {
				cuerpo := map[string]any{"svg": c.svg}
				if ruta == rutaModelos {
					cuerpo["nombre"] = "Prueba"
				}
				r := a.pedir("POST", ruta, cuerpo)
				r.quiereError(t, c.status, c.codigo)
				m := mensajeModelo(t, r)
				if strings.HasSuffix(c.mensaje, " ") && !strings.HasPrefix(m, c.mensaje) || !strings.HasSuffix(c.mensaje, " ") && m != c.mensaje {
					t.Errorf("mensaje = %q; quiero %q", m, c.mensaje)
				}
			})
		}
	}
	// Un cuerpo de más de 300 KiB se corta con 413.
	a.pedir("POST", rutaModelos+"/validar", map[string]any{"svg": strings.Repeat("x", 301*1024)}).quiereError(t, http.StatusRequestEntityTooLarge, "modelo_muy_grande")
	a.pedir("POST", rutaModelos, "{").quiereError(t, http.StatusBadRequest, "datos_invalidos")
	if l := a.pedir("GET", rutaModelos, nil).quiere(t, 200).objeto(t)["modelos"].([]any); len(l) != 5 {
		t.Errorf("los rechazos guardaron modelos: %d", len(l))
	}
}

// RF-15 D6 D5: nombre, repetido, tope y clásica.
func TestHTTP_Modelos_ErroresDeNombreYTope(t *testing.T) {
	a, _ := apiModelos(t)
	svg := svgTestdata(t, "modelo-valido.svg")
	for _, n := range []string{"", strings.Repeat("n", 61)} {
		r := a.pedir("POST", rutaModelos, map[string]any{"nombre": n, "svg": svg})
		r.quiereError(t, http.StatusBadRequest, "datos_invalidos")
		if m := mensajeModelo(t, r); m != "Poné un nombre de hasta 60 letras." {
			t.Errorf("mensaje = %q", m)
		}
	}
	a.pedir("POST", rutaModelos, map[string]any{"nombre": "Góndola", "svg": svg}).quiere(t, 201)
	r := a.pedir("POST", rutaModelos, map[string]any{"nombre": "góndola", "svg": svg})
	r.quiereError(t, http.StatusConflict, "modelo_repetido")
	if m := mensajeModelo(t, r); m != "Ya hay un modelo que se llama «góndola»." {
		t.Errorf("mensaje = %q", m)
	}
	for i := 2; i <= 20; i++ {
		a.pedir("POST", rutaModelos, map[string]any{"nombre": fmt.Sprintf("M%02d", i), "svg": svg}).quiere(t, 201)
	}
	r = a.pedir("POST", rutaModelos, map[string]any{"nombre": "M21", "svg": svg})
	r.quiereError(t, http.StatusConflict, "modelos_tope")
	if m := mensajeModelo(t, r); m != "Ya hay 20 modelos. Eliminá uno para subir otro." {
		t.Errorf("mensaje = %q", m)
	}
	r = a.pedir("POST", rutaModelos+"/1/baja", nil)
	r.quiereError(t, http.StatusConflict, "modelo_clasico")
	if m := mensajeModelo(t, r); m != "La etiqueta clásica no se puede eliminar." {
		t.Errorf("mensaje = %q", m)
	}
	a.pedir("POST", rutaModelos+"/9999/baja", nil).quiereError(t, http.StatusNotFound, "no_existe")
	a.pedir("POST", rutaModelos+"/abc/baja", nil).quiereError(t, http.StatusBadRequest, "datos_invalidos")
	a.pedir("POST", rutaModelos+"/1/predeterminado", nil).quiere(t, 200) // la clásica es predeterminada: idempotente
}

// RF-15 CP-76: errores de datos, imprimir-modelo y pruebas.
func TestHTTP_Modelos_ErroresDeImpresion(t *testing.T) {
	a, imp := apiModelos(t)
	yerba := id(t, a.pedir("POST", "/api/productos", a.yerba("1001")).quiere(t, 201).objeto(t))
	jamon := id(t, a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201).objeto(t))
	var generico int64
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT id FROM producto WHERE codigo_generico = '01'").Scan(&generico); err != nil {
		t.Fatal(err)
	}
	mid := num(t, a.pedir("POST", rutaModelos, map[string]any{"nombre": "Sin kilo", "svg": svgTestdata(t, "modelo-valido.svg")}).quiere(t, 201).objeto(t)["modelo"].(map[string]any), "id")
	pes := num(t, a.pedir("POST", rutaModelos, map[string]any{"nombre": "Con kilo", "svg": svgTestdata(t, "modelo-pesable.svg")}).quiere(t, 201).objeto(t)["modelo"].(map[string]any), "id")
	dy := a.pedir("GET", fmt.Sprintf("/api/productos/%d/etiqueta", yerba), nil).quiere(t, 200).objeto(t)
	dj := a.pedir("GET", fmt.Sprintf("/api/productos/%d/etiqueta", jamon), nil).quiere(t, 200).objeto(t)
	vy, vj := dy["version"].(string), dj["version"].(string)
	var etJamon int64
	for _, e := range a.pedir("GET", "/api/etiquetas?estado=PENDIENTE", nil).quiere(t, 200).lista(t) {
		if num(t, e, "producto_id") == jamon {
			etJamon = id(t, e)
		}
	}

	a.pedir("GET", "/api/etiquetas/datos", nil).quiereError(t, http.StatusBadRequest, "datos_invalidos")
	a.pedir("GET", "/api/etiquetas/datos?ids=abc", nil).quiereError(t, http.StatusBadRequest, "datos_invalidos")
	r := a.pedir("GET", "/api/etiquetas/datos?ids="+strings.Repeat("1,", 20)+"1", nil)
	r.quiereError(t, http.StatusBadRequest, "datos_invalidos")
	if m := mensajeModelo(t, r); m != "Elegí de 1 a 20 etiquetas." {
		t.Errorf("mensaje = %q", m)
	}
	a.pedir("GET", fmt.Sprintf("/api/productos/%d/etiqueta", generico), nil).quiereError(t, http.StatusConflict, "etiqueta_sin_precio")
	a.pedir("GET", "/api/productos/99999/etiqueta", nil).quiereError(t, http.StatusNotFound, "no_existe")

	im := func(modelo int64, etiqueta int64, version, png string) respuesta {
		return a.pedir("POST", "/api/etiquetas/imprimir-modelo", map[string]any{
			"modelo_id": modelo, "etiquetas": []map[string]any{{"id": etiqueta, "version": version, "png": png}},
		})
	}
	im(9999, etJamon, vj, pngB64(t, 200)).quiereError(t, http.StatusNotFound, "no_existe")
	im(1, etJamon, vj, pngB64(t, 200)).quiereError(t, http.StatusBadRequest, "modelo_clasico")
	r = im(mid, etJamon, vj, pngB64(t, 200))
	r.quiereError(t, http.StatusConflict, "modelo_no_sirve_pesable")
	if m := mensajeModelo(t, r); m != "Este modelo no sirve para fiambres. Le falta el precio por kilo y cada 100 g." {
		t.Errorf("mensaje = %q", m)
	}
	im(pes, etJamon, "0000000000000000", pngB64(t, 240)).quiereError(t, http.StatusConflict, "etiqueta_desactualizada")
	im(pes, etJamon, vj, pngB64(t, 200)).quiereError(t, http.StatusBadRequest, "imagen_invalida")
	im(pes, etJamon, vj, "no-es-base64!!").quiereError(t, http.StatusBadRequest, "imagen_invalida")
	grande := base64.StdEncoding.EncodeToString(append(mustPNG(t, 240), make([]byte, 1<<20)...))
	im(pes, etJamon, vj, grande).quiereError(t, http.StatusRequestEntityTooLarge, "imagen_muy_grande")
	a.pedir("POST", "/api/etiquetas/imprimir-modelo", map[string]any{"modelo_id": pes, "etiquetas": []any{}}).
		quiereError(t, http.StatusBadRequest, "datos_invalidos")
	if imp.imagenes != 0 {
		t.Errorf("imprimió %d; quiero 0", imp.imagenes)
	}

	body := map[string]any{"producto_id": jamon, "version": vj, "png": pngB64(t, 200)}
	a.pedir("POST", fmt.Sprintf("%s/%d/prueba", rutaModelos, mid), body).quiereError(t, http.StatusConflict, "modelo_no_sirve_pesable")
	a.pedir("POST", rutaModelos+"/1/prueba", body).quiereError(t, http.StatusBadRequest, "modelo_clasico")
	a.pedir("POST", rutaModelos+"/9999/prueba", body).quiereError(t, http.StatusNotFound, "no_existe")
	a.pedir("POST", rutaModelos+"/prueba", map[string]any{"svg": svgTestdata(t, "modelo-sin-precio.svg"), "producto_id": yerba, "version": vy, "png": pngB64(t, 200)}).
		quiereError(t, http.StatusBadRequest, "svg_sin_precio")
	a.pedir("POST", rutaModelos+"/prueba", map[string]any{"svg": svgTestdata(t, "modelo-valido.svg"), "producto_id": yerba, "version": "0000000000000000", "png": pngB64(t, 200)}).
		quiereError(t, http.StatusConflict, "etiqueta_desactualizada")
}

func mustPNG(t *testing.T, alto int) []byte {
	t.Helper()
	b, err := base64.StdEncoding.DecodeString(pngB64(t, alto))
	if err != nil {
		t.Fatal(err)
	}
	return b
}
