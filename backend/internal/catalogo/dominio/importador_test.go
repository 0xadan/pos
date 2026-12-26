// RF-49, CP-12, @PC-1 HU-05, RN-20, RNF-12: autodetección de codificación y
// separador, parseo CSV, mapeo de columnas, reglas de códigos, equivalencias
// de genéricos, renumeración en 2 pasadas, topes, duplicados y planificación pura.
// T-PC1-06.
package dominio_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

func leerStarPOS(t *testing.T, nombre string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "starpos", nombre))
	if err != nil {
		t.Fatalf("leer testdata/starpos/%s: %v", nombre, err)
	}
	return b
}

func estadoBase() dominio.EstadoCatalogoImportacion {
	return dominio.EstadoCatalogoImportacion{
		Categorias: []dominio.CategoriaExistente{
			{ID: 1, Rubro: "Almacén", Nombre: "General"},
			{ID: 2, Rubro: "Almacén", Nombre: "Almacén"},
			{ID: 3, Rubro: "Fiambrería", Nombre: "Fiambrería"},
			{ID: 4, Rubro: "Panadería", Nombre: "Panadería"},
			{ID: 5, Rubro: "Verdulería", Nombre: "Verdulería"},
		},
		Codigos: map[string]int64{},
		Mapeos:  map[string]int64{},
	}
}

func buscarDetallePorNombre(t *testing.T, res dominio.ResumenImportacion, nombre string) dominio.DetalleFilaImportacion {
	t.Helper()
	for _, d := range res.Detalle {
		if d.Nombre == nombre {
			return d
		}
	}
	t.Fatalf("no está la fila %q en el detalle", nombre)
	return dominio.DetalleFilaImportacion{}
}

func verificarInvarianteTotales(t *testing.T, tot dominio.TotalesImportacion, filasDetalle int) {
	t.Helper()
	suma := tot.Importados + tot.Actualizados + tot.SinCambios + tot.Descartados + tot.Duplicados + tot.Errores
	if suma != tot.Leidos {
		t.Errorf("invariante de totales roto: %d + %d + %d + %d + %d + %d = %d; Leidos = %d",
			tot.Importados, tot.Actualizados, tot.SinCambios, tot.Descartados, tot.Duplicados, tot.Errores, suma, tot.Leidos)
	}
	if tot.DescartadosGenericos+tot.InactivosOmitidos != tot.Descartados {
		t.Errorf("DescartadosGenericos (%d) + InactivosOmitidos (%d) != Descartados (%d)",
			tot.DescartadosGenericos, tot.InactivosOmitidos, tot.Descartados)
	}
	if filasDetalle != tot.Leidos {
		t.Errorf("len(Detalle) = %d; quiero Leidos = %d", filasDetalle, tot.Leidos)
	}
}

