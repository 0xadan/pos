// RF-16, CP-73 (T-PC6-18, tanda 2): la cola de carteles para la Epson. SQLite temporal, impresora falsa y reloj
// falso; reusa nuevoEntorno de ofertas_test.go.
//
// API que se prueba (ofertas/servicio, cola_cartel.go):
//
//	type ImpresoraCarteles interface{ ImprimirCartel(ctx, *raster.Mapa) error }          // UNA copia
//	type RepositorioCartel interface{ ... }                                              // sqlite: ofsqlite.NuevoRepositorio(base)
//	func (s *Servicio) ConCarteles(repo RepositorioCartel, imp ImpresoraCarteles) *Servicio
//	func (s *Servicio) EncolarEImprimir(ctx, png []byte, copias int, ofertaID *int64, version string) (ResultadoCartel, error)
//	func (s *Servicio) ReintentarCartel(ctx, id int64) (Cartel, error)
//	func (s *Servicio) DescartarCartel(ctx, id int64) error
//	func (s *Servicio) ListarCarteles(ctx, estado string) ([]Cartel, error)
package servicio_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/hardware/adaptadores/falso"
	hwdominio "pos/backend/internal/hardware/dominio"
	hwservicio "pos/backend/internal/hardware/servicio"
	ofimpresora "pos/backend/internal/ofertas/adaptadores/impresora"
	ofsqlite "pos/backend/internal/ofertas/adaptadores/sqlite"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

// pngCartel arma un PNG de 576 de ancho; la semilla cambia el dibujo (y la huella).
func pngCartel(t testing.TB, alto, semilla int) []byte {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, 576, alto))
	for y := 0; y < alto; y++ {
		for x := 0; x < 576; x++ {
			v := uint8(255)
			if (x/8+y/8+semilla)%3 == 0 {
				v = 0
			}
			img.SetGray(x, y, color.Gray{Y: v})
		}
	}
	img.SetGray(semilla%576, semilla/576%alto, color.Gray{Y: 0}) // cada semilla, una huella distinta
	img.SetGray((semilla+1)%576, semilla/576%alto, color.Gray{Y: 255})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// conCarteles cablea la cola con la impresora falsa (por el adaptador real).
func (e *entorno) conCarteles() *falso.Impresora {
	e.t.Helper()
	imp := falso.NuevaImpresora("")
	hw, err := hwservicio.NuevaImpresoraEtiquetas(imp, hwdominio.ConfigImpresoraPorDefecto())
	if err != nil {
		e.t.Fatal(err)
	}
	e.svc.ConCarteles(ofsqlite.NuevoRepositorio(e.base), ofimpresora.NuevoCarteles(hw))
	return imp
}

// ofertaCartel crea una oferta de precio sobre el pan y devuelve su id y su versión.
func (e *entorno) ofertaCartel() (int64, string) {
	e.t.Helper()
	o := e.crear(e.precioUno("Pan a precio", e.pan, 95000, inicio.Add(-time.Hour), inicio.Add(48*time.Hour)))
	return o.ID, e.version(o.ID)
}

func (e *entorno) version(id int64) string {
	e.t.Helper()
	p, err := e.svc.PartesCartel(e.ctx, id)
	if err != nil {
		e.t.Fatal(err)
	}
	return p.Version
}

func (e *entorno) encolar(png []byte, copias int, id int64, version string) (servicio.ResultadoCartel, error) {
	return e.svc.EncolarEImprimir(e.ctx, png, copias, &id, version)
}

func (e *entorno) imagenesGuardadas() int {
	return e.contar("SELECT count(*) FROM cola_cartel WHERE imagen_png IS NOT NULL")
}

var errSinPapel = fmt.Errorf("%w: sin papel", hwservicio.ErrNoEnviado)

func TestColaCartel_TresCopiasTresEnvios(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	r, err := e.encolar(pngCartel(t, 40, 0), 3, id, ver)
	if err != nil {
		t.Fatal(err)
	}
	c := r.Cartel
	if !r.Creado || c.Estado != "IMPRESA" || c.Copias != 3 || c.ImpresaEn == nil || c.Mensaje != "" || c.PuedeHaberSalido {
		t.Errorf("cartel = %+v creado=%v", c, r.Creado)
	}
	if c.Descripcion != "Pan a precio" || c.OfertaID == nil || *c.OfertaID != id || c.AltoPx != 40 || c.Version != ver {
		t.Errorf("cartel = %+v", c)
	}
	// RF-16: un Enviar por copia (la impresora se cede entre copias).
	if n := len(imp.Envios()); n != 3 || imp.Intentos() != 3 {
		t.Errorf("envíos = %d, intentos = %d; quiero 3 y 3", n, imp.Intentos())
	}
	for i, b := range imp.Envios() {
		if !bytes.Contains(b, []byte{0x1d, 0x76, 0x30}) || bytes.Contains(b, []byte{0x1b, 0x70}) {
			t.Errorf("envío %d: quiero GS v 0 y sin pulso de cajón", i)
		}
	}
}

