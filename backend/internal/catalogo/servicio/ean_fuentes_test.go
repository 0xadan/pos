// RF-12 y CP-13 (T-DIS-22, propuesta 0062, ADR 0080): el alta por código consulta varias fuentes en orden
// (la familia Open Food Facts y después Precios Claros), combina lo que trae cada una, dice de dónde vino cada
// dato y ofrece la foto como sugerencia. Una fuente caída, lenta o apagada no frena el alta. La caché guarda una
// entrada por fuente en la misma fila de CACHE_EAN y las filas del formato anterior siguen sirviendo. Fuentes de
// guion y descargador falso: nunca se consulta una fuente real.
package servicio_test

import (
	"context"
	"encoding/json"
	"errors"
	"image/color"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/falso"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
)

const (
	fOFF = dominio.FuenteOpenFoodFacts
	fPC  = dominio.FuentePreciosClaros

	eanLeche  = "7790000000010"
	fotoLeche = "https://fotos.falso.invalid/" + eanLeche + ".png"
	fichaOFF  = "https://fichas.falso.invalid/producto/" + eanLeche
)

// fuenteGuion es una fuente de códigos que responde lo que diga la prueba y anota lo que le piden.
type fuenteGuion struct {
	nombre string
	mu     sync.Mutex
	res    dominio.ResultadoEAN
	err    error
	al     func(ctx context.Context) // opcional: se llama dentro de Consultar
	pedido []string
}

func (f *fuenteGuion) Fuente() string { return f.nombre }

func (f *fuenteGuion) Consultar(ctx context.Context, ean string) (dominio.ResultadoEAN, error) {
	f.mu.Lock()
	f.pedido = append(f.pedido, ean)
	res, err, al := f.res, f.err, f.al
	f.mu.Unlock()
	if al != nil {
		al(ctx)
	}
	return res, err
}

func (f *fuenteGuion) responde(r dominio.ResultadoEAN, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.res, f.err = r, err
}

func (f *fuenteGuion) llamadas() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.pedido)
}

// entornoFuentes arma el servicio con las dos fuentes de guion en el orden real: Open Food Facts y Precios Claros.
func entornoFuentes(t *testing.T) (*entorno, *fuenteGuion, *fuenteGuion) {
	t.Helper()
	e := nuevoEntorno(t, true)
	off := &fuenteGuion{nombre: fOFF, err: dominio.ErrEANNoEncontrado}
	pc := &fuenteGuion{nombre: fPC, err: dominio.ErrEANNoEncontrado}
	e.svc.FijarFuentesEAN(off, pc)
	return e, off, pc
}

var (
	lecheOFF      = dominio.ResultadoEAN{Nombre: "Whole milk", NombreES: "Leche entera clásica", Marca: "Marca OFF", Cantidad: "1 l", FotoURL: fotoLeche, FichaURL: fichaOFF}
	lecheOFFPobre = dominio.ResultadoEAN{Nombre: "Leche", Marca: "Marca OFF", FotoURL: fotoLeche, FichaURL: fichaOFF}
	lechePC       = dominio.ResultadoEAN{Nombre: "Leche Entera Clásica Sachet", Marca: "MARCA PC", Cantidad: "1.0 lt"}
	fotoDeOFF     = &dominio.FotoSugeridaEAN{URL: fotoLeche, AtribucionFoto: dominio.AtribucionFoto{Fuente: fOFF, Licencia: "CC BY-SA 3.0", Enlace: fichaOFF}}
)

// entradas lee respuesta_json de la fila: fuente → encontrado.
func (e *entorno) entradasCache(codigo string) (columna string, fuentes map[string]bool) {
	e.t.Helper()
	var raw string
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT fuente, respuesta_json FROM cache_ean WHERE codigo = ?", codigo).Scan(&columna, &raw); err != nil {
		e.t.Fatalf("cache_ean de %s: %v", codigo, err)
	}
	var fila struct {
		V       int `json:"v"`
		Fuentes map[string]struct {
			Encontrado *bool `json:"encontrado"`
		} `json:"fuentes"`
	}
	if err := json.Unmarshal([]byte(raw), &fila); err != nil || fila.V != 2 {
		e.t.Fatalf("respuesta_json = %s (%v); quiero el formato v2", raw, err)
	}
	fuentes = map[string]bool{}
	for n, f := range fila.Fuentes {
		fuentes[n] = f.Encontrado == nil || *f.Encontrado
	}
	return columna, fuentes
}

func igualEAN(t *testing.T, got, quiero dominio.RespuestaEAN) {
	t.Helper()
	if !reflect.DeepEqual(got, quiero) {
		t.Errorf("ConsultarEAN =\n  %+v (foto %+v)\nquiero\n  %+v (foto %+v)", got, got.Foto, quiero, quiero.Foto)
	}
}

