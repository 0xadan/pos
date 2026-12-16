// RF-56 (quitar el fondo de la foto con IA), plan T-PC5-04 (C2, C3, C4, C5,
// H4, H8): QuitarFondo(ctx, productoID) del servicio de compras_ia. Orden:
// flag → clave → foto → LLM (plazo 45 s, sin heredar la cancelación del
// cliente) → validar la salida → ReemplazarFotoSi. Cualquier error deja la
// foto original intacta. SQLite y fotos en t.TempDir(), LLM falso y el
// catálogo real detrás del puente.
//
// Firmas que fija esta prueba:
//
//	servicio.Deps suma Fotos servicio.FotosCatalogo
//	type FotosCatalogo interface {
//		FotoActual(ctx, productoID int64) (FotoActual, error)
//		ReemplazarFotoSi(ctx, productoID int64, anterior string, png []byte) (FotoGuardada, error)
//	}
//	type FotoActual   struct { Nombre, Formato string; Bytes []byte }       // Formato "jpeg"|"png"
//	type FotoGuardada struct { Nombre, Formato string; Ancho, Alto int }
//	func (s *Servicio) QuitarFondo(ctx, productoID int64) (FotoGuardada, error)
//	const PlazoQuitarFondo = 45 * time.Second
//	dominio.ErrSinFoto, ErrFotoCambio, ErrQuitandoFondo, ErrYaSinFondo, ErrProductoNoExiste
//	lectorcat.NuevoFotos(svc *catservicio.Servicio) *Fotos   // implementa servicio.FotosCatalogo y traduce los errores del catálogo
package servicio_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	catfotos "pos/backend/internal/catalogo/adaptadores/fotos"
	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catservicio "pos/backend/internal/catalogo/servicio"
	lectorcat "pos/backend/internal/compras_ia/adaptadores/catalogo"
	"pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

type entornoFondo struct {
	*entorno
	cat *catservicio.Servicio
}

// nuevoEntornoFondo arma el servicio con el catálogo real y su carpeta de fotos temporal.
func nuevoEntornoFondo(t *testing.T, ajustar func(*servicio.Deps)) *entornoFondo {
	t.Helper()
	e := nuevoEntorno(t)
	cat := catservicio.Nuevo(e.base, catsqlite.NuevoRepositorio(e.base), e.reloj,
		auditoria.NuevoServicio(e.reloj, e.base, catservicio.Acciones()...))
	cat.FijarArchivosFoto(catfotos.Nuevo(filepath.Join(t.TempDir(), "fotos")))
	d := servicio.Deps{
		Base:         e.base,
		Reloj:        e.reloj,
		Auditoria:    auditoria.NuevoServicio(e.reloj, e.base, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...),
		Almacen:      sqlite.NuevoAlmacenClave(e.cifrador),
		Catalogo:     lectorcat.NuevoLector(cat),
		Fotos:        lectorcat.NuevoFotos(cat),
		LLM:          e.llm,
		Autorizador:  e.aut,
		Config:       servicio.ConfigPorDefecto(),
		IAHabilitada: true,
		DuenoID:      e.dueno,
		Logger:       slog.New(slog.NewTextHandler(e.log, &slog.HandlerOptions{Level: slog.LevelDebug})),
		UsosFondo:    sqlite.NuevoUsosFondo(e.base),
	}
	if ajustar != nil {
		ajustar(&d)
	}
	e.svc = servicio.Nuevo(d)
	return &entornoFondo{entorno: e, cat: cat}
}

