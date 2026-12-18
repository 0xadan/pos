// API de búsqueda (A, M, B) y consultor de precios (V) de la caja: GET
// /api/caja/busqueda y GET /api/caja/consultor/{codigo}, montadas bajo
// servidor.ProtegerOrigen y sesion.Exigir (RNF-04, ADR 0010). RF-01, RF-20
// (búsqueda con turno), RF-30 (V sin turno y sin sumar), RN-20, RF-34,
// RF-63, RNF-12 (enteros *_centavos, sin decimales). Plan T-PC1-13 ("API").
// GET /api/caja/ticket/codigo/{codigo} no cambia (ADR 0014; lo sigue
// probando ticket_test.go). T-PC1-13.
//
// Contrato que asumen estas pruebas (backend/internal/pos/adaptadores/http):
//
//   - GET /api/caja/busqueda?tipo=articulo|nombre|referencia&texto=…
//     200 {"resultados":[FilaJSON…],"hay_mas":bool}; "resultados" nunca null.
//     FilaJSON: {"producto_id","nombre","marca"(string|null),"tipo",
//     "precio_venta_centavos"(int|null),"precio_kg_centavos"(int|null),
//     "codigo_generico"(string|null),"plu"(int|null),"referencia"(string|null),
//     "codigo"(string|null),"codigo_exacto"(bool),"unidades_por_pack"(int),
//     "precio_pack_centavos"(int|null),"rubro_nombre","categoria_nombre"}.
//     400 datos_invalidos (texto vacío/ausente o > 100, tipo inválido/ausente);
//     409 sin_turno.
//   - GET /api/caja/consultor/{codigo}?origen=teclado|lector  (sin turno)
//     200 {"producto":{"producto_id","nombre","tipo","codigo_generico","plu",
//     "precio_venta_centavos","precio_kg_centavos","rubro_id","rubro_nombre",
//     "categoria_nombre","codigo"(el pedido),"unidades_por_pack",
//     "precio_pack_centavos"}}.
//     404 codigo_inexistente / generico_no_cargado / plu_no_cargado;
//     400 datos_invalidos (código mal formado u origen inválido).
//   - Ambas: 401 sin_sesion sin cookie, 403 con Origin ajeno, 405 con otro método.
package http_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	catdominio "pos/backend/internal/catalogo/dominio"
	posdominio "pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
)

type filaBusquedaJSON struct {
	ProductoID          int64   `json:"producto_id"`
	Nombre              string  `json:"nombre"`
	Marca               *string `json:"marca"`
	Tipo                string  `json:"tipo"`
	PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
	PrecioKgCentavos    *int64  `json:"precio_kg_centavos"`
	CodigoGenerico      *string `json:"codigo_generico"`
	PLU                 *int64  `json:"plu"`
	Referencia          *string `json:"referencia"`
	Codigo              *string `json:"codigo"`
	CodigoExacto        bool    `json:"codigo_exacto"`
	UnidadesPorPack     int64   `json:"unidades_por_pack"`
	PrecioPackCentavos  *int64  `json:"precio_pack_centavos"`
	RubroNombre         string  `json:"rubro_nombre"`
	CategoriaNombre     string  `json:"categoria_nombre"`
}

type respuestaBusquedaJSON struct {
	Resultados []filaBusquedaJSON `json:"resultados"`
	HayMas     *bool              `json:"hay_mas"`
}

type productoConsultorJSON struct {
	ProductoID          int64   `json:"producto_id"`
	Nombre              string  `json:"nombre"`
	Tipo                string  `json:"tipo"`
	CodigoGenerico      *string `json:"codigo_generico"`
	PLU                 *int64  `json:"plu"`
	PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
	PrecioKgCentavos    *int64  `json:"precio_kg_centavos"`
	RubroID             int64   `json:"rubro_id"`
	RubroNombre         string  `json:"rubro_nombre"`
	CategoriaNombre     string  `json:"categoria_nombre"`
	Codigo              string  `json:"codigo"`
	UnidadesPorPack     int64   `json:"unidades_por_pack"`
	PrecioPackCentavos  *int64  `json:"precio_pack_centavos"`
}