// RF-49, CP-12, @PC-1 HU-05: autodetección de codificación (UTF-8 / Windows-1252)
// y separador (, / ;) sobre archivos reales y sintéticos, más rechazo de archivos
// vacíos/binarios/sin separador y conservación de filas mal formadas por número.
func TestDecodificarYDetectarCSV_CP12(t *testing.T) {
	t.Run("ARTICULOS.csv real (ASCII/UTF-8, punto y coma, 31 columnas, 2 filas)", func(t *testing.T) {
		a, err := dominio.ParsearCSVStarPOS(leerStarPOS(t, "ARTICULOS.csv"))
		if err != nil {
			t.Fatalf("ParsearCSVStarPOS(ARTICULOS.csv): %v", err)
		}
		if a.Codificacion != dominio.CodificacionUTF8 {
			t.Errorf("Codificacion = %q; quiero %q", a.Codificacion, dominio.CodificacionUTF8)
		}
		if a.Separador != ";" {
			t.Errorf("Separador = %q; quiero \";\"", a.Separador)
		}
		if len(a.Columnas) != 31 {
			t.Errorf("len(Columnas) = %d; quiero 31", len(a.Columnas))
		}
		if len(a.Filas) != 2 {
			t.Fatalf("len(Filas) = %d; quiero 2", len(a.Filas))
		}
		if a.Filas[0].Numero != 2 || a.Filas[0].Campos[2] != "Mendia Tapa De Empanadas 390g" {
			t.Errorf("fila 0 = %+v", a.Filas[0])
		}
		if a.Filas[1].Numero != 3 || a.Filas[1].Campos[2] != "Mendia Pascualina Criolla 400g" {
			t.Errorf("fila 1 = %+v", a.Filas[1])
		}
	})

	t.Run("ARTICULOS1.csv real (Windows-1252 sin BOM, coma con comillas, 1934 filas)", func(t *testing.T) {
		a, err := dominio.ParsearCSVStarPOS(leerStarPOS(t, "ARTICULOS1.csv"))
		if err != nil {
			t.Fatalf("ParsearCSVStarPOS(ARTICULOS1.csv): %v", err)
		}
		if a.Codificacion != dominio.CodificacionWindows1252 {
			t.Errorf("Codificacion = %q; quiero %q", a.Codificacion, dominio.CodificacionWindows1252)
		}
		if a.Separador != "," {
			t.Errorf("Separador = %q; quiero \",\"", a.Separador)
		}
		if len(a.Columnas) != 31 {
			t.Errorf("len(Columnas) = %d; quiero 31", len(a.Columnas))
		}
		if len(a.Filas) != 1934 {
			t.Fatalf("len(Filas) = %d; quiero 1934", len(a.Filas))
		}
		nombres := map[string]bool{}
		for _, f := range a.Filas {
			nombres[f.Campos[2]] = true
		}
		esperados := []string{
			"Arcor Azúcar Mascabo 500g",
			"Ledesma Azúcar 1kg",
			"Frau Alcohol 96° 500ml",
			"Imperial Golden Lata  473cm³",
			"Lucchetti Cabello de Ángel 500g",
			"Ñandecoga Harina de Maíz 900g",
			"Tregar Yogur Des. Arándano C/Frutas 160g",
			"Bavaria Crème Que/Azul 150g",
			"Cif Bio Activé Detergente Limón 300ml",
			"Lux Jabón Jazmín 3 x 125g",
			"Cif Baño Gatillo 500ml",
			"Arcor Turrón",
			"La Campagnola Atún al Natural 300g",
			"Taragüi Té 25s",
			"Cepita Naranja 1,5L",
			"Hellmann's Mayonesa 475g",
		}
		for _, n := range esperados {
			if !nombres[n] {
				t.Errorf("no se preservó el nombre %q tras decodificar Windows-1252", n)
			}
		}
	})

	t.Run("CSV punto y coma Windows-1252 con Azúcar y tabla 0x80-0x9F", func(t *testing.T) {
		// Azúcar (0xFA), € (0x80), comillas tipográficas (0x93/0x94), 0x81 indefinido → U+FFFD,
		// y coma dentro de comillas para probar que el detector ignora comas entrecomilladas.
		raw := append(
			[]byte("referencia;nombre;barra;precio\r\n"),
			[]byte("5000;\"Az\xfacar, \x80 \x93test\x94 \x81\";7790000000011;120.0\r\n")...,
		)
		a, err := dominio.ParsearCSVStarPOS(raw)
		if err != nil {
			t.Fatalf("ParsearCSVStarPOS cp1252 ;: %v", err)
		}
		if a.Codificacion != dominio.CodificacionWindows1252 || a.Separador != ";" {
			t.Errorf("formato = (%q, %q); quiero (%q, %q)", a.Codificacion, a.Separador, dominio.CodificacionWindows1252, ";")
		}
		want := "Azúcar, € “test” \uFFFD"
		if got := a.Filas[0].Campos[1]; got != want {
			t.Errorf("nombre decodificado = %q; quiero %q", got, want)
		}
	})

	t.Run("UTF-8 con BOM y sin BOM", func(t *testing.T) {
		conBOM := append([]byte{0xEF, 0xBB, 0xBF}, []byte("referencia,nombre,precio\n5000,Azúcar 1kg,100.0\n")...)
		a, err := dominio.ParsearCSVStarPOS(conBOM)
		if err != nil {
			t.Fatalf("UTF-8 con BOM: %v", err)
		}
		if a.Codificacion != dominio.CodificacionUTF8 || a.Separador != "," {
			t.Errorf("con BOM = (%q, %q)", a.Codificacion, a.Separador)
		}
		if a.Columnas[0] != "referencia" {
			t.Errorf("quedó BOM pegado en la primera columna: %q", a.Columnas[0])
		}
		if a.Filas[0].Campos[1] != "Azúcar 1kg" {
			t.Errorf("nombre = %q", a.Filas[0].Campos[1])
		}

		sinBOM := []byte("referencia;nombre;precio\n5000;Azúcar Ñandú;100.0\n")
		b, err := dominio.ParsearCSVStarPOS(sinBOM)
		if err != nil {
			t.Fatalf("UTF-8 sin BOM: %v", err)
		}
		if b.Codificacion != dominio.CodificacionUTF8 || b.Separador != ";" {
			t.Errorf("sin BOM = (%q, %q)", b.Codificacion, b.Separador)
		}
	})

	t.Run("rechaza vacío, binario con NUL, BOM roto o sin separador", func(t *testing.T) {
		malos := []struct {
			nombre string
			datos  []byte
		}{
			{"vacío", []byte{}},
			{"solo espacios", []byte("   \r\n  ")},
			{"byte NUL", []byte("referencia;nombre;precio\n1;A\x00B;10.0\n")},
			{"BOM UTF-8 inválido", []byte{0xEF, 0xBB, 0xBF, 0xFF, 0xFE}},
			{"sin separador", []byte("referencia nombre precio\n1 Azucar 100\n")},
		}
		for _, c := range malos {
			t.Run(c.nombre, func(t *testing.T) {
				_, err := dominio.ParsearCSVStarPOS(c.datos)
				quiereCodigo(t, err, dominio.CodigoDatosInvalidos)
			})
		}
	})

	t.Run("fila con cantidad de columnas incorrecta se reporta sin abortar el resto", func(t *testing.T) {
		raw := []byte(
			"referencia;nombre;barra;precio\n" +
				"5000;Producto Uno;7790001000011;100.0\n" +
				"5001;Fila Rota Sin Precio\n" +
				"5002;Producto Dos;7790001000028;200.0\n",
		)
		a, err := dominio.ParsearCSVStarPOS(raw)
		if err != nil {
			t.Fatalf("ParsearCSVStarPOS: %v", err)
		}
		plan, err := dominio.PlanificarImportacion(a, dominio.OpcionesImportacion{}, estadoBase(), dominio.ConfigImportadorPorDefecto())
		if err != nil {
			t.Fatalf("PlanificarImportacion: %v", err)
		}
		verificarInvarianteTotales(t, plan.Resumen.Totales, len(plan.Resumen.Detalle))
		if plan.Resumen.Totales.Leidos != 3 || plan.Resumen.Totales.Importados != 2 || plan.Resumen.Totales.Errores != 1 {
			t.Fatalf("totales = %+v; quiero Leidos=3 Importados=2 Errores=1", plan.Resumen.Totales)
		}
		errFila := plan.Resumen.Detalle[1]
		if errFila.Fila != 3 || errFila.Resultado != dominio.ResultadoError || !strings.Contains(errFila.Mensaje, "fila 3") {
			t.Errorf("detalle fila rota = %+v; quiero Fila=3 Resultado=ERROR con \"fila 3\"", errFila)
		}
	})
}