func imagenConAlfa(t *testing.T, w, h int, transparente bool) []byte {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			a := uint8(255)
			if transparente && (x == 0 || y == 0) {
				a = 0
			}
			im.SetNRGBA(x, y, color.NRGBA{200, 120, 40, a})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func jpegDeFoto(t *testing.T, w, h int) []byte {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			im.SetNRGBA(x, y, color.NRGBA{uint8(x * 5), uint8(y * 5), 80, 255})
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, im, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// productoConFoto crea un producto de «General» y le sube la foto.
func (e *entornoFondo) productoConFoto(nombre string, foto []byte) (int64, catservicio.FotoGuardada) {
	e.t.Helper()
	id := e.producto(nombre, "", e.categoriaID("Almacén", "General"))
	g, err := e.cat.GuardarFoto(conCaja(e.t), id, foto)
	if err != nil {
		e.t.Fatalf("GuardarFoto: %v", err)
	}
	return id, g
}

func (e *entornoFondo) fotoPath(id int64) string {
	e.t.Helper()
	var p *string
	if err := e.base.Lector().QueryRowContext(e.t.Context(), "SELECT foto_path FROM producto WHERE id = ?", id).Scan(&p); err != nil {
		e.t.Fatal(err)
	}
	if p == nil {
		return ""
	}
	return *p
}

func (e *entornoFondo) llamadas() int { return len(e.llm.LlamadasFondo()) }

// RF-56: camino feliz. Manda la foto vigente y la clave al LLM y guarda el PNG
// transparente que vuelve como foto vigente.
func TestQuitarFondo_OK(t *testing.T) {
	e := nuevoEntornoFondo(t, nil)
	e.cargarClave()
	id, original := e.productoConFoto("Banana", jpegDeFoto(t, 40, 30))
	leida, err := e.cat.LeerFoto(conCaja(t), id)
	if err != nil {
		t.Fatal(err)
	}

	g, err := e.svc.QuitarFondo(conCaja(t), id)
	if err != nil {
		t.Fatalf("QuitarFondo = %v", err)
	}
	if g.Formato != "png" || g.Ancho != 40 || g.Alto != 30 || g.Nombre == "" || g.Nombre == original.Nombre {
		t.Errorf("FotoGuardada = %+v; quiero un PNG 40x30 con otro nombre que %q", g, original.Nombre)
	}
	ls := e.llm.LlamadasFondo()
	if len(ls) != 1 || ls[0].Clave != centinela || ls[0].Imagen.MimeType != "image/jpeg" || !bytes.Equal(ls[0].Imagen.Datos, leida.Bytes) {
		t.Fatalf("llamadas al LLM = %d; quiero 1 con la clave y la foto vigente (image/jpeg)", len(ls))
	}
	if got := e.fotoPath(id); got != g.Nombre {
		t.Errorf("foto_path = %q; quiero %q", got, g.Nombre)
	}
	nueva, err := e.cat.LeerFoto(conCaja(t), id)
	if err != nil || nueva.Formato != "png" {
		t.Fatalf("LeerFoto = %+v, %v", nueva, err)
	}
	im, err := png.Decode(bytes.NewReader(nueva.Bytes))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, a := im.At(0, 0).RGBA(); a != 0 {
		t.Error("la foto guardada no tiene el borde transparente del falso")
	}
	// La original sigue en disco (C1): se puede volver a subir sin perder nada.
	if _, err := e.cat.GuardarFoto(conCaja(t), id, jpegDeFoto(t, 40, 30)); err != nil {
		t.Fatalf("volver a subir la original: %v", err)
	}
	if got := e.fotoPath(id); got != original.Nombre {
		t.Errorf("foto_path = %q; quiero la original %q", got, original.Nombre)
	}
	// Una foto PNG opaca también se manda (mime image/png).
	id2, _ := e.productoConFoto("Manzana", imagenConAlfa(t, 20, 20, false))
	if _, err := e.svc.QuitarFondo(conCaja(t), id2); err != nil {
		t.Fatalf("QuitarFondo de PNG opaco = %v", err)
	}
	if ls := e.llm.LlamadasFondo(); len(ls) != 2 || ls[1].Imagen.MimeType != "image/png" {
		t.Errorf("segunda llamada = %+v; quiero mime image/png", ls)
	}
	e.sinFuga()
}

// RF-56 RNF-04: orden de validaciones y errores previos al LLM; nada cambia.
func TestQuitarFondo_ErroresPrevios(t *testing.T) {
	t.Run("IA apagada (ni mira la clave)", func(t *testing.T) {
		e := nuevoEntornoFondo(t, func(d *servicio.Deps) { d.IAHabilitada = false })
		id, g := e.productoConFoto("Banana", jpegDeFoto(t, 40, 30))
		if _, err := e.svc.QuitarFondo(conCaja(t), id); !errors.Is(err, dominio.ErrIADesactivada) {
			t.Fatalf("QuitarFondo = %v; quiero ErrIADesactivada", err)
		}
		if e.llamadas() != 0 || e.fotoPath(id) != g.Nombre {
			t.Error("con la IA apagada se llamó al LLM o cambió la foto")
		}
	})
	t.Run("sin clave", func(t *testing.T) {
		e := nuevoEntornoFondo(t, nil)
		id, g := e.productoConFoto("Banana", jpegDeFoto(t, 40, 30))
		if _, err := e.svc.QuitarFondo(conCaja(t), id); !errors.Is(err, dominio.ErrSinClave) {
			t.Fatalf("QuitarFondo = %v; quiero ErrSinClave", err)
		}
		if e.llamadas() != 0 || e.fotoPath(id) != g.Nombre {
			t.Error("sin clave se llamó al LLM o cambió la foto")
		}
	})
	t.Run("clave dañada", func(t *testing.T) {
		e := nuevoEntornoFondo(t, nil)
		e.cargarClave()
		id, g := e.productoConFoto("Banana", jpegDeFoto(t, 40, 30))
		v, err := e.cifrador.Cifrar([]byte(centinela), "otro.proposito")
		if err != nil {
			t.Fatal(err)
		}
		e.exec("UPDATE secreto SET valor_cifrado = ? WHERE proposito = ?", v, proposito)
		e.log.Reset()
		if _, err := e.svc.QuitarFondo(conCaja(t), id); !errors.Is(err, cifrado.ErrSecretoDanado) {
			t.Fatalf("QuitarFondo = %v; quiero ErrSecretoDanado", err)
		}
		if e.llamadas() != 0 || e.fotoPath(id) != g.Nombre {
			t.Error("con la clave dañada se llamó al LLM o cambió la foto")
		}
		e.sinFuga()
	})
	t.Run("sin foto", func(t *testing.T) {
		e := nuevoEntornoFondo(t, nil)
		e.cargarClave()
		id := e.producto("Banana", "", e.categoriaID("Almacén", "General"))
		if _, err := e.svc.QuitarFondo(conCaja(t), id); !errors.Is(err, dominio.ErrSinFoto) {
			t.Fatalf("QuitarFondo = %v; quiero ErrSinFoto", err)
		}
		if e.llamadas() != 0 {
			t.Error("sin foto se llamó al LLM")
		}
	})
	t.Run("archivo de la foto faltante", func(t *testing.T) {
		e := nuevoEntornoFondo(t, nil)
		e.cargarClave()
		id, _ := e.productoConFoto("Banana", jpegDeFoto(t, 40, 30))
		// Se simula un backup restaurado: la fila apunta a un archivo que no está.
		e.exec("UPDATE producto SET foto_path = 'p"+itoa(id)+"-0000000000000000.jpg' WHERE id = ?", id)
		if _, err := e.svc.QuitarFondo(conCaja(t), id); !errors.Is(err, dominio.ErrSinFoto) {
			t.Fatalf("QuitarFondo = %v; quiero ErrSinFoto", err)
		}
		if e.llamadas() != 0 {
			t.Error("con el archivo faltante se llamó al LLM")
		}
	})
	t.Run("producto inexistente", func(t *testing.T) {
		e := nuevoEntornoFondo(t, nil)
		e.cargarClave()
		if _, err := e.svc.QuitarFondo(conCaja(t), 99999); !errors.Is(err, dominio.ErrProductoNoExiste) {
			t.Fatalf("QuitarFondo = %v; quiero ErrProductoNoExiste", err)
		}
		if e.llamadas() != 0 {
			t.Error("se llamó al LLM")
		}
	})
}

func itoa(n int64) string {
	var d []byte
	for ; n > 0; n /= 10 {
		d = append([]byte{byte('0' + n%10)}, d...)
	}
	if len(d) == 0 {
		return "0"
	}
	return string(d)
}

// RF-56 H4: un error del LLM o una salida inválida deja la original, no
// reintenta y libera el candado (se puede volver a pedir).
func TestQuitarFondo_ErrorDelLLMDejaLaOriginal(t *testing.T) {
	alfaGrande := func() []byte {
		im := image.NewNRGBA(image.Rect(0, 0, 4097, 1))
		var b bytes.Buffer
		_ = png.Encode(&b, im) // todo transparente, pero de 4097 px de ancho
		return b.Bytes()
	}()
	casos := []struct {
		nombre string
		salida func() ([]byte, error)
		quiero error
	}{
		{"clave rechazada", func() ([]byte, error) { return nil, dominio.ErrLLMClaveRechazada }, dominio.ErrLLMClaveRechazada},
		{"no disponible", func() ([]byte, error) { return nil, dominio.ErrLLMNoDisponible }, dominio.ErrLLMNoDisponible},
		{"respuesta inválida del adaptador", func() ([]byte, error) { return nil, dominio.ErrLLMRespuestaInvalida }, dominio.ErrLLMRespuestaInvalida},
		{"salida sin transparencia", func() ([]byte, error) { return imagenConAlfa(t, 40, 30, false), nil }, dominio.ErrLLMRespuestaInvalida},
		{"salida que no es PNG", func() ([]byte, error) { return jpegDeFoto(t, 40, 30), nil }, dominio.ErrLLMRespuestaInvalida},
		{"salida vacía", func() ([]byte, error) { return nil, nil }, dominio.ErrLLMRespuestaInvalida},
		{"salida de 4097 px", func() ([]byte, error) { return alfaGrande, nil }, dominio.ErrLLMRespuestaInvalida},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoFondo(t, nil)
			e.cargarClave()
			id, original := e.productoConFoto("Banana", jpegDeFoto(t, 40, 30))
			e.llm.ResponderFondo = func(context.Context, registro.Secreto, dominio.ImagenEntrada) ([]byte, error) { return c.salida() }
			antes := e.foto()

			_, err := e.svc.QuitarFondo(conCaja(t), id)
			if !errors.Is(err, c.quiero) {
				t.Fatalf("QuitarFondo = %v; quiero %v", err, c.quiero)
			}
			if got := e.fotoPath(id); got != original.Nombre {
				t.Errorf("foto_path = %q; quiero la original %q", got, original.Nombre)
			}
			e.mismaFoto(antes)
			if n := e.llamadas(); n != 1 {
				t.Errorf("llamadas al LLM = %d; quiero 1 (sin reintentos)", n)
			}
			// El candado se soltó: un segundo pedido no da quitando_fondo.
			if _, err := e.svc.QuitarFondo(conCaja(t), id); errors.Is(err, dominio.ErrQuitandoFondo) {
				t.Error("después del error quedó el candado de «quitando_fondo»")
			}
			e.sinFuga()
		})
	}
}

