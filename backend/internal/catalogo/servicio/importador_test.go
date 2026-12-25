// RF-49, CP-12, @PC-1 HU-05, RF-37, RN-21, RN-20, RNF-12, RNF-14, RNF-15:
// pruebas de integración SQLite (t.TempDir(), reloj falso, 100% offline) para
// el importador StarPOS y exportación CSV del resumen. T-PC1-06.
package servicio_test

import (
	"bytes"
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/sqlite"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
)

func leerCSVRepo(t *testing.T, nombre string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "starpos", nombre))
	if err != nil {
		t.Fatalf("leer testdata/starpos/%s: %v", nombre, err)
	}
	return b
}

func (e *entorno) productoPorNombre(nombre string) dominio.Producto {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT id FROM producto WHERE nombre = ? AND activo = 1 ORDER BY id LIMIT 1", nombre).Scan(&id); err != nil {
		e.t.Fatalf("buscar producto %q: %v", nombre, err)
	}
	p, err := e.svc.Producto(conCaja(e.t), id)
	if err != nil {
		e.t.Fatal(err)
	}
	return p
}

func (e *entorno) productoPorRef(ref string) dominio.Producto {
	e.t.Helper()
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT id FROM producto WHERE referencia = ? AND activo = 1", ref).Scan(&id); err != nil {
		e.t.Fatalf("buscar producto ref %q: %v", ref, err)
	}
	p, err := e.svc.Producto(conCaja(e.t), id)
	if err != nil {
		e.t.Fatal(err)
	}
	return p
}