// RF-49, CP-12, @PC-1 HU-05, RN-20: equivalencias de genéricos PRECIO-LIBRE,
// conservación de NORMAL con barra de letras, renumeración en 2 pasadas >= 4000,
// conservación de 1–9 y ceros iniciales en barra, conversión con advertencia de
// PRECIO-LIBRE/BALANZA-PRECIO no genéricos, inactivos N e invariante de totales.
func TestPlanificarImportacion_EquivalenciasYCodigos_CP12(t *testing.T) {
	csvTexto := strings.Join([]string{
		"referencia;nombre;barra;precio;costo;iva;categoria_nombre;marca_nombre;tipo;activo",
		// Genéricos PRECIO-LIBRE equivalentes → DESCARTADO
		"1523;Verduleria;Ver1356;0.0;0.0;21.0;General;;PRECIO-LIBRE;S",
		"1522;Huevos;HU123467;90.0;0.0;21.0;General;;PRECIO-LIBRE;S",
		"1363;Fiambres;01;0.0;0.0;21.0;General;;PRECIO-LIBRE;S",
		"1357;Pan;000000002;70.0;1.6529;21.0;General;;PRECIO-LIBRE;S",
		// NORMAL con barra con letras o reservada → se conserva, barra descartada + advertencia
		"1281;Terma Cuyano 1.35l;c;140.0;15.0;21.0;General;;NORMAL;S",
		"105;Arcor Fideo 500g;105;110.0;0.0;21.0;General;;NORMAL;S",
		// Renumeraciones varias (05, ABC, vacía) que NO deben pisar 4000/4001 que vienen después
		"05;Choque Generico;7790001000011;150.0;0.0;21.0;General;;NORMAL;S",
		"ABC;Codigo Con Letras;7790001000028;160.0;0.0;21.0;General;;NORMAL;S",
		";Sin Referencia;7790001000035;170.0;0.0;21.0;General;;NORMAL;S",
		"4000;Ya Usa 4000 en CSV;7790001000042;180.0;0.0;21.0;General;;NORMAL;S",
		"4001;Ya Usa 4001 en CSV;7790001000059;190.0;0.0;21.0;General;;NORMAL;S",
		// Referencia 1 dígito y barra con ceros iniciales → se conservan tal cual
		"5;Producto Ref Corta;000000011;200.0;0.0;21.0;General;;NORMAL;S",
		// No genéricos PRECIO-LIBRE y BALANZA-PRECIO → NORMAL con advertencia
		"75;Alimento Gato;000000012;250.0;0.0;21.0;General;;PRECIO-LIBRE;S",
		"1463;Producto de Balanza;99998;100.0;0.0;21.0;General;;BALANZA-PRECIO;S",
		// Inactivo N
		"490;Fiambres Viejo;1;1.0;0.0;21.0;General;;BALANZA-PRECIO;N",
	}, "\n")

	archivo, err := dominio.ParsearCSVStarPOS([]byte(csvTexto))
	if err != nil {
		t.Fatalf("ParsearCSVStarPOS: %v", err)
	}

	// Simulamos que en la base ya existe ref "4002".
	est := estadoBase()
	precio4002 := dinero.Centavos(10_000)
	est.Productos = []dominio.ProductoImportable{
		{ID: 99, Referencia: ptr("4002"), Nombre: "Existente 4002", Tipo: dominio.TipoNormal, CategoriaID: 1, PrecioVentaCentavos: &precio4002},
	}

	cfg := dominio.ConfigImportadorPorDefecto()
	cfg.ReferenciaInicial = 4000 // para que la renumeración se cruce con 4000–4002
	plan, err := dominio.PlanificarImportacion(archivo, dominio.OpcionesImportacion{}, est, cfg)
	if err != nil {
		t.Fatalf("PlanificarImportacion: %v", err)
	}
	tot := plan.Resumen.Totales
	verificarInvarianteTotales(t, tot, len(plan.Resumen.Detalle))

	if tot.Leidos != 15 || tot.Importados != 10 || tot.Descartados != 5 ||
		tot.DescartadosGenericos != 4 || tot.InactivosOmitidos != 1 || tot.Renumerados != 3 {
		t.Fatalf("totales = %+v; quiero Leidos=15 Importados=10 Descartados=5 (Genericos=4 Inactivos=1) Renumerados=4", tot)
	}
	// Advertencias: Terma (barra c), Arcor Fideo (barra 105), Alimento Gato (PRECIO-LIBRE), Producto de Balanza (BALANZA-PRECIO).
	if tot.Advertencias != 4 {
		t.Errorf("Advertencias = %d; quiero 4", tot.Advertencias)
	}

	// Genéricos descartados con mención al destino.
	for _, g := range []struct{ nombre, gen string }{
		{"Verduleria", "04"}, {"Huevos", "05"}, {"Fiambres", "01"}, {"Pan", "02"},
	} {
		d := buscarDetallePorNombre(t, plan.Resumen, g.nombre)
		if d.Resultado != dominio.ResultadoDescartado || !strings.Contains(d.Mensaje, g.gen) {
			t.Errorf("genérico %s = %+v; quiero DESCARTADO mencionando %s", g.nombre, d, g.gen)
		}
	}

	// Terma Cuyano: NORMAL con barra "c" no se descarta, queda sin barra y con advertencia.
	terma := buscarDetallePorNombre(t, plan.Resumen, "Terma Cuyano 1.35l")
	if terma.Resultado != dominio.ResultadoImportado || terma.ReferenciaFinal != "1281" ||
		terma.BarraFinal != "" || !terma.Advertencia || terma.Renumerado {
		t.Errorf("Terma = %+v", terma)
	}

	// 4000 y 4001 del CSV conservan sus referencias sin renumerarse.
	for _, ref := range []struct{ nombre, r string }{
		{"Ya Usa 4000 en CSV", "4000"}, {"Ya Usa 4001 en CSV", "4001"}, {"Producto Ref Corta", "5"},
	} {
		d := buscarDetallePorNombre(t, plan.Resumen, ref.nombre)
		if d.ReferenciaFinal != ref.r || d.Renumerado {
			t.Errorf("%s = %+v; quiero ReferenciaFinal=%s Renumerado=false", ref.nombre, d, ref.r)
		}
	}

	// Ceros a la izquierda en barra preservados.
	refCorta := buscarDetallePorNombre(t, plan.Resumen, "Producto Ref Corta")
	if refCorta.BarraFinal != "000000011" {
		t.Errorf("BarraFinal = %q; quiero \"000000011\"", refCorta.BarraFinal)
	}

	// Renumerados (>= 4000, sin chocar con 4000, 4001 del CSV ni 4002 de DB, y sin duplicados).
	vistas := map[string]bool{"4000": true, "4001": true, "4002": true}
	for _, n := range []string{"Arcor Fideo 500g", "Choque Generico", "Codigo Con Letras", "Sin Referencia"} {
		d := buscarDetallePorNombre(t, plan.Resumen, n)
		// El que venía sin código recibe uno, pero no cuenta como código que cambió (RF-49).
		if d.Renumerado != (n != "Sin Referencia") || d.ReferenciaFinal == "" {
			t.Errorf("%s no quedó renumerado como se esperaba: %+v", n, d)
		}
		if n == "Sin Referencia" && strings.Contains(d.Mensaje, "Renumerado") {
			t.Errorf("sin código de origen no dice «Renumerado»: %q", d.Mensaje)
		}
		if err := dominio.ValidarReferencia(d.ReferenciaFinal); err != nil {
			t.Errorf("%s referencia final %q inválida: %v", n, d.ReferenciaFinal, err)
		}
		if vistas[d.ReferenciaFinal] {
			t.Errorf("%s colisionó con referencia %q", n, d.ReferenciaFinal)
		}
		vistas[d.ReferenciaFinal] = true
	}

	// PRECIO-LIBRE no genérico y BALANZA-PRECIO → NORMAL con advertencia.
	for _, n := range []string{"Alimento Gato", "Producto de Balanza"} {
		d := buscarDetallePorNombre(t, plan.Resumen, n)
		if d.Resultado != dominio.ResultadoImportado || d.TipoFinal != string(dominio.TipoNormal) || !d.Advertencia {
			t.Errorf("%s = %+v; quiero IMPORTADO como NORMAL con advertencia", n, d)
		}
	}

	// Verificar altas generadas: Terma y Arcor Fideo sin barra; Alimento Gato con barra 000000012;
	// los renumerados con ref original no vacía tienen ClaveOrigen.
	for _, alta := range plan.Altas {
		if alta.Datos.Nombre == "Terma Cuyano 1.35l" || alta.Datos.Nombre == "Arcor Fideo 500g" {
			if alta.Barra != nil {
				t.Errorf("%s tiene Barra = %q; quiero nil", alta.Datos.Nombre, *alta.Barra)
			}
		}
		if alta.Datos.Nombre == "Arcor Fideo 500g" && (alta.ClaveOrigen == nil || *alta.ClaveOrigen == "") {
			t.Errorf("Arcor Fideo 500g renumerado sin ClaveOrigen para importacion_mapeo")
		}
		if alta.Datos.Nombre == "Alimento Gato" && (alta.Barra == nil || *alta.Barra != "000000012") {
			t.Errorf("Alimento Gato Barra = %v; quiero \"000000012\"", alta.Barra)
		}
		if !alta.Activo {
			t.Errorf("alta %s quedó inactiva con incluir_inactivos=false", alta.Datos.Nombre)
		}
	}

	t.Run("CSV sin columna tipo descarta prefijo con letras explícito Ver1356", func(t *testing.T) {
		minCSV := []byte("referencia;nombre;barra;precio\n1523;Verduleria;Ver1356;0.0\n5000;Yerba;7790387000013;1000.0\n")
		a, err := dominio.ParsearCSVStarPOS(minCSV)
		if err != nil {
			t.Fatal(err)
		}
		p, err := dominio.PlanificarImportacion(a, dominio.OpcionesImportacion{}, estadoBase(), dominio.ConfigImportadorPorDefecto())
		if err != nil {
			t.Fatal(err)
		}
		if p.Resumen.Totales.DescartadosGenericos != 1 || p.Resumen.Totales.Importados != 1 {
			t.Errorf("totales sin columna tipo = %+v", p.Resumen.Totales)
		}
	})

	t.Run("incluir_inactivos=true importa bajas sin codigo_barra", func(t *testing.T) {
		incluir := true
		p, err := dominio.PlanificarImportacion(archivo, dominio.OpcionesImportacion{IncluirInactivos: &incluir}, est, dominio.ConfigImportadorPorDefecto())
		if err != nil {
			t.Fatal(err)
		}
		verificarInvarianteTotales(t, p.Resumen.Totales, len(p.Resumen.Detalle))
		if p.Resumen.Totales.InactivosOmitidos != 0 || p.Resumen.Totales.Importados != 11 {
			t.Errorf("con incluir_inactivos=true: %+v", p.Resumen.Totales)
		}
		var encontro bool
		for _, alta := range p.Altas {
			if alta.Datos.Nombre == "Fiambres Viejo" {
				encontro = true
				if alta.Activo {
					t.Error("Fiambres Viejo debería quedar Activo=false")
				}
				if alta.Barra != nil {
					t.Errorf("producto inactivo no debe crear codigo_barra, quedó %q", *alta.Barra)
				}
			}
		}
		if !encontro {
			t.Error("no se generó el alta inactiva de Fiambres Viejo")
		}
	})
}

