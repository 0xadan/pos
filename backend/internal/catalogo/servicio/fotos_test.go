// RF-56 (fotos de productos), plan T-PC5-04 (C1, C4): servicio del catálogo.
// Guardar una foto escribe el archivo `p<id>-<hash>.<jpg|png>` en disco y
// después apunta producto.foto_path; NUNCA se borra un archivo (ni al
// reemplazar, ni al quitar, ni si falla la transacción). SQLite y fotos en
// t.TempDir().
//
// Firmas que fija esta prueba (paquete servicio):
//
//	type ArchivosFoto interface {
//		Escribir(ctx context.Context, nombre string, datos []byte) error
//		Leer(ctx context.Context, nombre string) ([]byte, error) // inexistente: fs.ErrNotExist
//	}
//	func (s *Servicio) FijarArchivosFoto(a ArchivosFoto)
//	type FotoGuardada struct { Nombre, Formato string; Ancho, Alto int } // Nombre = foto_path
//	type FotoLeida   struct { Nombre, Formato string; Bytes []byte }
//	func (s *Servicio) GuardarFoto(ctx, productoID int64, datos []byte) (FotoGuardada, error)
//	func (s *Servicio) QuitarFoto(ctx, productoID int64) error
//	func (s *Servicio) LeerFoto(ctx, productoID int64) (FotoLeida, error)
//	func (s *Servicio) ReemplazarFotoSi(ctx, productoID int64, anterior string, png []byte) (FotoGuardada, error)
//	var ErrSinFoto, ErrFotoCambio, ErrFotoNoGuardada error
//	Producto.FotoPath *string
//
// Errores de la validación: *dominio.Error foto_invalida|foto_dimensiones|foto_muy_grande.
package servicio_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"pos/backend/internal/catalogo/adaptadores/fotos"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
)

