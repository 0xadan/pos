// Búsqueda por texto del catálogo para la caja (A, M, B): RF-01 (búsqueda
// por nombre/código), RF-27 (modo Búsqueda), RF-34 (código de pack exacto
// se agrega como escaneado; por nombre, la unidad), RNF-01 (rapidez con
// ~2.000 artículos), RNF-03 (sin red: todo en SQLite local), RNF-12
// (centavos enteros). Plan T-PC1-13 ("Reglas", "Datos", "Plan de pruebas";
// huecos 4 a 8, 11 y 18 del análisis). T-PC1-13.
//
// Contrato que asumen estas pruebas (backend/internal/catalogo/servicio):
//
//	type FiltroBusqueda struct {
//		Tipo  dominio.TipoBusqueda // articulo | nombre | referencia
//		Texto string               // 1..100 runas después de recortar espacios
//	}
//	type FilaBusqueda struct {
//		ProductoID          int64
//		Nombre              string
//		Marca               *string
//		Tipo                dominio.Tipo
//		PrecioVentaCentavos *dinero.Centavos
//		PrecioKgCentavos    *dinero.Centavos
//		CodigoGenerico      *string
//		PLU                 *int64
//		Referencia          *string
//		// Codigo: el CODIGO_BARRA igual al texto si CodigoExacto; si no, el
//		// primer código del producto (nil si no tiene).
//		Codigo              *string
//		// CodigoExacto: el texto es igual a un CODIGO_BARRA de este producto
//		// (solo A). Entonces UnidadesPorPack y PrecioPackCentavos son los de ese
//		// código; si no, 1 y nil (la unidad).
//		CodigoExacto        bool
//		UnidadesPorPack     int64
//		PrecioPackCentavos  *dinero.Centavos
//		RubroNombre         string
//		CategoriaNombre     string
//	}
//	type ResultadoBusqueda struct {
//		Filas  []FilaBusqueda // nunca nil (vacío = []), hasta dominio.TopeBusqueda
//		HayMas bool
//	}
//	// q nil = pool de lectura. Solo productos activos (activo = 1).
//	// M: todas las palabras en nombre + marca. B: referencia exacta o prefijo
//	// (texto no numérico = sin resultados). A: lo de M, o dígitos exactos/prefijo
//	// de referencia o CODIGO_BARRA. Orden: dominio.OrdenarYRecortar.
//	// Texto vacío, de más de 100 runas o tipo inválido: *dominio.Error datos_invalidos.
//	func (s *Servicio) BuscarProductos(ctx context.Context, q db.Ejecutor, f FiltroBusqueda) (ResultadoBusqueda, error)
//
//	Puerto Repositorio (lo prueba adaptadores/sqlite):
//		ListarCandidatos(...), LeerResultadosBusqueda(...)
package servicio_test

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/adaptadores/sqlite"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
	"pos/backend/migrations"
)

// datosBusqueda son los productos sembrados para las pruebas de búsqueda.
type datosBusqueda struct {
	playadito, rosamonte, mananita, rexona, cerveza, alfajor, jamon, baja dominio.Producto
	pan                                                                   int64
}

// codigoPack agrega un código de barras (pack si unidades > 1).
func (e *entorno) codigoPack(prod int64, cod string, unidades int64, precioPack *int64) {
	e.t.Helper()
	d := dominio.DatosCodigoBarra{UnidadesPorPack: unidades}
	if precioPack != nil {
		d.PrecioPackCentavos = centavos(*precioPack)
	}
	if _, err := e.svc.AgregarCodigo(conCaja(e.t), prod, cod, d); err != nil {
		e.t.Fatalf("AgregarCodigo(%s): %v", cod, err)
	}
}

func (e *entorno) normal(nombre string, marca, ref *string, precio int64) dominio.Producto {
	e.t.Helper()
	return e.crear(dominio.DatosProducto{
		Referencia:          ref,
		Nombre:              nombre,
		Marca:               marca,
		CategoriaID:         e.categoria("Almacén", "General"),
		Tipo:                dominio.TipoNormal,
		PrecioVentaCentavos: centavos(precio),
	})
}