// RF-49, CP-12, RNF-12, RN-20: sumar_iva_al_costo (true vs false), precios sin
// redondeo RF-40, errores por fila sin abortar (tope > $100M, negativos, nombre),
// duplicados intra-CSV sin pisar, mapeo explícito y categorías faltantes/vacías.
func TestPlanificarImportacion_PreciosTopesYDuplicados_RF49(t *testing.T) {
	t.Run("IVA al costo true vs false y sin redondeo RF-40", func(t *testing.T) {
		raw := []byte(
			"referencia;nombre;barra;precio;costo;iva\n" +
				"5000;Yogur;7790001000011;1130.0;18.1818;21.0\n" +
				"5001;Panchos;7790001000028;150.0;96.694214876;21.0\n",
		)
		a, err := dominio.ParsearCSVStarPOS(raw)
		if err != nil {
			t.Fatal(err)
		}
		conIVA := true
		pCon, err := dominio.PlanificarImportacion(a, dominio.OpcionesImportacion{SumarIVAAlCosto: &conIVA}, estadoBase(), dominio.ConfigImportadorPorDefecto())
		if err != nil {
			t.Fatal(err)
		}
		// Precio 1130.0 → 113000 (sin redondeo RF-40 al múltiplo $50).
		if *pCon.Altas[0].Datos.PrecioVentaCentavos != 113_000 || pCon.Altas[0].Datos.CostoCentavos != 2200 {
			t.Errorf("con IVA Yogur = precio %d costo %d; quiero 113000 y 2200",
				*pCon.Altas[0].Datos.PrecioVentaCentavos, pCon.Altas[0].Datos.CostoCentavos)
		}
		if pCon.Altas[1].Datos.CostoCentavos != 11_700 {
			t.Errorf("con IVA Panchos costo = %d; quiero 11700", pCon.Altas[1].Datos.CostoCentavos)
		}

		sinIVA := false
		pSin, err := dominio.PlanificarImportacion(a, dominio.OpcionesImportacion{SumarIVAAlCosto: &sinIVA}, estadoBase(), dominio.ConfigImportadorPorDefecto())
		if err != nil {
			t.Fatal(err)
		}
		if pSin.Altas[0].Datos.CostoCentavos != 1818 || pSin.Altas[1].Datos.CostoCentavos != 9669 {
			t.Errorf("sin IVA costos = (%d, %d); quiero (1818, 9669)", pSin.Altas[0].Datos.CostoCentavos, pSin.Altas[1].Datos.CostoCentavos)
		}
	})

	t.Run("errores por fila sin abortar y duplicados intra-CSV", func(t *testing.T) {
		nombreLargo := strings.Repeat("a", 101)
		marcaLarga := strings.Repeat("m", 61)
		raw := []byte(strings.Join([]string{
			"referencia;nombre;barra;precio;costo;iva;categoria_nombre;marca_nombre",
			"5000;Primero Valido;7790001000011;100.0;50.0;0;;",
			"5001;Precio Supera Tope;;100000000.01;0;0;;",
			"5002;Costo Supera Tope;;100.0;100000000.01;0;;",
			"5003;Precio Negativo;;-10.0;0;0;;",
			"5004;Costo Negativo;;10.0;-5.0;0;;",
			"5005;Precio Invalido;;1.250,50;0;0;;",
			"5006;;7790001000028;10.0;0;0;;",
			"5007;" + nombreLargo + ";;10.0;0;0;;",
			"5008;Marca Muy Larga;;10.0;0;0;;" + marcaLarga,
			// Duplicados intra-CSV por referencia y por barra
			"5000;Duplicado Por Ref;7790001000097;999.0;0;0;;",
			"5009;Duplicado Por Barra;7790001000011;888.0;0;0;;",
			// Último válido después de todos los errores y duplicados
			"5010;Ultimo Valido;7790001000103;250.0;0;0;;",
		}, "\n"))

		a, err := dominio.ParsearCSVStarPOS(raw)
		if err != nil {
			t.Fatal(err)
		}
		plan, err := dominio.PlanificarImportacion(a, dominio.OpcionesImportacion{}, estadoBase(), dominio.ConfigImportadorPorDefecto())
		if err != nil {
			t.Fatal(err)
		}
		tot := plan.Resumen.Totales
		verificarInvarianteTotales(t, tot, len(plan.Resumen.Detalle))
		if tot.Leidos != 12 || tot.Importados != 2 || tot.Errores != 8 || tot.Duplicados != 2 {
			t.Fatalf("totales = %+v; quiero Leidos=12 Importados=2 Errores=8 Duplicados=2", tot)
		}
		if len(plan.Altas) != 2 || plan.Altas[0].Datos.Nombre != "Primero Valido" || plan.Altas[1].Datos.Nombre != "Ultimo Valido" {
			t.Errorf("altas = %+v", plan.Altas)
		}
		if *plan.Altas[0].Datos.PrecioVentaCentavos != 10_000 {
			t.Errorf("un duplicado pisó el precio original: %d", *plan.Altas[0].Datos.PrecioVentaCentavos)
		}
	})

	t.Run("mapeo explícito y categorías faltantes o vacías", func(t *testing.T) {
		raw := []byte(
			"cod_int;articulo;ean;pvp;costo_neto;tasa;rubro_cat;fab\n" +
				"5000;Leche Entera 1L;7790002000010;300.0;200.0;0;Lácteos;La Serenísima\n" +
				"5001;Yogur Natural;7790002000027;150.0;0;0;Lácteos;\n" +
				"5002;Sal Fina 500g;7790002000034;90.0;0;0;;Celusal\n" +
				"5003;Fideo Tallarín;7790002000041;120.0;0;0;general;\n",
		)
		a, err := dominio.ParsearCSVStarPOS(raw)
		if err != nil {
			t.Fatal(err)
		}
		opts := dominio.OpcionesImportacion{
			Mapeo: map[string]string{
				"referencia":       "cod_int",
				"nombre":           "articulo",
				"barra":            "ean",
				"precio":           "pvp",
				"costo":            "costo_neto",
				"iva":              "tasa",
				"categoria_nombre": "rubro_cat",
				"marca_nombre":     "fab",
			},
		}
		plan, err := dominio.PlanificarImportacion(a, opts, estadoBase(), dominio.ConfigImportadorPorDefecto())
		if err != nil {
			t.Fatal(err)
		}
		if plan.Resumen.Totales.Importados != 4 {
			t.Fatalf("totales = %+v; quiero Importados=4", plan.Resumen.Totales)
		}
		// "Lácteos" debe aparecer una sola vez en CategoriasACrear; "General" y "general" ya existen.
		if !slices.Equal(plan.CategoriasACrear, []string{"Lácteos"}) ||
			!slices.Equal(plan.Resumen.Totales.CategoriasACrear, []string{"Lácteos"}) {
			t.Errorf("CategoriasACrear = (%v, %v); quiero [\"Lácteos\"]",
				plan.CategoriasACrear, plan.Resumen.Totales.CategoriasACrear)
		}
		// "Sal Fina 500g" con categoría vacía → "General" (ID 1).
		if plan.Altas[2].Datos.CategoriaID != 1 {
			t.Errorf("Sal Fina CategoriaID = %d; quiero 1 (General)", plan.Altas[2].Datos.CategoriaID)
		}
		// "Fideo Tallarín" con "general" → MismoNombre coincide con ID 1.
		if plan.Altas[3].Datos.CategoriaID != 1 {
			t.Errorf("Fideo Tallarín CategoriaID = %d; quiero 1 (General)", plan.Altas[3].Datos.CategoriaID)
		}

		// Columnas obligatorias o mapeo inválido → datos_invalidos.
		sinPrecio, _ := dominio.ParsearCSVStarPOS([]byte("nombre;barra\nYerba;7790387000013\n"))
		_, err = dominio.PlanificarImportacion(sinPrecio, dominio.OpcionesImportacion{}, estadoBase(), dominio.ConfigImportadorPorDefecto())
		quiereCodigo(t, err, dominio.CodigoDatosInvalidos)

		_, err = dominio.PlanificarImportacion(a, dominio.OpcionesImportacion{
			Mapeo: map[string]string{"nombre": "articulo", "precio": "no_existe"},
		}, estadoBase(), dominio.ConfigImportadorPorDefecto())
		quiereCodigo(t, err, dominio.CodigoDatosInvalidos)
	})

	t.Run("rechaza -0 y -0.004 en precio y costo con y sin IVA", func(t *testing.T) {
		casos := []struct {
			nombre   string
			sumarIVA bool
			csv      string
		}{
			{"precio -0", true, "referencia;nombre;precio;costo\n5000;A;-0;10.0\n"},
			{"precio -0.004", false, "referencia;nombre;precio;costo\n5000;A;-0.004;10.0\n"},
			{"costo -0 con IVA", true, "referencia;nombre;precio;costo;iva\n5000;A;10.0;-0;21.0\n"},
			{"costo -0.004 con IVA", true, "referencia;nombre;precio;costo;iva\n5000;A;10.0;-0.004;21.0\n"},
			{"costo -0 sin IVA", false, "referencia;nombre;precio;costo\n5000;A;10.0;-0\n"},
			{"costo -0.004 sin IVA", false, "referencia;nombre;precio;costo\n5000;A;10.0;-0.004\n"},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				a, err := dominio.ParsearCSVStarPOS([]byte(c.csv))
				if err != nil {
					t.Fatal(err)
				}
				sIVA := c.sumarIVA
				plan, err := dominio.PlanificarImportacion(a, dominio.OpcionesImportacion{SumarIVAAlCosto: &sIVA}, estadoBase(), dominio.ConfigImportadorPorDefecto())
				if err != nil {
					t.Fatal(err)
				}
				verificarInvarianteTotales(t, plan.Resumen.Totales, len(plan.Resumen.Detalle))
				if plan.Resumen.Totales.Errores != 1 || plan.Resumen.Totales.Importados != 0 {
					t.Fatalf("totales = %+v; quiero Errores=1 Importados=0", plan.Resumen.Totales)
				}
				if plan.Resumen.Detalle[0].Resultado != dominio.ResultadoError {
					t.Errorf("resultado = %s; quiero ERROR", plan.Resumen.Detalle[0].Resultado)
				}
			})
		}
	})

	t.Run("actualizar_existentes=true sin costo conserva CostoCentavos existente y omite advertencia en PRECIO_LIBRE", func(t *testing.T) {
		est := estadoBase()
		pv := dinero.Centavos(10_000)
		pk := dinero.Centavos(20_000)
		est.Productos = []dominio.ProductoImportable{
			{ID: 10, Referencia: ptr("5001"), Nombre: "Normal Curado", Tipo: dominio.TipoNormal, CategoriaID: 1, CostoCentavos: 5_000, PrecioVentaCentavos: &pv},
			{ID: 11, Referencia: ptr("5002"), Nombre: "Pesable Curado", Tipo: dominio.TipoPesable, CategoriaID: 3, CostoCentavos: 8_000, PrecioKgCentavos: &pk},
			{ID: 12, Referencia: ptr("5003"), Nombre: "Libre Curado", Tipo: dominio.TipoPrecioLibre, CategoriaID: 1, CostoCentavos: 4_000},
		}
		casos := []struct {
			nombre string
			csv    string
		}{
			{
				nombre: "CSV sin columna costo",
				csv: strings.Join([]string{
					"referencia;nombre;precio",
					"5001;Normal Curado;120.0",
					"5002;Pesable Curado;250.0",
					"5003;Libre Curado;999.0",
					"5004;Nuevo Sin Costo;150.0",
				}, "\n"),
			},
			{
				nombre: "CSV con celda costo vacía",
				csv: strings.Join([]string{
					"referencia;nombre;precio;costo",
					"5001;Normal Curado;120.0;",
					"5002;Pesable Curado;250.0;  ",
					"5003;Libre Curado;999.0;",
					"5004;Nuevo Sin Costo;150.0;",
				}, "\n"),
			},
			{
				// StarPOS trae «0.0» en casi todos los costos (RF-49).
				nombre: "CSV con costo 0.0",
				csv: strings.Join([]string{
					"referencia;nombre;precio;costo",
					"5001;Normal Curado;120.0;0.0",
					"5002;Pesable Curado;250.0;0",
					"5003;Libre Curado;999.0;0.0",
					"5004;Nuevo Sin Costo;150.0;0.0",
				}, "\n"),
			},
		}
		act := true
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				a, err := dominio.ParsearCSVStarPOS([]byte(c.csv))
				if err != nil {
					t.Fatal(err)
				}
				plan, err := dominio.PlanificarImportacion(a, dominio.OpcionesImportacion{ActualizarExistentes: &act}, est, dominio.ConfigImportadorPorDefecto())
				if err != nil {
					t.Fatal(err)
				}
				tot := plan.Resumen.Totales
				verificarInvarianteTotales(t, tot, len(plan.Resumen.Detalle))
				if tot.Actualizados != 2 || tot.SinCambios != 1 || tot.Importados != 1 || tot.Advertencias != 0 {
					t.Fatalf("totales = %+v; quiero Actualizados=2 SinCambios=1 Importados=1 Advertencias=0", tot)
				}
				if len(plan.Actualizaciones) != 2 {
					t.Fatalf("len(Actualizaciones) = %d; quiero 2", len(plan.Actualizaciones))
				}
				for _, u := range plan.Actualizaciones {
					if u.Precios.CostoCentavos != nil {
						t.Errorf("actualización %+v pisó CostoCentavos; quiero nil", u)
					}
				}
				if len(plan.Altas) != 1 || plan.Altas[0].Datos.CostoCentavos != 0 {
					t.Errorf("alta nueva sin costo = %+v; quiero CostoCentavos=0", plan.Altas)
				}
				if d := buscarDetallePorNombre(t, plan.Resumen, "Normal Curado"); d.CostoCentavos != 5_000 {
					t.Errorf("detalle Normal Curado CostoCentavos = %d; quiero 5000", d.CostoCentavos)
				}
				if d := buscarDetallePorNombre(t, plan.Resumen, "Pesable Curado"); d.CostoCentavos != 8_000 {
					t.Errorf("detalle Pesable Curado CostoCentavos = %d; quiero 8000", d.CostoCentavos)
				}
				lib := buscarDetallePorNombre(t, plan.Resumen, "Libre Curado")
				if lib.Resultado != dominio.ResultadoOmitido || lib.CostoCentavos != 4_000 || lib.Advertencia || strings.Contains(lib.Mensaje, "se actualizó solo el costo") {
					t.Errorf("detalle Libre Curado = %+v; quiero OMITIDO con CostoCentavos=4000 y sin advertencia", lib)
				}
			})
		}

		// PRECIO_LIBRE con mismo costo explícito tampoco emite advertencia falsa.
		aEq, _ := dominio.ParsearCSVStarPOS([]byte("referencia;nombre;precio;costo;iva\n5003;Libre Curado;999.0;40.0;0\n"))
		pEq, err := dominio.PlanificarImportacion(aEq, dominio.OpcionesImportacion{ActualizarExistentes: &act}, est, dominio.ConfigImportadorPorDefecto())
		if err != nil {
			t.Fatal(err)
		}
		if pEq.Resumen.Totales.SinCambios != 1 || pEq.Resumen.Totales.Advertencias != 0 || pEq.Resumen.Detalle[0].Advertencia {
			t.Errorf("PRECIO_LIBRE sin cambios no debe advertir: %+v", pEq.Resumen)
		}
	})

	t.Run("incluir_inactivos=true no pisa existente activo ni bloquea referencia activa posterior", func(t *testing.T) {
		est := estadoBase()
		pv := dinero.Centavos(10_000)
		est.Productos = []dominio.ProductoImportable{
			{ID: 10, Referencia: ptr("5000"), Nombre: "Activo DB", Tipo: dominio.TipoNormal, CategoriaID: 1, CostoCentavos: 3_000, PrecioVentaCentavos: &pv},
		}
		csv := strings.Join([]string{
			"referencia;nombre;barra;precio;costo;activo",
			"5000;Baja Sobre Activo DB;7790001000011;999.0;1.0;N",
			"5001;Baja Previa;7790001000028;200.0;100.0;N",
			"5001;Activa Posterior;7790001000028;250.0;120.0;S",
			"5001;Segunda Baja Repetida;;100.0;50.0;N",
			"105;Baja Renumerada;7790001000035;80.0;40.0;N",
		}, "\n")
		a, err := dominio.ParsearCSVStarPOS([]byte(csv))
		if err != nil {
			t.Fatal(err)
		}
		incluir, act := true, true
		plan, err := dominio.PlanificarImportacion(a, dominio.OpcionesImportacion{
			IncluirInactivos:     &incluir,
			ActualizarExistentes: &act,
		}, est, dominio.ConfigImportadorPorDefecto())
		if err != nil {
			t.Fatal(err)
		}
		tot := plan.Resumen.Totales
		verificarInvarianteTotales(t, tot, len(plan.Resumen.Detalle))
		if tot.SinCambios != 1 || tot.Importados != 3 || tot.Duplicados != 1 || tot.Actualizados != 0 || len(plan.Actualizaciones) != 0 {
			t.Fatalf("totales = %+v len(Actualizaciones)=%d", tot, len(plan.Actualizaciones))
		}
		omit := buscarDetallePorNombre(t, plan.Resumen, "Baja Sobre Activo DB")
		if omit.Resultado != dominio.ResultadoOmitido || omit.Mensaje != "Producto inactivo en CSV: se conserva el activo existente sin cambios." {
			t.Errorf("detalle Baja Sobre Activo DB = %+v", omit)
		}
		dup := buscarDetallePorNombre(t, plan.Resumen, "Segunda Baja Repetida")
		if dup.Resultado != dominio.ResultadoDuplicado {
			t.Errorf("Segunda Baja Repetida = %+v; quiero DUPLICADO", dup)
		}
		for _, alta := range plan.Altas {
			switch alta.Datos.Nombre {
			case "Baja Previa":
				if alta.Activo || alta.Barra != nil {
					t.Errorf("Baja Previa = %+v; quiero Activo=false Barra=nil", alta)
				}
			case "Activa Posterior":
				if !alta.Activo || alta.Barra == nil || *alta.Barra != "7790001000028" {
					t.Errorf("Activa Posterior = %+v; quiero Activo=true Barra=7790001000028", alta)
				}
			case "Baja Renumerada":
				if alta.Activo || alta.Barra != nil || alta.ClaveOrigen != nil {
					t.Errorf("Baja Renumerada = %+v; quiero Activo=false Barra=nil ClaveOrigen=nil", alta)
				}
			}
		}
	})

	t.Run("categorias nuevas deduplicadas con ClaveNombre y MensajeArchivoMuyGrande", func(t *testing.T) {
		a, _ := dominio.ParsearCSVStarPOS([]byte("referencia;nombre;precio;categoria_nombre\n5000;A;10;Lácteos\n5001;B;20;LÁCTEOS\n"))
		plan, err := dominio.PlanificarImportacion(a, dominio.OpcionesImportacion{}, estadoBase(), dominio.ConfigImportadorPorDefecto())
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(plan.CategoriasACrear, []string{"Lácteos"}) {
			t.Errorf("CategoriasACrear = %v; quiero [\"Lácteos\"]", plan.CategoriasACrear)
		}
		if got := dominio.MensajeArchivoMuyGrande(10 << 20); !strings.Contains(got, "10 MiB") {
			t.Errorf("MensajeArchivoMuyGrande(10 MiB) = %q", got)
		}
		if got := dominio.MensajeArchivoMuyGrande(512 << 10); !strings.Contains(got, "512 KiB") {
			t.Errorf("MensajeArchivoMuyGrande(512 KiB) = %q", got)
		}
		if got := dominio.MensajeArchivoMuyGrande(1500); !strings.Contains(got, "1500 bytes") {
			t.Errorf("MensajeArchivoMuyGrande(1500) = %q", got)
		}
	})
}