func TestColaCartel_FallaQuedaPendiente(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	imp.FallarProximos(nil, errSinPapel)
	r, err := e.encolar(pngCartel(t, 40, 0), 3, id, ver)
	if err != nil {
		t.Fatal(err)
	}
	c := r.Cartel
	if c.Estado != "PENDIENTE" || c.Mensaje != "La impresora no responde. El cartel quedó en la cola." || !c.PuedeHaberSalido || c.ImpresaEn != nil {
		t.Errorf("cartel = %+v", c)
	}
	// Una falla corta las copias que faltan: 1 salió, 1 falló y la tercera ni se intentó.
	if len(imp.Envios()) != 1 || imp.Intentos() != 2 {
		t.Errorf("envíos = %d, intentos = %d; quiero 1 y 2", len(imp.Envios()), imp.Intentos())
	}
	if e.imagenesGuardadas() != 1 {
		t.Error("el cartel PENDIENTE conserva la imagen")
	}
}

func TestColaCartel_ReintentoNoRepiteImpresa(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	imp.FallarProximos(errSinPapel)
	r, _ := e.encolar(pngCartel(t, 40, 0), 2, id, ver)
	c, err := e.svc.ReintentarCartel(e.ctx, r.Cartel.ID)
	if err != nil {
		t.Fatal(err)
	}
	if c.Estado != "IMPRESA" || c.Mensaje != "" || len(imp.Envios()) != 2 {
		t.Errorf("cartel = %+v, envíos = %d; quiero IMPRESA y 2", c, len(imp.Envios()))
	}
	_, err = e.svc.ReintentarCartel(e.ctx, r.Cartel.ID)
	quiere(t, err, "cartel_no_pendiente", "Ese cartel ya no está en la cola.")
	if len(imp.Envios()) != 2 {
		t.Errorf("reintentar una IMPRESA no imprime: envíos = %d", len(imp.Envios()))
	}
	_, err = e.svc.ReintentarCartel(e.ctx, 9999)
	quiere(t, err, "no_existe", "Ese cartel no existe.")
}

func TestColaCartel_ReintentoVuelveAFallar(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	imp.FallarProximos(errSinPapel, errSinPapel)
	r, _ := e.encolar(pngCartel(t, 40, 0), 1, id, ver)
	c, err := e.svc.ReintentarCartel(e.ctx, r.Cartel.ID)
	if err != nil {
		t.Fatal(err)
	}
	if c.Estado != "PENDIENTE" || c.Mensaje == "" {
		t.Errorf("cartel = %+v; quiero PENDIENTE con mensaje", c)
	}
}

func TestColaCartel_Descartar(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	imp.FallarProximos(errSinPapel)
	r, _ := e.encolar(pngCartel(t, 40, 0), 1, id, ver)
	if err := e.svc.DescartarCartel(e.ctx, r.Cartel.ID); err != nil {
		t.Fatal(err)
	}
	quiere(t, e.svc.DescartarCartel(e.ctx, r.Cartel.ID), "cartel_no_pendiente", "Ese cartel ya no está en la cola.")
	quiere(t, e.svc.DescartarCartel(e.ctx, 9999), "no_existe", "Ese cartel no existe.")
	_, err := e.svc.ReintentarCartel(e.ctx, r.Cartel.ID)
	quiere(t, err, "cartel_no_pendiente", "Ese cartel ya no está en la cola.")
	desc, _ := e.svc.ListarCarteles(e.ctx, "DESCARTADA")
	pend, _ := e.svc.ListarCarteles(e.ctx, "")
	if len(desc) != 1 || desc[0].Estado != "DESCARTADA" || len(pend) != 0 {
		t.Errorf("descartadas = %d, pendientes = %d", len(desc), len(pend))
	}
	if imp.Intentos() != 1 {
		t.Errorf("descartar no imprime: intentos = %d", imp.Intentos())
	}
}

