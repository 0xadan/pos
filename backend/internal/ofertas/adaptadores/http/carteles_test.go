// RF-16, CP-73 (T-PC6-18, tanda 2 y 3): rutas de carteles contra SQLite temporal, reloj falso e impresora falsa.
// Sin red ni hardware. Las rutas se registran sin sesión: el 403 al Cajero se prueba en shared/permisos.
package http_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	nethttp "net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/hardware/adaptadores/falso"
	hwdominio "pos/backend/internal/hardware/dominio"
	hwservicio "pos/backend/internal/hardware/servicio"
	ofcatalogo "pos/backend/internal/ofertas/adaptadores/catalogo"
	ofhttp "pos/backend/internal/ofertas/adaptadores/http"
	ofimpresora "pos/backend/internal/ofertas/adaptadores/impresora"
	ofsqlite "pos/backend/internal/ofertas/adaptadores/sqlite"
	ofusuarios "pos/backend/internal/ofertas/adaptadores/usuarios"
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/db/dbtest"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/pdf/pdfprueba"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

var inicio = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

type entorno struct {
	t      *testing.T
	base   *db.Base
	reloj  *reloj.Falso
	cat    *catservicio.Servicio
	svc    *servicio.Servicio
	imp    *falso.Impresora
	mux    *nethttp.ServeMux
	ctx    context.Context
	catID  int64
	pan    int64
	fideos int64
}