var conDecimales = regexp.MustCompile(`":\s*-?\d+\.\d+`)

type codigoSemilla struct {
	cod        string
	unidades   int64
	precioPack *int64
}

// sembrarCompleto da de alta un NORMAL con marca, referencia y códigos
// (unidades > 1 = pack con precioPack).
func (a *api) sembrarCompleto(nombre string, marca, ref *string, precio int64, codigos ...codigoSemilla) int64 {
	a.t.Helper()
	ctx := sesion.ConDispositivo(a.t.Context(), cajaPC)
	pVal := dinero.Centavos(precio)
	p, err := a.cat.CrearProducto(ctx, catdominio.DatosProducto{
		Referencia: ref, Nombre: nombre, Marca: marca, CategoriaID: a.categoriaGeneral(),
		Tipo: catdominio.TipoNormal, CostoCentavos: 10_000, PrecioVentaCentavos: &pVal,
	})
	if err != nil {
		a.t.Fatal(err)
	}
	for _, c := range codigos {
		d := catdominio.DatosCodigoBarra{UnidadesPorPack: c.unidades}
		if c.precioPack != nil {
			pp := dinero.Centavos(*c.precioPack)
			d.PrecioPackCentavos = &pp
		}
		if _, err := a.cat.AgregarCodigo(ctx, p.ID, c.cod, d); err != nil {
			a.t.Fatal(err)
		}
	}
	return p.ID
}

func sp(s string) *string { return &s }
func ip(v int64) *int64   { return &v }

func rutaBusqueda(tipo, texto string) string {
	return "/api/caja/busqueda?" + url.Values{"tipo": {tipo}, "texto": {texto}}.Encode()
}

func (a *api) buscar(tipo, texto string) respuestaBusquedaJSON {
	a.t.Helper()
	r := a.get(rutaBusqueda(tipo, texto)).quiere(a.t, http.StatusOK)
	if conDecimales.Match(r.cuerpo) {
		a.t.Errorf("búsqueda con decimales: %s", r.cuerpo)
	}
	if strings.Contains(string(r.cuerpo), `"resultados":null`) {
		a.t.Errorf("resultados null: %s", r.cuerpo)
	}
	var out respuestaBusquedaJSON
	if err := json.Unmarshal(r.cuerpo, &out); err != nil {
		a.t.Fatal(err)
	}
	if out.HayMas == nil || out.Resultados == nil {
		a.t.Fatalf("respuesta sin resultados/hay_mas: %s", r.cuerpo)
	}
	return out
}

// RNF-04 ADR 0010: sesión, Origin propio y método.
func TestRutasBusquedaConsultor_SesionOrigenMetodo(t *testing.T) {
	a := nuevaAPI(t, true)
	vacio := `{}`
	for _, ruta := range []string{rutaBusqueda("nombre", "yerba"), "/api/caja/consultor/7790895000997?origen=lector"} {
		t.Run("sin sesión "+ruta, func(t *testing.T) {
			r := a.hacer(pedido{metodo: "GET", ruta: ruta, sinCookie: true}).quiere(t, http.StatusUnauthorized)
			if cod := r.codigoError(t); cod != "sin_sesion" || !strings.Contains(string(r.cuerpo), msjSinSesion) {
				t.Errorf("error = %s; quiero sin_sesion", r.cuerpo)
			}
		})
		t.Run("Origin ajeno "+ruta, func(t *testing.T) {
			a.hacer(pedido{metodo: "GET", ruta: ruta, cabeceras: map[string]string{"Origin": "http://evil.example"}}).
				quiere(t, http.StatusForbidden)
		})
		for _, m := range []string{"POST", "PUT", "DELETE"} {
			t.Run(m+" "+ruta, func(t *testing.T) {
				a.hacer(pedido{metodo: m, ruta: ruta, cuerpo: &vacio,
					cabeceras: map[string]string{"Origin": "http://" + hostPropio}}).quiere(t, http.StatusMethodNotAllowed)
			})
		}
	}
}

