// RF-16 (T-DIS-14, propuesta 0060, ADR 0078): un cartel armado con un modelo subido por el Dueño va por la misma
// cola de carteles (mismo reintento, mismo GS v 0) y su versión incluye el modelo. Integración con SQLite temporal,
// el módulo catálogo real (por ofertas/adaptadores/catalogo) y la impresora falsa.
package servicio_test

import (
	"bytes"
	"strings"
	"testing"

	ofcatalogo "pos/backend/internal/ofertas/adaptadores/catalogo"
	"pos/backend/internal/ofertas/dominio"
)

const svgModeloCartel = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 40">` +
	`<text x="10" y="30" font-size="24" fill="black">{{precio}}</text></svg>`

// conModelo sube un modelo de cartel de 576 × 40 con el catálogo real y cablea el puerto.
func (e *entorno) conModelo(nombre string) int64 {
	e.t.Helper()
	m, _, err := e.cat.SubirModeloCartel(e.ctx, nombre, []byte(svgModeloCartel))
	if err != nil {
		e.t.Fatal(err)
	}
	e.svc.ConModelosCartel(ofcatalogo.Nuevo(e.cat))
	return m.ID
}

func codigoModelo(t *testing.T, err error) string {
	t.Helper()
	e, ok := err.(*dominio.Error)
	if !ok {
		t.Fatalf("error = %v (%T); quiero *dominio.Error", err, err)
	}
	return e.Codigo
}

// RF-16: con modelo, el cartel se imprime por la cola, guarda el modelo y una versión que no es la de la oferta sola.
func TestColaCartel_ConModeloSubido(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	modelo := e.conModelo("Mío")
	r, err := e.svc.EncolarEImprimirConModelo(e.ctx, pngCartel(t, 40, 0), 2, &id, &modelo, ver)
	if err != nil {
		t.Fatal(err)
	}
	c := r.Cartel
	if !r.Creado || c.Estado != "IMPRESA" || c.ModeloCartelID == nil || *c.ModeloCartelID != modelo {
		t.Fatalf("cartel = %+v", c)
	}
	if c.Version != dominio.VersionConModelo(ver, modelo) || c.Version == ver || len(c.Version) != 16 {
		t.Errorf("versión = %s; quiero la de la oferta combinada con el modelo", c.Version)
	}
	if len(imp.Envios()) != 2 {
		t.Fatalf("envíos = %d; quiero 2", len(imp.Envios()))
	}
	for _, b := range imp.Envios() {
		if !bytes.Contains(b, []byte{0x1d, 0x76, 0x30}) || bytes.Contains(b, []byte{0x1b, 0x70}) {
			t.Error("quiero GS v 0 y sin pulso de cajón")
		}
	}
	if dominio.VersionConModelo(ver, modelo) == dominio.VersionConModelo(ver, modelo+1) {
		t.Error("dos modelos distintos dan la misma versión")
	}
}

// RF-16: lo que se rechaza antes de encolar (no sale papel ni queda fila).
func TestColaCartel_ConModeloRechazos(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()

	// Sin modelos cableados, el modelo no existe.
	uno := int64(1)
	_, err := e.svc.EncolarEImprimirConModelo(e.ctx, pngCartel(t, 40, 0), 1, &id, &uno, ver)
	if codigoModelo(t, err) != dominio.CodigoNoExiste {
		t.Errorf("sin modelos: %v", err)
	}
	modelo := e.conModelo("Mío")
	otro := modelo + 50
	for _, c := range []struct {
		nombre  string
		png     []byte
		oferta  *int64
		modelo  *int64
		version string
		codigo  string
	}{
		{"modelo inexistente", pngCartel(t, 40, 1), &id, &otro, ver, dominio.CodigoNoExiste},
		{"imagen de otro alto", pngCartel(t, 80, 2), &id, &modelo, ver, dominio.CodigoImagenInvalida},
		{"la lista de ofertas no usa modelos", pngCartel(t, 40, 3), nil, &modelo, ver, dominio.CodigoDatosInvalidos},
		{"versión vieja", pngCartel(t, 40, 4), &id, &modelo, "0123456789abcdef", dominio.CodigoCartelDesactualizado},
		{"versión ya combinada (se combina una sola vez)", pngCartel(t, 40, 5), &id, &modelo, dominio.VersionConModelo(ver, modelo), dominio.CodigoCartelDesactualizado},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := e.svc.EncolarEImprimirConModelo(e.ctx, c.png, 1, c.oferta, c.modelo, c.version)
			if got := codigoModelo(t, err); got != c.codigo {
				t.Errorf("código = %s (%v); quiero %s", got, err, c.codigo)
			}
		})
	}
	if n := e.contar("SELECT count(*) FROM cola_cartel"); n != 0 || len(imp.Envios()) != 0 {
		t.Errorf("filas = %d, envíos = %d; quiero 0 y 0", n, len(imp.Envios()))
	}

	// Dado de baja, no se imprime más.
	if _, err := e.cat.BajaModeloCartel(e.ctx, modelo); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.EncolarEImprimirConModelo(e.ctx, pngCartel(t, 40, 6), 1, &id, &modelo, ver)
	if codigoModelo(t, err) != dominio.CodigoModeloDeBaja || !strings.Contains(err.Error(), "se eliminó") {
		t.Errorf("modelo de baja: %v", err)
	}
}

// RF-16: un cartel con modelo que quedó PENDIENTE se reintenta como los demás (misma imagen, sin rearmar); si la
// oferta cambió o el modelo se dio de baja, solo se descarta.
func TestColaCartel_ConModeloReintento(t *testing.T) {
	e := nuevoEntorno(t)
	imp := e.conCarteles()
	id, ver := e.ofertaCartel()
	modelo := e.conModelo("Mío")

	imp.FallarProximos(errSinPapel)
	r, err := e.svc.EncolarEImprimirConModelo(e.ctx, pngCartel(t, 40, 0), 1, &id, &modelo, ver)
	if err != nil || r.Cartel.Estado != "PENDIENTE" {
		t.Fatalf("primer intento = %+v, %v; quiero PENDIENTE", r.Cartel, err)
	}
	c, err := e.svc.ReintentarCartel(e.ctx, r.Cartel.ID)
	if err != nil || c.Estado != "IMPRESA" || c.ModeloCartelID == nil || *c.ModeloCartelID != modelo {
		t.Fatalf("reintento = %+v, %v", c, err)
	}

	// Otro pendiente, y el modelo se da de baja: el reintento no sale, el descarte sí.
	imp.FallarProximos(errSinPapel)
	r, err = e.svc.EncolarEImprimirConModelo(e.ctx, pngCartel(t, 40, 9), 1, &id, &modelo, ver)
	if err != nil || r.Cartel.Estado != "PENDIENTE" {
		t.Fatalf("segundo = %+v, %v", r.Cartel, err)
	}
	if _, err := e.cat.BajaModeloCartel(e.ctx, modelo); err != nil {
		t.Fatal(err)
	}
	antes := len(imp.Envios())
	_, err = e.svc.ReintentarCartel(e.ctx, r.Cartel.ID)
	if codigoModelo(t, err) != dominio.CodigoModeloDeBaja || len(imp.Envios()) != antes {
		t.Errorf("reintento con el modelo de baja: %v; envíos %d → %d", err, antes, len(imp.Envios()))
	}
	if err := e.svc.DescartarCartel(e.ctx, r.Cartel.ID); err != nil {
		t.Errorf("descartar: %v", err)
	}
}