// RF-12 CP-13: Open Food Facts trae un nombre que alcanza → no se consulta Precios Claros; todo sale de la
// primera fuente, con su foto sugerida y su atribución.
func TestFuentesEAN_PrimeraAlcanza_CP13(t *testing.T) {
	e, off, pc := entornoFuentes(t)
	off.responde(lecheOFF, nil)
	igualEAN(t, e.consultarEAN(eanLeche), dominio.RespuestaEAN{
		Estado: dominio.EstadoEANEncontrado, Nombre: "Leche entera clásica 1 l", Marca: "Marca OFF", Cantidad: "1 l",
		Fuente: fOFF, FuenteNombre: fOFF, FuenteMarca: fOFF, FuenteCantidad: fOFF, Foto: fotoDeOFF,
	})
	if off.llamadas() != 1 || pc.llamadas() != 0 {
		t.Errorf("llamadas: OFF %d, Precios Claros %d; quiero 1 y 0", off.llamadas(), pc.llamadas())
	}
	if col, fs := e.entradasCache(eanLeche); col != fOFF || !reflect.DeepEqual(fs, map[string]bool{fOFF: true}) {
		t.Errorf("cache_ean = %q %v; quiero solo la entrada de Open Food Facts", col, fs)
	}
	// Segunda vez: sale de la caché, sin red.
	if r := e.consultarEAN(eanLeche); !r.DesdeCache || r.Nombre != "Leche entera clásica 1 l" || r.Foto == nil {
		t.Errorf("segunda consulta = %+v; quiero lo mismo desde la caché", r)
	}
	if off.llamadas() != 1 || pc.llamadas() != 0 {
		t.Errorf("la segunda consulta salió a la red (OFF %d, Precios Claros %d)", off.llamadas(), pc.llamadas())
	}
}

// RF-12 CP-13: con nombre pobre en Open Food Facts se consulta Precios Claros; nombre, marca y presentación
// salen de Precios Claros y la foto de Open Food Facts, y cada dato dice su fuente.
func TestFuentesEAN_Combina_CP13(t *testing.T) {
	e, off, pc := entornoFuentes(t)
	off.responde(lecheOFFPobre, nil)
	pc.responde(lechePC, nil)
	quiero := dominio.RespuestaEAN{
		Estado: dominio.EstadoEANEncontrado, Nombre: "Leche Entera Clásica Sachet 1.0 lt", Marca: "MARCA PC", Cantidad: "1.0 lt",
		Fuente: fPC, FuenteNombre: fPC, FuenteMarca: fPC, FuenteCantidad: fPC, Foto: fotoDeOFF,
	}
	igualEAN(t, e.consultarEAN(eanLeche), quiero)
	if off.llamadas() != 1 || pc.llamadas() != 1 {
		t.Errorf("llamadas: OFF %d, Precios Claros %d; quiero 1 y 1", off.llamadas(), pc.llamadas())
	}
	if col, fs := e.entradasCache(eanLeche); col != fOFF+"+"+fPC || !reflect.DeepEqual(fs, map[string]bool{fOFF: true, fPC: true}) {
		t.Errorf("cache_ean = %q %v; quiero una entrada por fuente", col, fs)
	}
	quiero.DesdeCache = true
	e.reloj.Avanzar(400 * dia) // lo encontrado no vence
	igualEAN(t, e.consultarEAN(eanLeche), quiero)
	if off.llamadas() != 1 || pc.llamadas() != 1 {
		t.Errorf("la segunda consulta salió a la red (OFF %d, Precios Claros %d)", off.llamadas(), pc.llamadas())
	}

	t.Run("lo que le falta a Precios Claros lo completa la otra fuente", func(t *testing.T) {
		e, off, pc := entornoFuentes(t)
		off.responde(lecheOFFPobre, nil)
		pc.responde(dominio.ResultadoEAN{Nombre: "Leche Entera Clásica"}, nil)
		igualEAN(t, e.consultarEAN(eanLeche), dominio.RespuestaEAN{
			Estado: dominio.EstadoEANEncontrado, Nombre: "Leche Entera Clásica", Marca: "Marca OFF",
			Fuente: fPC, FuenteNombre: fPC, FuenteMarca: fOFF, Foto: fotoDeOFF,
		})
	})
	t.Run("solo foto en la primera y nada en la segunda: encontrado sin nombre", func(t *testing.T) {
		e, off, _ := entornoFuentes(t)
		off.responde(dominio.ResultadoEAN{FotoURL: fotoLeche, FichaURL: fichaOFF}, nil)
		igualEAN(t, e.consultarEAN(eanLeche), dominio.RespuestaEAN{Estado: dominio.EstadoEANEncontrado, Fuente: fOFF + "+" + fPC, Foto: fotoDeOFF})
	})
}

// RF-12: cuándo el nombre de una fuente no alcanza y hay que seguir con la otra.
func TestNombrePobreEAN(t *testing.T) {
	casos := map[string]struct {
		r     dominio.ResultadoEAN
		pobre bool
	}{
		"vacío":                     {dominio.ResultadoEAN{}, true},
		"una palabra":               {dominio.ResultadoEAN{Nombre: "Mayonesa"}, true},
		"corto":                     {dominio.ResultadoEAN{Nombre: "Té x"}, true},
		"solo espacios":             {dominio.ResultadoEAN{Nombre: "   ", NombreES: " "}, true},
		"dos palabras":              {dominio.ResultadoEAN{Nombre: "Yerba mate"}, false},
		"gana el nombre en español": {dominio.ResultadoEAN{Nombre: "Mate", NombreES: "Yerba mate suave"}, false},
	}
	for nombre, c := range casos {
		if got := dominio.NombrePobreEAN(c.r); got != c.pobre {
			t.Errorf("%s: NombrePobreEAN = %v; quiero %v", nombre, got, c.pobre)
		}
	}
}

