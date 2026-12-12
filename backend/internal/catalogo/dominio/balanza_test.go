// RF-03 10.4 "Exportación de PLU a la balanza" (T-PC4-01, Tanda 2, 02-plan.md).
// Dominio puro: sin E/S salvo leer los golden de testdata/plu/.
//
// Contrato que asumen estas pruebas (backend/internal/catalogo/dominio):
//
//	type FormatoPLU string
//	const FormatoPLUGenerico1 FormatoPLU = "generico-1"
//	type FilaPLU struct {
//		PLU              *int64
//		Nombre           string
//		Tipo             Tipo
//		PrecioKgCentavos dinero.Centavos
//		Activo           bool
//	}
//	func ArchivoPLU(filas []FilaPLU, f FormatoPLU) []byte
//	type ConfigBalanza struct { ArchivoPLU string; FormatoPLU FormatoPLU }
//	func (c ConfigBalanza) Validar() error // *Error datos_invalidos
//
// Regenerar un golden exige -actualizar (no se reescribe solo).
package dominio_test

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

var actualizarPLU = flag.Bool("actualizar", false, "regenera testdata/plu/*.csv (revisar antes de commitear)")

func fila(plu int64, nombre string, precio int64) dominio.FilaPLU {
	return dominio.FilaPLU{PLU: &plu, Nombre: nombre, Tipo: dominio.TipoPesable, PrecioKgCentavos: dinero.Centavos(precio), Activo: true}
}

func quiereGolden(t *testing.T, nombre string, got []byte) {
	t.Helper()
	ruta := filepath.Join("testdata", "plu", nombre)
	if *actualizarPLU {
		if err := os.WriteFile(ruta, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s distinto del golden.\n got: %q\nwant: %q", nombre, got, want)
	}
}

// 10.4 RF-03: cuatro pesables desordenados → bytes iguales al golden
// (encabezado, CRLF, UTF-8 sin BOM, coma decimal, PESABLE, orden por PLU).
func TestArchivoPLU_Golden_Generico1(t *testing.T) {
	filas := []dominio.FilaPLU{
		fila(301, "Tomate", 249_000),
		fila(101, "Jamón Cocido", 1_200_000),
		fila(201, "Pan Francés", 320_000),
		fila(102, "Queso Cremoso", 985_050),
	}
	got := dominio.ArchivoPLU(filas, dominio.FormatoPLUGenerico1)
	quiereGolden(t, "generico-1.csv", got)
	if bytes.HasPrefix(got, []byte{0xEF, 0xBB, 0xBF}) {
		t.Error("el archivo lleva BOM")
	}
}

// 10.4: excluye inactivos, sin PLU, precio/kg 0, NORMAL y GENERICO; vacío = solo encabezado.
func TestArchivoPLU_Filtros(t *testing.T) {
	inactivo := fila(110, "De baja", 100_000)
	inactivo.Activo = false
	sinPLU := fila(111, "Sin PLU", 100_000)
	sinPLU.PLU = nil
	sinPrecio := fila(112, "Sin precio", 0)
	normal := fila(113, "Normal", 100_000)
	normal.Tipo = dominio.TipoNormal
	generico := fila(114, "Genérico", 100_000)
	generico.Tipo = dominio.TipoPrecioLibre
	filas := []dominio.FilaPLU{inactivo, sinPLU, sinPrecio, normal, generico}

	quiereGolden(t, "generico-1-vacio.csv", dominio.ArchivoPLU(filas, dominio.FormatoPLUGenerico1))
	quiereGolden(t, "generico-1-vacio.csv", dominio.ArchivoPLU(nil, dominio.FormatoPLUGenerico1))

	con := append(filas, fila(120, "Sí entra", 100_000))
	if got := string(dominio.ArchivoPLU(con, dominio.FormatoPLUGenerico1)); got != "PLU;NOMBRE;PRECIO_KG;TIPO\r\n120;Sí entra;1000,00;PESABLE\r\n" {
		t.Errorf("con un pesable válido = %q", got)
	}
}

// 10.4: `;`, `"`, tab y salto se vuelven un espacio cada uno; sin comillas.
// (El plan escribe la entrada con un espacio tras el `;`; acá va pegado, que es
// lo que da `Queso  Cremoso  light`; el espacio final del salto se recorta.)
func TestArchivoPLU_NombreSaneado(t *testing.T) {
	got := dominio.ArchivoPLU([]dominio.FilaPLU{fila(102, "Queso;\"Cremoso\"\tlight\n", 985_050)}, dominio.FormatoPLUGenerico1)
	quiereGolden(t, "generico-1-saneo.csv", got)
}

// Idempotencia y dinero: dos corridas dan los mismos bytes; sin float
// ($9.850,50 y 1 c salen exactos).
func TestArchivoPLU_Determinista(t *testing.T) {
	filas := []dominio.FilaPLU{fila(111, "Uno", 1), fila(110, "Dos", 985_050)}
	a := dominio.ArchivoPLU(filas, dominio.FormatoPLUGenerico1)
	b := dominio.ArchivoPLU(filas, dominio.FormatoPLUGenerico1)
	if !bytes.Equal(a, b) {
		t.Error("dos corridas con las mismas filas dan bytes distintos")
	}
	want := "PLU;NOMBRE;PRECIO_KG;TIPO\r\n110;Dos;9850,50;PESABLE\r\n111;Uno;0,01;PESABLE\r\n"
	if string(a) != want {
		t.Errorf("archivo = %q; quiero %q", a, want)
	}
}

// 10.4 hueco 3: ruta absoluta o vacía vale; relativa no; formato desconocido no.
func TestConfigBalanza_Validar(t *testing.T) {
	casos := []struct {
		nombre string
		c      dominio.ConfigBalanza
		ok     bool
	}{
		{"absoluta", dominio.ConfigBalanza{ArchivoPLU: "/mnt/balanza/plu.csv", FormatoPLU: "generico-1"}, true},
		{"vacía (ruta por defecto)", dominio.ConfigBalanza{ArchivoPLU: "", FormatoPLU: "generico-1"}, true},
		{"relativa", dominio.ConfigBalanza{ArchivoPLU: "balanza/plu.csv", FormatoPLU: "generico-1"}, false},
		{"formato desconocido", dominio.ConfigBalanza{ArchivoPLU: "/tmp/plu.csv", FormatoPLU: "otro"}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := c.c.Validar()
			if c.ok && err != nil {
				t.Fatalf("Validar = %v; quiero nil", err)
			}
			if !c.ok {
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
					t.Errorf("Validar = %v; quiero datos_invalidos", err)
				}
			}
		})
	}
}