func TestColaCartel_ColaLlena20(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	for i := 0; i < 20; i++ {
		imp.FallarProximos(errSinPapel)
		if _, err := e.encolar(pngCartel(t, 20, i), 1, id, ver); err != nil {
			t.Fatalf("cartel %d: %v", i+1, err)
		}
	}
	_, err := e.encolar(pngCartel(t, 20, 99), 1, id, ver)
	quiere(t, err, "cola_llena", "Hay 20 carteles en la cola. Imprimí o descartá alguno.")
	if imp.Intentos() != 20 || e.contar("SELECT count(*) FROM cola_cartel") != 20 {
		t.Errorf("la 21.ª no se guarda ni imprime: intentos = %d", imp.Intentos())
	}
	// Descartar una libera lugar.
	pend, _ := e.svc.ListarCarteles(e.ctx, "PENDIENTE")
	if len(pend) != 20 || pend[0].ID > pend[19].ID {
		t.Fatalf("pendientes = %d, por orden de alta", len(pend))
	}
	if err := e.svc.DescartarCartel(e.ctx, pend[0].ID); err != nil {
		t.Fatal(err)
	}
	if r, err := e.encolar(pngCartel(t, 20, 99), 1, id, ver); err != nil || r.Cartel.Estado != "IMPRESA" {
		t.Errorf("tras descartar una: %v %+v", err, r.Cartel)
	}
}

func TestColaCartel_ImagenVaciadaAlCerrar(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	imp.FallarProximos(errSinPapel, errSinPapel)
	a, _ := e.encolar(pngCartel(t, 30, 0), 1, id, ver)
	b, _ := e.encolar(pngCartel(t, 30, 1), 1, id, ver)
	if e.imagenesGuardadas() != 2 {
		t.Fatalf("imágenes = %d; quiero 2", e.imagenesGuardadas())
	}
	if _, err := e.svc.ReintentarCartel(e.ctx, a.Cartel.ID); err != nil {
		t.Fatal(err)
	}
	if e.imagenesGuardadas() != 1 {
		t.Errorf("al imprimirse se vacía la imagen: %d", e.imagenesGuardadas())
	}
	if err := e.svc.DescartarCartel(e.ctx, b.Cartel.ID); err != nil {
		t.Fatal(err)
	}
	if e.imagenesGuardadas() != 0 {
		t.Errorf("al descartarse se vacía la imagen: %d", e.imagenesGuardadas())
	}
}

func TestColaCartel_MismaHuellaMismasCopias(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	png := pngCartel(t, 30, 0)
	imp.FallarProximos(errSinPapel)
	a, _ := e.encolar(png, 2, id, ver)
	b, err := e.encolar(png, 2, id, ver)
	if err != nil {
		t.Fatal(err)
	}
	if b.Creado || b.Cartel.ID != a.Cartel.ID || b.Cartel.Estado != "PENDIENTE" || imp.Intentos() != 1 {
		t.Errorf("repetido = %+v creado=%v intentos=%d; quiero el mismo sin imprimir", b.Cartel, b.Creado, imp.Intentos())
	}
	if e.contar("SELECT count(*) FROM cola_cartel") != 1 {
		t.Error("no se duplica la fila")
	}
}

func TestColaCartel_MismaHuellaOtrasCopias409(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	png := pngCartel(t, 30, 0)
	imp.FallarProximos(errSinPapel)
	_, _ = e.encolar(png, 2, id, ver)
	_, err := e.encolar(png, 3, id, ver)
	quiere(t, err, "cartel_en_cola", "Ese cartel ya está en la cola.")
}

func TestColaCartel_DobleClicImpresaMenos10s(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	png := pngCartel(t, 30, 0)
	a, _ := e.encolar(png, 1, id, ver)
	e.reloj.Avanzar(9 * time.Second)
	b, err := e.encolar(png, 1, id, ver)
	if err != nil {
		t.Fatal(err)
	}
	if b.Creado || b.Cartel.ID != a.Cartel.ID || len(imp.Envios()) != 1 {
		t.Errorf("doble clic: creado=%v envíos=%d; quiero la misma sin reimprimir", b.Creado, len(imp.Envios()))
	}
	e.reloj.Avanzar(time.Second) // 10 s justos: ya no es doble clic, es una reimpresión pedida
	c, err := e.encolar(png, 1, id, ver)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Creado || c.Cartel.ID == a.Cartel.ID || len(imp.Envios()) != 2 {
		t.Errorf("a los 11 s: creado=%v envíos=%d; quiero una nueva", c.Creado, len(imp.Envios()))
	}
}