// RF-56 H4: si otra subida cambió la foto mientras la IA trabajaba, no se pisa.
func TestQuitarFondo_FotoCambio(t *testing.T) {
	e := nuevoEntornoFondo(t, nil)
	e.cargarClave()
	id, _ := e.productoConFoto("Banana", jpegDeFoto(t, 40, 30))
	var nueva catservicio.FotoGuardada
	e.llm.ResponderFondo = func(context.Context, registro.Secreto, dominio.ImagenEntrada) ([]byte, error) {
		var err error
		nueva, err = e.cat.GuardarFoto(conCaja(t), id, imagenConAlfa(t, 25, 25, false)) // la subida concurrente
		if err != nil {
			t.Error(err)
		}
		return imagenConAlfa(t, 40, 30, true), nil
	}
	_, err := e.svc.QuitarFondo(conCaja(t), id)
	if !errors.Is(err, dominio.ErrFotoCambio) {
		t.Fatalf("QuitarFondo = %v; quiero ErrFotoCambio", err)
	}
	if got := e.fotoPath(id); got != nueva.Nombre || got == "" {
		t.Errorf("foto_path = %q; quiero la subida nueva %q (el PNG sin fondo se descarta)", got, nueva.Nombre)
	}
}

// RF-56 C2: una sola llamada en vuelo por producto; otro producto no se frena.
func TestQuitarFondo_QuitandoFondo(t *testing.T) {
	e := nuevoEntornoFondo(t, nil)
	e.cargarClave()
	id, original := e.productoConFoto("Banana", jpegDeFoto(t, 40, 30))
	otro, _ := e.productoConFoto("Manzana", jpegDeFoto(t, 20, 20))

	entro := make(chan struct{})
	liberar := make(chan struct{})
	var n atomic.Int32
	e.llm.ResponderFondo = func(_ context.Context, _ registro.Secreto, img dominio.ImagenEntrada) ([]byte, error) {
		if n.Add(1) == 1 {
			close(entro)
			<-liberar
		}
		im, _, err := image.Decode(bytes.NewReader(img.Datos))
		if err != nil {
			return nil, dominio.ErrLLMRespuestaInvalida
		}
		return imagenConAlfa(t, im.Bounds().Dx(), im.Bounds().Dy(), true), nil
	}

	var wg sync.WaitGroup
	var primera catservicio.FotoGuardada
	var errPrimera error
	var g servicio.FotoGuardada
	wg.Go(func() { g, errPrimera = e.svc.QuitarFondo(conCaja(t), id) })
	<-entro

	if _, err := e.svc.QuitarFondo(conCaja(t), id); !errors.Is(err, dominio.ErrQuitandoFondo) {
		t.Errorf("segundo pedido del mismo producto = %v; quiero ErrQuitandoFondo", err)
	}
	if got := e.llamadas(); got != 1 {
		t.Errorf("llamadas al LLM = %d; quiero 1 (el segundo pedido no gasta IA)", got)
	}
	if _, err := e.svc.QuitarFondo(conCaja(t), otro); err != nil {
		t.Errorf("otro producto mientras tanto = %v; quiero que ande", err)
	}
	close(liberar)
	wg.Wait()
	_ = primera
	if errPrimera != nil || g.Nombre == "" || g.Nombre == original.Nombre {
		t.Errorf("primer pedido = %+v, %v; quiero éxito", g, errPrimera)
	}
	// Terminado: el candado está libre.
	if _, err := e.svc.QuitarFondo(conCaja(t), id); errors.Is(err, dominio.ErrQuitandoFondo) {
		t.Error("terminado el primer pedido sigue «quitando_fondo»")
	}
}