func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	b, err := dbtest.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(inicio)
	acciones := append(append(append([]string{}, catservicio.Acciones()...), usuarios.Acciones()...), servicio.Acciones()...)
	aud := auditoria.NuevoServicio(r, b, acciones...)
	h := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	usu := usuarios.NuevoServicio(b, r, h, aud)
	d, _, err := usu.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	caja := sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}
	ctx := sesion.ConDispositivo(operador.Con(t.Context(), operador.Operador{UsuarioID: d.ID, Rol: "DUENO", DispositivoID: 1, DuenoVerificado: true}), caja)
	cat := catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), r, aud)
	svc := servicio.Nuevo(b, ofsqlite.NuevoRepositorio(b), ofcatalogo.Nuevo(cat), r, aud, ofusuarios.Nuevo(usu), 1500)
	imp := falso.NuevaImpresora("")
	hw, err := hwservicio.NuevaImpresoraEtiquetas(imp, hwdominio.ConfigImpresoraPorDefecto())
	if err != nil {
		t.Fatal(err)
	}
	svc.ConCarteles(ofsqlite.NuevoRepositorio(b), ofimpresora.NuevoCarteles(hw)).ConComercio("El Molino")
	mux := nethttp.NewServeMux()
	ofhttp.Rutas(svc, slog.New(slog.NewTextHandler(io.Discard, nil)))(mux)
	e := &entorno{t: t, base: b, reloj: r, cat: cat, svc: svc, imp: imp, mux: mux, ctx: ctx}
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT c.id FROM categoria c JOIN rubro ru ON ru.id = c.rubro_id
		WHERE ru.nombre = 'Almacén' AND c.nombre = 'General' AND c.deleted_at IS NULL`).Scan(&e.catID); err != nil {
		t.Fatal(err)
	}
	e.pan = e.producto("Pan", 102000, 80000, nil, "")
	// Fideos de $1.000 con 500 g.
	e.fideos = e.producto("Fideos Tallarín 500 g", 100000, 50000, ptr(int64(500)), "G")
	return e
}

func ptr[T any](v T) *T { return &v }

func (e *entorno) producto(nombre string, precio, costo int64, contenido *int64, unidad string) int64 {
	e.t.Helper()
	pv := dinero.Centavos(precio)
	d := catdominio.DatosProducto{Nombre: nombre, CategoriaID: e.catID, Tipo: catdominio.TipoNormal,
		CostoCentavos: dinero.Centavos(costo), PrecioVentaCentavos: &pv}
	if contenido != nil {
		d.ContenidoMilesimas, d.UnidadContenido, d.ContenidoEnPedido = contenido, &unidad, true
	}
	p, err := e.cat.CrearProducto(e.ctx, d)
	if err != nil {
		e.t.Fatalf("CrearProducto(%s): %v", nombre, err)
	}
	return p.ID
}

// oferta3x2500 es «llevando 3, $2.500» sobre los fideos (precio normal $1.000).
func (e *entorno) oferta3x2500() int64 {
	e.t.Helper()
	o, err := e.svc.Crear(e.ctx, servicio.PedidoOferta{Titulo: "3 fideos", Tipo: dominio.TipoCantidad, CantidadMinima: 3,
		PrecioCentavos: 250000, VigenciaDesde: inicio.Add(-time.Hour), VigenciaHasta: inicio.Add(48 * time.Hour),
		Items: []servicio.ItemPedido{{ProductoID: e.fideos, CantidadMilesimas: 1000, Rol: dominio.RolItem}}})
	if err != nil {
		e.t.Fatal(err)
	}
	return o.ID
}

func (e *entorno) pedir(metodo, ruta string, cuerpo io.Reader) *httptest.ResponseRecorder {
	req := httptest.NewRequest(metodo, ruta, cuerpo)
	w := httptest.NewRecorder()
	e.mux.ServeHTTP(w, req)
	return w
}

func (e *entorno) partes(id int64) map[string]any {
	e.t.Helper()
	w := e.pedir("GET", "/api/ofertas/"+itoa(id)+"/cartel", nil)
	if w.Code != 200 {
		e.t.Fatalf("partes: %d %s", w.Code, w.Body)
	}
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		e.t.Fatal(err)
	}
	return m
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// pngDe arma un PNG de ancho x alto en escala de grises; la semilla cambia la huella.
func pngDe(t testing.TB, ancho, alto, semilla int) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, ancho, alto))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	for x := 0; x < ancho && x < 200; x++ {
		img.SetGray(x, (x+semilla)%alto, color.Gray{Y: 0})
	}
	img.SetGray(semilla%ancho, 0, color.Gray{Y: 0})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func (e *entorno) errorDe(w *httptest.ResponseRecorder) (string, string) {
	e.t.Helper()
	var r struct {
		Error struct{ Codigo, Mensaje string }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
		e.t.Fatalf("cuerpo no es un error JSON: %s", w.Body)
	}
	return r.Error.Codigo, r.Error.Mensaje
}

func (e *entorno) quiereError(w *httptest.ResponseRecorder, estado int, codigo, mensaje string) {
	e.t.Helper()
	c, m := e.errorDe(w)
	if w.Code != estado || c != codigo || (mensaje != "" && m != mensaje) {
		e.t.Errorf("respuesta = %d %s %q; quiero %d %s %q", w.Code, c, m, estado, codigo, mensaje)
	}
}

// RF-16, CP-73 (CP nuevo de la propuesta 0043): 3 × $2.500 de un producto de $1.000 con 500 g. El cartel dice
// antes $3.000, ahorro $500, 16 % (para abajo) y $1.666,67 por kilo; la imagen sale por la cola con GS v 0.
func TestCPNuevo0043_CartelCantidadPorLaCola(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.oferta3x2500()
	p := e.partes(id)
	if p["antes_centavos"].(float64) != 300000 || p["ahorro_centavos"].(float64) != 50000 || p["porcentaje"].(float64) != 16 {
		t.Errorf("importes = %v %v %v; quiero 300000, 50000 y 16", p["antes_centavos"], p["ahorro_centavos"], p["porcentaje"])
	}
	pu := p["precio_unidad"].(map[string]any)
	if pu["unidad"] != "KG" || pu["por_unidad_centavos"].(float64) != 166667 {
		t.Errorf("precio_unidad = %v; quiero KG y 166667", pu)
	}
	prod := p["productos"].([]any)[0].(map[string]any)
	if prod["precio_normal_centavos"].(float64) != 100000 || prod["importe_centavos"].(float64) != 100000 {
		t.Errorf("producto = %v; quiero precio_normal_centavos y importe_centavos 100000", prod)
	}
	version := p["version"].(string)
	w := e.pedir("POST", "/api/carteles/imprimir?copias=1&oferta_id="+itoa(id)+"&version="+version, bytes.NewReader(pngDe(t, 576, 60, 1)))
	if w.Code != 201 {
		t.Fatalf("imprimir = %d %s", w.Code, w.Body)
	}
	var c map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &c)
	if c["estado"] != "IMPRESA" || c["oferta_id"].(float64) != float64(id) || c["version"] != version || c["alto_px"].(float64) != 60 {
		t.Errorf("cartel = %v", c)
	}
	envios := e.imp.Envios()
	if len(envios) != 1 || !bytes.Contains(envios[0], []byte{0x1d, 0x76, 0x30}) {
		t.Fatalf("envíos = %d; quiero 1 con GS v 0", len(envios))
	}
}

func TestRutasCarteles_ContratoDelCartel(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.oferta3x2500()
	ver := e.partes(id)["version"].(string)
	e.imp.FallarProximos(hwservicio.ErrNoEnviado)
	w := e.pedir("POST", "/api/carteles/imprimir?copias=2&oferta_id="+itoa(id)+"&version="+ver, bytes.NewReader(pngDe(t, 576, 40, 2)))
	if w.Code != 201 {
		t.Fatalf("imprimir = %d %s", w.Code, w.Body)
	}
	var c map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &c)
	claves := []string{"id", "oferta_id", "modelo_cartel_id", "version", "descripcion", "copias", "alto_px", "estado", "puede_haber_salido", "impresa_en", "created_at", "mensaje"}
	if len(c) != len(claves) {
		t.Errorf("claves = %v; quiero %v", c, claves)
	}
	for _, k := range claves {
		if _, ok := c[k]; !ok {
			t.Errorf("falta %q", k)
		}
	}
	if c["estado"] != "PENDIENTE" || c["puede_haber_salido"] != true || c["impresa_en"] != nil || c["copias"].(float64) != 2 ||
		c["mensaje"] != "La impresora no responde. El cartel quedó en la cola." || c["descripcion"] != "3 fideos" {
		t.Errorf("cartel = %v", c)
	}
	// Lo mismo otra vez: 200 con el que ya está, sin reimprimir.
	w2 := e.pedir("POST", "/api/carteles/imprimir?copias=2&oferta_id="+itoa(id)+"&version="+ver, bytes.NewReader(pngDe(t, 576, 40, 2)))
	if w2.Code != 200 || e.imp.Intentos() != 1 {
		t.Errorf("repetido = %d, intentos = %d; quiero 200 y 1", w2.Code, e.imp.Intentos())
	}
	// Otras copias: 409.
	w3 := e.pedir("POST", "/api/carteles/imprimir?copias=3&oferta_id="+itoa(id)+"&version="+ver, bytes.NewReader(pngDe(t, 576, 40, 2)))
	e.quiereError(w3, 409, "cartel_en_cola", "Ese cartel ya está en la cola.")
	// La cola, sin imagen.
	lw := e.pedir("GET", "/api/carteles", nil)
	var lista []map[string]any
	_ = json.Unmarshal(lw.Body.Bytes(), &lista)
	if lw.Code != 200 || len(lista) != 1 || lista[0]["id"] != c["id"] || strings.Contains(lw.Body.String(), "imagen") {
		t.Errorf("lista = %d %s", lw.Code, lw.Body)
	}
	if w := e.pedir("GET", "/api/carteles?estado=IMPRESA", nil); w.Code != 200 || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Errorf("impresas = %d %s", w.Code, w.Body)
	}
	e.quiereError(e.pedir("GET", "/api/carteles?estado=OTRA", nil), 400, "datos_invalidos", "Ese estado de cartel no existe.")
	// Reintentar sale bien; después ya no está en la cola.
	rw := e.pedir("POST", "/api/carteles/"+itoa(int64(c["id"].(float64)))+"/imprimir", nil)
	var r map[string]any
	_ = json.Unmarshal(rw.Body.Bytes(), &r)
	if rw.Code != 200 || r["estado"] != "IMPRESA" || r["impresa_en"] == nil {
		t.Errorf("reintentar = %d %s", rw.Code, rw.Body)
	}
	e.quiereError(e.pedir("POST", "/api/carteles/"+itoa(int64(c["id"].(float64)))+"/imprimir", nil), 409, "cartel_no_pendiente", "Ese cartel ya no está en la cola.")
	e.quiereError(e.pedir("POST", "/api/carteles/99/imprimir", nil), 404, "no_existe", "Ese cartel no existe.")
}

func TestRutasCarteles_Descartar(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.oferta3x2500()
	ver := e.partes(id)["version"].(string)
	e.imp.FallarProximos(hwservicio.ErrNoEnviado)
	w := e.pedir("POST", "/api/carteles/imprimir?oferta_id="+itoa(id)+"&version="+ver, bytes.NewReader(pngDe(t, 576, 40, 3)))
	var c map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &c)
	cid := itoa(int64(c["id"].(float64)))
	if d := e.pedir("POST", "/api/carteles/"+cid+"/descartar", nil); d.Code != 204 || d.Body.Len() != 0 {
		t.Errorf("descartar = %d %s", d.Code, d.Body)
	}
	e.quiereError(e.pedir("POST", "/api/carteles/"+cid+"/descartar", nil), 409, "cartel_no_pendiente", "Ese cartel ya no está en la cola.")
	e.quiereError(e.pedir("POST", "/api/carteles/77/descartar", nil), 404, "no_existe", "Ese cartel no existe.")
	if l := e.pedir("GET", "/api/carteles?estado=DESCARTADA", nil); !strings.Contains(l.Body.String(), `"estado":"DESCARTADA"`) {
		t.Errorf("descartadas = %s", l.Body)
	}
}

func TestRutasCarteles_ErroresDeImprimir(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.oferta3x2500()
	ver := e.partes(id)["version"].(string)
	base := "/api/carteles/imprimir?oferta_id=" + itoa(id) + "&version=" + ver
	casos := []struct {
		nombre, ruta string
		cuerpo       []byte
		estado       int
		codigo, msj  string
	}{
		{"no es PNG", base, []byte("hola"), 400, "imagen_invalida", "La imagen no es un PNG válido."},
		{"ancho", base, pngDe(t, 300, 20, 0), 400, "imagen_invalida", "El cartel para la Epson tiene que medir 576 puntos de ancho."},
		{"largo", base, pngDe(t, 576, 4001, 0), 400, "imagen_invalida", "El cartel es demasiado largo."},
		{"copias 0", base + "&copias=0", pngDe(t, 576, 20, 0), 400, "datos_invalidos", "Las copias van de 1 a 10."},
		{"copias 11", base + "&copias=11", pngDe(t, 576, 20, 0), 400, "datos_invalidos", "Las copias van de 1 a 10."},
		{"sin versión", "/api/carteles/imprimir?oferta_id=" + itoa(id), pngDe(t, 576, 20, 0), 400, "datos_invalidos", "Falta la versión del cartel."},
		{"oferta que no existe", "/api/carteles/imprimir?oferta_id=999&version=" + ver, pngDe(t, 576, 20, 0), 404, "no_existe", "Esa oferta no existe."},
		{"versión vieja", "/api/carteles/imprimir?oferta_id=" + itoa(id) + "&version=0000000000000000", pngDe(t, 576, 20, 0), 409, "cartel_desactualizado", "La oferta cambió. Armá el cartel de nuevo."},
	}
	for _, c := range casos {
		e.quiereError(e.pedir("POST", c.ruta, bytes.NewReader(c.cuerpo)), c.estado, c.codigo, c.msj)
	}
	if e.imp.Intentos() != 0 {
		t.Errorf("nada de eso llega a la impresora: %d", e.imp.Intentos())
	}
	// Una oferta finalizada no se imprime.
	if _, err := e.svc.Finalizar(e.ctx, id); err != nil {
		t.Fatal(err)
	}
	e.quiereError(e.pedir("POST", base, bytes.NewReader(pngDe(t, 576, 20, 0))), 409, "oferta_no_imprimible", "Esa oferta no está activa o ya venció.")
}

// cuerpoInfinito entrega un prefijo y después relleno sin fin; cuenta lo que se leyó.
type cuerpoInfinito struct {
	prefijo []byte
	leidos  int
}

func (c *cuerpoInfinito) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		if c.leidos < len(c.prefijo) {
			p[n] = c.prefijo[c.leidos]
		} else {
			p[n] = 'A'
		}
		n++
		c.leidos++
	}
	return n, nil
}

// RF-16: un cuerpo de más de 1 MiB (imprimir) o 28 MiB (PDF) se corta con 413 sin leerlo entero.
func TestCarteles_CuerpoGrande413(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.oferta3x2500()
	ver := e.partes(id)["version"].(string)

	c := &cuerpoInfinito{}
	w := e.pedir("POST", "/api/carteles/imprimir?oferta_id="+itoa(id)+"&version="+ver, c)
	e.quiereError(w, 413, "imagen_muy_grande", "La imagen pesa demasiado.")
	if c.leidos > (1<<20)+(64<<10) {
		t.Errorf("imprimir leyó %d bytes; el tope es 1 MiB", c.leidos)
	}

	p := &cuerpoInfinito{prefijo: []byte(`{"por_hoja":1,"imagenes":[{"png":"`)}
	w = e.pedir("POST", "/api/carteles/pdf", p)
	e.quiereError(w, 413, "imagen_muy_grande", "")
	if p.leidos > (28<<20)+(64<<10) {
		t.Errorf("el PDF leyó %d bytes; el tope es 28 MiB", p.leidos)
	}
	if e.imp.Intentos() != 0 {
		t.Error("nada llega a la impresora")
	}
}

func (e *entorno) pdf(porHoja int, imgs ...map[string]any) *httptest.ResponseRecorder {
	cuerpo, _ := json.Marshal(map[string]any{"por_hoja": porHoja, "imagenes": imgs})
	return e.pedir("POST", "/api/carteles/pdf", bytes.NewReader(cuerpo))
}

func imagenPDF(png []byte, id *int64, version string) map[string]any {
	return map[string]any{"png": base64.StdEncoding.EncodeToString(png), "oferta_id": id, "version": version}
}

func TestCartelesPDF_HojasValidas(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.oferta3x2500()
	ver := e.partes(id)["version"].(string)
	casos := []struct {
		porHoja, ancho, alto, n int
	}{{1, 2480, 3508, 1}, {1, 3508, 2480, 1}, {2, 2480, 1754, 3}, {4, 1240, 1754, 5}}
	for _, c := range casos {
		imgs := make([]map[string]any, 0, c.n)
		for i := 0; i < c.n; i++ {
			imgs = append(imgs, imagenPDF(pngDe(t, c.ancho, c.alto, i), &id, ver))
		}
		w := e.pdf(c.porHoja, imgs...)
		if w.Code != 200 || w.Header().Get("Content-Type") != "application/pdf" ||
			w.Header().Get("Content-Disposition") != `attachment; filename="carteles.pdf"` {
			t.Fatalf("%d por hoja: %d %s %v", c.porHoja, w.Code, w.Header(), w.Body.Len())
		}
		if err := pdfprueba.Validar(w.Body.Bytes()); err != nil {
			t.Errorf("%d por hoja: el PDF no pasa el validador: %v", c.porHoja, err)
		}
		if ims, err := pdfprueba.Imagenes(w.Body.Bytes()); err != nil || len(ims) != c.n {
			t.Errorf("%d por hoja: imágenes = %d (%v); quiero %d", c.porHoja, len(ims), err, c.n)
		}
	}
	// La lista (sin oferta) se compara con la versión de las vigentes.
	lote := e.pedir("GET", "/api/ofertas/carteles?vigentes=1", nil)
	var l struct{ Version string }
	_ = json.Unmarshal(lote.Body.Bytes(), &l)
	if w := e.pdf(2, imagenPDF(pngDe(t, 2480, 1754, 0), nil, l.Version)); w.Code != 200 {
		t.Errorf("PDF de la lista = %d %s", w.Code, w.Body)
	}
}

func TestCartelesPDF_Errores(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.oferta3x2500()
	ver := e.partes(id)["version"].(string)
	bien := imagenPDF(pngDe(t, 2480, 1754, 0), &id, ver)
	e.quiereError(e.pdf(3, bien), 400, "datos_invalidos", "Elegí 1, 2 o 4 carteles por hoja.")
	e.quiereError(e.pdf(2), 400, "datos_invalidos", "Mandá entre 1 y 20 carteles.")
	veintiuno := make([]map[string]any, 21)
	for i := range veintiuno {
		veintiuno[i] = map[string]any{"png": "", "version": ver}
	}
	e.quiereError(e.pdf(2, veintiuno...), 400, "datos_invalidos", "Mandá entre 1 y 20 carteles.")
	e.quiereError(e.pdf(2, bien, bien, imagenPDF(pngDe(t, 2480, 1000, 0), &id, ver)), 400, "imagen_invalida",
		"El cartel 3 no mide lo que pide la hoja (2480 × 1754).")
	e.quiereError(e.pdf(2, map[string]any{"png": "no es base64!", "version": ver}), 400, "imagen_invalida", "El cartel 1 no es un PNG válido.")
	e.quiereError(e.pedir("POST", "/api/carteles/pdf", strings.NewReader("{")), 400, "datos_invalidos", "")
}

func TestCartelesPDF_VersionVieja409(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.oferta3x2500()
	w := e.pdf(2, imagenPDF(pngDe(t, 2480, 1754, 0), &id, "0000000000000000"))
	e.quiereError(w, 409, "cartel_desactualizado", "La oferta cambió. Armá el cartel de nuevo.")
}

func TestCartelesPDF_OfertaNoImprimible409(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.oferta3x2500()
	ver := e.partes(id)["version"].(string)
	if _, err := e.svc.Finalizar(e.ctx, id); err != nil {
		t.Fatal(err)
	}
	w := e.pdf(2, imagenPDF(pngDe(t, 2480, 1754, 0), &id, ver))
	e.quiereError(w, 409, "oferta_no_imprimible", "Esa oferta no está activa o ya venció.")
}

// RF-16 (T-DIS-14, ADR 0078): modelo_id en imprimir; uno mal escrito es 400 y uno que no existe, 404, sin imprimir.
// El cartel sin modelo dice modelo_cartel_id null.
func TestRutasCarteles_ModeloID(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.oferta3x2500()
	ver := e.partes(id)["version"].(string)
	base := "/api/carteles/imprimir?oferta_id=" + itoa(id) + "&version=" + ver
	if w := e.pedir("POST", base+"&modelo_id=abc", bytes.NewReader(pngDe(t, 576, 40, 7))); w.Code != 400 {
		t.Errorf("modelo_id mal escrito = %d %s; quiero 400", w.Code, w.Body)
	}
	if w := e.pedir("POST", base+"&modelo_id=77", bytes.NewReader(pngDe(t, 576, 40, 7))); w.Code != 404 || !strings.Contains(w.Body.String(), "no_existe") {
		t.Errorf("modelo inexistente = %d %s; quiero 404 no_existe", w.Code, w.Body)
	}
	if e.imp.Intentos() != 0 {
		t.Errorf("intentos = %d; quiero 0", e.imp.Intentos())
	}
	w := e.pedir("POST", base, bytes.NewReader(pngDe(t, 576, 40, 7)))
	var c map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &c)
	if w.Code != 201 || c["modelo_cartel_id"] != nil {
		t.Errorf("sin modelo = %d %v; quiero modelo_cartel_id null", w.Code, c)
	}
}

// RF-16, CP-95 (T-NUE-134, propuesta 0134): contrato de «Sacá el cartel» y cartel_colgado en la oferta.
func TestRutasCarteles_Colgados(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.oferta3x2500()
	const colgados, sacados = "/api/ofertas/carteles/colgados", "/api/ofertas/carteles/sacados"
	oferta := func() any {
		var o map[string]any
		_ = json.Unmarshal(e.pedir("GET", "/api/ofertas/"+itoa(id), nil).Body.Bytes(), &o)
		return o["cartel_colgado"]
	}
	if oferta() != false {
		t.Errorf("sin cartel: cartel_colgado = %v; quiero false", oferta())
	}
	w := e.pdf(2, imagenPDF(pngDe(t, 2480, 1754, 0), &id, e.partes(id)["version"].(string)))
	if w.Code != 200 || oferta() != true {
		t.Errorf("PDF = %d, cartel_colgado = %v; quiero 200 y true", w.Code, oferta())
	}
	if w := e.pedir("GET", colgados, nil); w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"avisos":[]}` {
		t.Errorf("vigente = %d %s; quiero avisos vacío", w.Code, w.Body)
	}
	e.reloj.Avanzar(49 * time.Hour) // vence el 17/12 a las 9 de Buenos Aires
	quiero := `{"avisos":[{"oferta_id":` + itoa(id) + `,"titulo":"3 fideos","impreso_en":"2026-12-15T12:00:00.000Z",` +
		`"termino_en":"2026-12-17T12:00:00.000Z","termino_dia":"2026-12-17","tipo":"TERMINADA","apagada":null}]}`
	if w := e.pedir("GET", colgados, nil); w.Code != 200 || strings.TrimSpace(w.Body.String()) != quiero {
		t.Errorf("colgados = %d %s; quiero %s", w.Code, w.Body, quiero)
	}
	sacar := func(cuerpo string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder() // con el Dueño: queda anotado quién lo marcó
		e.mux.ServeHTTP(w, httptest.NewRequestWithContext(e.ctx, "POST", sacados, strings.NewReader(cuerpo)))
		return w
	}
	e.quiereError(sacar("{"), 400, "datos_invalidos", "Los datos enviados no son válidos.")
	e.quiereError(sacar(`{"oferta_ids":[]}`), 400, "datos_invalidos", "Elegí al menos una oferta.")
	e.quiereError(sacar(`{"oferta_ids":[999]}`), 404, "no_existe", "La oferta 999 no existe.")
	for range 2 {
		if w := sacar(`{"oferta_ids":[` + itoa(id) + `]}`); w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"avisos":[]}` {
			t.Errorf("sacados = %d %s; quiero 200 con avisos vacío", w.Code, w.Body)
		}
	}
	if oferta() != false {
		t.Errorf("sacado: cartel_colgado = %v; quiero false", oferta())
	}
}

// B-062: como el resto de la API, los carteles no aceptan campos desconocidos ni un segundo valor JSON.
func TestCartelesPDF_CuerpoEstricto(t *testing.T) {
	e := nuevoEntorno(t)
	for _, cuerpo := range []string{`{"por_hoja":2,"imagenes":[],"porhoja":4}`, `{"por_hoja":2,"imagenes":[]} {}`} {
		e.quiereError(e.pedir("POST", "/api/carteles/pdf", strings.NewReader(cuerpo)), 400, "datos_invalidos", "Los datos enviados no son válidos.")
	}
}
