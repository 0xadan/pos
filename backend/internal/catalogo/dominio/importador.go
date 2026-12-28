package dominio

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// Codificaciones soportadas por el importador StarPOS (RF-49, CP-12).
const (
	CodificacionUTF8        = "UTF-8"
	CodificacionWindows1252 = "Windows-1252"
)

// ResultadoFila es el resultado de procesar una fila del CSV.
type ResultadoFila string

// Resultados posibles por fila en el resumen de importación.
const (
	ResultadoImportado   ResultadoFila = "IMPORTADO"
	ResultadoActualizado ResultadoFila = "ACTUALIZADO"
	ResultadoOmitido     ResultadoFila = "OMITIDO"
	ResultadoDescartado  ResultadoFila = "DESCARTADO"
	ResultadoDuplicado   ResultadoFila = "DUPLICADO"
	ResultadoError       ResultadoFila = "ERROR"
)

// EquivalenciasGenericos mapea códigos de StarPOS que equivalen a genéricos 01–09.
type EquivalenciasGenericos struct {
	Prefijos map[string]string
	Exactos  map[string]string
}

// ConfigImportador define las reglas configurables del importador StarPOS.
type ConfigImportador struct {
	Equivalencias        EquivalenciasGenericos
	SumarIVAAlCosto      bool
	IncluirInactivos     bool
	ActualizarExistentes bool
	ReferenciaInicial    int64
	MaxArchivoBytes      int64
}

// ConfigImportadorPorDefecto devuelve la configuración estándar del importador.
func ConfigImportadorPorDefecto() ConfigImportador {
	return ConfigImportador{
		Equivalencias: EquivalenciasGenericos{
			Prefijos: map[string]string{
				"Ver": "04",
				"HU":  "05",
			},
			Exactos: map[string]string{
				"01":        "01",
				"02":        "02",
				"000000002": "02",
			},
		},
		SumarIVAAlCosto:      true,
		IncluirInactivos:     false,
		ActualizarExistentes: false,
		ReferenciaInicial:    50000,    // lejos de los números que StarPOS sigue dando (ADR 0008)
		MaxArchivoBytes:      10 << 20, // 10 MiB
	}
}

// ValidarConfigImportador verifica que las equivalencias apunten a genéricos
// válidos (01–09), que referencia_inicial sea libre (RN-20) y max_archivo_bytes > 0.
func ValidarConfigImportador(c ConfigImportador) error {
	for pref, dest := range c.Equivalencias.Prefijos {
		if strings.TrimSpace(pref) == "" {
			return DatosInvalidos("Hay un prefijo vacío en las equivalencias del importador.")
		}
		if !esGenerico(dest) {
			return DatosInvalidos("Cada equivalencia tiene que apuntar a un genérico de 01 a 09.")
		}
	}
	for cod, dest := range c.Equivalencias.Exactos {
		if strings.TrimSpace(cod) == "" {
			return DatosInvalidos("Hay un código exacto vacío en las equivalencias del importador.")
		}
		if !esGenerico(dest) {
			return DatosInvalidos("Cada equivalencia tiene que apuntar a un genérico de 01 a 09.")
		}
	}
	if c.ReferenciaInicial <= 0 {
		return DatosInvalidos("La referencia inicial tiene que ser mayor a cero.")
	}
	if err := ValidarReferencia(strconv.FormatInt(c.ReferenciaInicial, 10)); err != nil {
		return err
	}
	if c.MaxArchivoBytes <= 0 {
		return DatosInvalidos("El tamaño máximo de archivo tiene que ser mayor a cero.")
	}
	return nil
}

// MensajeArchivoMuyGrande formatea en rioplatense el mensaje por superar maxBytes.
func MensajeArchivoMuyGrande(maxBytes int64) string {
	if maxBytes <= 0 {
		maxBytes = ConfigImportadorPorDefecto().MaxArchivoBytes
	}
	switch {
	case maxBytes >= 1<<20 && maxBytes%(1<<20) == 0:
		return fmt.Sprintf("El archivo supera el tamaño máximo permitido (%d MiB).", maxBytes>>20)
	case maxBytes >= 1<<10 && maxBytes%(1<<10) == 0:
		return fmt.Sprintf("El archivo supera el tamaño máximo permitido (%d KiB).", maxBytes>>10)
	default:
		return fmt.Sprintf("El archivo supera el tamaño máximo permitido (%d bytes).", maxBytes)
	}
}

// FilaCSV representa una fila de datos con su número de línea real en el archivo.
type FilaCSV struct {
	Numero int
	Campos []string
}

// ArchivoCSV es el resultado de decodificar, detectar formato y parsear un CSV.
type ArchivoCSV struct {
	Codificacion string
	Separador    string
	Columnas     []string
	Filas        []FilaCSV
}

// tablaWin1252 mapea los bytes 0x80–0x9F de Windows-1252 a sus runas Unicode.
// Los 5 códigos indefinidos (0x81, 0x8D, 0x8F, 0x90, 0x9D) mapean a U+FFFD.
var tablaWin1252 = [32]rune{
	0x20AC, 0xFFFD, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021, // 0x80–0x87
	0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0xFFFD, 0x017D, 0xFFFD, // 0x88–0x8F
	0xFFFD, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014, // 0x90–0x97
	0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0xFFFD, 0x017E, 0x0178, // 0x98–0x9F
}

func decodificarWindows1252(raw []byte) string {
	var b strings.Builder
	b.Grow(len(raw) + len(raw)/8)
	for _, c := range raw {
		switch {
		case c < 0x80:
			b.WriteByte(c)
		case c <= 0x9F:
			b.WriteRune(tablaWin1252[c-0x80])
		default:
			b.WriteRune(rune(c))
		}
	}
	return b.String()
}

var bomUTF8 = []byte{0xEF, 0xBB, 0xBF}

func decodificarTextoCSV(contenido []byte) (string, string, error) {
	if len(bytes.TrimSpace(contenido)) == 0 {
		return "", "", DatosInvalidos("El archivo CSV está vacío.")
	}
	if bytes.IndexByte(contenido, 0) >= 0 {
		return "", "", DatosInvalidos("El archivo no parece un CSV de texto.")
	}
	if bytes.HasPrefix(contenido, bomUTF8) {
		sinBOM := contenido[len(bomUTF8):]
		if !utf8.Valid(sinBOM) {
			return "", "", DatosInvalidos("El archivo dice ser UTF-8 pero tiene caracteres inválidos.")
		}
		if len(bytes.TrimSpace(sinBOM)) == 0 {
			return "", "", DatosInvalidos("El archivo CSV está vacío.")
		}
		return string(sinBOM), CodificacionUTF8, nil
	}
	if utf8.Valid(contenido) {
		return string(contenido), CodificacionUTF8, nil
	}
	return decodificarWindows1252(contenido), CodificacionWindows1252, nil
}