func TestColaCartel_PuedeHaberSalido(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	imp.FallarProximos(errSinPapel)
	a, _ := e.encolar(pngCartel(t, 30, 0), 1, id, ver)
	if !a.Cartel.PuedeHaberSalido {
		t.Error("falló después de anotar el intento: puede haber salido")
	}
	// Una fila PENDIENTE sin intento no pudo haber salido.
	repo := ofsqlite.NuevoRepositorio(e.base)
	var filaID int64
	err := e.base.EnTransaccion(e.ctx, func(tx db.Ejecutor) error {
		var err error
		filaID, err = repo.InsertarCartel(e.ctx, tx, servicio.NuevaFilaCartel{OfertaID: &id, Version: ver, Descripcion: "x", Copias: 1,
			AltoPx: 10, Huella: strings.Repeat("a", 64), Imagen: []byte{1}}, e.reloj.Ahora())
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	lista, _ := e.svc.ListarCarteles(e.ctx, "PENDIENTE")
	if len(lista) != 2 {
		t.Fatalf("pendientes = %d", len(lista))
	}
	for _, c := range lista {
		if c.PuedeHaberSalido != (c.ID != filaID) {
			t.Errorf("cartel %d: puede_haber_salido = %v", c.ID, c.PuedeHaberSalido)
		}
	}
}

func TestColaCartel_VersionVieja409(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, _ := e.ofertaCartel()
	_, err := e.encolar(pngCartel(t, 30, 0), 1, id, "0123456789abcdef")
	quiere(t, err, "cartel_desactualizado", "La oferta cambió. Armá el cartel de nuevo.")
	_, err = e.encolar(pngCartel(t, 30, 0), 1, id, "")
	quiere(t, err, "datos_invalidos", "Falta la versión del cartel.")
	if imp.Intentos() != 0 || e.contar("SELECT count(*) FROM cola_cartel") != 0 {
		t.Error("una versión vieja no encola ni imprime")
	}
	// Sin oferta: se compara contra la versión de la lista de vigentes.
	_, err = e.svc.EncolarEImprimir(e.ctx, pngCartel(t, 30, 0), 1, nil, "0123456789abcdef")
	quiere(t, err, "cartel_desactualizado", "La oferta cambió. Armá el cartel de nuevo.")
	lote, err := e.svc.CartelesVigentes(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.svc.EncolarEImprimir(e.ctx, pngCartel(t, 30, 0), 1, nil, lote.Version)
	if err != nil {
		t.Fatal(err)
	}
	if r.Cartel.OfertaID != nil || r.Cartel.Descripcion != "Lista de ofertas" || r.Cartel.Estado != "IMPRESA" {
		t.Errorf("lista = %+v", r.Cartel)
	}
	// Oferta que no existe.
	n := int64(9999)
	_, err = e.svc.EncolarEImprimir(e.ctx, pngCartel(t, 30, 0), 1, &n, ver0)
	quiere(t, err, "no_existe", "Esa oferta no existe.")
}

const ver0 = "0123456789abcdef"

func TestColaCartel_ReintentoDesactualizado409(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	imp.FallarProximos(errSinPapel)
	r, _ := e.encolar(pngCartel(t, 30, 0), 1, id, ver)
	// El Dueño cambia el precio de la oferta: el cartel guardado ya miente.
	p := e.precioUno("Pan a precio", e.pan, 93000, inicio.Add(-time.Hour), inicio.Add(48*time.Hour))
	if _, err := e.svc.Modificar(e.ctx, id, p); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
	_, err := e.svc.ReintentarCartel(e.ctx, r.Cartel.ID)
	quiere(t, err, "cartel_desactualizado", "La oferta cambió. Armá el cartel de nuevo.")
	if imp.Intentos() != 1 {
		t.Errorf("no imprime lo desactualizado: intentos = %d", imp.Intentos())
	}
	if pend, _ := e.svc.ListarCarteles(e.ctx, "PENDIENTE"); len(pend) != 1 {
		t.Error("sigue PENDIENTE: solo se puede descartar")
	}
	if err := e.svc.DescartarCartel(e.ctx, r.Cartel.ID); err != nil {
		t.Errorf("descartar un desactualizado: %v", err)
	}
}

func TestColaCartel_OfertaNoImprimible409(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	const msj = "Esa oferta no está activa o ya venció."
	id, ver := e.ofertaCartel()
	// Borrador.
	b := e.precioUno("Borrador", e.yogur, 150000, inicio.Add(-time.Hour), inicio.Add(48*time.Hour))
	b.Estado = servicio.EstadoBorrador
	ob := e.crear(b)
	_, err := e.encolar(pngCartel(t, 30, 0), 1, ob.ID, e.version(ob.ID))
	quiere(t, err, "oferta_no_imprimible", msj)
	// Vencida por el reloj.
	e.reloj.Avanzar(49 * time.Hour)
	_, err = e.encolar(pngCartel(t, 30, 0), 1, id, ver)
	quiere(t, err, "oferta_no_imprimible", msj)
	// Finalizada.
	e2 := nuevoEntorno(t)
	imp2 := e2.conCarteles()
	id2, ver2 := e2.ofertaCartel()
	if _, err := e2.svc.Finalizar(e2.ctx, id2); err != nil {
		t.Fatal(err)
	}
	_, err = e2.encolar(pngCartel(t, 30, 0), 1, id2, ver2)
	quiere(t, err, "oferta_no_imprimible", msj)
	if imp.Intentos() != 0 || imp2.Intentos() != 0 {
		t.Error("lo no imprimible no llega a la impresora")
	}
	// Reintento de un cartel en cola cuya oferta venció: oferta_no_imprimible (contrato), sin imprimir.
	e3 := nuevoEntorno(t)
	imp3 := e3.conCarteles()
	id3, ver3 := e3.ofertaCartel()
	imp3.FallarProximos(errSinPapel)
	r3, _ := e3.encolar(pngCartel(t, 30, 0), 1, id3, ver3)
	e3.reloj.Avanzar(49 * time.Hour)
	_, err = e3.svc.ReintentarCartel(e3.ctx, r3.Cartel.ID)
	quiere(t, err, "oferta_no_imprimible", msj)
	if imp3.Intentos() != 1 {
		t.Errorf("el reintento de una vencida no imprime: intentos = %d", imp3.Intentos())
	}
}

func TestColaCartel_DesdeFuturoImprime(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	o := e.crear(e.precioUno("Mañana", e.pan, 95000, inicio.Add(3*time.Hour), inicio.Add(48*time.Hour)))
	r, err := e.encolar(pngCartel(t, 30, 0), 1, o.ID, e.version(o.ID))
	if err != nil {
		t.Fatal(err)
	}
	if r.Cartel.Estado != "IMPRESA" || len(imp.Envios()) != 1 {
		t.Errorf("una oferta que empieza más tarde se imprime: %+v", r.Cartel)
	}
}

func TestColaCartel_ValidaLaImagenYLasCopias(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	ancha := image.NewGray(image.Rect(0, 0, 100, 10))
	var b bytes.Buffer
	_ = png.Encode(&b, ancha)
	casos := []struct {
		nombre string
		png    []byte
		copias int
		codigo string
		msj    string
	}{
		{"cero copias", pngCartel(t, 30, 0), 0, "datos_invalidos", "Las copias van de 1 a 10."},
		{"once copias", pngCartel(t, 30, 0), 11, "datos_invalidos", "Las copias van de 1 a 10."},
		{"no es PNG", []byte("hola"), 1, "imagen_invalida", "La imagen no es un PNG válido."},
		{"ancho", b.Bytes(), 1, "imagen_invalida", "El cartel para la Epson tiene que medir 576 puntos de ancho."},
		{"muy largo", pngCartel(t, 4001, 0), 1, "imagen_invalida", "El cartel es demasiado largo."},
		{"pesa mucho", make([]byte, 1<<20+1), 1, "imagen_muy_grande", "La imagen pesa demasiado."},
	}
	for _, c := range casos {
		_, err := e.encolar(c.png, c.copias, id, ver)
		if err == nil {
			t.Errorf("%s: quiero error", c.nombre)
			continue
		}
		quiere(t, err, c.codigo, c.msj)
	}
	if imp.Intentos() != 0 || e.contar("SELECT count(*) FROM cola_cartel") != 0 {
		t.Error("nada de eso se encola")
	}
	if _, err := e.svc.ListarCarteles(e.ctx, "OTRA"); err == nil {
		t.Error("estado inválido")
	} else {
		quiere(t, err, "datos_invalidos", "Ese estado de cartel no existe.")
	}
}