// RF-01 RF-20 RF-34 RF-63 RNF-12: forma de la respuesta, centavos enteros y errores.
func TestGetBusqueda_200YErrores(t *testing.T) {
	sin := nuevaAPI(t, false)
	if cod := sin.get(rutaBusqueda("nombre", "yerba")).quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("sin turno = %s; quiero sin_turno", cod)
	}

	a := nuevaAPI(t, true)
	yerba := a.sembrarCompleto("Yerba Mate 1 kg", sp("Playadito"), sp("9101"), 450_000, codigoSemilla{"7793704000928", 1, nil})
	cerveza := a.sembrarCompleto("Cerveza lata 473", nil, nil, 100_000,
		codigoSemilla{"7792799000011", 1, nil}, codigoSemilla{"7792799000028", 6, ip(500_000)})
	jamonID := a.sembrarPesable("Jamón cocido", 101, 1_200_000, a.categoriaPorNombre("Fiambrería", "Fiambrería"))

	r := a.buscar("nombre", "playadito")
	if len(r.Resultados) != 1 || *r.HayMas {
		t.Fatalf("playadito = %+v", r)
	}
	f := r.Resultados[0]
	if f.ProductoID != yerba || f.Nombre != "Yerba Mate 1 kg" || f.Marca == nil || *f.Marca != "Playadito" || f.Tipo != "NORMAL" ||
		f.PrecioVentaCentavos == nil || *f.PrecioVentaCentavos != 450_000 || f.PrecioKgCentavos != nil ||
		f.Referencia == nil || *f.Referencia != "9101" || f.Codigo == nil || *f.Codigo != "7793704000928" ||
		f.CodigoExacto || f.UnidadesPorPack != 1 || f.PrecioPackCentavos != nil ||
		f.RubroNombre != "Almacén" || f.CategoriaNombre != "General" {
		t.Errorf("fila yerba = %+v", f)
	}

	// Texto con espacios, acentos y caracteres de URL (& # ?): llega entero.
	if r := a.buscar("nombre", "jamón cocido"); len(r.Resultados) != 1 || r.Resultados[0].ProductoID != jamonID ||
		r.Resultados[0].PLU == nil || *r.Resultados[0].PLU != 101 || r.Resultados[0].PrecioKgCentavos == nil ||
		*r.Resultados[0].PrecioKgCentavos != 1_200_000 || r.Resultados[0].Tipo != "PESABLE" {
		t.Errorf("jamón cocido = %+v", r.Resultados)
	}
	if r := a.buscar("nombre", "yerba&tipo=referencia#x"); len(r.Resultados) != 0 {
		t.Errorf("texto con & y # = %+v; quiero vacío (se busca el texto entero)", r.Resultados)
	}

	r = a.buscar("articulo", "7792799000028")
	if len(r.Resultados) != 1 {
		t.Fatalf("A pack = %+v", r)
	}
	if p := r.Resultados[0]; p.ProductoID != cerveza || !p.CodigoExacto || p.Codigo == nil || *p.Codigo != "7792799000028" ||
		p.UnidadesPorPack != 6 || p.PrecioPackCentavos == nil || *p.PrecioPackCentavos != 500_000 {
		t.Errorf("fila pack = %+v", p)
	}

	if r := a.buscar("referencia", "9101"); len(r.Resultados) != 1 || r.Resultados[0].ProductoID != yerba {
		t.Errorf("B 9101 = %+v", r.Resultados)
	}
	if r := a.buscar("nombre", "zzz"); len(r.Resultados) != 0 || *r.HayMas {
		t.Errorf("zzz = %+v; quiero [] y false", r)
	}

	for _, ruta := range []string{
		rutaBusqueda("nombre", ""),
		rutaBusqueda("nombre", strings.Repeat("a", 101)),
		rutaBusqueda("stock", "yerba"),
		"/api/caja/busqueda?texto=yerba",
		"/api/caja/busqueda?tipo=nombre",
		"/api/caja/busqueda",
	} {
		if cod := a.get(ruta).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
			t.Errorf("%s = %s; quiero datos_invalidos", ruta, cod)
		}
	}
}

