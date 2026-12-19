// RF-12 y CP-13: ConsultarEAN del servicio del catálogo: código ya cargado →
// existe_producto; caché local en CACHE_EAN (lo encontrado no vence, "no
// encontrado" vence a 30 días, las fallas de red no se guardan); sin internet
// o con la consulta apagada, el alta sigue (sin_conexion). Plan T-PC1-20,
// "Diseño > Servicio EAN" y "Plan de pruebas" tanda A. Reloj falso, base en
// t.TempDir() y el adaptador falso (nunca Open Food Facts real).
package servicio_test

import (
	"reflect"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/falso"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
)

// El falso cumple el puerto.
var _ servicio.ConsultorEAN = (*falso.ConsultorEAN)(nil)

const dia = 24 * time.Hour

// entornoEAN arma el servicio con el consultor falso en modo normal.
func entornoEAN(t *testing.T) (*entorno, *falso.ConsultorEAN) {
	t.Helper()
	e := nuevoEntorno(t, true)
	f := falso.NuevoConsultorEAN(falso.ModoNormal)
	e.svc.FijarConsultorEAN(f)
	return e, f
}

func (e *entorno) consultarEAN(codigo string) dominio.RespuestaEAN {
	e.t.Helper()
	r, err := e.svc.ConsultarEAN(conCaja(e.t), codigo)
	if err != nil {
		e.t.Fatalf("ConsultarEAN(%s): %v", codigo, err)
	}
	return r
}

// filaCache lee la fila de cache_ean; ok=false si no hay.
func (e *entorno) filaCache(codigo string) (fuente, consultado string, encontrado *int64, ok bool) {
	e.t.Helper()
	n := e.contar("SELECT count(*) FROM cache_ean WHERE codigo = ?", codigo)
	if n == 0 {
		return "", "", nil, false
	}
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT fuente, consultado_en, json_extract(respuesta_json, '$.fuentes.falso.encontrado') FROM cache_ean WHERE codigo = ?",
		codigo).Scan(&fuente, &consultado, &encontrado); err != nil {
		e.t.Fatal(err)
	}
	return fuente, consultado, encontrado, true
}

// Constantes del falso y del dominio que usan las pruebas de punta a punta.
func TestConsultarEAN_Constantes(t *testing.T) {
	for _, c := range []string{falso.EANEncontrado, falso.EANNoEncontrado, falso.EANSinConexion} {
		if !dominio.EsEANConsultable(c) {
			t.Errorf("el EAN %s del falso no es consultable (dígito verificador)", c)
		}
	}
	if falso.EANEncontrado != "7790000000010" || falso.EANNoEncontrado != "7790000000997" || falso.EANSinConexion != "7790000000508" {
		t.Errorf("EAN del falso = %s, %s, %s; quiero 7790000000010, 7790000000997, 7790000000508",
			falso.EANEncontrado, falso.EANNoEncontrado, falso.EANSinConexion)
	}
	if dominio.VencimientoEANNoEncontrado != 30*dia {
		t.Errorf("VencimientoEANNoEncontrado = %v; quiero 30 días", dominio.VencimientoEANNoEncontrado)
	}
}

// RF-12 CP-13 @PC-1: EAN nuevo con internet → nombre (con la cantidad) y
// marca para autocompletar; queda en la caché y la segunda consulta no sale
// a la red.
func TestConsultarEAN_CP13(t *testing.T) {
	e, f := entornoEAN(t)

	r := e.consultarEAN(falso.EANEncontrado)
	quiero := dominio.RespuestaEAN{
		Estado:   dominio.EstadoEANEncontrado,
		Nombre:   "Galletitas de agua 300 g",
		Marca:    "Marca Ejemplo",
		Cantidad: "300 g",
		Fuente:   "falso",
		// T-DIS-22 (ADR 0080): de dónde vino cada dato y la foto sugerida.
		FuenteNombre: "falso", FuenteMarca: "falso", FuenteCantidad: "falso",
		Foto: &dominio.FotoSugeridaEAN{URL: falso.FotoEncontrado,
			AtribucionFoto: dominio.AtribucionFoto{Fuente: "falso", Enlace: falso.FichaEncontrado}},
	}
	if !reflect.DeepEqual(r, quiero) {
		t.Fatalf("primera consulta = %+v; quiero %+v", r, quiero)
	}
	if n := f.Llamadas(); n != 1 {
		t.Fatalf("el puerto recibió %d llamadas; quiero 1", n)
	}
	fuente, consultado, _, ok := e.filaCache(falso.EANEncontrado)
	if !ok || fuente != "falso" || consultado != db.Fecha(inicio) {
		t.Errorf("cache_ean = (%q, %q, %v); quiero (falso, %s)", fuente, consultado, ok, db.Fecha(inicio))
	}
	// Solo los campos pedidos a la fuente, en su entrada (formato v2, ADR 0080).
	if n := e.contar(`SELECT count(*) FROM cache_ean WHERE codigo = ?
		AND json_extract(respuesta_json, '$.v') = 2
		AND json_extract(respuesta_json, '$.fuentes.falso.product_name_es') = 'Galletitas de agua'
		AND json_extract(respuesta_json, '$.fuentes.falso.brands') = 'Marca Ejemplo'
		AND json_extract(respuesta_json, '$.fuentes.falso.quantity') = '300 g'
		AND json_type(respuesta_json, '$.fuentes.falso.categories') IS NULL`, falso.EANEncontrado); n != 1 {
		t.Error("cache_ean.respuesta_json no guarda los campos pedidos (product_name_es, brands, quantity)")
	}

	// Lo encontrado no vence: un año después sigue saliendo de la caché.
	e.reloj.Avanzar(400 * dia)
	r2 := e.consultarEAN(falso.EANEncontrado)
	quiero.DesdeCache = true
	if !reflect.DeepEqual(r2, quiero) {
		t.Errorf("segunda consulta = %+v; quiero %+v", r2, quiero)
	}
	if n := f.Llamadas(); n != 1 {
		t.Errorf("el puerto recibió %d llamadas; quiero 1 (la segunda sale de la caché)", n)
	}
}