// RF-56 C2: una foto que ya es PNG con transparencia no llama a la IA.
func TestQuitarFondo_YaSinFondo(t *testing.T) {
	e := nuevoEntornoFondo(t, nil)
	e.cargarClave()
	id, g := e.productoConFoto("Banana", imagenConAlfa(t, 30, 30, true))
	antes := e.foto()
	if _, err := e.svc.QuitarFondo(conCaja(t), id); !errors.Is(err, dominio.ErrYaSinFondo) {
		t.Fatalf("QuitarFondo = %v; quiero ErrYaSinFondo", err)
	}
	if e.llamadas() != 0 {
		t.Errorf("llamadas al LLM = %d; quiero 0", e.llamadas())
	}
	if e.fotoPath(id) != g.Nombre {
		t.Error("cambió la foto")
	}
	e.mismaFoto(antes)

	// Después de quitar el fondo con la IA, pedirlo otra vez es ya_sin_fondo.
	id2, _ := e.productoConFoto("Manzana", jpegDeFoto(t, 30, 30))
	if _, err := e.svc.QuitarFondo(conCaja(t), id2); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.QuitarFondo(conCaja(t), id2); !errors.Is(err, dominio.ErrYaSinFondo) {
		t.Errorf("segundo QuitarFondo = %v; quiero ErrYaSinFondo", err)
	}
	if got := e.llamadas(); got != 1 {
		t.Errorf("llamadas al LLM = %d; quiero 1", got)
	}
}

