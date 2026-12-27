// RF-12 y RF-56 (ADR 0135): las fotos de internet en el alta, «Buscar fotos que faltan», la revisión y el
// descarte. Fuentes de guion: nada sale a la red. Las pruebas del recorrido de fondo corren en una burbuja de
// testing/synctest, con su tiempo simulado: la pausa de 3 s no se duerme de verdad.
package servicio_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"pos/backend/internal/catalogo/adaptadores/falso"
	"pos/backend/internal/catalogo/adaptadores/fotos"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
)

const (
	fCA = dominio.FuenteCarrefour
	fJU = dominio.FuenteJumbo
)

// eanDe arma un EAN-13 válido distinto para cada n.
func eanDe(n int) string {
	s := fmt.Sprintf("779111%06d", n)
	suma := 0
	for i, c := range s {
		d := int(c - '0')
		if i%2 == 1 {
			d *= 3
		}
		suma += d
	}
	return s + string(rune('0'+(10-suma%10)%10))
}

// fuenteFotos tiene foto para los códigos cargados; el resto da err (por defecto, no encontrado).
type fuenteFotos struct {
	nombre string
	mu     sync.Mutex
	fotos  map[string]string
	err    map[string]error
	falla  error
	pedido []string
	horas  []time.Time
}

func nuevaFuente(nombre string) *fuenteFotos {
	return &fuenteFotos{nombre: nombre, fotos: map[string]string{}, err: map[string]error{}}
}

func (f *fuenteFotos) Fuente() string { return f.nombre }

func (f *fuenteFotos) Consultar(_ context.Context, ean string) (dominio.ResultadoEAN, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pedido = append(f.pedido, ean)
	f.horas = append(f.horas, time.Now())
	if u := f.fotos[ean]; u != "" {
		return dominio.ResultadoEAN{Nombre: "Nombre de " + f.nombre, FotoURL: u}, nil
	}
	if err := f.err[ean]; err != nil {
		return dominio.ResultadoEAN{}, err
	}
	if f.falla != nil {
		return dominio.ResultadoEAN{}, f.falla
	}
	return dominio.ResultadoEAN{}, dominio.ErrEANNoEncontrado
}

func (f *fuenteFotos) pedidos() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.pedido)
}

func (f *fuenteFotos) con(cod string) string {
	u := "https://fotos.invalid/" + f.nombre + "/" + cod + ".jpg"
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fotos[cod] = u
	return u
}

type entornoInternet struct {
	*entorno
	ca, ju, off, pc *fuenteFotos
	descargas       *falso.DescargadorFoto
	dir             string
}

func armarInternet(t *testing.T) *entornoInternet {
	t.Helper()
	e := &entornoInternet{entorno: nuevoEntorno(t, true), ca: nuevaFuente(fCA), ju: nuevaFuente(fJU),
		off: nuevaFuente(fOFF), pc: nuevaFuente(fPC), descargas: falso.NuevoDescargadorFoto(),
		dir: filepath.Join(t.TempDir(), "fotos")}
	e.svc.FijarFuentesEAN(e.off, e.pc)
	e.svc.FijarFuentesFoto(e.ca, e.ju)
	e.svc.FijarArchivosFoto(fotos.Nuevo(e.dir))
	e.svc.FijarDescargadorFotoEAN(e.descargas)
	t.Cleanup(e.svc.CerrarBusquedaFotos)
	return e
}

func (e *entornoInternet) conCodigo(nombre, cod string) dominio.Producto {
	e.t.Helper()
	p := e.normal(nombre, nil, nil, 100_000)
	if cod != "" {
		if _, err := e.svc.AgregarCodigo(conCaja(e.t), p.ID, cod, dominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
			e.t.Fatal(err)
		}
	}
	return p
}

func (e *entornoInternet) sql(q string, args ...any) int64 {
	e.t.Helper()
	r, err := e.base.Escritor().ExecContext(e.t.Context(), q, args...)
	if err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	id, _ := r.LastInsertId()
	return id
}