// RF-12: no encontrado en Open Food Facts → Precios Claros; en ninguna → no_encontrado, y las dos quedan en
// la caché por 30 días.
func TestFuentesEAN_NoEncontrado(t *testing.T) {
	e, off, pc := entornoFuentes(t)
	pc.responde(lechePC, nil)
	igualEAN(t, e.consultarEAN(eanLeche), dominio.RespuestaEAN{
		Estado: dominio.EstadoEANEncontrado, Nombre: "Leche Entera Clásica Sachet 1.0 lt", Marca: "MARCA PC", Cantidad: "1.0 lt",
		Fuente: fPC, FuenteNombre: fPC, FuenteMarca: fPC, FuenteCantidad: fPC,
	})
	if _, fs := e.entradasCache(eanLeche); !reflect.DeepEqual(fs, map[string]bool{fOFF: false, fPC: true}) {
		t.Errorf("cache_ean = %v; quiero OFF no encontrado y Precios Claros encontrado", fs)
	}
	// A los 31 días vence solo el «no encontrado» de OFF: se vuelve a preguntar ahí y no en Precios Claros.
	e.reloj.Avanzar(31 * dia)
	off.responde(lecheOFF, nil)
	r := e.consultarEAN(eanLeche)
	if r.Nombre != "Leche Entera Clásica Sachet 1.0 lt" || r.Foto == nil || r.DesdeCache {
		t.Errorf("a los 31 días = %+v; quiero los textos de Precios Claros y ahora la foto de OFF", r)
	}
	if off.llamadas() != 2 || pc.llamadas() != 1 {
		t.Errorf("llamadas: OFF %d, Precios Claros %d; quiero 2 y 1", off.llamadas(), pc.llamadas())
	}

	t.Run("en ninguna", func(t *testing.T) {
		e, off, pc := entornoFuentes(t)
		igualEAN(t, e.consultarEAN(eanLeche), dominio.RespuestaEAN{Estado: dominio.EstadoEANNoEncontrado, Fuente: fOFF + "+" + fPC})
		igualEAN(t, e.consultarEAN(eanLeche), dominio.RespuestaEAN{Estado: dominio.EstadoEANNoEncontrado, Fuente: fOFF + "+" + fPC, DesdeCache: true})
		if off.llamadas() != 1 || pc.llamadas() != 1 {
			t.Errorf("llamadas: OFF %d, Precios Claros %d; quiero 1 y 1 (la segunda sale de la caché)", off.llamadas(), pc.llamadas())
		}
	})
}

// RF-12: una fuente caída o con una respuesta rara no frena el alta: se sigue con la otra; su falla no se
// guarda y la próxima vez se le vuelve a preguntar solo a ella.
func TestFuentesEAN_FuenteCaida(t *testing.T) {
	for nombre, falla := range map[string]error{"sin conexión": dominio.ErrEANSinConexion, "error raro": errors.New("respuesta rara")} {
		t.Run("Open Food Facts caída ("+nombre+"), Precios Claros responde", func(t *testing.T) {
			e, off, pc := entornoFuentes(t)
			off.responde(dominio.ResultadoEAN{}, falla)
			pc.responde(lechePC, nil)
			r := e.consultarEAN(eanLeche)
			if r.Estado != dominio.EstadoEANEncontrado || r.Nombre != "Leche Entera Clásica Sachet 1.0 lt" || r.FuenteNombre != fPC || r.Foto != nil {
				t.Fatalf("ConsultarEAN = %+v; quiero encontrado por Precios Claros, sin foto", r)
			}
			if _, fs := e.entradasCache(eanLeche); !reflect.DeepEqual(fs, map[string]bool{fPC: true}) {
				t.Errorf("cache_ean = %v; la falla de OFF no se guarda", fs)
			}
			off.responde(lecheOFF, nil) // vuelve
			r = e.consultarEAN(eanLeche)
			if r.Foto == nil || r.DesdeCache || off.llamadas() != 2 || pc.llamadas() != 1 {
				t.Errorf("al volver OFF = %+v (OFF %d, Precios Claros %d llamadas); quiero la foto y solo OFF reconsultada", r, off.llamadas(), pc.llamadas())
			}
		})
	}
	t.Run("Precios Claros caída, Open Food Facts con nombre pobre", func(t *testing.T) {
		e, off, pc := entornoFuentes(t)
		off.responde(lecheOFFPobre, nil)
		pc.responde(dominio.ResultadoEAN{}, errors.New("403"))
		r := e.consultarEAN(eanLeche)
		if r.Estado != dominio.EstadoEANEncontrado || r.Nombre != "Leche" || r.FuenteNombre != fOFF || r.Foto == nil {
			t.Fatalf("ConsultarEAN = %+v; quiero lo de OFF", r)
		}
		e.consultarEAN(eanLeche)
		if off.llamadas() != 1 || pc.llamadas() != 2 {
			t.Errorf("llamadas: OFF %d, Precios Claros %d; quiero 1 y 2", off.llamadas(), pc.llamadas())
		}
	})
	t.Run("una caída y la otra sin datos: sin conexión, y lo no encontrado sí se guarda", func(t *testing.T) {
		e, off, pc := entornoFuentes(t)
		off.responde(dominio.ResultadoEAN{}, dominio.ErrEANSinConexion)
		igualEAN(t, e.consultarEAN(eanLeche), dominio.RespuestaEAN{Estado: dominio.EstadoEANSinConexion})
		igualEAN(t, e.consultarEAN(eanLeche), dominio.RespuestaEAN{Estado: dominio.EstadoEANSinConexion})
		if off.llamadas() != 2 || pc.llamadas() != 1 {
			t.Errorf("llamadas: OFF %d, Precios Claros %d; quiero 2 y 1", off.llamadas(), pc.llamadas())
		}
	})
	t.Run("las dos caídas: sin conexión y nada en la caché", func(t *testing.T) {
		e, off, pc := entornoFuentes(t)
		off.responde(dominio.ResultadoEAN{}, dominio.ErrEANSinConexion)
		pc.responde(dominio.ResultadoEAN{}, dominio.ErrEANSinConexion)
		igualEAN(t, e.consultarEAN(eanLeche), dominio.RespuestaEAN{Estado: dominio.EstadoEANSinConexion})
		if n := e.contar("SELECT count(*) FROM cache_ean"); n != 0 {
			t.Errorf("cache_ean tiene %d filas; quiero 0", n)
		}
	})
}

