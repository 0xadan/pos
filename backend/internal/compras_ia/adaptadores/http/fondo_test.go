// RF-56 (plan T-PC5-04, contrato): POST /api/productos/{id}/foto/quitar-fondo.
// Cada error del contrato con su código y mensaje; el camino feliz devuelve
// foto_url, formato png y medidas. LLM falso, catálogo real y SQLite temporal.
package http_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

func pngOpaco(t *testing.T, w, h int) []byte {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			im.SetNRGBA(x, y, color.NRGBA{200, 40, 40, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func (a *apiCat) productoConFoto(t *testing.T) int64 {
	t.Helper()
	id := a.producto("Manzana", "", a.categoriaID("Almacén", "General"))
	if _, err := a.cat.GuardarFoto(t.Context(), id, pngOpaco(t, 20, 10)); err != nil {
		t.Fatal(err)
	}
	return id
}

func rutaFondo(id int64) string { return "/api/productos/" + itoa(id) + "/foto/quitar-fondo" }

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var d []byte
	for ; n > 0; n /= 10 {
		d = append([]byte{byte('0' + n%10)}, d...)
	}
	return string(d)
}

// RF-56: camino feliz.
func TestAPI_QuitarFondo_OK(t *testing.T) {
	a := nuevaAPICat(t, true)
	a.cargarClave()
	id := a.productoConFoto(t)
	s, b := a.pedir("POST", rutaFondo(id), "")
	if s != http.StatusOK {
		t.Fatalf("quitar-fondo = %d %s", s, b)
	}
	m := objetoJSON(t, b)
	if m["formato"] != "png" || entero(t, m["ancho"]) != 20 || entero(t, m["alto"]) != 10 {
		t.Errorf("respuesta = %v", m)
	}
	u, _ := m["foto_url"].(string)
	if len(u) < len("/api/productos/1/foto?v=") || u[:len("/api/productos/")] != "/api/productos/" {
		t.Errorf("foto_url = %q", u)
	}
	// Segunda vez: ya sin fondo.
	s, b = a.pedir("POST", rutaFondo(id), "")
	if c, msj := codigoError(t, b); s != http.StatusConflict || c != "ya_sin_fondo" || msj != "Esta foto ya no tiene fondo." {
		t.Errorf("segunda = %d %s", s, b)
	}
}

// RF-56: cada error del contrato.
func TestAPI_QuitarFondo_Errores(t *testing.T) {
	casos := []struct {
		nombre string
		ruta   func(id int64) string
		antes  func(a *apiCat, id int64)
		llm    error
		estado int
		codigo string
		msj    string
	}{
		{nombre: "id inválido", ruta: func(int64) string { return rutaFondo(0) }, estado: 400, codigo: "datos_invalidos", msj: "El id no es válido."},
		{nombre: "no existe", ruta: func(int64) string { return rutaFondo(99999) }, estado: 404, codigo: "no_existe", msj: "Eso no existe."},
		{nombre: "sin foto", antes: func(a *apiCat, id int64) {
			if err := a.cat.QuitarFoto(a.t.Context(), id); err != nil {
				a.t.Fatal(err)
			}
		}, estado: 409, codigo: "sin_foto", msj: "Primero cargá una foto."},
		{nombre: "clave rechazada", llm: dominio.ErrLLMClaveRechazada, estado: 502, codigo: "ia_clave_rechazada", msj: "La IA rechazó la clave. Revisala en Configuración."},
		{nombre: "no disponible", llm: dominio.ErrLLMNoDisponible, estado: 503, codigo: "ia_no_disponible", msj: "No se pudo conectar con la IA. Probá más tarde."},
		{nombre: "respuesta inválida", llm: dominio.ErrLLMRespuestaInvalida, estado: 502, codigo: "ia_respuesta_invalida", msj: "La IA contestó algo que no se entendió. Probá de nuevo."},
		{nombre: "foto cambió", antes: nil, estado: 409, codigo: "foto_cambio", msj: "La foto cambió mientras se quitaba el fondo. Probá de nuevo."},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a := nuevaAPICat(t, true)
			a.cargarClave()
			id := a.productoConFoto(t)
			if c.antes != nil {
				c.antes(a, id)
			}
			if c.llm != nil {
				a.llm.ResponderFondo = func(context.Context, registro.Secreto, dominio.ImagenEntrada) ([]byte, error) { return nil, c.llm }
			}
			if c.codigo == "foto_cambio" {
				a.llm.ResponderFondo = func(ctx context.Context, _ registro.Secreto, _ dominio.ImagenEntrada) ([]byte, error) {
					if _, err := a.cat.GuardarFoto(ctx, id, pngOpaco(t, 30, 30)); err != nil {
						return nil, err
					}
					return imagenTransparente(t), nil
				}
			}
			ruta := rutaFondo(id)
			if c.ruta != nil {
				ruta = c.ruta(id)
			}
			s, b := a.pedir("POST", ruta, "")
			cod, msj := "", ""
			if s != http.StatusOK {
				cod, msj = codigoError(t, b)
			}
			if s != c.estado || cod != c.codigo || msj != c.msj {
				t.Errorf("= %d %s; quiero %d %s %q", s, b, c.estado, c.codigo, c.msj)
			}
		})
	}
	t.Run("IA desactivada", func(t *testing.T) {
		a := nuevaAPICat(t, false)
		id := a.productoConFoto(t)
		s, b := a.pedir("POST", rutaFondo(id), "")
		if cod, msj := codigoError(t, b); s != 409 || cod != "ia_desactivada" || msj != "La IA está desactivada." {
			t.Errorf("= %d %s", s, b)
		}
	})
	t.Run("sin clave", func(t *testing.T) {
		a := nuevaAPICat(t, true)
		id := a.productoConFoto(t)
		s, b := a.pedir("POST", rutaFondo(id), "")
		if cod, msj := codigoError(t, b); s != 409 || cod != "ia_sin_clave" || msj != "Falta cargar la clave de la IA." {
			t.Errorf("= %d %s", s, b)
		}
	})
	t.Run("quitando fondo", func(t *testing.T) {
		a := nuevaAPICat(t, true)
		a.cargarClave()
		id := a.productoConFoto(t)
		entro, soltar := make(chan struct{}), make(chan struct{})
		a.llm.ResponderFondo = func(context.Context, registro.Secreto, dominio.ImagenEntrada) ([]byte, error) {
			close(entro)
			<-soltar
			return nil, errors.New("corta")
		}
		hecho := make(chan struct{})
		go func() { defer close(hecho); a.pedir("POST", rutaFondo(id), "") }()
		<-entro
		s, b := a.pedir("POST", rutaFondo(id), "")
		close(soltar)
		<-hecho
		if cod, msj := codigoError(t, b); s != 409 || cod != "quitando_fondo" || msj != "Ya se está quitando el fondo de esta foto." {
			t.Errorf("= %d %s", s, b)
		}
	})
}

func imagenTransparente(t *testing.T) []byte {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	im.SetNRGBA(1, 1, color.NRGBA{1, 2, 3, 255})
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