// sembrarBusqueda: tres yerbas, Rexona (marca), cerveza con unidad y pack
// x6 a $5.000, alfajor sin código con referencia 91015, Jamón cocido PLU 101
// y una yerba dada de baja (con código y referencia).
func (e *entorno) sembrarBusqueda() datosBusqueda {
	e.t.Helper()
	var d datosBusqueda
	d.playadito = e.normal("Yerba Mate 1 kg", ptr("Playadito"), ptr("9101"), 450_000)
	e.codigoPack(d.playadito.ID, "7793704000928", 1, nil)
	d.rosamonte = e.normal("Yerba Rosamonte 500 g", ptr("Rosamonte"), ptr("9102"), 280_000)
	e.codigoPack(d.rosamonte.ID, "7790411001507", 1, nil)
	d.mananita = e.normal("Yerba Mañanita 500 g", nil, ptr("9103"), 230_000)
	e.codigoPack(d.mananita.ID, "7790387015324", 1, nil)
	d.rexona = e.normal("Desodorante Aerosol", ptr("Rexona"), ptr("9110"), 320_000)
	e.codigoPack(d.rexona.ID, "7791293000011", 1, nil)
	d.cerveza = e.normal("Cerveza lata 473", nil, ptr("4730"), 100_000)
	e.codigoPack(d.cerveza.ID, "7792799000011", 1, nil)
	e.codigoPack(d.cerveza.ID, "7792799000028", 6, ptr(int64(500_000)))
	d.alfajor = e.normal("Alfajor triple", nil, ptr("91015"), 80_000)
	d.jamon = e.crear(e.jamon())
	d.baja = e.normal("Yerba Vieja", nil, ptr("9104"), 100_000)
	e.codigoPack(d.baja.ID, "7790000000017", 1, nil)
	if err := e.svc.BajaProducto(conCaja(e.t), d.baja.ID); err != nil {
		e.t.Fatal(err)
	}
	d.pan = e.generico("02")
	return d
}

// buscar recibe el t del (sub)test que llama: Fatal desde un subtest sobre el t padre no vale.
func (e *entorno) buscar(t *testing.T, tipo dominio.TipoBusqueda, texto string) servicio.ResultadoBusqueda {
	t.Helper()
	r, err := e.svc.BuscarProductos(t.Context(), nil, servicio.FiltroBusqueda{Tipo: tipo, Texto: texto})
	if err != nil {
		t.Fatalf("BuscarProductos(%s, %q): %v", tipo, texto, err)
	}
	if r.Filas == nil {
		t.Fatalf("BuscarProductos(%s, %q): Filas nil; quiero [] (JSON)", tipo, texto)
	}
	return r
}

func idsFilas(fs []servicio.FilaBusqueda) []int64 {
	out := make([]int64, 0, len(fs))
	for _, f := range fs {
		out = append(out, f.ProductoID)
	}
	return out
}

func quiereIDs(t *testing.T, caso string, r servicio.ResultadoBusqueda, quiero ...int64) {
	t.Helper()
	if got := idsFilas(r.Filas); !slices.Equal(got, quiero) || r.HayMas {
		t.Fatalf("%s: ids=%v hayMas=%v; quiero %v false", caso, got, r.HayMas, quiero)
	}
}

func fila(t *testing.T, r servicio.ResultadoBusqueda, id int64) servicio.FilaBusqueda {
	t.Helper()
	for _, f := range r.Filas {
		if f.ProductoID == id {
			return f
		}
	}
	t.Fatalf("producto %d no está en %v", id, idsFilas(r.Filas))
	return servicio.FilaBusqueda{}
}

func txt(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return *p
}