// RF-49, CP-12, @PC-1 HU-05, RN-20, RNF-12, RNF-14, RNF-15: previsualización
// sin escrituras, importación de ARTICULOS.csv y ARTICULOS1.csv reales, y creación
// automática de categorías faltantes bajo "Almacén" (margen 3000 pb).
func TestImportarStarPOS_ArchivosReales_CP12(t *testing.T) {
	e := nuevoEntorno(t, true)
	// Verifica NuevoConConfig + ConfigImportador.
	cfg := dominio.ConfigImportadorPorDefecto()
	if got := e.svc.ConfigImportador(); got.ReferenciaInicial != cfg.ReferenciaInicial {
		t.Errorf("ConfigImportador = %+v; quiero ReferenciaInicial %d", got, cfg.ReferenciaInicial)
	}

	rawArt := leerCSVRepo(t, "ARTICULOS.csv")
	rawArt1 := leerCSVRepo(t, "ARTICULOS1.csv")

	// Previsualizar NO debe modificar la base.
	prev, err := e.svc.PrevisualizarImportacionStarPOS(conCaja(t), rawArt1, dominio.OpcionesImportacion{})
	if err != nil {
		t.Fatalf("PrevisualizarImportacionStarPOS(ARTICULOS1): %v", err)
	}
	if prev.Totales.Leidos != 1934 || prev.Totales.Importados != 1899 ||
		prev.Totales.Descartados != 35 || prev.Totales.DescartadosGenericos != 4 ||
		prev.Totales.InactivosOmitidos != 31 || prev.Totales.Renumerados != 292 ||
		prev.Totales.Errores != 0 || prev.Totales.Duplicados != 0 {
		t.Fatalf("totales preview ARTICULOS1 = %+v", prev.Totales)
	}
	if n := e.contar("SELECT count(*) FROM producto"); n != 6 {
		t.Fatalf("Previsualizar creó productos: hay %d, quiero solo los 6 genéricos", n)
	}
	if n := e.contar("SELECT count(*) FROM importacion_mapeo"); n != 0 {
		t.Fatalf("Previsualizar escribió importacion_mapeo (%d filas)", n)
	}

	// Importar ARTICULOS.csv (UTF-8 / ASCII, ;).
	res0, err := e.svc.ImportarStarPOS(conCaja(t), rawArt, dominio.OpcionesImportacion{})
	if err != nil {
		t.Fatalf("ImportarStarPOS(ARTICULOS.csv): %v", err)
	}
	if res0.Totales.Leidos != 2 || res0.Totales.Importados != 2 || res0.Totales.Errores != 0 {
		t.Fatalf("totales ARTICULOS.csv = %+v", res0.Totales)
	}
	empanadas := e.productoPorRef("3740")
	if empanadas.Nombre != "Mendia Tapa De Empanadas 390g" || *empanadas.PrecioVentaCentavos != 140_000 {
		t.Errorf("empanadas = %+v", empanadas)
	}

	// Importar ARTICULOS1.csv (Windows-1252, ,).
	res1, err := e.svc.ImportarStarPOS(conCaja(t), rawArt1, dominio.OpcionesImportacion{})
	if err != nil {
		t.Fatalf("ImportarStarPOS(ARTICULOS1.csv): %v", err)
	}
	if res1.Formato.Codificacion != dominio.CodificacionWindows1252 || res1.Formato.Separador != "," {
		t.Errorf("formato ARTICULOS1 = %+v", res1.Formato)
	}
	if res1.Totales.Leidos != 1934 || res1.Totales.Importados != 1899 || res1.Totales.Descartados != 35 ||
		res1.Totales.DescartadosGenericos != 4 || res1.Totales.InactivosOmitidos != 31 ||
		res1.Totales.Renumerados != 292 || res1.Totales.Advertencias != 7 {
		t.Fatalf("totales ARTICULOS1 = %+v", res1.Totales)
	}

	// 6 genéricos + 2 ARTICULOS.csv + 1899 ARTICULOS1.csv = 1907 activos; 0 inactivos importados.
	if n := e.contar("SELECT count(*) FROM producto WHERE activo = 1"); n != 1907 {
		t.Errorf("productos activos = %d; quiero 1907", n)
	}
	if n := e.contar("SELECT count(*) FROM producto WHERE activo = 0"); n != 0 {
		t.Errorf("productos inactivos = %d; quiero 0 (los 31 N se omiten por defecto)", n)
	}

	// Acentos "Azúcar" íntegros en SQLite.
	mascabo := e.productoPorNombre("Arcor Azúcar Mascabo 500g")
	if *mascabo.PrecioVentaCentavos != 10_000 || mascabo.Referencia == nil || *mascabo.Referencia != "98" {
		t.Errorf("Arcor Azúcar Mascabo = %+v", mascabo)
	}
	ledesma := e.productoPorNombre("Ledesma Azúcar 1kg")
	if *ledesma.PrecioVentaCentavos != 11_000 {
		t.Errorf("Ledesma Azúcar = %+v", ledesma)
	}

	// Genéricos 01–06 intactos y sin duplicados.
	if n := e.contar("SELECT count(*) FROM producto WHERE tipo = 'PRECIO_LIBRE'"); n != 6 {
		t.Errorf("PRECIO_LIBRE en base = %d; quiero solo los 6 genéricos iniciales", n)
	}

	// Renumeración 105 / 351 (y los 292 de 100–399) con importacion_mapeo y garantía RN-20.
	fideo := e.productoPorNombre("Arcor Fideo 500g")
	jugo := e.productoPorNombre("Cuarto Creciente Jugo")
	for _, p := range []dominio.Producto{fideo, jugo} {
		if p.Referencia == nil {
			t.Fatalf("%s sin referencia", p.Nombre)
		}
		nRef, err := strconv.ParseInt(*p.Referencia, 10, 64)
		if err != nil || nRef < 4000 {
			t.Errorf("%s referencia = %q; quiero >= 4000", p.Nombre, *p.Referencia)
		}
	}
	if n := e.contar("SELECT count(*) FROM importacion_mapeo"); n != 292 {
		t.Errorf("importacion_mapeo = %d filas; quiero 292", n)
	}
	if n := e.contar("SELECT count(*) FROM importacion_mapeo WHERE producto_id IN (?, ?)", fideo.ID, jugo.ID); n != 2 {
		t.Errorf("faltan mapeos de 105/351 en importacion_mapeo (%d)", n)
	}
	// Ninguna referencia ni código de barras en 01–09 o 100–399 (RN-20).
	if n := e.contar(`SELECT count(*) FROM producto WHERE referencia IS NOT NULL AND (
		(length(referencia) = 2 AND referencia GLOB '0[1-9]') OR
		(length(referencia) = 3 AND referencia GLOB '[1-3][0-9][0-9]'))`); n != 0 {
		t.Errorf("quedaron %d referencias en rangos reservados", n)
	}
	if n := e.contar(`SELECT count(*) FROM codigo_barra WHERE
		(length(codigo) = 2 AND codigo GLOB '0[1-9]') OR
		(length(codigo) = 3 AND codigo GLOB '[1-3][0-9][0-9]')`); n != 0 {
		t.Errorf("quedaron %d códigos de barras en rangos reservados", n)
	}

	// Terma Cuyano 1.35l: conservado sin codigo_barra ("c" descartado).
	terma := e.productoPorNombre("Terma Cuyano 1.35l")
	if n := e.contar("SELECT count(*) FROM codigo_barra WHERE producto_id = ?", terma.ID); n != 0 {
		t.Errorf("Terma Cuyano tiene %d codigo_barra; quiero 0", n)
	}

	// No genéricos PRECIO-LIBRE y BALANZA-PRECIO importados como NORMAL.
	for _, n := range []string{"Alimento Gato", "Alimento Perro", "Papas Fritas", "Producto de Balanza"} {
		p := e.productoPorNombre(n)
		if p.Tipo != dominio.TipoNormal {
			t.Errorf("%s tipo = %s; quiero NORMAL", n, p.Tipo)
		}
	}
	if n := e.contar("SELECT count(*) FROM codigo_barra WHERE codigo = '000000011'"); n != 1 {
		t.Error("Alimento Gato perdió los ceros iniciales en codigo_barra '000000011'")
	}

	// Costos exactos con IVA (18.1818→2200, 96.694214876→11700).
	yogur := e.productoPorNombre("Gran Compra Yogur Cremoso Vainilla 120g")
	if yogur.CostoCentavos != 2200 || !yogur.CostoReal {
		t.Errorf("Yogur costo = (%d, real=%v); quiero (2200, true)", yogur.CostoCentavos, yogur.CostoReal)
	}
	panchos := e.productoPorNombre("Tapa Mania Pan Panchos 210g")
	if panchos.CostoCentavos != 11_700 || !panchos.CostoReal {
		t.Errorf("Panchos costo = (%d, real=%v); quiero (11700, true)", panchos.CostoCentavos, panchos.CostoReal)
	}

	// Fechas en UTC iguales al reloj falso (RNF-15).
	if !mascabo.CreatedAt.Equal(inicio) || !mascabo.PrecioActualizadoEn.Equal(inicio) {
		t.Errorf("fechas UTC = (%v, %v); quiero %v", mascabo.CreatedAt, mascabo.PrecioActualizadoEn, inicio)
	}

	// Categoría faltante: preview la lista en CategoriasACrear sin crearla; importar la crea en Almacén con 3000 pb.
	csvCat := []byte("referencia;nombre;barra;precio;categoria_nombre\n6000;Queso Cremoso;7790009000011;800.0;Lácteos Importados\n")
	prevCat, err := e.svc.PrevisualizarImportacionStarPOS(conCaja(t), csvCat, dominio.OpcionesImportacion{})
	if err != nil {
		t.Fatalf("preview categoría nueva: %v", err)
	}
	if !slices.Equal(prevCat.Totales.CategoriasACrear, []string{"Lácteos Importados"}) {
		t.Errorf("CategoriasACrear = %v; quiero [\"Lácteos Importados\"]", prevCat.Totales.CategoriasACrear)
	}
	if n := e.contar("SELECT count(*) FROM categoria WHERE nombre = 'Lácteos Importados'"); n != 0 {
		t.Fatal("Previsualizar creó la categoría en SQLite")
	}

	resCat, err := e.svc.ImportarStarPOS(conCaja(t), csvCat, dominio.OpcionesImportacion{})
	if err != nil {
		t.Fatalf("importar categoría nueva: %v", err)
	}
	if !slices.Equal(resCat.Totales.CategoriasCreadas, []string{"Lácteos Importados"}) {
		t.Errorf("CategoriasCreadas = %v; quiero [\"Lácteos Importados\"]", resCat.Totales.CategoriasCreadas)
	}
	var catRubro string
	var margen int64
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT r.nombre, c.margen_objetivo_pb
		FROM categoria c JOIN rubro r ON r.id = c.rubro_id
		WHERE c.nombre = 'Lácteos Importados' AND c.deleted_at IS NULL`).Scan(&catRubro, &margen); err != nil {
		t.Fatalf("leer categoría creada: %v", err)
	}
	if catRubro != "Almacén" || margen != 3000 {
		t.Errorf("categoría creada = (%q, %d pb); quiero (\"Almacén\", 3000)", catRubro, margen)
	}
}

// @PC-1 HU-05, CP-12, RF-49, RN-20, RNF-12: CSV con punto y coma en Windows-1252,
// "Azúcar" (0xFA), Ver1356, código con letras no genérico, choque 01-09 / 100-399
// y duplicado sin pisar.
func TestImportarStarPOS_CSVWindows1252PuntoYComa_HU05(t *testing.T) {
	e := nuevoEntorno(t, true)
	raw := bytes.Join([][]byte{
		[]byte("referencia;nombre;barra;precio;costo;iva;categoria_nombre;tipo;activo"),
		[]byte("5000;Az\xfacar Ledesma 1kg;7792540000011;1200.0;0.0;21.0;General;NORMAL;S"),
		[]byte("1523;Verduleria;Ver1356;0.0;0.0;21.0;General;PRECIO-LIBRE;S"),
		[]byte("ABC123;Producto Con Letras;7790001000011;500.0;0.0;21.0;General;NORMAL;S"),
		[]byte("05;Choque Generico;7790001000028;350.0;0.0;21.0;General;NORMAL;S"),
		[]byte("150;Choque PLU;7790001000035;450.0;0.0;21.0;General;NORMAL;S"),
		[]byte("5;Referencia Un Digito;7790001000042;200.0;0.0;21.0;General;NORMAL;S"),
		[]byte("5000;Az\xfacar Duplicada;7792540000097;999.0;0.0;21.0;General;NORMAL;S"),
	}, []byte("\r\n"))

	res, err := e.svc.ImportarStarPOS(conCaja(t), raw, dominio.OpcionesImportacion{})
	if err != nil {
		t.Fatalf("ImportarStarPOS: %v", err)
	}
	if res.Formato.Codificacion != dominio.CodificacionWindows1252 || res.Formato.Separador != ";" {
		t.Errorf("formato = %+v; quiero Windows-1252 y ;", res.Formato)
	}
	if res.Totales.Leidos != 7 || res.Totales.Importados != 5 ||
		res.Totales.DescartadosGenericos != 1 || res.Totales.Renumerados != 3 || res.Totales.Duplicados != 1 {
		t.Fatalf("totales = %+v", res.Totales)
	}

	azucar := e.productoPorRef("5000")
	if azucar.Nombre != "Azúcar Ledesma 1kg" || *azucar.PrecioVentaCentavos != 120_000 {
		t.Errorf("Azúcar = %+v; el duplicado no debe pisar", azucar)
	}
	ref5 := e.productoPorRef("5")
	if ref5.Nombre != "Referencia Un Digito" {
		t.Errorf("ref 5 = %+v", ref5)
	}
	if n := e.contar("SELECT count(*) FROM producto WHERE nombre LIKE 'Azúcar%'"); n != 1 {
		t.Errorf("se duplicó Azúcar: %d", n)
	}
	if n := e.contar("SELECT count(*) FROM importacion_mapeo"); n != 3 {
		t.Errorf("importacion_mapeo = %d; quiero 3", n)
	}
}

// RF-49, CP-12, RF-37, RN-21, RN-20, RNF-12: reimportación idempotente con
// actualizar_existentes=false, conflicto de barra de otro producto (DUPLICADO),
// actualización selectiva (NORMAL, PESABLE, PRECIO_LIBRE y renumerados por
// importacion_mapeo) con historial IMPORTACION y auditoría en la misma transacción.
func TestImportarStarPOS_ReimportacionYActualizacion_RF37_RN21(t *testing.T) {
	e := nuevoEntorno(t, true)
	rawArt1 := leerCSVRepo(t, "ARTICULOS1.csv")

	if _, err := e.svc.ImportarStarPOS(conCaja(t), rawArt1, dominio.OpcionesImportacion{}); err != nil {
		t.Fatalf("primera importación: %v", err)
	}

	// Reimportación idempotente con actualizar_existentes=false.
	reimp, err := e.svc.ImportarStarPOS(conCaja(t), rawArt1, dominio.OpcionesImportacion{})
	if err != nil {
		t.Fatalf("reimportación: %v", err)
	}
	if reimp.Totales.Leidos != 1934 || reimp.Totales.Importados != 0 || reimp.Totales.Actualizados != 0 ||
		reimp.Totales.SinCambios != 1899 || reimp.Totales.Descartados != 35 ||
		reimp.Totales.Duplicados != 0 || reimp.Totales.Errores != 0 {
		t.Fatalf("reimportación no fue idempotente: %+v", reimp.Totales)
	}
	if n := e.contar("SELECT count(*) FROM producto WHERE activo = 1"); n != 1905 {
		t.Errorf("productos tras reimportar = %d; quiero 1905", n)
	}
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("reimportar sin actualizar generó %d filas de historial", n)
	}

	// Conflicto de barra contra otro producto dado de baja → DUPLICADO sin pisar.
	bajaProd := e.crear(e.yerba("7799998888777"))
	if _, err := e.svc.AgregarCodigo(conCaja(t), bajaProd.ID, "7799998888777", dominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.BajaProducto(conCaja(t), bajaProd.ID); err != nil {
		t.Fatal(err)
	}
	conflictoCSV := []byte(
		"referencia;nombre;barra;precio\n" +
			"6001;Choque Barra De Baja;7799998888777;500.0\n" +
			"6002;Choque Barra Activo;7790580127541;500.0\n",
	)
	resConf, err := e.svc.ImportarStarPOS(conCaja(t), conflictoCSV, dominio.OpcionesImportacion{})
	if err != nil {
		t.Fatalf("importar con conflictos de barra: %v", err)
	}
	// El código de un producto de baja no se pisa; el de uno activo es ese mismo producto (M176).
	if resConf.Totales.Duplicados != 1 || resConf.Totales.SinCambios != 1 || resConf.Totales.Importados != 0 {
		t.Errorf("conflictos de barra = %+v; quiero Duplicados=1 SinCambios=1 Importados=0", resConf.Totales)
	}

	// Curado en POS antes de actualizar: cambiar nombre, marca y categoría de ref 505,
	// más un PESABLE (ref 5001) y un PRECIO_LIBRE (ref 5002).
	fugaz := e.productoPorRef("505")
	df := datosDe(fugaz)
	df.Nombre = "Fugaz Azúcar Curado 1kg"
	df.Marca = ptr("Marca Curada")
	df.CategoriaID = e.categoria("Almacén", "Almacén")
	if _, err := e.svc.ModificarProducto(conCaja(t), fugaz.ID, df); err != nil {
		t.Fatal(err)
	}
	pesableCurado := e.crear(dominio.DatosProducto{
		Referencia:       ptr("5001"),
		Nombre:           "Queso Por Peso",
		CategoriaID:      e.categoria("Fiambrería", "Fiambrería"),
		Tipo:             dominio.TipoPesable,
		PLU:              ptr(int64(150)),
		CostoCentavos:    50_000,
		PrecioKgCentavos: centavos(100_000),
	})
	libreCurado := e.crear(dominio.DatosProducto{
		Referencia:       ptr("5002"),
		Nombre:           "Oferta Especial",
		CategoriaID:      e.categoria("Almacén", "Almacén"),
		Tipo:             dominio.TipoPrecioLibre,
		CodigoGenerico:   ptr("07"),
		CostoCentavos:    40_000,
		MargenEstimadoPB: pb(3000),
	})
	fideo := e.productoPorNombre("Arcor Fideo 500g")

	e.reloj.Avanzar(time.Hour)
	actualizar := true
	csvAct := []byte(
		"referencia;nombre;barra;precio;costo;iva;categoria_nombre;marca_nombre\n" +
			"505;Fugaz Nombre Viejo;7798918990188;150.0;82.6446;21.0;General;OtraMarca\n" +
			"105;Arcor Fideo 500g;105;135.0;50.0;21.0;General;\n" +
			"5001;Queso Por Peso;;120.0;60.0;0;Fiambrería;\n" +
			"5002;Oferta Especial;;999.0;55.0;0;Almacén;\n",
	)
	resAct, err := e.svc.ImportarStarPOS(conCaja(t), csvAct, dominio.OpcionesImportacion{
		ActualizarExistentes: &actualizar,
	})
	if err != nil {
		t.Fatalf("ImportarStarPOS actualizar_existentes=true: %v", err)
	}
	if resAct.Totales.Actualizados != 4 || resAct.Totales.Importados != 0 || resAct.Totales.Advertencias < 1 {
		t.Fatalf("totales actualización = %+v", resAct.Totales)
	}

	// 505: precios actualizados, nombre/marca/categoría curados conservados.
	fugazAct, _ := e.svc.Producto(conCaja(t), fugaz.ID)
	if *fugazAct.PrecioVentaCentavos != 15_000 || fugazAct.CostoCentavos != 10_000 ||
		fugazAct.Nombre != "Fugaz Azúcar Curado 1kg" || *fugazAct.Marca != "Marca Curada" ||
		fugazAct.CategoriaID != e.categoria("Almacén", "Almacén") {
		t.Errorf("fugaz actualizado = %+v", fugazAct)
	}
	hf := e.historial(fugaz.ID)
	if len(hf) != 2 || hf[0].origen != "IMPORTACION" || hf[1].origen != "IMPORTACION" {
		t.Errorf("historial fugaz = %+v; quiero 2 filas IMPORTACION", hf)
	}
	if af := e.auditoria(fugaz.ID); len(af) != 2 || af[0].accion != "PRECIO_CAMBIADO" || af[1].accion != "COSTO_CAMBIADO" {
		t.Errorf("auditoría fugaz = %+v", af)
	}

	// 105 (renumerado, encontrado por importacion_mapeo): actualizado con IMPORTACION.
	fideoAct, _ := e.svc.Producto(conCaja(t), fideo.ID)
	if *fideoAct.PrecioVentaCentavos != 13_500 || fideoAct.CostoCentavos != 6050 {
		t.Errorf("fideo actualizado = %+v; quiero precio 13500 costo 6050", fideoAct)
	}
	if h := e.historial(fideo.ID); len(h) != 2 || h[0].origen != "IMPORTACION" {
		t.Errorf("historial fideo = %+v", h)
	}

	// 5001 (PESABLE): actualiza PrecioKgCentavos y CostoCentavos.
	pesAct, _ := e.svc.Producto(conCaja(t), pesableCurado.ID)
	if pesAct.PrecioVentaCentavos != nil || *pesAct.PrecioKgCentavos != 12_000 || pesAct.CostoCentavos != 6000 {
		t.Errorf("pesable actualizado = %+v; quiero precio_kg 12000 y costo 6000", pesAct)
	}
	if h := e.historial(pesableCurado.ID); len(h) != 2 || h[0].campo != "PRECIO_KG" || h[0].origen != "IMPORTACION" {
		t.Errorf("historial pesable = %+v", h)
	}

	// 5002 (PRECIO_LIBRE): actualiza solo CostoCentavos y deja advertencia.
	libAct, _ := e.svc.Producto(conCaja(t), libreCurado.ID)
	if libAct.PrecioVentaCentavos != nil || libAct.PrecioKgCentavos != nil || libAct.CostoCentavos != 5500 {
		t.Errorf("libre actualizado = %+v; quiero solo costo 5500", libAct)
	}
	if h := e.historial(libreCurado.ID); len(h) != 1 || h[0].campo != "COSTO" || h[0].origen != "IMPORTACION" {
		t.Errorf("historial libre = %+v", h)
	}

	// Reimportar otra vez con actualizar_existentes=true sin cambios → sin_cambios, sin nuevo historial.
	histAntes := e.contar("SELECT count(*) FROM historial_precio")
	resIgual, err := e.svc.ImportarStarPOS(conCaja(t), csvAct, dominio.OpcionesImportacion{
		ActualizarExistentes: &actualizar,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resIgual.Totales.Actualizados != 0 || resIgual.Totales.SinCambios != 4 ||
		resIgual.Totales.Advertencias != 1 || resIgual.Detalle[3].Advertencia {
		t.Errorf("reimportar sin cambios con actualizar=true: %+v det5002=%+v", resIgual.Totales, resIgual.Detalle[3])
	}
	if histDespues := e.contar("SELECT count(*) FROM historial_precio"); histDespues != histAntes {
		t.Errorf("agregó historial sin cambios (%d → %d)", histAntes, histDespues)
	}
}

// RN-21, RF-37, RF-49: actualizar importes con el Dueño sin PIN falla con
// ErrFaltaDueno y revierte toda la transacción atómicamente (sin altas,
// categorías, mapeos ni historial parcial).
func TestImportarStarPOS_ActualizarSinPINRollback_RN21(t *testing.T) {
	e := armar(t, duenoSinPIN, servicio.Acciones())

	// Alta inicial sin PIN anda (no audita cambios de precio).
	csvInicial := []byte("referencia;nombre;barra;precio\n5001;Yerba Test;7790001000011;100.0\n")
	if _, err := e.svc.ImportarStarPOS(conCaja(t), csvInicial, dominio.OpcionesImportacion{}); err != nil {
		t.Fatalf("alta inicial sin PIN: %v", err)
	}

	actualizar := true
	csvMixto := []byte(
		"referencia;nombre;barra;precio;categoria_nombre\n" +
			"105;Nuevo Renumerado;;200.0;Nueva Categoria Rollback\n" +
			"5001;Yerba Test;7790001000011;150.0;General\n",
	)
	_, err := e.svc.ImportarStarPOS(conCaja(t), csvMixto, dominio.OpcionesImportacion{
		ActualizarExistentes: &actualizar,
	})
	quiereCodigo(t, err, "falta_dueno")

	// Rollback completo: ni la categoría nueva, ni el producto 105, ni su mapeo, ni cambio en 5001.
	if n := e.contar("SELECT count(*) FROM categoria WHERE nombre = 'Nueva Categoria Rollback'"); n != 0 {
		t.Errorf("quedó la categoría tras rollback (%d)", n)
	}
	if n := e.contar("SELECT count(*) FROM producto WHERE activo = 1"); n != 7 {
		t.Errorf("productos activos = %d; quiero 7 (6 genéricos + 5001)", n)
	}
	if n := e.contar("SELECT count(*) FROM importacion_mapeo"); n != 0 {
		t.Errorf("quedaron %d filas en importacion_mapeo tras rollback", n)
	}
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("quedaron %d filas en historial_precio tras rollback", n)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria"); n != 0 {
		t.Errorf("quedaron %d filas en log_auditoria tras rollback", n)
	}
	p5001 := e.productoPorRef("5001")
	if *p5001.PrecioVentaCentavos != 10_000 {
		t.Errorf("5001 cambió precio a %d tras rollback", *p5001.PrecioVentaCentavos)
	}
}

// RF-49, CP-12: exportación CSV UTF-8 de totales y detalle con escape correcto de
// comas, comillas y acentos.
func TestExportarResumenStarPOSCSV_CP12(t *testing.T) {
	res := dominio.ResumenImportacion{
		Formato: dominio.FormatoImportacion{
			Codificacion:       dominio.CodificacionWindows1252,
			Separador:          ",",
			ColumnasDetectadas: []string{"referencia", "nombre", "precio"},
			MapeoAplicado:      map[string]string{"referencia": "referencia", "nombre": "nombre", "precio": "precio"},
		},
		Totales: dominio.TotalesImportacion{
			Leidos:               3,
			Importados:           2,
			Descartados:          1,
			DescartadosGenericos: 1,
			Renumerados:          1,
			Advertencias:         1,
			CategoriasCreadas:    []string{"Lácteos"},
		},
		Detalle: []dominio.DetalleFilaImportacion{
			{
				Fila: 2, Resultado: dominio.ResultadoImportado,
				ReferenciaOriginal: "98", ReferenciaFinal: "98",
				BarraOriginal: "7790580127541", BarraFinal: "7790580127541",
				Nombre: "Arcor Azúcar Mascabo 500g", TipoCSV: "NORMAL", TipoFinal: "NORMAL",
				Categoria: "General", Marca: "Arcor", PrecioCentavos: 10_000, CostoCentavos: 0,
				Mensaje: "Importado",
			},
			{
				Fila: 3, Resultado: dominio.ResultadoImportado, Renumerado: true, Advertencia: true,
				ReferenciaOriginal: "105", ReferenciaFinal: "4000",
				Nombre: `Cepita Naranja 1,5L "Clásica"`, TipoCSV: "NORMAL", TipoFinal: "NORMAL",
				Categoria: "Lácteos", PrecioCentavos: 23_000, CostoCentavos: 15_000,
				Mensaje: "Chocaba con la balanza. Código nuevo: 4000",
			},
			{
				Fila: 4, Resultado: dominio.ResultadoDescartado,
				ReferenciaOriginal: "1523", BarraOriginal: "Ver1356",
				Nombre: "Verduleria", TipoCSV: "PRECIO-LIBRE",
				Mensaje: "No se trae: lo cubre el genérico Verdulería (04)",
			},
		},
	}

	rawCSV, err := servicio.ExportarResumenStarPOSCSV(res)
	if err != nil {
		t.Fatalf("ExportarResumenStarPOSCSV: %v", err)
	}
	texto := string(rawCSV)
	if !strings.Contains(texto, "Arcor Azúcar Mascabo 500g") {
		t.Errorf("falta Azúcar en el CSV exportado:\n%s", texto)
	}
	if !strings.Contains(texto, "Cepita Naranja 1,5L") {
		t.Errorf("falta Cepita Naranja 1,5L en el CSV exportado:\n%s", texto)
	}

	// Debe ser parseable sin errores por encoding/csv respetando comillas y comas.
	r := csv.NewReader(bytes.NewReader(rawCSV))
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("CSV exportado mal formado: %v\n%s", err, texto)
	}
	if len(records) < 5 {
		t.Fatalf("CSV exportado muy corto (%d filas):\n%s", len(records), texto)
	}

	var vioCepita, vioAzucar, vioVer bool
	for _, rec := range records {
		for _, campo := range rec {
			switch campo {
			case "Arcor Azúcar Mascabo 500g":
				vioAzucar = true
			case `Cepita Naranja 1,5L "Clásica"`:
				vioCepita = true
			case "No se trae: lo cubre el genérico Verdulería (04)":
				vioVer = true
			}
		}
	}
	if !vioAzucar || !vioCepita || !vioVer {
		t.Errorf("faltan campos tras parsear CSV exportado: azucar=%v cepita=%v ver=%v\n%s",
			vioAzucar, vioCepita, vioVer, texto)
	}
}

// RNF-12, RF-37, RF-49, RN-21: reimportar con actualizar_existentes=true cuando
// el CSV no tiene columna costo o tiene celda vacía conserva CostoCentavos > 0
// existente en NORMAL, PESABLE y PRECIO_LIBRE, sin historial de costo ni
// advertencia falsa en PRECIO_LIBRE.
func TestImportarStarPOS_ActualizarSinCostoConservaExistente_RNF12(t *testing.T) {
	e := nuevoEntorno(t, true)
	norm := e.crear(dominio.DatosProducto{
		Referencia:          ptr("5001"),
		Nombre:              "Normal Con Costo",
		CategoriaID:         e.categoria("Almacén", "Almacén"),
		Tipo:                dominio.TipoNormal,
		CostoCentavos:       5_000,
		PrecioVentaCentavos: centavos(10_000),
	})
	pes := e.crear(dominio.DatosProducto{
		Referencia:       ptr("5002"),
		Nombre:           "Pesable Con Costo",
		CategoriaID:      e.categoria("Fiambrería", "Fiambrería"),
		Tipo:             dominio.TipoPesable,
		PLU:              ptr(int64(150)),
		CostoCentavos:    8_000,
		PrecioKgCentavos: centavos(20_000),
	})
	lib := e.crear(dominio.DatosProducto{
		Referencia:       ptr("5003"),
		Nombre:           "Libre Con Costo",
		CategoriaID:      e.categoria("Almacén", "Almacén"),
		Tipo:             dominio.TipoPrecioLibre,
		CodigoGenerico:   ptr("07"),
		CostoCentavos:    4_000,
		MargenEstimadoPB: pb(3000),
	})

	actualizar := true
	csvSinCol := []byte(
		"referencia;nombre;precio\n" +
			"5001;Normal Con Costo;120.0\n" +
			"5002;Pesable Con Costo;250.0\n" +
			"5003;Libre Con Costo;999.0\n",
	)
	res1, err := e.svc.ImportarStarPOS(conCaja(t), csvSinCol, dominio.OpcionesImportacion{
		ActualizarExistentes: &actualizar,
	})
	if err != nil {
		t.Fatalf("ImportarStarPOS sin columna costo: %v", err)
	}
	if res1.Totales.Actualizados != 2 || res1.Totales.SinCambios != 1 || res1.Totales.Advertencias != 0 {
		t.Fatalf("totales sin columna costo = %+v", res1.Totales)
	}

	normAct, _ := e.svc.Producto(conCaja(t), norm.ID)
	if *normAct.PrecioVentaCentavos != 12_000 || normAct.CostoCentavos != 5_000 {
		t.Errorf("normal actualizado = %+v; quiero precio 12000 y costo 5000 intacto", normAct)
	}
	pesAct, _ := e.svc.Producto(conCaja(t), pes.ID)
	if *pesAct.PrecioKgCentavos != 25_000 || pesAct.CostoCentavos != 8_000 {
		t.Errorf("pesable actualizado = %+v; quiero precio_kg 25000 y costo 8000 intacto", pesAct)
	}
	libAct, _ := e.svc.Producto(conCaja(t), lib.ID)
	if libAct.CostoCentavos != 4_000 {
		t.Errorf("libre = %+v; quiero costo 4000 intacto", libAct)
	}
	if n := e.contar("SELECT count(*) FROM historial_precio WHERE campo = 'COSTO'"); n != 0 {
		t.Errorf("generó %d filas de historial COSTO", n)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'COSTO_CAMBIADO'"); n != 0 {
		t.Errorf("generó %d filas de auditoría COSTO_CAMBIADO", n)
	}
	if res1.Detalle[0].CostoCentavos != 5_000 || res1.Detalle[1].CostoCentavos != 8_000 || res1.Detalle[2].CostoCentavos != 4_000 {
		t.Errorf("costos en detalle = (%d, %d, %d); quiero (5000, 8000, 4000)",
			res1.Detalle[0].CostoCentavos, res1.Detalle[1].CostoCentavos, res1.Detalle[2].CostoCentavos)
	}

	// Celda costo vacía tampoco pisa el costo curado.
	csvCeldaVacia := []byte(
		"referencia;nombre;precio;costo\n" +
			"5001;Normal Con Costo;130.0;\n" +
			"5003;Libre Con Costo;999.0;\n",
	)
	res2, err := e.svc.ImportarStarPOS(conCaja(t), csvCeldaVacia, dominio.OpcionesImportacion{
		ActualizarExistentes: &actualizar,
	})
	if err != nil {
		t.Fatalf("ImportarStarPOS celda costo vacía: %v", err)
	}
	if res2.Totales.Actualizados != 1 || res2.Totales.SinCambios != 1 || res2.Totales.Advertencias != 0 {
		t.Fatalf("totales celda vacía = %+v", res2.Totales)
	}
	normAct2, _ := e.svc.Producto(conCaja(t), norm.ID)
	if *normAct2.PrecioVentaCentavos != 13_000 || normAct2.CostoCentavos != 5_000 {
		t.Errorf("normal tras celda vacía = %+v; quiero precio 13000 y costo 5000", normAct2)
	}
	if n := e.contar("SELECT count(*) FROM historial_precio WHERE campo = 'COSTO'"); n != 0 {
		t.Errorf("celda vacía generó %d filas de historial COSTO", n)
	}
}

// RF-49, RNF-14, RNF-15, RN-20: incluir_inactivos=true crea bajas con activo=0
// y deleted_at en UTC sin codigo_barra ni importacion_mapeo, no pisa un activo
// existente ni bloquea una fila activa con la misma referencia, y unifica
// categorías nuevas con ClaveNombre.
func TestImportarStarPOS_IncluirInactivos_RN20(t *testing.T) {
	e := nuevoEntorno(t, true)
	activoExistente := e.crear(dominio.DatosProducto{
		Referencia:          ptr("5000"),
		Nombre:              "Activo Previo",
		CategoriaID:         e.categoria("Almacén", "Almacén"),
		Tipo:                dominio.TipoNormal,
		CostoCentavos:       3_000,
		PrecioVentaCentavos: centavos(10_000),
	})

	csv := strings.Join([]string{
		"referencia;nombre;barra;precio;costo;categoria_nombre;activo",
		"5000;Baja Sobre Existente;7790001000011;999.0;1.0;General;N",
		"5001;Producto Inactivo Previo;7790001000028;200.0;100.0;Lácteos;N",
		"5001;Producto Activo Mismo Ref;7790001000028;250.0;120.0;LÁCTEOS;S",
		"105;Inactivo Renumerado;7790001000035;80.0;40.0;General;N",
		"105;Activo Renumerado;7790001000035;95.0;50.0;General;S",
	}, "\n")

	incluir, act := true, true
	res, err := e.svc.ImportarStarPOS(conCaja(t), []byte(csv), dominio.OpcionesImportacion{
		IncluirInactivos:     &incluir,
		ActualizarExistentes: &act,
	})
	if err != nil {
		t.Fatalf("ImportarStarPOS incluir_inactivos=true: %v", err)
	}
	if res.Totales.SinCambios != 1 || res.Totales.Importados != 4 || res.Totales.Actualizados != 0 {
		t.Fatalf("totales = %+v; quiero SinCambios=1 Importados=4 Actualizados=0", res.Totales)
	}
	if !slices.Equal(res.Totales.CategoriasCreadas, []string{"Lácteos"}) {
		t.Errorf("CategoriasCreadas = %v; quiero [\"Lácteos\"]", res.Totales.CategoriasCreadas)
	}

	// El activo existente 5000 no fue modificado por la fila inactiva.
	p5000, _ := e.svc.Producto(conCaja(t), activoExistente.ID)
	if *p5000.PrecioVentaCentavos != 10_000 || p5000.CostoCentavos != 3_000 {
		t.Errorf("5000 fue alterado por fila inactiva: %+v", p5000)
	}
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("historial_precio = %d; quiero 0", n)
	}

	// Inactivos en SQLite: activo=0, deleted_at en UTC, sin codigo_barra ni importacion_mapeo.
	wantUTC := db.Fecha(e.reloj.Ahora().UTC())
	for _, nombre := range []string{"Producto Inactivo Previo", "Inactivo Renumerado"} {
		var (
			id        int64
			activo    int
			deletedAt string
		)
		if err := e.base.Lector().QueryRowContext(t.Context(),
			"SELECT id, activo, deleted_at FROM producto WHERE nombre = ?", nombre).Scan(&id, &activo, &deletedAt); err != nil {
			t.Fatalf("leer inactivo %q: %v", nombre, err)
		}
		if activo != 0 || deletedAt != wantUTC {
			t.Errorf("%q = (activo=%d, deleted_at=%q); quiero (0, %q)", nombre, activo, deletedAt, wantUTC)
		}
		if n := e.contar("SELECT count(*) FROM codigo_barra WHERE producto_id = ?", id); n != 0 {
			t.Errorf("inactivo %q tiene %d codigo_barra; quiero 0", nombre, n)
		}
		if n := e.contar("SELECT count(*) FROM importacion_mapeo WHERE producto_id = ?", id); n != 0 {
			t.Errorf("inactivo %q tiene %d importacion_mapeo; quiero 0", nombre, n)
		}
	}

	// Activos posteriores sí quedaron activos, con su barra y mapeo.
	act5001 := e.productoPorRef("5001")
	if act5001.Nombre != "Producto Activo Mismo Ref" || *act5001.PrecioVentaCentavos != 25_000 {
		t.Errorf("5001 activo = %+v", act5001)
	}
	if n := e.contar("SELECT count(*) FROM codigo_barra WHERE codigo = '7790001000028' AND producto_id = ?", act5001.ID); n != 1 {
		t.Errorf("barra de 5001 activo = %d; quiero 1", n)
	}
	act105 := e.productoPorNombre("Activo Renumerado")
	if n := e.contar("SELECT count(*) FROM importacion_mapeo WHERE origen = 'STARPOS' AND clave_origen = '105' AND producto_id = ?", act105.ID); n != 1 {
		t.Errorf("mapeo de 105 activo = %d; quiero 1", n)
	}
}

// CWE-1236: ExportarResumenStarPOSCSV neutraliza disparadores de fórmulas
// (=, +, -, @, \t, \r y variantes con espacios iniciales) en todas las celdas
// de texto sin alterar columnas enteras formateadas con strconv.
func TestExportarResumenStarPOSCSV_SanitizaFormulas_CWE1236(t *testing.T) {
	res := dominio.ResumenImportacion{
		Formato: dominio.FormatoImportacion{
			Codificacion: "=UTF-8",
			Separador:    "+;",
		},
		Totales: dominio.TotalesImportacion{
			Leidos:            1,
			Errores:           1,
			CategoriasACrear:  []string{"@CatMaliciosa"},
			CategoriasCreadas: []string{"-CatCreada"},
		},
		Detalle: []dominio.DetalleFilaImportacion{
			{
				Fila:               2,
				Resultado:          dominio.ResultadoFila("=ERROR"),
				ReferenciaOriginal: "+105",
				ReferenciaFinal:    "-4000",
				BarraOriginal:      "@7790001000011",
				BarraFinal:         "\t7790001000011",
				Nombre:             "\r=CMD|' /C calc'!A0",
				TipoCSV:            "  =NORMAL",
				TipoFinal:          "\n+NORMAL",
				Categoria:          " \t-General",
				Marca:              " @Marca",
				PrecioCentavos:     -1500,
				CostoCentavos:      2000,
				Mensaje:            "=HYPERLINK(\"http://evil\")",
			},
		},
	}

	rawCSV, err := servicio.ExportarResumenStarPOSCSV(res)
	if err != nil {
		t.Fatalf("ExportarResumenStarPOSCSV: %v", err)
	}
	r := csv.NewReader(bytes.NewReader(rawCSV))
	records, err := r.ReadAll()
	if err != nil {
		t.Fatalf("parsear CSV exportado: %v\n%s", err, rawCSV)
	}
	if len(records) != 4 {
		t.Fatalf("len(records) = %d; quiero 4", len(records))
	}

	// Fila 1 (resumen): celdas de texto neutralizadas, enteros intactos.
	sumRow := records[1]
	for idx, want := range map[int]string{
		0:  "'=UTF-8",
		1:  "'+;",
		2:  "1",
		12: "1",
		13: "'@CatMaliciosa",
		14: "'-CatCreada",
	} {
		if sumRow[idx] != want {
			t.Errorf("sumRow[%d] = %q; quiero %q", idx, sumRow[idx], want)
		}
	}

	// Fila 3 (detalle): todas las celdas de texto con "'" y enteros strconv intactos.
	detRow := records[3]
	if detRow[0] != "2" || detRow[2] != "false" || detRow[3] != "false" ||
		detRow[13] != "-1500" || detRow[14] != "2000" {
		t.Errorf("columnas strconv alteradas: fila=%q ren=%q adv=%q precio=%q costo=%q",
			detRow[0], detRow[2], detRow[3], detRow[13], detRow[14])
	}
	for _, idx := range []int{1, 4, 5, 6, 7, 8, 9, 10, 11, 12, 15} {
		if !strings.HasPrefix(detRow[idx], "'") {
			t.Errorf("detRow[%d] = %q no fue neutralizado con prefijo \"'\"", idx, detRow[idx])
		}
	}
}

// RF-49: el mensaje de archivo_muy_grande refleja MaxArchivoBytes configurado.
func TestImportarStarPOS_MensajeLimiteConfigurado(t *testing.T) {
	e := nuevoEntorno(t, true)
	cfg := dominio.ConfigImportadorPorDefecto()
	cfg.MaxArchivoBytes = 2048
	svc := servicio.NuevoConConfig(
		e.base,
		sqlite.NuevoRepositorio(e.base),
		e.reloj,
		auditoria.NuevoServicio(e.reloj, e.base, servicio.Acciones()...),
		cfg,
	)

	grande := bytes.Repeat([]byte("a"), 2049)
	_, err := svc.PrevisualizarImportacionStarPOS(conCaja(t), grande, dominio.OpcionesImportacion{})
	quiereCodigo(t, err, dominio.CodigoArchivoMuyGrande)
	de, ok := errors.AsType[*dominio.Error](err)
	if !ok {
		t.Fatalf("error = %T; quiero *dominio.Error", err)
	}
	if !strings.Contains(de.Mensaje, "2 KiB") || strings.Contains(de.Mensaje, "10 MiB") {
		t.Errorf("mensaje = %q; quiero referencia a 2 KiB sin 10 MiB hardcodeado", de.Mensaje)
	}
}

// RF-49, CP-12, RF-37 (I42): un artículo nuevo de StarPOS cuyo número ya lo usó el importador para renumerar otro
// producto es un alta con otro número; no pisa el precio ajeno, y al reimportar se reconoce por su clave.
func TestImportarStarPOS_NumeroPuestoPorElImportador_RF49(t *testing.T) {
	e := nuevoEntorno(t, true)
	si := true
	importar := func(opts dominio.OpcionesImportacion, filas ...string) dominio.ResumenImportacion {
		t.Helper()
		csv := "referencia;nombre;barra;precio\n" + strings.Join(filas, "\n") + "\n"
		r, err := e.svc.ImportarStarPOS(conCaja(t), []byte(csv), opts)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	actualizar := dominio.OpcionesImportacion{ActualizarExistentes: &si}
	quierePrecio := func(nombre string, precio int64) dominio.Producto {
		t.Helper()
		p := e.productoPorNombre(nombre)
		if int64(*p.PrecioVentaCentavos) != precio {
			t.Errorf("%s = %d; quiero %d", nombre, *p.PrecioVentaCentavos, precio)
		}
		return p
	}

	importar(dominio.OpcionesImportacion{}, "105;Turrón Fibra;105;25.0", "106;Alfajor;106;30.0")
	refTurron := *e.productoPorNombre("Turrón Fibra").Referencia
	refAlfajor := *e.productoPorNombre("Alfajor").Referencia

	// Salteando los existentes entra igual, con otro número y avisado en el resumen.
	r := importar(dominio.OpcionesImportacion{}, refTurron+";Aceite Nuevo 900ml;7790000000017;2500.0")
	d := r.Detalle[0]
	if d.Resultado != dominio.ResultadoImportado || !d.Renumerado || d.ReferenciaFinal == refTurron ||
		d.Mensaje != "Ese número ya era de otro producto. Código nuevo: "+d.ReferenciaFinal {
		t.Fatalf("aceite = %+v; quiero IMPORTADO con otro número", d)
	}
	// Actualizando, sin código de barras.
	r = importar(actualizar, refAlfajor+";Vinagre;;900.0")
	if r.Detalle[0].Resultado != dominio.ResultadoImportado {
		t.Fatalf("vinagre = %+v; quiero IMPORTADO", r.Detalle[0])
	}
	quierePrecio("Turrón Fibra", 2_500)
	quierePrecio("Alfajor", 3_000)
	quierePrecio("Aceite Nuevo 900ml", 250_000)
	quierePrecio("Vinagre", 90_000)

	// Reimportar no duplica: cada fila encuentra a su producto.
	antes := e.contar("SELECT count(*) FROM producto")
	r = importar(actualizar, "105;Turrón Fibra;105;26.0", "106;Alfajor;106;31.0",
		refTurron+";Aceite Nuevo 900ml;7790000000017;2600.0", refAlfajor+";Vinagre;;950.0")
	if r.Totales.Actualizados != 4 || e.contar("SELECT count(*) FROM producto") != antes {
		t.Errorf("reimportar = %+v; quiero 4 actualizados y ninguno nuevo", r.Totales)
	}
	quierePrecio("Turrón Fibra", 2_600)
	quierePrecio("Alfajor", 3_100)
	quierePrecio("Aceite Nuevo 900ml", 260_000)
	quierePrecio("Vinagre", 95_000)

	// En una planilla propia, el mismo número con el mismo nombre sí es ese producto.
	lista, err := e.svc.SubirListaProductos(conCaja(t), []byte("referencia;nombre;precio\n"+refTurron+";Turrón Fibra;27\n"))
	if err != nil {
		t.Fatal(err)
	}
	if lista.Totales.SinCambios != 1 || lista.Totales.Importados != 0 {
		t.Errorf("planilla = %+v; quiero 1 sin cambios", lista.Totales)
	}
}

// RF-93 RF-37 RF-49 (T-DIS-23, ADR 0081): importar con «actualizar existentes» un precio nuevo de un producto
// agrupado cambia todo el grupo: historial IMPORTACION por producto y sin etiquetas (la importación no encola).
func TestImportador_PropagaGrupo(t *testing.T) {
	e := nuevoEntorno(t, true)
	cat := e.categoria("Almacén", "Almacén")
	nuevo := func(ref, nombre string) dominio.Producto {
		return e.crearSinEtiqueta(dominio.DatosProducto{
			Referencia: ptr(ref), Nombre: nombre, CategoriaID: cat, Tipo: dominio.TipoNormal,
			CostoCentavos: 5_000, PrecioVentaCentavos: centavos(10_000),
		})
	}
	a, b := nuevo("5001", "Gaseosa Cola Original"), nuevo("5002", "Gaseosa Cola Zero")
	suelto := nuevo("5003", "Gaseosa Naranja")
	g := e.grupoCon("Gaseosa Cola", a, b)

	actualizar := true
	res, err := e.svc.ImportarStarPOS(conCaja(t), []byte("referencia;nombre;precio\n5001;Gaseosa Cola Original;120.0\n"),
		dominio.OpcionesImportacion{ActualizarExistentes: &actualizar})
	if err != nil {
		t.Fatalf("ImportarStarPOS: %v", err)
	}
	if res.Totales.Actualizados != 1 || res.Totales.Errores != 0 {
		t.Fatalf("totales = %+v; quiero 1 actualizado", res.Totales)
	}
	e.quierePrecioCosto(12_000, 5_000, a.ID, b.ID)
	e.quierePrecioCosto(10_000, 5_000, suelto.ID)
	e.quiereGrupo(g.ID, "Gaseosa Cola", 12_000, 5_000, 14000) // 7000 × 10000 / 5000
	for _, id := range []int64{a.ID, b.ID} {
		e.quiereHistorial(id, "IMPORTACION", "PRECIO", 10_000, 12_000)
		if n := e.pendientes(id, ""); n != 0 {
			t.Errorf("producto %d: %d etiquetas; la importación no encola", id, n)
		}
	}
	if n := len(e.historial(suelto.ID)); n != 0 {
		t.Errorf("el producto sin grupo tiene %d historiales", n)
	}
}

// RF-49, RN-17, RF-93: StarPOS exporta «0.0» cuando no tiene el costo.
// Reimportar con actualizar_existentes no borra el costo cargado ni la marca
// costo_real, tampoco en los demás productos del grupo de precio.
func TestImportador_CostoCeroNoPisaElCargado(t *testing.T) {
	e := nuevoEntorno(t, true)
	cat := e.categoria("Almacén", "Almacén")
	nuevo := func(ref, nombre string) dominio.Producto {
		return e.crearSinEtiqueta(dominio.DatosProducto{
			Referencia: ptr(ref), Nombre: nombre, CategoriaID: cat, Tipo: dominio.TipoNormal,
			CostoCentavos: 320_000, PrecioVentaCentavos: centavos(500_000),
		})
	}
	yerba, a, b := nuevo("5001", "Yerba 1kg"), nuevo("5002", "Gaseosa Cola"), nuevo("5003", "Gaseosa Zero")
	e.grupoCon("Gaseosas", a, b)

	actualizar := true
	res, err := e.svc.ImportarStarPOS(conCaja(t), []byte(
		"referencia;nombre;precio;costo\n5001;Yerba 1kg;5200.0;0.0\n5002;Gaseosa Cola;5200.0;0.0\n"),
		dominio.OpcionesImportacion{ActualizarExistentes: &actualizar})
	if err != nil {
		t.Fatalf("ImportarStarPOS: %v", err)
	}
	if res.Totales.Actualizados != 2 || res.Totales.Errores != 0 {
		t.Fatalf("totales = %+v; quiero 2 actualizados", res.Totales)
	}
	e.quierePrecioCosto(520_000, 320_000, yerba.ID, a.ID, b.ID)
	for _, id := range []int64{yerba.ID, a.ID, b.ID} {
		p, err := e.svc.Producto(conCaja(t), id)
		if err != nil {
			t.Fatal(err)
		}
		if !p.CostoReal {
			t.Errorf("%s perdió la marca de costo real", p.Nombre)
		}
	}
	if n := e.contar("SELECT count(*) FROM historial_precio WHERE campo = 'COSTO'"); n != 0 {
		t.Errorf("generó %d filas de historial COSTO", n)
	}
}

// RF-49, RF-34, RF-37 (M176): un producto cargado en la caja se reconoce por su código de barras aunque StarPOS le dé
// otro número, y el código de barras nuevo de un producto que ya existe se agrega al actualizar o se avisa al saltear.
func TestImportarStarPOS_ReconocePorCodigoDeBarras_RF49(t *testing.T) {
	const encabezado = "referencia;nombre;barra;precio\n"
	si := true
	actualizar := dominio.OpcionesImportacion{ActualizarExistentes: &si}
	preparar := func(t *testing.T) (*entorno, func(dominio.OpcionesImportacion, string) dominio.ResumenImportacion, dominio.Producto) {
		t.Helper()
		e := nuevoEntorno(t, true)
		cafe := e.crear(dominio.DatosProducto{
			Nombre: "Café nuevo", CategoriaID: e.categoria("Almacén", "Almacén"), Tipo: dominio.TipoNormal,
			PrecioVentaCentavos: centavos(100_000),
		})
		if _, err := e.svc.AgregarCodigo(conCaja(t), cafe.ID, "7790000000024", dominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
			t.Fatal(err)
		}
		return e, func(opts dominio.OpcionesImportacion, filas string) dominio.ResumenImportacion {
			t.Helper()
			r, err := e.svc.ImportarStarPOS(conCaja(t), []byte(encabezado+filas), opts)
			if err != nil {
				t.Fatal(err)
			}
			return r
		}, cafe
	}
	duenoDe := func(e *entorno, codigo string) int {
		return e.contar("SELECT coalesce(max(producto_id), 0) FROM codigo_barra WHERE codigo = '" + codigo + "'")
	}

	t.Run("mismo código, otro número", func(t *testing.T) {
		e, importar, cafe := preparar(t)
		r := importar(actualizar, "3970;Cafe Nuevo 250g;7790000000024;1500.0\n")
		if r.Totales.Actualizados != 1 || r.Totales.Duplicados != 0 {
			t.Fatalf("totales = %+v; quiero 1 actualizado", r.Totales)
		}
		if p, _ := e.svc.Producto(conCaja(t), cafe.ID); *p.PrecioVentaCentavos != 150_000 {
			t.Errorf("precio = %d; quiero 150000", *p.PrecioVentaCentavos)
		}
	})

	t.Run("código de un producto que tiene su propia fila", func(t *testing.T) {
		e, importar, _ := preparar(t)
		importar(dominio.OpcionesImportacion{}, "5001;Yerba;7790000000031;1000.0\n105;Fideo;7790000000048;500.0\n")
		r := importar(actualizar, "5002;Otra Yerba;7790000000031;9000.0\n5003;Otro Fideo;7790000000048;9000.0\n"+
			"5001;Yerba;7790000000055;1100.0\n105;Fideo;;600.0\n")
		if r.Totales.Duplicados != 2 || r.Totales.Actualizados != 2 {
			t.Fatalf("totales = %+v; quiero 2 duplicados y 2 actualizados", r.Totales)
		}
		if p := e.productoPorNombre("Yerba"); *p.PrecioVentaCentavos != 110_000 {
			t.Errorf("yerba = %d; quiero 110000", *p.PrecioVentaCentavos)
		}
		if p := e.productoPorNombre("Fideo"); *p.PrecioVentaCentavos != 60_000 {
			t.Errorf("fideo = %d; quiero 60000", *p.PrecioVentaCentavos)
		}
	})

	t.Run("dos artículos con los códigos de un mismo producto", func(t *testing.T) {
		e, importar, cafe := preparar(t)
		if _, err := e.svc.AgregarCodigo(conCaja(t), cafe.ID, "7790000000031", dominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
			t.Fatal(err)
		}
		r := importar(actualizar, "3000;Café suave;7790000000024;1500.0\n3001;Café fuerte;7790000000031;1700.0\n")
		if r.Totales.Duplicados != 2 || r.Totales.Actualizados != 0 {
			t.Fatalf("totales = %+v; quiero 2 duplicados", r.Totales)
		}
		const mensaje = "Duplicado: en el POS, este código de barras y el de otra fila son del mismo producto"
		if d := r.Detalle[0]; d.Mensaje != mensaje {
			t.Errorf("mensaje = %q; quiero %q", d.Mensaje, mensaje)
		}
		if p, _ := e.svc.Producto(conCaja(t), cafe.ID); *p.PrecioVentaCentavos != 100_000 {
			t.Errorf("precio = %d; quiero 100000", *p.PrecioVentaCentavos)
		}
		// El mismo código dos veces es una sola fila repetida: la primera sí actualiza.
		r = importar(actualizar, "3000;Café suave;7790000000024;1500.0\n3001;Café otro;7790000000024;1700.0\n")
		if r.Totales.Duplicados != 1 || r.Totales.Actualizados != 1 {
			t.Errorf("código repetido = %+v; quiero 1 duplicado y 1 actualizado", r.Totales)
		}
	})

	t.Run("el código de un pack no es el producto suelto", func(t *testing.T) {
		e, importar, cafe := preparar(t)
		if _, err := e.svc.AgregarCodigo(conCaja(t), cafe.ID, "7790000000031",
			dominio.DatosCodigoBarra{UnidadesPorPack: 6, PrecioPackCentavos: centavos(550_000)}); err != nil {
			t.Fatal(err)
		}
		r := importar(actualizar, "3000;Café;7790000000024;1100.0\n3001;Café x6;7790000000031;6000.0\n")
		if r.Totales.Actualizados != 1 || r.Totales.Duplicados != 1 {
			t.Fatalf("totales = %+v; quiero 1 actualizado y 1 duplicado", r.Totales)
		}
		if p, _ := e.svc.Producto(conCaja(t), cafe.ID); *p.PrecioVentaCentavos != 110_000 {
			t.Errorf("precio = %d; quiero 110000", *p.PrecioVentaCentavos)
		}
	})

	t.Run("sin columna de número, un producto que tiene su propia fila", func(t *testing.T) {
		e, _, _ := preparar(t)
		importar := func(opts dominio.OpcionesImportacion, filas string) dominio.ResumenImportacion {
			t.Helper()
			r, err := e.svc.ImportarStarPOS(conCaja(t), []byte("nombre;barra;precio\n"+filas), opts)
			if err != nil {
				t.Fatal(err)
			}
			return r
		}
		importar(dominio.OpcionesImportacion{}, "Jugo;;1000.0\n")
		jugo := e.productoPorNombre("Jugo").ID
		if _, err := e.svc.AgregarCodigo(conCaja(t), jugo, "7790000000031", dominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
			t.Fatal(err)
		}
		r := importar(actualizar, "Jugo;;1100.0\nJugo pera;7790000000031;1700.0\n")
		if r.Totales.Actualizados != 1 || r.Totales.Duplicados != 1 {
			t.Fatalf("totales = %+v; quiero 1 actualizado y 1 duplicado", r.Totales)
		}
		if p := e.productoPorNombre("Jugo"); *p.PrecioVentaCentavos != 110_000 {
			t.Errorf("jugo = %d; quiero 110000", *p.PrecioVentaCentavos)
		}
	})

	t.Run("código nuevo de un producto que ya existe", func(t *testing.T) {
		e, importar, _ := preparar(t)
		importar(dominio.OpcionesImportacion{}, "5001;Yerba;7790000000031;1000.0\n")
		yerba := int(e.productoPorNombre("Yerba").ID)
		const conNuevo = "5001;Yerba;7790000000055;1000.0\n"

		// Salteando los cargados no se toca, pero queda avisado.
		r := importar(dominio.OpcionesImportacion{}, conNuevo)
		if d := r.Detalle[0]; r.Totales.SinCambios != 1 || r.Totales.Advertencias != 1 || !d.Advertencia ||
			d.Mensaje != "Sin cambios: el producto ya existe (Trae un código de barras nuevo que no se agregó: 7790000000055)" {
			t.Errorf("salteando = %+v %+v", r.Totales, d)
		}
		if id := duenoDe(e, "7790000000055"); id != 0 {
			t.Errorf("salteando agregó el código al producto %d", id)
		}

		// Actualizando se agrega aunque el precio sea el mismo, y el anterior se conserva.
		r = importar(actualizar, conNuevo)
		if d := r.Detalle[0]; r.Totales.Actualizados != 1 || d.Advertencia ||
			d.Mensaje != "Actualizado: se agregó el código de barras 7790000000055" {
			t.Errorf("actualizando = %+v %+v", r.Totales, d)
		}
		if a, b := duenoDe(e, "7790000000031"), duenoDe(e, "7790000000055"); a != yerba || b != yerba {
			t.Errorf("códigos de los productos %d y %d; quiero los dos de %d", a, b, yerba)
		}
		if r = importar(actualizar, conNuevo); r.Totales.SinCambios != 1 || r.Totales.Advertencias != 0 {
			t.Errorf("repetir = %+v; quiero 1 sin cambios", r.Totales)
		}
	})

	t.Run("un pesable no lleva código de barras", func(t *testing.T) {
		e, importar, _ := preparar(t)
		e.crear(dominio.DatosProducto{
			Referencia: ptr("5001"), Nombre: "Queso", CategoriaID: e.categoria("Fiambrería", "Fiambrería"),
			Tipo: dominio.TipoPesable, PLU: ptr(int64(150)), PrecioKgCentavos: centavos(100_000),
		})
		r := importar(actualizar, "5001;Queso;7790000000055;1000.0\n")
		if r.Totales.SinCambios != 1 || duenoDe(e, "7790000000055") != 0 {
			t.Errorf("pesable = %+v; quiero sin cambios y sin código", r.Totales)
		}
	})
}

// RF-49 (M175): lo que StarPOS vendía pidiendo el precio o por balanza, y lo que queda en $0, sale con su aviso y con el
// producto para ir a la ficha. El de un producto que ya no es común no se repite.
func TestImportarStarPOS_ParaRevisar_RF49(t *testing.T) {
	const encabezado = "referencia;nombre;barra;precio;tipo;activo\n"
	const archivo = encabezado + "75;Alimento Gato;000000012;250.0;PRECIO-LIBRE;S\n" +
		"1463;Queso Suelto;;100.0;BALANZA-PRECIO;S\n" +
		"5001;Yerba;7790000000031;0.0;NORMAL;S\n" +
		"5002;Fideo;7790000000048;500.0;NORMAL;S\n" +
		"5003;Viejo;7790000000055;0.0;NORMAL;N\n"
	si := true
	e := nuevoEntorno(t, true)
	importar := func(csv string) dominio.ResumenImportacion {
		t.Helper()
		r, err := e.svc.ImportarStarPOS(conCaja(t), []byte(csv), dominio.OpcionesImportacion{ActualizarExistentes: &si, IncluirInactivos: &si})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	r := importar(archivo)
	if r.Totales.Importados != 5 || r.Totales.Advertencias != 3 {
		t.Fatalf("totales = %+v; quiero 5 importados y 3 advertencias", r.Totales)
	}
	for i, mensaje := range []string{
		"En StarPOS pedía el precio al vender: acá queda con precio fijo",
		"En StarPOS salía de la balanza: acá queda con precio fijo",
		"Está en $0: cargale el precio",
		"Importado",
	} {
		d := r.Detalle[i]
		if d.Mensaje != mensaje || d.Advertencia != (i < 3) {
			t.Errorf("%s = %q advertencia=%v; quiero %q", d.Nombre, d.Mensaje, d.Advertencia, mensaje)
		}
		if id := e.productoPorNombre(d.Nombre).ID; d.ProductoID != id {
			t.Errorf("%s: ProductoID = %d; quiero %d", d.Nombre, d.ProductoID, id)
		}
	}

	// Un producto ya cargado que queda en $0 también avisa.
	r = importar(encabezado + "5002;Fideo;7790000000048;0.0;NORMAL;S\n")
	if d := r.Detalle[0]; !d.Advertencia || d.Mensaje != "Actualizado: Está en $0: cargale el precio" ||
		d.ProductoID != e.productoPorNombre("Fideo").ID {
		t.Errorf("existente en $0 = %+v", d)
	}

	// Salteando los cargados, lo que en el POS sigue en $0 avisa igual; si ya tiene precio, no.
	r, err := e.svc.ImportarStarPOS(conCaja(t), []byte(encabezado+"5001;Yerba;7790000000031;0.0;NORMAL;S\n"+
		"1463;Queso Suelto;;0.0;NORMAL;S\n"), dominio.OpcionesImportacion{})
	if err != nil {
		t.Fatal(err)
	}
	if d := r.Detalle[0]; !d.Advertencia || d.Mensaje != "Sin cambios: el producto ya existe (Está en $0: cargale el precio)" {
		t.Errorf("salteado en $0 = %+v", d)
	}
	if d := r.Detalle[1]; d.Advertencia {
		t.Errorf("salteado con precio = %+v; quiero sin aviso", d)
	}

	// Ya pasado a pesable en el POS, no se vuelve a pedir que lo revisen.
	e.crear(dominio.DatosProducto{
		Referencia: ptr("1500"), Nombre: "Jamón", CategoriaID: e.categoria("Fiambrería", "Fiambrería"),
		Tipo: dominio.TipoPesable, PLU: ptr(int64(150)), PrecioKgCentavos: centavos(10_000),
	})
	if r = importar(encabezado + "1500;Jamón;;100.0;BALANZA-PRECIO;S\n"); r.Totales.Advertencias != 0 {
		t.Errorf("pesable ya revisado = %+v", r.Detalle[0])
	}
}
