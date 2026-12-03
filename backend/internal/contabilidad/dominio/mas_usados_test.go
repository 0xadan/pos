// RF-63 (Más usados: 16 productos de los últimos 7 días, recalculado solo al
// abrir; si hay menos con ventas, se completa con los genéricos y luego con
// los pesables por PLU), RF-28 y RF-59 (genéricos 01–09), decisiones del
// Dueño de T-PC1-09: ranking por tickets distintos (COUNT(DISTINCT venta_id)),
// elegibles opción C (genéricos, pesables y NORMAL sin código de barras) y
// desempate C6 (venta más reciente, después producto_id). Cálculo puro: la
// ventana [apertura − días, apertura) la aplica el servicio. T-PC1-09.
package dominio_test

import (
	"slices"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
)

const h = time.Hour

// RF-63, decisión de ranking: cuenta tickets distintos, no líneas ni gramos.
// Un producto con 3 líneas en un ticket queda debajo de uno con 2 tickets,
// aunque su venta sea más reciente.
func TestMasUsados_RankingPorTicketsDistintos_RF63(t *testing.T) {
	cands := append(genericosIniciales(), suelto(10), suelto(11))
	ventas := []dominio.VentaProducto{
		venta(100, 10, 1*h), venta(100, 10, 1*h), venta(100, 10, 1*h), // 3 líneas, 1 ticket
		venta(101, 11, 2*h), venta(102, 11, 3*h), // 2 tickets
	}
	quiereIDs(t, dominio.CalcularMasUsados(cands, ventas, 16), 11, 10, 1, 2, 3, 4, 5, 6)
	quiereIDs(t, dominio.CalcularMasUsados(cands, ventas, 2), 11, 10)
}

// RF-63 C6: a igual cantidad de tickets, primero el de la venta más
// reciente; a igual fecha, el de menor producto_id. El orden de la entrada
// no cambia el resultado.
func TestMasUsados_Desempate_RF63(t *testing.T) {
	cands := []dominio.Candidato{suelto(20), suelto(21), suelto(22), suelto(23), suelto(24), suelto(25)}
	ventas := []dominio.VentaProducto{
		// Dos tickets cada uno: gana el de la última venta más reciente (24).
		venta(300, 25, 2*h), venta(301, 25, 3*h),
		venta(302, 24, 10*h), venta(303, 24, 30*time.Minute),
		// Un ticket cada uno.
		venta(200, 20, 5*h),
		venta(201, 21, 1*h),
		venta(202, 22, 4*h), venta(202, 23, 4*h), // misma fecha: 22 antes que 23
	}
	quiero := []int64{24, 25, 21, 22, 23, 20}
	quiereIDs(t, dominio.CalcularMasUsados(cands, ventas, 6), quiero...)
	for semilla := uint64(1); semilla <= 20; semilla++ {
		got := dominio.CalcularMasUsados(barajar(cands, semilla), barajar(ventas, semilla+100), 6)
		if g := ids(t, got); !slices.Equal(g, quiero) {
			t.Fatalf("con la entrada barajada (semilla %d) = %v; quiero %v", semilla, g, quiero)
		}
	}
}

// RF-63, opción C: entran con ventas los genéricos, los pesables y los NORMAL
// sin código de barras; no entran los NORMAL con código, los inactivos ni
// los productos que no están entre los candidatos. Los que no entran no
// ocupan lugar.
func TestMasUsados_Elegibles_OpcionC(t *testing.T) {
	cands := []dominio.Candidato{
		generico(1, "01"),
		pesable(30, 120),
		suelto(40),
		conCodigo(50),
		inactivo(suelto(60)),
		inactivo(pesable(61, 130)),
	}
	ventas := []dominio.VentaProducto{
		// Los más vendidos no son elegibles.
		venta(1, 50, 1*h), venta(2, 50, 1*h), venta(3, 50, 1*h),
		venta(4, 60, 1*h), venta(5, 60, 1*h), venta(6, 60, 1*h),
		venta(7, 61, 1*h), venta(8, 61, 1*h), venta(9, 61, 1*h),
		venta(10, 999, 1*h), venta(11, 999, 1*h), venta(12, 999, 1*h), // no está en candidatos
		// Elegibles, un ticket cada uno.
		venta(20, 40, 1*h),
		venta(21, 30, 2*h),
		venta(22, 1, 3*h),
	}
	quiereIDs(t, dominio.CalcularMasUsados(cands, ventas, 3), 40, 30, 1)
	// Con lugar de sobra, los no elegibles tampoco aparecen por relleno.
	quiereIDs(t, dominio.CalcularMasUsados(cands, ventas, 16), 40, 30, 1)
}