// RF-01 RF-34 RNF-12 (huecos 4 a 8, 11 y 18): A, M y B sobre la misma base.
func TestBuscarProductos_TiposAMB_RF01(t *testing.T) {
	e := nuevoEntorno(t, true)
	d := e.sembrarBusqueda()

	t.Run("M yerba: alfabético sin acentos, sin bajas", func(t *testing.T) {
		// "yerba mananita…" < "yerba mate 1 kg" < "yerba rosamonte…"
		quiereIDs(t, "yerba", e.buscar(t, dominio.BusquedaNombre, "yerba"), d.mananita.ID, d.playadito.ID, d.rosamonte.ID)
		quiereIDs(t, "YERBA", e.buscar(t, dominio.BusquedaNombre, "  YERBA "), d.mananita.ID, d.playadito.ID, d.rosamonte.ID)
	})

	t.Run("M por marca y cruzando nombre + marca, en cualquier orden", func(t *testing.T) {
		quiereIDs(t, "playadito", e.buscar(t, dominio.BusquedaNombre, "playadito"), d.playadito.ID)
		quiereIDs(t, "playadito yerba", e.buscar(t, dominio.BusquedaNombre, "playadito yerba"), d.playadito.ID)
		quiereIDs(t, "REXONA", e.buscar(t, dominio.BusquedaNombre, "REXONA"), d.rexona.ID)
		quiereIDs(t, "rexona aerosol", e.buscar(t, dominio.BusquedaNombre, "aerosol rexona"), d.rexona.ID)
	})

	t.Run("M sin acentos ni ñ", func(t *testing.T) {
		quiereIDs(t, "mananita", e.buscar(t, dominio.BusquedaNombre, "mananita"), d.mananita.ID)
		quiereIDs(t, "MAÑANITA", e.buscar(t, dominio.BusquedaNombre, "MAÑANITA"), d.mananita.ID)
		quiereIDs(t, "jamon", e.buscar(t, dominio.BusquedaNombre, "jamon"), d.jamon.ID)
	})

	t.Run("M no busca códigos", func(t *testing.T) {
		quiereIDs(t, "M 9101", e.buscar(t, dominio.BusquedaNombre, "9101"))
		quiereIDs(t, "M EAN", e.buscar(t, dominio.BusquedaNombre, "7793704000928"))
	})

	t.Run("M sin resultados y bajas nunca", func(t *testing.T) {
		quiereIDs(t, "zzz", e.buscar(t, dominio.BusquedaNombre, "zzz"))
		quiereIDs(t, "vieja", e.buscar(t, dominio.BusquedaNombre, "vieja"))
	})

	t.Run("fila de NORMAL por nombre: precio, marca, referencia, primer código y la unidad", func(t *testing.T) {
		f := fila(t, e.buscar(t, dominio.BusquedaNombre, "playadito"), d.playadito.ID)
		if f.Nombre != "Yerba Mate 1 kg" || txt(f.Marca) != "Playadito" || f.Tipo != dominio.TipoNormal ||
			f.PrecioVentaCentavos == nil || *f.PrecioVentaCentavos != 450_000 || f.PrecioKgCentavos != nil ||
			txt(f.Referencia) != "9101" || txt(f.Codigo) != "7793704000928" || f.CodigoExacto ||
			f.UnidadesPorPack != 1 || f.PrecioPackCentavos != nil || f.CodigoGenerico != nil || f.PLU != nil ||
			f.RubroNombre != "Almacén" || f.CategoriaNombre != "General" {
			t.Errorf("fila Playadito = %+v (marca %s, ref %s, código %s)", f, txt(f.Marca), txt(f.Referencia), txt(f.Codigo))
		}
		al := fila(t, e.buscar(t, dominio.BusquedaNombre, "alfajor"), d.alfajor.ID)
		if al.Codigo != nil || al.Marca != nil || al.CodigoExacto || al.UnidadesPorPack != 1 {
			t.Errorf("fila Alfajor sin código = %+v", al)
		}
	})

	t.Run("fila de PESABLE y de genérico (RF-63, RF-28)", func(t *testing.T) {
		j := fila(t, e.buscar(t, dominio.BusquedaNombre, "jamón cocido"), d.jamon.ID)
		if j.Tipo != dominio.TipoPesable || j.PLU == nil || *j.PLU != 101 || j.PrecioKgCentavos == nil ||
			*j.PrecioKgCentavos != 1_200_000 || j.PrecioVentaCentavos != nil || j.RubroNombre != "Fiambrería" ||
			j.CategoriaNombre != "Fiambrería" || j.Codigo != nil || j.CodigoExacto {
			t.Errorf("fila Jamón = %+v", j)
		}
		p := fila(t, e.buscar(t, dominio.BusquedaNombre, "pan"), d.pan)
		if p.Nombre != "Pan" || p.Tipo != dominio.TipoPrecioLibre || txt(p.CodigoGenerico) != "02" ||
			p.PrecioVentaCentavos != nil || p.RubroNombre != "Panadería" {
			t.Errorf("fila Pan = %+v", p)
		}
	})

	t.Run("B: referencia exacta primero, después prefijo alfabético", func(t *testing.T) {
		quiereIDs(t, "B 9101", e.buscar(t, dominio.BusquedaReferencia, "9101"), d.playadito.ID, d.alfajor.ID)
		// Prefijo 910: alfabético ("alfajor…", "yerba mananita…", "yerba mate…", "yerba rosamonte…"); la baja 9104 no
		// (el Rexona, 9110, no empieza con 910).
		quiereIDs(t, "B 910", e.buscar(t, dominio.BusquedaReferencia, "910"),
			d.alfajor.ID, d.mananita.ID, d.playadito.ID, d.rosamonte.ID)
		quiereIDs(t, "B 9104 (baja)", e.buscar(t, dominio.BusquedaReferencia, "9104"))
	})

	t.Run("B no numérico o código de barras: sin resultados", func(t *testing.T) {
		quiereIDs(t, "B yerba", e.buscar(t, dominio.BusquedaReferencia, "yerba"))
		quiereIDs(t, "B 91*", e.buscar(t, dominio.BusquedaReferencia, "91*"))
		quiereIDs(t, "B EAN", e.buscar(t, dominio.BusquedaReferencia, "7793704000928"))
	})

	t.Run("A por nombre es igual a M", func(t *testing.T) {
		quiereIDs(t, "A yerba", e.buscar(t, dominio.BusquedaArticulo, "yerba"), d.mananita.ID, d.playadito.ID, d.rosamonte.ID)
		quiereIDs(t, "A rexona", e.buscar(t, dominio.BusquedaArticulo, "rexona"), d.rexona.ID)
	})

	t.Run("A por código de barras exacto: codigo_exacto", func(t *testing.T) {
		r := e.buscar(t, dominio.BusquedaArticulo, "7793704000928")
		quiereIDs(t, "A EAN", r, d.playadito.ID)
		if f := r.Filas[0]; !f.CodigoExacto || txt(f.Codigo) != "7793704000928" || f.UnidadesPorPack != 1 || f.PrecioPackCentavos != nil {
			t.Errorf("A EAN exacto = %+v", f)
		}
	})

	t.Run("A por código de pack exacto: se agrega como escaneado (RF-34)", func(t *testing.T) {
		r := e.buscar(t, dominio.BusquedaArticulo, "7792799000028")
		quiereIDs(t, "A pack", r, d.cerveza.ID)
		f := r.Filas[0]
		if !f.CodigoExacto || txt(f.Codigo) != "7792799000028" || f.UnidadesPorPack != 6 ||
			f.PrecioPackCentavos == nil || *f.PrecioPackCentavos != 500_000 ||
			f.PrecioVentaCentavos == nil || *f.PrecioVentaCentavos != 100_000 {
			t.Errorf("A pack exacto = %+v", f)
		}
	})

	t.Run("A por prefijo de código o por nombre: la unidad (RF-34)", func(t *testing.T) {
		for _, texto := range []string{"7792799", "cerveza"} {
			r := e.buscar(t, dominio.BusquedaArticulo, texto)
			quiereIDs(t, "A "+texto, r, d.cerveza.ID)
			f := r.Filas[0]
			if f.CodigoExacto || f.UnidadesPorPack != 1 || f.PrecioPackCentavos != nil ||
				(txt(f.Codigo) != "7792799000011" && txt(f.Codigo) != "7792799000028") {
				t.Errorf("A %s = %+v (código %s)", texto, f, txt(f.Codigo))
			}
		}
	})

	t.Run("A por referencia: exacta primero, después prefijo; no es codigo_exacto", func(t *testing.T) {
		r := e.buscar(t, dominio.BusquedaArticulo, "9101")
		quiereIDs(t, "A 9101", r, d.playadito.ID, d.alfajor.ID)
		if r.Filas[0].CodigoExacto || txt(r.Filas[0].Codigo) != "7793704000928" {
			t.Errorf("A 9101 fila 0 = %+v (código %s)", r.Filas[0], txt(r.Filas[0].Codigo))
		}
	})

	t.Run("A con dígitos: código y nombre a la vez, un producto una vez", func(t *testing.T) {
		// "473": prefijo de la referencia 4730 y palabra del nombre "Cerveza lata 473".
		quiereIDs(t, "A 473", e.buscar(t, dominio.BusquedaArticulo, "473"), d.cerveza.ID)
	})

	t.Run("A: bajas nunca, ni por código ni por referencia", func(t *testing.T) {
		quiereIDs(t, "A EAN baja", e.buscar(t, dominio.BusquedaArticulo, "7790000000017"))
		quiereIDs(t, "A ref baja", e.buscar(t, dominio.BusquedaArticulo, "9104"))
	})

	t.Run("A con comodines no los interpreta", func(t *testing.T) {
		for _, texto := range []string{"779*", "77?3", "[7]", "7%", "%"} {
			quiereIDs(t, "A "+texto, e.buscar(t, dominio.BusquedaArticulo, texto))
		}
	})
}

