package dominio

import (
	"bytes"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"pos/backend/internal/shared/dinero"
)

// RF-03, 10.4: exportación de PLU a la balanza. Dominio puro, todo en enteros.

// CodigoExportacionPLUFallida es el código de API cuando no se pudo escribir el archivo.
const CodigoExportacionPLUFallida = "exportacion_plu_fallida"

// ErrExportacionPLUFallida: el destino (carpeta, disco) no dejó escribir.
var ErrExportacionPLUFallida = &Error{CodigoExportacionPLUFallida, "No se pudo escribir el archivo de la balanza. Revisá la carpeta en Configuración."}

// ErrLecturaPLUFallida: el archivo está pero no se puede leer.
var ErrLecturaPLUFallida = &Error{CodigoExportacionPLUFallida, "No se pudo leer el archivo de la balanza. Revisá la carpeta en Configuración."}

// FormatoPLU es el formato del archivo de PLU.
type FormatoPLU string

// FormatoPLUGenerico1 es el CSV genérico: encabezado, `;`, CRLF, UTF-8 sin BOM.
const FormatoPLUGenerico1 FormatoPLU = "generico-1"

// FilaPLU es un producto tal como lo ve la exportación.
type FilaPLU struct {
	PLU              *int64
	Nombre           string
	Tipo             Tipo
	PrecioKgCentavos dinero.Centavos
	Activo           bool
}

// Exportable dice si la fila sale en el archivo: pesable activo con PLU y precio por kilo.
func (f FilaPLU) Exportable() bool {
	return f.Activo && f.Tipo == TipoPesable && f.PLU != nil && f.PrecioKgCentavos > 0
}

// SinPrecio dice si es un pesable activo con PLU al que le falta el precio por kilo.
func (f FilaPLU) SinPrecio() bool {
	return f.Activo && f.Tipo == TipoPesable && f.PLU != nil && f.PrecioKgCentavos <= 0
}

var saneadorNombrePLU = strings.NewReplacer(";", " ", "\"", " ", "\t", " ", "\r", " ", "\n", " ")

// ArchivoPLU arma los bytes del archivo: solo las filas exportables, ordenadas
// por PLU. Determinista: mismas filas, mismos bytes.
func ArchivoPLU(filas []FilaPLU, f FormatoPLU) []byte {
	_ = f // único formato por ahora (generico-1)
	var out []FilaPLU
	for _, fila := range filas {
		if fila.Exportable() {
			out = append(out, fila)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return *out[i].PLU < *out[j].PLU })
	var b bytes.Buffer
	b.WriteString(encabezadoPLU)
	for _, fila := range out {
		b.WriteString(strconv.FormatInt(*fila.PLU, 10))
		b.WriteByte(';')
		b.WriteString(strings.TrimSpace(saneadorNombrePLU.Replace(fila.Nombre)))
		b.WriteByte(';')
		b.WriteString(dinero.FormatearCSV(fila.PrecioKgCentavos))
		b.WriteString(";PESABLE\r\n")
	}
	return b.Bytes()
}

const encabezadoPLU = "PLU;NOMBRE;PRECIO_KG;TIPO\r\n"

// ProductosEnArchivoPLU cuenta los productos de un archivo ya exportado; ok = false si no es una lista de PLU.
func ProductosEnArchivoPLU(contenido []byte) (n int, ok bool) {
	filas, ok := bytes.CutPrefix(contenido, []byte(encabezadoPLU))
	if !ok {
		return 0, false
	}
	return bytes.Count(filas, []byte("\r\n")), true
}

// ConfigBalanza es la configuración de la exportación (config/balanza.json).
type ConfigBalanza struct {
	ArchivoPLU string // ruta absoluta; vacía = la que decida el arranque
	FormatoPLU FormatoPLU
}

// Validar exige ruta absoluta y limpia (sin "..", ".", barras dobles ni
// barra final) con extensión .csv o .txt (o vacía) y un formato conocido.
func (c ConfigBalanza) Validar() error {
	if c.ArchivoPLU != "" {
		if !filepath.IsAbs(c.ArchivoPLU) {
			return DatosInvalidos("La ruta del archivo de la balanza tiene que ser absoluta.")
		}
		if filepath.Clean(c.ArchivoPLU) != c.ArchivoPLU {
			return DatosInvalidos("La ruta del archivo de la balanza no puede tener «..», «.» ni barras repetidas.")
		}
		switch strings.ToLower(filepath.Ext(c.ArchivoPLU)) {
		case ".csv", ".txt":
		default:
			return DatosInvalidos("El archivo de la balanza tiene que terminar en .csv o .txt.")
		}
	}
	if c.FormatoPLU != FormatoPLUGenerico1 {
		return DatosInvalidos("Ese formato de archivo de la balanza no existe.")
	}
	return nil
}