// RF-12: toda la cadena tiene un plazo (5 s). Una fuente lenta lo consume y la siguiente ya no se consulta: el
// alta sigue con los campos vacíos.
func TestFuentesEAN_PlazoDeLaCadena(t *testing.T) {
	if dominio.PlazoCadenaEAN != 5*time.Second {
		t.Fatalf("PlazoCadenaEAN = %v; quiero 5 s", dominio.PlazoCadenaEAN)
	}
	e, off, _ := entornoFuentes(t)
	var plazo time.Duration
	off.al = func(ctx context.Context) {
		if d, ok := ctx.Deadline(); ok {
			plazo = time.Until(d)
		}
	}
	e.consultarEAN(eanLeche)
	if plazo <= 4*time.Second || plazo > 5*time.Second {
		t.Errorf("la fuente recibió un plazo de %v; quiero el de la cadena (5 s)", plazo)
	}

	e, off, pc := entornoFuentes(t)
	e.svc.FijarPlazoCadenaEAN(40 * time.Millisecond)
	off.responde(dominio.ResultadoEAN{}, dominio.ErrEANSinConexion)
	off.al = func(ctx context.Context) { <-ctx.Done() } // lenta: cuelga hasta que vence el plazo
	pc.responde(lechePC, nil)
	antes := time.Now()
	igualEAN(t, e.consultarEAN(eanLeche), dominio.RespuestaEAN{Estado: dominio.EstadoEANSinConexion})
	if d := time.Since(antes); d > 2*time.Second {
		t.Errorf("la consulta tardó %v; el plazo de la cadena era 40 ms", d)
	}
	if pc.llamadas() != 0 {
		t.Errorf("Precios Claros recibió %d llamadas con el plazo vencido; quiero 0", pc.llamadas())
	}
	if n := e.contar("SELECT count(*) FROM cache_ean"); n != 0 {
		t.Errorf("cache_ean tiene %d filas; quiero 0", n)
	}
}

// RF-12: cada fuente se prende o apaga en Configuración; una apagada no se consulta ni aporta lo que tenía en
// la caché, y se lee en cada consulta (sin reinicio).
// RF-12 CP-13 (ADR 0080): la pantalla corta a los 4 s y la cadena puede tardar 5: si la pantalla deja de esperar a
// mitad de camino, la consulta termina igual y lo que llegó queda en la caché para la próxima lectura del código.
func TestFuentesEAN_LaPantallaDejaDeEsperar(t *testing.T) {
	e, off, pc := entornoFuentes(t)
	ctx, cancelar := context.WithCancel(conCaja(t))
	var vivoEnPC bool
	off.al = func(context.Context) { cancelar() } // la pantalla se va mientras responde la primera fuente
	pc.al = func(c context.Context) { vivoEnPC = c.Err() == nil }
	pc.responde(lechePC, nil)
	r, err := e.svc.ConsultarEAN(ctx, eanLeche)
	if err != nil || r.Estado != dominio.EstadoEANEncontrado || r.Nombre != "Leche Entera Clásica Sachet 1.0 lt" {
		t.Fatalf("ConsultarEAN con la pantalla ida = %+v, %v; quiero encontrado con los datos de Precios Claros", r, err)
	}
	if !vivoEnPC {
		t.Error("la segunda fuente recibió un contexto cancelado; la cadena tiene que seguir")
	}
	if _, fs := e.entradasCache(eanLeche); !reflect.DeepEqual(fs, map[string]bool{fOFF: false, fPC: true}) {
		t.Errorf("cache_ean = %v; quiero las dos entradas guardadas", fs)
	}
	if r := e.consultarEAN(eanLeche); !r.DesdeCache || off.llamadas() != 1 || pc.llamadas() != 1 {
		t.Errorf("segunda lectura = %+v (OFF %d, Precios Claros %d); quiero desde la caché, sin pedidos nuevos", r, off.llamadas(), pc.llamadas())
	}
}