// RF-56 C3: si el cliente se va (contexto cancelado) el resultado igual se
// guarda, y el LLM recibe un contexto que ya no hereda esa cancelación.
func TestQuitarFondo_ClienteCanceladoIgualGuarda(t *testing.T) {
	e := nuevoEntornoFondo(t, nil)
	e.cargarClave()
	id, original := e.productoConFoto("Banana", jpegDeFoto(t, 40, 30))

	ctx, cancelar := context.WithCancel(conCaja(t))
	var errAlLLM error
	e.llm.ResponderFondo = func(llmCtx context.Context, _ registro.Secreto, _ dominio.ImagenEntrada) ([]byte, error) {
		cancelar() // el cliente cierra la pestaña
		errAlLLM = llmCtx.Err()
		return imagenConAlfa(t, 40, 30, true), nil
	}
	g, err := e.svc.QuitarFondo(ctx, id)
	if err != nil {
		t.Fatalf("QuitarFondo con el cliente cancelado = %v; quiero que guarde igual", err)
	}
	if errAlLLM != nil {
		t.Errorf("el contexto del LLM se canceló con el del cliente: %v", errAlLLM)
	}
	if got := e.fotoPath(id); got != g.Nombre || got == original.Nombre {
		t.Errorf("foto_path = %q; quiero la nueva %q", got, g.Nombre)
	}
}

