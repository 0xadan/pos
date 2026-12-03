// Ayudas de las pruebas del dominio de contabilidad (T-PC1-09): turno de caja
// (RF-20) y cálculo puro de Más usados (RF-63).
//
// Contrato que asumen estas pruebas (backend/internal/contabilidad/dominio),
// sin importar infraestructura (RNF-07, decisión 12):
//
//	type Error struct{ Codigo, Mensaje string }          // Error() = Codigo + ": " + Mensaje
//	var ErrFondoInvalido, ErrTurnoAbierto, ErrSinTurno, ErrFaltaDueno *Error
//	const FondoFijoMaximo dinero.Centavos = 10_000_000_000 // $100.000.000 (= dinero.MaxImporteCentavos)
//	func ValidarFondoFijo(c dinero.Centavos) error          // nil o ErrFondoInvalido
//
//	type EstadoTurno string  // EstadoAbierto = "ABIERTO", EstadoCerrado = "CERRADO"
//	type Turno struct {
//		ID                int64
//		Estado            EstadoTurno
//		FondoFijoCentavos dinero.Centavos
//		Apertura          time.Time // UTC, ms
//		UsuarioID         int64
//		UsuarioNombre     string
//		DispositivoID     int64
//		DispositivoNombre string
//	}
//
//	type TipoProducto string // TipoNormal "NORMAL", TipoPrecioLibre "PRECIO_LIBRE", TipoPesable "PESABLE"
//	type Candidato struct {   // un producto del catálogo, tal como lo lee el adaptador
//		ProductoID     int64
//		Tipo           TipoProducto
//		CodigoGenerico *string // PRECIO_LIBRE
//		PLU            *int64  // PESABLE
//		Activo         bool
//		ConCodigoBarra bool    // tiene filas en codigo_barra
//	}
//	type VentaProducto struct { VentaID, ProductoID int64; Fecha time.Time } // una fila por línea, sin agrupar
//	type MasUsado struct { Posicion int; ProductoID int64 }
//	// CalcularMasUsados: elegibles (opción C) = activos PRECIO_LIBRE, PESABLE y
//	// NORMAL sin código de barras. Ranking por tickets distintos desc, última
//	// venta desc, ProductoID asc; hasta cantidad; relleno con genéricos por
//	// código y luego pesables por PLU, sin repetir. Posiciones 1..n.
//	func CalcularMasUsados(candidatos []Candidato, ventas []VentaProducto, cantidad int) []MasUsado
package dominio_test

import (
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
)

// apertura de referencia: 2026-12-01 21:30 en Buenos Aires = 2026-12-02T00:30:00.000Z.
var apertura = time.Date(2026, 12, 2, 0, 30, 0, 0, time.UTC)

func ptr[T any](v T) *T { return &v }

func generico(id int64, cod string) dominio.Candidato {
	return dominio.Candidato{ProductoID: id, Tipo: dominio.TipoPrecioLibre, CodigoGenerico: ptr(cod), Activo: true}
}

func pesable(id, plu int64) dominio.Candidato {
	return dominio.Candidato{ProductoID: id, Tipo: dominio.TipoPesable, PLU: ptr(plu), Activo: true}
}

// suelto es un NORMAL sin código de barras (facturas por unidad, huevos sueltos, hielo).
func suelto(id int64) dominio.Candidato {
	return dominio.Candidato{ProductoID: id, Tipo: dominio.TipoNormal, Activo: true}
}

// conCodigo es un NORMAL con código de barras (gaseosa): no es elegible.
func conCodigo(id int64) dominio.Candidato {
	return dominio.Candidato{ProductoID: id, Tipo: dominio.TipoNormal, Activo: true, ConCodigoBarra: true}
}

func inactivo(c dominio.Candidato) dominio.Candidato {
	c.Activo = false
	return c
}

// venta es una línea del producto en el ticket, hace "hace" antes de la apertura.
func venta(ventaID, productoID int64, hace time.Duration) dominio.VentaProducto {
	return dominio.VentaProducto{VentaID: ventaID, ProductoID: productoID, Fecha: apertura.Add(-hace)}
}

// genericosIniciales son los seis de RF-59 (0002_catalogo.sql), ids 1..6.
func genericosIniciales() []dominio.Candidato {
	return []dominio.Candidato{
		generico(1, "01"), generico(2, "02"), generico(3, "03"),
		generico(4, "04"), generico(5, "05"), generico(6, "06"),
	}
}

// ids devuelve los ProductoID en orden y verifica posiciones 1..n.
func ids(t *testing.T, l []dominio.MasUsado) []int64 {
	t.Helper()
	out := make([]int64, len(l))
	for i, m := range l {
		if m.Posicion != i+1 {
			t.Errorf("posición %d = %d; quiero %d (1..n sin huecos)", i, m.Posicion, i+1)
		}
		out[i] = m.ProductoID
	}
	return out
}

func quiereIDs(t *testing.T, got []dominio.MasUsado, quiero ...int64) {
	t.Helper()
	if g := ids(t, got); !slices.Equal(g, quiero) {
		t.Errorf("Más usados = %v; quiero %v", g, quiero)
	}
}

// barajar devuelve una copia en otro orden (semilla fija: reproducible).
func barajar[T any](s []T, semilla uint64) []T {
	c := slices.Clone(s)
	r := rand.New(rand.NewPCG(semilla, semilla^0x9e3779b97f4a7c15))
	r.Shuffle(len(c), func(i, j int) { c[i], c[j] = c[j], c[i] })
	return c
}

func esError(err error, quiero *dominio.Error) bool {
	e, ok := errors.AsType[*dominio.Error](err)
	return ok && e == quiero
}