// detectarSeparador inspecciona hasta las primeras 10 líneas no vacías contando
// ',' y ';' fuera de comillas.
func detectarSeparador(texto string) (string, error) {
	type conteoLinea struct {
		comas      int
		puntoComas int
	}
	var muestras []conteoLinea
	enComillas := false
	actual := conteoLinea{}
	tieneTexto := false

	for i := 0; i < len(texto) && len(muestras) < 10; i++ {
		c := texto[i]
		if c == '\r' {
			continue
		}
		if c == '\n' && !enComillas {
			if tieneTexto {
				muestras = append(muestras, actual)
				actual = conteoLinea{}
				tieneTexto = false
			}
			continue
		}
		if c != ' ' && c != '\t' && c != '\n' {
			tieneTexto = true
		}
		if c == '"' {
			if enComillas && i+1 < len(texto) && texto[i+1] == '"' {
				i++
				continue
			}
			enComillas = !enComillas
			continue
		}
		if !enComillas {
			switch c {
			case ',':
				actual.comas++
			case ';':
				actual.puntoComas++
			}
		}
	}
	if tieneTexto && len(muestras) < 10 {
		muestras = append(muestras, actual)
	}
	if len(muestras) == 0 {
		return "", DatosInvalidos("El archivo CSV está vacío.")
	}

	cab := muestras[0]
	if cab.comas == 0 && cab.puntoComas == 0 {
		return "", DatosInvalidos("No se detectó separador (, o ;) en el archivo CSV.")
	}
	if cab.puntoComas > 0 && cab.comas == 0 {
		return ";", nil
	}
	if cab.comas > 0 && cab.puntoComas == 0 {
		return ",", nil
	}

	// Ambos aparecen en la cabecera: elegir el más consistente en las líneas siguientes.
	var consComas, consPC, totComas, totPC int
	for _, m := range muestras {
		totComas += m.comas
		totPC += m.puntoComas
		if m.comas == cab.comas {
			consComas++
		}
		if m.puntoComas == cab.puntoComas {
			consPC++
		}
	}
	if consPC > consComas || (consPC == consComas && totPC >= totComas) {
		return ";", nil
	}
	return ",", nil
}

// MaxFilasLista acota las filas de una lista subida desde el primer uso.
const MaxFilasLista = 20_000

// ParsearCSVLista es ParsearCSVStarPOS con el tope de MaxFilasLista: corta apenas lo pasa.
func ParsearCSVLista(contenido []byte) (ArchivoCSV, error) {
	return parsearCSV(contenido, MaxFilasLista, "", "")
}

// ParsearCSVStarPOS detecta codificación (UTF-8 / Windows-1252) y separador
// (, / ;), y devuelve las columnas y filas con sus números de línea reales.
func ParsearCSVStarPOS(contenido []byte) (ArchivoCSV, error) {
	return parsearCSV(contenido, 0, "", "")
}

// parsearCSV es la lectura común; maxFilas 0 = sin tope.
func parsearCSV(contenido []byte, maxFilas int, codifElegida, sepElegido string) (ArchivoCSV, error) {
	texto, codif, err := decodificarTextoCSV(contenido)
	if err != nil {
		return ArchivoCSV{}, err
	}
	switch codifElegida {
	case "", codif:
	case CodificacionWindows1252:
		texto, codif = decodificarWindows1252(bytes.TrimPrefix(contenido, bomUTF8)), CodificacionWindows1252
	case CodificacionUTF8:
		return ArchivoCSV{}, DatosInvalidos("El archivo no está en UTF-8. Elegí el formato de Windows.")
	default:
		return ArchivoCSV{}, DatosInvalidos("Elegí UTF-8 o el formato de Windows.")
	}
	var sep string
	switch sepElegido {
	case ",", ";":
		sep = sepElegido
	case "":
		if sep, err = detectarSeparador(texto); err != nil {
			return ArchivoCSV{}, err
		}
	default:
		return ArchivoCSV{}, DatosInvalidos("Los datos se separan con coma o con punto y coma.")
	}

	r := csv.NewReader(strings.NewReader(texto))
	r.Comma = rune(sep[0])
	r.LazyQuotes = true
	r.FieldsPerRecord = -1

	cabecera, err := r.Read()
	if err != nil {
		return ArchivoCSV{}, DatosInvalidos("No se pudo leer el encabezado del archivo CSV.")
	}
	cols := make([]string, len(cabecera))
	algunaNoVacia := false
	for i, c := range cabecera {
		cols[i] = strings.TrimSpace(c)
		if cols[i] != "" {
			algunaNoVacia = true
		}
	}
	if !algunaNoVacia || len(cols) == 0 {
		return ArchivoCSV{}, DatosInvalidos("El encabezado del archivo CSV está vacío.")
	}

	var filas []FilaCSV
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			linea, _ := r.FieldPos(0)
			return ArchivoCSV{}, DatosInvalidos(fmt.Sprintf("El archivo CSV tiene un error de formato cerca de la línea %d.", linea))
		}
		if maxFilas > 0 && len(filas) == maxFilas {
			return ArchivoCSV{}, &Error{CodigoArchivoMuyGrande,
				"La lista tiene más de 20.000 filas. Partila en archivos más chicos y subilos de a uno."}
		}
		linea, _ := r.FieldPos(0)
		filas = append(filas, FilaCSV{
			Numero: linea,
			Campos: rec,
		})
	}

	return ArchivoCSV{
		Codificacion: codif,
		Separador:    sep,
		Columnas:     cols,
		Filas:        filas,
	}, nil
}

// ProductoImportable es la vista mínima de un producto activo en la base
// usada para planificar la idempotencia e importación.
type ProductoImportable struct {
	ID                  int64
	Referencia          *string
	Nombre              string
	Tipo                Tipo
	CategoriaID         int64
	CostoCentavos       dinero.Centavos
	PrecioVentaCentavos *dinero.Centavos
	PrecioKgCentavos    *dinero.Centavos
}

// CategoriaExistente representa una categoría activa en el catálogo.
type CategoriaExistente struct {
	ID     int64
	Rubro  string
	Nombre string
}

// EstadoCatalogoImportacion es el snapshot del catálogo actual para planificar.
type EstadoCatalogoImportacion struct {
	Productos  []ProductoImportable
	Codigos    map[string]int64
	Packs      map[string]bool // códigos de Codigos que son de un pack: el artículo de ese código no es el producto suelto
	Mapeos     map[string]int64
	Categorias []CategoriaExistente
}

// OpcionesImportacion parametriza una corrida de previsualización o importación.
type OpcionesImportacion struct {
	Mapeo                map[string]string
	SumarIVAAlCosto      *bool
	IncluirInactivos     *bool
	ActualizarExistentes *bool
	// PorNombre son las reglas de subir una lista (el importador de StarPOS no las usa): los importes se leen a la
	// argentina; una fila sin referencia ni código de barras es el producto activo con ese nombre, y una con un código
	// nuevo, el de ese nombre que no tiene código; dos filas sin código con el mismo nombre y distinto precio son error.
	PorNombre bool
	// Separador ("," o ";") y Codificacion (UTF-8 o Windows-1252) pisan lo detectado; vacíos = detectar.
	Separador    string
	Codificacion string
}

// FormatoImportacion informa el formato detectado y el mapeo aplicado.
type FormatoImportacion struct {
	Codificacion       string
	Separador          string
	ColumnasDetectadas []string
	MapeoAplicado      map[string]string
}

// TotalesImportacion resume los conteos del resultado (invariante:
// Importados + Actualizados + SinCambios + Descartados + Duplicados + Errores == Leidos).
type TotalesImportacion struct {
	Leidos               int
	Importados           int
	Actualizados         int
	SinCambios           int
	Descartados          int
	DescartadosGenericos int
	InactivosOmitidos    int
	Renumerados          int
	Advertencias         int
	Duplicados           int
	Errores              int
	CategoriasACrear     []string
	CategoriasCreadas    []string
}

// DetalleFilaImportacion describe el resultado de una fila del CSV.
type DetalleFilaImportacion struct {
	Fila               int
	ProductoID         int64 // 0 en la vista previa de un alta y en lo que no entra
	Resultado          ResultadoFila
	Renumerado         bool
	Advertencia        bool
	ReferenciaOriginal string
	ReferenciaFinal    string
	BarraOriginal      string
	BarraFinal         string
	Nombre             string
	TipoCSV            string
	TipoFinal          string
	Categoria          string
	Marca              string
	PrecioCentavos     dinero.Centavos
	CostoCentavos      dinero.Centavos
	Mensaje            string
}