// RF-01 (plan "API": texto 1–100, 400 datos_invalidos): validación.
func TestBuscarProductos_Validacion(t *testing.T) {
	e := nuevoEntorno(t, true)
	casos := []struct {
		nombre string
		f      servicio.FiltroBusqueda
	}{
		{"texto vacío", servicio.FiltroBusqueda{Tipo: dominio.BusquedaNombre, Texto: ""}},
		{"solo espacios", servicio.FiltroBusqueda{Tipo: dominio.BusquedaNombre, Texto: "   "}},
		{"101 runas", servicio.FiltroBusqueda{Tipo: dominio.BusquedaNombre, Texto: strings.Repeat("ñ", 101)}},
		{"tipo vacío", servicio.FiltroBusqueda{Tipo: "", Texto: "yerba"}},
		{"tipo inválido", servicio.FiltroBusqueda{Tipo: "stock", Texto: "yerba"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := e.svc.BuscarProductos(t.Context(), nil, c.f)
			quiereCodigo(t, err, dominio.CodigoDatosInvalidos)
		})
	}
	// 100 runas (200 bytes) entran.
	if _, err := e.svc.BuscarProductos(t.Context(), nil, servicio.FiltroBusqueda{
		Tipo: dominio.BusquedaNombre, Texto: strings.Repeat("ñ", 100),
	}); err != nil {
		t.Errorf("100 runas: %v; quiero sin error", err)
	}
}