// RF-12: si el código ya está cargado en un producto, no se consulta la red.
func TestConsultarEAN_ExisteProducto(t *testing.T) {
	e, f := entornoEAN(t)
	p := e.crear(e.yerba("4001"))
	if _, err := e.svc.AgregarCodigo(conCaja(t), p.ID, falso.EANEncontrado, dominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		t.Fatal(err)
	}
	r := e.consultarEAN(falso.EANEncontrado)
	if r.Estado != dominio.EstadoEANExisteProducto || r.ProductoID != p.ID {
		t.Errorf("ConsultarEAN = %+v; quiero existe_producto con producto %d", r, p.ID)
	}
	if n := f.Llamadas(); n != 0 {
		t.Errorf("el puerto recibió %d llamadas; quiero 0", n)
	}
	if _, _, _, ok := e.filaCache(falso.EANEncontrado); ok {
		t.Error("existe_producto escribió la caché")
	}
}

// RF-12: PLU, genéricos, códigos internos y EAN con dígito mal no se
// consultan (no_consultable, sin red ni caché). Lo que no es un código de
// barras (letras, más de 20 dígitos, vacío) es datos_invalidos.
func TestConsultarEAN_NoConsultable(t *testing.T) {
	e, f := entornoEAN(t)
	for _, c := range []string{"101", "05", "1234", "7790000000017", "779000000001"} {
		if r := e.consultarEAN(c); r.Estado != dominio.EstadoEANNoConsultable {
			t.Errorf("ConsultarEAN(%s) = %+v; quiero no_consultable", c, r)
		}
	}
	for _, c := range []string{"", "abc", "7790000 000010", "123456789012345678901"} {
		_, err := e.svc.ConsultarEAN(conCaja(t), c)
		quiereCodigo(t, err, dominio.CodigoDatosInvalidos)
	}
	if n := f.Llamadas(); n != 0 {
		t.Errorf("el puerto recibió %d llamadas; quiero 0", n)
	}
	if n := e.contar("SELECT count(*) FROM cache_ean"); n != 0 {
		t.Errorf("cache_ean tiene %d filas; quiero 0", n)
	}
}