// AnalisisCSV es lo que se sabe de un archivo antes de elegir las columnas.
type AnalisisCSV struct {
	Codificacion  string
	Separador     string
	Columnas      []string
	MapeoSugerido map[string]string
	FilasTotal    int
	Primeras      [][]string
}

// ResumenImportacion es la salida completa de previsualizar o importar.
type ResumenImportacion struct {
	Formato FormatoImportacion
	Totales TotalesImportacion
	Detalle []DetalleFilaImportacion
}

// AltaImportacion representa un producto nuevo a insertar.
type AltaImportacion struct {
	Fila            int
	Datos           DatosProducto
	CategoriaNombre string
	Activo          bool
	Barra           *string
	ClaveOrigen     *string
}

// ActualizacionImportacion representa un cambio de importes sobre un existente.
type ActualizacionImportacion struct {
	Fila       int
	ProductoID int64
	Precios    PreciosACambiar
	// Barra es un código de barras nuevo para agregarle (nil = ninguno).
	Barra *string
}

// PlanImportacion es el plan puro generado por PlanificarImportacion.
type PlanImportacion struct {
	Resumen          ResumenImportacion
	CategoriasACrear []string
	Altas            []AltaImportacion
	Actualizaciones  []ActualizacionImportacion
}

var camposLogicosImportador = map[string]bool{
	"referencia":       true,
	"nombre":           true,
	"barra":            true,
	"precio":           true,
	"costo":            true,
	"iva":              true,
	"categoria_nombre": true,
	"marca_nombre":     true,
	"tipo":             true,
	"activo":           true,
}

var nombresGenericos = map[string]string{
	"01": "Fiambres",
	"02": "Pan",
	"03": "Facturas",
	"04": "Verdulería",
	"05": "Huevos",
	"06": "Oferta",
}

func resolverMapeo(columnas []string, explicito map[string]string) (map[string]string, map[string]int, error) {
	colIdxExacto := make(map[string]int, len(columnas))
	colIdxLower := make(map[string]int, len(columnas))
	for i, c := range columnas {
		if _, ok := colIdxExacto[c]; !ok {
			colIdxExacto[c] = i
		}
		lc := strings.ToLower(strings.TrimSpace(c))
		if _, ok := colIdxLower[lc]; !ok {
			colIdxLower[lc] = i
		}
	}

	mapeo := make(map[string]string)
	indices := make(map[string]int)

	if len(explicito) > 0 {
		for campo, colCSV := range explicito {
			if !camposLogicosImportador[campo] {
				return nil, nil, DatosInvalidos(fmt.Sprintf("El campo de mapeo %q no es válido.", campo))
			}
			colTrim := strings.TrimSpace(colCSV)
			if colTrim == "" {
				continue
			}
			idx, ok := colIdxExacto[colTrim]
			if !ok {
				idx, ok = colIdxLower[strings.ToLower(colTrim)]
			}
			if !ok {
				return nil, nil, DatosInvalidos(fmt.Sprintf("La columna %q no existe en el archivo CSV.", colCSV))
			}
			mapeo[campo] = columnas[idx]
			indices[campo] = idx
		}
	} else {
		for i, c := range columnas {
			lc := strings.ToLower(strings.TrimSpace(c))
			if camposLogicosImportador[lc] {
				if _, ok := indices[lc]; !ok {
					mapeo[lc] = c
					indices[lc] = i
				}
			}
		}
	}

	if _, ok := indices["nombre"]; !ok {
		return nil, nil, DatosInvalidos("Falta mapear la columna nombre.")
	}
	if _, ok := indices["precio"]; !ok {
		return nil, nil, DatosInvalidos("Falta mapear la columna precio.")
	}
	return mapeo, indices, nil
}

// importeLista pasa un importe escrito a la argentina («1.200», «$ 980») al formato que leen las funciones de
// shared/dinero. Vacío queda vacío y lo que no se entiende, inválido: nunca se adivina.
func importeLista(texto string) string {
	if texto == "" {
		return ""
	}
	v, err := dinero.ParsearImporteAR(texto)
	if err != nil || v < 0 {
		return "?"
	}
	return fmt.Sprintf("%d.%02d", v/100, v%100)
}

func campoDe(fila FilaCSV, indices map[string]int, clave string) string {
	idx, ok := indices[clave]
	if !ok || idx < 0 || idx >= len(fila.Campos) {
		return ""
	}
	return strings.TrimSpace(fila.Campos[idx])
}

func detectarEquivalenciaGenerico(ref, barra, tipoCSV string, tieneColTipo bool, eq EquivalenciasGenericos, prefijosOrdenados []string) (codOrigen, genDest string, ok bool) {
	tipoUpper := strings.ToUpper(strings.TrimSpace(tipoCSV))
	esPrecioLibre := tipoUpper == "PRECIO-LIBRE" || tipoUpper == "PRECIO_LIBRE"

	if tieneColTipo && !esPrecioLibre {
		return "", "", false
	}

	buscarExacto := func(cod string) (string, bool) {
		if cod == "" {
			return "", false
		}
		dest, existe := eq.Exactos[cod]
		return dest, existe
	}
	buscarPrefijo := func(cod string) (string, bool) {
		if cod == "" {
			return "", false
		}
		for _, pref := range prefijosOrdenados {
			if strings.HasPrefix(cod, pref) {
				return eq.Prefijos[pref], true
			}
		}
		return "", false
	}

	if esPrecioLibre {
		for _, cand := range []string{barra, ref} {
			if dest, hit := buscarExacto(cand); hit {
				return cand, dest, true
			}
			if dest, hit := buscarPrefijo(cand); hit {
				return cand, dest, true
			}
		}
		return "", "", false
	}

	// Sin columna tipo: solo prefijo con letras explícito (p. ej. Ver1356, HU123467).
	for _, cand := range []string{barra, ref} {
		if dest, hit := buscarPrefijo(cand); hit {
			return cand, dest, true
		}
	}
	return "", "", false
}

func mensajeGenericoDescartado(codOrig, genDest string) string {
	if nom, ok := nombresGenericos[genDest]; ok {
		return fmt.Sprintf("No se trae: lo cubre el genérico %s (%s)", nom, genDest)
	}
	return fmt.Sprintf("No se trae: lo cubre el genérico %s", genDest)
}

// mensajeCodigoNuevo dice qué se hizo con un código que no se pudo conservar y, si chocaba, con qué (RF-49).
func mensajeCodigoNuevo(refOrig, refFinal string) string {
	switch {
	case ValidarReferencia(refOrig) == nil:
		return "Ese número ya era de otro producto. Código nuevo: " + refFinal
	case soloDigitos(refOrig) && esGenerico(refOrig):
		return "Chocaba con un genérico. Código nuevo: " + refFinal
	case soloDigitos(refOrig) && esPLU(refOrig):
		return "Chocaba con la balanza. Código nuevo: " + refFinal
	}
	return "Código nuevo: " + refFinal
}

func buscarCategoriaExistente(cats []CategoriaExistente, nombre string) (CategoriaExistente, bool) {
	var primera *CategoriaExistente
	for i := range cats {
		if MismoNombre(cats[i].Nombre, nombre) {
			if MismoNombre(cats[i].Rubro, "Almacén") {
				return cats[i], true
			}
			if primera == nil {
				primera = &cats[i]
			}
		}
	}
	if primera != nil {
		return *primera, true
	}
	return CategoriaExistente{}, false
}