// RF-01 (hueco 7): 51 coincidencias → 50 filas y hay más; 50 → no.
func TestBuscarProductos_TopeHayMas_RF01(t *testing.T) {
	e := nuevoEntorno(t, true)
	for i := 1; i <= 51; i++ {
		e.normal(fmt.Sprintf("Galletita %03d", i), nil, nil, 50_000)
	}
	r := e.buscar(t, dominio.BusquedaNombre, "galletita")
	if len(r.Filas) != 50 || !r.HayMas {
		t.Fatalf("51 galletitas: %d filas hayMas=%v; quiero 50 true", len(r.Filas), r.HayMas)
	}
	if r.Filas[0].Nombre != "Galletita 001" || r.Filas[49].Nombre != "Galletita 050" {
		t.Errorf("primera %q última %q; quiero Galletita 001 y 050", r.Filas[0].Nombre, r.Filas[49].Nombre)
	}
	for i := 1; i <= 50; i++ {
		e.normal(fmt.Sprintf("Bizcocho %03d", i), nil, nil, 50_000)
	}
	r = e.buscar(t, dominio.BusquedaNombre, "bizcocho")
	if len(r.Filas) != 50 || r.HayMas {
		t.Errorf("50 bizcochos: %d filas hayMas=%v; quiero 50 false", len(r.Filas), r.HayMas)
	}
}