func TestFuentesEAN_Apagadas(t *testing.T) {
	e, off, pc := entornoFuentes(t)
	prendidas := map[string]bool{fOFF: true, fPC: true}
	e.svc.FijarFuenteEANPrendida(func(f string) bool { return prendidas[f] })
	off.responde(lecheOFFPobre, nil)
	pc.responde(lechePC, nil)
	if r := e.consultarEAN(eanLeche); r.FuenteNombre != fPC || r.Foto == nil {
		t.Fatalf("con las dos prendidas = %+v", r)
	}

	prendidas[fOFF] = false
	r := e.consultarEAN(eanLeche)
	if r.Estado != dominio.EstadoEANEncontrado || r.FuenteNombre != fPC || r.FuenteMarca != fPC || r.Foto != nil {
		t.Errorf("con Open Food Facts apagada = %+v; quiero solo lo de Precios Claros, sin foto", r)
	}
	prendidas[fOFF], prendidas[fPC] = true, false
	r = e.consultarEAN(eanLeche)
	if r.Nombre != "Leche" || r.FuenteNombre != fOFF || r.Foto == nil {
		t.Errorf("con Precios Claros apagada = %+v; quiero solo lo de Open Food Facts", r)
	}
	if off.llamadas() != 1 || pc.llamadas() != 1 {
		t.Errorf("llamadas: OFF %d, Precios Claros %d; quiero 1 y 1", off.llamadas(), pc.llamadas())
	}

	t.Run("apagada no sale a la red", func(t *testing.T) {
		e, off, pc := entornoFuentes(t)
		e.svc.FijarFuenteEANPrendida(func(f string) bool { return f == fPC })
		off.responde(lecheOFF, nil)
		pc.responde(lechePC, nil)
		if r := e.consultarEAN(eanLeche); r.FuenteNombre != fPC || r.Foto != nil {
			t.Errorf("ConsultarEAN = %+v", r)
		}
		if off.llamadas() != 0 || pc.llamadas() != 1 {
			t.Errorf("llamadas: OFF %d, Precios Claros %d; quiero 0 y 1", off.llamadas(), pc.llamadas())
		}
		if _, fs := e.entradasCache(eanLeche); !reflect.DeepEqual(fs, map[string]bool{fPC: true}) {
			t.Errorf("cache_ean = %v", fs)
		}
	})
	t.Run("las dos apagadas: el alta sigue con los campos vacíos", func(t *testing.T) {
		e, off, pc := entornoFuentes(t)
		e.svc.FijarFuenteEANPrendida(func(string) bool { return false })
		off.responde(lecheOFF, nil)
		igualEAN(t, e.consultarEAN(eanLeche), dominio.RespuestaEAN{Estado: dominio.EstadoEANSinConexion})
		if off.llamadas()+pc.llamadas() != 0 {
			t.Error("con las dos apagadas salió una consulta")
		}
	})
}

// RF-12: lo que no es un EAN-8/13 válido, o un código ya cargado, no llega a ninguna fuente.
func TestFuentesEAN_CodigoInvalidoNoSale(t *testing.T) {
	e, off, pc := entornoFuentes(t)
	off.responde(lecheOFF, nil)
	for _, codigo := range []string{"123", "7790000000011", "012345678905", "77900000000100"} {
		if r := e.consultarEAN(codigo); r.Estado != dominio.EstadoEANNoConsultable {
			t.Errorf("ConsultarEAN(%s) = %+v; quiero no_consultable", codigo, r)
		}
	}
	for _, codigo := range []string{"", "779000000001a", "7790000000010/../x", strings.Repeat("7", 21)} {
		if _, err := e.svc.ConsultarEAN(conCaja(t), codigo); err == nil {
			t.Errorf("ConsultarEAN(%q) sin error; quiero datos_invalidos", codigo)
		}
	}
	if off.llamadas()+pc.llamadas() != 0 {
		t.Errorf("salieron %d consultas con códigos inválidos", off.llamadas()+pc.llamadas())
	}
}

const insCacheVieja = `INSERT INTO cache_ean (codigo, fuente, respuesta_json, consultado_en) VALUES (?, ?, ?, ?)`