func (a *api) consultar(cod, origen string) productoConsultorJSON {
	a.t.Helper()
	r := a.get("/api/caja/consultor/"+cod+"?origen="+origen).quiere(a.t, http.StatusOK)
	if conDecimales.Match(r.cuerpo) {
		a.t.Errorf("consultor con decimales: %s", r.cuerpo)
	}
	var out struct {
		Producto *productoConsultorJSON `json:"producto"`
	}
	if err := json.Unmarshal(r.cuerpo, &out); err != nil || out.Producto == nil {
		a.t.Fatalf("consultor %s: %s (%v)", cod, r.cuerpo, err)
	}
	return *out.Producto
}

// RF-30 RN-20 RF-34 RF-63 RNF-12: V sin turno; 404 y 400.
func TestGetConsultor_200YErrores_RN20(t *testing.T) {
	a := nuevaAPI(t, false) // sin turno: V anda igual (hueco 13)
	a.sembrarCompleto("Coca-Cola 2.25L", nil, sp("4500"), 150_000, codigoSemilla{"7790895000997", 1, nil})
	cerveza := a.sembrarCompleto("Cerveza lata 473", nil, nil, 100_000, codigoSemilla{"7792799000028", 6, ip(500_000)})
	catFiam := a.categoriaPorNombre("Fiambrería", "Fiambrería")
	jamonID := a.sembrarPesable("Jamón cocido", 101, 1_200_000, catFiam)
	a.sembrarPesable("Salame sin precio", 105, 0, catFiam)

	c := a.consultar("7790895000997", "lector")
	if c.Nombre != "Coca-Cola 2.25L" || c.Tipo != "NORMAL" || c.PrecioVentaCentavos == nil || *c.PrecioVentaCentavos != 150_000 ||
		c.Codigo != "7790895000997" || c.UnidadesPorPack != 1 || c.PrecioPackCentavos != nil || c.RubroNombre != "Almacén" {
		t.Errorf("coca = %+v", c)
	}
	p := a.consultar("7792799000028", "teclado")
	if p.ProductoID != cerveza || p.UnidadesPorPack != 6 || p.PrecioPackCentavos == nil || *p.PrecioPackCentavos != 500_000 ||
		p.PrecioVentaCentavos == nil || *p.PrecioVentaCentavos != 100_000 || p.Codigo != "7792799000028" {
		t.Errorf("pack = %+v", p)
	}
	g := a.consultar("02", "teclado")
	if g.Nombre != "Pan" || g.Tipo != "PRECIO_LIBRE" || g.CodigoGenerico == nil || *g.CodigoGenerico != "02" || g.Codigo != "02" {
		t.Errorf("02 = %+v", g)
	}
	j := a.consultar("101", "teclado")
	if j.ProductoID != jamonID || j.Tipo != "PESABLE" || j.PLU == nil || *j.PLU != 101 || j.PrecioKgCentavos == nil ||
		*j.PrecioKgCentavos != 1_200_000 || j.RubroNombre != "Fiambrería" || j.CategoriaNombre != "Fiambrería" {
		t.Errorf("101 = %+v", j)
	}
	if s := a.consultar("105", "teclado"); s.Nombre != "Salame sin precio" || (s.PrecioKgCentavos != nil && *s.PrecioKgCentavos > 0) {
		t.Errorf("105 sin precio = %+v; quiero 200 con $/kg null o 0", s)
	}
	if r := a.consultar("4500", "teclado"); r.Nombre != "Coca-Cola 2.25L" {
		t.Errorf("referencia por teclado = %+v", r)
	}

	for _, c := range []struct{ ruta, codigo string }{
		{"/api/caja/consultor/7799999000071?origen=lector", "codigo_inexistente"},
		{"/api/caja/consultor/4500?origen=lector", "codigo_inexistente"},
		{"/api/caja/consultor/101?origen=lector", "codigo_inexistente"},
		{"/api/caja/consultor/07?origen=teclado", "generico_no_cargado"},
		{"/api/caja/consultor/199?origen=teclado", "plu_no_cargado"},
	} {
		if cod := a.get(c.ruta).quiere(t, http.StatusNotFound).codigoError(t); cod != c.codigo {
			t.Errorf("%s = %s; quiero %s", c.ruta, cod, c.codigo)
		}
	}
	for _, ruta := range []string{
		"/api/caja/consultor/abc?origen=teclado",
		"/api/caja/consultor/779A?origen=lector",
		"/api/caja/consultor/123456789012345678901?origen=teclado",
		"/api/caja/consultor/7790895000997?origen=pistola",
	} {
		if cod := a.get(ruta).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
			t.Errorf("%s = %s; quiero datos_invalidos", ruta, cod)
		}
	}

	// Ni la consulta ni los errores crean venta.
	var n int
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM venta").Scan(&n); err != nil || n != 0 {
		t.Errorf("venta = %d (%v); quiero 0", n, err)
	}
}