// RF-01, RNF-01, @PC-1 HU-01 "Letras en modo Búsqueda…": con los 1.934
// artículos reales de StarPOS (ARTICULOS1.csv), "yerba" da 26, "jamon"
// encuentra los "Jamón" con acento y "mananita" los "Mañanita".
func TestBuscarProductos_ARTICULOS1_RF01(t *testing.T) {
	e := nuevoEntorno(t, true)
	// Esto es RF-01 puro: con la búsqueda tolerante (RF-87) «jamon» también
	// trae «jabón» (un error de tipeo), y eso lo prueban busqueda_tolerante_test.go.
	e.svc.FijarBusqueda(servicio.ConfigBusqueda{Tolerante: false, DiasMasVendidos: 30})
	if _, err := e.svc.ImportarStarPOS(conCaja(t), leerCSVRepo(t, "ARTICULOS1.csv"), dominio.OpcionesImportacion{}); err != nil {
		t.Fatalf("ImportarStarPOS: %v", err)
	}

	r := e.buscar(t, dominio.BusquedaNombre, "yerba")
	if len(r.Filas) != 26 || r.HayMas {
		t.Errorf("yerba: %d filas hayMas=%v; quiero 26 false", len(r.Filas), r.HayMas)
	}
	for i := 1; i < len(r.Filas); i++ {
		a, b := dominio.NormalizarTexto(r.Filas[i-1].Nombre), dominio.NormalizarTexto(r.Filas[i].Nombre)
		if a > b {
			t.Errorf("yerba fuera de orden: %q antes de %q", r.Filas[i-1].Nombre, r.Filas[i].Nombre)
		}
	}

	r = e.buscar(t, dominio.BusquedaNombre, "jamon")
	nombres := make([]string, 0, len(r.Filas))
	for _, f := range r.Filas {
		nombres = append(nombres, f.Nombre)
	}
	if len(r.Filas) != 12 || !slices.Contains(nombres, "Tregar Neufchatel Jamón 190g") || !slices.Contains(nombres, "Adler Jamon 100g") {
		t.Errorf("jamon: %d filas %q; quiero 12 con «Tregar Neufchatel Jamón 190g» y «Adler Jamon 100g»", len(r.Filas), nombres)
	}

	if r := e.buscar(t, dominio.BusquedaNombre, "mananita"); len(r.Filas) != 2 {
		t.Errorf("mananita: %d filas; quiero 2 (Mañanita 500g y 1kg)", len(r.Filas))
	}
	if r := e.buscar(t, dominio.BusquedaNombre, "mate yerba 1kg"); len(r.Filas) != 4 {
		t.Errorf("mate yerba 1kg: %d filas; quiero 4", len(r.Filas))
	}

	r = e.buscar(t, dominio.BusquedaArticulo, "7790387015324")
	if len(r.Filas) != 1 || r.Filas[0].Nombre != "Mañanita Yerba Mate 500g" || !r.Filas[0].CodigoExacto {
		t.Errorf("A EAN Mañanita = %+v", r.Filas)
	}
}