// RF-12: las filas de CACHE_EAN del formato anterior (Open Food Facts v2, una sola fuente, sin foto) siguen
// sirviendo: una encontrada se vuelve a consultar para sumar la foto y, si la fuente no responde, se usa igual;
// una «no encontrado» vale sus 30 días.
func TestFuentesEAN_FilasViejas(t *testing.T) {
	vieja := `{"code":"` + eanLeche + `","product_name":"Leche vieja","product_name_es":"Leche entera vieja","brands":"Marca Vieja","quantity":"1 l"}`
	sembrar := func(t *testing.T, e *entorno, cuerpo string) {
		t.Helper()
		if _, err := e.base.Escritor().ExecContext(t.Context(), insCacheVieja, eanLeche, fOFF, cuerpo, db.Fecha(inicio.Add(-10*dia))); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("encontrada y la fuente responde: se actualiza al formato nuevo", func(t *testing.T) {
		e, off, pc := entornoFuentes(t)
		sembrar(t, e, vieja)
		off.responde(lecheOFF, nil)
		r := e.consultarEAN(eanLeche)
		if r.Nombre != "Leche entera clásica 1 l" || r.Foto == nil || r.DesdeCache {
			t.Errorf("ConsultarEAN = %+v; quiero los datos nuevos con foto", r)
		}
		if _, fs := e.entradasCache(eanLeche); !reflect.DeepEqual(fs, map[string]bool{fOFF: true}) {
			t.Errorf("cache_ean = %v", fs)
		}
		if off.llamadas() != 1 || pc.llamadas() != 0 {
			t.Errorf("llamadas: OFF %d, Precios Claros %d", off.llamadas(), pc.llamadas())
		}
	})
	t.Run("encontrada y la fuente caída: la fila vieja sigue sirviendo y no se toca", func(t *testing.T) {
		e, off, pc := entornoFuentes(t)
		sembrar(t, e, vieja)
		off.responde(dominio.ResultadoEAN{}, dominio.ErrEANSinConexion)
		pc.responde(dominio.ResultadoEAN{}, dominio.ErrEANSinConexion)
		igualEAN(t, e.consultarEAN(eanLeche), dominio.RespuestaEAN{
			Estado: dominio.EstadoEANEncontrado, Nombre: "Leche entera vieja 1 l", Marca: "Marca Vieja", Cantidad: "1 l",
			Fuente: fOFF, FuenteNombre: fOFF, FuenteMarca: fOFF, FuenteCantidad: fOFF,
		})
		if n := e.contar("SELECT count(*) FROM cache_ean WHERE codigo = ? AND respuesta_json = ?", eanLeche, vieja); n != 1 {
			t.Error("la fila vieja cambió sin una respuesta nueva")
		}
	})
	t.Run("encontrada y la fuente ahora dice que no está: gana la respuesta nueva", func(t *testing.T) {
		e, _, _ := entornoFuentes(t)
		sembrar(t, e, vieja)
		if r := e.consultarEAN(eanLeche); r.Estado != dominio.EstadoEANNoEncontrado {
			t.Errorf("ConsultarEAN = %+v; quiero no_encontrado", r)
		}
	})
	t.Run("no encontrado vigente: no se reconsulta esa fuente y se sigue con la otra", func(t *testing.T) {
		e, off, pc := entornoFuentes(t)
		sembrar(t, e, `{"encontrado":false}`)
		off.responde(lecheOFF, nil)
		pc.responde(lechePC, nil)
		r := e.consultarEAN(eanLeche)
		if r.FuenteNombre != fPC || r.Foto != nil || off.llamadas() != 0 || pc.llamadas() != 1 {
			t.Errorf("ConsultarEAN = %+v (OFF %d, Precios Claros %d llamadas)", r, off.llamadas(), pc.llamadas())
		}
		// Pasados los 30 días de la fila vieja, OFF se vuelve a consultar.
		e.reloj.Avanzar(21 * dia)
		if r := e.consultarEAN(eanLeche); r.Foto == nil || off.llamadas() != 1 {
			t.Errorf("a los 31 días = %+v (OFF %d llamadas); quiero la foto de OFF", r, off.llamadas())
		}
	})
	t.Run("fila rota: error del servicio, sin pánico", func(t *testing.T) {
		e, _, _ := entornoFuentes(t)
		sembrar(t, e, `[1,2]`)
		if _, err := e.svc.ConsultarEAN(conCaja(t), eanLeche); err == nil {
			t.Error("una fila ilegible tiene que dar error")
		}
	})
}

// descargadorGuion es el puerto DescargadorFotoEAN de las pruebas.
type descargadorGuion struct {
	mu      sync.Mutex
	datos   []byte
	err     error
	pedidas []string
}

func (d *descargadorGuion) Descargar(_ context.Context, direccion string) ([]byte, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.pedidas = append(d.pedidas, direccion)
	return d.datos, d.err
}

func (d *descargadorGuion) llamadas() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.pedidas)
}

// entornoFotoSugerida: catálogo con carpeta de fotos real, las dos fuentes y un descargador de guion; deja el
// código consultado (la sugerencia en la caché) y un producto que lo tiene.
func entornoFotoSugerida(t *testing.T) (*entornoFotos, *descargadorGuion, dominio.Producto) {
	t.Helper()
	e := armarFotos(t)
	off := &fuenteGuion{nombre: fOFF, res: lecheOFF}
	pc := &fuenteGuion{nombre: fPC, err: dominio.ErrEANNoEncontrado}
	e.svc.FijarFuentesEAN(off, pc)
	d := &descargadorGuion{datos: imgJPEG(t, 400, 300, rojoFoto)}
	e.svc.FijarDescargadorFotoEAN(d)
	if r := e.consultarEAN(eanLeche); r.Foto == nil {
		t.Fatalf("sin foto sugerida: %+v", r)
	}
	p := e.crear(e.yerba("4001"))
	if _, err := e.svc.AgregarCodigo(conCaja(t), p.ID, eanLeche, dominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		t.Fatal(err)
	}
	return e, d, p
}