func imgPNG(t *testing.T, w, h int, c color.NRGBA) []byte {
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

func imgJPEG(t *testing.T, w, h int, c color.NRGBA) []byte {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			im.SetNRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, im, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

var (
	rojoFoto = color.NRGBA{200, 30, 30, 255}
	azulFoto = color.NRGBA{30, 30, 200, 255}
)

type entornoFotos struct {
	*entorno
	dir string
}

// armarFotos arma el catálogo con el adaptador de disco real sobre una carpeta temporal.
func armarFotos(t *testing.T) *entornoFotos {
	t.Helper()
	e := nuevoEntorno(t, true)
	dir := filepath.Join(t.TempDir(), "fotos")
	e.svc.FijarArchivosFoto(fotos.Nuevo(dir))
	return &entornoFotos{entorno: e, dir: dir}
}

func (e *entornoFotos) archivos() []string {
	e.t.Helper()
	es, err := os.ReadDir(e.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		e.t.Fatal(err)
	}
	var ns []string
	for _, x := range es {
		ns = append(ns, x.Name())
	}
	sort.Strings(ns)
	return ns
}

func (e *entornoFotos) fotoPath(id int64) *string {
	e.t.Helper()
	p, err := e.svc.Producto(conCaja(e.t), id)
	if err != nil {
		e.t.Fatal(err)
	}
	return p.FotoPath
}

func (e *entornoFotos) guardar(id int64, datos []byte) servicio.FotoGuardada {
	e.t.Helper()
	g, err := e.svc.GuardarFoto(conCaja(e.t), id, datos)
	if err != nil {
		e.t.Fatalf("GuardarFoto: %v", err)
	}
	return g
}

// RF-56: guardar escribe el archivo con el nombre del servidor y apunta foto_path.
func TestGuardarFoto_RF56(t *testing.T) {
	e := armarFotos(t)
	p := e.crear(e.jamon())
	if p.FotoPath != nil {
		t.Fatalf("producto nuevo con foto_path %v; quiero nil", *p.FotoPath)
	}

	entrada := imgJPEG(t, 640, 480, rojoFoto) // «desde webcam»
	g := e.guardar(p.ID, entrada)
	if g.Formato != "jpeg" || g.Ancho != 640 || g.Alto != 480 {
		t.Errorf("FotoGuardada = %+v; quiero jpeg 640x480", g)
	}
	validada, err := dominio.ValidarFoto(entrada)
	if err != nil {
		t.Fatal(err)
	}
	quiero := dominio.NombreFoto(p.ID, validada.Bytes, validada.Formato)
	if g.Nombre != quiero {
		t.Errorf("Nombre = %q; quiero %q (p<id>-<hash>.jpg)", g.Nombre, quiero)
	}
	if fp := e.fotoPath(p.ID); fp == nil || *fp != quiero {
		t.Errorf("foto_path = %v; quiero %q", fp, quiero)
	}
	if got := e.archivos(); len(got) != 1 || got[0] != quiero {
		t.Errorf("archivos = %v; quiero [%s]", got, quiero)
	}
	if b, err := os.ReadFile(filepath.Join(e.dir, quiero)); err != nil || !bytes.Equal(b, validada.Bytes) {
		t.Errorf("el archivo no tiene los bytes validados (err %v)", err)
	}

	// LeerFoto devuelve lo guardado.
	l, err := e.svc.LeerFoto(conCaja(t), p.ID)
	if err != nil || l.Nombre != quiero || l.Formato != "jpeg" || !bytes.Equal(l.Bytes, validada.Bytes) {
		t.Errorf("LeerFoto = %+v, %v", l, err)
	}

	// Un PNG («desde archivo») reemplaza y el formato cambia.
	g2 := e.guardar(p.ID, imgPNG(t, 30, 20, azulFoto))
	if g2.Formato != "png" || g2.Ancho != 30 || g2.Alto != 20 {
		t.Errorf("segunda foto = %+v; quiero png 30x20", g2)
	}
	if fp := e.fotoPath(p.ID); fp == nil || *fp != g2.Nombre {
		t.Errorf("foto_path = %v; quiero %q", fp, g2.Nombre)
	}
}

// RF-56: errores de la validación, producto inexistente y sin archivos configurados.
func TestGuardarFoto_Errores(t *testing.T) {
	e := armarFotos(t)
	p := e.crear(e.jamon())
	ctx := conCaja(t)

	_, err := e.svc.GuardarFoto(ctx, p.ID, []byte("no soy una imagen"))
	quiereCodigo(t, err, dominio.CodigoFotoInvalida)
	_, err = e.svc.GuardarFoto(ctx, p.ID, nil)
	quiereCodigo(t, err, dominio.CodigoFotoInvalida)
	_, err = e.svc.GuardarFoto(ctx, p.ID, append(imgPNG(t, 2, 2, rojoFoto), make([]byte, dominio.MaxBytesFoto)...))
	quiereCodigo(t, err, dominio.CodigoFotoMuyGrande)
	_, err = e.svc.GuardarFoto(ctx, 99999, imgPNG(t, 4, 4, rojoFoto))
	if !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("GuardarFoto de un producto inexistente = %v; quiero ErrNoExiste", err)
	}
	if got := e.archivos(); len(got) != 0 {
		t.Errorf("los pedidos rechazados dejaron archivos: %v", got)
	}
	if e.fotoPath(p.ID) != nil {
		t.Error("un pedido rechazado cambió foto_path")
	}
}

// RF-56: si el disco falla, ErrFotoNoGuardada y foto_path no cambia.
type discoRoto struct{}

func (discoRoto) Escribir(context.Context, string, []byte) error { return errors.New("disco lleno") }
func (discoRoto) Leer(context.Context, string) ([]byte, error)   { return nil, errors.New("disco roto") }

func TestGuardarFoto_DiscoFalla(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.svc.FijarArchivosFoto(discoRoto{})
	p := e.crear(e.jamon())
	_, err := e.svc.GuardarFoto(conCaja(t), p.ID, imgPNG(t, 4, 4, rojoFoto))
	if !errors.Is(err, servicio.ErrFotoNoGuardada) {
		t.Fatalf("GuardarFoto con el disco roto = %v; quiero ErrFotoNoGuardada", err)
	}
	if got, _ := e.svc.Producto(conCaja(t), p.ID); got.FotoPath != nil {
		t.Errorf("foto_path = %v; quiero nil", *got.FotoPath)
	}
}

// RF-56 C1 (plan: TestGuardarFotoNoBorraAnterior): reemplazar la foto deja
// el archivo anterior en disco; foto_path apunta al nuevo.
func TestGuardarFotoNoBorraAnterior(t *testing.T) {
	e := armarFotos(t)
	p := e.crear(e.jamon())
	a := e.guardar(p.ID, imgPNG(t, 10, 10, rojoFoto))
	b := e.guardar(p.ID, imgPNG(t, 10, 10, azulFoto))
	if a.Nombre == b.Nombre {
		t.Fatalf("dos fotos distintas con el mismo nombre %q", a.Nombre)
	}
	if got := e.archivos(); len(got) != 2 {
		t.Errorf("archivos = %v; quiero los dos (C1: no se borra nada)", got)
	}
	if fp := e.fotoPath(p.ID); fp == nil || *fp != b.Nombre {
		t.Errorf("foto_path = %v; quiero %q", fp, b.Nombre)
	}
	// Volver a subir la primera: el nombre es el mismo, nada se duplica ni se borra.
	c := e.guardar(p.ID, imgPNG(t, 10, 10, rojoFoto))
	if c.Nombre != a.Nombre {
		t.Errorf("misma foto, nombre %q; quiero %q", c.Nombre, a.Nombre)
	}
	if got := e.archivos(); len(got) != 2 {
		t.Errorf("archivos = %v; quiero 2", got)
	}
}

// RF-56 C1 (plan: TestMismaFotoTxFallidaConservaVigente): re-subir la misma
// foto vigente con la transacción fallida NO borra el archivo vigente.
func TestMismaFotoTxFallidaConservaVigente(t *testing.T) {
	e := armarFotos(t)
	p := e.crear(e.jamon())
	entrada := imgPNG(t, 12, 8, rojoFoto)
	vigente := e.guardar(p.ID, entrada)

	// La transacción falla: un trigger aborta todo cambio de foto_path.
	if _, err := e.base.Escritor().ExecContext(t.Context(), `CREATE TRIGGER rompe_foto BEFORE UPDATE OF foto_path ON producto
		BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.GuardarFoto(conCaja(t), p.ID, entrada); err == nil {
		t.Fatal("GuardarFoto con la transacción fallida = nil; quiero error")
	}
	if fp := e.fotoPath(p.ID); fp == nil || *fp != vigente.Nombre {
		t.Errorf("foto_path = %v; quiero la vigente %q", fp, vigente.Nombre)
	}
	if got := e.archivos(); len(got) != 1 || got[0] != vigente.Nombre {
		t.Errorf("archivos = %v; quiero que siga %s", got, vigente.Nombre)
	}
	if l, err := e.svc.LeerFoto(conCaja(t), p.ID); err != nil || l.Nombre != vigente.Nombre || len(l.Bytes) == 0 {
		t.Errorf("LeerFoto después del fallo = %+v, %v", l, err)
	}

	// Con otra foto y la transacción fallida: queda un huérfano (aceptado) y la vigente intacta.
	if _, err := e.svc.GuardarFoto(conCaja(t), p.ID, imgPNG(t, 12, 8, azulFoto)); err == nil {
		t.Fatal("GuardarFoto distinta con la transacción fallida = nil; quiero error")
	}
	if fp := e.fotoPath(p.ID); fp == nil || *fp != vigente.Nombre {
		t.Errorf("foto_path = %v; quiero la vigente %q", fp, vigente.Nombre)
	}
	if _, err := os.Stat(filepath.Join(e.dir, vigente.Nombre)); err != nil {
		t.Errorf("la foto vigente ya no está en disco: %v", err)
	}
}

// RF-56 C1: quitar pone NULL, el archivo queda y es idempotente.
func TestQuitarFotoIdempotente(t *testing.T) {
	e := armarFotos(t)
	p := e.crear(e.jamon())
	ctx := conCaja(t)

	if err := e.svc.QuitarFoto(ctx, p.ID); err != nil { // sin foto
		t.Errorf("QuitarFoto sin foto = %v; quiero nil (idempotente)", err)
	}
	g := e.guardar(p.ID, imgPNG(t, 10, 10, rojoFoto))
	if err := e.svc.QuitarFoto(ctx, p.ID); err != nil {
		t.Fatalf("QuitarFoto: %v", err)
	}
	if e.fotoPath(p.ID) != nil {
		t.Error("foto_path no quedó en NULL")
	}
	if got := e.archivos(); len(got) != 1 || got[0] != g.Nombre {
		t.Errorf("archivos = %v; quiero que el archivo siga en disco", got)
	}
	if err := e.svc.QuitarFoto(ctx, p.ID); err != nil {
		t.Errorf("QuitarFoto otra vez = %v; quiero nil", err)
	}
	if err := e.svc.QuitarFoto(ctx, 99999); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("QuitarFoto de un producto inexistente = %v; quiero ErrNoExiste", err)
	}
	// Volver a subir la misma foto recupera el archivo sin duplicarlo.
	if g2 := e.guardar(p.ID, imgPNG(t, 10, 10, rojoFoto)); g2.Nombre != g.Nombre {
		t.Errorf("nombre %q; quiero %q", g2.Nombre, g.Nombre)
	}
	if got := e.archivos(); len(got) != 1 {
		t.Errorf("archivos = %v; quiero 1", got)
	}
}

// RF-56: sin foto o con el archivo faltante (backup restaurado), LeerFoto da ErrSinFoto.
func TestLeerFotoSinFoto(t *testing.T) {
	e := armarFotos(t)
	p := e.crear(e.jamon())
	ctx := conCaja(t)
	if _, err := e.svc.LeerFoto(ctx, p.ID); !errors.Is(err, servicio.ErrSinFoto) {
		t.Errorf("LeerFoto sin foto = %v; quiero ErrSinFoto", err)
	}
	if _, err := e.svc.LeerFoto(ctx, 99999); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("LeerFoto inexistente = %v; quiero ErrNoExiste", err)
	}
	g := e.guardar(p.ID, imgPNG(t, 10, 10, rojoFoto))
	if err := os.Remove(filepath.Join(e.dir, g.Nombre)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.LeerFoto(ctx, p.ID); !errors.Is(err, servicio.ErrSinFoto) {
		t.Errorf("LeerFoto con el archivo faltante = %v; quiero ErrSinFoto", err)
	}
	// Quitar y subir de nuevo siguen andando.
	if err := e.svc.QuitarFoto(ctx, p.ID); err != nil {
		t.Errorf("QuitarFoto con el archivo faltante = %v", err)
	}
}

// RF-56 H9: el PUT del producto no toca la foto.
func TestModificarProductoNoTocaFoto(t *testing.T) {
	e := armarFotos(t)
	p := e.crear(e.jamon())
	g := e.guardar(p.ID, imgPNG(t, 10, 10, rojoFoto))
	d := datosDe(p)
	d.Nombre = "Jamón cocido natural"
	m, err := e.svc.ModificarProducto(conCaja(t), p.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	if m.FotoPath == nil || *m.FotoPath != g.Nombre {
		t.Errorf("después del PUT foto_path = %v; quiero %q", m.FotoPath, g.Nombre)
	}
	if fp := e.fotoPath(p.ID); fp == nil || *fp != g.Nombre {
		t.Errorf("foto_path = %v; quiero %q", fp, g.Nombre)
	}
}

// RF-56 H4: ReemplazarFotoSi guarda solo si la foto vigente sigue siendo la esperada (CAS).
func TestReemplazarFotoSi(t *testing.T) {
	e := armarFotos(t)
	p := e.crear(e.jamon())
	ctx := conCaja(t)
	a := e.guardar(p.ID, imgPNG(t, 10, 10, rojoFoto))
	sinFondo := imgPNG(t, 10, 10, color.NRGBA{0, 0, 0, 0})

	g, err := e.svc.ReemplazarFotoSi(ctx, p.ID, a.Nombre, sinFondo)
	if err != nil {
		t.Fatalf("ReemplazarFotoSi con la vigente esperada: %v", err)
	}
	if g.Formato != "png" || g.Nombre == a.Nombre {
		t.Errorf("resultado = %+v; quiero un PNG con otro nombre", g)
	}
	if fp := e.fotoPath(p.ID); fp == nil || *fp != g.Nombre {
		t.Errorf("foto_path = %v; quiero %q", fp, g.Nombre)
	}
	if got := e.archivos(); len(got) != 2 {
		t.Errorf("archivos = %v; quiero la original y la nueva (C1)", got)
	}

	// Otra subida cambió la foto: «anterior» ya no coincide → ErrFotoCambio y no se escribe.
	b := e.guardar(p.ID, imgPNG(t, 10, 10, azulFoto))
	otro := imgPNG(t, 10, 10, color.NRGBA{9, 9, 9, 0})
	if _, err := e.svc.ReemplazarFotoSi(ctx, p.ID, g.Nombre, otro); !errors.Is(err, servicio.ErrFotoCambio) {
		t.Errorf("ReemplazarFotoSi desactualizado = %v; quiero ErrFotoCambio", err)
	}
	if fp := e.fotoPath(p.ID); fp == nil || *fp != b.Nombre {
		t.Errorf("foto_path = %v; quiero que siga %q", fp, b.Nombre)
	}
	for _, n := range []string{a.Nombre, g.Nombre, b.Nombre} { // un huérfano del intento rechazado se acepta (C1)
		if _, err := os.Stat(filepath.Join(e.dir, n)); err != nil {
			t.Errorf("falta %s en disco: %v", n, err)
		}
	}

	// Sin foto vigente, «anterior» vacío no coincide con nada que se pueda reemplazar.
	if err := e.svc.QuitarFoto(ctx, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ReemplazarFotoSi(ctx, p.ID, b.Nombre, sinFondo); !errors.Is(err, servicio.ErrFotoCambio) {
		t.Errorf("ReemplazarFotoSi con la foto ya quitada = %v; quiero ErrFotoCambio", err)
	}
	if e.fotoPath(p.ID) != nil {
		t.Error("ReemplazarFotoSi resucitó una foto quitada")
	}
	if _, err := e.svc.ReemplazarFotoSi(ctx, 99999, b.Nombre, sinFondo); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("ReemplazarFotoSi de un producto inexistente = %v; quiero ErrNoExiste", err)
	}
	// El PNG que no se puede leer se rechaza con el error de validación.
	if _, err := e.svc.ReemplazarFotoSi(ctx, p.ID, "", []byte("basura")); err == nil {
		t.Error("ReemplazarFotoSi con basura = nil; quiero error")
	}
}

// RF-56, RF-12, D41: después de quitar el fondo se vuelve a la foto anterior: el mismo archivo, con su atribución.
func TestVolverAFotoAnterior_RF56(t *testing.T) {
	e := armarFotos(t)
	p := e.crear(e.jamon())
	ctx := conCaja(t)
	a := e.guardar(p.ID, imgJPEG(t, 12, 10, rojoFoto))
	atrib := []byte(`{"fuente":"openfoodfacts","licencia":"CC BY-SA 3.0","enlace":""}`)
	if err := fotos.Nuevo(e.dir).EscribirAtribucion(ctx, a.Nombre, atrib); err != nil {
		t.Fatal(err)
	}
	g, err := e.svc.ReemplazarFotoSi(ctx, p.ID, a.Nombre, imgPNG(t, 12, 10, color.NRGBA{0, 0, 0, 0}))
	if err != nil {
		t.Fatal(err)
	}
	hash := dominio.HashFoto

	v, err := e.svc.VolverAFoto(ctx, p.ID, hash(g.Nombre), hash(a.Nombre))
	if err != nil || v != a {
		t.Fatalf("VolverAFoto = %+v, %v; quiero %+v", v, err, a)
	}
	if fp := e.fotoPath(p.ID); fp == nil || *fp != a.Nombre {
		t.Errorf("foto_path = %v; quiero %q", fp, a.Nombre)
	}
	if at, err := e.svc.AtribucionFoto(ctx, p.ID); err != nil || at == nil || at.Licencia != "CC BY-SA 3.0" {
		t.Errorf("atribución = %+v, %v; quiero la de la foto anterior", at, err)
	}

	// La vigente ya no es la que se vio: no se pisa.
	if _, err := e.svc.VolverAFoto(ctx, p.ID, hash(g.Nombre), hash(a.Nombre)); !errors.Is(err, servicio.ErrFotoCambio) {
		t.Errorf("con otra vigente = %v; quiero ErrFotoCambio", err)
	}
	for _, h := range []string{"", "0123456789abcdef", "../../../etc/pas"} { // no hay archivo con ese nombre
		if _, err := e.svc.VolverAFoto(ctx, p.ID, hash(a.Nombre), h); !errors.Is(err, servicio.ErrSinFoto) {
			t.Errorf("anterior %q = %v; quiero ErrSinFoto", h, err)
		}
	}
}
