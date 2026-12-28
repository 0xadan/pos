// RF-56 (fotos de productos), plan T-PC5-04 («Contrato de la API», C1, C4):
// POST/GET/DELETE /api/productos/{id}/foto. Cuerpo binario con los bytes del
// JPG o PNG (archivo o JPEG del canvas de la webcam); el Content-Type del
// pedido se ignora. Mux real, SQLite y carpeta de fotos en t.TempDir().
package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/adaptadores/fotos"
)

const (
	msjFotoInvalida    = "La imagen no se pudo leer. Usá una foto JPG o PNG."
	msjFotoDimensiones = "La foto es muy grande: hasta 4096 píxeles por lado."
	msjFotoMuyGrande   = "La foto pesa más de 5 MB. Elegí una más liviana."
	msjFotoNoGuardada  = "No se pudo guardar la foto. Probá de nuevo."
	msjSinFoto         = "El producto no tiene foto."
	msjIDInvalido      = "El id no es válido."
	msjNoExiste        = "Eso no existe."
)

func pngBytes(t *testing.T, w, h int, c color.NRGBA) []byte {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			im.SetNRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// jpegCanvas imita canvas.toBlob('image/jpeg') de la webcam.
func jpegCanvas(t *testing.T, w, h int) []byte {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			im.SetNRGBA(x, y, color.NRGBA{uint8(x), uint8(y), 90, 255})
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, im, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

type apiFotos struct {
	*api
	dir string
}

func nuevaAPIFotos(t *testing.T) *apiFotos {
	t.Helper()
	a := nuevaAPI(t, true)
	dir := filepath.Join(t.TempDir(), "fotos")
	a.svc.FijarArchivosFoto(fotos.Nuevo(dir))
	return &apiFotos{api: a, dir: dir}
}

// bin manda un pedido con cuerpo binario y las cabeceras dadas.
func (a *api) bin(metodo, ruta string, cuerpo []byte, cab map[string]string) *httptest.ResponseRecorder {
	a.t.Helper()
	r := httptest.NewRequestWithContext(a.t.Context(), metodo, ruta, bytes.NewReader(cuerpo))
	for k, v := range cab {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	a.mux.ServeHTTP(w, r)
	return w
}

func enJSON(w *httptest.ResponseRecorder) respuesta {
	return respuesta{codigo: w.Code, cuerpo: w.Body.Bytes()}
}

// quiereErrorMsj exige status, código y el mensaje exacto del contrato.
func quiereErrorMsj(t *testing.T, w *httptest.ResponseRecorder, status int, cod, msj string) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("status %d; quiero %d %s. Cuerpo: %.200s", w.Code, status, cod, w.Body)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type del error = %q; quiero application/json", ct)
	}
	var c struct {
		Error struct{ Codigo, Mensaje string } `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &c); err != nil {
		t.Fatalf("el error no es JSON: %.200s", w.Body)
	}
	if c.Error.Codigo != cod || c.Error.Mensaje != msj {
		t.Errorf("error = %q %q; quiero %q %q", c.Error.Codigo, c.Error.Mensaje, cod, msj)
	}
}

func rutaFoto(id int64) string { return fmt.Sprintf("/api/productos/%d/foto", id) }

var reFotoURL = regexp.MustCompile(`^/api/productos/(\d+)/foto\?v=[0-9a-f]{16}$`)

func (a *apiFotos) nuevoProducto() int64 {
	a.t.Helper()
	return id(a.t, a.pedir("POST", "/api/productos", a.jamon()).quiere(a.t, 201).objeto(a.t))
}

// RF-56 «desde archivo»: un PNG se sube, se guarda y se sirve igual.
func TestFotoAPI_SubirPNGDesdeArchivo(t *testing.T) {
	a := nuevaAPIFotos(t)
	pid := a.nuevoProducto()

	w := a.bin("POST", rutaFoto(pid), pngBytes(t, 30, 20, color.NRGBA{200, 30, 30, 255}), map[string]string{"Content-Type": "image/png"})
	if w.Code != 200 {
		t.Fatalf("POST foto = %d %s", w.Code, w.Body)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q; quiero application/json", ct)
	}
	r := enJSON(w).objeto(t)
	url, _ := r["foto_url"].(string)
	m := reFotoURL.FindStringSubmatch(url)
	if m == nil || m[1] != fmt.Sprint(pid) {
		t.Errorf("foto_url = %q; quiero /api/productos/%d/foto?v=<16 hex>", url, pid)
	}
	if r["formato"] != "png" || num(t, r, "ancho") != 30 || num(t, r, "alto") != 20 {
		t.Errorf("respuesta = %v; quiero png 30x20", r)
	}
	if len(r) != 4 {
		t.Errorf("respuesta con claves de más: %v", r)
	}

	// foto_url en el producto (GET uno y lista); null antes de subir.
	g := a.pedir("GET", fmt.Sprintf("/api/productos/%d", pid), nil).quiere(t, 200).objeto(t)
	if g["foto_url"] != url {
		t.Errorf("GET producto foto_url = %v; quiero %q", g["foto_url"], url)
	}
	var enLista bool
	for _, p := range a.pedir("GET", "/api/productos", nil).quiere(t, 200).lista(t) {
		if id(t, p) == pid {
			enLista = true
			if p["foto_url"] != url {
				t.Errorf("lista foto_url = %v; quiero %q", p["foto_url"], url)
			}
		}
	}
	if !enLista {
		t.Error("el producto no está en la lista")
	}
	// El PUT no toca la foto y la respuesta la sigue mostrando.
	c := cuerpoDe(g)
	c["nombre"] = "Jamón cocido natural"
	if p := a.pedir("PUT", fmt.Sprintf("/api/productos/%d", pid), c).quiere(t, 200).objeto(t); p["foto_url"] != url {
		t.Errorf("PUT foto_url = %v; quiero %q", p["foto_url"], url)
	}
}

// RF-56: un producto sin foto muestra foto_url null (alta, GET).
func TestFotoAPI_ProductoSinFotoUrlNull(t *testing.T) {
	a := nuevaAPIFotos(t)
	p := a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201).objeto(t)
	if v, ok := p["foto_url"]; !ok || v != nil {
		t.Errorf("alta: foto_url = %v (presente=%v); quiero null", v, ok)
	}
	g := a.pedir("GET", fmt.Sprintf("/api/productos/%d", id(t, p)), nil).quiere(t, 200).objeto(t)
	if v, ok := g["foto_url"]; !ok || v != nil {
		t.Errorf("GET: foto_url = %v (presente=%v); quiero null", v, ok)
	}
}

// RF-56 «desde webcam»: el JPEG del canvas se sube (sin Content-Type fiable) y
// se sirve con Content-Type fijo, nosniff, ETag y 304.
func TestFotoAPI_WebcamYLectura(t *testing.T) {
	a := nuevaAPIFotos(t)
	pid := a.nuevoProducto()

	// El Content-Type del pedido se ignora: manda la firma del archivo.
	w := a.bin("POST", rutaFoto(pid), jpegCanvas(t, 640, 480), map[string]string{"Content-Type": "image/png"})
	if w.Code != 200 {
		t.Fatalf("POST foto = %d %s", w.Code, w.Body)
	}
	r := enJSON(w).objeto(t)
	if r["formato"] != "jpeg" || num(t, r, "ancho") != 640 || num(t, r, "alto") != 480 {
		t.Errorf("respuesta = %v; quiero jpeg 640x480", r)
	}

	g := a.bin("GET", rutaFoto(pid)+"?v=cualquiera", nil, nil)
	if g.Code != 200 {
		t.Fatalf("GET foto = %d %s", g.Code, g.Body)
	}
	if ct := g.Header().Get("Content-Type"); ct != "image/jpeg" {
		t.Errorf("Content-Type = %q; quiero exactamente image/jpeg", ct)
	}
	if v := g.Header().Get("X-Content-Type-Options"); v != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q; quiero nosniff", v)
	}
	if v := g.Header().Get("Cache-Control"); v != "no-cache" {
		t.Errorf("Cache-Control = %q; quiero no-cache", v)
	}
	etag := g.Header().Get("ETag")
	if etag == "" {
		t.Fatal("falta ETag")
	}
	im, err := jpeg.Decode(bytes.NewReader(g.Body.Bytes()))
	if err != nil || im.Bounds().Dx() != 640 || im.Bounds().Dy() != 480 {
		t.Errorf("el cuerpo no es el JPEG 640x480: %v", err)
	}

	// 304 con If-None-Match, sin cuerpo.
	n := a.bin("GET", rutaFoto(pid), nil, map[string]string{"If-None-Match": etag})
	if n.Code != http.StatusNotModified || n.Body.Len() != 0 {
		t.Errorf("GET con If-None-Match = %d (%d bytes); quiero 304 sin cuerpo", n.Code, n.Body.Len())
	}
	if o := a.bin("GET", rutaFoto(pid), nil, map[string]string{"If-None-Match": `"otro"`}); o.Code != 200 {
		t.Errorf("GET con otro ETag = %d; quiero 200", o.Code)
	}

	// Una foto nueva (PNG): cambia el tipo, el ETag y el v de foto_url.
	antes := r["foto_url"]
	w2 := a.bin("POST", rutaFoto(pid), pngBytes(t, 8, 8, color.NRGBA{1, 2, 3, 255}), nil)
	if w2.Code != 200 {
		t.Fatalf("segundo POST = %d %s", w2.Code, w2.Body)
	}
	if enJSON(w2).objeto(t)["foto_url"] == antes {
		t.Error("foto_url no cambió con una foto distinta (la caché no se refrescaría)")
	}
	g2 := a.bin("GET", rutaFoto(pid), nil, map[string]string{"If-None-Match": etag})
	if g2.Code != 200 || g2.Header().Get("Content-Type") != "image/png" || g2.Header().Get("ETag") == etag {
		t.Errorf("GET después de reemplazar = %d %q etag %q; quiero 200 image/png con otro ETag",
			g2.Code, g2.Header().Get("Content-Type"), g2.Header().Get("ETag"))
	}
	// C1: la foto anterior sigue en disco.
	if es, _ := os.ReadDir(a.dir); len(es) != 2 {
		t.Errorf("archivos en la carpeta de fotos = %d; quiero 2 (no se borra nada)", len(es))
	}
}

// RF-56: subir exactamente la misma foto dos veces da el mismo foto_url.
func TestFotoAPI_MismaFotoMismaURL(t *testing.T) {
	a := nuevaAPIFotos(t)
	pid := a.nuevoProducto()
	f := pngBytes(t, 16, 16, color.NRGBA{9, 9, 9, 255})
	u1 := enJSON(a.bin("POST", rutaFoto(pid), f, nil)).quiere(t, 200).objeto(t)["foto_url"]
	u2 := enJSON(a.bin("POST", rutaFoto(pid), f, nil)).quiere(t, 200).objeto(t)["foto_url"]
	if u1 != u2 {
		t.Errorf("foto_url %v y %v; quiero iguales", u1, u2)
	}
	if g := a.bin("GET", rutaFoto(pid), nil, nil); g.Code != 200 {
		t.Errorf("GET = %d", g.Code)
	}
}

// RF-56 C1: DELETE da 204, es idempotente, deja el archivo y GET pasa a sin_foto.
func TestFotoAPI_Quitar(t *testing.T) {
	a := nuevaAPIFotos(t)
	pid := a.nuevoProducto()

	if w := a.bin("DELETE", rutaFoto(pid), nil, nil); w.Code != 204 || w.Body.Len() != 0 {
		t.Errorf("DELETE sin foto = %d %q; quiero 204 vacío (idempotente)", w.Code, w.Body)
	}
	a.bin("POST", rutaFoto(pid), pngBytes(t, 10, 10, color.NRGBA{5, 5, 5, 255}), nil)
	if w := a.bin("DELETE", rutaFoto(pid), nil, nil); w.Code != 204 || w.Body.Len() != 0 {
		t.Errorf("DELETE = %d %q; quiero 204 vacío", w.Code, w.Body)
	}
	if w := a.bin("DELETE", rutaFoto(pid), nil, nil); w.Code != 204 {
		t.Errorf("DELETE de nuevo = %d; quiero 204", w.Code)
	}
	quiereErrorMsj(t, a.bin("GET", rutaFoto(pid), nil, nil), 404, "sin_foto", msjSinFoto)
	if g := a.pedir("GET", fmt.Sprintf("/api/productos/%d", pid), nil).quiere(t, 200).objeto(t); g["foto_url"] != nil {
		t.Errorf("foto_url = %v; quiero null", g["foto_url"])
	}
	if es, _ := os.ReadDir(a.dir); len(es) != 1 {
		t.Errorf("archivos = %d; quiero 1 (DELETE no borra el archivo)", len(es))
	}
	quiereErrorMsj(t, a.bin("DELETE", rutaFoto(99999), nil, nil), 404, "no_existe", msjNoExiste)
}

// RF-56: GET con el archivo faltante (backup restaurado en otra PC) = sin_foto.
func TestFotoAPI_ArchivoFaltante(t *testing.T) {
	a := nuevaAPIFotos(t)
	pid := a.nuevoProducto()
	a.bin("POST", rutaFoto(pid), pngBytes(t, 10, 10, color.NRGBA{5, 5, 5, 255}), nil)
	es, _ := os.ReadDir(a.dir)
	for _, e := range es {
		if err := os.Remove(filepath.Join(a.dir, e.Name())); err != nil {
			t.Fatal(err)
		}
	}
	quiereErrorMsj(t, a.bin("GET", rutaFoto(pid), nil, nil), 404, "sin_foto", msjSinFoto)
}

// RF-56: cada error del contrato, con código y mensaje exactos.
func TestFotoAPI_Errores(t *testing.T) {
	a := nuevaAPIFotos(t)
	pid := a.nuevoProducto()
	ok := pngBytes(t, 10, 10, color.NRGBA{5, 5, 5, 255})

	t.Run("id inválido", func(t *testing.T) {
		for _, m := range []string{"POST", "GET", "DELETE"} {
			for _, ruta := range []string{"/api/productos/abc/foto", "/api/productos/0/foto", "/api/productos/-3/foto"} {
				var cuerpo []byte
				if m == "POST" {
					cuerpo = ok
				}
				quiereErrorMsj(t, a.bin(m, ruta, cuerpo, nil), 400, "datos_invalidos", msjIDInvalido)
			}
		}
	})
	t.Run("no existe", func(t *testing.T) {
		quiereErrorMsj(t, a.bin("POST", rutaFoto(99999), ok, nil), 404, "no_existe", msjNoExiste)
		quiereErrorMsj(t, a.bin("GET", rutaFoto(99999), nil, nil), 404, "no_existe", msjNoExiste)
	})
	t.Run("foto_invalida", func(t *testing.T) {
		webp := append([]byte("RIFF\x24\x00\x00\x00WEBPVP8 "), make([]byte, 40)...)
		gif := append([]byte("GIF89a\x01\x00\x01\x00\x80\x00\x00"), make([]byte, 40)...)
		corrupta := append([]byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10}, bytes.Repeat([]byte{0x13, 0x37}, 200)...)
		for nombre, cuerpo := range map[string][]byte{
			"vacío": nil, "texto": []byte("hola"), "WebP": webp, "GIF": gif,
			"JPEG corrupto": corrupta, "PNG cortado": ok[:len(ok)/2],
			"JSON": []byte(`{"foto":"x"}`),
		} {
			t.Run(nombre, func(t *testing.T) {
				quiereErrorMsj(t, a.bin("POST", rutaFoto(pid), cuerpo, map[string]string{"Content-Type": "image/jpeg"}),
					400, "foto_invalida", msjFotoInvalida)
			})
		}
	})
	t.Run("foto_dimensiones", func(t *testing.T) {
		quiereErrorMsj(t, a.bin("POST", rutaFoto(pid), pngBytes(t, 4097, 1, color.NRGBA{1, 1, 1, 255}), nil),
			400, "foto_dimensiones", msjFotoDimensiones)
	})
	t.Run("foto_muy_grande", func(t *testing.T) {
		// Cuerpo binario de 5 MiB + 1 y uno bastante mayor: 413 antes de decodificar.
		for _, n := range []int{5<<20 + 1, 7 << 20} {
			cuerpo := append(append([]byte{}, ok...), make([]byte, n-len(ok))...)
			quiereErrorMsj(t, a.bin("POST", rutaFoto(pid), cuerpo, nil), 413, "foto_muy_grande", msjFotoMuyGrande)
		}
	})
	// Nada de lo rechazado dejó foto ni archivos.
	if g := a.pedir("GET", fmt.Sprintf("/api/productos/%d", pid), nil).quiere(t, 200).objeto(t); g["foto_url"] != nil {
		t.Errorf("un pedido rechazado dejó foto_url %v", g["foto_url"])
	}
	if es, _ := os.ReadDir(a.dir); len(es) != 0 {
		t.Errorf("un pedido rechazado dejó %d archivos", len(es))
	}
}

type discoRotoHTTP struct{}

func (discoRotoHTTP) Escribir(context.Context, string, []byte) error {
	return errors.New("disco lleno /secreto")
}
func (discoRotoHTTP) Leer(context.Context, string) ([]byte, error) {
	return nil, errors.New("disco roto")
}

// RF-56: si no se puede escribir, 500 foto_no_guardada con el mensaje del contrato (sin detalle técnico).
func TestFotoAPI_NoGuardada(t *testing.T) {
	a := nuevaAPI(t, true)
	a.svc.FijarArchivosFoto(discoRotoHTTP{})
	pid := id(t, a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201).objeto(t))
	w := a.bin("POST", rutaFoto(pid), pngBytes(t, 10, 10, color.NRGBA{5, 5, 5, 255}), nil)
	quiereErrorMsj(t, w, 500, "foto_no_guardada", msjFotoNoGuardada)
	if strings.Contains(w.Body.String(), "secreto") {
		t.Errorf("la respuesta filtra el detalle del error: %s", w.Body)
	}
}

// RF-56, D41: POST /api/productos/{id}/foto/volver con {"actual","anterior"} (el ?v= de cada foto).
func TestFotoAPI_VolverALaAnterior(t *testing.T) {
	a := nuevaAPIFotos(t)
	pid := a.nuevoProducto()
	subir := func(c color.NRGBA) string {
		w := a.bin("POST", rutaFoto(pid), pngBytes(t, 8, 8, c), nil)
		if w.Code != 200 {
			t.Fatalf("subir: %d %s", w.Code, w.Body)
		}
		u := enJSON(w).objeto(t)["foto_url"].(string)
		return u[strings.Index(u, "?v=")+3:]
	}
	primera := subir(color.NRGBA{200, 30, 30, 255})
	segunda := subir(color.NRGBA{30, 30, 200, 255})
	cuerpo := map[string]any{"actual": segunda, "anterior": primera}
	ruta := rutaFoto(pid) + "/volver"

	o := a.pedir("POST", ruta, cuerpo).quiere(t, 200).objeto(t)
	if o["foto_url"] != rutaFoto(pid)+"?v="+primera || o["formato"] != "png" || num(t, o, "ancho") != 8 {
		t.Errorf("respuesta = %v", o)
	}
	a.pedir("POST", ruta, cuerpo).quiereError(t, 409, "foto_cambio")
	a.pedir("POST", ruta, map[string]any{"actual": primera, "anterior": "0123456789abcdef"}).quiereError(t, 404, "sin_foto")
	a.pedir("POST", ruta, map[string]any{"actual": primera}).quiereError(t, 400, "datos_invalidos")
}