// RF-12, RF-56: «Usar esta foto» baja la sugerencia en el servidor y la guarda por el mismo camino que una foto
// subida, con su atribución al lado; la miniatura y el guardado comparten una sola descarga.
func TestFotoSugerida_UsarYAtribucion(t *testing.T) {
	e, d, p := entornoFotoSugerida(t)

	mini, err := e.svc.FotoSugeridaEAN(conCaja(t), eanLeche, "")
	if err != nil {
		t.Fatalf("FotoSugeridaEAN: %v", err)
	}
	if mini.Formato != "jpeg" || len(mini.Bytes) == 0 {
		t.Errorf("miniatura = %s de %d bytes", mini.Formato, len(mini.Bytes))
	}
	if len(d.pedidas) != 1 || d.pedidas[0] != fotoLeche {
		t.Fatalf("descargas = %v; quiero una sola, de la dirección que guardó la caché", d.pedidas)
	}
	if e.fotoPath(p.ID) != nil || len(e.archivos()) != 0 {
		t.Fatal("ver la miniatura no guarda nada: nada se baja al producto solo")
	}

	g, atrib, err := e.svc.UsarFotoSugeridaEAN(conCaja(t), p.ID, eanLeche, "")
	if err != nil {
		t.Fatalf("UsarFotoSugeridaEAN: %v", err)
	}
	quieroAtrib := dominio.AtribucionFoto{Fuente: fOFF, Licencia: "CC BY-SA 3.0", Enlace: fichaOFF}
	if atrib != quieroAtrib {
		t.Errorf("atribución = %+v; quiero %+v", atrib, quieroAtrib)
	}
	if g.Formato != "jpeg" || g.Ancho != 400 || g.Alto != 300 {
		t.Errorf("FotoGuardada = %+v; quiero jpeg 400x300", g)
	}
	if fp := e.fotoPath(p.ID); fp == nil || *fp != g.Nombre {
		t.Errorf("foto_path = %v; quiero %s", fp, g.Nombre)
	}
	if d.llamadas() != 1 {
		t.Errorf("hubo %d descargas; quiero 1 (la miniatura y el guardado comparten la descarga)", d.llamadas())
	}
	// Mismo camino que una foto subida (recodificada, sin metadatos) y la atribución en un archivo al lado.
	if got := e.archivos(); !reflect.DeepEqual(got, []string{g.Nombre, g.Nombre + ".atribucion.json"}) {
		t.Fatalf("archivos = %v; quiero la foto y su atribución", got)
	}
	crudo, err := os.ReadFile(filepath.Join(e.dir, g.Nombre+".atribucion.json"))
	if err != nil {
		t.Fatal(err)
	}
	var guardada dominio.AtribucionFoto
	if err := json.Unmarshal(crudo, &guardada); err != nil || guardada != quieroAtrib {
		t.Errorf("archivo de atribución = %s (%v); quiero %+v", crudo, err, quieroAtrib)
	}
	leida, err := e.svc.LeerFoto(conCaja(t), p.ID)
	if err != nil || string(leida.Bytes) != string(mini.Bytes) {
		t.Errorf("la foto guardada no es la sugerida (%v)", err)
	}
	if a, err := e.svc.AtribucionFoto(conCaja(t), p.ID); err != nil || a == nil || *a != quieroAtrib {
		t.Errorf("AtribucionFoto = %+v, %v; quiero %+v", a, err, quieroAtrib)
	}

	// Quitar fondo arma una imagen derivada: conserva la atribución.
	g2, err := e.svc.ReemplazarFotoSi(conCaja(t), p.ID, g.Nombre, imgPNG(t, 400, 300, azulFoto))
	if err != nil {
		t.Fatalf("ReemplazarFotoSi: %v", err)
	}
	if a, _ := e.svc.AtribucionFoto(conCaja(t), p.ID); a == nil || *a != quieroAtrib || g2.Nombre == g.Nombre {
		t.Errorf("después de quitar el fondo la atribución = %+v; quiero la misma", a)
	}
	// Una foto propia no lleva atribución.
	e.guardar(p.ID, imgPNG(t, 32, 32, color.NRGBA{1, 2, 3, 255}))
	if a, err := e.svc.AtribucionFoto(conCaja(t), p.ID); err != nil || a != nil {
		t.Errorf("con una foto propia AtribucionFoto = %+v, %v; quiero nil", a, err)
	}
	// Una foto propia con los mismos bytes que una sugerida comparte el nombre: no hereda la atribución ajena.
	propia := imgPNG(t, 40, 40, color.NRGBA{9, 8, 7, 255})
	gp := e.guardar(p.ID, propia)
	if err := os.WriteFile(filepath.Join(e.dir, gp.Nombre+".atribucion.json"), crudo, 0o600); err != nil {
		t.Fatal(err)
	}
	e.guardar(p.ID, imgPNG(t, 32, 32, color.NRGBA{1, 2, 3, 255}))
	if gp2 := e.guardar(p.ID, propia); gp2.Nombre != gp.Nombre {
		t.Fatalf("la misma foto dio otro nombre: %s y %s", gp.Nombre, gp2.Nombre)
	}
	if a, err := e.svc.AtribucionFoto(conCaja(t), p.ID); err != nil || a != nil {
		t.Errorf("una foto propia igual a una sugerida AtribucionFoto = %+v, %v; quiero nil", a, err)
	}
	if err := e.svc.QuitarFoto(conCaja(t), p.ID); err != nil {
		t.Fatal(err)
	}
	if a, err := e.svc.AtribucionFoto(conCaja(t), p.ID); err != nil || a != nil {
		t.Errorf("sin foto AtribucionFoto = %+v, %v; quiero nil", a, err)
	}
}