// RF-63 y 10.5 (mas_usados.cantidad): cortes y relleno.
func TestMasUsados_Cortes_RF63(t *testing.T) {
	sueltos := func(n int) ([]dominio.Candidato, []dominio.VentaProducto, []int64) {
		var cs []dominio.Candidato
		var vs []dominio.VentaProducto
		var orden []int64
		for i := range n {
			id := int64(101 + i)
			cs = append(cs, suelto(id))
			// Un ticket cada uno; el 101 es el más reciente.
			vs = append(vs, venta(int64(1000+i), id, time.Duration(i+1)*h))
			orden = append(orden, id)
		}
		return cs, vs, orden
	}
	pesables := []dominio.Candidato{pesable(20, 100), pesable(21, 101), pesable(22, 102)}

	t.Run("sin ventas: genéricos 01–06 y pesables por PLU", func(t *testing.T) {
		cands := append(genericosIniciales(), pesables[:2]...)
		quiereIDs(t, dominio.CalcularMasUsados(cands, nil, 16), 1, 2, 3, 4, 5, 6, 20, 21)
	})
	t.Run("15 vendidos y 1 de relleno", func(t *testing.T) {
		cs, vs, orden := sueltos(15)
		got := dominio.CalcularMasUsados(append(cs, genericosIniciales()...), vs, 16)
		quiereIDs(t, got, append(orden, 1)...)
	})
	t.Run("16 vendidos exactos, sin relleno", func(t *testing.T) {
		cs, vs, orden := sueltos(16)
		got := dominio.CalcularMasUsados(append(cs, genericosIniciales()...), vs, 16)
		quiereIDs(t, got, orden...)
	})
	t.Run("17 vendidos: corta en 16", func(t *testing.T) {
		cs, vs, orden := sueltos(17)
		got := dominio.CalcularMasUsados(append(cs, genericosIniciales()...), vs, 16)
		quiereIDs(t, got, orden[:16]...)
	})
	t.Run("cantidad 3 corta el relleno", func(t *testing.T) {
		quiereIDs(t, dominio.CalcularMasUsados(genericosIniciales(), nil, 3), 1, 2, 3)
	})
	t.Run("menos candidatos que la cantidad: devuelve los que hay", func(t *testing.T) {
		got := dominio.CalcularMasUsados(append(genericosIniciales(), pesables...), nil, 16)
		quiereIDs(t, got, 1, 2, 3, 4, 5, 6, 20, 21, 22)
		if len(got) != 9 {
			t.Errorf("len = %d; quiero 9", len(got))
		}
	})
	t.Run("sin candidatos", func(t *testing.T) {
		if got := dominio.CalcularMasUsados(nil, nil, 16); len(got) != 0 {
			t.Errorf("Más usados = %v; quiero vacío", got)
		}
	})
}

// RF-63, RF-28, RF-59: el relleno va con los genéricos por código (01 < 02 <
// 07) y después los pesables por PLU (100 < 250 < 399), aunque los ids estén
// al revés; no repite lo que ya entró por ventas; un NORMAL sin código y sin
// ventas no rellena; los inactivos tampoco.
func TestMasUsados_Relleno_RF28_RF59(t *testing.T) {
	cands := []dominio.Candidato{
		generico(1, "07"), generico(2, "02"), generico(3, "01"),
		inactivo(generico(4, "03")),
		pesable(10, 399), pesable(11, 250), pesable(12, 100),
		inactivo(pesable(13, 150)),
		suelto(40),
	}
	t.Run("sin ventas", func(t *testing.T) {
		quiereIDs(t, dominio.CalcularMasUsados(cands, nil, 16), 3, 2, 1, 12, 11, 10)
	})
	t.Run("sin repetir lo vendido", func(t *testing.T) {
		ventas := []dominio.VentaProducto{venta(1, 2, 1*h), venta(2, 11, 2*h)}
		quiereIDs(t, dominio.CalcularMasUsados(cands, ventas, 16), 2, 11, 3, 1, 12, 10)
	})
	t.Run("genéricos antes que pesables aunque corte", func(t *testing.T) {
		quiereIDs(t, dominio.CalcularMasUsados(cands, nil, 4), 3, 2, 1, 12)
	})
}

// RF-63 ADR 0011: posiciones 1..n sin huecos y cada producto una sola vez
// (la tabla tiene PK (turno, posición) y UNIQUE (turno, producto)).
func TestMasUsados_PosicionesConsecutivas(t *testing.T) {
	cands := append(genericosIniciales(), pesable(20, 100), suelto(40), suelto(41))
	ventas := []dominio.VentaProducto{
		venta(1, 40, 1*h), venta(1, 40, 1*h), venta(2, 3, 2*h), venta(3, 20, 3*h), venta(3, 3, 3*h),
	}
	for _, cantidad := range []int{1, 2, 5, 8, 9, 16} {
		got := dominio.CalcularMasUsados(cands, ventas, cantidad)
		quiero := min(cantidad, 8) // 3 vendidos + 5 genéricos de relleno; 41 no rellena
		if len(got) != quiero {
			t.Errorf("cantidad %d: len = %d; quiero %d", cantidad, len(got), quiero)
		}
		vistos := map[int64]bool{}
		for i, m := range got {
			if m.Posicion != i+1 {
				t.Errorf("cantidad %d: posición %d = %d; quiero %d", cantidad, i, m.Posicion, i+1)
			}
			if vistos[m.ProductoID] {
				t.Errorf("cantidad %d: producto %d repetido", cantidad, m.ProductoID)
			}
			vistos[m.ProductoID] = true
		}
	}
	// 3 tickets (2 y 3) gana; después 40 (1 ticket, más reciente) y 20.
	quiereIDs(t, dominio.CalcularMasUsados(cands, ventas, 16), 3, 40, 20, 1, 2, 4, 5, 6)
}