// claveSinReferencia es la clave de importacion_mapeo de una fila de un archivo sin columna de número.
func claveSinReferencia(barra, nombre string) string {
	return "sinref:" + barra + "|" + ClaveNombre(nombre)
}

// PlanificarImportacion aplica de forma pura todas las reglas del importador
// StarPOS en 2 pasadas, sin escribir en la base de datos.
func PlanificarImportacion(archivo ArchivoCSV, opts OpcionesImportacion, estado EstadoCatalogoImportacion, cfg ConfigImportador) (PlanImportacion, error) {
	if err := ValidarConfigImportador(cfg); err != nil {
		return PlanImportacion{}, err
	}
	mapeoAplicado, indices, err := resolverMapeo(archivo.Columnas, opts.Mapeo)
	if err != nil {
		return PlanImportacion{}, err
	}

	sumarIVA := cfg.SumarIVAAlCosto
	if opts.SumarIVAAlCosto != nil {
		sumarIVA = *opts.SumarIVAAlCosto
	}
	incluirInactivos := cfg.IncluirInactivos
	if opts.IncluirInactivos != nil {
		incluirInactivos = *opts.IncluirInactivos
	}
	actualizarExistentes := cfg.ActualizarExistentes
	if opts.ActualizarExistentes != nil {
		actualizarExistentes = *opts.ActualizarExistentes
	}

	prefijosOrdenados := make([]string, 0, len(cfg.Equivalencias.Prefijos))
	for p := range cfg.Equivalencias.Prefijos {
		prefijosOrdenados = append(prefijosOrdenados, p)
	}
	sort.Slice(prefijosOrdenados, func(i, j int) bool {
		if len(prefijosOrdenados[i]) != len(prefijosOrdenados[j]) {
			return len(prefijosOrdenados[i]) > len(prefijosOrdenados[j])
		}
		return prefijosOrdenados[i] < prefijosOrdenados[j]
	})

	prodPorID := make(map[int64]ProductoImportable, len(estado.Productos))
	prodPorRef := make(map[string]ProductoImportable, len(estado.Productos))
	refsUsadas := make(map[string]bool, len(estado.Productos)+len(archivo.Filas))
	for _, p := range estado.Productos {
		prodPorID[p.ID] = p
		if p.Referencia != nil && *p.Referencia != "" {
			prodPorRef[*p.Referencia] = p
			refsUsadas[*p.Referencia] = true
		}
	}

	// Productos cuyo número lo puso el importador: en StarPOS ese número es de otro artículo.
	renumeradoAntes := map[int64]bool{}
	for clave, id := range estado.Mapeos {
		if p, ok := prodPorID[id]; ok && p.Referencia != nil && *p.Referencia != clave {
			renumeradoAntes[id] = true
		}
	}

	prodPorNombre := map[string]ProductoImportable{}
	vistosNombre := map[string]bool{}
	if opts.PorNombre {
		for _, p := range estado.Productos {
			prodPorNombre[ClaveNombre(p.Nombre)] = p
		}
	}

	_, tieneColTipo := indices["tipo"]
	_, tieneColRef := indices["referencia"]

	// Pasada 1: detectar filas mal formadas y reservar referencias válidas del CSV.
	type infoPasada1 struct {
		errorCols   bool
		inactivo    bool
		descGen     bool
		codGenOrig  string
		codGenDest  string
		refOrig     string
		barraOrig   string
		tipoCSV     string
		nombre      string
		precioStr   string
		costoStr    string
		ivaStr      string
		catStr      string
		marcaStr    string
		refEsValida bool
	}
	pasada1 := make([]infoPasada1, len(archivo.Filas))
	// Productos que tienen su propia fila (por número o por importacion_mapeo): otra fila con su código no es ese producto.
	conFilaPropia := map[int64]bool{}
	// Código con el que se llegó a cada producto sin fila propia, y los que tienen más de uno: no se elige ninguna fila.
	codigoDe := map[int64]string{}
	conVariosCodigos := map[int64]bool{}
	numColsEsperadas := len(archivo.Columnas)

	for i, fila := range archivo.Filas {
		var inf infoPasada1
		if len(fila.Campos) != numColsEsperadas {
			inf.errorCols = true
			pasada1[i] = inf
			continue
		}
		inf.refOrig = campoDe(fila, indices, "referencia")
		inf.barraOrig = campoDe(fila, indices, "barra")
		inf.nombre = campoDe(fila, indices, "nombre")
		inf.precioStr = campoDe(fila, indices, "precio")
		inf.costoStr = campoDe(fila, indices, "costo")
		inf.ivaStr = campoDe(fila, indices, "iva")
		inf.catStr = campoDe(fila, indices, "categoria_nombre")
		inf.marcaStr = campoDe(fila, indices, "marca_nombre")
		inf.tipoCSV = campoDe(fila, indices, "tipo")
		activoStr := campoDe(fila, indices, "activo")
		inf.inactivo = strings.EqualFold(activoStr, "N")

		if inf.inactivo && !incluirInactivos {
			pasada1[i] = inf
			continue
		}
		if codGen, genDest, ok := detectarEquivalenciaGenerico(
			inf.refOrig, inf.barraOrig, inf.tipoCSV, tieneColTipo, cfg.Equivalencias, prefijosOrdenados,
		); ok {
			inf.descGen = true
			inf.codGenOrig = codGen
			inf.codGenDest = genDest
			pasada1[i] = inf
			continue
		}

		inf.refEsValida = ValidarReferencia(inf.refOrig) == nil
		if inf.refEsValida {
			refsUsadas[inf.refOrig] = true
		}
		if !inf.inactivo {
			if p, ok := prodPorRef[inf.refOrig]; ok && !renumeradoAntes[p.ID] {
				conFilaPropia[p.ID] = true
			} else if id, ok := estado.Mapeos[inf.refOrig]; ok {
				conFilaPropia[id] = true
			} else if id, ok := estado.Mapeos[claveSinReferencia(inf.barraOrig, inf.nombre)]; ok && !opts.PorNombre && !tieneColRef {
				conFilaPropia[id] = true
			} else if id, ok := estado.Codigos[inf.barraOrig]; ok && !estado.Packs[inf.barraOrig] {
				if otro, visto := codigoDe[id]; visto && otro != inf.barraOrig {
					conVariosCodigos[id] = true
				}
				codigoDe[id] = inf.barraOrig
			}
		}
		pasada1[i] = inf
	}

	// Lista subida: nombres sin código que vienen con más de un precio (no se elige ninguno) y productos cargados sin
	// código de barras, para reconocerlos cuando la lista lo trae.
	precioDistinto := map[string]bool{}
	sinCodigoPorNombre := map[string]ProductoImportable{}
	if opts.PorNombre {
		precios := map[string]dinero.Centavos{}
		for i, inf := range pasada1 {
			omitida := inf.errorCols || inf.descGen || (inf.inactivo && !incluirInactivos)
			if omitida || inf.refOrig != "" || ValidarCodigoBarra(campoDe(archivo.Filas[i], indices, "barra")) == nil {
				continue
			}
			precio, err := dinero.ParsearImporteAR(inf.precioStr)
			nombre, errNombre := ValidarNombre(inf.nombre)
			if err != nil || errNombre != nil {
				continue
			}
			clave := ClaveNombre(nombre)
			if otro, ok := precios[clave]; ok && otro != precio {
				precioDistinto[clave] = true
			}
			precios[clave] = precio
		}
		conCodigo := make(map[int64]bool, len(estado.Codigos))
		for _, id := range estado.Codigos {
			conCodigo[id] = true
		}
		for _, p := range estado.Productos {
			if !conCodigo[p.ID] {
				sinCodigoPorNombre[ClaveNombre(p.Nombre)] = p
			}
		}
	}

	// Pasada 2: planificación definitiva, renumeración y detección de duplicados.
	siguienteRef := cfg.ReferenciaInicial
	asignarNuevaRef := func() string {
		for {
			cand := strconv.FormatInt(siguienteRef, 10)
			siguienteRef++
			if !refsUsadas[cand] && ValidarReferencia(cand) == nil {
				refsUsadas[cand] = true
				return cand
			}
		}
	}

	vistosRefOrig := make(map[string]bool, len(archivo.Filas))
	vistosRefOrigInactivo := make(map[string]bool)
	vistosBarraValida := make(map[string]bool, len(archivo.Filas))

	var catsACrear []string
	catsACrearVistas := make(map[string]bool)

	tot := TotalesImportacion{
		CategoriasACrear:  []string{},
		CategoriasCreadas: []string{},
	}
	detalle := make([]DetalleFilaImportacion, 0, len(archivo.Filas))
	var altas []AltaImportacion
	var actualizaciones []ActualizacionImportacion

	for i, fila := range archivo.Filas {
		inf := pasada1[i]
		tot.Leidos++

		if inf.errorCols {
			tot.Errores++
			detalle = append(detalle, DetalleFilaImportacion{
				Fila:      fila.Numero,
				Resultado: ResultadoError,
				Mensaje:   fmt.Sprintf("Error fila %d: se esperaban %d columnas y vinieron %d.", fila.Numero, numColsEsperadas, len(fila.Campos)),
			})
			continue
		}

		if inf.inactivo && !incluirInactivos {
			tot.Descartados++
			tot.InactivosOmitidos++
			detalle = append(detalle, DetalleFilaImportacion{
				Fila:               fila.Numero,
				Resultado:          ResultadoDescartado,
				ReferenciaOriginal: inf.refOrig,
				BarraOriginal:      inf.barraOrig,
				Nombre:             inf.nombre,
				TipoCSV:            inf.tipoCSV,
				Categoria:          inf.catStr,
				Marca:              inf.marcaStr,
				Mensaje:            "Omitido: artículo inactivo en StarPOS",
			})
			continue
		}

		if inf.descGen {
			tot.Descartados++
			tot.DescartadosGenericos++
			detalle = append(detalle, DetalleFilaImportacion{
				Fila:               fila.Numero,
				Resultado:          ResultadoDescartado,
				ReferenciaOriginal: inf.refOrig,
				BarraOriginal:      inf.barraOrig,
				Nombre:             inf.nombre,
				TipoCSV:            inf.tipoCSV,
				Categoria:          inf.catStr,
				Marca:              inf.marcaStr,
				Mensaje:            mensajeGenericoDescartado(inf.codGenOrig, inf.codGenDest),
			})
			continue
		}

		var advMsgs []string
		avisoTipo := ""
		tipoUpper := strings.ToUpper(inf.tipoCSV)
		switch tipoUpper {
		case "", "NORMAL":
		case "PRECIO-LIBRE", "PRECIO_LIBRE":
			avisoTipo = "En StarPOS pedía el precio al vender: acá queda con precio fijo"
		case "BALANZA-PRECIO", "BALANZA_PRECIO":
			avisoTipo = "En StarPOS salía de la balanza: acá queda con precio fijo"
		default:
			tot.Errores++
			detalle = append(detalle, DetalleFilaImportacion{
				Fila:               fila.Numero,
				Resultado:          ResultadoError,
				ReferenciaOriginal: inf.refOrig,
				BarraOriginal:      inf.barraOrig,
				Nombre:             inf.nombre,
				TipoCSV:            inf.tipoCSV,
				Categoria:          inf.catStr,
				Marca:              inf.marcaStr,
				Mensaje:            fmt.Sprintf("Error fila %d: tipo de producto desconocido (%q)", fila.Numero, inf.tipoCSV),
			})
			continue
		}

		nombreVal, err := ValidarNombre(inf.nombre)
		if err != nil {
			tot.Errores++
			detalle = append(detalle, DetalleFilaImportacion{
				Fila:               fila.Numero,
				Resultado:          ResultadoError,
				ReferenciaOriginal: inf.refOrig,
				BarraOriginal:      inf.barraOrig,
				Nombre:             inf.nombre,
				TipoCSV:            inf.tipoCSV,
				Categoria:          inf.catStr,
				Marca:              inf.marcaStr,
				Mensaje:            fmt.Sprintf("Error fila %d: %s", fila.Numero, err.(*Error).Mensaje),
			})
			continue
		}

		var marcaPtr *string
		marcaVal := ""
		if inf.marcaStr != "" {
			if utf8.RuneCountInString(inf.marcaStr) > MaxMarca {
				tot.Errores++
				detalle = append(detalle, DetalleFilaImportacion{
					Fila:               fila.Numero,
					Resultado:          ResultadoError,
					ReferenciaOriginal: inf.refOrig,
					BarraOriginal:      inf.barraOrig,
					Nombre:             nombreVal,
					TipoCSV:            inf.tipoCSV,
					Categoria:          inf.catStr,
					Marca:              inf.marcaStr,
					Mensaje:            fmt.Sprintf("Error fila %d: la marca es muy larga (hasta 60 letras).", fila.Numero),
				})
				continue
			}
			m := inf.marcaStr
			marcaPtr = &m
			marcaVal = m
		}

		precioTexto, costoTexto := inf.precioStr, inf.costoStr
		if opts.PorNombre {
			precioTexto, costoTexto = importeLista(precioTexto), importeLista(costoTexto)
		}
		precioNeg := strings.HasPrefix(inf.precioStr, "-")
		precioCentavos, err := dinero.ParsearCentavos(precioTexto)
		if err != nil || precioNeg || precioCentavos < 0 || precioCentavos > dinero.MaxImporteCentavos {
			tot.Errores++
			msg := fmt.Sprintf("Error fila %d: precio inválido (%q)", fila.Numero, inf.precioStr)
			if err == nil && (precioNeg || precioCentavos < 0) {
				msg = fmt.Sprintf("Error fila %d: el precio no puede ser negativo", fila.Numero)
			} else if err == nil && precioCentavos > dinero.MaxImporteCentavos {
				msg = fmt.Sprintf("Error fila %d: el precio supera el máximo ($100.000.000)", fila.Numero)
			}
			detalle = append(detalle, DetalleFilaImportacion{
				Fila:               fila.Numero,
				Resultado:          ResultadoError,
				ReferenciaOriginal: inf.refOrig,
				BarraOriginal:      inf.barraOrig,
				Nombre:             nombreVal,
				TipoCSV:            inf.tipoCSV,
				Categoria:          inf.catStr,
				Marca:              marcaVal,
				Mensaje:            msg,
			})
			continue
		}

		var costoCentavos dinero.Centavos
		tieneCosto := inf.costoStr != ""
		if tieneCosto {
			costoNeg := strings.HasPrefix(inf.costoStr, "-")
			if sumarIVA {
				costoCentavos, err = dinero.ParsearCostoConIVA(costoTexto, inf.ivaStr)
			} else {
				costoCentavos, err = dinero.ParsearCentavos(costoTexto)
			}
			if err != nil || costoNeg || costoCentavos < 0 || costoCentavos > dinero.MaxImporteCentavos {
				tot.Errores++
				msg := fmt.Sprintf("Error fila %d: costo inválido (%q)", fila.Numero, inf.costoStr)
				if (err == nil && (costoNeg || costoCentavos < 0)) || err == dinero.ErrImporteNegativo {
					msg = fmt.Sprintf("Error fila %d: el costo no puede ser negativo", fila.Numero)
				} else if err == nil && costoCentavos > dinero.MaxImporteCentavos {
					msg = fmt.Sprintf("Error fila %d: el costo supera el máximo ($100.000.000)", fila.Numero)
				}
				detalle = append(detalle, DetalleFilaImportacion{
					Fila:               fila.Numero,
					Resultado:          ResultadoError,
					ReferenciaOriginal: inf.refOrig,
					BarraOriginal:      inf.barraOrig,
					Nombre:             nombreVal,
					TipoCSV:            inf.tipoCSV,
					Categoria:          inf.catStr,
					Marca:              marcaVal,
					PrecioCentavos:     precioCentavos,
					Mensaje:            msg,
				})
				continue
			}
		}

		catNombre := inf.catStr
		if catNombre == "" {
			catNombre = "General"
		}
		catValidada, err := ValidarNombre(catNombre)
		if err != nil {
			tot.Errores++
			detalle = append(detalle, DetalleFilaImportacion{
				Fila:               fila.Numero,
				Resultado:          ResultadoError,
				ReferenciaOriginal: inf.refOrig,
				BarraOriginal:      inf.barraOrig,
				Nombre:             nombreVal,
				TipoCSV:            inf.tipoCSV,
				Categoria:          catNombre,
				Marca:              marcaVal,
				PrecioCentavos:     precioCentavos,
				CostoCentavos:      costoCentavos,
				Mensaje:            fmt.Sprintf("Error fila %d: categoría inválida (%s)", fila.Numero, err.(*Error).Mensaje),
			})
			continue
		}
		var catID int64
		catFinal := catValidada
		if catEx, ok := buscarCategoriaExistente(estado.Categorias, catValidada); ok {
			catID = catEx.ID
			catFinal = catEx.Nombre
		}

		// Validar código de barras.
		var barraFinalPtr *string
		barraFinal := ""
		if inf.barraOrig != "" {
			if ValidarCodigoBarra(inf.barraOrig) == nil {
				if !inf.inactivo {
					b := inf.barraOrig
					barraFinalPtr = &b
					barraFinal = b
				}
			} else {
				advMsgs = append(advMsgs, fmt.Sprintf("Código de barras %q descartado por formato o rango reservado", inf.barraOrig))
			}
		}

		// Duplicado intra-CSV por referencia o por código de barras válido.
		refVistos := vistosRefOrig
		if inf.inactivo {
			refVistos = vistosRefOrigInactivo
		}
		if inf.refOrig != "" && refVistos[inf.refOrig] {
			tot.Duplicados++
			detalle = append(detalle, DetalleFilaImportacion{
				Fila:               fila.Numero,
				Resultado:          ResultadoDuplicado,
				ReferenciaOriginal: inf.refOrig,
				BarraOriginal:      inf.barraOrig,
				Nombre:             nombreVal,
				TipoCSV:            inf.tipoCSV,
				Categoria:          catFinal,
				Marca:              marcaVal,
				PrecioCentavos:     precioCentavos,
				CostoCentavos:      costoCentavos,
				Mensaje:            fmt.Sprintf("Duplicado: la referencia %q aparece repetida en el archivo", inf.refOrig),
			})
			continue
		}
		if barraFinal != "" && vistosBarraValida[barraFinal] {
			tot.Duplicados++
			detalle = append(detalle, DetalleFilaImportacion{
				Fila:               fila.Numero,
				Resultado:          ResultadoDuplicado,
				ReferenciaOriginal: inf.refOrig,
				BarraOriginal:      inf.barraOrig,
				Nombre:             nombreVal,
				TipoCSV:            inf.tipoCSV,
				Categoria:          catFinal,
				Marca:              marcaVal,
				PrecioCentavos:     precioCentavos,
				CostoCentavos:      costoCentavos,
				Mensaje:            fmt.Sprintf("Duplicado: el código de barras %q aparece repetido en el archivo", barraFinal),
			})
			continue
		}

		sinClave := opts.PorNombre && inf.refOrig == "" && barraFinal == ""
		if sinClave && precioDistinto[ClaveNombre(nombreVal)] {
			tot.Errores++
			detalle = append(detalle, DetalleFilaImportacion{
				Fila:           fila.Numero,
				Resultado:      ResultadoError,
				Nombre:         nombreVal,
				Categoria:      catFinal,
				Marca:          marcaVal,
				PrecioCentavos: precioCentavos,
				CostoCentavos:  costoCentavos,
				Mensaje:        fmt.Sprintf("Error fila %d: %q está repetido con precios distintos. Dejá una sola fila.", fila.Numero, nombreVal),
			})
			continue
		}
		if sinClave && vistosNombre[ClaveNombre(nombreVal)] {
			tot.Duplicados++
			detalle = append(detalle, DetalleFilaImportacion{
				Fila:           fila.Numero,
				Resultado:      ResultadoDuplicado,
				Nombre:         nombreVal,
				Categoria:      catFinal,
				Marca:          marcaVal,
				PrecioCentavos: precioCentavos,
				CostoCentavos:  costoCentavos,
				Mensaje:        fmt.Sprintf("Duplicado: %q aparece repetido en el archivo", nombreVal),
			})
			continue
		}

		// Búsqueda de producto existente en la base (idempotencia).
		var existente *ProductoImportable
		numeroAjeno := false
		variosCodigos := false
		if inf.refEsValida {
			if p, ok := prodPorRef[inf.refOrig]; ok {
				// Una planilla propia sí puede traer el número que puso el POS: ahí decide el nombre.
				mismo := opts.PorNombre && ClaveNombre(p.Nombre) == ClaveNombre(nombreVal)
				if renumeradoAntes[p.ID] && !mismo {
					numeroAjeno = true
				} else {
					existente = &p
				}
			}
		}
		if existente == nil {
			if inf.refOrig != "" {
				if pid, ok := estado.Mapeos[inf.refOrig]; ok {
					if p, ok := prodPorID[pid]; ok {
						existente = &p
					}
				}
			}
			if existente == nil && barraFinal != "" {
				if pid, ok := estado.Codigos[barraFinal]; ok && !conFilaPropia[pid] && !estado.Packs[barraFinal] {
					if conVariosCodigos[pid] {
						variosCodigos = true
					} else if p, ok := prodPorID[pid]; ok {
						existente = &p
					}
				}
			}
		}

		// Sin columna de referencia, lo que se renumera se reconoce al reimportar por su código y su nombre.
		claveSinRef := ""
		if !opts.PorNombre && !tieneColRef {
			claveSinRef = claveSinReferencia(inf.barraOrig, nombreVal)
			if existente == nil {
				if pid, ok := estado.Mapeos[claveSinRef]; ok {
					if p, ok := prodPorID[pid]; ok {
						existente = &p
					}
				}
			}
		}

		if sinClave {
			vistosNombre[ClaveNombre(nombreVal)] = true
			if p, ok := prodPorNombre[ClaveNombre(nombreVal)]; ok {
				existente = &p
			}
		}

		if opts.PorNombre && existente == nil && barraFinal != "" {
			if _, usado := estado.Codigos[barraFinal]; !usado {
				clave := ClaveNombre(nombreVal)
				if p, ok := sinCodigoPorNombre[clave]; ok {
					existente = &p
					delete(sinCodigoPorNombre, clave) // otra fila con el mismo nombre y otro código es otro producto
				}
			}
		}

		// Conflicto de código de barras perteneciente a otro producto (activo o de baja).
		if barraFinal != "" {
			if pidCod, ok := estado.Codigos[barraFinal]; ok {
				if existente == nil || pidCod != existente.ID {
					msg := fmt.Sprintf("Duplicado: el código de barras %q ya pertenece a otro producto", barraFinal)
					if variosCodigos {
						msg = "Duplicado: en el POS, este código de barras y el de otra fila son del mismo producto"
					}
					tot.Duplicados++
					detalle = append(detalle, DetalleFilaImportacion{
						Fila:               fila.Numero,
						Resultado:          ResultadoDuplicado,
						ReferenciaOriginal: inf.refOrig,
						BarraOriginal:      inf.barraOrig,
						Nombre:             nombreVal,
						TipoCSV:            inf.tipoCSV,
						Categoria:          catFinal,
						Marca:              marcaVal,
						PrecioCentavos:     precioCentavos,
						CostoCentavos:      costoCentavos,
						Mensaje:            msg,
					})
					continue
				}
			}
		}

		// Un producto que en el POS ya no es común ya se revisó: no se avisa otra vez.
		if avisoTipo != "" && (existente == nil || existente.Tipo == TipoNormal) {
			advMsgs = append([]string{avisoTipo}, advMsgs...)
		}
		quedaEnCero := precioCentavos == 0
		if existente != nil && !actualizarExistentes { // se saltea: queda el precio del POS
			quedaEnCero = existente.PrecioVentaCentavos != nil && *existente.PrecioVentaCentavos == 0 ||
				existente.PrecioKgCentavos != nil && *existente.PrecioKgCentavos == 0
		}
		if quedaEnCero && !inf.inactivo && (existente == nil || existente.Tipo != TipoPrecioLibre) {
			advMsgs = append(advMsgs, "Está en $0: cargale el precio")
		}

		if inf.refOrig != "" {
			refVistos[inf.refOrig] = true
		}
		if barraFinal != "" {
			vistosBarraValida[barraFinal] = true
		}

		// Producto existente en la base.
		if existente != nil {
			// StarPOS exporta «0.0» cuando no tiene el costo: un 0 es «no informado»
			// y no pisa el costo cargado, como en las compras (ADR 0022).
			tieneCosto = tieneCosto && costoCentavos > 0
			refFinal := ""
			if existente.Referencia != nil {
				refFinal = *existente.Referencia
			}
			if inf.inactivo {
				tot.SinCambios++
				if len(advMsgs) > 0 {
					tot.Advertencias++
				}
				msg := "Producto inactivo en CSV: se conserva el activo existente sin cambios."
				if len(advMsgs) > 0 {
					msg += " (" + strings.Join(advMsgs, "; ") + ")"
				}
				costoDet := costoCentavos
				if !tieneCosto {
					costoDet = existente.CostoCentavos
				}
				detalle = append(detalle, DetalleFilaImportacion{
					Fila:               fila.Numero,
					Resultado:          ResultadoOmitido,
					Advertencia:        len(advMsgs) > 0,
					ReferenciaOriginal: inf.refOrig,
					ProductoID:         existente.ID,
					ReferenciaFinal:    refFinal,
					BarraOriginal:      inf.barraOrig,
					BarraFinal:         barraFinal,
					Nombre:             nombreVal,
					TipoCSV:            inf.tipoCSV,
					TipoFinal:          string(existente.Tipo),
					Categoria:          catFinal,
					Marca:              marcaVal,
					PrecioCentavos:     precioCentavos,
					CostoCentavos:      costoDet,
					Mensaje:            msg,
				})
				continue
			}
			// Código de barras nuevo (los de otro producto ya se descartaron arriba); solo los normales lo llevan.
			var barraNueva *string
			if _, cargado := estado.Codigos[barraFinal]; barraFinal != "" && !cargado && existente.Tipo == TipoNormal {
				barraNueva = barraFinalPtr
			}
			if !actualizarExistentes {
				if barraNueva != nil {
					advMsgs = append(advMsgs, "Trae un código de barras nuevo que no se agregó: "+barraFinal)
				}
				tot.SinCambios++
				if len(advMsgs) > 0 {
					tot.Advertencias++
				}
				msg := "Sin cambios: el producto ya existe"
				if len(advMsgs) > 0 {
					msg += " (" + strings.Join(advMsgs, "; ") + ")"
				}
				detalle = append(detalle, DetalleFilaImportacion{
					Fila:               fila.Numero,
					Resultado:          ResultadoOmitido,
					Advertencia:        len(advMsgs) > 0,
					ReferenciaOriginal: inf.refOrig,
					ProductoID:         existente.ID,
					ReferenciaFinal:    refFinal,
					BarraOriginal:      inf.barraOrig,
					BarraFinal:         barraFinal,
					Nombre:             nombreVal,
					TipoCSV:            inf.tipoCSV,
					TipoFinal:          string(existente.Tipo),
					Categoria:          catFinal,
					Marca:              marcaVal,
					PrecioCentavos:     precioCentavos,
					CostoCentavos:      costoCentavos,
					Mensaje:            msg,
				})
				continue
			}

			var cambio PreciosACambiar
			precioDet := precioCentavos
			costoDet := costoCentavos
			if !tieneCosto {
				costoDet = existente.CostoCentavos
			}
			switch existente.Tipo {
			case TipoNormal:
				if existente.PrecioVentaCentavos == nil || *existente.PrecioVentaCentavos != precioCentavos {
					pv := precioCentavos
					cambio.PrecioVentaCentavos = &pv
				}
				if tieneCosto && existente.CostoCentavos != costoCentavos {
					cc := costoCentavos
					cambio.CostoCentavos = &cc
				}
			case TipoPesable:
				if existente.PrecioKgCentavos == nil || *existente.PrecioKgCentavos != precioCentavos {
					pk := precioCentavos
					cambio.PrecioKgCentavos = &pk
				}
				if tieneCosto && existente.CostoCentavos != costoCentavos {
					cc := costoCentavos
					cambio.CostoCentavos = &cc
				}
			case TipoPrecioLibre:
				if tieneCosto && existente.CostoCentavos != costoCentavos {
					cc := costoCentavos
					cambio.CostoCentavos = &cc
				}
				precioDet = 0
				if cambio.CostoCentavos != nil {
					advMsgs = append(advMsgs, "Producto de precio libre: se actualizó solo el costo")
				}
			}

			if cambio.CostoCentavos == nil && cambio.PrecioVentaCentavos == nil && cambio.PrecioKgCentavos == nil && barraNueva == nil {
				tot.SinCambios++
				if len(advMsgs) > 0 {
					tot.Advertencias++
				}
				msg := "Sin cambios: los importes coinciden"
				if len(advMsgs) > 0 {
					msg += " (" + strings.Join(advMsgs, "; ") + ")"
				}
				detalle = append(detalle, DetalleFilaImportacion{
					Fila:               fila.Numero,
					Resultado:          ResultadoOmitido,
					Advertencia:        len(advMsgs) > 0,
					ReferenciaOriginal: inf.refOrig,
					ProductoID:         existente.ID,
					ReferenciaFinal:    refFinal,
					BarraOriginal:      inf.barraOrig,
					BarraFinal:         barraFinal,
					Nombre:             nombreVal,
					TipoCSV:            inf.tipoCSV,
					TipoFinal:          string(existente.Tipo),
					Categoria:          catFinal,
					Marca:              marcaVal,
					PrecioCentavos:     precioDet,
					CostoCentavos:      costoDet,
					Mensaje:            msg,
				})
				continue
			}

			tot.Actualizados++
			if len(advMsgs) > 0 {
				tot.Advertencias++
			}
			actualizaciones = append(actualizaciones, ActualizacionImportacion{
				Fila:       fila.Numero,
				ProductoID: existente.ID,
				Precios:    cambio,
				Barra:      barraNueva,
			})
			partesMsg := advMsgs
			if barraNueva != nil {
				partesMsg = append([]string{"se agregó el código de barras " + barraFinal}, advMsgs...)
			}
			msg := "Actualizado"
			if len(partesMsg) > 0 {
				msg += ": " + strings.Join(partesMsg, "; ")
			}
			detalle = append(detalle, DetalleFilaImportacion{
				Fila:               fila.Numero,
				Resultado:          ResultadoActualizado,
				Advertencia:        len(advMsgs) > 0,
				ReferenciaOriginal: inf.refOrig,
				ProductoID:         existente.ID,
				ReferenciaFinal:    refFinal,
				BarraOriginal:      inf.barraOrig,
				BarraFinal:         barraFinal,
				Nombre:             nombreVal,
				TipoCSV:            inf.tipoCSV,
				TipoFinal:          string(existente.Tipo),
				Categoria:          catFinal,
				Marca:              marcaVal,
				PrecioCentavos:     precioDet,
				CostoCentavos:      costoDet,
				Mensaje:            msg,
			})
			continue
		}

		// Alta nueva.
		var refFinal string
		var renumerado bool
		if inf.refEsValida && !numeroAjeno {
			refFinal = inf.refOrig
		} else {
			refFinal = asignarNuevaRef()
			renumerado = true
		}
		// Se informa «renumerado» solo si el archivo traía un código y cambió: el que venía sin código interno recibe
		// uno, pero ningún código suyo cambió (RF-49).
		cambioCodigo := renumerado && inf.refOrig != ""
		if cambioCodigo {
			tot.Renumerados++
		}

		if catID == 0 {
			claveCat := ClaveNombre(catFinal)
			if !catsACrearVistas[claveCat] {
				catsACrearVistas[claveCat] = true
				catsACrear = append(catsACrear, catFinal)
			}
		}

		refPtr := refFinal
		pv := precioCentavos
		datos := DatosProducto{
			Referencia:          &refPtr,
			Nombre:              nombreVal,
			Marca:               marcaPtr,
			CategoriaID:         catID,
			Tipo:                TipoNormal,
			CostoCentavos:       costoCentavos,
			PrecioVentaCentavos: &pv,
		}
		// Validar las reglas del producto (usando CategoriaID temporal si falta crearla).
		datosCheck := datos
		if datosCheck.CategoriaID == 0 {
			datosCheck.CategoriaID = 1
		}
		datosCheck, err = ValidarProducto(datosCheck)
		if err != nil {
			tot.Errores++
			detalle = append(detalle, DetalleFilaImportacion{
				Fila:               fila.Numero,
				Resultado:          ResultadoError,
				ReferenciaOriginal: inf.refOrig,
				BarraOriginal:      inf.barraOrig,
				Nombre:             nombreVal,
				TipoCSV:            inf.tipoCSV,
				Categoria:          catFinal,
				Marca:              marcaVal,
				PrecioCentavos:     precioCentavos,
				CostoCentavos:      costoCentavos,
				Mensaje:            fmt.Sprintf("Error fila %d: %s", fila.Numero, err.(*Error).Mensaje),
			})
			continue
		}
		datos = datosCheck
		datos.CategoriaID = catID

		var claveOrigen *string
		if renumerado && inf.refOrig != "" && !inf.inactivo {
			co := inf.refOrig
			claveOrigen = &co
		}
		if renumerado && claveSinRef != "" && barraFinal == "" && !inf.inactivo {
			claveOrigen = &claveSinRef
		}

		altas = append(altas, AltaImportacion{
			Fila:            fila.Numero,
			Datos:           datos,
			CategoriaNombre: catFinal,
			Activo:          !inf.inactivo,
			Barra:           barraFinalPtr,
			ClaveOrigen:     claveOrigen,
		})

		tot.Importados++
		if len(advMsgs) > 0 {
			tot.Advertencias++
		}
		var partesMsg []string
		if cambioCodigo {
			partesMsg = append(partesMsg, mensajeCodigoNuevo(inf.refOrig, refFinal))
		}
		partesMsg = append(partesMsg, advMsgs...)
		msg := "Importado"
		if len(partesMsg) > 0 {
			msg = strings.Join(partesMsg, "; ")
		}

		detalle = append(detalle, DetalleFilaImportacion{
			Fila:               fila.Numero,
			Resultado:          ResultadoImportado,
			Renumerado:         cambioCodigo,
			Advertencia:        len(advMsgs) > 0,
			ReferenciaOriginal: inf.refOrig,
			ReferenciaFinal:    refFinal,
			BarraOriginal:      inf.barraOrig,
			BarraFinal:         barraFinal,
			Nombre:             nombreVal,
			TipoCSV:            inf.tipoCSV,
			TipoFinal:          string(TipoNormal),
			Categoria:          catFinal,
			Marca:              marcaVal,
			PrecioCentavos:     precioCentavos,
			CostoCentavos:      costoCentavos,
			Mensaje:            msg,
		})
	}

	if catsACrear != nil {
		tot.CategoriasACrear = slices.Clone(catsACrear)
	}

	return PlanImportacion{
		Resumen: ResumenImportacion{
			Formato: FormatoImportacion{
				Codificacion:       archivo.Codificacion,
				Separador:          archivo.Separador,
				ColumnasDetectadas: slices.Clone(archivo.Columnas),
				MapeoAplicado:      mapeoAplicado,
			},
			Totales: tot,
			Detalle: detalle,
		},
		CategoriasACrear: catsACrear,
		Altas:            altas,
		Actualizaciones:  actualizaciones,
	}, nil
}