// RF-12: lo que no se puede o no corresponde bajar.
func TestFotoSugerida_Rechazos(t *testing.T) {
	t.Run("el código no es de ese producto", func(t *testing.T) {
		e, d, _ := entornoFotoSugerida(t)
		otro := e.crear(e.yerba("4002"))
		_, _, err := e.svc.UsarFotoSugeridaEAN(conCaja(t), otro.ID, eanLeche, "")
		if de, ok := errors.AsType[*dominio.Error](err); !ok || de.Codigo != dominio.CodigoDatosInvalidos {
			t.Errorf("err = %v; quiero datos_invalidos", err)
		}
		if d.llamadas() != 0 || e.fotoPath(otro.ID) != nil {
			t.Error("se bajó o se guardó una foto para un producto que no tiene ese código")
		}
	})
	t.Run("código sin sugerencia o que no es un código", func(t *testing.T) {
		e, d, p := entornoFotoSugerida(t)
		for _, codigo := range []string{falso.EANNoEncontrado, "123"} {
			if _, err := e.svc.FotoSugeridaEAN(conCaja(t), codigo, ""); !errors.Is(err, servicio.ErrSinFotoSugerida) {
				t.Errorf("FotoSugeridaEAN(%s): err = %v; quiero ErrSinFotoSugerida", codigo, err)
			}
			if _, _, err := e.svc.UsarFotoSugeridaEAN(conCaja(t), p.ID, codigo, ""); !errors.Is(err, servicio.ErrSinFotoSugerida) {
				t.Errorf("UsarFotoSugeridaEAN(%s): err = %v; quiero ErrSinFotoSugerida", codigo, err)
			}
		}
		if _, err := e.svc.FotoSugeridaEAN(conCaja(t), "https://malo.example/a.jpg", ""); err == nil {
			t.Error("una dirección en lugar de un código tiene que dar error")
		}
		if d.llamadas() != 0 {
			t.Errorf("hubo %d descargas; quiero 0", d.llamadas())
		}
	})
	t.Run("la fuente de la foto está apagada", func(t *testing.T) {
		e, d, p := entornoFotoSugerida(t)
		e.svc.FijarFuenteEANPrendida(func(f string) bool { return f != fOFF })
		if _, _, err := e.svc.UsarFotoSugeridaEAN(conCaja(t), p.ID, eanLeche, ""); !errors.Is(err, servicio.ErrSinFotoSugerida) || d.llamadas() != 0 {
			t.Errorf("err = %v con %d descargas; quiero ErrSinFotoSugerida sin descargas", err, d.llamadas())
		}
	})
	fallas := map[string]func(d *descargadorGuion){
		"la descarga falla":             func(d *descargadorGuion) { d.datos, d.err = nil, errors.New("host no permitido") },
		"lo que llega no es una imagen": func(d *descargadorGuion) { d.datos = []byte("<html>no soy una foto</html>") },
		"imagen con dimensiones fuera de tope": func(d *descargadorGuion) {
			d.datos = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x20\x00\x00\x00\x20\x00\x08\x06\x00\x00\x00")
		},
	}
	for nombre, romper := range fallas {
		t.Run(nombre, func(t *testing.T) {
			e, d, p := entornoFotoSugerida(t)
			romper(d)
			if _, err := e.svc.FotoSugeridaEAN(conCaja(t), eanLeche, ""); !errors.Is(err, servicio.ErrFotoSugeridaNoDisponible) {
				t.Errorf("FotoSugeridaEAN: err = %v; quiero ErrFotoSugeridaNoDisponible", err)
			}
			if _, _, err := e.svc.UsarFotoSugeridaEAN(conCaja(t), p.ID, eanLeche, ""); !errors.Is(err, servicio.ErrFotoSugeridaNoDisponible) {
				t.Errorf("UsarFotoSugeridaEAN: err = %v; quiero ErrFotoSugeridaNoDisponible", err)
			}
			if e.fotoPath(p.ID) != nil || len(e.archivos()) != 0 {
				t.Error("quedó una foto guardada")
			}
		})
	}
	t.Run("sin descargador (POS_EAN=apagado)", func(t *testing.T) {
		e, _, p := entornoFotoSugerida(t)
		e.svc.FijarDescargadorFotoEAN(nil)
		if _, _, err := e.svc.UsarFotoSugeridaEAN(conCaja(t), p.ID, eanLeche, ""); !errors.Is(err, servicio.ErrFotoSugeridaNoDisponible) {
			t.Errorf("err = %v; quiero ErrFotoSugeridaNoDisponible", err)
		}
	})
}

// RF-12: el falso (POS_EAN=falso) trae fuente y foto sugerida, y su descargador nunca sale a la red.
func TestFalso_FuenteYFoto(t *testing.T) {
	var _ servicio.DescargadorFotoEAN = (*falso.DescargadorFoto)(nil)
	r, err := falso.NuevoConsultorEAN(falso.ModoNormal).Consultar(t.Context(), falso.EANEncontrado)
	if err != nil || r.FotoURL != falso.FotoEncontrado || r.FichaURL != falso.FichaEncontrado {
		t.Fatalf("Consultar = %+v, %v; quiero la foto y la ficha del falso", r, err)
	}
	if !strings.HasSuffix(strings.SplitN(strings.TrimPrefix(r.FotoURL, "https://"), "/", 2)[0], ".invalid") {
		t.Errorf("la foto del falso apunta a %s; quiero un dominio .invalid (no existe)", r.FotoURL)
	}
	d := falso.NuevoDescargadorFoto()
	b, err := d.Descargar(t.Context(), r.FotoURL)
	if err != nil {
		t.Fatal(err)
	}
	if v, err := dominio.ValidarFoto(b); err != nil || v.Formato != "png" || v.Ancho != 64 {
		t.Errorf("la foto del falso = %+v, %v; quiero un PNG válido de 64 px", v, err)
	}
	if _, err := d.Descargar(t.Context(), "https://otro.example/a.png"); !errors.Is(err, falso.ErrFotoFalsa) || d.Llamadas() != 2 {
		t.Errorf("otra dirección: err = %v", err)
	}
}