// RF-03 RN-20 (T-PC5-07, tanda 1b): el consultor por código trae los gramos de una etiqueta de la balanza
// (`gramos_etiqueta_milesimas`); un EAN común no trae la clave.
func TestGetConsultor_GramosEtiqueta(t *testing.T) {
	a := nuevaAPI(t, false)
	a.sembrarCompleto("Coca-Cola 2.25L", nil, nil, 150_000, codigoSemilla{"7790895000997", 1, nil})
	a.sembrarPesable("Jamón cocido", 101, 1_200_000, a.categoriaPorNombre("Fiambrería", "Fiambrería"))

	gramos := func(cod string) (*int64, bool) {
		var crudo struct {
			Producto map[string]json.RawMessage `json:"producto"`
		}
		r := a.get("/api/caja/consultor/"+cod+"?origen=lector").quiere(t, http.StatusOK)
		if err := json.Unmarshal(r.cuerpo, &crudo); err != nil {
			t.Fatal(err)
		}
		v, hay := crudo.Producto["gramos_etiqueta_milesimas"]
		if !hay {
			return nil, false
		}
		var n int64
		if err := json.Unmarshal(v, &n); err != nil {
			t.Fatal(err)
		}
		return &n, true
	}

	// Etiqueta por importe: $1.200 de un producto a $12.000/kg = 100 milésimas de kg.
	a.pos.FijarFormatoBalanza(posdominio.FormatoBalanza{Prefijos: []string{"20"}, PLUDigitos: 5, Valor: "importe", ValorDigitos: 5, Decimales: 0})
	esperado, err := dinero.GramosPorImporte(120_000, 1_200_000)
	if err != nil || esperado != 100 {
		t.Fatalf("GramosPorImporte = %d, %v", esperado, err)
	}
	if g, hay := gramos("2000101012009"); !hay || *g != int64(esperado) {
		t.Errorf("etiqueta por importe: gramos = %v (hay %v); quiero %d", g, hay, esperado)
	}
	if _, hay := gramos("7790895000997"); hay {
		t.Error("un EAN común no debe traer gramos_etiqueta_milesimas")
	}

	// Etiqueta por peso: 1,200 kg.
	a.pos.FijarFormatoBalanza(posdominio.FormatoBalanza{Prefijos: []string{"20"}, PLUDigitos: 5, Valor: "peso", ValorDigitos: 5, Decimales: 3})
	if g, hay := gramos("2000101012009"); !hay || *g != 1200 {
		t.Errorf("etiqueta por peso: gramos = %v (hay %v); quiero 1200", g, hay)
	}
}