// RF-12: "no encontrado" se guarda como {"encontrado":false} y vence a los
// 30 días: a los 29 días no consulta; a los 30 días + 1 s vuelve al puerto y
// refresca la misma fila (upsert).
func TestConsultarEAN_NoEncontradoVence(t *testing.T) {
	e, f := entornoEAN(t)

	r := e.consultarEAN(falso.EANNoEncontrado)
	if r != (dominio.RespuestaEAN{Estado: dominio.EstadoEANNoEncontrado, Fuente: "falso"}) {
		t.Fatalf("primera consulta = %+v; quiero no_encontrado sin datos", r)
	}
	fuente, consultado, encontrado, ok := e.filaCache(falso.EANNoEncontrado)
	if !ok || fuente != "falso" || consultado != db.Fecha(inicio) || encontrado == nil || *encontrado != 0 {
		t.Fatalf("cache_ean = (%q, %q, encontrado=%s, %v); quiero (falso, %s, false)",
			fuente, consultado, val(encontrado), ok, db.Fecha(inicio))
	}

	e.reloj.Avanzar(29 * dia)
	r = e.consultarEAN(falso.EANNoEncontrado)
	if r.Estado != dominio.EstadoEANNoEncontrado || !r.DesdeCache {
		t.Errorf("a los 29 días = %+v; quiero no_encontrado desde la caché", r)
	}
	if n := f.Llamadas(); n != 1 {
		t.Errorf("a los 29 días el puerto recibió %d llamadas; quiero 1", n)
	}

	e.reloj.Avanzar(dia + time.Second) // 30 días + 1 s desde la consulta
	r = e.consultarEAN(falso.EANNoEncontrado)
	if r.Estado != dominio.EstadoEANNoEncontrado || r.DesdeCache {
		t.Errorf("a los 30 días + 1 s = %+v; quiero no_encontrado recién consultado", r)
	}
	if n := f.Llamadas(); n != 2 {
		t.Errorf("a los 30 días + 1 s el puerto recibió %d llamadas; quiero 2", n)
	}
	if n := e.contar("SELECT count(*) FROM cache_ean WHERE codigo = ?", falso.EANNoEncontrado); n != 1 {
		t.Errorf("cache_ean tiene %d filas del código; quiero 1 (upsert)", n)
	}
	if _, c, _, _ := e.filaCache(falso.EANNoEncontrado); c != db.Fecha(e.reloj.Ahora()) {
		t.Errorf("consultado_en = %s; quiero %s (refrescado)", c, db.Fecha(e.reloj.Ahora()))
	}

	// Si en la nueva consulta aparece, la fila pasa a encontrado y deja de vencer.
	e.reloj.Avanzar(31 * dia)
	f.FijarModo(falso.ModoNormal)
	f.Agregar(dominio.ResultadoEAN{Codigo: falso.EANNoEncontrado, NombreES: "Fideos tirabuzón", Marca: "Don Vicente", Cantidad: "500 g"})
	r = e.consultarEAN(falso.EANNoEncontrado)
	if r.Estado != dominio.EstadoEANEncontrado || r.Nombre != "Fideos tirabuzón 500 g" || r.DesdeCache {
		t.Errorf("después de vencer y aparecer = %+v; quiero encontrado", r)
	}
	if _, _, enc, _ := e.filaCache(falso.EANNoEncontrado); enc != nil {
		t.Errorf("cache_ean sigue marcada encontrado=%s", val(enc))
	}
}

// RF-12, offline primero: sin conexión no se escribe la caché y la próxima
// consulta vuelve a intentar.
func TestConsultarEAN_SinConexionNoCachea(t *testing.T) {
	e, f := entornoEAN(t)
	for i := 1; i <= 2; i++ {
		r := e.consultarEAN(falso.EANSinConexion)
		if r != (dominio.RespuestaEAN{Estado: dominio.EstadoEANSinConexion}) {
			t.Errorf("consulta %d = %+v; quiero sin_conexion sin datos", i, r)
		}
		if n := f.Llamadas(); n != i {
			t.Errorf("consulta %d: el puerto recibió %d llamadas; quiero %d", i, n, i)
		}
	}
	if n := e.contar("SELECT count(*) FROM cache_ean"); n != 0 {
		t.Errorf("cache_ean tiene %d filas; quiero 0", n)
	}

	// Modo sin_conexion del falso: cualquier EAN, aunque esté en el mapa.
	f.FijarModo(falso.ModoSinConexion)
	if r := e.consultarEAN(falso.EANEncontrado); r.Estado != dominio.EstadoEANSinConexion {
		t.Errorf("modo sin_conexion = %+v; quiero sin_conexion", r)
	}
	// Modo no_encontrado del falso: cualquier EAN.
	f.FijarModo(falso.ModoNoEncontrado)
	if r := e.consultarEAN(falso.EANEncontrado); r.Estado != dominio.EstadoEANNoEncontrado {
		t.Errorf("modo no_encontrado = %+v; quiero no_encontrado", r)
	}
}

// RF-12: POS_EAN=apagado (o sin consultor) → sin_conexion; la caché vigente
// se sigue usando.
func TestConsultarEAN_Apagado(t *testing.T) {
	t.Run("falso en modo apagado", func(t *testing.T) {
		e, f := entornoEAN(t)
		e.consultarEAN(falso.EANNoEncontrado) // queda en la caché
		f.FijarModo(falso.ModoApagado)
		if r := e.consultarEAN(falso.EANEncontrado); r != (dominio.RespuestaEAN{Estado: dominio.EstadoEANSinConexion}) {
			t.Errorf("apagado = %+v; quiero sin_conexion", r)
		}
		if _, _, _, ok := e.filaCache(falso.EANEncontrado); ok {
			t.Error("apagado escribió la caché")
		}
		if r := e.consultarEAN(falso.EANNoEncontrado); r.Estado != dominio.EstadoEANNoEncontrado || !r.DesdeCache {
			t.Errorf("apagado con caché vigente = %+v; quiero no_encontrado desde la caché", r)
		}
	})
	t.Run("servicio sin consultor", func(t *testing.T) {
		e := nuevoEntorno(t, true)
		if r := e.consultarEAN(falso.EANEncontrado); r != (dominio.RespuestaEAN{Estado: dominio.EstadoEANSinConexion}) {
			t.Errorf("sin consultor = %+v; quiero sin_conexion", r)
		}
	})
}