// vender deja n renglones vendidos del producto. La fecha la pone SQLite, que es con la que compara la consulta.
func (e *entornoInternet) vender(producto int64, n int) {
	e.t.Helper()
	const ahora = "strftime('%Y-%m-%dT%H:%M:%fZ', 'now')"
	turno := e.sql(`INSERT INTO caja_turno (usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
		VALUES (?, 1, 'ABIERTO', 0, `+ahora+`, `+ahora+`)`, e.dueno)
	venta := e.sql(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
		VALUES (1, ?, ?, 1, `+ahora+`, 'Confirmada', `+ahora+`)`, turno, e.dueno)
	for range n {
		e.sql(`INSERT INTO item_venta (venta_id, producto_id, tipo, descripcion, cantidad_milesimas,
			precio_unitario_centavos, importe_centavos, created_at) VALUES (?, ?, 'PRODUCTO', 'x', 1000, 100000, 100000, `+ahora+`)`, venta, producto)
	}
}

func (e *entornoInternet) estado() servicio.EstadoBusquedaFotos {
	e.t.Helper()
	est, err := e.svc.EstadoBusquedaFotos(conCaja(e.t))
	if err != nil {
		e.t.Fatal(err)
	}
	return est
}

func (e *entornoInternet) revisar(limite int) []servicio.FotoPorRevisar {
	e.t.Helper()
	fs, err := e.svc.FotosPorRevisar(conCaja(e.t), limite)
	if err != nil {
		e.t.Fatal(err)
	}
	return fs
}

func (e *entornoInternet) empezar() {
	e.t.Helper()
	if err := e.svc.EmpezarBusquedaFotos(conCaja(e.t)); err != nil {
		e.t.Fatal(err)
	}
}

// buscarTodo empieza y adelanta el tiempo simulado hasta que termina. Solo dentro de synctest.
func (e *entornoInternet) buscarTodo() {
	e.t.Helper()
	e.empezar()
	for i := 0; ; i++ {
		synctest.Wait()
		if !e.estado().Buscando {
			return
		}
		if i > 100 {
			e.t.Fatal("la búsqueda no termina")
		}
		time.Sleep(servicio.PausaBusquedaFotos) // tiempo simulado de la burbuja
	}
}

func opcion(cod, fuente, url string) servicio.OpcionFoto {
	lic := dominio.AtribucionDeFuenteEAN(fuente, "").Licencia
	return servicio.OpcionFoto{Codigo: cod, FotoSugeridaEAN: dominio.FotoSugeridaEAN{URL: url,
		AtribucionFoto: dominio.AtribucionFoto{Fuente: fuente, Licencia: lic}}}
}

// RF-56 ADR 0135 (punto 4): solo productos activos, sin foto, que no sean de precio libre y con un EAN válido,
// del más vendido al menos.
func TestBusquedaFotos_QueProductosRecorre(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := armarInternet(t)
		sinVentas := e.conCodigo("Sin ventas", eanDe(1))
		conFoto := e.conCodigo("Con foto", eanDe(2))
		baja := e.conCodigo("Dado de baja", eanDe(3))
		e.conCodigo("Código interno", "1234567")
		e.conCodigo("Sin código", "")
		masVendido := e.conCodigo("Más vendido", eanDe(5))
		e.sql("UPDATE producto SET foto_path = 'p1-aaaaaa.jpg' WHERE id = ?", conFoto.ID)
		if err := e.svc.BajaProducto(conCaja(t), baja.ID); err != nil {
			t.Fatal(err)
		}
		// El genérico «01» es de precio libre.
		e.sql("INSERT INTO codigo_barra (codigo, producto_id, created_at, updated_at) VALUES (?, ?, '2026-11-30T12:00:00.000Z', '2026-11-30T12:00:00.000Z')", eanDe(4), e.generico("01"))
		e.vender(masVendido.ID, 3)

		if est := e.estado(); est.SinBuscar != 2 || est.PorRevisar != 0 || est.Buscando {
			t.Errorf("antes = %+v; quiero 2 sin buscar", est)
		}
		e.buscarTodo()

		quiero := []string{eanDe(5), eanDe(1)}
		for _, f := range []*fuenteFotos{e.ca, e.ju, e.off} {
			if got := f.pedidos(); !reflect.DeepEqual(got, quiero) {
				t.Errorf("%s: pidió %v; quiero %v (del producto %d y del %d)", f.nombre, got, quiero, masVendido.ID, sinVentas.ID)
			}
		}
		if est := e.estado(); est != (servicio.EstadoBusquedaFotos{Revisados: 2, Total: 2}) {
			t.Errorf("después = %+v", est)
		}
	})
}

// RF-12 RF-56 ADR 0135 (puntos 3, 4 y 5): a Open Food Facts solo si los supermercados no la tienen; a Precios
// Claros nunca (no tiene fotos); Carrefour antes que Jumbo; ninguna foto se pone sola.
func TestBusquedaFotos_SupermercadosPrimeroYNadaSeGuardaSolo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := armarInternet(t)
		ambos := e.conCodigo("En los dos", eanDe(1))
		jumbo := e.conCodigo("Solo Jumbo", eanDe(2))
		off := e.conCodigo("Solo OFF", eanDe(3))
		nadie := e.conCodigo("En ninguno", eanDe(4))
		ca1, ju1 := e.ca.con(eanDe(1)), e.ju.con(eanDe(1))
		ju2 := e.ju.con(eanDe(2))
		e.off.con(eanDe(1))
		off3 := e.off.con(eanDe(3))

		e.buscarTodo()

		if got := e.off.pedidos(); !reflect.DeepEqual(got, []string{eanDe(3), eanDe(4)}) {
			t.Errorf("Open Food Facts pidió %v; quiero solo lo que no tienen los supermercados", got)
		}
		if got := e.pc.pedidos(); len(got) != 0 {
			t.Errorf("Precios Claros pidió %v; quiero nada", got)
		}
		todos := []string{eanDe(1), eanDe(2), eanDe(3), eanDe(4)}
		if got := e.ca.pedidos(); !reflect.DeepEqual(got, todos) {
			t.Errorf("Carrefour pidió %v", got)
		}
		quiero := []servicio.FotoPorRevisar{
			{ProductoID: ambos.ID, Nombre: ambos.Nombre, Opciones: []servicio.OpcionFoto{opcion(eanDe(1), fCA, ca1), opcion(eanDe(1), fJU, ju1)}},
			{ProductoID: jumbo.ID, Nombre: jumbo.Nombre, Opciones: []servicio.OpcionFoto{opcion(eanDe(2), fJU, ju2)}},
			{ProductoID: off.ID, Nombre: off.Nombre, Opciones: []servicio.OpcionFoto{opcion(eanDe(3), fOFF, off3)}},
		}
		if got := e.revisar(0); !reflect.DeepEqual(got, quiero) {
			t.Errorf("por revisar =\n%+v\nquiero\n%+v", got, quiero)
		}
		if got := e.revisar(2); !reflect.DeepEqual(got, quiero[:2]) {
			t.Errorf("por revisar con límite 2 = %+v", got)
		}
		if est := e.estado(); est != (servicio.EstadoBusquedaFotos{Revisados: 4, Total: 4, PorRevisar: 3}) {
			t.Errorf("estado = %+v", est)
		}
		for _, p := range []dominio.Producto{ambos, jumbo, off, nadie} {
			if n := e.contar("SELECT COUNT(*) FROM producto WHERE id = ? AND foto_path IS NULL", p.ID); n != 1 {
				t.Errorf("%s quedó con foto sin que nadie la aceptara", p.Nombre)
			}
		}
		if n := e.descargas.Llamadas(); n != 0 {
			t.Errorf("se bajaron %d fotos; quiero 0", n)
		}
		// Lo encontrado queda en la caché: volver a tocar no sale a la red.
		e.buscarTodo()
		if n := len(e.ca.pedidos()) + len(e.off.pedidos()); n != 6 {
			t.Errorf("la segunda búsqueda salió a la red (%d pedidos; quiero 6)", n)
		}
	})
}

// RF-56 ADR 0135 (punto 4): se corta a las 5 fallas seguidas; una respuesta en el medio vuelve a contar de cero.
func TestBusquedaFotos_CortaALasCincoFallas(t *testing.T) {
	casos := []struct {
		nombre      string
		productos   int
		contesta    []int // cuáles contestan (no encontrado); el resto falla
		consultados int
		sinConexion bool
	}{
		{"todo caído", 8, nil, 5, true},
		{"cuatro caídas, una respuesta y cuatro caídas", 9, []int{5}, 9, false},
		{"cuatro caídas y nada más", 4, nil, 4, false},
		{"cinco seguidas después de una respuesta", 8, []int{1}, 6, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				e := armarInternet(t)
				for _, f := range []*fuenteFotos{e.ca, e.ju, e.off} {
					f.falla = dominio.ErrEANSinConexion
					for _, n := range c.contesta {
						f.err[eanDe(n)] = dominio.ErrEANNoEncontrado
					}
				}
				for n := 1; n <= c.productos; n++ {
					e.conCodigo(fmt.Sprintf("Producto %d", n), eanDe(n))
				}
				e.buscarTodo()
				if n := len(e.ca.pedidos()); n != c.consultados {
					t.Errorf("productos consultados = %d; quiero %d", n, c.consultados)
				}
				est := e.estado()
				if est.SinConexion != c.sinConexion || est.Buscando || est.Total != c.productos {
					t.Errorf("estado = %+v; quiero sin_conexion %v", est, c.sinConexion)
				}
				// N-18: el que corta la búsqueda también se revisó.
				if est.Revisados != c.consultados {
					t.Errorf("revisados = %d; quiero %d", est.Revisados, c.consultados)
				}
				// Las fallas no se guardan: quedan para la próxima.
				if quiero := c.productos - len(c.contesta); est.SinBuscar != quiero {
					t.Errorf("sin buscar = %d; quiero %d", est.SinBuscar, quiero)
				}
			})
		})
	}
}

// RF-56 ADR 0135 (punto 4): uno cada 3 s.
func TestBusquedaFotos_UnoCadaTresSegundos(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := armarInternet(t)
		for n := 1; n <= 3; n++ {
			e.conCodigo(fmt.Sprintf("Producto %d", n), eanDe(n))
		}
		inicio := time.Now()
		e.empezar()
		synctest.Wait()
		if n := len(e.ca.pedidos()); n != 1 {
			t.Fatalf("al empezar consultó %d; quiero 1", n)
		}
		time.Sleep(3*time.Second - time.Millisecond) // tiempo simulado
		synctest.Wait()
		if n := len(e.ca.pedidos()); n != 1 {
			t.Fatalf("antes de los 3 s consultó %d; quiero 1", n)
		}
		time.Sleep(10 * time.Second)
		synctest.Wait()
		var desde []time.Duration
		for _, h := range e.ca.horas {
			desde = append(desde, h.Sub(inicio))
		}
		if quiero := []time.Duration{0, 3 * time.Second, 6 * time.Second}; !reflect.DeepEqual(desde, quiero) {
			t.Errorf("consultas a los %v; quiero %v", desde, quiero)
		}
	})
}

// RF-56 ADR 0135 (punto 4): tocar dos veces no la duplica; detener la frena; al volver a tocar continúa con lo
// que falta; con el servidor apagándose no arranca.
func TestBusquedaFotos_DetenerYContinuar(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := armarInternet(t)
		for n := 1; n <= 3; n++ {
			e.conCodigo(fmt.Sprintf("Producto %d", n), eanDe(n))
		}
		e.empezar()
		synctest.Wait()
		e.empezar()
		synctest.Wait()
		if n := len(e.ca.pedidos()); n != 1 {
			t.Fatalf("tocar dos veces: %d consultas; quiero 1", n)
		}
		e.svc.DetenerBusquedaFotos()
		if est := e.estado(); est.Buscando || est.SinConexion || est.Revisados != 1 || est.SinBuscar != 2 {
			t.Errorf("detenida = %+v", est)
		}
		time.Sleep(time.Minute) // tiempo simulado
		synctest.Wait()
		if n := len(e.ca.pedidos()); n != 1 {
			t.Fatalf("detenida siguió consultando (%d)", n)
		}
		e.buscarTodo()
		if got := e.ca.pedidos(); !reflect.DeepEqual(got, []string{eanDe(1), eanDe(2), eanDe(3)}) {
			t.Errorf("Carrefour pidió %v; quiero cada código una sola vez", got)
		}
		if est := e.estado(); est.Total != 2 || est.Revisados != 2 {
			t.Errorf("continuación = %+v; quiero 2 de 2", est)
		}

		e.conCodigo("Nuevo", eanDe(4))
		e.svc.CerrarBusquedaFotos()
		e.empezar()
		synctest.Wait()
		if n := len(e.ca.pedidos()); n != 3 {
			t.Errorf("cerrada volvió a consultar (%d)", n)
		}
	})
}

// RF-12 ADR 0135 (puntos 4 y 6): sin fuentes de foto (POS_EAN=falso o apagado) o con la llave de los
// supermercados apagada, no se los consulta ni se muestran sus fotos.
func TestBusquedaFotos_SinSupermercados(t *testing.T) {
	casos := []struct {
		nombre  string
		apagar  func(*entornoInternet)
		offPide []string
	}{
		{"sin fuentes de foto", func(e *entornoInternet) { e.svc.FijarFuentesFoto() }, []string{eanDe(1)}},
		{"llave apagada", func(e *entornoInternet) {
			e.svc.FijarFuenteEANPrendida(func(f string) bool { return f != fCA && f != fJU })
		}, []string{eanDe(1)}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				e := armarInternet(t)
				p := e.conCodigo("Producto", eanDe(1))
				e.ca.con(eanDe(1))
				e.ju.con(eanDe(1))
				c.apagar(e)
				e.buscarTodo()
				if _, err := e.svc.FotosSugeridasProducto(conCaja(t), p.ID); err == nil {
					t.Error("la ficha ofreció una foto de un supermercado apagado")
				}
				e.consultarEAN(eanDe(2))
				if n := len(e.ca.pedidos()) + len(e.ju.pedidos()); n != 0 {
					t.Errorf("salieron %d pedidos a los supermercados; quiero 0", n)
				}
				if got := e.off.pedidos(); !reflect.DeepEqual(got, append(c.offPide, eanDe(2))) {
					t.Errorf("Open Food Facts pidió %v", got)
				}
				if got := e.revisar(0); len(got) != 0 {
					t.Errorf("por revisar = %+v", got)
				}
			})
		})
	}
}

// RF-56 ADR 0135 (punto 5): lo descartado sale de la revisión, queda marcado en cache_ean, no se vuelve a
// buscar y se puede elegir igual desde la ficha.
func TestFotosInternet_Descartar(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := armarInternet(t)
		p := e.conCodigo("Producto", eanDe(1))
		otro := e.conCodigo("Otro", eanDe(2))
		url := e.ca.con(eanDe(1))
		url2 := e.ca.con(eanDe(2))
		e.buscarTodo()

		if err := e.svc.DescartarFotosSugeridas(conCaja(t), p.ID); err != nil {
			t.Fatal(err)
		}
		quiero := []servicio.FotoPorRevisar{{ProductoID: otro.ID, Nombre: "Otro", Opciones: []servicio.OpcionFoto{opcion(eanDe(2), fCA, url2)}}}
		if got := e.revisar(0); !reflect.DeepEqual(got, quiero) {
			t.Errorf("por revisar = %+v; quiero solo el otro", got)
		}
		if est := e.estado(); est.PorRevisar != 1 || est.SinBuscar != 0 {
			t.Errorf("estado = %+v", est)
		}
		var raw string
		if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT respuesta_json FROM cache_ean WHERE codigo = ?", eanDe(1)).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(raw, `"descartada":true`); n != 1 {
			t.Errorf("respuesta_json = %s; quiero una sola marca «descartada»", raw)
		}

		antes := len(e.ca.pedidos()) + len(e.ju.pedidos()) + len(e.off.pedidos())
		e.buscarTodo()
		if n := len(e.ca.pedidos()) + len(e.ju.pedidos()) + len(e.off.pedidos()); n != antes {
			t.Errorf("volvió a buscar lo descartado (%d pedidos, antes %d)", n, antes)
		}
		ops, err := e.svc.FotosSugeridasProducto(conCaja(t), p.ID)
		if err != nil || !reflect.DeepEqual(ops, []servicio.OpcionFoto{opcion(eanDe(1), fCA, url)}) {
			t.Errorf("la ficha = %+v, %v; quiero la foto descartada", ops, err)
		}
		if got := e.revisar(0); !reflect.DeepEqual(got, quiero) {
			t.Errorf("mirar la ficha la devolvió a la revisión: %+v", got)
		}
	})
}

// RF-12 ADR 0135 (puntos 1 y 3): en el alta los supermercados se consultan a la vez que la cadena, su foto va
// primero y no completan nombre ni marca.
func TestAlta_FotoDeSupermercado(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := armarInternet(t)
		// Cada lado espera al otro: si fueran uno después del otro, la burbuja quedaría trabada.
		enSuper, enCadena := make(chan struct{}), make(chan struct{})
		e.svc.FijarFuentesFoto(&alConsultar{e.ca, func() { close(enSuper); <-enCadena }}, e.ju)
		e.svc.FijarFuentesEAN(&alConsultar{e.off, func() { close(enCadena); <-enSuper }})
		url := e.ca.con(eanDe(1))
		e.ju.con(eanDe(1))
		e.off.con(eanDe(1))

		r := e.consultarEAN(eanDe(1))
		foto := opcion(eanDe(1), fCA, url).FotoSugeridaEAN
		if r.Nombre != "Nombre de "+fOFF || r.FuenteNombre != fOFF || r.Foto == nil || *r.Foto != foto {
			t.Errorf("alta = %+v (foto %+v); quiero el nombre de Open Food Facts y la foto de Carrefour", r, r.Foto)
		}
	})
}

// RF-12 ADR 0135 (punto 1): solo la foto. Si la cadena no encuentra el código, el supermercado no completa nombre ni
// marca, pero su foto se ofrece igual (B-051).
func TestAlta_SupermercadoNoCompletaDatos(t *testing.T) {
	e := armarInternet(t)
	e.ca.con(eanDe(1))
	r := e.consultarEAN(eanDe(1))
	foto := opcion(eanDe(1), fCA, "https://fotos.invalid/"+fCA+"/"+eanDe(1)+".jpg").FotoSugeridaEAN
	if r.Estado != dominio.EstadoEANNoEncontrado || r.Nombre != "" || r.Marca != "" || r.Foto == nil || *r.Foto != foto {
		t.Errorf("alta = %+v (foto %+v); quiero no encontrado, sin datos y con la foto", r, r.Foto)
	}
	// Con la cadena sin conexión, la foto también llega.
	e.off.falla, e.pc.falla = dominio.ErrEANSinConexion, dominio.ErrEANSinConexion
	e.ca.con(eanDe(2))
	if r := e.consultarEAN(eanDe(2)); r.Estado != dominio.EstadoEANSinConexion || r.Foto == nil {
		t.Errorf("sin conexión = %+v; quiero la foto", r)
	}
}

// alConsultar hace algo antes de delegar en la fuente.
type alConsultar struct {
	*fuenteFotos
	antes func()
}

func (a *alConsultar) Consultar(ctx context.Context, ean string) (dominio.ResultadoEAN, error) {
	a.antes()
	return a.fuenteFotos.Consultar(ctx, ean)
}

// N-17: que falle un supermercado no cuenta como falla si el otro contestó.
func TestBusquedaFotos_UnSupermercadoCaidoNoCorta(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := armarInternet(t)
		e.svc.FijarFuentesEAN(e.pc) // Open Food Facts apagado
		e.ju.falla = dominio.ErrEANSinConexion
		for n := 1; n <= 8; n++ {
			e.conCodigo(fmt.Sprintf("Producto %d", n), eanDe(n))
		}
		e.buscarTodo()
		if est := e.estado(); est.SinConexion || est.Revisados != 8 || len(e.ca.pedidos()) != 8 {
			t.Errorf("estado = %+v, %d pedidos; quiero los 8 sin cortar", est, len(e.ca.pedidos()))
		}
	})
}

// N-19: descartar la foto de un producto que no existe no es un éxito.
func TestFotosInternet_DescartarInexistente(t *testing.T) {
	e := armarInternet(t)
	if err := e.svc.DescartarFotosSugeridas(conCaja(t), 9999); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("err = %v; quiero ErrNoExiste", err)
	}
}

type fuenteConPanico struct{ *fuenteFotos }

func (fuenteConPanico) Consultar(context.Context, string) (dominio.ResultadoEAN, error) {
	panic("falla provocada")
}

// B-056: una fuente que revienta cuenta como que no contestó; las demás siguen y el programa también.
func TestAlta_PanicoEnUnaFuenteDeFotos(t *testing.T) {
	e := armarInternet(t)
	url := e.ju.con(eanDe(1))
	e.svc.FijarFuentesFoto(fuenteConPanico{e.ca}, e.ju)
	r := e.consultarEAN(eanDe(1))
	if r.Foto == nil || *r.Foto != opcion(eanDe(1), fJU, url).FotoSugeridaEAN {
		t.Errorf("foto = %+v; quiero la de Jumbo", r.Foto)
	}
}