// sembrarMasivo inserta n productos NORMAL activos y m códigos de barras con
// SQL directo (más rápido que el servicio) para medir la búsqueda (RNF-01).
func sembrarMasivo(tb testing.TB, b *db.Base, n, m int) {
	tb.Helper()
	ctx := context.Background()
	var cat int64
	if err := b.Lector().QueryRowContext(ctx, "SELECT id FROM categoria WHERE nombre = 'General'").Scan(&cat); err != nil {
		tb.Fatal(err)
	}
	palabras := []string{"Yerba", "Mate", "Galletitas", "Arroz", "Fideos", "Aceite", "Café", "Azúcar", "Jabón", "Leche"}
	marcas := []string{"Playadito", "Arcor", "Ledesma", "Molto", "Mañanita", "Rexona", "Lucchetti", "La Serenísima"}
	const fecha = "2026-12-03T12:00:00.000Z"
	err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		for i := range n {
			nombre := fmt.Sprintf("%s %s %d g", palabras[i%len(palabras)], palabras[(i/7)%len(palabras)], 100+i)
			if _, err := tx.ExecContext(ctx, `INSERT INTO producto (referencia, nombre, marca, categoria_id, tipo,
				precio_venta_centavos, precio_actualizado_en, activo, created_at, updated_at)
				VALUES (?, ?, ?, ?, 'NORMAL', ?, ?, 1, ?, ?)`,
				fmt.Sprintf("%d", 10000+i), nombre, marcas[i%len(marcas)], cat, 10_000+i, fecha, fecha, fecha); err != nil {
				return err
			}
		}
		var primero int64
		if err := tx.QueryRowContext(ctx, "SELECT min(id) FROM producto WHERE referencia IS NOT NULL").Scan(&primero); err != nil {
			return err
		}
		for j := range m {
			if _, err := tx.ExecContext(ctx, `INSERT INTO codigo_barra (codigo, producto_id, created_at, updated_at)
				VALUES (?, ?, ?, ?)`, fmt.Sprintf("779%010d", j), primero+int64(j%n), fecha, fecha); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		tb.Fatalf("sembrar masivo: %v", err)
	}
}

// RNF-01 (plan "Datos": guardia con 2.000 productos y 2.500 códigos, objetivo
// < 10 ms por búsqueda; se corre a mano y se anota en 03-implementacion.md):
//
//	cd backend && go test -run '^$' -bench BuscarProductos_RNF01 -benchtime 200x ./internal/catalogo/servicio/
func BenchmarkBuscarProductos_RNF01(b *testing.B) {
	base, err := db.Abrir(b.Context(), filepath.Join(b.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = base.Cerrar() })
	r := reloj.NuevoFalso(inicio)
	svc := servicio.Nuevo(base, sqlite.NuevoRepositorio(base), r, auditoria.NuevoServicio(r, base, servicio.Acciones()...))
	sembrarMasivo(b, base, 2000, 2500)
	casos := []servicio.FiltroBusqueda{
		{Tipo: dominio.BusquedaNombre, Texto: "yerba mate"},
		{Tipo: dominio.BusquedaArticulo, Texto: "cafe arcor"},
		{Tipo: dominio.BusquedaArticulo, Texto: "779"},
		{Tipo: dominio.BusquedaReferencia, Texto: "1"},
		// Revisión F4 ronda 1: un dígito, el peor caso (coinciden los 2.500 códigos).
		{Tipo: dominio.BusquedaArticulo, Texto: "7"},
		{Tipo: dominio.BusquedaReferencia, Texto: "7"},
	}
	for _, f := range casos {
		b.Run(string(f.Tipo)+"_"+strings.ReplaceAll(f.Texto, " ", "_"), func(b *testing.B) {
			for b.Loop() {
				if _, err := svc.BuscarProductos(context.Background(), nil, f); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