// ParsearCSVStarPOSCon es ParsearCSVStarPOS con la codificación y el separador que eligió el Dueño (vacíos = detectar).
func ParsearCSVStarPOSCon(contenido []byte, opts OpcionesImportacion) (ArchivoCSV, error) {
	return parsearCSV(contenido, 0, opts.Codificacion, opts.Separador)
}

// nombresDeColumna son los encabezados que se reconocen para cada dato, del preferido al último.
var nombresDeColumna = []struct {
	campo   string
	nombres []string
}{
	{"referencia", []string{"referencia", "ref", "codigo_interno"}},
	{"barra", []string{"barra", "codigo_de_barras", "codigo_barra", "codigo_barras", "codigobarras", "cod_barra", "ean", "codigo"}},
	{"nombre", []string{"nombre", "descripcion", "producto", "articulo", "detalle"}},
	{"precio", []string{"precio", "precio_venta", "precio_de_venta", "pvp"}},
	{"costo", []string{"costo", "precio_costo", "precio_de_costo"}},
	{"iva", []string{"iva"}},
	{"categoria_nombre", []string{"categoria_nombre", "categoria", "rubro"}},
	{"marca_nombre", []string{"marca_nombre", "marca"}},
	{"tipo", []string{"tipo"}},
	{"activo", []string{"activo"}},
}

var sinAcentos = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", " ", "_")

// SugerirMapeo propone qué columna del archivo es cada dato (RF-49). El Dueño lo confirma: la importación nunca
// lo usa sola.
func SugerirMapeo(columnas []string) map[string]string {
	porNombre := make(map[string]string, len(columnas))
	for _, c := range columnas {
		clave := sinAcentos.Replace(strings.ToLower(strings.TrimSpace(c)))
		if _, ya := porNombre[clave]; !ya {
			porNombre[clave] = c
		}
	}
	mapeo := map[string]string{}
	for _, d := range nombresDeColumna {
		for _, n := range d.nombres {
			if c, ok := porNombre[n]; ok {
				mapeo[d.campo] = c
				break
			}
		}
	}
	return mapeo
}