// RF-56 H8: plazo propio de 45 s, aunque el cliente traiga uno más corto.
func TestQuitarFondo_Plazo45s(t *testing.T) {
	if servicio.PlazoQuitarFondo != 45*time.Second {
		t.Fatalf("PlazoQuitarFondo = %v; quiero 45 s", servicio.PlazoQuitarFondo)
	}
	e := nuevoEntornoFondo(t, nil)
	e.cargarClave()
	id, _ := e.productoConFoto("Banana", jpegDeFoto(t, 40, 30))
	var restante time.Duration
	var hayPlazo bool
	e.llm.ResponderFondo = func(llmCtx context.Context, _ registro.Secreto, _ dominio.ImagenEntrada) ([]byte, error) {
		d, ok := llmCtx.Deadline()
		hayPlazo, restante = ok, time.Until(d)
		return imagenConAlfa(t, 40, 30, true), nil
	}
	corto, cancelar := context.WithTimeout(conCaja(t), 2*time.Second)
	defer cancelar()
	if _, err := e.svc.QuitarFondo(corto, id); err != nil {
		t.Fatal(err)
	}
	if !hayPlazo || restante > servicio.PlazoQuitarFondo || restante < 40*time.Second {
		t.Errorf("plazo del LLM = %v (hay=%v); quiero casi 45 s", restante, hayPlazo)
	}
}

// RF-56 H8: si el LLM no contesta en el plazo, no disponible y la original queda.
func TestQuitarFondo_PlazoVencido(t *testing.T) {
	e := nuevoEntornoFondo(t, nil)
	e.cargarClave()
	id, original := e.productoConFoto("Banana", jpegDeFoto(t, 40, 30))
	e.llm.ResponderFondo = func(llmCtx context.Context, _ registro.Secreto, _ dominio.ImagenEntrada) ([]byte, error) {
		return nil, context.DeadlineExceeded // lo que devuelve un adaptador cuando vence el plazo del contexto
	}
	_, err := e.svc.QuitarFondo(conCaja(t), id)
	if err == nil {
		t.Fatal("QuitarFondo = nil; quiero error")
	}
	if !errors.Is(err, dominio.ErrLLMNoDisponible) {
		t.Errorf("QuitarFondo = %v; quiero ErrLLMNoDisponible (también el plazo vencido)", err)
	}
	if e.fotoPath(id) != original.Nombre {
		t.Error("cambió la foto")
	}
	if strings.Contains(e.log.String(), string(centinela)) {
		t.Error("la clave quedó en el registro")
	}
}
